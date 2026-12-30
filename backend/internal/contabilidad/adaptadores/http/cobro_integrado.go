package http

import (
	"context"
	"net/http"
	"strconv"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

// Cobrar una deuda con el QR de la caja (T-NUE-124, propuesta 0131).

type cobroIntegradoSalida struct {
	ID            int64  `json:"id"`
	ClienteID     int64  `json:"cliente_id"`
	ClienteNombre string `json:"cliente_nombre"`
	// SaldoCentavos es lo que debe el cliente ahora (negativo: a favor).
	SaldoCentavos int64   `json:"saldo_centavos"`
	Medio         string  `json:"medio"`
	Estado        string  `json:"estado"`
	CuentaCobroID int64   `json:"cuenta_cobro_id"`
	MontoCentavos int64   `json:"monto_centavos"`
	Imprimir      bool    `json:"imprimir"`
	CreadoEn      string  `json:"creado_en"`
	VenceEn       string  `json:"vence_en"`
	Mensaje       string  `json:"mensaje"`
	SinConexion   bool    `json:"sin_conexion"`
	Limitado      bool    `json:"limitado"`
	ReintentoEn   *string `json:"reintento_en"`
	RevisarPago   bool    `json:"revisar_pago"`
	PasadoManual  bool    `json:"pasado_manual"`
	// Tardio: "" | PENDIENTE | ANOTADO | DEVUELTO.
	Tardio              string `json:"tardio"`
	MontoPagadoCentavos int64  `json:"monto_pagado_centavos,omitempty"`
	// AnotadosA: con un pago tardío PENDIENTE, los cobros iguales anotados a mano a otros clientes; con pago_id se une a uno.
	AnotadosA []pagoAnotadoASalida `json:"anotados_a,omitempty"`
	PagoID    *int64               `json:"pago_id"`
	// Resultado es la misma respuesta que da un cobro anotado a mano; null hasta que se registra, o si el pago es de otro cliente.
	Resultado *respuestaCobroCC `json:"resultado"`
}

type pagoAnotadoASalida struct {
	PagoID        int64  `json:"pago_id"`
	ClienteNombre string `json:"cliente_nombre"`
}

func salidaCobroIntegrado(v servicio.VistaCobroCC) cobroIntegradoSalida {
	o := cobroIntegradoSalida{ID: v.ID, ClienteID: v.ClienteID, ClienteNombre: v.ClienteNombre, SaldoCentavos: int64(v.Saldo),
		Medio: v.Medio, Estado: v.Estado, CuentaCobroID: v.CuentaCobroID, MontoCentavos: int64(v.MontoCentavos), Imprimir: v.Imprimir,
		CreadoEn: db.Fecha(v.CreatedAt), VenceEn: db.Fecha(v.VenceEn), Mensaje: v.Mensaje, SinConexion: v.SinConexion, Limitado: v.Limitado,
		RevisarPago: v.RevisarPago, PasadoManual: v.PasadoManual, Tardio: v.Tardio, MontoPagadoCentavos: int64(v.MontoPagado), PagoID: v.PagoID}
	for _, p := range v.AnotadosA {
		o.AnotadosA = append(o.AnotadosA, pagoAnotadoASalida{PagoID: p.PagoID, ClienteNombre: p.ClienteNombre})
	}
	if v.ReintentoEn != nil {
		f := db.Fecha(*v.ReintentoEn)
		o.ReintentoEn = &f
	}
	if v.Resultado != nil {
		r := salidaCobroCC(*v.Resultado)
		o.Resultado = &r
	}
	return o
}

func (m *manejador) responderCobroIntegrado(w http.ResponseWriter, r *http.Request, estado int, v servicio.VistaCobroCC, err error) {
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	cobro := salidaCobroIntegrado(v)
	if cobro.Resultado != nil {
		sinDatosPersonales(r, &cobro.Resultado.Cliente)
	}
	servidor.ResponderJSON(w, estado, map[string]any{"cobro": cobro})
}

// listarCobrosIntegrados es GET /api/clientes/cobros-integrados.
func (m *manejador) listarCobrosIntegrados(w http.ResponseWriter, r *http.Request) {
	l, err := m.svc.CobrosIntegradosPendientes(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]cobroIntegradoSalida, 0, len(l))
	for _, v := range l {
		out = append(out, salidaCobroIntegrado(v))
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cobros": out})
}

func (m *manejador) iniciarCobroIntegrado(w http.ResponseWriter, r *http.Request) {
	id, err := parsearIDCliente(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	var e cobroCCEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.MontoCentavos == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos del cobro no son válidos."))
		return
	}
	var rec *dominio.ReceptorCC
	if e.Receptor != nil {
		rec = &dominio.ReceptorCC{DocTipo: e.Receptor.DocTipo, DocNro: e.Receptor.DocNro, CondicionIVA: e.Receptor.CondicionIVA}
	}
	v, repetido, err := m.svc.IniciarCobroIntegrado(r.Context(), id, dominio.PedidoCobroCC{
		Medio: e.Medio, MontoCentavos: dinero.Centavos(*e.MontoCentavos), CuentaCobroID: e.CuentaCobroID, Nota: e.Nota, Receptor: rec,
		AFavor: e.AFavor, Imprimir: e.Imprimir, ClaveSolicitud: e.ClaveSolicitud,
	})
	estado := http.StatusCreated
	if repetido {
		estado = http.StatusOK
	}
	m.responderCobroIntegrado(w, r, estado, v, err)
}

func (m *manejador) verCobroIntegrado(w http.ResponseWriter, r *http.Request) {
	id, err := parsearIDCliente(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	v, hay, err := m.svc.CobroIntegradoDelCliente(r.Context(), id)
	if err == nil && !hay {
		servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cobro": nil})
		return
	}
	m.responderCobroIntegrado(w, r, http.StatusOK, v, err)
}

func parsearCobroIntegrado(r *http.Request) (cliente, intento int64, err error) {
	if cliente, err = parsearIDCliente(r); err != nil {
		return 0, 0, err
	}
	intento, err = strconv.ParseInt(r.PathValue("iid"), 10, 64)
	if err != nil || intento <= 0 {
		return 0, 0, dominio.ErrCobroCCNoExiste
	}
	return cliente, intento, nil
}

func (m *manejador) accionCobroIntegrado(accion func(context.Context, int64, int64) (servicio.VistaCobroCC, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cliente, intento, err := parsearCobroIntegrado(r)
		if err != nil {
			m.responderFallo(w, r, err)
			return
		}
		v, err := accion(r.Context(), cliente, intento)
		m.responderCobroIntegrado(w, r, http.StatusOK, v, err)
	}
}

// unirPagoTardio es POST …/unir con {"pago_id", "pin"}: el pago tardío ya estaba anotado a mano a otro cliente (RN-03).
func (m *manejador) unirPagoTardio(w http.ResponseWriter, r *http.Request) {
	cliente, intento, err := parsearCobroIntegrado(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	var e struct {
		PagoID int64            `json:"pago_id"`
		PIN    registro.Secreto `json:"pin"`
	}
	if r.ContentLength != 0 {
		if err := servidor.LeerJSON(w, r, &e); err != nil {
			m.responderFallo(w, r, dominio.DatosInvalidos("Los datos no son válidos."))
			return
		}
	}
	v, err := m.svc.UnirPagoTardio(r.Context(), cliente, intento, e.PagoID, e.PIN)
	m.responderCobroIntegrado(w, r, http.StatusOK, v, err)
}

func (m *manejador) resolverPagoTardio(decision string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cliente, intento, err := parsearCobroIntegrado(r)
		if err != nil {
			m.responderFallo(w, r, err)
			return
		}
		var e struct {
			PIN registro.Secreto `json:"pin"`
		}
		if r.ContentLength != 0 {
			if err := servidor.LeerJSON(w, r, &e); err != nil {
				m.responderFallo(w, r, dominio.DatosInvalidos("Los datos no son válidos."))
				return
			}
		}
		v, err := m.svc.ResolverPagoTardio(r.Context(), cliente, intento, decision, e.PIN)
		m.responderCobroIntegrado(w, r, http.StatusOK, v, err)
	}
}

func (m *manejador) entenderCobroIntegrado(w http.ResponseWriter, r *http.Request) {
	cliente, intento, err := parsearCobroIntegrado(r)
	if err == nil {
		err = m.svc.EntenderCobroIntegrado(r.Context(), cliente, intento)
	}
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"ok": true})
}
