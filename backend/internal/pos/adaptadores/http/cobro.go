package http

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"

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
	CuentaCobroID            *int64  `json:"cuenta_cobro_id"`
	MarcaTarjeta             *string `json:"marca_tarjeta"`
	Ultimos4                 *string `json:"ultimos4"`
	Cuotas                   *int    `json:"cuotas"`
	RecargoPB                *int64  `json:"recargo_pb"`
	Lote                     *string `json:"lote"`
	Cupon                    *string `json:"cupon"`
}

type cobrarEntrada struct {
	// VentaID: la venta que la pantalla estaba cobrando (N-31). Opcional; si no es el ticket abierto, 409 ticket_modificado.
	VentaID *int64 `json:"venta_id"`
	// TotalCentavos: el total del ticket que se veía al confirmar (M6). Opcional; si ya es otro, 409 ticket_modificado.
	TotalCentavos *int64              `json:"total_centavos"`
	Pagos         []tramoCobroEntrada `json:"pagos"`
	Imprimir      *bool               `json:"imprimir"`
	PIN           *registro.Secreto   `json:"pin"`
	// CUITFactura es el CUIT de la factura C de la parte efectivo/fiado (T-PC3-04, RN-16).
	CUITFactura string           `json:"cuit_factura"`
	Receptor    *receptorEntrada `json:"receptor"`
	// RubrosConfirmados: ids de cuenta de los tramos digitales cuyo rubro faltante el cajero confirmó; RubrosConfirmadosC:
	// CUIT emisores de la C confirmados. ConfirmoRubro (anterior) vale solo para las cuentas de los tramos, nunca para la C.
	RubrosConfirmados  []int64  `json:"rubros_confirmados"`
	RubrosConfirmadosC []string `json:"rubros_confirmados_c"`
	ConfirmoRubro      bool     `json:"confirmo_rubro"`
	// TransferenciasVistas: las `clave` del 409 transferencia_repetida de las que se dijo «es otra» (RN-03).
	TransferenciasVistas []string `json:"transferencias_vistas"`
}

type pagoSalida struct {
	ID             int64   `json:"id"`
	Medio          string  `json:"medio"`
	MontoCentavos  int64   `json:"monto_centavos"`
	VueltoCentavos int64   `json:"vuelto_centavos"`
	Estado         string  `json:"estado"`
	CuentaCobroID  *int64  `json:"cuenta_cobro_id,omitempty"`
	AutorizadoPor  *int64  `json:"autorizado_por"`
	MarcaTarjeta   *string `json:"marca_tarjeta,omitempty"`
	Ultimos4       *string `json:"ultimos4,omitempty"`
	Cuotas         *int    `json:"cuotas,omitempty"`
	Lote           *string `json:"lote,omitempty"`
	Cupon          *string `json:"cupon,omitempty"`
	CreatedAt      string  `json:"created_at"`
}

type respuestaCobrar struct {
	Venta                    *ventaSalida `json:"venta"`
	Pagos                    []pagoSalida `json:"pagos"`
	VueltoCentavos           int64        `json:"vuelto_centavos"`
	EfectivoRecibidoCentavos int64        `json:"efectivo_recibido_centavos"`
	RecargoTarjetaCentavos   int64        `json:"recargo_tarjeta_centavos"`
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
		CuentaCobroID:  p.CuentaCobroID,
		AutorizadoPor:  p.AutorizadoPor,
		MarcaTarjeta:   p.MarcaTarjeta,
		Ultimos4:       p.Ultimos4,
		Cuotas:         p.Cuotas,
		Lote:           p.Lote,
		Cupon:          p.Cupon,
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
	soloTotal, err := reglasDeCelular(r, e.VentaID, e.TotalCentavos)
	if err != nil {
		m.responderFallo(w, r, err)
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
		var recargoPB dinero.PuntosBasicos
		if dominio.MedioPago(*tr.Medio) == dominio.MedioTarjeta && tr.Cuotas != nil {
			pb, err := m.svc.RecargoCuotas(*tr.Cuotas, tr.RecargoPB)
			if err != nil {
				m.responderFallo(w, r, err)
				return
			}
			recargoPB = pb
		} else if tr.RecargoPB != nil {
			recargoPB = dinero.PuntosBasicos(*tr.RecargoPB)
		}
		tramos = append(tramos, dominio.TramoCobro{
			Medio:                    dominio.MedioPago(*tr.Medio),
			MontoCentavos:            dinero.Centavos(*tr.MontoCentavos),
			EfectivoRecibidoCentavos: recibido,
			CuentaCobroID:            tr.CuentaCobroID,
			MarcaTarjeta:             tr.MarcaTarjeta,
			Ultimos4:                 tr.Ultimos4,
			Cuotas:                   tr.Cuotas,
			RecargoPB:                recargoPB,
			Lote:                     tr.Lote,
			Cupon:                    tr.Cupon,
		})
	}

	var pin registro.Secreto
	if e.PIN != nil {
		pin = *e.PIN
	}

	confirmadas := slices.Clone(e.RubrosConfirmados)
	if e.ConfirmoRubro {
		for _, tr := range tramos {
			if tr.CuentaCobroID != nil {
				confirmadas = append(confirmadas, *tr.CuentaCobroID)
			}
		}
	}
	res, err := m.svc.CobrarTicket(r.Context(), servicio.CobrarPedido{
		VentaID:    e.VentaID,
		TotalVisto: (*dinero.Centavos)(e.TotalCentavos),
		Tramos:     tramos,
		Imprimir:   e.Imprimir,
		PIN:        pin,
		SoloTotal:  soloTotal,

		CUITFactura:          strings.TrimSpace(e.CUITFactura),
		Receptor:             e.Receptor.aPedido(),
		RubrosConfirmados:    confirmadas,
		RubrosConfirmadosC:   e.RubrosConfirmadosC,
		TransferenciasVistas: e.TransferenciasVistas,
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
		RecargoTarjetaCentavos:   int64(res.RecargoTarjetaCentavos),
		Imprimir:                 res.Imprimir,
	})
}

func (m *manejador) cancelarCelular(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Motivo        string `json:"motivo"`
		CancelarCobro bool   `json:"cancelar_cobro"`
		CancelarIgual bool   `json:"cancelar_igual"`
	}
	id, errID := strconv.ParseInt(r.PathValue("venta_id"), 10, 64)
	if err := servidor.LeerJSON(w, r, &e); err != nil || errID != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos de la cancelación no son válidos."))
		return
	}
	v, err := m.svc.CancelarTicketCelular(context.WithoutCancel(r.Context()), id,
		servicio.PedidoCancelarCelular{Motivo: e.Motivo, CancelarCobro: e.CancelarCobro, CancelarIgual: e.CancelarIgual})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"venta_id": v.ID, "numero_ticket": v.NumeroTicket, "estado": v.Estado})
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
