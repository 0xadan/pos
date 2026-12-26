package http

import (
	"context"
	"net/http"
	"strconv"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

type devolucionParteSalida struct {
	ID                int64  `json:"id"`
	VentaID           int64  `json:"venta_id"`
	VentaNumeroTicket int64  `json:"venta_numero_ticket"`
	Medio             string `json:"medio"`
	CuentaCobroID     int64  `json:"cuenta_cobro_id"`
	CuentaNombre      string `json:"cuenta_nombre"`
	MontoCentavos     int64  `json:"monto_centavos"`
	Modo              string `json:"modo"`
	Estado            string `json:"estado"`
	Creada            string `json:"creada"`
}

type respuestaDevolucionesPartes struct {
	Devoluciones []devolucionParteSalida `json:"devoluciones"`
}

func salidaDevolucionParte(d servicio.DevolucionTramo) devolucionParteSalida {
	return devolucionParteSalida{ID: d.ID, VentaID: d.VentaID, VentaNumeroTicket: d.VentaNumeroTicket, Medio: d.Medio,
		CuentaCobroID: d.CuentaCobroID, CuentaNombre: d.CuentaNombre, MontoCentavos: int64(d.MontoCentavos),
		Modo: d.Modo, Estado: d.Estado, Creada: db.Fecha(d.CreadaEn)}
}

func (m *manejador) responderDevoluciones(w http.ResponseWriter, r *http.Request, lista []servicio.DevolucionTramo, err error) {
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := respuestaDevolucionesPartes{Devoluciones: make([]devolucionParteSalida, 0, len(lista))}
	for _, d := range lista {
		out.Devoluciones = append(out.Devoluciones, salidaDevolucionParte(d))
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// devolverPartes sale de un cobro mixto devolviendo lo ya cobrado (RF-06, RN-21).
func (m *manejador) devolverPartes(w http.ResponseWriter, r *http.Request) {
	var e struct {
		VentaID int64            `json:"venta_id"`
		PIN     registro.Secreto `json:"pin"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.VentaID <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos de la devolución no son válidos."))
		return
	}
	lista, err := m.svc.DevolverPartesYSalir(context.WithoutCancel(r.Context()), e.VentaID, e.PIN)
	m.responderDevoluciones(w, r, lista, err)
}

func (m *manejador) devolucionesPartes(w http.ResponseWriter, r *http.Request) {
	lista, err := m.svc.DevolucionesPendientes(r.Context())
	m.responderDevoluciones(w, r, lista, err)
}

// devolucionNoSalio pasa una PENDIENTE a «devolver a mano», con PIN del Dueño.
func (m *manejador) devolucionNoSalio(w http.ResponseWriter, r *http.Request) {
	var e struct {
		PIN registro.Secreto `json:"pin"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos de la devolución no son válidos."))
		return
	}
	m.operarDevolucionParte(func(ctx context.Context, id int64) (servicio.DevolucionTramo, error) {
		return m.svc.ParteDevolucionNoSalio(ctx, id, e.PIN)
	})(w, r)
}

func (m *manejador) operarDevolucionParte(op func(context.Context, int64) (servicio.DevolucionTramo, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			m.responderFallo(w, r, dominio.ErrNoExiste)
			return
		}
		d, err := op(context.WithoutCancel(r.Context()), id)
		if err != nil {
			m.responderFallo(w, r, err)
			return
		}
		servidor.ResponderJSON(w, http.StatusOK, salidaDevolucionParte(d))
	}
}
