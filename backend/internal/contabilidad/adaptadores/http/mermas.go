package http

import (
	"net/http"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

type mermaSalida struct {
	ID                    int64  `json:"id"`
	ProductoID            int64  `json:"producto_id"`
	Producto              string `json:"producto"`
	Pesable               bool   `json:"pesable"`
	Tipo                  string `json:"tipo"`
	CantidadMilesimas     int64  `json:"cantidad_milesimas"`
	CostoUnitarioCentavos int64  `json:"costo_unitario_centavos"`
	CostoCentavos         int64  `json:"costo_centavos"`
	CostoReal             bool   `json:"costo_real"`
	Motivo                string `json:"motivo"`
	Usuario               string `json:"usuario"`
	FechaHora             string `json:"fecha_hora"`
}

func (m *manejador) salidaMerma(w http.ResponseWriter, r *http.Request, x dominio.MermaConsumo) (mermaSalida, bool) {
	c, err := x.Costo()
	if err != nil {
		m.responderFallo(w, r, err)
		return mermaSalida{}, false
	}
	return mermaSalida{ID: x.ID, ProductoID: x.ProductoID, Producto: x.Producto, Pesable: x.Pesable, Tipo: string(x.Tipo),
		CantidadMilesimas: int64(x.Cantidad), CostoUnitarioCentavos: int64(x.CostoUnitario), CostoCentavos: int64(c),
		CostoReal: x.CostoReal, Motivo: x.Motivo, Usuario: x.Usuario, FechaHora: db.Fecha(x.FechaHora)}, true
}

// registrarMerma: POST /api/mermas {"producto_id","tipo":"MERMA|CONSUMO_INTERNO","cantidad_milesimas","motivo"} → 201 (RF-51).
func (m *manejador) registrarMerma(w http.ResponseWriter, r *http.Request) {
	var e struct {
		ProductoID        int64  `json:"producto_id"`
		Tipo              string `json:"tipo"`
		CantidadMilesimas int64  `json:"cantidad_milesimas"`
		Motivo            string `json:"motivo"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.ErrProductoMerma)
		return
	}
	tipo, err := dominio.ParsearTipoMerma(e.Tipo)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	x, err := m.svc.RegistrarMerma(r.Context(), dominio.PedidoMerma{ProductoID: e.ProductoID, Tipo: tipo,
		Cantidad: dinero.Milesimas(e.CantidadMilesimas), Motivo: e.Motivo})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	if s, ok := m.salidaMerma(w, r, x); ok {
		servidor.ResponderJSON(w, http.StatusCreated, s)
	}
}

// listarMermas: GET /api/mermas?desde=AAAA-MM-DD&hasta=AAAA-MM-DD → bajas y resumen del período (RF-51, CP-15).
func (m *manejador) listarMermas(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lista, res, err := m.svc.ListarMermas(r.Context(), q.Get("desde"), q.Get("hasta"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	type porProducto struct {
		ProductoID        int64  `json:"producto_id"`
		Producto          string `json:"producto"`
		Pesable           bool   `json:"pesable"`
		Tipo              string `json:"tipo"`
		CantidadMilesimas int64  `json:"cantidad_milesimas"`
		CostoCentavos     int64  `json:"costo_centavos"`
	}
	salida := struct {
		Desde         string        `json:"desde"`
		Hasta         string        `json:"hasta"`
		Mermas        []mermaSalida `json:"mermas"`
		CostoMerma    int64         `json:"costo_merma_centavos"`
		CostoConsumo  int64         `json:"costo_consumo_centavos"`
		CostoTotal    int64         `json:"costo_total_centavos"`
		CostoEstimado bool          `json:"costo_estimado"`
		PorProducto   []porProducto `json:"por_producto"`
	}{Desde: res.Desde, Hasta: res.Hasta, Mermas: make([]mermaSalida, 0, len(lista)),
		CostoMerma: int64(res.CostoMerma), CostoConsumo: int64(res.CostoConsumo), CostoTotal: int64(res.CostoTotal),
		CostoEstimado: res.CostoEstimado, PorProducto: make([]porProducto, 0, len(res.PorProducto))}
	for _, x := range lista {
		s, ok := m.salidaMerma(w, r, x)
		if !ok {
			return
		}
		salida.Mermas = append(salida.Mermas, s)
	}
	for _, p := range res.PorProducto {
		salida.PorProducto = append(salida.PorProducto, porProducto{p.ProductoID, p.Producto, p.Pesable, string(p.Tipo), int64(p.Cantidad), int64(p.Costo)})
	}
	servidor.ResponderJSON(w, http.StatusOK, salida)
}
