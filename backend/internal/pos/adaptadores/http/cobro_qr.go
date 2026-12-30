package http

import (
	"context"
	"net/http"
	"slices"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

type cobroQREntrada struct {
	// VentaID: la venta que la pantalla estaba cobrando (N-39). Opcional; si no es el ticket abierto, 409 ticket_modificado.
	VentaID *int64 `json:"venta_id"`
	// TotalCentavos: el total del ticket que se veía al confirmar (M6). Opcional; si ya es otro, 409 ticket_modificado.
	TotalCentavos *int64 `json:"total_centavos"`
	CuentaCobroID int64  `json:"cuenta_cobro_id"`
	MontoCentavos int64  `json:"monto_centavos"`
	Imprimir      *bool  `json:"imprimir"`
	// Receptor y confirmación de rubro: validación al abrir el cobro (T-PC3-05). RubrosConfirmados lleva ids de cuenta
	// (vale la que se abre); ConfirmoRubro es el booleano anterior y vale solo para esta cuenta.
	Receptor          *receptorEntrada `json:"receptor"`
	ConfirmoRubro     bool             `json:"confirmo_rubro"`
	RubrosConfirmados []int64          `json:"rubros_confirmados"`
}

type cobroPointEntrada struct {
	// VentaID: la venta que la pantalla estaba cobrando (N-39). Opcional; si no es el ticket abierto, 409 ticket_modificado.
	VentaID *int64 `json:"venta_id"`
	// TotalCentavos: el total del ticket que se veía al confirmar (M6). Opcional; si ya es otro, 409 ticket_modificado.
	TotalCentavos     *int64           `json:"total_centavos"`
	CuentaCobroID     int64            `json:"cuenta_cobro_id"`
	MontoCentavos     int64            `json:"monto_centavos"`
	Cuotas            int              `json:"cuotas"`
	RecargoPB         *int64           `json:"recargo_pb"` // nil: el de la tabla del Dueño
	Imprimir          *bool            `json:"imprimir"`
	Receptor          *receptorEntrada `json:"receptor"`
	ConfirmoRubro     bool             `json:"confirmo_rubro"`
	RubrosConfirmados []int64          `json:"rubros_confirmados"`
}

// confirmaCuenta dice si el cajero confirmó el rubro de esta cuenta (lista nueva o booleano anterior).
func confirmaCuenta(legado bool, ids []int64, cuenta int64) bool {
	return legado || slices.Contains(ids, cuenta)
}

type respuestaCobroQR struct {
	Cobro *servicio.CobroQR `json:"cobro"`
}

// El GET suma los avisos de pagos que entraron con la venta sin cobrar (D6),
// los pendientes de "Entendido" y el motivo del último cobro fallido.
type respuestaVerCobroQR struct {
	respuestaCobroQR
	parcialesSalida
	PagosSinCobrar []servicio.PagoQRSinCobrar `json:"pagos_sin_cobrar"`
	PagosSinVenta  []servicio.PagoQRSinVenta  `json:"pagos_sin_venta"`
	UltimoFallido  *servicio.CobroQR          `json:"ultimo_fallido"`
	AvisosCuotas   []servicio.AvisoCuotas     `json:"avisos_cuotas"`
}

func (m *manejador) responderCobroQR(w http.ResponseWriter, r *http.Request, c *servicio.CobroQR, err error) {
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaCobroQR{Cobro: c})
}

func (m *manejador) verCobroQR(w http.ResponseWriter, r *http.Request) {
	c, err := m.svc.CobroQRActual(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	pagados, err := m.svc.PagosQRSinCobrar(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	sinVenta, err := m.svc.PagosQRSinVenta(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	fallido, err := m.svc.UltimoCobroQRFallido(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado, err := m.svc.EstadoCobroTicket(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	cuotas, err := m.svc.AvisosCuotas(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	// Los pagos sin venta y los avisos de cuotas son de la PC: a un celular no van (T-AND1-02).
	if d, ok := sesion.DispositivoDe(r.Context()); ok && d.Tipo == sesion.TipoPWA {
		sinVenta, cuotas = []servicio.PagoQRSinVenta{}, []servicio.AvisoCuotas{}
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaVerCobroQR{respuestaCobroQR{Cobro: c}, salidaParciales(estado), pagados, sinVenta, fallido, cuotas})
}

func (m *manejador) entenderPagoQR(w http.ResponseWriter, r *http.Request) {
	var e struct {
		IntentoID int64 `json:"intento_id"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.IntentoID <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos del aviso no son válidos."))
		return
	}
	if err := m.svc.EntenderPagoQRSinVenta(r.Context(), e.IntentoID); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	sinVenta, err := m.svc.PagosQRSinVenta(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	cuotas, err := m.svc.AvisosCuotas(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"pagos_sin_venta": sinVenta, "avisos_cuotas": cuotas})
}

// Si la pantalla se cierra, la operación con Mercado Pago se termina igual.
func (m *manejador) iniciarCobroQR(w http.ResponseWriter, r *http.Request) {
	var e cobroQREntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.CuentaCobroID <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos del cobro no son válidos."))
		return
	}
	soloTotal, errCel := reglasDeCelular(r, e.VentaID, e.TotalCentavos)
	if errCel != nil {
		m.responderFallo(w, r, errCel)
		return
	}
	c, err := m.svc.IniciarCobroQR(context.WithoutCancel(r.Context()), servicio.PedidoCobroQR{SoloTotal: soloTotal, VentaID: e.VentaID, TotalVisto: (*dinero.Centavos)(e.TotalCentavos),
		CuentaCobroID: e.CuentaCobroID, MontoCentavos: dinero.Centavos(e.MontoCentavos), Imprimir: e.Imprimir,
		Receptor: e.Receptor.aPedido(), ConfirmoRubro: confirmaCuenta(e.ConfirmoRubro, e.RubrosConfirmados, e.CuentaCobroID)})
	m.responderCobroQR(w, r, &c, err)
}

func (m *manejador) operarCobroQR(op func(context.Context) (servicio.CobroQR, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := op(context.WithoutCancel(r.Context()))
		m.responderCobroQR(w, r, &c, err)
	}
}

// iniciarCobroTransferencia abre la espera de la transferencia automática (RF-08).
func (m *manejador) iniciarCobroTransferencia(w http.ResponseWriter, r *http.Request) {
	var e cobroQREntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.CuentaCobroID <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos del cobro no son válidos."))
		return
	}
	soloTotal, errCel := reglasDeCelular(r, e.VentaID, e.TotalCentavos)
	if errCel != nil {
		m.responderFallo(w, r, errCel)
		return
	}
	c, err := m.svc.IniciarCobroTransferencia(context.WithoutCancel(r.Context()), servicio.PedidoCobroTransferencia{SoloTotal: soloTotal, VentaID: e.VentaID, TotalVisto: (*dinero.Centavos)(e.TotalCentavos),
		CuentaCobroID: e.CuentaCobroID, MontoCentavos: dinero.Centavos(e.MontoCentavos), Imprimir: e.Imprimir,
		Receptor: e.Receptor.aPedido(), ConfirmoRubro: confirmaCuenta(e.ConfirmoRubro, e.RubrosConfirmados, e.CuentaCobroID)})
	m.responderCobroQR(w, r, &c, err)
}

// confirmarTransferencia cierra la venta con la transferencia que eligió el cajero (CP-06).
func (m *manejador) confirmarTransferencia(w http.ResponseWriter, r *http.Request) {
	var e struct {
		PagoID               int64            `json:"pago_id"`
		TransferenciasVistas []string         `json:"transferencias_vistas"`
		PIN                  registro.Secreto `json:"pin"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.PagoID <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos de la transferencia no son válidos."))
		return
	}
	c, err := m.svc.ConfirmarTransferencia(context.WithoutCancel(r.Context()),
		servicio.PedidoConfirmarTransferencia{PagoID: e.PagoID, TransferenciasVistas: e.TransferenciasVistas, PIN: e.PIN})
	m.responderCobroQR(w, r, &c, err)
}

// iniciarCobroPoint inicia un cobro integrado con Mercado Pago Point (RF-53).
func (m *manejador) iniciarCobroPoint(w http.ResponseWriter, r *http.Request) {
	var e cobroPointEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.CuentaCobroID <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos del cobro con Point no son válidos."))
		return
	}
	var recargoPB dinero.PuntosBasicos
	var errRecargo error
	if e.Cuotas >= 1 {
		recargoPB, errRecargo = m.svc.RecargoCuotas(e.Cuotas, e.RecargoPB)
	}
	c, err := m.svc.IniciarCobroPoint(context.WithoutCancel(r.Context()), servicio.PedidoCobroPoint{VentaID: e.VentaID, TotalVisto: (*dinero.Centavos)(e.TotalCentavos),
		CuentaCobroID: e.CuentaCobroID,
		MontoCentavos: dinero.Centavos(e.MontoCentavos),
		Cuotas:        e.Cuotas,
		RecargoPB:     recargoPB,
		RecargoPedido: e.RecargoPB,
		ErrorRecargo:  errRecargo,
		Imprimir:      e.Imprimir,
		Receptor:      e.Receptor.aPedido(),
		ConfirmoRubro: confirmaCuenta(e.ConfirmoRubro, e.RubrosConfirmados, e.CuentaCobroID),
	})
	m.responderCobroQR(w, r, &c, err)
}
