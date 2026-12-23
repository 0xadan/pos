package dominio

import (
	"slices"
	"time"

	"pos/backend/internal/shared/dinero"
)

// HistoriaCostos junta lo que pudo fijar el costo de unos productos relacionados por sus grupos de precio (RF-93).
// Sirve para saber qué costo queda al anular una compra (RF-65).
type HistoriaCostos struct {
	Membresias []MembresiaGrupo
	Compras    []CostoDeCompra
	Cambios    map[int64][]CambioDeCosto // por producto, del más viejo al más nuevo
	Actual     map[int64]dinero.Centavos
}

// MembresiaGrupo: el producto estuvo en el grupo en [Desde, Hasta). Hasta en cero = sigue.
type MembresiaGrupo struct {
	ProductoID, GrupoID int64
	Desde, Hasta        time.Time
}

func (m MembresiaGrupo) en(t time.Time) bool {
	return !t.Before(m.Desde) && (m.Hasta.IsZero() || t.Before(m.Hasta))
}

// CostoDeCompra es el costo que puso un renglón de una compra.
type CostoDeCompra struct {
	CompraID, RenglonID, ProductoID int64
	Costo                           dinero.Centavos
	En                              time.Time
	Anulada                         bool
}

// CambioDeCosto es una fila del historial. DeCompra: la dejó una compra o su anulación, no una persona.
type CambioDeCosto struct {
	Anterior, Nuevo dinero.Centavos
	En              time.Time
	DeCompra        bool
}

func (h HistoriaCostos) grupoEn(producto int64, t time.Time) int64 {
	for _, m := range h.Membresias {
		if m.ProductoID == producto && m.en(t) {
			return m.GrupoID
		}
	}
	return 0
}

// ingreso busca la última vez, hasta t, que el producto entró a un grupo que ya tenía otro producto (y copió su
// costo), y ese otro producto.
func (h HistoriaCostos) ingreso(producto int64, t time.Time) (cuando time.Time, hermano int64) {
	for _, m := range h.Membresias {
		if m.ProductoID != producto || m.Desde.After(t) || m.Desde.Before(cuando) {
			continue
		}
		for _, o := range h.Membresias {
			if o.GrupoID == m.GrupoID && o.ProductoID != producto && o.Desde.Before(m.Desde) && o.en(m.Desde) {
				cuando, hermano = m.Desde, o.ProductoID
				break
			}
		}
	}
	return cuando, hermano
}

// costoEn reconstruye el costo del producto en t: el último que puso una compra que cuenta (suya o de quien estaba
// en su grupo en ese momento) o un cambio a mano; si no hubo ninguno desde que entró al grupo, el que tenía el grupo.
func (h HistoriaCostos) costoEn(producto int64, t time.Time, cuenta func(CostoDeCompra) bool) dinero.Centavos {
	desde, hermano := h.ingreso(producto, t)
	vale := func(en time.Time) bool { return !en.After(t) && (hermano == 0 || en.After(desde)) }
	var (
		costo   dinero.Centavos
		cuando  time.Time
		renglon int64
		hay     bool
	)
	for _, c := range h.Compras {
		if c.Costo <= 0 || !vale(c.En) || !cuenta(c) {
			continue
		}
		if g := h.grupoEn(producto, c.En); c.ProductoID != producto && (g == 0 || g != h.grupoEn(c.ProductoID, c.En)) {
			continue
		}
		if !hay || c.En.After(cuando) || (c.En.Equal(cuando) && c.RenglonID > renglon) {
			costo, cuando, renglon, hay = c.Costo, c.En, c.RenglonID, true
		}
	}
	propios := h.Cambios[producto]
	for _, c := range propios {
		if !c.DeCompra && vale(c.En) && (!hay || !c.En.Before(cuando)) {
			costo, cuando, hay = c.Nuevo, c.En, true
		}
	}
	switch {
	case hay:
		return costo
	case hermano != 0:
		return h.costoEn(hermano, desde, cuenta) // siempre hacia atrás: el hermano entró antes
	case len(propios) > 0:
		return propios[0].Anterior
	default:
		return h.Actual[producto]
	}
}

// CostoSinCompra devuelve el costo que tendría el producto sin la compra; nil si no cambia nada, o si su costo de
// hoy no se explica con esta historia (no se pisa lo que no se entiende).
func (h HistoriaCostos) CostoSinCompra(producto, compraID int64, ahora time.Time) *dinero.Centavos {
	con := h.costoEn(producto, ahora, func(c CostoDeCompra) bool { return !c.Anulada || c.CompraID == compraID })
	sin := h.costoEn(producto, ahora, func(c CostoDeCompra) bool { return !c.Anulada && c.CompraID != compraID })
	if con == sin || con != h.Actual[producto] {
		return nil
	}
	return &sin
}

// CostoRepuesto es un costo a reponer. Con el producto en un grupo, vale para todo el grupo.
type CostoRepuesto struct {
	ProductoID int64
	Costo      dinero.Centavos
}

// SinCompra lista qué costos reponer al anular una compra de esos productos. De cada grupo decide un solo producto: el
// que está hace más tiempo o, si entraron juntos, el comprado.
func (h HistoriaCostos) SinCompra(compraID int64, comprados []int64, ahora time.Time) []CostoRepuesto {
	type candidato struct {
		id, grupo int64
		desde     time.Time
	}
	var todos []candidato
	for id := range h.Actual {
		c := candidato{id: id}
		for _, m := range h.Membresias {
			if m.ProductoID == id && m.en(ahora) {
				c.grupo, c.desde = m.GrupoID, m.Desde
			}
		}
		todos = append(todos, c)
	}
	slices.SortFunc(todos, func(a, b candidato) int {
		if d := a.desde.Compare(b.desde); d != 0 {
			return d
		}
		if x, y := slices.Contains(comprados, a.id), slices.Contains(comprados, b.id); x != y {
			if x {
				return -1
			}
			return 1
		}
		return int(a.id - b.id)
	})
	var out []CostoRepuesto
	hechos := map[int64]bool{}
	for _, c := range todos {
		if c.grupo != 0 && hechos[c.grupo] {
			continue
		}
		hechos[c.grupo] = true
		if v := h.CostoSinCompra(c.id, compraID, ahora); v != nil {
			out = append(out, CostoRepuesto{ProductoID: c.id, Costo: *v})
		}
	}
	return out
}
