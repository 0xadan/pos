// RN-23 RF-81 ADR 0047 ADR 0048 @PC-3 (T-PC3-11, revisión de pruebas T5): EvaluarCobroRecibido omite un cobro que ya tiene comprobante.
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
)

func TestEvaluarCobroRecibido_ConComprobanteSeOmite(t *testing.T) {
	ahora := time.Date(2026, 12, 12, 15, 0, 0, 0, time.UTC)
	desde := ahora.Add(-48 * time.Hour)
	tope := int64(500_000)
	base := dominio.CobroAEvaluar{Existe: true, Estado: "Recibido", Tipo: "TRANSFERENCIA_CVU", MontoCentavos: 100_000,
		FechaPago: ahora.Add(-time.Hour), CuentaActiva: true, FacturarDesde: &desde, RubroHabilitado: true, TopeCentavos: &tope}
	if a, _ := dominio.EvaluarCobroRecibido(base, ahora); a != dominio.CobroFacturar {
		t.Fatalf("control sin comprobante = %v; quiero CobroFacturar", a)
	}
	for _, manual := range []bool{false, true} {
		c := base
		c.TieneComprobante, c.Manual = true, manual
		if a, cierre := dominio.EvaluarCobroRecibido(c, ahora); a != dominio.CobroOmitir || cierre != dominio.CierreOmitidoCobro {
			t.Errorf("con comprobante (manual=%v) = (%v, %q); quiero omitir", manual, a, cierre)
		}
	}
}
