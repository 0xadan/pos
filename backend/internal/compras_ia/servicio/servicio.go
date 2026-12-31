// Package servicio tiene los casos de uso de la IA de compras_ia: la clave
// del LLM (RN-21, RNF-04; parte (a) de T-PC1-07) y la categorización
// (RF-62; parte (b)).
package servicio

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"pos/backend/internal/shared/operador"
	"sync"
	"sync/atomic"
	"time"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

// Orígenes de un cambio de la clave (detalle de auditoría).
const (
	OrigenAPI      = "api"
	OrigenTerminal = "terminal"
)

// Estados de la clave en Estado.
const (
	ClaveConfigurada = "configurada"
	ClaveFalta       = "falta"
	ClaveDanada      = "danada"
	ClaveRechazada   = "rechazada" // está guardada, pero la IA la rechazó la última vez
)

// AlmacenClave guarda la clave del LLM cifrada.
type AlmacenClave interface {
	// Leer: dominio.ErrSinClave si no hay; cifrado.ErrSecretoDanado si no descifra.
	Leer(ctx context.Context, q db.Ejecutor) (registro.Secreto, error)
	Guardar(ctx context.Context, tx db.Ejecutor, c registro.Secreto, ahora time.Time) (reemplazo bool, err error)
	Borrar(ctx context.Context, tx db.Ejecutor) (habia bool, err error)
	// DatosClave: cuándo se cargó (cero = no hay) y si la IA la rechazó en la última llamada.
	DatosClave(ctx context.Context, q db.Ejecutor) (cargadaEn time.Time, rechazada bool, err error)
	AnotarRespuesta(ctx context.Context, q db.Ejecutor, rechazada bool, ahora time.Time) error
}

// anotarClave deja lo que se supo de la clave con una llamada a la IA: que la rechazó o que la aceptó. Cualquier
// otro error (sin internet, respuesta rara) no dice nada. Va fuera de toda transacción.
func anotarClave(ctx context.Context, base *db.Base, almacen AlmacenClave, ahora time.Time, logger *slog.Logger, err error) {
	rechazada := errors.Is(err, dominio.ErrLLMClaveRechazada)
	if err != nil && !rechazada {
		return
	}
	if e := almacen.AnotarRespuesta(context.WithoutCancel(ctx), base.Escritor(), rechazada, ahora); e != nil {
		logger.Error("ia: no se pudo anotar el estado de la clave", "error", e)
	}
}

// LectorCatalogo lee lo que el LLM necesita del catálogo (RF-62). No escribe.
type LectorCatalogo interface {
	// CategoriaGeneral devuelve la categoría "General" del rubro "Almacén".
	CategoriaGeneral(ctx context.Context) (int64, error)
	// ProductosACategorizar: activos sin genéricos, id > desdeID, en orden de
	// id, hasta limite (categoriaID 0 = todas). Siguiente nil = no hay más.
	ProductosACategorizar(ctx context.Context, categoriaID, desdeID int64, limite int) ([]dominio.ProductoCatalogo, *int64, error)
	// RubrosConCategorias: rubros activos con sus categorías activas, por id.
	RubrosConCategorias(ctx context.Context) ([]dominio.RubroCatalogo, error)
}

// Autorizador verifica el PIN del Dueño (usuarios.Servicio).
type Autorizador interface {
	RequierePIN(ctx context.Context, s usuarios.Solicitud) (usuarios.Autorizacion, error)
}

// Deps son las dependencias del servicio.
type Deps struct {
	Base      *db.Base
	Reloj     reloj.Reloj
	Auditoria *auditoria.Servicio
	Almacen   AlmacenClave
	Catalogo  LectorCatalogo
	LLM       dominio.LLM
	Fotos     FotosCatalogo // RF-56; nil si no se cablea
	// Boletas (T-PC5-09, RF-41): nil si no se cablean; sin ellas la lectura de boletas no está.
	Boletas        CatalogoBoleta
	ArchivoBoletas ArchivoBoletas
	Lecturas       RegistroLecturas
	UsosFondo      RegistroUsosFondo // RF-56: tope diario; nil = «Quitar fondo» no disponible (falla cerrado)
	// Listas de corredores (T-PC6-01, RF-17): nil si no se cablean.
	Listas        CatalogoLista
	ArchivoListas ArchivoListas
	LecturasLista RegistroLecturasLista
	Autorizador   Autorizador
	Config        Config
	// Modelos es la elección vigente (nil = la de Config, sin guardar); ModelosIA lista y prueba.
	Modelos      *Modelos
	ModelosIA    dominio.ProveedorModelos
	IAHabilitada bool
	// IAVigente, si está, manda sobre IAHabilitada: la llave se lee en cada pedido (propuesta 0149).
	IAVigente func() bool
	DuenoID   int64
	Logger    *slog.Logger
}

// Servicio es el caso de uso de la IA.
type Servicio struct {
	d Deps

	mu      sync.Mutex
	enVuelo map[int64]struct{} // productos con quitar fondo en curso

	leyendoBoleta bool // una lectura de boleta a la vez (RN-24)
	leyendoLista  bool // una lectura de lista a la vez (RN-24)
	sugiriendo    bool // un pedido de sugerencias de categorías a la vez

	cambiandoModelo atomic.Bool // un cambio de modelo a la vez
}

// Nuevo arma el servicio. Sin Logger usa slog.Default().
func Nuevo(d Deps) *Servicio {
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	if d.Modelos == nil {
		d.Modelos = NuevosModelos(d.Config)
	}
	return &Servicio{d: d, enVuelo: map[int64]struct{}{}}
}

func (s *Servicio) iaHabilitada() bool {
	if s.d.IAVigente != nil {
		return s.d.IAVigente()
	}
	return s.d.IAHabilitada
}

// EstadoIA es lo que se muestra de la IA: nunca la clave.
type EstadoIA struct {
	Habilitada bool
	Clave      string     // ClaveConfigurada | ClaveFalta | ClaveDanada | ClaveRechazada
	CargadaEn  *time.Time // cuándo se cargó la que está guardada; nil = sin clave legible
	Modelo     string
	Lote       int
	Uso        UsoIA
}

// UsoDelDia es lo usado hoy (día de Argentina) y el tope de una función.
type UsoDelDia struct{ Usadas, Tope int }

// UsoIA es el uso de hoy de las funciones con tope propio (el asistente lo informa en su estado).
type UsoIA struct{ Boletas, Listas, Fondos UsoDelDia }

// Estado dice si la IA está habilitada y si la clave está cargada.
func (s *Servicio) Estado(ctx context.Context) (EstadoIA, error) {
	est := EstadoIA{Habilitada: s.iaHabilitada(), Modelo: s.d.Modelos.Vigentes().Texto, Lote: s.d.Config.Lote}
	_, err := s.d.Almacen.Leer(ctx, s.d.Base.Lector())
	switch {
	case err == nil:
		est.Clave = ClaveConfigurada
		cargada, rechazada, err := s.d.Almacen.DatosClave(ctx, s.d.Base.Lector())
		if err != nil {
			return EstadoIA{}, err
		}
		if !cargada.IsZero() {
			est.CargadaEn = &cargada
		}
		if rechazada {
			est.Clave = ClaveRechazada
		}
	case errors.Is(err, dominio.ErrSinClave):
		est.Clave = ClaveFalta
	case errors.Is(err, cifrado.ErrSecretoDanado):
		s.d.Logger.Warn("la clave de la IA guardada no se puede descifrar")
		est.Clave = ClaveDanada
	default:
		return EstadoIA{}, err
	}
	if est.Uso, err = s.usoDeHoy(ctx); err != nil {
		return EstadoIA{}, err
	}
	return est, nil
}

// usoDeHoy cuenta con las mismas ventanas que los topes.
func (s *Servicio) usoDeHoy(ctx context.Context) (UsoIA, error) {
	local := s.d.Reloj.Ahora().In(reloj.ZonaAR())
	desde := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, reloj.ZonaAR())
	hasta := desde.AddDate(0, 0, 1)
	u := UsoIA{Boletas: UsoDelDia{Tope: s.d.Config.BoletaLecturasPorDia}, Listas: UsoDelDia{Tope: s.d.Config.ListaLecturasPorDia},
		Fondos: UsoDelDia{Tope: s.d.Config.FotoQuitarFondoPorDia}}
	var err error
	if s.d.Lecturas != nil {
		if u.Boletas.Usadas, err = s.d.Lecturas.Usadas(ctx, desde.UTC(), hasta.UTC()); err != nil {
			return UsoIA{}, err
		}
	}
	if s.d.LecturasLista != nil {
		if u.Listas.Usadas, err = s.d.LecturasLista.Usadas(ctx, desde.UTC(), hasta.UTC()); err != nil {
			return UsoIA{}, err
		}
	}
	if s.d.UsosFondo != nil {
		if u.Fondos.Usadas, err = s.d.UsosFondo.Usados(ctx, desde.UTC(), hasta.UTC()); err != nil {
			return UsoIA{}, err
		}
	}
	return u, nil
}

// Valores del detalle de auditoría de la clave.
const (
	ajusteClave        = "ia_clave"
	operacionCargada   = "cargada"
	operacionReemplazo = "reemplazada"
	operacionBorrada   = "borrada"
	entidadAuditoria   = "configuracion"
)

// detalleClave es el detalle_json de CONFIGURACION_CAMBIADA (sin la clave).
type detalleClave struct {
	Ajuste    string `json:"ajuste"`
	Operacion string `json:"operacion"`
	Origen    string `json:"origen"`
}

// ErrSinDispositivo: el pedido no trae el dispositivo de la sesión (una ruta
// que no pasó por sesion.Exigir, o la terminal sin sesion.ConDispositivo).
// Es un error de armado: sale como 500.
var ErrSinDispositivo = errors.New("pedido sin dispositivo de sesión")

// GuardarClave valida la clave, pide el PIN del Dueño y, en una
// transacción, la guarda cifrada y audita "cargada" o "reemplazada".
// Errores: dominio.ErrClaveInvalida (sin pedir el PIN) y los de
// RequierePIN envueltos. Nunca llevan la clave.
func (s *Servicio) GuardarClave(ctx context.Context, pin, clave registro.Secreto, origen string) error {
	if err := dominio.ValidarClave(clave); err != nil {
		return err
	}
	disp, aut, err := s.autorizar(ctx, pin)
	if err != nil {
		return err
	}
	return s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		reemplazo, err := s.d.Almacen.Guardar(ctx, tx, clave, s.d.Reloj.Ahora())
		if err != nil {
			return err
		}
		op := operacionCargada
		if reemplazo {
			op = operacionReemplazo
		}
		return s.auditar(ctx, tx, disp, aut, op, origen)
	})
}

// BorrarClave pide el PIN del Dueño y borra la clave, auditando "borrada".
// Si no había clave, termina bien sin auditar.
func (s *Servicio) BorrarClave(ctx context.Context, pin registro.Secreto, origen string) error {
	disp, aut, err := s.autorizar(ctx, pin)
	if err != nil {
		return err
	}
	return s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		habia, err := s.d.Almacen.Borrar(ctx, tx)
		if err != nil || !habia {
			return err
		}
		return s.auditar(ctx, tx, disp, aut, operacionBorrada, origen)
	})
}

// autorizar toma el dispositivo de la sesión y pide el PIN del Dueño para
// CONFIGURACION_CAMBIADA (RN-21). Sin dispositivo no pide el PIN.
func (s *Servicio) autorizar(ctx context.Context, pin registro.Secreto) (int64, usuarios.Autorizacion, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return 0, usuarios.Autorizacion{}, ErrSinDispositivo
	}
	aut, err := s.d.Autorizador.RequierePIN(ctx, usuarios.Solicitud{
		Accion:        auditoria.AccionConfiguracionCambiada,
		OperadorID:    operador.ID(ctx, s.d.DuenoID),
		DispositivoID: disp.ID,
		PIN:           pin,
	})
	if err != nil {
		return 0, usuarios.Autorizacion{}, fmt.Errorf("autorizar el cambio de la clave de la IA: %w", err)
	}
	return disp.ID, aut, nil
}

func (s *Servicio) auditar(ctx context.Context, tx db.Ejecutor, dispositivoID int64, aut usuarios.Autorizacion, operacion, origen string) error {
	por := aut.AutorizadoPor
	_, err := s.d.Auditoria.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID:     operador.ID(ctx, s.d.DuenoID),
		AutorizadoPor: &por,
		DispositivoID: dispositivoID,
		Accion:        auditoria.AccionConfiguracionCambiada,
		Entidad:       entidadAuditoria,
		Detalle:       detalleClave{Ajuste: ajusteClave, Operacion: operacion, Origen: origen},
	})
	return err
}
