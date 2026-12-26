package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
)

// RF-02, RN-21: motivos de descarte y estados desde los que se puede descartar.
func TestDescartarTicketEnEspera(t *testing.T) {
	for codigo, quiero := range map[string]string{
		"no_lo_lleva": "No lo lleva", "error_carga": "Error de carga", "otro": "Otro", "": "", "Otro": "",
	} {
		got, err := dominio.MotivoDescarte(codigo)
		if got != quiero || (quiero == "") != (err != nil) {
			t.Errorf("MotivoDescarte(%q) = %q, %v", codigo, got, err)
		}
	}
	ahora := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	for estado, ok := range map[dominio.EstadoVenta]bool{
		dominio.VentaPausada: true, dominio.VentaEnCurso: false, dominio.VentaEsperandoPago: false,
		dominio.VentaConfirmada: false, dominio.VentaCancelada: false,
	} {
		v := dominio.Venta{Estado: estado}
		err := v.Descartar("Otro", ahora)
		if (err == nil) != ok {
			t.Errorf("Descartar desde %s: %v", estado, err)
		}
		if ok && (v.Estado != dominio.VentaCancelada || v.MotivoCancelacion == nil || *v.MotivoCancelacion != "Otro") {
			t.Errorf("venta descartada = %+v", v)
		}
		if !ok && v.Estado != estado {
			t.Errorf("Descartar mutó %s", estado)
		}
	}
}
