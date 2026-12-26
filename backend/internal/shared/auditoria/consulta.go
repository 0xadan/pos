package auditoria

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"time"

	"pos/backend/internal/shared/operador"
)

// Consulta del tablero de auditoría (RF-46, RN-21): solo lectura.

const (
	limitePorDefecto = 100
	limiteMaximo     = 500
	maxDiasPeriodo   = 366
)

// ErrFiltroInvalido envuelve los errores de validación del filtro: su mensaje
// es el texto para el usuario.
var ErrFiltroInvalido = errors.New("filtro inválido")

type errFiltro string

func (e errFiltro) Error() string      { return string(e) }
func (e errFiltro) Is(otro error) bool { return otro == ErrFiltroInvalido }

var zonaAR = func() *time.Location {
	z, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		return time.FixedZone("ART", -3*60*60)
	}
	return z
}()

// FiltroConsulta es el pedido ya validado. Desde es inclusivo y Hasta exclusivo (UTC).
type FiltroConsulta struct {
	Desde, Hasta time.Time
	Accion       string
	UsuarioID    int64
	Limite       int
	AntesDe      int64
}

// Persona es un usuario o dispositivo con su nombre.
type Persona struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
}

// EntradaConsulta es una fila del tablero.
type EntradaConsulta struct {
	ID          int64
	FechaHora   time.Time
	Accion      string
	Usuario     Persona
	Autorizante *Persona
	Dispositivo Persona
	Entidad     string
	EntidadID   *int64
	Detalle     json.RawMessage // objeto JSON ya redactado
	Resumen     string          // la frase del detalle; la completa Resumir
}

// PaginaConsulta es una página de entradas, de la más nueva a la más vieja.
type PaginaConsulta struct {
	Entradas         []EntradaConsulta
	SiguienteAntesDe *int64
}

// UsuarioFiltro es un usuario (activo o de baja) para el filtro del tablero.
type UsuarioFiltro struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
	Rol    string `json:"rol"`
	Activo bool   `json:"activo"`
}

// Filtros son las opciones del tablero.
type Filtros struct {
	Acciones []string        `json:"acciones"`
	Usuarios []UsuarioFiltro `json:"usuarios"`
}

// LeerFiltro valida los parámetros de la consulta. Los días son de hora argentina,
// ambos incluidos.
func LeerFiltro(v url.Values, catalogo []string) (FiltroConsulta, error) {
	f := FiltroConsulta{Limite: limitePorDefecto}
	d, h := v.Get("desde"), v.Get("hasta")
	if d == "" || h == "" {
		return f, errFiltro("Elegí desde y hasta qué fecha.")
	}
	leer := func(s string) (time.Time, error) {
		t, err := time.ParseInLocation(time.DateOnly, s, zonaAR)
		if err != nil || t.Year() < 2000 || t.Year() > 9000 {
			return t, errFiltro("Esa fecha no es válida.")
		}
		return t, nil
	}
	ini, err := leer(d)
	if err != nil {
		return f, err
	}
	fin, err := leer(h)
	if err != nil {
		return f, err
	}
	fin = fin.AddDate(0, 0, 1)
	if !ini.Before(fin) {
		return f, errFiltro("La fecha desde no puede ser posterior a la fecha hasta.")
	}
	if fin.After(ini.AddDate(0, 0, maxDiasPeriodo)) {
		return f, errFiltro("Elegí un período de hasta un año.")
	}
	f.Desde, f.Hasta = ini.UTC(), fin.UTC()
	if a := v.Get("accion"); a != "" {
		ok := false
		for _, c := range catalogo {
			ok = ok || c == a
		}
		if !ok {
			return f, errFiltro("Esa acción no existe.")
		}
		f.Accion = a
	}
	if s := v.Get("usuario_id"); s != "" {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil || n <= 0 {
			return f, errFiltro("Ese usuario no es válido.")
		}
		f.UsuarioID = n
	}
	if s := v.Get("limite"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > limiteMaximo {
			return f, errFiltro("El límite tiene que ser de 1 a 500.")
		}
		f.Limite = n
	}
	if s := v.Get("antes_de"); s != "" {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil || n <= 0 {
			return f, errFiltro("Esa página no es válida.")
		}
		f.AntesDe = n
	}
	return f, nil
}

// Catalogo devuelve las acciones admitidas, ordenadas.
func (s *Servicio) Catalogo() []string {
	out := make([]string, 0, len(s.acciones))
	for a := range s.acciones {
		out = append(out, a)
	}
	sort.Strings(out)
	return out
}

// Consultar lee una página del registro por el pool de lectura. No escribe ni audita. A quien no es el Dueño
// verificado le saca los valores de las llaves reservadas; sin operador en el contexto no hay nada que tapar.
func (s *Servicio) Consultar(ctx context.Context, f FiltroConsulta) (PaginaConsulta, error) {
	p, err := s.consultarSQL(ctx, f)
	if err != nil {
		return p, err
	}
	if op, hay := operador.De(ctx); hay && !op.DuenoVerificado {
		for i := range p.Entradas {
			s.taparReservada(&p.Entradas[i])
		}
	}
	return p, nil
}

// taparReservada deja que se vea qué llave cambió, sin su valor de antes ni el de después (RF-20).
func (s *Servicio) taparReservada(e *EntradaConsulta) {
	if e.Accion != AccionConfiguracionCambiada {
		return
	}
	var d detalleResumen
	if json.Unmarshal(e.Detalle, &d) != nil || !slices.Contains(s.reservadas[d.texto("seccion")], d.texto("campo")) {
		return
	}
	e.Detalle, _ = json.Marshal(map[string]json.RawMessage{"seccion": d["seccion"], "campo": d["campo"]})
}

// Filtros devuelve el catálogo de acciones y todos los usuarios, incluidos los de baja.
func (s *Servicio) Filtros(ctx context.Context) (Filtros, error) {
	us, err := s.usuariosSQL(ctx)
	if err != nil {
		return Filtros{}, err
	}
	return Filtros{Acciones: s.Catalogo(), Usuarios: us}, nil
}
