package http

import (
	"net/http"
	"strconv"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

// Contingencia fiscal (T-PC3-08, ADR 0045). Estas rutas nunca escriben en el log el cuerpo del pedido, el documento del
// receptor ni texto de ARCA.

type receptorEnmascaradoSalida struct {
	DocTipo           int    `json:"doc_tipo"`
	DocNroEnmascarado string `json:"doc_nro_enmascarado"`
	CondicionIVA      int    `json:"condicion_iva"`
}

type rechazoSalida struct {
	Codigo  int    `json:"codigo"`
	Mensaje string `json:"mensaje"`
}

type pendienteSalida struct {
	ID            int64                     `json:"id"`
	VentaID       *int64                    `json:"venta_id"`
	PagoID        *int64                    `json:"pago_id"`
	CUIT          string                    `json:"cuit"`
	PuntoVenta    int                       `json:"punto_venta"`
	TipoCbte      int                       `json:"tipo_cbte"`
	Numero        *int64                    `json:"numero"`
	FechaCbte     *string                   `json:"fecha_cbte"`
	LimiteFecha   *string                   `json:"limite_fecha"`
	MontoCentavos int64                     `json:"monto_centavos"`
	Estado        string                    `json:"estado"`
	Intentos      int                       `json:"intentos"`
	Creado        string                    `json:"creado"`
	Motivo        string                    `json:"motivo"`
	Codigo        *string                   `json:"codigo"`
	Receptor      receptorEnmascaradoSalida `json:"receptor"`
	Rechazo       []rechazoSalida           `json:"rechazo"`
	Acciones      []string                  `json:"acciones"`
	Alerta        bool                      `json:"alerta"`
	Reintentable  bool                      `json:"reintentable"` // T-DIS-06: «Reintentar ahora»
	EsperaAID     *int64                    `json:"espera_a_id,omitempty"`
}

type eventoSalida struct {
	ID      int64   `json:"id"`
	Evento  string  `json:"evento"`
	Estado  string  `json:"estado"`
	Motivo  string  `json:"motivo"`
	Codigo  *string `json:"codigo"`
	VentaID *int64  `json:"venta_id"`
	PagoID  *int64  `json:"pago_id"`
	// CobroRecibidoID: el cobro sin venta cuya factura se pidió; null en los pedidos de una venta o de un cobro de cuenta.
	CobroRecibidoID *int64 `json:"cobro_recibido_id"`
	Intentos        int    `json:"intentos"`
	Creado          string `json:"creado"`
	Alerta          bool   `json:"alerta"`
	sinFacturaSalida
}

// sinFacturaSalida es lo cobrado sin factura («Ventas sin factura»).
type sinFacturaSalida struct {
	Medio         string  `json:"medio"`
	CuentaNombre  *string `json:"cuenta_nombre"`
	MontoCentavos int64   `json:"monto_centavos"`
	NumeroTicket  *int64  `json:"numero_ticket"`
}

func sinFactura(d servicio.DatosSinFactura) sinFacturaSalida {
	return sinFacturaSalida{Medio: d.Medio, CuentaNombre: d.CuentaNombre, MontoCentavos: d.MontoCentavos, NumeroTicket: d.NumeroTicket}
}

type descartadoSalida struct {
	ComprobanteID int64  `json:"comprobante_id"`
	VentaID       *int64 `json:"venta_id"`
	Creado        string `json:"creado"`
	Descartado    string `json:"descartado"`
	Motivo        string `json:"motivo"`
	sinFacturaSalida
}

type omitidoSalida struct {
	EventoID int64  `json:"evento_id"`
	VentaID  *int64 `json:"venta_id"`
	PagoID   *int64 `json:"pago_id"`
	Creado   string `json:"creado"`
	Alerta   bool   `json:"alerta"`
	sinFacturaSalida
}

// GET /api/fiscal/pendientes
func (m *manejador) pendientes(w http.ResponseWriter, r *http.Request) {
	p, err := m.svc.Pendientes(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	cs := make([]pendienteSalida, 0, len(p.Comprobantes))
	for _, c := range p.Comprobantes {
		rech := make([]rechazoSalida, 0, len(c.Rechazo))
		for _, x := range c.Rechazo {
			rech = append(rech, rechazoSalida{Codigo: x.Codigo, Mensaje: x.Mensaje})
		}
		cs = append(cs, pendienteSalida{ID: c.ID, VentaID: c.VentaID, PagoID: c.PagoID, CUIT: c.CUIT, PuntoVenta: c.PuntoVenta,
			TipoCbte: c.TipoCbte, Numero: c.Numero, FechaCbte: c.FechaCbte, LimiteFecha: c.LimiteFecha, MontoCentavos: c.MontoCentavos,
			Estado: c.Estado, Intentos: c.Intentos, Creado: db.Fecha(c.Creado), Motivo: c.Motivo, Codigo: c.Codigo,
			Receptor: receptorEnmascaradoSalida{DocTipo: c.Receptor.DocTipo, DocNroEnmascarado: c.Receptor.DocNroEnmascarado, CondicionIVA: c.Receptor.CondicionIVA},
			Rechazo:  rech, Acciones: c.Acciones, Alerta: c.Alerta, Reintentable: c.Reintentable, EsperaAID: c.EsperaAID})
	}
	es := make([]eventoSalida, 0, len(p.Eventos))
	for _, e := range p.Eventos {
		es = append(es, eventoSalida{ID: e.ID, Evento: e.Evento, Estado: e.Estado, Motivo: e.Motivo, Codigo: e.Codigo, VentaID: e.VentaID,
			PagoID: e.PagoID, CobroRecibidoID: e.CobroRecibidoID, Intentos: e.Intentos, Creado: db.Fecha(e.Creado), Alerta: e.Alerta, sinFacturaSalida: sinFactura(e.DatosSinFactura)})
	}
	os := make([]omitidoSalida, 0, len(p.Omitidos))
	for _, o := range p.Omitidos {
		os = append(os, omitidoSalida{EventoID: o.EventoID, VentaID: o.VentaID, PagoID: o.PagoID, Creado: db.Fecha(o.Creado), Alerta: o.Alerta, sinFacturaSalida: sinFactura(o.DatosSinFactura)})
	}
	ds := make([]descartadoSalida, 0, len(p.Descartados))
	for _, d := range p.Descartados {
		ds = append(ds, descartadoSalida{ComprobanteID: d.ComprobanteID, VentaID: d.VentaID, Creado: db.Fecha(d.Creado),
			Descartado: db.Fecha(d.Descartado), Motivo: d.Motivo, sinFacturaSalida: sinFactura(d.DatosSinFactura)})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"alertas": p.Alertas, "comprobantes": cs, "eventos": es, "omitidos": os, "descartados": ds})
}

func idDe(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		servidor.ResponderError(w, http.StatusNotFound, dominio.CodigoNoExiste, dominio.ErrComprobanteNoExiste.Mensaje)
		return 0, false
	}
	return id, true
}

// POST /api/fiscal/pendientes/{id}/reintentar (T-DIS-06): adelanta el reintento automático de la emisión. Sin cuerpo
// ni PIN: no cambia estado (ver servicio.ReintentarAhora). 200 {resultado: ADELANTADO | EN_CURSO}.
func (m *manejador) reintentar(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	res, err := m.svc.ReintentarAhora(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]string{"resultado": string(res)})
}

type receptorEntrada struct {
	DocTipo      int    `json:"doc_tipo"`
	DocNro       string `json:"doc_nro"`
	CondicionIVA int    `json:"condicion_iva"`
}

// POST /api/fiscal/comprobantes/{id}/receptor {pin}
func (m *manejador) receptor(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		PIN registro.Secreto `json:"pin"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.cuerpoInvalido(w)
		return
	}
	rec, err := m.svc.ReceptorCompleto(r.Context(), id, e.PIN)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store") // lleva el documento completo
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"doc_tipo": rec.DocTipo, "doc_nro": rec.DocNro, "condicion_iva": rec.CondicionIVA})
}

// POST /api/fiscal/comprobantes/{id}/reenviar {pin, receptor|null, motivo?}
func (m *manejador) reenviar(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		PIN      registro.Secreto `json:"pin"`
		Receptor *receptorEntrada `json:"receptor"`
		Motivo   string           `json:"motivo"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.cuerpoInvalido(w)
		return
	}
	p := servicio.PedidoReenvio{PIN: e.PIN, Motivo: e.Motivo}
	if e.Receptor != nil {
		p.Receptor = &dominio.Receptor{DocTipo: e.Receptor.DocTipo, DocNro: e.Receptor.DocNro, CondicionIVA: e.Receptor.CondicionIVA}
	}
	c, err := m.svc.Reenviar(r.Context(), id, p)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, aSalida(c))
}

// POST /api/fiscal/comprobantes/{id}/descartar {pin, motivo}
func (m *manejador) descartar(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		PIN    registro.Secreto `json:"pin"`
		Motivo string           `json:"motivo"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.cuerpoInvalido(w)
		return
	}
	c, err := m.svc.Descartar(r.Context(), id, servicio.PedidoDescarte{PIN: e.PIN, Motivo: e.Motivo})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, aSalida(c))
}

// POST /api/fiscal/comprobantes/{id}/destrabar {pin, motivo, confirmar_conflicto?, numero_arca?}
func (m *manejador) destrabar(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		PIN                registro.Secreto `json:"pin"`
		Motivo             string           `json:"motivo"`
		ConfirmarConflicto bool             `json:"confirmar_conflicto"`
		NumeroARCA         *int64           `json:"numero_arca"` // en una DETENIDA o en conflicto que ya estaba en ARCA
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.cuerpoInvalido(w)
		return
	}
	p := servicio.PedidoDestrabe{PIN: e.PIN, Motivo: e.Motivo, ConfirmarConflicto: e.ConfirmarConflicto}
	if e.NumeroARCA != nil {
		if p.NumeroARCA = *e.NumeroARCA; p.NumeroARCA <= 0 {
			m.cuerpoInvalido(w)
			return
		}
	}
	res, err := m.svc.Destrabar(r.Context(), id, p)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"resultado": res.Resultado, "comprobante": aSalida(res.Comprobante)})
}

type ladoSalida struct {
	Numero            int64  `json:"numero"`
	FechaCbte         string `json:"fecha_cbte"`
	MontoCentavos     int64  `json:"monto_centavos"`
	DocTipo           int    `json:"doc_tipo"`
	DocNroEnmascarado string `json:"doc_nro_enmascarado"`
}

func lado(l servicio.LadoCbte) ladoSalida {
	return ladoSalida{Numero: l.Numero, FechaCbte: l.FechaCbte, MontoCentavos: l.MontoCentavos, DocTipo: l.DocTipo, DocNroEnmascarado: l.DocNroEnmascarado}
}

// responderConflicto es el 409 conflicto_arca: los dos lados van dentro del objeto de error, junto a codigo y mensaje.
func responderConflicto(w http.ResponseWriter, c *servicio.ConflictoARCA) {
	servidor.ResponderJSON(w, http.StatusConflict, map[string]any{"error": map[string]any{
		"codigo": "conflicto_arca", "mensaje": dominio.ErrConflictoARCA.Mensaje, "arca": lado(c.ARCA), "propio": lado(c.Propio)}})
}
