package dominio

import (
	"cmp"
	"errors"
	"slices"

	"pos/backend/internal/shared/dinero"
)

// TicketProductos son los productos distintos de una venta (RF-85 a).
type TicketProductos struct {
	VentaID   int64
	Productos []int64
}

// ConfigCombos son los umbrales de los combos sugeridos (config/combos.json).
type ConfigCombos struct {
	MinimoTickets     int `json:"minimo_tickets"`
	MaximoSugerencias int `json:"maximo_sugerencias"`
	VigenciaDias      int `json:"vigencia_dias"`
	// DiasAnalisis es la ventana de ventas que se mira; 0 = 30.
	DiasAnalisis int `json:"dias_analisis"`
}

// Límites de la ventana de análisis.
const (
	DiasAnalisisPorDefecto = 30
	MinDiasAnalisis        = 7
	MaxDiasAnalisis        = 365
)

// Ventana devuelve los días a mirar: el pedido, o el de la configuración si es 0.
func (c ConfigCombos) Ventana(pedido int) (int, error) {
	if pedido == 0 {
		pedido = c.DiasAnalisis
	}
	if pedido == 0 {
		pedido = DiasAnalisisPorDefecto
	}
	if pedido < MinDiasAnalisis || pedido > MaxDiasAnalisis {
		return 0, datosInvalidos("El período va de 7 a 365 días.")
	}
	return pedido, nil
}

// ConfigCombosPorDefecto devuelve los valores de config/combos.json.
func ConfigCombosPorDefecto() ConfigCombos {
	return ConfigCombos{MinimoTickets: 5, MaximoSugerencias: 20, VigenciaDias: 30, DiasAnalisis: DiasAnalisisPorDefecto}
}

// Validar exige que los tres valores sean mayores que cero.
func (c ConfigCombos) Validar() error {
	if c.MinimoTickets <= 0 || c.MaximoSugerencias <= 0 || c.VigenciaDias <= 0 {
		return errors.New("combos: minimo_tickets, maximo_sugerencias y vigencia_dias tienen que ser mayores a 0")
	}
	if _, err := c.Ventana(0); err != nil {
		return errors.New("combos: dias_analisis tiene que estar entre 7 y 365")
	}
	return nil
}

// GrupoCombo es un par o una terna de productos que se compran juntos. El complemento es el que aparece
// en menos tickets (empate: id mayor); los demás son disparadores, de más a menos tickets y después por id.
type GrupoCombo struct {
	Disparadores        []int64
	Complemento         int64
	TicketsPorProducto  map[int64]int
	TicketsGrupo        int
	TicketsDisparadores int
	FrecuenciaPB        int64 // tickets del grupo × 10000 / tickets con todos los disparadores, truncada
}

type parProductos [2]int64
type ternaProductos [3]int64

// ContarCombos cuenta pares y ternas con al menos minimoTickets tickets (apriori: una terna solo sale
// si sus tres pares llegan al mínimo). Orden: tickets del grupo, frecuencia y tamaño de mayor a menor, y ids.
func ContarCombos(tickets []TicketProductos, minimoTickets int) []GrupoCombo {
	porProducto := map[int64]int{}
	limpios := make([][]int64, 0, len(tickets))
	for _, t := range tickets {
		ps := slices.Clone(t.Productos)
		slices.Sort(ps)
		ps = slices.Compact(ps)
		limpios = append(limpios, ps)
		for _, p := range ps {
			porProducto[p]++
		}
	}
	// Solo los productos frecuentes pueden formar un grupo frecuente.
	frecuentes := make([][]int64, 0, len(limpios))
	pares := map[parProductos]int{}
	for _, ps := range limpios {
		f := make([]int64, 0, len(ps))
		for _, p := range ps {
			if porProducto[p] >= minimoTickets {
				f = append(f, p)
			}
		}
		frecuentes = append(frecuentes, f)
		for i := range f {
			for j := i + 1; j < len(f); j++ {
				pares[parProductos{f[i], f[j]}]++
			}
		}
	}
	parFrecuente := func(a, b int64) bool { return pares[parProductos{a, b}] >= minimoTickets }
	ternas := map[ternaProductos]int{}
	for _, f := range frecuentes {
		for i := range f {
			for j := i + 1; j < len(f); j++ {
				if !parFrecuente(f[i], f[j]) {
					continue
				}
				for k := j + 1; k < len(f); k++ {
					if parFrecuente(f[i], f[k]) && parFrecuente(f[j], f[k]) {
						ternas[ternaProductos{f[i], f[j], f[k]}]++
					}
				}
			}
		}
	}

	var out []GrupoCombo
	for par, n := range pares {
		if n >= minimoTickets {
			out = append(out, armarGrupo(par[:], n, porProducto, pares))
		}
	}
	for terna, n := range ternas {
		if n >= minimoTickets {
			out = append(out, armarGrupo(terna[:], n, porProducto, pares))
		}
	}
	slices.SortFunc(out, func(a, b GrupoCombo) int {
		if c := cmp.Or(cmp.Compare(b.TicketsGrupo, a.TicketsGrupo), cmp.Compare(b.FrecuenciaPB, a.FrecuenciaPB),
			cmp.Compare(len(b.Disparadores), len(a.Disparadores))); c != 0 {
			return c
		}
		if c := slices.Compare(a.Disparadores, b.Disparadores); c != 0 {
			return c
		}
		return cmp.Compare(a.Complemento, b.Complemento)
	})
	return out
}

func armarGrupo(ids []int64, tickets int, porProducto map[int64]int, pares map[parProductos]int) GrupoCombo {
	g := GrupoCombo{TicketsGrupo: tickets, TicketsPorProducto: map[int64]int{}}
	g.Complemento = ids[0]
	for _, id := range ids {
		g.TicketsPorProducto[id] = porProducto[id]
		c := porProducto[g.Complemento]
		if porProducto[id] < c || (porProducto[id] == c && id > g.Complemento) {
			g.Complemento = id
		}
	}
	for _, id := range ids {
		if id != g.Complemento {
			g.Disparadores = append(g.Disparadores, id)
		}
	}
	slices.SortFunc(g.Disparadores, func(a, b int64) int {
		return cmp.Or(cmp.Compare(porProducto[b], porProducto[a]), cmp.Compare(a, b))
	})
	if len(g.Disparadores) == 1 {
		g.TicketsDisparadores = porProducto[g.Disparadores[0]]
	} else {
		a, b := g.Disparadores[0], g.Disparadores[1]
		g.TicketsDisparadores = pares[parProductos{min(a, b), max(a, b)}]
	}
	// Invariante: TicketsDisparadores > 0 (el grupo salió de ContarCombos con al menos un ticket), así que no divide por cero ni desborda.
	pb, _ := dinero.MultiplicarDividirHaciaCero(int64(tickets), 10_000, int64(g.TicketsDisparadores))
	g.FrecuenciaPB = pb
	return g
}
