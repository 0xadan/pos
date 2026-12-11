package servicio

import (
	"context"
	"errors"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/reloj"
)

// STUB de T-PC3-04 (F3, pruebas primero): manejador de facturación (RN-01, CU-02 paso 1). La lógica real la escribe
// el desarrollador; Manejar devuelve "no implementado".

// Eventos que crean los comprobantes PendienteCAE.
const (
	// EventoVentaFacturacionPedida: {venta_id, politica, facturar_manual, cuit_factura}; lo publica el repartidor de pos.
	EventoVentaFacturacionPedida = "VentaFacturacionPedida"
	// EventoCobroCCFacturacionPedida: {pago_id}; lo publica contabilidad en Alt+W digital.
	EventoCobroCCFacturacionPedida = "CobroCCFacturacionPedida"
)

// EsperaPuntoVentaFaltante es lo que espera el evento mientras a un CUIT le falta el punto de venta (dec. 6).
const EsperaPuntoVentaFaltante = 5 * time.Minute

// PublicadorOutbox publica eventos en la transacción de quien llama (lo cumple *outbox.Outbox).
type PublicadorOutbox interface {
	Publicar(ctx context.Context, tx db.Ejecutor, tipo string, payload any) (int64, error)
}

// ManejadorFacturacion crea los comprobantes de VentaFacturacionPedida y CobroCCFacturacionPedida.
type ManejadorFacturacion struct{}

// NuevoManejadorFacturacion arma el manejador.
func NuevoManejadorFacturacion(b *db.Base, pol dominio.PoliticaFacturacion, pub PublicadorOutbox, r reloj.Reloj) *ManejadorFacturacion {
	return &ManejadorFacturacion{}
}

// Registrar suma los dos eventos al outbox, sin tope de intentos.
func (m *ManejadorFacturacion) Registrar(o *outbox.Outbox) {
	o.Registrar(EventoVentaFacturacionPedida, m, outbox.Politica{MaxIntentos: outbox.SinTope})
	o.Registrar(EventoCobroCCFacturacionPedida, m, outbox.Politica{MaxIntentos: outbox.SinTope})
}

// Manejar decide en Resultado.Aplicar, en la transacción que cierra el evento.
func (m *ManejadorFacturacion) Manejar(ctx context.Context, ev outbox.Evento) (outbox.Resultado, error) {
	return outbox.Resultado{}, errors.New("no implementado")
}
