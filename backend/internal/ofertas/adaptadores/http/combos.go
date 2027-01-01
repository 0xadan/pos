package http

import (
	"net/http"
	"strconv"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// Combos sugeridos y resultado de ofertas (RF-85, RN-25): las tres rutas son del Dueño.

type productoComboSalida struct {
	ProductoID int64  `json:"producto_id"`
	Nombre     string `json:"nombre"`
	Tickets    int    `json:"tickets"`
}

type sugerenciaSalida struct {
	Titulo                        string                `json:"titulo"`
	Frase                         string                `json:"frase"`
	Disparadores                  []productoComboSalida `json:"disparadores"`
	Complemento                   productoComboSalida   `json:"complemento"`
	TicketsGrupo                  int                   `json:"tickets_grupo"`
	TicketsDisparadores           int                   `json:"tickets_disparadores"`
	FrecuenciaPB                  int64                 `json:"frecuencia_pb"`
	PrecioNormalCentavos          int64                 `json:"precio_normal_centavos"`
	CostoTotalCentavos            int64                 `json:"costo_total_centavos"`
	CostoEstimado                 bool                  `json:"costo_estimado"`
	DescuentoMaximoSeguroCentavos int64                 `json:"descuento_maximo_seguro_centavos"`
	DescuentoPropuestoCentavos    int64                 `json:"descuento_propuesto_centavos"`
	Aviso                         *string               `json:"aviso"`
	Aceptable                     bool                  `json:"aceptable"`
	OfertaExistenteID             *int64                `json:"oferta_existente_id"`
	SolapaConOfertaID             *int64                `json:"solapa_con_oferta_id"`
}

func aProductoCombo(p servicio.ProductoCombo) productoComboSalida {
	return productoComboSalida{ProductoID: p.ProductoID, Nombre: p.Nombre, Tickets: p.Tickets}
}

func (m *manejador) sugerencias(w http.ResponseWriter, r *http.Request) {
	dias := 0
	if t := r.URL.Query().Get("dias"); t != "" {
		n, err := strconv.Atoi(t)
		if err != nil || n <= 0 {
			m.fallo(w, r, dominio.DatosInvalidos("El período va de 7 a 365 días."))
			return
		}
		dias = n
	}
	s, err := m.svc.SugerenciasDe(r.Context(), dias)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	lista := make([]sugerenciaSalida, 0, len(s.Sugerencias))
	for _, g := range s.Sugerencias {
		disp := make([]productoComboSalida, 0, len(g.Disparadores))
		for _, d := range g.Disparadores {
			disp = append(disp, aProductoCombo(d))
		}
		var aviso *string
		if g.Aviso != "" {
			aviso = &g.Aviso
		}
		lista = append(lista, sugerenciaSalida{Titulo: g.Titulo, Frase: g.Frase, Disparadores: disp, Complemento: aProductoCombo(g.Complemento),
			TicketsGrupo: g.TicketsGrupo, TicketsDisparadores: g.TicketsDisparadores, FrecuenciaPB: g.FrecuenciaPB,
			PrecioNormalCentavos: int64(g.PrecioNormalCentavos), CostoTotalCentavos: int64(g.CostoTotalCentavos), CostoEstimado: g.CostoEstimado,
			DescuentoMaximoSeguroCentavos: int64(g.DescuentoMaximoSeguroCentavos), DescuentoPropuestoCentavos: int64(g.DescuentoPropuestoCentavos),
			Aviso: aviso, Aceptable: g.Aceptable, OfertaExistenteID: g.OfertaExistenteID, SolapaConOfertaID: g.SolapaConOfertaID})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"dias": s.Dias, "desde": s.Desde, "hasta": s.Hasta, "tickets_periodo": s.TicketsPeriodo,
		"minimo_tickets": s.MinimoTickets, "margen_minimo_pb": int64(s.MargenMinimoPB), "sugerencias": lista,
	})
}

func (m *manejador) aceptarSugerencia(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Disparadores  []int64 `json:"disparadores"`
		ComplementoID int64   `json:"complemento_id"`
		Tipo          string  `json:"tipo"`
		Dias          int     `json:"dias"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.fallo(w, r, dominio.DatosInvalidos("Elegí una sugerencia de la lista."))
		return
	}
	o, err := m.svc.AceptarSugerencia(r.Context(), servicio.PedidoSugerencia{Disparadores: e.Disparadores, ComplementoID: e.ComplementoID,
		Tipo: dominio.TipoOferta(e.Tipo), Dias: e.Dias})
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, map[string]any{"oferta": aSalida(o)})
}

type importesVentasSalida struct {
	MontoCentavos    int64  `json:"monto_centavos"`
	CostoCentavos    int64  `json:"costo_centavos"`
	GananciaCentavos int64  `json:"ganancia_centavos"`
	ComisionCentavos int64  `json:"comision_centavos"`
	NetaCentavos     int64  `json:"neta_centavos"`
	GananciaTipo     string `json:"ganancia_tipo"`
	ComisionTipo     string `json:"comision_tipo"`
}

type conjuntoVentasSalida struct {
	importesVentasSalida
	MargenRequeridoCentavos int64 `json:"margen_requerido_centavos"`
	CumplePiso              bool  `json:"cumple_piso"`
}

func aImportes(i servicio.ImportesVentas) importesVentasSalida {
	s := importesVentasSalida{MontoCentavos: int64(i.MontoCentavos), CostoCentavos: int64(i.CostoCentavos), GananciaCentavos: int64(i.GananciaCentavos),
		ComisionCentavos: int64(i.ComisionCentavos), NetaCentavos: int64(i.NetaCentavos), GananciaTipo: "real", ComisionTipo: "real"}
	if i.GananciaEstimada {
		s.GananciaTipo = "estimada"
	}
	switch {
	case !i.TuvoPagosDigitales:
		s.ComisionTipo = "ninguna"
	case i.ComisionEstimada:
		s.ComisionTipo = "estimada"
	}
	return s
}

func (m *manejador) resultado(w http.ResponseWriter, r *http.Request) {
	id, ok := m.id(w, r)
	if !ok {
		return
	}
	res, err := m.svc.Resultado(r.Context(), id)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	avisos := make([]map[string]any, 0, len(res.Avisos))
	for _, a := range res.Avisos {
		avisos = append(avisos, map[string]any{"cuenta_cobro_id": a.CuentaCobroID, "mensaje": a.Mensaje})
	}
	var sinOferta *int64
	if res.SinOferta != nil {
		v := int64(*res.SinOferta)
		sinOferta = &v
	}
	type filaEscalon struct {
		CantidadDesde int64 `json:"cantidad_desde"`
		Tickets       int   `json:"tickets"`
	}
	porEscalon := make([]filaEscalon, 0, len(res.TicketsPorEscalon))
	for _, f := range res.TicketsPorEscalon {
		porEscalon = append(porEscalon, filaEscalon{f.CantidadDesde, f.Tickets})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"tickets_por_escalon": porEscalon,
		"sin_oferta_centavos": sinOferta,
		"oferta_id":           res.OfertaID, "titulo": res.Titulo, "tipo": string(res.Tipo), "estado": string(res.Estado),
		"vigencia_desde": db.Fecha(res.VigenciaDesde), "vigencia_hasta": db.Fecha(res.VigenciaHasta), "final": res.Final,
		"avisos_mostrados": res.AvisosMostrados, "avisos_aceptados": res.AvisosAceptados, "ventas_asociadas": res.VentasAsociadas,
		"margen_minimo_pb": int64(res.MargenMinimoPB), "oferta": aImportes(res.Oferta),
		"conjunto":           conjuntoVentasSalida{aImportes(res.Conjunto.ImportesVentas), int64(res.Conjunto.MargenRequeridoCentavos), res.Conjunto.CumplePiso},
		"avisos_comision":    avisos,
		"vendidas_milesimas": int64(res.Vendidas), "dias": res.Dias,
		"vendidas_por_dia_milesimas": porDia(res.Vendidas, res.Dias), "antes_por_dia_milesimas": int64(res.AntesPorDia),
		"vendidas_gramos": nulableMilesimas(res.VendidasGramos), "antes_gramos": nulableMilesimas(res.AntesGramos),
		"monto": aResultadoMonto(res.Monto),
	})
}

func nulableMilesimas(v *dinero.Milesimas) *int64 {
	if v == nil {
		return nil
	}
	n := int64(*v)
	return &n
}

func porDia(vendidas dinero.Milesimas, dias int) int64 {
	if dias <= 0 {
		return 0
	}
	return int64(vendidas) / int64(dias)
}
