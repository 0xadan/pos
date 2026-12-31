package http

import (
	"net/http"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

type anotacionEntrada struct {
	Clave       string    `json:"clave"`
	Tipo        string    `json:"tipo"`
	Hora        time.Time `json:"hora"`
	UsuarioID   int64     `json:"usuario_id"`
	ProductoID  int64     `json:"producto_id"`
	ProveedorID int64     `json:"proveedor_id"`
	Unidades    int64     `json:"unidades_por_pack"`
	PrecioPack  int64     `json:"precio_pack_centavos"`
	Texto       string    `json:"texto"`
	Nivel       string    `json:"nivel"`
	// Control de góndola (RF-96).
	Coincide    bool  `json:"coincide"`
	PrecioVisto int64 `json:"precio_centavos"`
	// Compra encargada (RF-78).
	PedidoID         int64  `json:"pedido_id"`
	ItemID           int64  `json:"item_id"`
	Resultado        string `json:"resultado"`
	Cantidad         int64  `json:"cantidad_milesimas"`
	UnidadesPorBulto int64  `json:"unidades_por_bulto"`
	PrecioBulto      int64  `json:"precio_bulto_centavos"`
	ReemplazoID      int64  `json:"reemplazo_producto_id"`
	Gastado          int64  `json:"gastado_centavos"`
}

type anotacionSalida struct {
	Clave  string `json:"clave"`
	Estado string `json:"estado"`
	Motivo string `json:"motivo,omitempty"`
}

// subirAnotaciones: POST /api/celular/anotaciones (RN-29). Contesta 200 con lo que pasó con cada una.
func (m *manejador) subirAnotaciones(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Anotaciones []anotacionEntrada `json:"anotaciones"`
	}
	// 50 notas de 200 caracteres escapados no entran en el tope común.
	if err := servidor.LeerJSONHasta(w, r, &e, 4*servidor.MaxCuerpo); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	as := make([]dominio.Anotacion, 0, len(e.Anotaciones))
	for _, a := range e.Anotaciones {
		as = append(as, dominio.Anotacion{Clave: a.Clave, Tipo: dominio.TipoAnotacion(a.Tipo), Hora: a.Hora, UsuarioID: a.UsuarioID,
			ProductoID: a.ProductoID, ProveedorID: a.ProveedorID, UnidadesPorPack: a.Unidades, PrecioPack: dinero.Centavos(a.PrecioPack), Texto: a.Texto,
			Nivel: dominio.NivelFaltante(a.Nivel), PedidoID: a.PedidoID, ItemID: a.ItemID, Gastado: dinero.Centavos(a.Gastado),
			Coincide: a.Coincide, PrecioVisto: dinero.Centavos(a.PrecioVisto),
			Compra: dominio.RespuestaCompra{Resultado: dominio.ResultadoCompra(a.Resultado), Cantidad: dinero.Milesimas(a.Cantidad),
				UnidadesPorBulto: a.UnidadesPorBulto, PrecioBulto: dinero.Centavos(a.PrecioBulto), ReemplazoID: a.ReemplazoID}})
	}
	rs, internos, err := m.svc.SubirAnotaciones(r.Context(), as)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	if internos != nil {
		m.logger.Error("catálogo: anotaciones del celular sin aplicar", "error", internos)
	}
	out := make([]anotacionSalida, 0, len(rs))
	for _, x := range rs {
		out = append(out, anotacionSalida{Clave: x.Clave, Estado: string(x.Estado), Motivo: x.Motivo})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"resultados": out})
}
