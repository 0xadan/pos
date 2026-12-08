// T-PC1-24, RF-05, RF-47, HU-04: impresion_modo e impresion_default se
// aplican al cobro siguiente, sin reiniciar.
//
// Contrato: func (*Servicio) FijarImpresion(modo, porDefecto string) error
package servicio_test

import (
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
)

func TestFijarImpresion_CobroSiguiente_RF47_HU04(t *testing.T) {
	e := nuevoEntornoCobro(t, conModoImpresion("preguntar", "no_imprimir"))
	e.prepararProducto("Fideo", 113_000, "7792222222222")

	cobrar := func() bool {
		t.Helper()
		e.escanear("7792222222222", 1)
		res, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{Medio: dominio.MedioEfectivo, MontoCentavos: 113_000, EfectivoRecibidoCentavos: cent(113_000)}},
		})
		if err != nil {
			t.Fatalf("CobrarTicket: %v", err)
		}
		return res.Imprimir
	}
	fijar := func(modo, def string) {
		t.Helper()
		if err := e.pos.FijarImpresion(modo, def); err != nil {
			t.Fatalf("FijarImpresion(%s, %s): %v", modo, def, err)
		}
	}

	if cobrar() {
		t.Fatal("HU-04: preguntar + no_imprimir no imprime con Enter")
	}
	fijar("siempre", "no_imprimir")
	if !cobrar() {
		t.Error("siempre: no imprimió")
	}
	fijar("preguntar", "imprimir")
	if !cobrar() {
		t.Error("preguntar + imprimir: no imprimió")
	}
	fijar("nunca", "imprimir")
	if cobrar() {
		t.Error("nunca: imprimió")
	}
	for _, c := range [][2]string{{"", "imprimir"}, {"a veces", "imprimir"}, {"siempre", "si"}} {
		if err := e.pos.FijarImpresion(c[0], c[1]); err == nil {
			t.Errorf("FijarImpresion(%q, %q) = nil", c[0], c[1])
		}
	}
	if cobrar() {
		t.Error("un valor inválido cambió el vigente (era nunca)")
	}
}
