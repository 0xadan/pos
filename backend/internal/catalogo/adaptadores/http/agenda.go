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
)

// API de la agenda de proveedores (T-PC6-03, RF-90, RF-43, CP-71). Solo Dueño (shared/permisos).
// Importes *_centavos, cantidades *_milesimas, instantes RFC 3339 UTC, vence en día local.

// sinDatos lee un cuerpo vacío o `{}`; cualquier otra cosa es datos_invalidos.
func sinDatos(w http.ResponseWriter, r *http.Request) bool {
	var e struct{}
	if err := servidor.LeerJSON(w, r, &e); err != nil && !errors.Is(err, io.EOF) {
		invalido(w, "Los datos enviados no son válidos.")
		return false
	}
	return true
}

type compraDePedidoSalida struct {
	ID                int64   `json:"id"`
	Fecha             string  `json:"fecha"`
	NumeroComprobante *string `json:"numero_comprobante"`
	Origen            string  `json:"origen"`
	TotalCentavos     int64   `json:"total_centavos"`
}

type renglonComparacionSalida struct {
	ProductoID  int64  `json:"producto_id"`
	Descripcion string `json:"descripcion"`
	Pedido      int64  `json:"pedido_milesimas"`
	Recibido    int64  `json:"recibido_milesimas"`
	Faltante    int64  `json:"faltante_milesimas"`
	Sobrante    int64  `json:"sobrante_milesimas"`
	Situacion   string `json:"situacion"`
}

type resumenComparacionSalida struct {
	Completos int `json:"completos"`
	Faltan    int `json:"faltan"`
	DeMenos   int `json:"de_menos"`
	DeMas     int `json:"de_mas"`
	NoPedidos int `json:"no_pedidos"`
}

func (m *manejador) compararPedido(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	c, err := m.svc.Comparacion(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	compras := make([]compraDePedidoSalida, 0, len(c.Compras))
	for _, x := range c.Compras {
		compras = append(compras, compraDePedidoSalida{ID: x.ID, Fecha: x.Fecha, NumeroComprobante: x.NumeroComprobante,
			Origen: x.Origen, TotalCentavos: int64(x.TotalCentavos)})
	}
	renglones := make([]renglonComparacionSalida, 0, len(c.Renglones))
	for _, x := range c.Renglones {
		renglones = append(renglones, renglonComparacionSalida{ProductoID: x.ProductoID, Descripcion: x.Descripcion,
			Pedido: int64(x.Pedido), Recibido: int64(x.Recibido), Faltante: int64(x.Faltante), Sobrante: int64(x.Sobrante),
			Situacion: string(x.Situacion)})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"pedido_id": c.Pedido.ID, "proveedor_id": c.Pedido.ProveedorID, "proveedor_nombre": c.Pedido.ProveedorNombre,
		"estado": string(c.Pedido.Estado), "enviado_en": fechaNula(c.Pedido.EnviadoEn), "cerrado_en": fechaNula(c.Pedido.CerradoEn),
		"compras": compras, "renglones": renglones,
		"resumen": resumenComparacionSalida{Completos: c.Resumen.Completos, Faltan: c.Resumen.Faltan,
			DeMenos: c.Resumen.DeMenos, DeMas: c.Resumen.DeMas, NoPedidos: c.Resumen.NoPedidos},
	})
}

func (m *manejador) cerrarPedido(w http.ResponseWriter, r *http.Request, destino dominio.EstadoPedido) {
	id, ok := idDe(w, r)
	if !ok || !sinDatos(w, r) {
		return
	}
	v, err := m.svc.CerrarPedido(r.Context(), id, destino)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaPedido(v))
}

func (m *manejador) pedidoRecibido(w http.ResponseWriter, r *http.Request) {
	m.cerrarPedido(w, r, dominio.PedidoRecibido)
}

func (m *manejador) anularPedido(w http.ResponseWriter, r *http.Request) {
	m.cerrarPedido(w, r, dominio.PedidoAnulado)
}

// --- Pagos pendientes ---

type pagoPendienteSalida struct {
	ID                  int64   `json:"id"`
	ProveedorID         int64   `json:"proveedor_id"`
	ProveedorNombre     string  `json:"proveedor_nombre"`
	Concepto            string  `json:"concepto"`
	MontoCentavos       int64   `json:"monto_centavos"`
	Vence               string  `json:"vence"`
	Estado              string  `json:"estado"`
	Situacion           *string `json:"situacion"`
	DiasParaVencer      *int    `json:"dias_para_vencer"`
	UsuarioID           int64   `json:"usuario_id"`
	UsuarioNombre       string  `json:"usuario_nombre"`
	CerradoPorUsuarioID *int64  `json:"cerrado_por_usuario_id"`
	CerradoEn           *string `json:"cerrado_en"`
	CerradoPorNombre    string  `json:"cerrado_por_nombre"`
	CreatedAt           string  `json:"created_at"`
	Repite              *string `json:"repite"`
	// Siguiente va solo en la respuesta de marcar pagado, si anotó el del mes siguiente.
	Siguiente       *pagoSiguienteSalida `json:"siguiente,omitempty"`
	CompraID        *int64               `json:"compra_id"`
	ReabrePagoID    *int64               `json:"reabre_pago_id"`
	ReabiertoComoID *int64               `json:"reabierto_como_id"`
}

type pagoSiguienteSalida struct {
	ID    int64  `json:"id"`
	Vence string `json:"vence"`
}

func salidaPago(v servicio.PagoVista) pagoPendienteSalida {
	o := pagoPendienteSalida{ID: v.ID, ProveedorID: v.ProveedorID, ProveedorNombre: v.ProveedorNombre, Concepto: v.Concepto,
		MontoCentavos: int64(v.Monto), Vence: v.Vence, Estado: v.Estado, DiasParaVencer: v.DiasParaVencer,
		UsuarioID: v.UsuarioID, UsuarioNombre: v.UsuarioNombre, CerradoPorUsuarioID: v.CerradoPorID,
		CerradoEn: fechaNula(v.CerradoEn), CerradoPorNombre: v.CerradoPorNombre, CreatedAt: fecha(v.CreatedAt),
		CompraID: v.CompraID, ReabrePagoID: v.ReabrePagoID, ReabiertoComoID: v.ReabiertoComoID}
	if v.Situacion != nil {
		s := string(*v.Situacion)
		o.Situacion = &s
	}
	if v.RepiteDia != 0 {
		m := dominio.RepiteMensual
		o.Repite = &m
	}
	if v.Siguiente != nil {
		o.Siguiente = &pagoSiguienteSalida{ID: v.Siguiente.ID, Vence: v.Siguiente.Vence}
	}
	return o
}

type pagoEntrada struct {
	ClaveSolicitud  string          `json:"clave_solicitud"`
	ProveedorID     int64           `json:"proveedor_id"`
	Concepto        string          `json:"concepto"`
	MontoCentavos   dinero.Centavos `json:"monto_centavos"`
	Vence           string          `json:"vence"`
	AceptarRepetido bool            `json:"aceptar_repetido"`
	Repite          *string         `json:"repite"`
}

// altaPagoPendiente responde 201, o 200 si la clave ya se había usado con los mismos datos.
func (m *manejador) altaPagoPendiente(w http.ResponseWriter, r *http.Request) {
	var e pagoEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	repite := ""
	if e.Repite != nil {
		if repite = *e.Repite; repite != dominio.RepiteMensual {
			invalido(w, "Los datos enviados no son válidos.")
			return
		}
	}
	v, nueva, err := m.svc.AltaPagoPendiente(r.Context(), servicio.PedidoPago{ClaveSolicitud: e.ClaveSolicitud, Repite: repite,
		ProveedorID: e.ProveedorID, Concepto: e.Concepto, Monto: e.MontoCentavos, Vence: e.Vence, AceptarRepetido: e.AceptarRepetido})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusOK
	if nueva {
		estado = http.StatusCreated
	}
	servidor.ResponderJSON(w, estado, salidaPago(v))
}

func (m *manejador) listarPagosPendientes(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := servicio.FiltroPagos{Estado: q.Get("estado")}
	var ok bool
	if f.ProveedorID, ok = enteroParam(w, r, "proveedor_id"); !ok {
		return
	}
	if q.Has("limite") {
		n, err := strconv.Atoi(q.Get("limite"))
		if err != nil || n < 1 || n > 500 {
			invalido(w, "Ese número no es válido.")
			return
		}
		f.Limite = n
	}
	vs, err := m.svc.Pagos(r.Context(), f)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]pagoPendienteSalida, 0, len(vs))
	for _, v := range vs {
		out = append(out, salidaPago(v))
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejador) verPagoPendiente(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	v, err := m.svc.Pago(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaPago(v))
}

func (m *manejador) cerrarPago(w http.ResponseWriter, r *http.Request, destino string) {
	id, ok := idDe(w, r)
	if !ok || !sinDatos(w, r) {
		return
	}
	v, err := m.svc.CerrarPago(r.Context(), id, destino)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaPago(v))
}

func (m *manejador) pagoPagado(w http.ResponseWriter, r *http.Request) {
	m.cerrarPago(w, r, dominio.EstadoPagoPagado)
}

func (m *manejador) anularPagoPendiente(w http.ResponseWriter, r *http.Request) {
	m.cerrarPago(w, r, dominio.EstadoPagoAnulado)
}

func (m *manejador) reabrirPagoPendiente(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok || !sinDatos(w, r) {
		return
	}
	v, err := m.svc.ReabrirPago(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaPago(v))
}

type avisoPagoSalida struct {
	Codigo string         `json:"codigo"`
	Nivel  string         `json:"nivel"`
	Texto  string         `json:"texto"`
	Datos  map[string]any `json:"datos"`
}

func (m *manejador) avisosPagosPendientes(w http.ResponseWriter, r *http.Request) {
	avs, err := m.svc.AvisosPagos(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]avisoPagoSalida, 0, len(avs))
	for _, a := range avs {
		out = append(out, avisoPagoSalida{Codigo: a.Codigo, Nivel: a.Nivel, Texto: a.Texto, Datos: map[string]any{
			"pago_pendiente_id": a.PagoID, "proveedor_id": a.ProveedorID, "proveedor_nombre": a.ProveedorNombre,
			"concepto": a.Concepto, "monto_centavos": int64(a.Monto), "vence": a.Vence, "dias_para_vencer": a.DiasParaVencer,
		}})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"avisos": out})
}
