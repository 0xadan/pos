package servicio

import "time"

// Eventos del outbox que publica pos (RNF-08, ADR 0018). VentaConfirmada sale
// en la transacción del cobro; los derivados los publica el repartidor (o la
// reimpresión) y los consume el módulo hardware.
const (
	EventoVentaConfirmada       = "VentaConfirmada"
	EventoCajonAperturaPedida   = "CajonAperturaPedida"
	EventoTicketImpresionPedida = "TicketImpresionPedida"
)

// Ventanas cortas de los efectos físicos (RF-39, RN-13, decisión del Dueño
// del 2026-12-05): pasado vence_en, el evento se descarta sin abrir ni imprimir.
const (
	VentanaCajon  = 60 * time.Second
	VentanaTicket = 120 * time.Second
	// EsperaCAE es cuánto espera el ticket al CAE de la factura antes de salir con "Comprobante en trámite"
	// (RN-13, ADR 0043). Siempre menor que VentanaTicket.
	EsperaCAE = 10 * time.Second
)

// payloadFacturacionPedida es VentaFacturacionPedida (sin ventana): lo consume el módulo fiscal (ADR 0040).
type payloadFacturacionPedida struct {
	VentaID        int64  `json:"venta_id"`
	Politica       string `json:"politica"`
	FacturarManual bool   `json:"facturar_manual"`
	CuitFactura    string `json:"cuit_factura,omitempty"`
	// TopeCentavos: tope de RN-09 congelado en la venta (T-PC3-05, dec. 12); ausente = evento viejo.
	TopeCentavos *int64 `json:"tope_centavos,omitempty"`
}

// payloadCuponSorteo es CuponSorteoImpresionPedida: solo el id, los datos se leen al imprimir.
type payloadCuponSorteo struct {
	ImpresionID int64 `json:"impresion_sorteo_id"`
}

// payloadCajon es CajonAperturaPedida.
type payloadCajon struct {
	VentaID       int64     `json:"venta_id"`
	DevolucionID  int64     `json:"devolucion_id,omitempty"`
	NumeroTicket  int64     `json:"numero_ticket"`
	DispositivoID int64     `json:"dispositivo_id"`
	VenceEn       time.Time `json:"vence_en"`
}

// payloadTicket es TicketImpresionPedida (reimpresion siempre explícito).
type payloadTicket struct {
	VentaID       int64     `json:"venta_id"`
	NumeroTicket  int64     `json:"numero_ticket"`
	DispositivoID int64     `json:"dispositivo_id"`
	Reimpresion   bool      `json:"reimpresion"`
	DesdeConsulta bool      `json:"desde_consulta,omitempty"` // pedida desde Alt+T
	VenceEn       time.Time `json:"vence_en"`
	// T-PC3-06: id del VentaFacturacionPedida de la venta, hasta cuándo espera el CAE y, en el botón "Imprimir
	// factura", el comprobante que se imprime solo.
	FacturacionEventoID int64      `json:"facturacion_evento_id,omitempty"`
	EsperaCAEHasta      *time.Time `json:"espera_cae_hasta,omitempty"`
	ComprobanteID       int64      `json:"comprobante_id,omitempty"`
	// APedido: el primer pedido hecho a mano (Alt+P, Alt+T, celular), no el ticket automático del cobro.
	APedido bool `json:"a_pedido,omitempty"`
}
