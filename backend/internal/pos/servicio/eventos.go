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
}
