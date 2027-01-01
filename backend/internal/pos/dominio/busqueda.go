package dominio

import "pos/backend/internal/shared/dinero"

// TipoBusqueda es el tipo de búsqueda por texto de la caja: A, M o B (RF-01, RF-27).
type TipoBusqueda string

// Tipos de búsqueda (los mismos valores que el catálogo).
const (
	BusquedaArticulo   TipoBusqueda = "articulo"
	BusquedaNombre     TipoBusqueda = "nombre"
	BusquedaReferencia TipoBusqueda = "referencia"
)

// FiltroBusqueda es el pedido de búsqueda de la caja.
type FiltroBusqueda struct {
	Tipo  TipoBusqueda
	Texto string
	// TurnoID es el turno abierto (lo pone el servicio): los más vendidos se
	// recalculan al abrir la caja (RF-87).
	TurnoID int64
}

// FilaBusqueda es un producto encontrado por la búsqueda de la caja. Si
// CodigoExacto, el texto era un CODIGO_BARRA de este producto y el pack es
// el de ese código (RF-34); si no, la unidad.
type FilaBusqueda struct {
	ProductoID          int64
	Nombre              string
	Marca               *string
	Tipo                string // NORMAL | PRECIO_LIBRE | PESABLE
	PrecioVentaCentavos *dinero.Centavos
	PrecioKgCentavos    *dinero.Centavos
	EnOferta            *PrecioOferta // nil = sin precio de oferta (propuesta 0130)
	PorCantidad         *PorCantidad  // nil = sin oferta por cantidad (propuesta 0146)
	// PorEscalera es el primer escalón que mejora el precio de hoy (RF-14); nil = no hay.
	PorEscalera        *PorEscalera
	CodigoGenerico     *string
	PLU                *int64
	Referencia         *string
	Codigo             *string
	CodigoExacto       bool
	UnidadesPorPack    int64
	PrecioPackCentavos *dinero.Centavos
	RubroNombre        string
	CategoriaNombre    string
	// T-PC6-04 (RF-19): stock opcional. StockMilesimas vale solo si ControlaStockEfectivo.
	ControlaStockEfectivo bool
	StockMilesimas        dinero.Milesimas
}

// ResultadoBusqueda son las filas (nunca nil) y si había más que el tope.
type ResultadoBusqueda struct {
	Filas  []FilaBusqueda
	HayMas bool
}
