package dominio

import (
	"cmp"
	"slices"
	"time"
)

// TipoProducto es producto.tipo (7.2).
type TipoProducto string

// Tipos de producto.
const (
	TipoNormal      TipoProducto = "NORMAL"
	TipoPrecioLibre TipoProducto = "PRECIO_LIBRE"
	TipoPesable     TipoProducto = "PESABLE"
)

// Candidato es un producto del catálogo tal como lo lee el adaptador. El
// dominio decide si es elegible (opción C del Dueño).
type Candidato struct {
	ProductoID     int64
	Tipo           TipoProducto
	CodigoGenerico *string // PRECIO_LIBRE
	PLU            *int64  // PESABLE
	Activo         bool
	ConCodigoBarra bool // tiene filas en codigo_barra
}

// elegible: activo y genérico, pesable o NORMAL sin código de barras (RF-63, opción C).
func (c Candidato) elegible() bool {
	if !c.Activo {
		return false
	}
	switch c.Tipo {
	case TipoPrecioLibre, TipoPesable:
		return true
	case TipoNormal:
		return !c.ConCodigoBarra
	default:
		return false
	}
}

// VentaProducto es una línea de venta del producto, sin agrupar.
type VentaProducto struct {
	VentaID    int64
	ProductoID int64
	Fecha      time.Time
}

// MasUsado es una posición de la lista (1..n).
type MasUsado struct {
	Posicion   int
	ProductoID int64
}

// ProductoMasUsado es una posición de la lista con los datos de hoy del
// producto (el snapshot guarda solo el producto).
type ProductoMasUsado struct {
	Posicion       int
	ProductoID     int64
	Nombre         string
	Tipo           TipoProducto
	CodigoGenerico *string
	PLU            *int64
	Activo         bool
}

// MasUsadosTurno es la lista fijada al abrir el turno.
type MasUsadosTurno struct {
	TurnoID   int64
	Productos []ProductoMasUsado
}

// ranking acumula los tickets distintos y la última venta de un producto.
type ranking struct {
	productoID int64
	tickets    int
	ultima     time.Time
}

// CalcularMasUsados arma la lista de Más usados (RF-63):
//   - solo elegibles (opción C): activos PRECIO_LIBRE, PESABLE y NORMAL sin
//     código de barras; las ventas de otros productos no ocupan lugar;
//   - ranking por tickets distintos desc, última venta desc, ProductoID asc;
//   - hasta cantidad; si faltan, completa con genéricos por código y después
//     pesables por PLU (RF-28, RF-59), sin repetir;
//   - posiciones 1..n.
//
// La ventana de fechas la aplica quien llama.
func CalcularMasUsados(candidatos []Candidato, ventas []VentaProducto, cantidad int) []MasUsado {
	if cantidad <= 0 {
		return nil
	}
	elegibles := make(map[int64]Candidato, len(candidatos))
	for _, c := range candidatos {
		if c.elegible() {
			elegibles[c.ProductoID] = c
		}
	}

	porProducto := map[int64]*ranking{}
	vistos := map[[2]int64]bool{} // (producto, venta)
	for _, v := range ventas {
		if _, ok := elegibles[v.ProductoID]; !ok {
			continue
		}
		r := porProducto[v.ProductoID]
		if r == nil {
			r = &ranking{productoID: v.ProductoID, ultima: v.Fecha}
			porProducto[v.ProductoID] = r
		}
		if k := [2]int64{v.ProductoID, v.VentaID}; !vistos[k] {
			vistos[k] = true
			r.tickets++
		}
		if v.Fecha.After(r.ultima) {
			r.ultima = v.Fecha
		}
	}
	rankeados := make([]*ranking, 0, len(porProducto))
	for _, r := range porProducto {
		rankeados = append(rankeados, r)
	}
	slices.SortFunc(rankeados, func(a, b *ranking) int {
		if c := cmp.Compare(b.tickets, a.tickets); c != 0 {
			return c
		}
		if c := b.ultima.Compare(a.ultima); c != 0 {
			return c
		}
		return cmp.Compare(a.productoID, b.productoID)
	})

	out := make([]MasUsado, 0, cantidad)
	usados := map[int64]bool{}
	agregar := func(id int64) {
		if len(out) < cantidad && !usados[id] {
			usados[id] = true
			out = append(out, MasUsado{Posicion: len(out) + 1, ProductoID: id})
		}
	}
	for _, r := range rankeados {
		agregar(r.productoID)
	}

	// Relleno: genéricos por código, después pesables por PLU.
	var genericos, pesables []Candidato
	for _, c := range elegibles {
		switch {
		case c.Tipo == TipoPrecioLibre && c.CodigoGenerico != nil:
			genericos = append(genericos, c)
		case c.Tipo == TipoPesable && c.PLU != nil:
			pesables = append(pesables, c)
		}
	}
	slices.SortFunc(genericos, func(a, b Candidato) int {
		if c := cmp.Compare(*a.CodigoGenerico, *b.CodigoGenerico); c != 0 {
			return c
		}
		return cmp.Compare(a.ProductoID, b.ProductoID)
	})
	slices.SortFunc(pesables, func(a, b Candidato) int {
		if c := cmp.Compare(*a.PLU, *b.PLU); c != 0 {
			return c
		}
		return cmp.Compare(a.ProductoID, b.ProductoID)
	})
	for _, c := range genericos {
		agregar(c.ProductoID)
	}
	for _, c := range pesables {
		agregar(c.ProductoID)
	}
	return out
}
