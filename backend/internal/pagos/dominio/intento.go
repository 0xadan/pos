package dominio

import (
	"crypto/sha1"
	"errors"
	"fmt"
	"slices"
	"time"

	"pos/backend/internal/shared/dinero"
)

// EstadoIntento es el estado de un intento de cobro (documento maestro 7.4).
// El texto es el que se guarda en la base.
type EstadoIntento string

// Estados del intento de cobro.
const (
	IntentoCreado        EstadoIntento = "Creado"
	IntentoEsperandoPago EstadoIntento = "EsperandoPago"
	IntentoAprobado      EstadoIntento = "Aprobado"
	IntentoRechazado     EstadoIntento = "Rechazado"
	IntentoVencido       EstadoIntento = "Vencido"
	IntentoCancelado     EstadoIntento = "Cancelado"
	IntentoTimeout       EstadoIntento = "Timeout"
)

// ErrTransicionIntento indica un cambio de estado que 7.4 no permite. Es
// técnico: no se muestra al cajero.
var ErrTransicionIntento = errors.New("pagos: transición de intento no permitida")

// Los estados que no figuran como origen son finales.
var transicionesIntento = map[EstadoIntento][]EstadoIntento{
	IntentoCreado:        {IntentoEsperandoPago, IntentoRechazado, IntentoTimeout},
	IntentoEsperandoPago: {IntentoAprobado, IntentoVencido, IntentoCancelado, IntentoRechazado, IntentoTimeout},
	IntentoTimeout:       {IntentoAprobado, IntentoCancelado},
}

// CambiarA devuelve el estado nuevo o ErrTransicionIntento.
func (e EstadoIntento) CambiarA(nuevo EstadoIntento) (EstadoIntento, error) {
	if !slices.Contains(transicionesIntento[e], nuevo) {
		return "", fmt.Errorf("%w: %s a %s", ErrTransicionIntento, e, nuevo)
	}
	return nuevo, nil
}

// Abierto indica que el intento sigue sin resolver: hay como mucho uno por
// venta y uno por cuenta (RN-03).
func (e EstadoIntento) Abierto() bool {
	return len(transicionesIntento[e]) > 0
}

// ResultadoOrdenMP traduce el status de una orden de Mercado Pago. Si no está
// resuelta (created o desconocido) devuelve false: sigue pendiente.
func ResultadoOrdenMP(status string) (EstadoIntento, bool) {
	switch status {
	case "processed":
		return IntentoAprobado, true
	case "expired":
		return IntentoVencido, true
	case "canceled":
		return IntentoCancelado, true
	case "failed", "refunded":
		return IntentoRechazado, true
	}
	return "", false
}

// ReferenciaExterna es el external_reference de la orden: único por intento
// (RN-03).
func ReferenciaExterna(ventaID int64, numero int) string {
	return fmt.Sprintf("venta-%d-%d", ventaID, numero)
}

// Espacio de nombres URL de RFC 9562.
const espacioUUID = "\x6b\xa7\xb8\x11\x9d\xad\x11\xd1\x80\xb4\x00\xc0\x4f\xd4\x30\xc8"

// ClaveCancelacion deriva del intento la X-Idempotency-Key para cancelar su
// orden (UUIDv5): es estable entre reinicios y no se guarda.
func ClaveCancelacion(claveIntento string) string {
	h := sha1.Sum([]byte(espacioUUID + claveIntento + "cancel"))
	h[6] = h[6]&0x0f | 0x50 // versión 5
	h[8] = h[8]&0x3f | 0x80 // variante RFC
	return fmt.Sprintf("%x-%x-%x-%x-%x", h[0:4], h[4:6], h[6:8], h[8:10], h[10:16])
}

// ClaveDevolucionOrden deriva del intento la X-Idempotency-Key para devolver su orden entera (UUIDv5):
// repetir el pedido nunca devuelve dos veces.
func ClaveDevolucionOrden(claveIntento string) string {
	return ClaveCancelacion(claveIntento + "refund")
}

// Medios de un intento de cobro integrado.
const (
	MedioIntentoQR            = "QR"
	MedioIntentoTransferencia = "TRANSFERENCIA"
	MedioIntentoPoint         = "POINT"
)

// IntentoCobro es una orden de cobro integrado (INTENTO_COBRO, 7.2).
// OrdenID queda vacío hasta que Mercado Pago responde.
type IntentoCobro struct {
	ID                int64
	VentaID           int64
	Numero            int
	CuentaCobroID     int64
	Monto             dinero.Centavos
	ClaveIdempotencia string
	ReferenciaExterna string
	OrdenID           string
	Estado            EstadoIntento
	VenceEn           time.Time
	Imprimir          bool
	Medio             string // QR, TRANSFERENCIA o POINT (vacío vale QR)
	Respuesta         string // respuesta_json
	CreadoEn          time.Time
}

// Claves de intento_cobro.respuesta_json que las consultas SQL de pagos leen por nombre. La
// escribe pos/servicio (struct respuestaIntento); una prueba de contrato fija que coincidan
// (RN-12: renombrar un tag sin cambiar esto dejaría pasar un pago externo usado).
const (
	ClaveRespuestaAviso           = "aviso"
	ClaveRespuestaIDExterno       = "id_externo"
	ClaveRespuestaCuotasDistintas = "cuotas_distintas"
)
