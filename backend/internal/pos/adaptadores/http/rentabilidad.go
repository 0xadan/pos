package http

import (
	"net/http"
	"strconv"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/servidor"
)

// T-PC5-06 (RF-22, RN-26): GET /api/informes/rentabilidad y GET /api/informes/mapa-productos. Solo Dueño.

type importesSalida struct {
	MontoCentavos    int64 `json:"monto_centavos"`
	CostoCentavos    int64 `json:"costo_centavos"`
	GananciaCentavos int64 `json:"ganancia_centavos"`
	ComisionCentavos int64 `json:"comision_centavos"`
	NetaCentavos     int64 `json:"neta_centavos"`
}

func importes(i dominio.ImportesRentabilidad) importesSalida {
	return importesSalida{int64(i.MontoCentavos), int64(i.CostoCentavos), int64(i.GananciaCentavos), int64(i.ComisionCentavos), int64(i.NetaCentavos)}
}

func tipoGanancia(i dominio.ImportesRentabilidad) string {
	if i.GananciaEstimada {
		return "estimada"
	}
	return "real"
}

func tipoComision(i dominio.ImportesRentabilidad) string {
	switch {
	case !i.TuvoPagosDigitales:
		return "ninguna"
	case i.ComisionEstimada:
		return "estimada"
	}
	return "real"
}

type productoRentSalida struct {
	ProductoID        *int64 `json:"producto_id"`
	Nombre            string `json:"nombre"`
	CantidadMilesimas int64  `json:"cantidad_milesimas"`
	Unidad            string `json:"unidad"`
	importesSalida
	GananciaTipo string `json:"ganancia_tipo"`
	ComisionTipo string `json:"comision_tipo"`
}

type rubroRentSalida struct {
	RubroID *int64 `json:"rubro_id"`
	Nombre  string `json:"nombre"`
	importesSalida
	GananciaTipo string `json:"ganancia_tipo"`
	ComisionTipo string `json:"comision_tipo"`
}

type avisoComisionSalida struct {
	CuentaCobroID int64  `json:"cuenta_cobro_id"`
	Cuenta        string `json:"cuenta"`
	Medio         string `json:"medio"`
	Cuotas        *int   `json:"cuotas"`
	Mensaje       string `json:"mensaje"`
}

func avisosComision(av []dominio.AvisoComision) []avisoComisionSalida {
	out := []avisoComisionSalida{}
	for _, a := range av {
		out = append(out, avisoComisionSalida{a.CuentaCobroID, a.Cuenta, string(a.Medio), a.Cuotas, a.Mensaje})
	}
	return out
}

func (m *manejador) rentabilidad(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := m.svc.Rentabilidad(r.Context(), q.Get("desde"), q.Get("hasta"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	productos, rubros := []productoRentSalida{}, []rubroRentSalida{}
	for _, p := range res.Productos {
		productos = append(productos, productoRentSalida{p.ProductoID, p.Nombre, int64(p.CantidadMilesimas), p.Unidad,
			importes(p.ImportesRentabilidad), tipoGanancia(p.ImportesRentabilidad), tipoComision(p.ImportesRentabilidad)})
	}
	for _, p := range res.Rubros {
		rubros = append(rubros, rubroRentSalida{p.RubroID, p.Nombre, importes(p.ImportesRentabilidad),
			tipoGanancia(p.ImportesRentabilidad), tipoComision(p.ImportesRentabilidad)})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"desde": res.Desde, "hasta": res.Hasta, "totales": importes(res.Totales),
		"productos": productos, "rubros": rubros,
		"comisiones_aparte": map[string]int64{
			"cuenta_corriente_centavos":     int64(res.CuentaCorrienteCentavos),
			"cobros_recibidos_centavos":     int64(res.CobrosRecibidosCentavos),
			"ventas_sin_productos_centavos": int64(res.VentasSinProductosCentavos),
		},
		"avisos": avisosComision(res.Avisos),
	})
}

type productoMapaSalida struct {
	ProductoID             int64  `json:"producto_id"`
	Nombre                 string `json:"nombre"`
	Categoria              string `json:"categoria"`
	Tickets                int    `json:"tickets"`
	MontoCentavos          int64  `json:"monto_centavos"`
	NetaCentavos           int64  `json:"neta_centavos"`
	MargenNetoPB           int64  `json:"margen_neto_pb"`
	TicketPromedioCentavos int64  `json:"ticket_promedio_centavos"`
	// Ganancia bruta ÷ costo (como la ficha); null sin costo. La categoría se sigue calculando con margen_neto_pb.
	MargenSobreCostoPB *int64 `json:"margen_sobre_costo_pb"`
	GananciaTipo       string `json:"ganancia_tipo"`
	ComisionTipo       string `json:"comision_tipo"`
	// RF-22, T-PC6-04: capital parado de los Inmovilizados con control de stock (null sin dato) y si es estimado (RN-17).
	CapitalParadoCentavos *int64 `json:"capital_parado_centavos"`
	CapitalEstimado       bool   `json:"capital_estimado"`
	// Lo vendido en el período y el stock (null sin control de stock).
	CantidadMilesimas int64  `json:"cantidad_milesimas"`
	Unidad            string `json:"unidad"`
	StockMilesimas    *int64 `json:"stock_milesimas"`
}

func (m *manejador) mapaProductos(w http.ResponseWriter, r *http.Request) {
	dias, err := strconv.Atoi(r.URL.Query().Get("dias"))
	if err != nil {
		dias = 0
	}
	res, err := m.svc.MapaProductos(r.Context(), dias)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	productos := []productoMapaSalida{}
	for _, p := range res.Productos {
		imp := dominio.ImportesRentabilidad{GananciaEstimada: p.GananciaEstimada, ComisionEstimada: p.ComisionEstimada, TuvoPagosDigitales: p.ConPagosDigitales}
		productos = append(productos, productoMapaSalida{p.ProductoID, p.Nombre, string(p.Categoria), p.Tickets,
			int64(p.MontoCentavos), int64(p.NetaCentavos), int64(p.MargenNetoPB), int64(p.TicketPromedioCentavos),
			(*int64)(p.MargenSobreCostoPB), tipoGanancia(imp), tipoComision(imp), centavosPtr(p.CapitalParadoCentavos), p.CapitalEstimado,
			int64(p.CantidadMilesimas), p.Unidad, (*int64)(p.StockMilesimas)})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"dias": res.Dias, "desde": res.Desde, "hasta": res.Hasta, "ticket_promedio_centavos": res.TicketPromedioCentavos,
		"umbrales": res.Umbrales, "productos": productos, "avisos": avisosComision(res.Avisos),
	})
}
