package http

import (
	"net/http"

	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/servidor"
)

// maxMovimientosStock es el tope de renglones por página de movimientos de stock.
const maxMovimientosStock = 200

type movimientoStockSalida struct {
	ID        int64  `json:"id"`
	FechaHora string `json:"fecha_hora"`
	// Tipo: VENTA, DEVOLUCION, COMPRA, COMPRA_ANULADA, MERMA, CONSUMO_INTERNO, AJUSTE o STOCK_INICIAL.
	Tipo                   string  `json:"tipo"`
	DeltaMilesimas         int64   `json:"delta_milesimas"`
	StockAnteriorMilesimas int64   `json:"stock_anterior_milesimas"`
	StockNuevoMilesimas    int64   `json:"stock_nuevo_milesimas"`
	Usuario                string  `json:"usuario"`
	VentaID                *int64  `json:"venta_id"`
	NumeroTicket           *int64  `json:"numero_ticket"`
	CompraID               *int64  `json:"compra_id"`
	CompraNumero           *string `json:"compra_numero"`
	Proveedor              *string `json:"proveedor"`
	MermaID                *int64  `json:"merma_id"`
	Motivo                 *string `json:"motivo"`
}

type movimientosStockSalida struct {
	ProductoID int64  `json:"producto_id"`
	Nombre     string `json:"nombre"`
	Tipo       string `json:"tipo"`
	// StockMilesimas es el de la ficha: null si hoy no controla stock.
	StockMilesimas     *int64                  `json:"stock_milesimas"`
	Movimientos        []movimientoStockSalida `json:"movimientos"`
	SiguienteAntesDeID *int64                  `json:"siguiente_antes_de_id"`
}

// movimientosStock: GET /api/productos/{id}/stock/movimientos?sin_ventas=&antes_de_id=&limite= (RF-19, solo Dueño).
func (m *manejador) movimientosStock(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var f servicio.FiltroMovimientosStock
	if f.SinVentas, ok = booleano(w, r, "sin_ventas"); !ok {
		return
	}
	if f.AntesDeID, ok = enteroParam(w, r, "antes_de_id"); !ok {
		return
	}
	if f.Limite, ok = enteroQuery(w, r, "limite", servicio.LimiteMovimientosStock, 1, maxMovimientosStock); !ok {
		return
	}
	l, err := m.svc.MovimientosStock(r.Context(), id, f)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := movimientosStockSalida{ProductoID: l.Producto.ID, Nombre: l.Producto.Nombre, Tipo: string(l.Producto.Tipo),
		Movimientos: make([]movimientoStockSalida, 0, len(l.Movimientos)), SiguienteAntesDeID: l.SiguienteAntesDeID}
	if l.Producto.ControlaStockEfectivo {
		v := int64(l.Producto.StockMilesimas)
		out.StockMilesimas = &v
	}
	for _, x := range l.Movimientos {
		out.Movimientos = append(out.Movimientos, movimientoStockSalida{ID: x.ID, FechaHora: fecha(x.CreatedAt), Tipo: x.Tipo,
			DeltaMilesimas: int64(x.DeltaMilesimas), StockAnteriorMilesimas: int64(x.StockAnteriorMilesimas), StockNuevoMilesimas: int64(x.StockNuevoMilesimas),
			Usuario: x.Usuario, VentaID: x.VentaID, NumeroTicket: x.NumeroTicket, CompraID: x.CompraID, CompraNumero: x.CompraNumero,
			Proveedor: x.Proveedor, MermaID: x.MermaID, Motivo: x.Motivo})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}
