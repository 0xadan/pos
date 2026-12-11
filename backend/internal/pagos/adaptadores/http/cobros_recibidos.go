package http

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

type cobroRecibidoSalida struct {
	ID                int64   `json:"id"`
	CuentaCobroID     int64   `json:"cuenta_cobro_id"`
	CuentaNombre      string  `json:"cuenta_nombre"`
	OperacionID       string  `json:"operacion_id"`
	MontoCentavos     int64   `json:"monto_centavos"`
	FechaPago         string  `json:"fecha_pago"`
	Tipo              string  `json:"tipo"`
	Estado            string  `json:"estado"`
	PagoID            *int64  `json:"pago_id"`
	VentaNumeroTicket *int64  `json:"venta_numero_ticket"`
	E2EFin            *string `json:"e2e_fin"`
}

type cuentaConsultaSalida struct {
	CuentaCobroID    int64   `json:"cuenta_cobro_id"`
	CuentaNombre     string  `json:"cuenta_nombre"`
	VerCobros        bool    `json:"ver_cobros"`
	SonidoCobros     bool    `json:"sonido_cobros"`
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
		var e2e *string
		if c.E2EFin != "" {
			v := c.E2EFin
			e2e = &v
		}
		cobrosOut = append(cobrosOut, cobroRecibidoSalida{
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
		})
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
		cuentasOut = append(cuentasOut, cuentaConsultaSalida{
			CuentaCobroID:    e.CuentaCobroID,
			CuentaNombre:     e.CuentaNombre,
			VerCobros:        e.VerCobros,
			SonidoCobros:     e.SonidoCobros,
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
