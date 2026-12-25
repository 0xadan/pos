package http

import (
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// lineaCompraEntrada es una línea: en UNIDAD van cantidad y costo unitario; en
// PACK, packs, unidades y costo del pack.
type lineaCompraEntrada struct {
	ProductoID      int64              `json:"producto_id"`
	Modo            dominio.ModoCompra `json:"modo"`
	Cantidad        dinero.Milesimas   `json:"cantidad_milesimas"`
	CostoUnitario   dinero.Centavos    `json:"costo_unitario_centavos"`
	Packs           int64              `json:"packs"`
	UnidadesPorPack int64              `json:"unidades_por_pack"`
	CostoPack       dinero.Centavos    `json:"costo_pack_centavos"`
	// Opcional: precio sin impuestos (por unidad o del pack), solo para mostrarlo.
	Neto *dinero.Centavos `json:"neto_centavos"`
}

type compraEntrada struct {
	ClaveSolicitud        string               `json:"clave_solicitud"`
	ProveedorID           int64                `json:"proveedor_id"`
	Fecha                 string               `json:"fecha"`
	NumeroComprobante     *string              `json:"numero_comprobante"`
	AceptarNumeroRepetido bool                 `json:"aceptar_numero_repetido"`
	Lineas                []lineaCompraEntrada `json:"lineas"`
	PedidoID              *int64               `json:"pedido_id"`
	// Pago es opcional (RF-65, RF-43): {"estado":"PAGADA"} o {"estado":"PENDIENTE","vence":"AAAA-MM-DD"}.
	Pago *pagoCompraEntrada `json:"pago"`
	// Opcionales: cuánto del total es IVA y percepciones.
	IVACentavos          *dinero.Centavos `json:"iva_centavos"`
	PercepcionesCentavos *dinero.Centavos `json:"percepciones_centavos"`
	DescuentoCentavos    *dinero.Centavos `json:"descuento_centavos"`
}

type pagoCompraEntrada struct {
	Estado string `json:"estado"`
	Vence  string `json:"vence"`
}

// pagoCompraSalida es cómo está pagada la compra; Vence es null salvo PENDIENTE.
type pagoCompraSalida struct {
	Estado string  `json:"estado"`
	Vence  *string `json:"vence"`
}

// SalidaPagoCompra pasa el pago de una compra a su forma de la API (nil = null).
func SalidaPagoCompra(p *dominio.PagoCompra) *pagoCompraSalida {
	if p == nil {
		return nil
	}
	return &pagoCompraSalida{Estado: p.Estado, Vence: p.Vence}
}

var camposCompra = map[string]bool{
	"clave_solicitud": false, "proveedor_id": false, "fecha": false,
	"numero_comprobante": true, "aceptar_numero_repetido": false, "lineas": false,
}

type itemCompraSalida struct {
	ProductoID      int64            `json:"producto_id"`
	Descripcion     string           `json:"descripcion"`
	Cantidad        dinero.Milesimas `json:"cantidad_milesimas"`
	UnidadesPorPack int64            `json:"unidades_por_pack"`
	CostoUnitario   dinero.Centavos  `json:"costo_unitario_centavos"`
	// Sin impuestos, y su importe; null si la compra no los sumó aparte.
	CostoNetoUnitario *dinero.Centavos `json:"costo_neto_unitario_centavos"`
	ImporteNeto       *dinero.Centavos `json:"importe_neto_centavos"`
}

// compraSalida: la lista no trae items.
type compraSalida struct {
	ID                int64              `json:"id"`
	ProveedorID       int64              `json:"proveedor_id"`
	UsuarioID         int64              `json:"usuario_id"`
	Fecha             string             `json:"fecha"`
	NumeroComprobante *string            `json:"numero_comprobante"`
	TotalCentavos     dinero.Centavos    `json:"total_centavos"`
	Origen            string             `json:"origen"`
	ArchivoPath       *string            `json:"archivo_path"`
	PedidoID          *int64             `json:"pedido_id"`
	CreatedAt         string             `json:"created_at"`
	Pago              *pagoCompraSalida  `json:"pago"`
	Anulada           bool               `json:"anulada"`
	Items             []itemCompraSalida `json:"items,omitempty"`
	// El desglose es null si la compra se cargó sin él.
	SubtotalCentavos     *dinero.Centavos `json:"subtotal_centavos"`
	IVACentavos          *dinero.Centavos `json:"iva_centavos"`
	PercepcionesCentavos *dinero.Centavos `json:"percepciones_centavos"`
	DescuentoCentavos    *dinero.Centavos `json:"descuento_centavos"`
	UsuarioNombre        string           `json:"usuario_nombre"`
	AnuladaPor           string           `json:"anulada_por,omitempty"`
	AnuladaEn            string           `json:"anulada_en,omitempty"`
}

func salidaCompra(c dominio.Compra) compraSalida {
	out := compraSalida{
		ID: c.ID, ProveedorID: c.ProveedorID, UsuarioID: c.UsuarioID, Fecha: c.Fecha,
		NumeroComprobante: c.NumeroComprobante, TotalCentavos: c.TotalCentavos, Origen: c.Origen, ArchivoPath: c.ArchivoPath,
		PedidoID: c.PedidoID, CreatedAt: fecha(c.CreatedAt), Pago: SalidaPagoCompra(c.Pago), Anulada: c.Anulada,
		IVACentavos: c.IVACentavos, PercepcionesCentavos: c.PercepcionesCentavos,
		DescuentoCentavos: c.DescuentoCentavos,
		UsuarioNombre:     c.UsuarioNombre, AnuladaPor: c.AnuladaPor,
	}
	if c.IVACentavos != nil || c.PercepcionesCentavos != nil {
		sub := c.TotalCentavos
		if c.IVACentavos != nil {
			sub -= *c.IVACentavos
		}
		if c.PercepcionesCentavos != nil {
			sub -= *c.PercepcionesCentavos
		}
		out.SubtotalCentavos = &sub
	}
	if c.AnuladaEn != nil {
		out.AnuladaEn = fecha(*c.AnuladaEn)
	}
	for _, it := range c.Items {
		s := itemCompraSalida{ProductoID: it.ProductoID, Descripcion: it.Descripcion, Cantidad: it.Cantidad,
			UnidadesPorPack: it.UnidadesPorPack, CostoUnitario: it.CostoUnitario, CostoNetoUnitario: it.CostoNetoUnitario}
		if n := it.CostoNetoUnitario; n != nil {
			// El mismo redondeo por renglón que el total: la suma de los renglones es el subtotal.
			if v, err := dinero.ImporteLinea(*n, it.Cantidad); err == nil {
				s.ImporteNeto = &v
			}
		}
		out.Items = append(out.Items, s)
	}
	return out
}

func (m *manejador) listarCompras(w http.ResponseWriter, r *http.Request) {
	prov, ok := enteroParam(w, r, "proveedor_id")
	if !ok {
		return
	}
	q := r.URL.Query()
	cs, err := m.svc.Compras(r.Context(), servicio.FiltroCompras{
		Desde: q.Get("desde"), Hasta: q.Get("hasta"), ProveedorID: prov,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]compraSalida, 0, len(cs))
	for _, c := range cs {
		out = append(out, salidaCompra(c))
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejador) verCompra(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	c, err := m.svc.Compra(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaCompra(c))
}

// registrarCompra responde 201, o 200 si la clave ya se había usado.
func (m *manejador) registrarCompra(w http.ResponseWriter, r *http.Request) {
	var e compraEntrada
	if !leerCompleto(w, r, &e, camposCompra, "pedido_id", "pago", "iva_centavos", "percepciones_centavos", "descuento_centavos") {
		return
	}
	lineas := make([]dominio.LineaCompra, 0, len(e.Lineas))
	for _, l := range e.Lineas {
		lineas = append(lineas, dominio.LineaCompra(l))
	}
	var pago *servicio.PagoDeCompra
	if e.Pago != nil {
		pago = &servicio.PagoDeCompra{Estado: e.Pago.Estado, Vence: e.Pago.Vence}
	}
	c, nueva, alertas, err := m.svc.RegistrarCompraConAlertas(r.Context(), servicio.PedidoCompra{
		ClaveSolicitud: e.ClaveSolicitud, ProveedorID: e.ProveedorID, Fecha: e.Fecha,
		NumeroComprobante: e.NumeroComprobante, AceptarNumeroRepetido: e.AceptarNumeroRepetido,
		Lineas: lineas, PedidoID: e.PedidoID, Pago: pago,
		IVACentavos: e.IVACentavos, PercepcionesCentavos: e.PercepcionesCentavos, DescuentoCentavos: e.DescuentoCentavos,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusOK
	if nueva {
		estado = http.StatusCreated
	}
	servidor.ResponderJSON(w, estado, compraConAlertasSalida{
		compraSalida: salidaCompra(c), AlertasCosto: salidasRevision(alertas),
	})
}

// compraConAlertasSalida es la respuesta del alta: la compra y las alertas de costo de RF-72
// ([] si la clave ya se había usado o ninguna línea alerta).
type compraConAlertasSalida struct {
	compraSalida
	AlertasCosto []RevisionCostoSalida `json:"alertas_costo"`
}

// RevisionCostoSalida es la Revisión de la API (RF-72, T-PC5-09).
type RevisionCostoSalida struct {
	ProductoID       int64  `json:"producto_id"`
	CostoAnterior    int64  `json:"costo_anterior_centavos"`
	CostoNuevo       int64  `json:"costo_nuevo_centavos"`
	SubaPB           *int64 `json:"suba_pb"`
	VariacionPB      *int64 `json:"variacion_pb"`
	VariacionGrande  bool   `json:"variacion_grande"`
	FactorSospechoso bool   `json:"factor_sospechoso"`
	AlertaCosto      bool   `json:"alerta_costo"`
	MargenActualPB   *int64 `json:"margen_actual_pb"`
	MargenObjetivoPB int64  `json:"margen_objetivo_pb"`
	MargenBajo       bool   `json:"margen_bajo"`
	PrecioVigente    *int64 `json:"precio_vigente_centavos"`
	PrecioSugerido   *int64 `json:"precio_sugerido_centavos"`
}

func entero[T ~int64](v *T) *int64 {
	if v == nil {
		return nil
	}
	n := int64(*v)
	return &n
}

// SalidaRevisionCosto pasa una revisión del dominio a su forma de la API.
func SalidaRevisionCosto(r dominio.RevisionCosto) RevisionCostoSalida {
	return RevisionCostoSalida{
		ProductoID: r.ProductoID, CostoAnterior: int64(r.CostoAnterior), CostoNuevo: int64(r.CostoNuevo),
		SubaPB: entero(r.SubaPB), VariacionPB: entero(r.VariacionPB), VariacionGrande: r.VariacionGrande, FactorSospechoso: r.FactorSospechoso,
		AlertaCosto: r.AlertaCosto, MargenActualPB: entero(r.MargenActualPB), MargenObjetivoPB: int64(r.MargenObjetivoPB),
		MargenBajo: r.MargenBajo, PrecioVigente: entero(r.PrecioVigente), PrecioSugerido: entero(r.PrecioSugerido),
	}
}

func salidasRevision(rs []dominio.RevisionCosto) []RevisionCostoSalida {
	out := make([]RevisionCostoSalida, 0, len(rs))
	for _, r := range rs {
		out = append(out, SalidaRevisionCosto(r))
	}
	return out
}

type revisarCostosEntrada struct {
	Lineas []struct {
		ProductoID    int64           `json:"producto_id"`
		CostoUnitario dinero.Centavos `json:"costo_unitario_centavos"`
	} `json:"lineas"`
}

var camposRevisarCostos = map[string]bool{"lineas": false}

// revisarCostos es la vista previa de las alertas de costo (RF-72): solo lectura.
func (m *manejador) revisarCostos(w http.ResponseWriter, r *http.Request) {
	var e revisarCostosEntrada
	if !leerCompleto(w, r, &e, camposRevisarCostos) {
		return
	}
	lineas := make([]servicio.LineaRevisionCosto, 0, len(e.Lineas))
	for _, l := range e.Lineas {
		lineas = append(lineas, servicio.LineaRevisionCosto{ProductoID: l.ProductoID, CostoUnitario: l.CostoUnitario})
	}
	res, err := m.svc.RevisarCostos(r.Context(), lineas)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"umbral_pb": int64(res.UmbralPB), "multiplo_centavos": int64(res.MultiploCentavos),
		"revisiones": salidasRevision(res.Revisiones),
	})
}

type aplicarPreciosEntrada struct {
	Precios []struct {
		ProductoID int64           `json:"producto_id"`
		Precio     dinero.Centavos `json:"precio_centavos"`
	} `json:"precios"`
}

var camposAplicarPrecios = map[string]bool{"precios": false}

// aplicarPrecios es POST /api/compras/{id}/aplicar-precios: 200 {"cambiados": N} (RF-72).
func (m *manejador) aplicarPrecios(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e aplicarPreciosEntrada
	if !leerCompleto(w, r, &e, camposAplicarPrecios) {
		return
	}
	precios := make([]servicio.PrecioAAplicar, 0, len(e.Precios))
	for _, p := range e.Precios {
		precios = append(precios, servicio.PrecioAAplicar{ProductoID: p.ProductoID, Precio: p.Precio})
	}
	n, err := m.svc.AplicarPreciosCompra(r.Context(), id, precios)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]int{"cambiados": n})
}

// anularCompra es POST /api/compras/{id}/anular (propuesta 0067): 200 con la compra anulada.
func (m *manejador) anularCompra(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok || !sinDatos(w, r) {
		return
	}
	c, err := m.svc.AnularCompra(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaCompra(c))
}

type cambiarPedidoEntrada struct {
	PedidoID *int64 `json:"pedido_id"`
}

// camposCambiarPedido: pedido_id va siempre; null es «Sin pedido».
var camposCambiarPedido = map[string]bool{"pedido_id": true}

type pedidoCambiadoSalida struct {
	ID        int64   `json:"id"`
	EnviadoEn *string `json:"enviado_en"`
	Estado    string  `json:"estado"`
	// Reabierto: estaba recibido y con este cambio volvió a ENVIADO.
	Reabierto bool `json:"reabierto"`
}

func salidaPedidoCambiado(p *dominio.Pedido, reabierto bool) *pedidoCambiadoSalida {
	if p == nil {
		return nil
	}
	return &pedidoCambiadoSalida{ID: p.ID, EnviadoEn: fechaNula(p.EnviadoEn), Estado: string(p.Estado), Reabierto: reabierto}
}

// cambiarPedidoCompra es POST /api/compras/{id}/pedido (propuesta 0136): 200 con la compra y cómo quedaron los pedidos.
func (m *manejador) cambiarPedidoCompra(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e cambiarPedidoEntrada
	if !leerCompleto(w, r, &e, camposCambiarPedido) {
		return
	}
	c, err := m.svc.CambiarPedidoCompra(r.Context(), id, e.PedidoID)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"compra": salidaCompra(c.Compra), "cambiado": c.Cambiado,
		"pedido_anterior": salidaPedidoCambiado(c.Anterior, c.Reabierto), "pedido_nuevo": salidaPedidoCambiado(c.Nuevo, false),
	})
}

type asignarProveedorEntrada struct {
	ProductoID  int64 `json:"producto_id"`
	ProveedorID int64 `json:"proveedor_id"`
}

var camposAsignarProveedor = map[string]bool{"producto_id": false, "proveedor_id": false}

// asignarProveedor es POST /api/reposicion/asignar-proveedor: 204. No cambia un proveedor ya puesto.
func (m *manejador) asignarProveedor(w http.ResponseWriter, r *http.Request) {
	var e asignarProveedorEntrada
	if !leerCompleto(w, r, &e, camposAsignarProveedor) {
		return
	}
	if err := m.svc.AsignarProveedor(r.Context(), e.ProductoID, e.ProveedorID); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
