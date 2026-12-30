// RN-23 RF-81 @PC-3 (T-PC3-11, revisión ronda 1, M1): lista exacta de motivos que viajan en `motivo_a_revisar`. El frontend
// (cobrosFacturacion.ts) acepta estos códigos; pago_anotado (ADR 0085) todavía lo muestra sin motivo. fiado_facturado: propuesta 0124; venta_sin_sistema: RN-23.7.
package dominio_test

import (
	"slices"
	"testing"

	"pos/backend/internal/pagos/dominio"
)

func TestContratoMotivosARevisar(t *testing.T) {
	quiero := []string{"tipo", "cuenta_apagada", "antes_de_activar", "tope", "vencido", "vinculado", "rubro_no_habilitado", "pago_anotado", "monto_distinto_venta", "cobro_abierto", "ticket_en_espera", "devuelto", "restaurado", "no_figura", "fiado_facturado", "venta_sin_sistema"}
	var got []string
	for _, m := range dominio.MotivosARevisar() {
		got = append(got, string(m))
	}
	if !slices.Equal(got, quiero) {
		t.Fatalf("motivos = %v; quiero %v", got, quiero)
	}
}
