// RF-89 (T-NUE-49): cada inconsistencia dice qué es y a qué hora, sin depender de otras listas.
package dominio_test

import (
	"testing"

	"pos/backend/internal/fiscal/dominio"
)

func TestConciliar_QueEsYHora(t *testing.T) {
	mes, err := dominio.ParsearMes("2026-12")
	if err != nil {
		t.Fatal(err)
	}
	const cuando = "2026-12-10T21:10:00.000Z"
	r := dominio.Conciliar(dominio.EntradaConciliacion{Mes: mes, Cobros: []dominio.CobroConc{{ID: 7, CUIT: "20111111112",
		Cuenta: "MP Verdulería", Estado: "Pendiente", Fecha: cuando, Monto: 100, Medio: "TRANSFERENCIA"}},
	})
	if len(r.Inconsistencias) != 1 {
		t.Fatalf("inconsistencias = %+v", r.Inconsistencias)
	}
	i := r.Inconsistencias[0]
	if i.FechaHora != cuando || i.Cuenta != "MP Verdulería" || i.Medio != "TRANSFERENCIA" {
		t.Errorf("inconsistencia = %+v", i)
	}
}
