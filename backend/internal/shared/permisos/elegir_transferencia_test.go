package permisos_test

import (
	"testing"

	"pos/backend/internal/shared/permisos"
)

// RN-21 (auditoría 2026-12-26, B-024; decisión del Dueño, enmienda del ADR 0084): elegir a qué cobro corresponde un
// pago anotado a mano decide si se factura. La hace solo el Dueño; el Cajero puede ver la lista, no elegir.
func TestElegirTransferencia_SoloElDueno_B024(t *testing.T) {
	const elegir = "POST /api/transferencias-a-elegir/{pago}"
	if !permisos.Vedadas[elegir] || permisos.Permitidas[elegir] {
		t.Errorf("%s: vedada %v, permitida %v; quiero vedada al Cajero", elegir, permisos.Vedadas[elegir], permisos.Permitidas[elegir])
	}
	const lista = "GET /api/transferencias-a-elegir"
	if !permisos.Permitidas[lista] || permisos.Vedadas[lista] {
		t.Errorf("%s: el Cajero tiene que poder ver qué espera", lista)
	}
}
