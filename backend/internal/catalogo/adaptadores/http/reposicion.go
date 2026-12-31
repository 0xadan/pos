package http

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/whatsapp"
)

// API de reposición y pedidos al proveedor (T-PC6-02, RF-18, RF-90, CP-70). Solo Dueño
// (shared/permisos). Importes *_centavos, cantidades *_milesimas.

// telefonoSalida devuelve el teléfono normalizado (nil si no es válido) y si lo es.
func telefonoSalida(tel *string) (*string, bool) {
	if tel == nil {
		return nil, false
	}
	n := whatsapp.NormalizarTelefonoAR(*tel)
	if n == "" {
		return nil, false
	}
	return &n, true
}

type itemReposicionSalida struct {
	ProductoID       int64   `json:"producto_id"`
	Nombre           string  `json:"nombre"`
	Marca            *string `json:"marca"`
	Tipo             string  `json:"tipo"`
	RubroID          int64   `json:"rubro_id"`
	RubroNombre      string  `json:"rubro_nombre"`
	CategoriaID      int64   `json:"categoria_id"`
	CategoriaNombre  string  `json:"categoria_nombre"`
	Vendido          int64   `json:"vendido_milesimas"`
	CantidadSugerida int64   `json:"cantidad_sugerida_milesimas"`
	Tickets          int64   `json:"tickets"`
	UnidadesPorPack  int64   `json:"unidades_por_pack"`
	UltimoCosto      int64   `json:"ultimo_costo_centavos"`
	CostoReal        bool    `json:"costo_real"`
	// StockMilesimas y StockAvisoMilesimas: lo que queda y el límite de aviso; null sin control de stock.
	StockMilesimas      *int64 `json:"stock_milesimas"`
	StockAvisoMilesimas *int64 `json:"stock_aviso_milesimas"`
	// StockMinimoMilesimas es «Avisar con»; null sin mínimo o sin control de stock.
	StockMinimoMilesimas *int64 `json:"stock_minimo_milesimas"`
	// Anotado es la marca «Se acabó» o «Queda poco»; null si nadie lo anotó.
	Anotado *anotadoSalida `json:"anotado"`
	// Motivo: SE_ACABO, QUEDA_POCO o SE_VENDE; el pedido lo guarda (RF-78).
	Motivo string `json:"motivo"`
}

func salidaItemsReposicion(items []dominio.ItemReposicion) []itemReposicionSalida {
	out := make([]itemReposicionSalida, 0, len(items))
	for _, it := range items {
		var anotado *anotadoSalida
		if it.Anotado != nil {
			a := salidaAnotado(*it.Anotado)
			anotado = &a
		}
		out = append(out, itemReposicionSalida{
			ProductoID: it.ProductoID, Nombre: it.Nombre, Marca: it.Marca, Tipo: string(it.Tipo),
			RubroID: it.RubroID, RubroNombre: it.RubroNombre, CategoriaID: it.CategoriaID, CategoriaNombre: it.CategoriaNombre,
			Vendido: int64(it.Vendido), CantidadSugerida: int64(it.CantidadSugerida), Tickets: it.Tickets,
			UnidadesPorPack: it.UnidadesPorPack, UltimoCosto: int64(it.UltimoCosto), CostoReal: it.CostoReal,
			StockMilesimas: entero(it.StockMilesimas), StockAvisoMilesimas: entero(it.StockAvisoMilesimas),
			StockMinimoMilesimas: entero(it.StockMinimoMilesimas), Anotado: anotado, Motivo: string(it.Motivo()),
		})
	}
	return out
}

type grupoReposicionSalida struct {
	ProveedorID         int64                  `json:"proveedor_id"`
	ProveedorNombre     string                 `json:"proveedor_nombre"`
	ProveedorActivo     bool                   `json:"proveedor_activo"`
	Telefono            *string                `json:"telefono"`
	TelefonoNormalizado *string                `json:"telefono_normalizado"`
	TelefonoValido      bool                   `json:"telefono_valido"`
	Items               []itemReposicionSalida `json:"items"`
	// Anotados con «Se acabó» y cuántos de esos no están en el pedido en borrador (0 sin borrador).
	Anotados         int `json:"anotados"`
	FueraDelBorrador int `json:"anotados_fuera_del_borrador"`
	// Días que se miraron en este proveedor.
	Dias              int  `json:"dias"`
	DesdeUltimaCompra bool `json:"desde_ultima_compra"`
}

func (m *manejador) verReposicion(w http.ResponseWriter, r *http.Request) {
	dias := 0
	// desde=ultima_compra: cada proveedor, desde su última compra (RF-18). No va con días ni con proveedor.
	if r.URL.Query().Get("desde") == "ultima_compra" {
		rep, err := m.svc.ReposicionDesdeCompras(r.Context())
		if err != nil {
			m.responderFallo(w, r, err)
			return
		}
		responderReposicion(w, rep)
		return
	}
	if v := r.URL.Query().Get("dias"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > dominio.DiasReposicionMaximo {
			invalido(w, "Elegí entre 1 y 90 días.")
			return
		}
		dias = n
	}
	prov, ok := enteroParam(w, r, "proveedor_id")
	if !ok {
		return
	}
	rep, err := m.svc.Reposicion(r.Context(), dias, prov)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	responderReposicion(w, rep)
}

func responderReposicion(w http.ResponseWriter, rep dominio.Reposicion) {
	grupos := make([]grupoReposicionSalida, 0, len(rep.Grupos))
	for _, g := range rep.Grupos {
		norm, valido := telefonoSalida(g.Telefono)
		grupos = append(grupos, grupoReposicionSalida{ProveedorID: g.ProveedorID, ProveedorNombre: g.ProveedorNombre,
			ProveedorActivo: g.Activo, Telefono: g.Telefono, TelefonoNormalizado: norm, TelefonoValido: valido,
			Items: salidaItemsReposicion(g.Items), Anotados: g.Anotados, FueraDelBorrador: g.FueraDelBorrador,
			Dias: g.Dias, DesdeUltimaCompra: g.DesdeUltimaCompra})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"dias": rep.Dias, "desde_ultima_compra": rep.DesdeUltimaCompra, "desde_fecha": rep.DesdeFecha, "hasta_fecha": rep.HastaFecha,
		"grupos": grupos, "sin_proveedor": salidaItemsReposicion(rep.SinProveedor),
	})
}

type resumenPedidoSalida struct {
	ID              int64   `json:"id"`
	ProveedorID     int64   `json:"proveedor_id"`
	ProveedorNombre string  `json:"proveedor_nombre"`
	TelefonoValido  bool    `json:"telefono_valido"`
	UsuarioID       int64   `json:"usuario_id"`
	UsuarioNombre   string  `json:"usuario_nombre"`
	Estado          string  `json:"estado"`
	IncluyeCostos   bool    `json:"incluye_costos"`
	CantidadItems   int64   `json:"cantidad_items"`
	EnviadoEn       *string `json:"enviado_en"`
	CerradoEn       *string `json:"cerrado_en"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
	// TotalCosto: el guardado al enviar o, en un borrador, con los costos de hoy. Llega: AAAA-MM-DD.
	TotalCosto *int64  `json:"total_costo_estimado_centavos"`
	Llega      *string `json:"llega"`
	// Encargo: null si no se mandó al celular de quien compra (RF-78).
	Encargo *resumenEncargoSalida `json:"encargo"`
	// Recepcion: null si no hay nada recibido con el celular y sin cargar (RF-98).
	Recepcion *resumenRecepcionSalida `json:"recepcion"`
}

type resumenEncargoSalida struct {
	CompradorNombre string `json:"comprador_nombre"`
	Respondidos     int64  `json:"respondidos"`
	Terminada       bool   `json:"terminada"`
	ConCompra       bool   `json:"con_compra"`
}

func salidaResumenEncargo(e *dominio.ResumenEncargo) *resumenEncargoSalida {
	if e == nil {
		return nil
	}
	return &resumenEncargoSalida{e.CompradorNombre, e.Respondidos, e.Terminada, e.ConCompra}
}

func (m *manejador) listarPedidos(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := servicio.FiltroPedidos{Estado: dominio.EstadoPedido(q.Get("estado"))}
	var ok bool
	if f.ProveedorID, ok = enteroParam(w, r, "proveedor_id"); !ok {
		return
	}
	if f.DesdeID, ok = enteroParam(w, r, "desde_id"); !ok {
		return
	}
	if v := q.Get("limite"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 500 {
			invalido(w, "Ese número no es válido.")
			return
		}
		f.Limite = n
	}
	rs, err := m.svc.Pedidos(r.Context(), f)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]resumenPedidoSalida, 0, len(rs))
	for _, p := range rs {
		_, valido := telefonoSalida(p.Telefono)
		out = append(out, resumenPedidoSalida{ID: p.ID, ProveedorID: p.ProveedorID, ProveedorNombre: p.ProveedorNombre,
			TelefonoValido: valido, UsuarioID: p.UsuarioID, UsuarioNombre: p.UsuarioNombre, Estado: string(p.Estado),
			IncluyeCostos: p.IncluyeCostos, CantidadItems: p.CantidadItems, EnviadoEn: fechaNula(p.EnviadoEn),
			CerradoEn: fechaNula(p.CerradoEn), CreatedAt: fecha(p.CreatedAt), UpdatedAt: fecha(p.UpdatedAt),
			TotalCosto: entero(p.TotalEstimado), Llega: p.Llega, Encargo: salidaResumenEncargo(p.Encargo),
			Recepcion: salidaResumenRecepcion(p.Recepcion)})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

type itemPedidoSalida struct {
	ID              int64  `json:"id"`
	ProductoID      int64  `json:"producto_id"`
	Tipo            string `json:"tipo"`
	Descripcion     string `json:"descripcion"`
	Cantidad        int64  `json:"cantidad_milesimas"`
	UnidadesPorPack int64  `json:"unidades_por_pack"`
	Sugerida        *int64 `json:"cantidad_sugerida_milesimas"`
	UltimoCosto     *int64 `json:"ultimo_costo_centavos"`
	Piezas          *int64 `json:"piezas"`
	// Motivo: null si se agregó a mano.
	Motivo *string `json:"motivo"`
}

type pedidoSalida struct {
	ID                  int64              `json:"id"`
	ProveedorID         int64              `json:"proveedor_id"`
	ProveedorNombre     string             `json:"proveedor_nombre"`
	ProveedorTelefono   *string            `json:"proveedor_telefono"`
	TelefonoNormalizado *string            `json:"telefono_normalizado"`
	TelefonoValido      bool               `json:"telefono_valido"`
	UsuarioID           int64              `json:"usuario_id"`
	UsuarioNombre       string             `json:"usuario_nombre"`
	Estado              string             `json:"estado"`
	IncluyeCostos       bool               `json:"incluye_costos"`
	TextoVistaPrevia    string             `json:"texto_vista_previa"`
	TextoEnviado        *string            `json:"texto_enviado"`
	URLWhatsApp         *string            `json:"url_whatsapp"`
	TotalCosto          *int64             `json:"total_costo_estimado_centavos"`
	EnviadoEn           *string            `json:"enviado_en"`
	CerradoEn           *string            `json:"cerrado_en"`
	CreatedAt           string             `json:"created_at"`
	UpdatedAt           string             `json:"updated_at"`
	Items               []itemPedidoSalida `json:"items"`
	ProveedorContacto   *string            `json:"proveedor_contacto"`
	ContactoEnvio       *string            `json:"contacto_envio"`
	MedioEnvio          *string            `json:"medio_envio"`
	Llega               *string            `json:"llega"`
	Encargado           bool               `json:"encargado"`
}

func salidaPedido(v servicio.PedidoVista) pedidoSalida {
	norm, valido := telefonoSalida(v.ProveedorTelefono)
	var url *string
	if valido {
		// El enlace sale del texto que vale (el guardado desde ENVIADO) y del teléfono de hoy.
		if e := whatsapp.Enlace(*v.ProveedorTelefono, v.TextoVistaPrevia); e != "" {
			url = &e
		}
	}
	var total *int64
	if v.TotalCostoEstimado != nil {
		t := int64(*v.TotalCostoEstimado)
		total = &t
	}
	items := make([]itemPedidoSalida, 0, len(v.Items))
	for _, it := range v.Items {
		o := itemPedidoSalida{ID: it.ID, ProductoID: it.ProductoID, Tipo: string(it.Tipo), Descripcion: it.Descripcion,
			Cantidad: int64(it.Cantidad), UnidadesPorPack: it.UnidadesPorPack, Piezas: it.Piezas, Motivo: motivoSalida(it.Motivo)}
		if it.Sugerida != nil {
			s := int64(*it.Sugerida)
			o.Sugerida = &s
		}
		if it.UltimoCosto != nil {
			c := int64(*it.UltimoCosto)
			o.UltimoCosto = &c
		}
		items = append(items, o)
	}
	return pedidoSalida{ID: v.ID, ProveedorID: v.ProveedorID, ProveedorNombre: v.ProveedorNombre,
		ProveedorTelefono: v.ProveedorTelefono, TelefonoNormalizado: norm, TelefonoValido: valido,
		UsuarioID: v.UsuarioID, UsuarioNombre: v.UsuarioNombre, Estado: string(v.Estado), IncluyeCostos: v.IncluyeCostos,
		TextoVistaPrevia: v.TextoVistaPrevia, TextoEnviado: v.TextoEnviado, URLWhatsApp: url, TotalCosto: total,
		EnviadoEn: fechaNula(v.EnviadoEn), CerradoEn: fechaNula(v.CerradoEn), CreatedAt: fecha(v.CreatedAt),
		UpdatedAt: fecha(v.UpdatedAt), Items: items,
		ProveedorContacto: v.ProveedorContacto, ContactoEnvio: v.ContactoEnvio, MedioEnvio: v.MedioEnvio, Llega: v.Llega, Encargado: v.Encargado}
}

type itemPedidoEntrada struct {
	ProductoID      int64  `json:"producto_id"`
	Cantidad        int64  `json:"cantidad_milesimas"`
	UnidadesPorPack int64  `json:"unidades_por_pack"`
	Sugerida        *int64 `json:"cantidad_sugerida_milesimas"`
	Piezas          *int64 `json:"piezas"`
	// Motivo: el de la lista sugerida; sin él vale el que ya tenía el renglón.
	Motivo string `json:"motivo"`
}

type pedidoEntrada struct {
	ProveedorID   int64               `json:"proveedor_id"`
	IncluyeCostos bool                `json:"incluye_costos"`
	Items         []itemPedidoEntrada `json:"items"`
}

var camposPedido = map[string]bool{"proveedor_id": false, "incluye_costos": false, "items": false}

func (e pedidoEntrada) datos() dominio.DatosPedido {
	d := dominio.DatosPedido{ProveedorID: e.ProveedorID, IncluyeCostos: e.IncluyeCostos}
	for _, it := range e.Items {
		x := dominio.DatosItemPedido{ProductoID: it.ProductoID, Cantidad: dinero.Milesimas(it.Cantidad), UnidadesPorPack: it.UnidadesPorPack, Piezas: it.Piezas,
			Motivo: dominio.MotivoPedido(it.Motivo)}
		if it.Sugerida != nil {
			s := dinero.Milesimas(*it.Sugerida)
			x.Sugerida = &s
		}
		d.Items = append(d.Items, x)
	}
	return d
}

func (m *manejador) crearPedido(w http.ResponseWriter, r *http.Request) {
	var e pedidoEntrada
	if !leerCompleto(w, r, &e, camposPedido) {
		return
	}
	v, err := m.svc.CrearPedido(r.Context(), e.datos())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, salidaPedido(v))
}

func (m *manejador) verPedido(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	v, err := m.svc.Pedido(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaPedido(v))
}

func (m *manejador) modificarPedido(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e pedidoEntrada
	if !leerCompleto(w, r, &e, camposPedido) {
		return
	}
	v, err := m.svc.ModificarPedido(r.Context(), id, e.datos())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaPedido(v))
}

func (m *manejador) descartarPedido(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	m.sinCuerpo(w, r, m.svc.DescartarPedido(r.Context(), id))
}

func (m *manejador) enviarPedido(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		IncluyeCostos *bool  `json:"incluye_costos"`
		Medio         string `json:"medio"`
		Llega         string `json:"llega"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil && !errors.Is(err, io.EOF) {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	v, err := m.svc.EnviarPedido(r.Context(), id, e.IncluyeCostos, servicio.EnvioPedido{Medio: e.Medio, Llega: e.Llega})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaPedido(v))
}
