package http

import (
	"net/http"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

type tramoCobroEntrada struct {
	Medio                    *string `json:"medio"`
	MontoCentavos            *int64  `json:"monto_centavos"`
	EfectivoRecibidoCentavos *int64  `json:"efectivo_recibido_centavos"`
}

type cobrarEntrada struct {
	Pagos    []tramoCobroEntrada `json:"pagos"`
	Imprimir *bool               `json:"imprimir"`
	PIN      *registro.Secreto   `json:"pin"`
}

type pagoSalida struct {
	ID             int64  `json:"id"`
	Medio          string `json:"medio"`
	MontoCentavos  int64  `json:"monto_centavos"`
	VueltoCentavos int64  `json:"vuelto_centavos"`
	Estado         string `json:"estado"`
	AutorizadoPor  *int64 `json:"autorizado_por"`
	CreatedAt      string `json:"created_at"`
}

type respuestaCobrar struct {
	Venta                    *ventaSalida `json:"venta"`
	Pagos                    []pagoSalida `json:"pagos"`
	VueltoCentavos           int64        `json:"vuelto_centavos"`
	EfectivoRecibidoCentavos int64        `json:"efectivo_recibido_centavos"`
	Imprimir                 bool         `json:"imprimir"`
}

type cancelarEntrada struct {
	Motivo *string `json:"motivo"`
}

type respuestaCancelar struct {
	Venta     *ventaSalida `json:"venta"`
	Cancelada *ventaSalida `json:"cancelada"`
}

func salidaPago(p servicio.PagoRegistrado) pagoSalida {
	return pagoSalida{
		ID:             p.ID,
		Medio:          string(p.Medio),
		MontoCentavos:  int64(p.MontoCentavos),
		VueltoCentavos: int64(p.VueltoCentavos),
		Estado:         p.Estado,
		AutorizadoPor:  p.AutorizadoPor,
		CreatedAt:      db.Fecha(p.CreatedAt),
	}
}

func (m *manejador) cobrar(w http.ResponseWriter, r *http.Request) {
	var e cobrarEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.Pagos == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos del cobro no son válidos."))
		return
	}
	if len(e.Pagos) == 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Elegí al menos un medio de pago."))
		return
	}

	tramos := make([]dominio.TramoCobro, 0, len(e.Pagos))
	for _, tr := range e.Pagos {
		if tr.Medio == nil || tr.MontoCentavos == nil {
			m.responderFallo(w, r, dominio.DatosInvalidos("Cada pago necesita medio y monto."))
			return
		}
		var recibido *dinero.Centavos
		if tr.EfectivoRecibidoCentavos != nil {
			c := dinero.Centavos(*tr.EfectivoRecibidoCentavos)
			recibido = &c
		}
		tramos = append(tramos, dominio.TramoCobro{
			Medio:                    dominio.MedioPago(*tr.Medio),
			MontoCentavos:            dinero.Centavos(*tr.MontoCentavos),
			EfectivoRecibidoCentavos: recibido,
		})
	}

	var pin registro.Secreto
	if e.PIN != nil {
		pin = *e.PIN
	}

	res, err := m.svc.CobrarTicket(r.Context(), servicio.CobrarPedido{
		Tramos:   tramos,
		Imprimir: e.Imprimir,
		PIN:      pin,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}

	pagos := make([]pagoSalida, 0, len(res.Pagos))
	for _, p := range res.Pagos {
		pagos = append(pagos, salidaPago(p))
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaCobrar{
		Venta:                    salidaVenta(&res.Venta),
		Pagos:                    pagos,
		VueltoCentavos:           int64(res.VueltoCentavos),
		EfectivoRecibidoCentavos: int64(res.EfectivoRecibidoCentavos),
		Imprimir:                 res.Imprimir,
	})
}

func (m *manejador) cancelar(w http.ResponseWriter, r *http.Request) {
	var e cancelarEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos de la cancelación no son válidos."))
		return
	}
	motivo := ""
	if e.Motivo != nil {
		motivo = *e.Motivo
	}
	cancelada, err := m.svc.CancelarTicket(r.Context(), motivo)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaCancelar{
		Venta:     nil,
		Cancelada: salidaVenta(&cancelada),
	})
}
