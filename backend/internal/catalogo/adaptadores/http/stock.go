package http

import (
	"net/http"

	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// Ajuste manual del stock (T-PC6-04, RF-19, RN-05): solo el Dueño verificado, sin PIN y con auditoría.

type ajusteStockEntrada struct {
	ClaveSolicitud         string `json:"clave_solicitud"`
	StockAnteriorMilesimas int64  `json:"stock_anterior_milesimas"`
	StockNuevoMilesimas    int64  `json:"stock_nuevo_milesimas"`
	Motivo                 string `json:"motivo"`
}

type ajusteStockSalida struct {
	MovimientoID           int64  `json:"movimiento_id"`
	ProductoID             int64  `json:"producto_id"`
	StockAnteriorMilesimas int64  `json:"stock_anterior_milesimas"`
	StockNuevoMilesimas    int64  `json:"stock_nuevo_milesimas"`
	DeltaMilesimas         int64  `json:"delta_milesimas"`
	Motivo                 string `json:"motivo"`
	CreatedAt              string `json:"created_at"`
}

func (m *manejador) ajustarStock(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e ajusteStockEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	mov, nuevo, err := m.svc.AjustarStock(r.Context(), id, servicio.PedidoAjusteStock{
		ClaveSolicitud: e.ClaveSolicitud, StockAnteriorMilesimas: dinero.Milesimas(e.StockAnteriorMilesimas),
		StockNuevoMilesimas: dinero.Milesimas(e.StockNuevoMilesimas), Motivo: e.Motivo})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusOK
	if nuevo {
		estado = http.StatusCreated
	}
	servidor.ResponderJSON(w, estado, ajusteStockSalida{
		MovimientoID: mov.ID, ProductoID: mov.ProductoID, StockAnteriorMilesimas: int64(mov.StockAnteriorMilesimas),
		StockNuevoMilesimas: int64(mov.StockNuevoMilesimas), DeltaMilesimas: int64(mov.DeltaMilesimas),
		Motivo: mov.Motivo, CreatedAt: fecha(mov.CreatedAt)})
}
