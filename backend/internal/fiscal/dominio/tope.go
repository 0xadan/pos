package dominio

import (
	"errors"
	"sort"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// NivelTope es el semáforo del tope anual del monotributo (RN-02).
type NivelTope string

const (
	NivelSinTope  NivelTope = "sin_tope"
	NivelNormal   NivelTope = "normal"
	NivelAmarilla NivelTope = "amarilla"
	NivelRoja     NivelTope = "roja"
	NivelSuperado NivelTope = "superado"
)

// TipoProyeccion distingue los resultados de la proyección (RF-70).
type TipoProyeccion string

const (
	ProyeccionMeses    TipoProyeccion = "meses"
	ProyeccionSinDatos TipoProyeccion = "sin_datos"
	ProyeccionSuperado TipoProyeccion = "superado"
	ProyeccionSinTope  TipoProyeccion = "sin_tope"
)

// Proyeccion: meses de 30 días hasta llegar al tope (solo si Tipo = meses).
type Proyeccion struct {
	Tipo  TipoProyeccion
	Meses int64
}

// EstadoTopeCuit es el estado de un CUIT frente a su tope.
type EstadoTopeCuit struct {
	Nivel          NivelTope
	PorcentajePB   dinero.PuntosBasicos
	MargenCentavos dinero.Centavos
	Proyeccion     Proyeccion
}

// EstadoTope calcula nivel, porcentaje, margen y proyección con A = F+P.
func EstadoTope(facturado, enTramite, tope dinero.Centavos, dias int) (EstadoTopeCuit, error) {
	if tope <= 0 {
		return EstadoTopeCuit{Nivel: NivelSinTope, Proyeccion: Proyeccion{Tipo: ProyeccionSinTope}}, nil
	}
	a := facturado + enTramite
	pb, err := dinero.ProporcionPB(a, tope)
	if err != nil {
		return EstadoTopeCuit{}, err
	}
	proy, err := ProyeccionTope(a, tope, dias)
	if err != nil {
		return EstadoTopeCuit{}, err
	}
	return EstadoTopeCuit{
		Nivel:          nivelDe(a, tope),
		PorcentajePB:   pb,
		MargenCentavos: tope - a,
		Proyeccion:     proy,
	}, nil
}

func nivelDe(a, tope dinero.Centavos) NivelTope {
	switch {
	case a >= tope:
		return NivelSuperado
	case esRoja(a, tope):
		return NivelRoja
	case porcentajeAlMenos(a, tope, 80):
		return NivelAmarilla
	}
	return NivelNormal
}

func esRoja(a, tope dinero.Centavos) bool { return porcentajeAlMenos(a, tope, 95) }

// porcentajeAlMenos dice si a ≥ tope·pct/100. Como a es entero, equivale a a ≥ ⌈tope·pct/100⌉, que se calcula con
// MultiplicarDividirHaciaArriba, que multiplica sin perder precisión y con pct ≤ 100 el resultado siempre entra en int64.
// Si de todos modos devolviera error, se responde true: el lado seguro es mostrar el nivel más alto antes que ocultar un aviso.
func porcentajeAlMenos(a, tope dinero.Centavos, pct int64) bool {
	min, err := dinero.MultiplicarDividirHaciaArriba(int64(tope), pct, 100)
	if err != nil {
		return true
	}
	return int64(a) >= min
}

// ProyeccionTope: meses = ⌈(T−A)·días / (A·30)⌉.
func ProyeccionTope(acumulado, tope dinero.Centavos, dias int) (Proyeccion, error) {
	switch {
	case tope <= 0:
		return Proyeccion{Tipo: ProyeccionSinTope}, nil
	case acumulado <= 0 || dias <= 0:
		return Proyeccion{Tipo: ProyeccionSinDatos}, nil
	case acumulado >= tope:
		return Proyeccion{Tipo: ProyeccionSuperado}, nil
	}
	// A·30 puede desbordar int64 con importes enormes: se detecta y se devuelve dinero.ErrDesborde (no se usa aritmética de 128 bits).
	den := int64(acumulado) * 30
	if den/30 != int64(acumulado) {
		return Proyeccion{}, dinero.ErrDesborde
	}
	m, err := dinero.MultiplicarDividirHaciaArriba(int64(tope-acumulado), int64(dias), den)
	if err != nil {
		return Proyeccion{}, err
	}
	return Proyeccion{Tipo: ProyeccionMeses, Meses: m}, nil
}

// CandidatoTope es un CUIT que puede ser sugerido para facturar.
type CandidatoTope struct {
	CUIT                       string
	Facturado, EnTramite, Tope dinero.Centavos
	CertificadoVencido         bool
}

// ElegirSugerido elige el CUIT que se sugiere al cobrar (RF-11, RN-02, RN-16, 10.6 #4; propuesta 0034, ADR 0046).
// Un CUIT se usa hasta acercarse a su tope y después se pasa al otro: entre los que están debajo del 80 % gana el
// más usado (porcentaje del tope), así se sigue llenando el que está en uso; si ninguno está debajo del 80 %, gana
// el de más margen en centavos entre los amarillos, y los rojos (95 % o más) solo si no hay otro. Quedan fuera los
// que no tienen tope, los de certificado vencido y los que llegaron al tope. Empate → menor CUIT.
func ElegirSugerido(cands []CandidatoTope) (string, bool) {
	type el struct {
		cuit   string
		margen dinero.Centavos
		nivel  int // 0 debajo del 80 %, 1 amarillo, 2 rojo
		usoPB  dinero.PuntosBasicos
	}
	var els []el
	for _, c := range cands {
		a := c.Facturado + c.EnTramite
		if c.Tope <= 0 || c.CertificadoVencido || a >= c.Tope {
			continue
		}
		e := el{cuit: c.CUIT, margen: c.Tope - a}
		switch nivelDe(a, c.Tope) {
		case NivelRoja:
			e.nivel = 2
		case NivelAmarilla:
			e.nivel = 1
		default:
			pb, err := dinero.ProporcionPB(a, c.Tope)
			if err != nil {
				e.nivel = 1 // lado seguro: sin porcentaje confiable no se lo trata como «en uso»
			}
			e.usoPB = pb
		}
		els = append(els, e)
	}
	if len(els) == 0 {
		return "", false
	}
	sort.Slice(els, func(i, j int) bool {
		if els[i].nivel != els[j].nivel {
			return els[i].nivel < els[j].nivel
		}
		if els[i].nivel == 0 && els[i].usoPB != els[j].usoPB {
			return els[i].usoPB > els[j].usoPB
		}
		if els[i].nivel > 0 && els[i].margen != els[j].margen {
			return els[i].margen > els[j].margen
		}
		return els[i].cuit < els[j].cuit
	})
	return els[0].cuit, true
}

// VentanaTope devuelve (desdeExclusivo, hasta] en fechas de Buenos Aires.
func VentanaTope(ahora time.Time) (desdeExclusivo, hasta string) {
	y, m, d := ahora.In(zonaBA()).Date()
	ult := time.Date(y-1, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
	if d > ult {
		d = ult
	}
	desde := time.Date(y-1, m, d, 0, 0, 0, 0, time.UTC)
	return desde.Format("2006-01-02"), time.Date(y, m, ahora.In(zonaBA()).Day(), 0, 0, 0, 0, time.UTC).Format("2006-01-02")
}

// TopeMonotributo es una fila de la tabla de topes por categoría.
type TopeMonotributo struct {
	ID                int64
	Categoria         string
	TopeAnualCentavos dinero.Centavos
	VigenciaDesde     string // AAAA-MM-DD
}

// Validar: categoría A-K, tope > 0 y vigencia con fecha ISO válida.
func (t TopeMonotributo) Validar() error {
	if c, ok := NormalizarCategoria(t.Categoria); !ok || c != t.Categoria {
		return errors.New("categoría inválida")
	}
	if t.TopeAnualCentavos <= 0 {
		return errors.New("tope inválido")
	}
	if v, err := time.Parse("2006-01-02", t.VigenciaDesde); err != nil || v.Format("2006-01-02") != t.VigenciaDesde {
		return errors.New("vigencia inválida")
	}
	return nil
}

// TopeVigente: la fila de la categoría con mayor VigenciaDesde <= hoy.
func TopeVigente(topes []TopeMonotributo, categoria, hoy string) (TopeMonotributo, bool) {
	var mejor TopeMonotributo
	ok := false
	for _, t := range topes {
		if t.Categoria != categoria || t.VigenciaDesde > hoy {
			continue
		}
		if !ok || t.VigenciaDesde > mejor.VigenciaDesde {
			mejor, ok = t, true
		}
	}
	return mejor, ok
}

// NormalizarCategoria: trim + mayúscula; válida solo A-K.
func NormalizarCategoria(s string) (string, bool) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) != 1 || s[0] < 'A' || s[0] > 'K' {
		return "", false
	}
	return s, true
}

// RecordatorioTope avisa el vencimiento de la recategorización.
type RecordatorioTope struct{ Vence string }

// Recordatorio: 1/1–5/2 vence el 5/2; 1/7–5/8 vence el 5/8 (fecha de BA).
func Recordatorio(ahora time.Time) (RecordatorioTope, bool) {
	l := ahora.In(zonaBA())
	y, m, d := l.Year(), l.Month(), l.Day()
	switch {
	case m == time.January, m == time.February && d <= 5:
		return RecordatorioTope{Vence: time.Date(y, 2, 5, 0, 0, 0, 0, time.UTC).Format("2006-01-02")}, true
	case m == time.July, m == time.August && d <= 5:
		return RecordatorioTope{Vence: time.Date(y, 8, 5, 0, 0, 0, 0, time.UTC).Format("2006-01-02")}, true
	}
	return RecordatorioTope{}, false
}
