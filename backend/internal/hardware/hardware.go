package hardware

import (
	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/outbox"
)

// Modulo agrupa los manejadores de impresora y cajón (T-PC1-17) y los
// impresos de caja (T-PC1-18).
type Modulo struct {
	man *servicio.Manejadores
}

// Nuevo valida las dependencias y arma el módulo.
func Nuevo(d servicio.Dependencias) (*Modulo, error) {
	m, err := servicio.NuevosManejadores(d)
	if err != nil {
		return nil, err
	}
	return &Modulo{man: m}, nil
}

// FijarComercio cambia el encabezado de los impresos sin reiniciar.
func (m *Modulo) FijarComercio(c dominio.Comercio) error { return m.man.FijarComercio(c) }

// FijarConfig cambia ancho y pin del cajón sin reiniciar (RF-39).
func (m *Modulo) FijarConfig(c dominio.ConfigImpresora) error { return m.man.FijarConfig(c) }

// Panel arma las pruebas de impresora y cajón de la pantalla, con la misma impresora, encabezado y ancho.
func (m *Modulo) Panel(encontrada func() bool, dueno servicio.DuenoPIN, aud servicio.Auditor) *servicio.Panel {
	return servicio.NuevoPanel(m.man, encontrada, dueno, aud)
}

// Registrar asocia los manejadores a sus eventos, con el tope de respaldo
// (la ventana corta antes). Se llama antes de RecuperarHuerfanos.
func (m *Modulo) Registrar(o *outbox.Outbox) {
	pol := outbox.Politica{MaxIntentos: servicio.MaxIntentosImpresora}
	o.Registrar(servicio.EventoCajonAperturaPedida, m.man.Cajon(), pol)
	o.Registrar(servicio.EventoTicketImpresionPedida, m.man.Ticket(), pol)
	o.Registrar(servicio.EventoCajaImpresionPedida, m.man.Caja(), pol)
	if m.man.CuponSorteo() != nil { // sin vencimiento: se reintenta hasta que sale
		o.Registrar(servicio.EventoCuponSorteoImpresionPedida, m.man.CuponSorteo(), outbox.Politica{MaxIntentos: outbox.SinTope})
	}
}
