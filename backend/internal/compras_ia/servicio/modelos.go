package servicio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"sync/atomic"
	"time"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/archivo"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

// Modelo elegible (T-NUE-156). Lo de fábrica sale de ia.json; lo que elige el Dueño se guarda aparte, en
// ArchivoModelos dentro de POS_DIR_CONFIG (entra en el backup), y vale sin reiniciar.

// ArchivoModelos es el archivo de la elección del Dueño.
const ArchivoModelos = "ia_modelo.json"

// Plazos de las consultas sobre modelos.
const (
	PlazoListarModelos = 15 * time.Second
	PlazoProbarModelo  = 30 * time.Second
)

// Modelos guarda los modelos en uso. Se comparte entre el servicio y el asistente.
type Modelos struct {
	ruta    string // "" = no se guarda (terminal y pruebas)
	fabrica dominio.ModelosElegidos
	vigente atomic.Pointer[dominio.ModelosElegidos]
}

type modelosJSON struct {
	ModeloTexto  string `json:"modelo_texto,omitempty"`
	ModeloImagen string `json:"modelo_imagen,omitempty"`
}

// NuevosModelos arranca con los de fábrica de cfg y sin archivo.
func NuevosModelos(cfg Config) *Modelos {
	m := &Modelos{fabrica: dominio.ModelosElegidos{Texto: cfg.Modelo, Imagen: cfg.ModeloImagen}}
	f := m.fabrica
	m.vigente.Store(&f)
	return m
}

// CargarModelos suma lo guardado en ruta. Un archivo ilegible o inválido no frena el arranque: se avisa y
// quedan los de fábrica.
func CargarModelos(ruta string, cfg Config, logger *slog.Logger) *Modelos {
	m := NuevosModelos(cfg)
	m.ruta = ruta
	b, err := os.ReadFile(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return m
	}
	var j modelosJSON
	if err == nil {
		err = json.Unmarshal(b, &j)
	}
	v := m.fabrica
	for _, x := range []struct {
		elegido string
		destino *string
	}{{j.ModeloTexto, &v.Texto}, {j.ModeloImagen, &v.Imagen}} {
		if x.elegido == "" || err != nil {
			continue
		}
		if err = dominio.ValidarModelo(x.elegido); err == nil {
			*x.destino = x.elegido
		}
	}
	if err != nil {
		if logger != nil {
			logger.Warn("ia: no se pudo leer el modelo elegido; se usa el de fábrica", "archivo", ArchivoModelos)
		}
		return m
	}
	m.vigente.Store(&v)
	return m
}

// Vigentes son los modelos en uso.
func (m *Modelos) Vigentes() dominio.ModelosElegidos { return *m.vigente.Load() }

// Fabrica son los de ia.json.
func (m *Modelos) Fabrica() dominio.ModelosElegidos { return m.fabrica }

// preparar deja listo el guardado de v: confirmar lo hace firme, deshacer vuelve el disco a lo anterior.
func (m *Modelos) preparar(v dominio.ModelosElegidos) (confirmar func() error, deshacer, descartar func(), err error) {
	nada := func() {}
	if m.ruta == "" {
		return func() error { return nil }, nada, nada, nil
	}
	anterior, err := os.ReadFile(m.ruta)
	existia := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil, fmt.Errorf("leer el modelo elegido: %w", err)
	}
	var j modelosJSON
	if v.Texto != m.fabrica.Texto {
		j.ModeloTexto = v.Texto
	}
	if v.Imagen != m.fabrica.Imagen {
		j.ModeloImagen = v.Imagen
	}
	b, err := json.Marshal(j)
	if err != nil {
		return nil, nil, nil, err
	}
	confirmar, descartar, err = archivo.Preparar(m.ruta, append(b, '\n'))
	if err != nil {
		return nil, nil, nil, err
	}
	deshacer = func() {
		if existia {
			_ = archivo.EscribirAtomico(m.ruta, anterior)
			return
		}
		_ = os.Remove(m.ruta)
	}
	return confirmar, deshacer, descartar, nil
}

// claveModeloCtx fija el modelo de una pregunta del asistente para lo que corra adentro (la boleta adjunta).
type claveModeloCtx struct{}

func conModelo(ctx context.Context, modelo string) context.Context {
	return context.WithValue(ctx, claveModeloCtx{}, modelo)
}

// modeloTexto es el modelo de texto para este pedido: el fijado por la pregunta en curso o el vigente.
func (s *Servicio) modeloTexto(ctx context.Context) string {
	if m, ok := ctx.Value(claveModeloCtx{}).(string); ok {
		return m
	}
	return s.d.Modelos.Vigentes().Texto
}

// Modelos devuelve los vigentes y los de fábrica. No sale a la red.
func (s *Servicio) Modelos() (vigentes, fabrica dominio.ModelosElegidos) {
	return s.d.Modelos.Vigentes(), s.d.Modelos.Fabrica()
}

// ModelosDisponibles pide la lista al proveedor. Solo cuando el Dueño la pide y sin datos del local.
func (s *Servicio) ModelosDisponibles(ctx context.Context) ([]dominio.ModeloDisponible, error) {
	clave, err := s.claveParaModelos(ctx)
	if err != nil {
		return nil, err
	}
	return s.listar(ctx, clave)
}

func (s *Servicio) claveParaModelos(ctx context.Context) (registro.Secreto, error) {
	if !s.iaHabilitada() {
		return "", dominio.ErrIADesactivada
	}
	if s.d.ModelosIA == nil {
		return "", dominio.ErrLLMNoDisponible
	}
	return s.d.Almacen.Leer(ctx, s.d.Base.Lector())
}

func (s *Servicio) listar(ctx context.Context, clave registro.Secreto) ([]dominio.ModeloDisponible, error) {
	ctx, cancelar := context.WithTimeout(ctx, PlazoListarModelos)
	defer cancelar()
	l, err := s.d.ModelosIA.ListarModelos(ctx, clave)
	anotarClave(ctx, s.d.Base, s.d.Almacen, s.d.Reloj.Ahora(), s.d.Logger, err)
	return l, err
}

// CambioModelos es lo que pide el Dueño: nil = sin cambio; "" = volver al de fábrica.
type CambioModelos struct {
	Texto, Imagen *string
}

// detalleModelo es el detalle_json de CONFIGURACION_CAMBIADA.
type detalleModelo struct {
	Ajuste string      `json:"ajuste"`
	Antes  modelosJSON `json:"antes"`
	Ahora  modelosJSON `json:"ahora"`
	Origen string      `json:"origen"`
}

const ajusteModelo = "ia_modelo"

// CambiarModelos valida el formato, pide el PIN del Dueño, prueba lo que cambia y recién entonces guarda y
// audita. Si algo falla no cambia nada. Volver al de fábrica no se prueba: anda sin internet.
func (s *Servicio) CambiarModelos(ctx context.Context, pin registro.Secreto, c CambioModelos) (dominio.ModelosElegidos, error) {
	var nada dominio.ModelosElegidos
	fabrica := s.d.Modelos.Fabrica()
	resolver := func(pedido *string, actual, deFabrica string) (string, error) {
		switch {
		case pedido == nil:
			return actual, nil
		case *pedido == "" || *pedido == deFabrica:
			return deFabrica, nil
		}
		return *pedido, dominio.ValidarModelo(*pedido)
	}
	antes := s.d.Modelos.Vigentes()
	var nuevo dominio.ModelosElegidos
	var err error
	if nuevo.Texto, err = resolver(c.Texto, antes.Texto, fabrica.Texto); err != nil {
		return nada, err
	}
	if nuevo.Imagen, err = resolver(c.Imagen, antes.Imagen, fabrica.Imagen); err != nil {
		return nada, err
	}
	disp, aut, err := s.autorizar(ctx, pin)
	if err != nil {
		return nada, err
	}
	if !s.cambiandoModelo.CompareAndSwap(false, true) {
		return nada, dominio.ErrModeloOcupado
	}
	defer s.cambiandoModelo.Store(false)
	antes = s.d.Modelos.Vigentes()
	if c.Texto == nil {
		nuevo.Texto = antes.Texto
	}
	if c.Imagen == nil {
		nuevo.Imagen = antes.Imagen
	}
	if nuevo == antes {
		return antes, nil
	}

	probarTexto := nuevo.Texto != antes.Texto && nuevo.Texto != fabrica.Texto
	probarImagen := nuevo.Imagen != antes.Imagen && nuevo.Imagen != fabrica.Imagen
	if probarTexto || probarImagen {
		clave, err := s.claveParaModelos(ctx)
		if err != nil {
			return nada, err
		}
		if probarImagen {
			if err := s.comprobarImagen(ctx, clave, nuevo.Imagen); err != nil {
				return nada, &ErrorModelo{Imagen: true, Err: err}
			}
		}
		if probarTexto {
			pctx, cancelar := context.WithTimeout(ctx, PlazoProbarModelo)
			err := s.d.ModelosIA.ProbarModelo(pctx, clave, nuevo.Texto)
			cancelar()
			anotarClave(ctx, s.d.Base, s.d.Almacen, s.d.Reloj.Ahora(), s.d.Logger, err)
			if err != nil {
				return nada, &ErrorModelo{Err: err}
			}
		}
	}
	if err := s.guardarModelos(ctx, disp, aut, antes, nuevo); err != nil {
		return nada, err
	}
	return nuevo, nil
}

// ErrorModelo dice cuál de los dos modelos no pasó la prueba.
type ErrorModelo struct {
	Imagen bool
	Err    error
}

func (e *ErrorModelo) Error() string { return e.Err.Error() }

// Unwrap deja mirar la causa.
func (e *ErrorModelo) Unwrap() error { return e.Err }

// comprobarImagen no genera ninguna imagen (cuesta): mira que el modelo esté en la lista.
func (s *Servicio) comprobarImagen(ctx context.Context, clave registro.Secreto, modelo string) error {
	l, err := s.listar(ctx, clave)
	if err != nil {
		return err
	}
	for _, m := range l {
		if m.ID == modelo {
			if !m.Imagen {
				return dominio.ErrModeloNoSirve
			}
			return nil
		}
	}
	return dominio.ErrModeloNoExiste
}

func (s *Servicio) guardarModelos(ctx context.Context, disp int64, aut usuarios.Autorizacion, antes, nuevo dominio.ModelosElegidos) error {
	confirmar, deshacer, descartar, err := s.d.Modelos.preparar(nuevo)
	if err != nil {
		return err
	}
	defer descartar()
	reemplazado := false
	sinCancelar := context.WithoutCancel(ctx)
	por := aut.AutorizadoPor
	err = s.d.Base.EnTransaccion(sinCancelar, func(tx db.Ejecutor) error {
		if _, err := s.d.Auditoria.Registrar(sinCancelar, tx, auditoria.Entrada{
			UsuarioID:     operador.ID(ctx, s.d.DuenoID),
			AutorizadoPor: &por,
			DispositivoID: disp,
			Accion:        auditoria.AccionConfiguracionCambiada,
			Entidad:       entidadAuditoria,
			Detalle: detalleModelo{Ajuste: ajusteModelo, Origen: OrigenAPI,
				Antes: modelosJSON{antes.Texto, antes.Imagen}, Ahora: modelosJSON{nuevo.Texto, nuevo.Imagen}},
		}); err != nil {
			return err
		}
		if err := confirmar(); err != nil {
			return err
		}
		reemplazado = true
		return nil
	})
	if err != nil {
		if reemplazado { // falló el commit: sin auditoría no queda el cambio
			deshacer()
		}
		return fmt.Errorf("guardar el modelo de la IA: %w", err)
	}
	s.d.Modelos.vigente.Store(&nuevo)
	return nil
}
