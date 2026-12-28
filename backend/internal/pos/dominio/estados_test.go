// 7.4 (ciclo de vida de VENTA) y RNF-08 (máquinas de estados explícitas):
// matriz exhaustiva estado × evento para los 7 estados de Venta. Plan T-PC1-10.
//
// Contrato que asumen estas pruebas (backend/internal/pos/dominio):
//
//	type EstadoVenta string
//	const (
//		VentaEnCurso         EstadoVenta = "EnCurso"
//		VentaPausada         EstadoVenta = "Pausada"
//		VentaCancelada       EstadoVenta = "Cancelada"
//		VentaEsperandoPago   EstadoVenta = "EsperandoPago"
//		VentaConfirmada      EstadoVenta = "Confirmada"
//		VentaDevueltaParcial EstadoVenta = "DevueltaParcial"
//		VentaAnulada         EstadoVenta = "Anulada"
//	)
//	func (e EstadoVenta) Valido() bool
//	func (e EstadoVenta) Aplicar(ev EventoVenta) (EstadoVenta, error) // ErrTransicionInvalida si es ilegal
//
//	type EventoVenta string
//	const (
//		EvPausar               EventoVenta = "pausar"
//		EvRetomar              EventoVenta = "retomar"
//		EvCancelar             EventoVenta = "cancelar"
//		EvIniciarPagoIntegrado EventoVenta = "iniciar_pago_integrado"
//		EvPagoFallido          EventoVenta = "pago_fallido"
//		EvConfirmarIntegrado   EventoVenta = "confirmar_integrado"
//		EvConfirmarDirecto     EventoVenta = "confirmar_directo"
//		EvDevolucionParcial    EventoVenta = "devolucion_parcial"
//		EvDevolucionTotal      EventoVenta = "devolucion_total"
//	)
package dominio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/pos/dominio"
)

// 7.4 RNF-08: todas las combinaciones estado × evento; acepta únicamente las
// 11 transiciones del diagrama 7.4 y rechaza las demás con ErrTransicionInvalida
// sin mutar el estado.
func TestVenta_MaquinaEstados74(t *testing.T) {
	todosEstados := []dominio.EstadoVenta{
		dominio.VentaEnCurso,
		dominio.VentaPausada,
		dominio.VentaCancelada,
		dominio.VentaEsperandoPago,
		dominio.VentaConfirmada,
		dominio.VentaDevueltaParcial,
		dominio.VentaAnulada,
	}
	todosEventos := []dominio.EventoVenta{
		dominio.EvPausar,
		dominio.EvRetomar,
		dominio.EvCancelar,
		dominio.EvDescartar,
		dominio.EvIniciarPagoIntegrado,
		dominio.EvPagoFallido,
		dominio.EvConfirmarIntegrado,
		dominio.EvConfirmarDirecto,
		dominio.EvDevolucionParcial,
		dominio.EvDevolucionTotal,
	}

	for _, e := range todosEstados {
		if !e.Valido() {
			t.Errorf("estado %q debería ser válido", e)
		}
	}
	for _, malo := range []dominio.EstadoVenta{"", "en_curso", "Abierta", "Borrada"} {
		if malo.Valido() {
			t.Errorf("estado %q no debería ser válido", malo)
		}
	}

	validas := map[[2]string]dominio.EstadoVenta{
		{string(dominio.VentaEnCurso), string(dominio.EvPausar)}:                    dominio.VentaPausada,
		{string(dominio.VentaPausada), string(dominio.EvRetomar)}:                   dominio.VentaEnCurso,
		{string(dominio.VentaPausada), string(dominio.EvDescartar)}:                 dominio.VentaCancelada,
		{string(dominio.VentaEnCurso), string(dominio.EvCancelar)}:                  dominio.VentaCancelada,
		{string(dominio.VentaEnCurso), string(dominio.EvIniciarPagoIntegrado)}:      dominio.VentaEsperandoPago,
		{string(dominio.VentaEsperandoPago), string(dominio.EvPagoFallido)}:         dominio.VentaEnCurso,
		{string(dominio.VentaEsperandoPago), string(dominio.EvConfirmarIntegrado)}:  dominio.VentaConfirmada,
		{string(dominio.VentaEnCurso), string(dominio.EvConfirmarDirecto)}:          dominio.VentaConfirmada,
		{string(dominio.VentaConfirmada), string(dominio.EvDevolucionParcial)}:      dominio.VentaDevueltaParcial,
		{string(dominio.VentaDevueltaParcial), string(dominio.EvDevolucionParcial)}: dominio.VentaDevueltaParcial,
		{string(dominio.VentaConfirmada), string(dominio.EvDevolucionTotal)}:        dominio.VentaAnulada,
		{string(dominio.VentaDevueltaParcial), string(dominio.EvDevolucionTotal)}:   dominio.VentaAnulada,
	}

	for _, desde := range todosEstados {
		for _, ev := range todosEventos {
			t.Run(string(desde)+"/"+string(ev), func(t *testing.T) {
				esperado, ok := validas[[2]string{string(desde), string(ev)}]
				hacia, err := desde.Aplicar(ev)
				if ok {
					if err != nil {
						t.Fatalf("transición válida %s → %s falló: %v", desde, ev, err)
					}
					if hacia != esperado {
						t.Errorf("estado resultante = %s; quiero %s", hacia, esperado)
					}
					return
				}
				if !errors.Is(err, dominio.ErrTransicionInvalida) {
					t.Errorf("transición ilegal %s → %s: err = %v; quiero ErrTransicionInvalida", desde, ev, err)
				}
				if hacia != desde {
					t.Errorf("transición ilegal mutó estado a %s; quiero %s", hacia, desde)
				}
			})
		}
	}
}
