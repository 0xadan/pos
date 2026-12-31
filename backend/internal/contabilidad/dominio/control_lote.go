package dominio

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

// NotaControlLoteMax es el largo máximo de la nota de un lote, en caracteres (RN-22).
const NotaControlLoteMax = 200

// Errores del control de un lote.
var (
	ErrLoteNoExiste = &Error{CodigoNoExiste, "Ese lote no existe."}
	// ErrLoteCambio: los cierres que vio el Dueño ya no son todos los del lote.
	ErrLoteCambio = &Error{"lote_cambio", "Ese lote cambió mientras lo controlabas. Revisá la suma de nuevo."}
)

// CierreLote es lo que un Cierre Z guardó de un lote (CONCILIACION_LOTE). Con ConciliacionID 0 es un turno en el que las
// anulaciones dejaron el lote en cero o menos: el Z no lo concilia (RN-22), pero cuenta para la suma.
type CierreLote struct {
	ConciliacionID    int64
	TurnoID           int64
	Orden             int64 // posición del turno entre todos: dos seguidos difieren en 1
	CuentaCobroID     int64
	CuentaNombre      string
	Lote              string
	CantidadPagos     int
	EsperadoCentavos  dinero.Centavos
	DeclaradoCentavos *dinero.Centavos // lo anotado en el Z; nil = nada
	Cierre            time.Time
	AnuladosDe        []int64 // turnos de los cobros que se anularon en este
}

func (c CierreLote) coincide() bool {
	return c.DeclaradoCentavos != nil && *c.DeclaradoCentavos == c.EsperadoCentavos
}

// ControlLote es un control del lote contra la liquidación (CONTROL_LOTE); vale el último.
type ControlLote struct {
	ID                 int64
	CuentaCobroID      int64
	Lote               string
	EsperadoCentavos   dinero.Centavos
	DeclaradoCentavos  dinero.Centavos // total de ventas de la liquidación, antes de descuentos
	DiferenciaCentavos dinero.Centavos // declarado − esperado
	Cerrado            bool            // coincide o se cerró con nota
	Nota               string
	UsuarioID          int64
	UsuarioNombre      string
	CreatedAt          time.Time
	Conciliaciones     []int64 // los cierres que abarca
}

// LoteTarjeta es un renglón de «Lotes de tarjeta»: el mismo lote de una cuenta en turnos seguidos (RN-22).
type LoteTarjeta struct {
	CuentaCobroID      int64
	CuentaNombre       string
	Lote               string
	Cierres            []CierreLote // del más viejo al más nuevo
	CantidadPagos      int
	EsperadoCentavos   dinero.Centavos  // los cierres más AnuladoOtroTurnoCentavos
	DeclaradoCentavos  *dinero.Centavos // el del último control o, sin control, lo anotado en los Z
	DiferenciaCentavos *dinero.Centavos
	Control            *ControlLote // el último; si no abarca todos los cierres, ya no vale
	PorControlar       bool
	Desde              time.Time // el cierre más viejo sin controlar
	// AnuladoOtroTurnoCentavos es el neto, cero o negativo, de los turnos que anularon o devolvieron cobros del lote y no
	// lo conciliaron.
	AnuladoOtroTurnoCentavos dinero.Centavos
	anuladoEn                time.Time // el cierre del último de esos turnos
}

// ControlVigente dice si el último control abarca todos los cierres del lote y si la suma sigue siendo la que se controló.
func (l LoteTarjeta) ControlVigente() bool {
	return l.Control != nil && len(l.Control.Conciliaciones) == len(l.Cierres) && l.Control.EsperadoCentavos == l.EsperadoCentavos
}

// LotesTarjeta es la pantalla «Lotes de tarjeta».
type LotesTarjeta struct {
	HuboLotes    bool // alguna vez se cobró con una terminal a mano
	PorControlar []LoteTarjeta
	Controlados  []LoteTarjeta
}

// JuntarLotes arma un renglón por lote y cuenta, uniendo los cierres de turnos seguidos y el turno de cada cobro anulado con
// el que lo anuló, y decide cuáles falta controlar. Un lote con todo anulado no tiene nada que controlar y no aparece.
// Los controles pueden venir en cualquier orden.
func JuntarLotes(cierres []CierreLote, controles []ControlLote) []LoteTarjeta {
	ultimo := map[int64]*ControlLote{} // por cierre
	for i := range controles {
		for _, id := range controles[i].Conciliaciones {
			if u := ultimo[id]; u == nil || controles[i].ID > u.ID {
				ultimo[id] = &controles[i]
			}
		}
	}
	cierres = slices.Clone(cierres)
	slices.SortFunc(cierres, func(a, b CierreLote) int {
		return cmp.Or(cmp.Compare(a.CuentaCobroID, b.CuentaCobroID), strings.Compare(a.Lote, b.Lote), cmp.Compare(a.Orden, b.Orden))
	})
	out := []LoteTarjeta{}
	renglon := map[int]int{} // por el primer cierre del grupo
	for i, g := range gruposDeCierres(cierres) {
		c := cierres[i]
		n, hay := renglon[g]
		if !hay {
			n = len(out)
			renglon[g] = n
			out = append(out, LoteTarjeta{CuentaCobroID: c.CuentaCobroID, CuentaNombre: c.CuentaNombre, Lote: c.Lote})
		}
		l := &out[n]
		l.CantidadPagos += c.CantidadPagos
		l.EsperadoCentavos += c.EsperadoCentavos
		if c.ConciliacionID == 0 {
			l.AnuladoOtroTurnoCentavos += c.EsperadoCentavos
			l.anuladoEn = c.Cierre
			continue
		}
		l.Cierres = append(l.Cierres, c)
		if u := ultimo[c.ConciliacionID]; u != nil && (l.Control == nil || u.ID > l.Control.ID) {
			l.Control = u
		}
	}
	out = slices.DeleteFunc(out, func(l LoteTarjeta) bool { return len(l.Cierres) == 0 || l.EsperadoCentavos <= 0 })
	for i := range out {
		out[i].resolver()
	}
	slices.SortStableFunc(out, func(a, b LoteTarjeta) int { return a.Desde.Compare(b.Desde) })
	return out
}

// gruposDeCierres dice, para cada cierre (ordenados por cuenta, lote y turno), cuál es el primero de su renglón.
func gruposDeCierres(cierres []CierreLote) []int {
	grupo := make([]int, len(cierres))
	unir := func(a, b int) {
		a, b = grupo[a], grupo[b]
		for i := range grupo {
			if grupo[i] == max(a, b) {
				grupo[i] = min(a, b)
			}
		}
	}
	type clave struct {
		cuenta, turno int64
		lote          string
	}
	donde := map[clave]int{}
	for i, c := range cierres {
		grupo[i] = i
		donde[clave{c.CuentaCobroID, c.TurnoID, c.Lote}] = i
		if i > 0 && c.CuentaCobroID == cierres[i-1].CuentaCobroID && c.Lote == cierres[i-1].Lote && c.Orden == cierres[i-1].Orden+1 {
			grupo[i] = grupo[i-1]
		}
	}
	for i, c := range cierres {
		for _, turno := range c.AnuladosDe {
			if j, ok := donde[clave{c.CuentaCobroID, turno, c.Lote}]; ok {
				unir(i, j)
			}
		}
	}
	return grupo
}

func (l *LoteTarjeta) resolver() {
	pendientes := l.Cierres
	switch {
	case l.ControlVigente():
		l.DeclaradoCentavos, l.PorControlar = &l.Control.DeclaradoCentavos, !l.Control.Cerrado
	case l.Control != nil: // entró otro cierre o se anuló un cobro: hay que controlar la suma nueva
		l.PorControlar = true
		// Cerrado, los días cuentan desde lo que entró después; si quedó con diferencia, siguen desde los cierres que abarcaba.
		pendientes = slices.DeleteFunc(slices.Clone(l.Cierres), func(c CierreLote) bool {
			return slices.Contains(l.Control.Conciliaciones, c.ConciliacionID) == l.Control.Cerrado
		})
	default:
		var suma dinero.Centavos
		for _, c := range l.Cierres {
			if c.DeclaradoCentavos == nil {
				l.PorControlar = true
				break
			}
			suma += *c.DeclaradoCentavos
		}
		if !l.PorControlar {
			l.DeclaradoCentavos, l.PorControlar = &suma, suma != l.EsperadoCentavos
		}
	}
	if l.DeclaradoCentavos != nil {
		d := Diferencia(*l.DeclaradoCentavos, l.EsperadoCentavos)
		l.DiferenciaCentavos = &d
	}
	i := slices.IndexFunc(pendientes, func(c CierreLote) bool { return !c.coincide() })
	switch {
	case i >= 0:
		l.Desde = pendientes[i].Cierre
	case !l.anuladoEn.IsZero(): // los cierres coincidían: lo que cambió la suma es la anulación
		l.Desde = l.anuladoEn
	case len(pendientes) > 0:
		l.Desde = pendientes[0].Cierre
	default:
		l.Desde = l.Cierres[0].Cierre
	}
}

// PedidoControlLote es lo que manda el Dueño para controlar un lote.
type PedidoControlLote struct {
	Conciliaciones      []int64 // todos los cierres del lote que vio
	DeclaradoCentavos   dinero.Centavos
	CerrarConDiferencia bool
	Nota                string
}

// ResultadoControlLote es el lote después de controlarlo.
type ResultadoControlLote struct {
	Lote     LoteTarjeta
	Repetido bool // el mismo control ya estaba guardado
}

// NuevoControl valida el pedido y arma el control del lote (RN-22). Falta quién y cuándo.
func NuevoControl(l LoteTarjeta, p PedidoControlLote) (ControlLote, error) {
	if p.DeclaradoCentavos < 0 || p.DeclaradoCentavos > dinero.MaxImporteCentavos {
		return ControlLote{}, DatosInvalidos("El total del lote tiene que estar entre $0 y $100.000.000.")
	}
	nota := strings.TrimSpace(p.Nota)
	if utf8.RuneCountInString(nota) > NotaControlLoteMax {
		return ControlLote{}, DatosInvalidos(fmt.Sprintf("La nota puede tener hasta %d letras.", NotaControlLoteMax))
	}
	dif := Diferencia(p.DeclaradoCentavos, l.EsperadoCentavos)
	if dif != 0 && p.CerrarConDiferencia && nota == "" {
		return ControlLote{}, DatosInvalidos("Escribí por qué no coincide.")
	}
	c := ControlLote{CuentaCobroID: l.CuentaCobroID, Lote: l.Lote, EsperadoCentavos: l.EsperadoCentavos,
		DeclaradoCentavos: p.DeclaradoCentavos, DiferenciaCentavos: dif, Cerrado: dif == 0 || p.CerrarConDiferencia, Nota: nota}
	for _, x := range l.Cierres {
		c.Conciliaciones = append(c.Conciliaciones, x.ConciliacionID)
	}
	return c, nil
}

// EsElMismo dice si el control anotaría lo mismo que otro ya guardado sobre los mismos cierres.
func (c ControlLote) EsElMismo(o ControlLote) bool {
	return c.DeclaradoCentavos == o.DeclaradoCentavos && c.Cerrado == o.Cerrado && c.Nota == o.Nota &&
		slices.Equal(slices.Sorted(slices.Values(c.Conciliaciones)), slices.Sorted(slices.Values(o.Conciliaciones)))
}

// AvisoLotes avisa de los lotes que llevan más de esos días sin controlar (RF-75).
func AvisoLotes(lotes []LoteTarjeta, dias int, ahora time.Time) *Aviso {
	n := 0
	for _, l := range lotes {
		if l.PorControlar && ahora.Sub(l.Desde) > time.Duration(dias)*24*time.Hour {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	texto := fmt.Sprintf("%d lotes de tarjeta sin controlar.", n)
	if n == 1 {
		texto = "1 lote de tarjeta sin controlar."
	}
	return &Aviso{CodigoLotesSinControlar, NivelAdvertencia, texto, map[string]any{"cantidad": n}}
}
