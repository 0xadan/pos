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
}

type compraEntrada struct {
	ClaveSolicitud        string               `json:"clave_solicitud"`
	ProveedorID           int64                `json:"proveedor_id"`
	Fecha                 string               `json:"fecha"`
	NumeroComprobante     *string              `json:"numero_comprobante"`
	AceptarNumeroRepetido bool                 `json:"aceptar_numero_repetido"`
	Lineas                []lineaCompraEntrada `json:"lineas"`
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
	CreatedAt         string             `json:"created_at"`
	Items             []itemCompraSalida `json:"items,omitempty"`
}

func salidaCompra(c dominio.Compra) compraSalida {
	out := compraSalida{
		ID: c.ID, ProveedorID: c.ProveedorID, UsuarioID: c.UsuarioID, Fecha: c.Fecha,
		NumeroComprobante: c.NumeroComprobante, TotalCentavos: c.TotalCentavos, Origen: c.Origen,
		CreatedAt: fecha(c.CreatedAt),
	}
	for _, it := range c.Items {
		out.Items = append(out.Items, itemCompraSalida(it))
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
	if !leerCompleto(w, r, &e, camposCompra) {
		return
	}
	lineas := make([]dominio.LineaCompra, 0, len(e.Lineas))
	for _, l := range e.Lineas {
		lineas = append(lineas, dominio.LineaCompra(l))
	}
	c, nueva, err := m.svc.RegistrarCompra(r.Context(), servicio.PedidoCompra{
		ClaveSolicitud: e.ClaveSolicitud, ProveedorID: e.ProveedorID, Fecha: e.Fecha,
		NumeroComprobante: e.NumeroComprobante, AceptarNumeroRepetido: e.AceptarNumeroRepetido,
		Lineas: lineas,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusOK
	if nueva {
		estado = http.StatusCreated
	}
	servidor.ResponderJSON(w, estado, salidaCompra(c))
}
