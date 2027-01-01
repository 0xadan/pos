package http

import (
	"net/http"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

type filaBusquedaSalida struct {
	ProductoID          int64   `json:"producto_id"`
	Nombre              string  `json:"nombre"`
	Marca               *string `json:"marca"`
	Tipo                string  `json:"tipo"`
	PrecioVentaCentavos *int64  `json:"precio_venta_centavos"`
	PrecioKgCentavos    *int64  `json:"precio_kg_centavos"`
	// Precio de la oferta que rige ahora (por unidad o por kilo) y su oferta; null = sin precio de oferta (propuesta 0130).
	PrecioOfertaCentavos *int64             `json:"precio_oferta_centavos"`
	OfertaID             *int64             `json:"oferta_id"`
	PorCantidad          *porCantidadSalida `json:"oferta_cantidad"`
	PorEscalera          *porEscaleraSalida `json:"oferta_escalera"`
	CodigoGenerico       *string            `json:"codigo_generico"`
	PLU                  *int64             `json:"plu"`
	Referencia           *string            `json:"referencia"`
	Codigo               *string            `json:"codigo"`
	CodigoExacto         bool               `json:"codigo_exacto"`
	UnidadesPorPack      int64              `json:"unidades_por_pack"`
	PrecioPackCentavos   *int64             `json:"precio_pack_centavos"`
	RubroNombre          string             `json:"rubro_nombre"`
	CategoriaNombre      string             `json:"categoria_nombre"`
	// Alt+S (RF-19): el saldo solo si el control de stock rige para el producto.
	ControlaStockEfectivo bool   `json:"controla_stock_efectivo"`
	StockMilesimas        *int64 `json:"stock_milesimas"`
}

func stockVisible(efectivo bool, saldo dinero.Milesimas) *int64 {
	if !efectivo {
		return nil
	}
	v := int64(saldo)
	return &v
}

type respuestaBusqueda struct {
	Resultados []filaBusquedaSalida `json:"resultados"`
	HayMas     bool                 `json:"hay_mas"`
}

// buscar atiende GET /api/caja/busqueda?tipo=…&texto=… (RF-01; exige turno).
func (m *manejador) buscar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := m.svc.BuscarProductos(r.Context(), dominio.FiltroBusqueda{
		Tipo:  dominio.TipoBusqueda(q.Get("tipo")),
		Texto: q.Get("texto"),
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaBusqueda(res))
}

// consultorPorNombre atiende GET /api/caja/consultor?q=… (V por nombre,
// T-DIS-04): misma forma que la búsqueda, sin turno.
func (m *manejador) consultorPorNombre(w http.ResponseWriter, r *http.Request) {
	res, err := m.svc.BuscarParaConsultor(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaBusqueda(res))
}

func salidaBusqueda(res dominio.ResultadoBusqueda) respuestaBusqueda {
	out := respuestaBusqueda{Resultados: make([]filaBusquedaSalida, 0, len(res.Filas)), HayMas: res.HayMas}
	for _, f := range res.Filas {
		precio, oferta := salidaPrecioOferta(f.EnOferta)
		out.Resultados = append(out.Resultados, filaBusquedaSalida{
			ProductoID:            f.ProductoID,
			Nombre:                f.Nombre,
			Marca:                 f.Marca,
			Tipo:                  f.Tipo,
			PrecioVentaCentavos:   centavosPtr(f.PrecioVentaCentavos),
			PrecioKgCentavos:      centavosPtr(f.PrecioKgCentavos),
			PrecioOfertaCentavos:  precio,
			OfertaID:              oferta,
			PorCantidad:           salidaPorCantidad(f.PorCantidad),
			PorEscalera:           salidaPorEscalera(f.PorEscalera),
			CodigoGenerico:        f.CodigoGenerico,
			PLU:                   f.PLU,
			Referencia:            f.Referencia,
			Codigo:                f.Codigo,
			CodigoExacto:          f.CodigoExacto,
			UnidadesPorPack:       f.UnidadesPorPack,
			PrecioPackCentavos:    centavosPtr(f.PrecioPackCentavos),
			RubroNombre:           f.RubroNombre,
			CategoriaNombre:       f.CategoriaNombre,
			ControlaStockEfectivo: f.ControlaStockEfectivo,
			StockMilesimas:        stockVisible(f.ControlaStockEfectivo, f.StockMilesimas),
		})
	}
	return out
}

type consultorSalida struct {
	codigoCajaSalida
	Codigo             string `json:"codigo"`
	UnidadesPorPack    int64  `json:"unidades_por_pack"`
	PrecioPackCentavos *int64 `json:"precio_pack_centavos"`
	// Alt+S (RF-19).
	ControlaStockEfectivo bool   `json:"controla_stock_efectivo"`
	StockMilesimas        *int64 `json:"stock_milesimas"`
	// Solo si el código es una etiqueta de la balanza (T-PC5-07): gramos en milésimas de kg.
	GramosEtiquetaMilesimas *int64 `json:"gramos_etiqueta_milesimas,omitempty"`
}

type respuestaConsultor struct {
	Producto consultorSalida `json:"producto"`
}

// consultor atiende GET /api/caja/consultor/{codigo}?origen=… (RF-30, RN-20;
// sin turno, no toca el ticket).
func (m *manejador) consultor(w http.ResponseWriter, r *http.Request) {
	codigo := r.PathValue("codigo")
	prod, err := m.svc.ConsultarPrecio(r.Context(), codigo, dominio.OrigenCodigo(r.URL.Query().Get("origen")))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	unidades := prod.UnidadesPorPack
	if unidades < 1 {
		unidades = 1
	}
	var gramos *int64
	if prod.GramosEtiquetaMilesimas != nil {
		g := int64(*prod.GramosEtiquetaMilesimas)
		gramos = &g
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaConsultor{Producto: consultorSalida{
		codigoCajaSalida:        salidaCodigoCaja(prod),
		Codigo:                  codigo,
		UnidadesPorPack:         unidades,
		PrecioPackCentavos:      centavosPtr(prod.PrecioPackCentavos),
		ControlaStockEfectivo:   prod.ControlaStockEfectivo,
		StockMilesimas:          stockVisible(prod.ControlaStockEfectivo, prod.StockMilesimas),
		GramosEtiquetaMilesimas: gramos,
	}})
}

// consultorExtra atiende GET /api/caja/consultor/{codigo}/extra?origen=… (RF-30, ADR 0086): stock, grupo de
// precio y oferta vigente, sin costos.
func (m *manejador) consultorExtra(w http.ResponseWriter, r *http.Request) {
	extra, err := m.svc.ExtraConsultor(r.Context(), r.PathValue("codigo"), dominio.OrigenCodigo(r.URL.Query().Get("origen")))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	var milesimas *int64
	if extra.StockMilesimas != nil {
		v := int64(*extra.StockMilesimas)
		milesimas = &v
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"stock": textoONulo(extra.Stock), "stock_milesimas": milesimas, "grupo": textoONulo(extra.Grupo), "oferta": textoONulo(extra.Oferta),
	})
}
