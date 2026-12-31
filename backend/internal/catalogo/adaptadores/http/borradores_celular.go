package http

import (
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// Pedidos en borrador y comparación de costos del celular (RF-99). Salida propia: sin teléfono, texto ni enlace de
// WhatsApp, ni nada de ventas (RN-30).

func (m *manejador) rutasBorradores(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/celular/proveedores", m.proveedoresCelular)
	mux.HandleFunc("GET /api/celular/pedidos", m.pedidosCelular)
	mux.HandleFunc("GET /api/celular/pedidos/{id}", m.pedidoCelular)
	mux.HandleFunc("POST /api/celular/pedidos", m.crearPedidoCelular)
	mux.HandleFunc("PUT /api/celular/pedidos/{id}", m.modificarPedidoCelular)
	mux.HandleFunc("POST /api/celular/pedidos/{id}/descartar", m.descartarPedidoCelular)
	mux.HandleFunc("GET /api/celular/productos/{id}/costos", m.costosCelular)
	mux.HandleFunc("POST /api/celular/costos-vistos", m.guardarCostoVisto)
	mux.HandleFunc("POST /api/celular/anotaciones", m.subirAnotaciones)
	mux.HandleFunc("POST /api/celular/productos/{id}/foto", m.subirFotoCelular)
	mux.HandleFunc("GET /api/celular/copia/compras", m.misCompras)
	mux.HandleFunc("POST /api/celular/compras/{id}/fotos", m.subirFotoCompra)
	mux.HandleFunc("GET /api/celular/pedidos/enviados", m.pedidosPorRecibir)
	mux.HandleFunc("GET /api/celular/pedidos/{id}/recepcion", m.pedidoPorRecibir)
	mux.HandleFunc("POST /api/celular/pedidos/{id}/recepcion", m.recibirPedido)
	mux.HandleFunc("POST /api/celular/pedidos/{id}/recepcion/fotos", m.subirFotoRemito)
}

type pedidoCelularEntrada struct {
	ProveedorID int64 `json:"proveedor_id"`
	Items       []struct {
		ProductoID      int64  `json:"producto_id"`
		Cantidad        int64  `json:"cantidad_milesimas"`
		UnidadesPorPack int64  `json:"unidades_por_pack"`
		Piezas          *int64 `json:"piezas"`
		// Los dos salen de la lista sugerida; sin ellos vale lo que ya tenía el renglón.
		Sugerida *int64 `json:"cantidad_sugerida_milesimas"`
		Motivo   string `json:"motivo"`
	} `json:"items"`
}

func (e pedidoCelularEntrada) datos() dominio.DatosPedido {
	d := dominio.DatosPedido{ProveedorID: e.ProveedorID}
	for _, it := range e.Items {
		x := dominio.DatosItemPedido{ProductoID: it.ProductoID, Cantidad: dinero.Milesimas(it.Cantidad),
			UnidadesPorPack: it.UnidadesPorPack, Piezas: it.Piezas, Motivo: dominio.MotivoPedido(it.Motivo)}
		if it.Sugerida != nil {
			s := dinero.Milesimas(*it.Sugerida)
			x.Sugerida = &s
		}
		d.Items = append(d.Items, x)
	}
	return d
}

type renglonCelularSalida struct {
	ProductoID      int64  `json:"producto_id"`
	Descripcion     string `json:"descripcion"`
	Tipo            string `json:"tipo"`
	Cantidad        int64  `json:"cantidad_milesimas"`
	UnidadesPorPack int64  `json:"unidades_por_pack"`
	Piezas          *int64 `json:"piezas"`
	UltimoCosto     *int64 `json:"ultimo_costo_centavos"`
}

type pedidoCelularSalida struct {
	ID              int64                  `json:"id"`
	ProveedorID     int64                  `json:"proveedor_id"`
	ProveedorNombre string                 `json:"proveedor_nombre"`
	ArmadoPor       string                 `json:"armado_por"`
	Total           *int64                 `json:"total_costo_estimado_centavos"`
	UpdatedAt       string                 `json:"updated_at"`
	Items           []renglonCelularSalida `json:"items"`
}

type resumenCelularSalida struct {
	ID              int64  `json:"id"`
	ProveedorID     int64  `json:"proveedor_id"`
	ProveedorNombre string `json:"proveedor_nombre"`
	ArmadoPor       string `json:"armado_por"`
	CantidadItems   int64  `json:"cantidad_items"`
	Total           *int64 `json:"total_costo_estimado_centavos"`
	UpdatedAt       string `json:"updated_at"`
}

func centavosOpcionales(c *dinero.Centavos) *int64 {
	if c == nil {
		return nil
	}
	v := int64(*c)
	return &v
}

func responderPedidoCelular(w http.ResponseWriter, estado int, v servicio.PedidoVista) {
	items := make([]renglonCelularSalida, 0, len(v.Items))
	for _, it := range v.Items {
		items = append(items, renglonCelularSalida{it.ProductoID, it.Descripcion, string(it.Tipo), int64(it.Cantidad),
			it.UnidadesPorPack, it.Piezas, centavosOpcionales(it.UltimoCosto)})
	}
	servidor.ResponderJSON(w, estado, map[string]any{"pedido": pedidoCelularSalida{v.ID, v.ProveedorID, v.ProveedorNombre,
		v.UsuarioNombre, centavosOpcionales(v.TotalCostoEstimado), fecha(v.UpdatedAt), items}})
}

func (m *manejador) proveedoresCelular(w http.ResponseWriter, r *http.Request) {
	ps, err := m.svc.ProveedoresCelular(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	type proveedor struct {
		ID     int64  `json:"id"`
		Nombre string `json:"nombre"`
	}
	out := make([]proveedor, 0, len(ps))
	for _, p := range ps {
		out = append(out, proveedor{p.ID, p.Nombre})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"proveedores": out})
}

func (m *manejador) pedidosCelular(w http.ResponseWriter, r *http.Request) {
	ps, err := m.svc.PedidosCelular(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]resumenCelularSalida, 0, len(ps))
	for _, p := range ps {
		out = append(out, resumenCelularSalida{p.ID, p.ProveedorID, p.ProveedorNombre, p.UsuarioNombre, p.CantidadItems,
			centavosOpcionales(p.TotalEstimado), fecha(p.UpdatedAt)})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"pedidos": out})
}

func (m *manejador) pedidoCelular(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	v, err := m.svc.PedidoCelular(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	responderPedidoCelular(w, http.StatusOK, v)
}

// crearPedidoCelular da 201 al crear y 200 si la clave ya se había usado.
func (m *manejador) crearPedidoCelular(w http.ResponseWriter, r *http.Request) {
	var e struct {
		pedidoCelularEntrada
		Clave string `json:"clave_solicitud"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	v, repetido, err := m.svc.CrearPedidoCelular(r.Context(), e.datos(), e.Clave)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusCreated
	if repetido {
		estado = http.StatusOK
	}
	responderPedidoCelular(w, estado, v)
}

func (m *manejador) modificarPedidoCelular(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e pedidoCelularEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	v, err := m.svc.ModificarPedidoCelular(r.Context(), id, e.datos())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	responderPedidoCelular(w, http.StatusOK, v)
}

func (m *manejador) descartarPedidoCelular(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	if err := m.svc.DescartarPedidoCelular(r.Context(), id); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (m *manejador) costosCelular(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	c, err := m.svc.CostosCelular(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	type cotizacion struct {
		ProveedorID     int64  `json:"proveedor_id"`
		ProveedorNombre string `json:"proveedor_nombre"`
		Costo           int64  `json:"costo_unitario_centavos"`
		VigenciaDesde   string `json:"vigencia_desde"`
		EsMejor         bool   `json:"es_mejor"`
		Estimado        bool   `json:"estimado"`
		PreciosConIVA   *bool  `json:"precios_con_iva"`
		Vieja           bool   `json:"vieja"`
		CostoVisto      bool   `json:"costo_visto"`
	}
	type compra struct {
		ProveedorNombre string `json:"proveedor_nombre"`
		Fecha           string `json:"fecha"`
		Costo           int64  `json:"costo_unitario_centavos"`
	}
	cots := make([]cotizacion, 0, len(c.Cotizaciones))
	for _, x := range c.Cotizaciones {
		cots = append(cots, cotizacion{x.ProveedorID, x.ProveedorNombre, int64(x.CostoUnitarioCentavos), x.VigenciaDesde,
			x.EsMejor, x.Estimado, x.PreciosConIVA, x.Vieja, x.CostoVisto})
	}
	var ultima *compra
	if u := c.UltimaCompra; u != nil {
		ultima = &compra{u.ProveedorNombre, u.Fecha, int64(u.CostoUnitarioCentavos)}
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"producto_id": c.Producto.ID,
		"costo_actual_centavos": int64(c.Producto.CostoCentavos), "costo_actual_real": c.Producto.CostoReal,
		"cotizaciones": cots, "ultima_compra": ultima})
}

// guardarCostoVisto guarda lo que calculó la calculadora de pack (RF-42): 201 al guardar y 200 si la clave ya se usó.
func (m *manejador) guardarCostoVisto(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Clave       string `json:"clave_solicitud"`
		ProveedorID int64  `json:"proveedor_id"`
		ProductoID  int64  `json:"producto_id"`
		Unidades    int64  `json:"unidades_por_pack"`
		PrecioPack  int64  `json:"precio_pack_centavos"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	c, nueva, err := m.svc.GuardarCostoVisto(r.Context(), servicio.CostoVisto{ClaveSolicitud: e.Clave, ProveedorID: e.ProveedorID,
		ProductoID: e.ProductoID, UnidadesPorPack: e.Unidades, PrecioPack: dinero.Centavos(e.PrecioPack)})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusOK
	if nueva {
		estado = http.StatusCreated
	}
	servidor.ResponderJSON(w, estado, map[string]any{"costo_unitario_centavos": int64(c.Items[0].CostoUnitarioCentavos),
		"visto_el": c.VigenciaDesde})
}
