package http

import (
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// Recepción por renglón (T-AND3-06, RF-98, CP-117). Se anota con el celular (las rutas están en rutasBorradores) y se ve
// en la PC, donde se carga la compra. Todo es del Dueño.

func (m *manejador) rutasRecepcion(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/pedidos/{id}/recepcion", m.verRecepcion)
	mux.HandleFunc("GET /api/pedidos/{id}/recepcion/fotos/{foto}", m.fotoRemito)
}

type resumenRecepcionSalida struct {
	RecibidaEn string `json:"recibida_en"`
	Faltaron   int64  `json:"faltaron"`
}

func salidaResumenRecepcion(r *dominio.ResumenRecepcion) *resumenRecepcionSalida {
	if r == nil {
		return nil
	}
	return &resumenRecepcionSalida{fecha(r.RecibidaEn), r.Faltaron}
}

// pedidosPorRecibir: GET /api/celular/pedidos/enviados.
func (m *manejador) pedidosPorRecibir(w http.ResponseWriter, r *http.Request) {
	ps, err := m.svc.PedidosPorRecibir(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	type salida struct {
		ID            int64                   `json:"id"`
		Proveedor     string                  `json:"proveedor_nombre"`
		CantidadItems int64                   `json:"cantidad_items"`
		EnviadoEn     *string                 `json:"enviado_en"`
		Recepcion     *resumenRecepcionSalida `json:"recepcion"`
	}
	out := make([]salida, 0, len(ps))
	for _, p := range ps {
		out = append(out, salida{p.ID, p.ProveedorNombre, p.CantidadItems, fechaNula(p.EnviadoEn), salidaResumenRecepcion(p.Recepcion)})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"pedidos": out})
}

// pedidoPorRecibir: GET /api/celular/pedidos/{id}/recepcion, lo que falta recibir. «recibida» trae lo ya anotado, para
// corregirlo; null si no se anotó o ya se cargó la compra.
func (m *manejador) pedidoPorRecibir(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	v, err := m.svc.RecepcionDePedido(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	recibida := map[int64]int64{}
	if v.SinCargar {
		for _, x := range v.Ultima.Renglones {
			recibida[x.ItemID] = int64(x.Recibida)
		}
	}
	type salida struct {
		ItemID          int64  `json:"item_id"`
		Descripcion     string `json:"descripcion"`
		Tipo            string `json:"tipo"`
		UnidadesPorPack int64  `json:"unidades_por_pack"`
		Piezas          *int64 `json:"piezas"`
		Esperada        int64  `json:"esperada_milesimas"`
		Recibida        *int64 `json:"recibida_milesimas"`
	}
	renglones := make([]salida, 0, len(v.PorRecibir))
	for _, x := range v.PorRecibir {
		s := salida{ItemID: x.ID, Descripcion: x.Descripcion, Tipo: string(x.Tipo), UnidadesPorPack: x.UnidadesPorPack, Esperada: int64(x.Esperada)}
		// Las piezas son de lo pedido entero.
		if x.Esperada == x.Cantidad {
			s.Piezas = x.Piezas
		}
		if n, hay := recibida[x.ID]; hay {
			s.Recibida = &n
		}
		renglones = append(renglones, s)
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"pedido_id": v.Pedido.ID, "proveedor_nombre": v.Pedido.ProveedorNombre,
		"estado": string(v.Pedido.Estado), "enviado_en": fechaNula(v.Pedido.EnviadoEn), "fotos": len(v.Fotos), "renglones": renglones})
}

// recibirPedido: POST /api/celular/pedidos/{id}/recepcion; 201, o 200 si esa clave ya había entrado.
func (m *manejador) recibirPedido(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		Clave     string `json:"clave_solicitud"`
		Renglones []struct {
			ItemID   int64 `json:"item_id"`
			Esperada int64 `json:"esperada_milesimas"`
			Recibida int64 `json:"recibida_milesimas"`
		} `json:"renglones"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	rs := make([]dominio.RenglonRecibido, 0, len(e.Renglones))
	for _, x := range e.Renglones {
		rs = append(rs, dominio.RenglonRecibido{ItemID: x.ItemID, Esperada: dinero.Milesimas(x.Esperada), Recibida: dinero.Milesimas(x.Recibida)})
	}
	nueva, err := m.svc.RecibirPedido(r.Context(), id, e.Clave, rs)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusOK
	if nueva {
		estado = http.StatusCreated
	}
	servidor.ResponderJSON(w, estado, map[string]any{"guardada": true})
}

// subirFotoRemito: POST /api/celular/pedidos/{id}/recepcion/fotos con la foto cruda; 201, o 200 si ya estaba.
func (m *manejador) subirFotoRemito(w http.ResponseWriter, r *http.Request) {
	m.recibirFoto(w, r, m.svc.GuardarFotoRemito)
}

// verRecepcion: GET /api/pedidos/{id}/recepcion. «recepcion» es null si no hay ninguna sin cargar.
func (m *manejador) verRecepcion(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	v, err := m.svc.RecepcionDePedido(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	type renglon struct {
		ProductoID      int64 `json:"producto_id"`
		UnidadesPorPack int64 `json:"unidades_por_pack"`
		Esperada        int64 `json:"esperada_milesimas"`
		Recibida        int64 `json:"recibida_milesimas"`
	}
	var recepcion map[string]any
	if v.SinCargar {
		rs := make([]renglon, 0, len(v.Ultima.Renglones))
		for _, x := range v.Ultima.Renglones {
			rs = append(rs, renglon{x.ProductoID, x.UnidadesPorPack, int64(x.Esperada), int64(x.Recibida)})
		}
		recepcion = map[string]any{"recibida_en": fecha(v.Ultima.RecibidaEn), "faltaron": v.Ultima.Faltaron(), "renglones": rs}
	}
	fotos := make([]int64, 0, len(v.Fotos))
	for _, f := range v.Fotos {
		fotos = append(fotos, f.ID)
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"recepcion": recepcion, "fotos": fotos})
}

// fotoRemito: GET /api/pedidos/{id}/recepcion/fotos/{foto}.
func (m *manejador) fotoRemito(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	foto, ok := fotoDe(w, r)
	if !ok {
		return
	}
	f, b, err := m.svc.FotoRemito(r.Context(), id, foto)
	m.responderFoto(w, r, f, b, err)
}
