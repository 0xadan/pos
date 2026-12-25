// Package configuracion guarda los archivos de configuración vigentes con
// PIN del Dueño y auditoría (RN-21, RNF-10).
package configuracion

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"pos/backend/internal/shared/operador"
	"reflect"
	"slices"
	"sync"

	"pos/backend/internal/shared/archivo"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

// Errores de Leer y Guardar. Los del PIN son los de shared/usuarios.
var (
	ErrHuella             = errors.New("la configuración cambió desde que se leyó")
	ErrDatosInvalidos     = errors.New("configuración inválida")
	ErrSeccionDesconocida = errors.New("sección de configuración desconocida")
)

var errSinDispositivo = errors.New("pedido sin dispositivo de sesión")

// entidad es LOG_AUDITORIA.entidad de los cambios de configuración.
const entidad = "configuracion"

// Seccion es un archivo de configuración editable.
type Seccion struct {
	Nombre, Archivo string
	PorDefecto      []byte // contenido si el archivo no existe
	// Validar devuelve lo que se escribe; anterior es lo que hay en disco.
	Validar func(anterior, nuevo []byte) ([]byte, error)
	Aplicar func(contenido []byte) error // nil = al reiniciar

	// enCaliente devuelve lo que queda en uso al guardar nuevo sin reiniciar,
	// partiendo de lo cargado al arrancar. nil: todo si hay Aplicar; si no, nada.
	enCaliente func(cargado, nuevo []byte) ([]byte, error)

	// completar agrega a lo leído del disco lo que el arranque completa solo
	// (un archivo de una versión anterior). nil: se usa tal cual.
	completar func(leido []byte) []byte
}

func (s Seccion) efectivo(cargado, nuevo []byte) ([]byte, error) {
	switch {
	case s.enCaliente != nil:
		return s.enCaliente(cargado, nuevo)
	case s.Aplicar != nil:
		return nuevo, nil
	}
	return cargado, nil
}

type seccion struct {
	Seccion
	mu      sync.Mutex
	cargado []byte // contenido al arrancar
	// sinAplicar: el último guardado no se pudo aplicar en caliente.
	sinAplicar bool
}

// Servicio lee y guarda las secciones registradas.
type Servicio struct {
	base      *db.Base
	dir       string
	usu       *usuarios.Servicio
	aud       *auditoria.Servicio
	secciones map[string]*seccion
}

// Nuevo toma como cargado lo que hay ahora en dir. La auditoría tiene que
// aceptar CONFIGURACION_CAMBIADA.
func Nuevo(b *db.Base, dir string, u *usuarios.Servicio, a *auditoria.Servicio, s ...Seccion) (*Servicio, error) {
	svc := &Servicio{base: b, dir: dir, usu: u, aud: a, secciones: map[string]*seccion{}}
	for _, def := range s {
		sec := &seccion{Seccion: def}
		var err error
		if sec.cargado, _, err = svc.leerArchivo(sec); err != nil {
			return nil, err
		}
		svc.secciones[def.Nombre] = sec
	}
	return svc, nil
}

func (s *Servicio) ruta(sec *seccion) string { return filepath.Join(s.dir, sec.Archivo) }

func (s *Servicio) leerArchivo(sec *seccion) (contenido []byte, existe bool, err error) {
	b, err := os.ReadFile(s.ruta(sec))
	if errors.Is(err, fs.ErrNotExist) {
		return slices.Clone(sec.PorDefecto), false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("leer %s: %w", sec.Archivo, err)
	}
	if sec.completar != nil {
		b = sec.completar(b)
	}
	return b, true, nil
}

// Estado es una sección como está en disco.
type Estado struct {
	Contenido         []byte
	Huella            string
	PendienteReinicio bool
}

// Leer devuelve la sección vigente en disco.
func (s *Servicio) Leer(nombre string) (Estado, error) {
	sec, ok := s.secciones[nombre]
	if !ok {
		return Estado{}, ErrSeccionDesconocida
	}
	sec.mu.Lock()
	defer sec.mu.Unlock()
	b, _, err := s.leerArchivo(sec)
	if err != nil {
		return Estado{}, err
	}
	pend, err := pendiente(sec, b)
	if err != nil {
		return Estado{}, err
	}
	return Estado{Contenido: b, Huella: huella(b), PendienteReinicio: pend}, nil
}

func huella(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// pendiente dice si en disco hay algo que recién se usa al reiniciar.
func pendiente(sec *seccion, disco []byte) (bool, error) {
	if sec.sinAplicar {
		return true, nil
	}
	enUso, err := sec.efectivo(sec.cargado, disco)
	if err != nil {
		return false, err
	}
	c, err := diferencias(enUso, disco)
	return len(c) > 0, err
}

// Pedido es un guardado. Huella es la que devolvió Leer.
type Pedido struct {
	Seccion   string
	Contenido []byte
	Huella    string
	PIN       registro.Secreto
}

// Resultado de un guardado.
type Resultado struct {
	Huella                        string
	SinCambios, PendienteReinicio bool
}

// detalle es el detalle_json de CONFIGURACION_CAMBIADA.
type detalle struct {
	Seccion string `json:"seccion"`
	Campo   string `json:"campo"`
	Antes   any    `json:"antes"`
	Despues any    `json:"despues"`
}

// Guardar valida, y si hay cambios exige huella y PIN, audita una fila por
// campo y reemplaza el archivo en la misma transacción. El dispositivo sale
// de la sesión del contexto.
func (s *Servicio) Guardar(ctx context.Context, p Pedido) (Resultado, error) {
	sec, ok := s.secciones[p.Seccion]
	if !ok {
		return Resultado{}, ErrSeccionDesconocida
	}
	sec.mu.Lock()
	defer sec.mu.Unlock()

	anterior, existe, err := s.leerArchivo(sec)
	if err != nil {
		return Resultado{}, err
	}
	nuevo, err := sec.Validar(anterior, p.Contenido)
	if err != nil {
		return Resultado{}, fmt.Errorf("%w: %w", ErrDatosInvalidos, err)
	}
	cambios, err := diferencias(anterior, nuevo)
	if err != nil {
		return Resultado{}, err
	}
	if len(cambios) == 0 {
		pend, err := pendiente(sec, anterior)
		return Resultado{Huella: huella(anterior), SinCambios: true, PendienteReinicio: pend}, err
	}
	if p.Huella != huella(anterior) {
		return Resultado{}, ErrHuella
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return Resultado{}, errSinDispositivo
	}
	dueno, err := s.usu.Dueno(ctx)
	if err != nil {
		return Resultado{}, err
	}
	operadorID := operador.ID(ctx, dueno.ID) // quien opera; el Dueño del PIN va en autorizado_por
	aut, err := s.usu.RequierePIN(ctx, usuarios.Solicitud{
		Accion: auditoria.AccionConfiguracionCambiada, OperadorID: operadorID, DispositivoID: disp.ID, PIN: p.PIN,
	})
	if err != nil {
		return Resultado{}, err
	}

	// El temporal se escribe antes de la transacción; adentro, solo el rename.
	confirmar, descartar, err := archivo.Preparar(s.ruta(sec), nuevo)
	if err != nil {
		return Resultado{}, err
	}
	defer descartar()
	reemplazado := false
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		for _, c := range cambios {
			if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
				UsuarioID:     operadorID,
				AutorizadoPor: &aut.AutorizadoPor,
				DispositivoID: disp.ID,
				Accion:        auditoria.AccionConfiguracionCambiada,
				Entidad:       entidad,
				Detalle:       detalle{sec.Nombre, c.campo, c.antes, c.despues},
			}); err != nil {
				return err
			}
		}
		if err := confirmar(); err != nil {
			return err
		}
		reemplazado = true
		return nil
	})
	if err != nil {
		if reemplazado { // falló el commit: sin auditoría no queda el cambio
			err = errors.Join(err, s.restaurar(sec, anterior, existe))
		}
		return Resultado{}, fmt.Errorf("guardar %s: %w", sec.Nombre, err)
	}

	if sec.Aplicar != nil {
		enUso, err := sec.efectivo(sec.cargado, nuevo)
		if err == nil {
			err = sec.Aplicar(enUso)
		}
		// El cambio ya está guardado y auditado: no es un fallo del guardado.
		sec.sinAplicar = err != nil
		if err != nil {
			slog.ErrorContext(ctx, "configuración: no se pudo aplicar; queda para el reinicio", "seccion", sec.Nombre, "error", err)
		}
	}
	pend, err := pendiente(sec, nuevo)
	return Resultado{Huella: huella(nuevo), PendienteReinicio: pend}, err
}

func (s *Servicio) restaurar(sec *seccion, anterior []byte, existe bool) error {
	if !existe {
		return os.Remove(s.ruta(sec))
	}
	return archivo.EscribirAtomico(s.ruta(sec), anterior)
}

type cambio struct {
	campo          string
	antes, despues any
}

// diferencias compara dos JSON por valor (no por formato), campo por campo y
// en orden. Los objetos se recorren ("mas_usados.dias"); las listas no.
func diferencias(antes, despues []byte) ([]cambio, error) {
	a, err := aplanar(antes)
	if err != nil {
		return nil, err
	}
	d, err := aplanar(despues)
	if err != nil {
		return nil, err
	}
	campos := maps.Clone(a)
	maps.Copy(campos, d)
	var out []cambio
	for _, k := range slices.Sorted(maps.Keys(campos)) {
		va, enA := a[k]
		vd, enD := d[k]
		if enA != enD || !reflect.DeepEqual(va, vd) {
			out = append(out, cambio{k, va, vd})
		}
	}
	return out, nil
}

func aplanar(b []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var v map[string]any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("JSON de configuración: %w", err)
	}
	out := map[string]any{}
	var recorrer func(prefijo string, m map[string]any)
	recorrer = func(prefijo string, m map[string]any) {
		for k, x := range m {
			if hijo, ok := x.(map[string]any); ok {
				recorrer(prefijo+k+".", hijo)
				continue
			}
			out[prefijo+k] = x
		}
	}
	recorrer("", v)
	return out, nil
}
