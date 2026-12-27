package permisos_test

import "testing"

// RF-18, CP-87 (B-065 descartado): lo que falta lo puede anotar o quitar cualquier operador, sin PIN. La auditoría
// del 2026-12-26 proponía vedar estas rutas al Cajero; contradice RF-18 y no se hizo.
func TestPermitidas_SeAcabo_RF18(t *testing.T) {
	for _, p := range []string{"GET /api/faltantes", "POST /api/productos/{id}/faltante", "DELETE /api/productos/{id}/faltante"} {
		if !permisosPermitidas(p) {
			t.Errorf("%s tiene que estar permitida al Cajero (y no en Vedadas)", p)
		}
	}
}
