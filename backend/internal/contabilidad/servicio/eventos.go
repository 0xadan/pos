package servicio

import "time"

// Eventos del outbox que publica contabilidad (ADR 0018, ADR 0019). El pulso
// usa el mismo nombre que pos: lo atiende el mismo manejador de hardware.
const (
	EventoCajonAperturaPedida = "CajonAperturaPedida"
	EventoCajaImpresionPedida = "CajaImpresionPedida"
)

// Ventanas cortas de los efectos físicos (RF-39, RN-13, ADR 0018): pasado
// vence_en, el evento se descarta sin abrir ni imprimir.
const (
	VentanaCajon     = 60 * time.Second
	VentanaImpresion = 120 * time.Second
)

// Tipos de impreso de CajaImpresionPedida.
const (
	ImpresionMovimiento = "MOVIMIENTO"
	ImpresionCierreX    = "CIERRE_X"
	ImpresionCierreZ    = "CIERRE_Z"
)

// payloadCajon es CajonAperturaPedida de un movimiento de caja o de un cobro de cuenta en efectivo (pago_id).
type payloadCajon struct {
	MovimientoID  int64     `json:"movimiento_id,omitempty"`
	PagoID        int64     `json:"pago_id,omitempty"`
	DispositivoID int64     `json:"dispositivo_id"`
	VenceEn       time.Time `json:"vence_en"`
}

// payloadCaja es CajaImpresionPedida. Nunca lleva el esperado.
type payloadCaja struct {
	Tipo           string     `json:"tipo"`
	MovimientoID   int64      `json:"movimiento_id,omitempty"`
	MovimientoTipo string     `json:"movimiento_tipo,omitempty"`
	TurnoID        int64      `json:"turno_id"`
	Hasta          *time.Time `json:"hasta,omitempty"`
	Reimpresion    bool       `json:"reimpresion"`
	DispositivoID  int64      `json:"dispositivo_id"`
	VenceEn        time.Time  `json:"vence_en"`
}

// payloadFacturacionCC es CobroCCFacturacionPedida: lo consume el módulo fiscal.
type payloadFacturacionCC struct {
	PagoID       int64  `json:"pago_id"`
	TopeCentavos *int64 `json:"tope_centavos,omitempty"`
}
