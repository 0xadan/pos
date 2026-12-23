package dominio

import "fmt"

// EstadoVenta es el estado del ciclo de vida de VENTA (documento maestro 7.4).
type EstadoVenta string

// Los 7 estados de VENTA (7.4).
const (
	VentaEnCurso         EstadoVenta = "EnCurso"
	VentaPausada         EstadoVenta = "Pausada"
	VentaCancelada       EstadoVenta = "Cancelada"
	VentaEsperandoPago   EstadoVenta = "EsperandoPago"
	VentaConfirmada      EstadoVenta = "Confirmada"
	VentaDevueltaParcial EstadoVenta = "DevueltaParcial"
	VentaAnulada         EstadoVenta = "Anulada"
)

// EventoVenta dispara una transición en la máquina de estados de Venta (7.4).
type EventoVenta string

// Eventos de la máquina de estados de Venta (7.4).
const (
	EvPausar               EventoVenta = "pausar"
	EvRetomar              EventoVenta = "retomar"
	EvCancelar             EventoVenta = "cancelar"
	EvDescartar            EventoVenta = "descartar"
	EvIniciarPagoIntegrado EventoVenta = "iniciar_pago_integrado"
	EvPagoFallido          EventoVenta = "pago_fallido"
	EvConfirmarIntegrado   EventoVenta = "confirmar_integrado"
	EvConfirmarDirecto     EventoVenta = "confirmar_directo"
	EvDevolucionParcial    EventoVenta = "devolucion_parcial"
	EvDevolucionTotal      EventoVenta = "devolucion_total"
)

var estadosValidos = map[EstadoVenta]bool{
	VentaEnCurso:         true,
	VentaPausada:         true,
	VentaCancelada:       true,
	VentaEsperandoPago:   true,
	VentaConfirmada:      true,
	VentaDevueltaParcial: true,
	VentaAnulada:         true,
}

var transicionesVenta = map[EstadoVenta]map[EventoVenta]EstadoVenta{
	VentaEnCurso: {
		EvPausar:               VentaPausada,
		EvCancelar:             VentaCancelada,
		EvIniciarPagoIntegrado: VentaEsperandoPago,
		EvConfirmarDirecto:     VentaConfirmada,
	},
	VentaPausada: {
		EvRetomar:   VentaEnCurso,
		EvDescartar: VentaCancelada,
	},
	VentaEsperandoPago: {
		EvPagoFallido:        VentaEnCurso,
		EvConfirmarIntegrado: VentaConfirmada,
	},
	VentaConfirmada: {
		EvDevolucionParcial: VentaDevueltaParcial,
		EvDevolucionTotal:   VentaAnulada,
	},
	VentaDevueltaParcial: {
		EvDevolucionParcial: VentaDevueltaParcial,
		EvDevolucionTotal:   VentaAnulada,
	},
}

// Valido indica si el estado es uno de los 7 definidos en 7.4.
func (e EstadoVenta) Valido() bool {
	return estadosValidos[e]
}

// Aplicar ejecuta la transición del diagrama 7.4 y devuelve el nuevo estado o
// ErrTransicionInvalida sin mutar el estado original.
func (e EstadoVenta) Aplicar(ev EventoVenta) (EstadoVenta, error) {
	if hacia, ok := transicionesVenta[e][ev]; ok {
		return hacia, nil
	}
	return e, fmt.Errorf("%w: %s → %s", ErrTransicionInvalida, e, ev)
}
