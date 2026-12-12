// RN-23 RF-81 @PC-3 (T-PC3-11, revisión ronda 1, M1): lista exacta de motivos que viajan en `motivo_a_revisar`. El frontend
// (cobrosFacturacion.ts) acepta exactamente estos códigos; si cambia uno, cambian los dos lados.
package dominio_test

import (
	"slices"
	"testing"

	"pos/backend/internal/pagos/dominio"
)

func TestContratoMotivosARevisar(t *testing.T) {
	quiero := []string{"tipo", "cuenta_apagada", "antes_de_activar", "tope", "vencido", "vinculado", "rubro_no_habilitado"}
	var got []string
	for _, m := range dominio.MotivosARevisar() {
		got = append(got, string(m))
	}
	if !slices.Equal(got, quiero) {
		t.Fatalf("motivos = %v; quiero %v", got, quiero)
	}
}
