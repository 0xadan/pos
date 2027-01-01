package http

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

type cobroRecibidoSalida struct {
	ID                int64                   `json:"id"`
	CuentaCobroID     int64                   `json:"cuenta_cobro_id"`
	CuentaNombre      string                  `json:"cuenta_nombre"`
	OperacionID       string                  `json:"operacion_id"`
	MontoCentavos     int64                   `json:"monto_centavos"`
	FechaPago         string                  `json:"fecha_pago"`
	Tipo              string                  `json:"tipo"`
	Estado            string                  `json:"estado"`
	PagoID            *int64                  `json:"pago_id"`
	VentaNumeroTicket *int64                  `json:"venta_numero_ticket"`
	E2EFin            *string                 `json:"e2e_fin"`
	Comprobante       *comprobanteCobroSalida `json:"comprobante"`
	MotivoARevisar    *string                 `json:"motivo_a_revisar"`
	NombrePagador     string                  `json:"nombre_pagador,omitempty"`
	Medio             string                  `json:"medio,omitempty"`
	VentaFacturada    *bool                   `json:"venta_facturada,omitempty"`
	MarcadoPor        string                  `json:"marcado_por,omitempty"`
	MontoDevuelto     int64                   `json:"monto_devuelto_centavos,omitempty"`
	MontoAFacturar    *int64                  `json:"monto_a_facturar_centavos,omitempty"` // solo con devolución; 0 = se devolvió todo
	VentaSugerida     *int64                  `json:"venta_sugerida,omitempty"`
	PagoAnotado       *pagoAnotadoSalida      `json:"pago_anotado,omitempty"`
	Tickets           []ticketEsperandoSalida `json:"tickets,omitempty"`
	Fiados            []fiadoPosibleSalida    `json:"fiados,omitempty"`
	// FacturaPedida: la factura ya se pidió y todavía no salió, a mano o por el Cierre Z (ADR 0114). La lee «Elegir el
	// cobro» para no decir «Todavía sin factura» de un cobro que la tiene en camino.
	FacturaPedida bool `json:"factura_pedida"`
}

// fiadoPosibleSalida es un cliente que debe justo ese monto de algo ya facturado (motivo fiado_facturado).
type fiadoPosibleSalida struct {
	ClienteID     int64  `json:"cliente_id"`
	Cliente       string `json:"cliente"`
	MontoCentavos int64  `json:"monto_centavos"`
	SaldoCompleto bool   `json:"saldo_completo"`
}

func salidaFiados(lista []dominio.FiadoPosible) []fiadoPosibleSalida {
	var out []fiadoPosibleSalida
	for _, f := range lista {
		out = append(out, fiadoPosibleSalida{ClienteID: f.ClienteID, Cliente: f.Cliente, MontoCentavos: int64(f.Monto), SaldoCompleto: f.SaldoCompleto})
	}
	return out
}

type ticketEsperandoSalida struct {
	VentaID       int64  `json:"venta_id"`
	NumeroTicket  int64  `json:"numero_ticket"`
	Hora          string `json:"hora"`
	TotalCentavos int64  `json:"total_centavos"`
	EnEspera      bool   `json:"en_espera"`
	Estado        string `json:"estado"`
}

type pagoAnotadoSalida struct {
	FechaHora     string `json:"fecha_hora"`
	Cliente       string `json:"cliente"`
	MontoCentavos int64  `json:"monto_centavos"`
}

type comprobanteCobroSalida struct {
	ID              int64  `json:"id"`
	Estado          string `json:"estado"`
	Numero          *int64 `json:"numero"`
	MontoCentavos   int64  `json:"monto_centavos"`
	CobroRecibidoID int64  `json:"cobro_recibido_id"`
	PuntoVenta      int    `json:"punto_venta"`
}

func salidaCobro(c dominio.CobroRecibido) cobroRecibidoSalida {
	var e2e, motivo *string
	if c.E2EFin != "" {
		v := c.E2EFin
		e2e = &v
	}
	if c.MotivoARevisar != "" {
		v := string(c.MotivoARevisar)
		motivo = &v
	}
	var cbte *comprobanteCobroSalida
	if c.Comprobante != nil {
		cbte = &comprobanteCobroSalida{ID: c.Comprobante.ID, Estado: c.Comprobante.Estado, Numero: c.Comprobante.Numero,
			MontoCentavos: c.Comprobante.Monto, CobroRecibidoID: c.Comprobante.CobroRecibidoID, PuntoVenta: c.Comprobante.PuntoVenta}
	}
	var facturada *bool
	if c.VentaNumeroTicket != nil {
		facturada = &c.VentaFacturada
	}
	var anotado *pagoAnotadoSalida
	if p := c.PagoAnotado; p != nil {
		anotado = &pagoAnotadoSalida{FechaHora: db.Fecha(p.Fecha), Cliente: p.Cliente, MontoCentavos: int64(p.Monto)}
	}
	tickets := salidaTickets(c.Tickets)
	var aFacturar *int64
	if c.MontoDevuelto > 0 {
		aFacturar = new(int64(c.MontoAFacturar()))
	}
	return cobroRecibidoSalida{
		Tickets:       tickets,
		Fiados:        salidaFiados(c.Fiados),
		MontoDevuelto: int64(c.MontoDevuelto), MontoAFacturar: aFacturar,
		NombrePagador: c.NombrePagador, Medio: c.Medio, VentaFacturada: facturada, MarcadoPor: c.MarcadoPor,
		VentaSugerida: c.VentaSugerida, PagoAnotado: anotado,
		FacturaPedida:     c.FacturaPedida || c.FacturaEnCola,
		ID:                c.ID,
		CuentaCobroID:     c.CuentaCobroID,
		CuentaNombre:      c.CuentaNombre,
		OperacionID:       c.OperacionID,
		MontoCentavos:     int64(c.Monto),
		FechaPago:         db.Fecha(c.FechaPago),
		Tipo:              string(c.Tipo),
		Estado:            string(c.Estado),
		PagoID:            c.PagoID,
		VentaNumeroTicket: c.VentaNumeroTicket,
		E2EFin:            e2e,
		Comprobante:       cbte,
		MotivoARevisar:    motivo,
	}
}

type cuentaConsultaSalida struct {
	CuentaCobroID    int64   `json:"cuenta_cobro_id"`
	CuentaNombre     string  `json:"cuenta_nombre"`
	VerCobros        bool    `json:"ver_cobros"`
	SonidoCobros     bool    `json:"sonido_cobros"`
	RubroID          *int64  `json:"rubro_id"`
	UltimaConsultaEn *string `json:"ultima_consulta_en"`
	UltimoIntentoEn  string  `json:"ultimo_intento_en"`
	EstadoConsulta   string  `json:"estado_consulta"`
}

type configurarCobrosEntrada struct {
	VerCobros    bool              `json:"ver_cobros"`
	SonidoCobros bool              `json:"sonido_cobros"`
	PIN          *registro.Secreto `json:"pin"`
}

func (m *manejador) listarCobrosRecibidos(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var cuentaID int64
	if raw := q.Get("cuenta_cobro_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			m.responderFallo(w, r, dominio.DatosInvalidos("El identificador de cuenta no es válido."))
			return
		}
		cuentaID = id
	}
	estado := dominio.EstadoCobroRecibido(q.Get("estado"))
	limite := 100
	if raw := q.Get("limite"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 || n > 500 {
			m.responderFallo(w, r, dominio.DatosInvalidos("El límite indicado no es válido."))
			return
		}
		limite = n
	}

	cobros, cuentas, err := m.svc.ListarCobrosRecibidos(r.Context(), cuentaID, estado, limite)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}

	cobrosOut := make([]cobroRecibidoSalida, 0, len(cobros))
	for _, c := range cobros {
		cobrosOut = append(cobrosOut, salidaCobro(c))
	}

	cuentasOut := make([]cuentaConsultaSalida, 0, len(cuentas))
	for _, e := range cuentas {
		var ultima *string
		if e.UltimaConsultaEn != nil {
			f := db.Fecha(*e.UltimaConsultaEn)
			ultima = &f
		}
		ultimo := ""
		if !e.UltimoIntentoEn.IsZero() {
			ultimo = db.Fecha(e.UltimoIntentoEn)
		}
		var rubro *int64
		if e.RubroID > 0 {
			rubro = &e.RubroID
		}
		cuentasOut = append(cuentasOut, cuentaConsultaSalida{
			CuentaCobroID:    e.CuentaCobroID,
			CuentaNombre:     e.CuentaNombre,
			VerCobros:        e.VerCobros,
			SonidoCobros:     e.SonidoCobros,
			RubroID:          rubro,
			UltimaConsultaEn: ultima,
			UltimoIntentoEn:  ultimo,
			EstadoConsulta:   string(e.Estado),
		})
	}

	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"cobros":  cobrosOut,
		"cuentas": cuentasOut,
	})
}

func (m *manejador) actualizarCobrosRecibidos(w http.ResponseWriter, r *http.Request) {
	var v struct{}
	if err := servidor.LeerJSON(w, r, &v); err != nil && !errors.Is(err, io.EOF) {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
		return
	}
	if err := m.svc.ActualizarCobrosRecibidos(context.WithoutCancel(r.Context())); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (m *manejador) configurarCobrosCuenta(w http.ResponseWriter, r *http.Request) {
	var e configurarCobrosEntrada
	id, ok := m.leerPedidoMP(w, r, &e)
	if !ok {
		return
	}
	cuenta, sinCambios, err := m.svc.ConfigurarCobrosCuenta(r.Context(), id, e.VerCobros, e.SonidoCobros, leerPIN(e.PIN))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"cuenta":      salidaCuenta(cuenta),
		"sin_cambios": sinCambios,
	})
}

type configurarFacturacionEntrada struct {
	Activo  bool              `json:"activo"`
	RubroID int64             `json:"rubro_id"`
	PIN     *registro.Secreto `json:"pin"`
}

func (m *manejador) configurarFacturacionCuenta(w http.ResponseWriter, r *http.Request) {
	var e configurarFacturacionEntrada
	id, ok := m.leerPedidoMP(w, r, &e)
	if !ok {
		return
	}
	cuenta, sinCambios, err := m.svc.ConfigurarFacturacionCobros(r.Context(), id, e.Activo, e.RubroID, leerPIN(e.PIN))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"cuenta":      salidaCuenta(cuenta),
		"sin_cambios": sinCambios,
	})
}

func (m *manejador) idCobro(w http.ResponseWriter, r *http.Request) (int64, bool) {
	return m.idCobroCon(w, r, &struct{}{})
}

// idCobroCon lee además el cuerpo, que es opcional.
func (m *manejador) idCobroCon(w http.ResponseWriter, r *http.Request, cuerpo any) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("El identificador de cobro no es válido."))
		return 0, false
	}
	if err := servidor.LeerJSON(w, r, cuerpo); err != nil && !errors.Is(err, io.EOF) {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
		return 0, false
	}
	return id, true
}

func (m *manejador) facturarCobro(w http.ResponseWriter, r *http.Request) {
	var cuerpo struct {
		Confirmar bool             `json:"confirmar"`
		PIN       registro.Secreto `json:"pin"`
	}
	id, ok := m.idCobroCon(w, r, &cuerpo)
	if !ok {
		return
	}
	if err := m.svc.FacturarCobroAMano(r.Context(), id, cuerpo.Confirmar, cuerpo.PIN); err != nil {
		if anotado, ok := errors.AsType[*dominio.PagoAnotadoError](err); ok {
			responderPagoAnotado(w, anotado)
			return
		}
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type candidatoPagoSalida struct {
	PagoID            int64              `json:"pago_id"`
	FechaHora         string             `json:"fecha_hora"`
	Medio             string             `json:"medio"`
	MontoCentavos     int64              `json:"monto_centavos"`
	CuentaCobroID     *int64             `json:"cuenta_cobro_id"`
	Cuenta            string             `json:"cuenta"`
	VentaNumeroTicket *int64             `json:"venta_numero_ticket"`
	CobroDeCuenta     bool               `json:"cobro_de_cuenta"`
	Cliente           string             `json:"cliente"`
	Factura           *facturaPagoSalida `json:"factura"`
}

type facturaPagoSalida struct {
	Estado     string `json:"estado"`
	Numero     *int64 `json:"numero"`
	PuntoVenta int    `json:"punto_venta"`
}

// responderPagoAnotado es el 409 pago_anotado: los motivos para no facturar sin confirmar y los pagos que pueden ser el cobro.
func responderPagoAnotado(w http.ResponseWriter, e *dominio.PagoAnotadoError) {
	mensaje := dominio.ErrCobroYaAnotado.Mensaje
	if len(e.Dudas) > 0 {
		mensaje = e.Dudas[0].Mensaje()
	}
	servidor.ResponderJSON(w, http.StatusConflict, map[string]any{"error": map[string]any{
		"codigo": dominio.ErrCobroYaAnotado.Codigo, "mensaje": mensaje, "candidatos": salidaCandidatos(e.Candidatos), "motivos": salidaDudas(e.Dudas),
	}})
}

// dudasCobro dice las dudas de un cobro antes de «Facturar», con la forma del 409 (propuesta 0161, punto 12). Solo lee.
func (m *manejador) dudasCobro(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("El identificador de cobro no es válido."))
		return
	}
	a, err := m.svc.DudasDeCobro(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"candidatos": salidaCandidatos(a.Candidatos), "motivos": salidaDudas(a.Dudas)})
}

func salidaDudas(dudas []dominio.DudaCobro) []dudaSalida {
	motivos := make([]dudaSalida, 0, len(dudas))
	for _, d := range dudas {
		motivos = append(motivos, dudaSalida{Motivo: string(d.Motivo), Mensaje: d.Mensaje(), MontoDevuelto: int64(d.MontoDevuelto),
			MontoAFacturar:    int64(d.MontoAFacturar),
			VentaNumeroTicket: d.VentaSugerida, Tickets: salidaTickets(d.Tickets), Fiados: salidaFiados(d.Fiados)})
	}
	return motivos
}

// dudaSalida es un motivo del 409 de «Facturar», con sus datos.
type dudaSalida struct {
	Motivo            string                  `json:"motivo"`
	Mensaje           string                  `json:"mensaje"`
	MontoDevuelto     int64                   `json:"monto_devuelto_centavos,omitempty"`
	MontoAFacturar    int64                   `json:"monto_a_facturar_centavos,omitempty"`
	VentaNumeroTicket *int64                  `json:"venta_numero_ticket,omitempty"`
	Tickets           []ticketEsperandoSalida `json:"tickets,omitempty"`
	Fiados            []fiadoPosibleSalida    `json:"fiados,omitempty"`
}

func salidaCandidatos(candidatos []dominio.CandidatoPagoAnotado) []candidatoPagoSalida {
	lista := make([]candidatoPagoSalida, 0, len(candidatos))
	for _, c := range candidatos {
		s := candidatoPagoSalida{PagoID: c.PagoID, FechaHora: c.Fecha.UTC().Format(time.RFC3339), Medio: c.Medio,
			MontoCentavos: int64(c.Monto), CuentaCobroID: c.CuentaCobroID, Cuenta: c.Cuenta,
			VentaNumeroTicket: c.VentaTicket, CobroDeCuenta: c.DeCuenta, Cliente: c.Cliente}
		if f := c.Factura; f != nil {
			s.Factura = &facturaPagoSalida{Estado: f.Estado, Numero: f.Numero, PuntoVenta: f.PuntoVenta}
		}
		lista = append(lista, s)
	}
	return lista
}

type cobroCierreSalida struct {
	cobroRecibidoSalida
	Candidatos []candidatoPagoSalida `json:"candidatos,omitempty"`
}

type cuentaCierreSalida struct {
	CuentaCobroID int64               `json:"cuenta_cobro_id"`
	CuentaNombre  string              `json:"cuenta_nombre"`
	Motivo        string              `json:"motivo,omitempty"`
	Cantidad      int                 `json:"cantidad"`
	MontoCentavos int64               `json:"monto_centavos"`
	Cobros        []cobroCierreSalida `json:"cobros"`
}

type grupoCierreSalida struct {
	IDs           []int64              `json:"ids"`
	Cantidad      int                  `json:"cantidad"`
	MontoCentavos int64                `json:"monto_centavos"`
	Cuentas       []cuentaCierreSalida `json:"cuentas"`
}

type avisoTopeSalida struct {
	CUIT         string `json:"cuit"`
	RazonSocial  string `json:"razon_social"`
	NivelAhora   string `json:"nivel_ahora"`
	NivelDespues string `json:"nivel_despues"`
}

func salidaGrupoCierre(g dominio.GrupoCierre) grupoCierreSalida {
	out := grupoCierreSalida{Cantidad: g.Cantidad, MontoCentavos: int64(g.Monto), IDs: append([]int64{}, g.IDs...), Cuentas: []cuentaCierreSalida{}}
	for _, c := range g.Cuentas {
		cuenta := cuentaCierreSalida{CuentaCobroID: c.CuentaCobroID, CuentaNombre: c.CuentaNombre, Motivo: string(c.Motivo),
			Cantidad: c.Cantidad, MontoCentavos: int64(c.Monto), Cobros: []cobroCierreSalida{}}
		for _, x := range c.Cobros {
			s := cobroCierreSalida{cobroRecibidoSalida: salidaCobro(x.Cobro)}
			if len(x.Candidatos) > 0 {
				s.Candidatos = salidaCandidatos(x.Candidatos)
			}
			cuenta.Cobros = append(cuenta.Cobros, s)
		}
		out.Cuentas = append(out.Cuentas, cuenta)
	}
	return out
}

// vistaPreviaCierre dice qué cobros recibidos se van a facturar si se cierra la caja ahora (RN-23, ADR 0114). Solo lee.
func (m *manejador) vistaPreviaCierre(w http.ResponseWriter, r *http.Request) {
	v, err := m.svc.VistaPreviaCierre(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	tope := []avisoTopeSalida{}
	for _, t := range v.Tope {
		tope = append(tope, avisoTopeSalida{CUIT: t.CUIT, RazonSocial: t.RazonSocial, NivelAhora: t.NivelAhora, NivelDespues: t.NivelDespues})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"se_facturan": salidaGrupoCierre(v.SeFacturan), "a_revisar": salidaGrupoCierre(v.ARevisar),
		"sin_facturar": salidaGrupoCierre(v.SinFacturar), "ya_pedidas": salidaGrupoCierre(v.YaPedidas), "tope": tope,
	})
}

// El cuerpo {"pin"} es opcional: hace falta solo si el cobro hace esperar a un pago (ADR 0084).
func (m *manejador) noEsVentaCobro(w http.ResponseWriter, r *http.Request) {
	var cuerpo struct {
		PIN registro.Secreto `json:"pin"`
	}
	id, ok := m.idCobroCon(w, r, &cuerpo)
	if !ok {
		return
	}
	c, err := m.svc.MarcarNoEsVenta(r.Context(), id, cuerpo.PIN)
	m.responderCobro(w, r, c, err)
}

func (m *manejador) volverARevisarCobro(w http.ResponseWriter, r *http.Request) {
	id, ok := m.idCobro(w, r)
	if !ok {
		return
	}
	c, err := m.svc.VolverARevisarCobro(r.Context(), id)
	m.responderCobro(w, r, c, err)
}

func (m *manejador) responderCobro(w http.ResponseWriter, r *http.Request, c dominio.CobroRecibido, err error) {
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cobro": salidaCobro(c)})
}

func salidaTickets(lista []dominio.TicketEsperando) []ticketEsperandoSalida {
	var tickets []ticketEsperandoSalida
	for _, t := range lista {
		tickets = append(tickets, ticketEsperandoSalida{VentaID: t.VentaID, NumeroTicket: t.NumeroTicket, Hora: db.Fecha(t.Hora),
			TotalCentavos: int64(t.Total), EnEspera: t.EnEspera, Estado: t.Estado})
	}
	return tickets
}
