// RF-89 (T-NUE-49): cada inconsistencia dice qué es y a qué hora, sin depender de otras listas.
package dominio_test

import (
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/dinero"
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

// RF-89 RN-23 (N-08, D20): la factura de un cobro devuelto en parte va por lo que quedó y no es una diferencia; la que
// salió entera antes de la devolución tampoco. Sin factura, lo que falta facturar es lo que quedó.
func TestConciliar_CobroDevueltoEnParte_N08(t *testing.T) {
	mes, err := dominio.ParsearMes("2026-12")
	if err != nil {
		t.Fatal(err)
	}
	const cuando = "2026-12-10T21:10:00.000Z"
	for nombre, c := range map[string]struct {
		facturado, quiero int64 // 0 = sin factura / sin inconsistencia
	}{"por lo que quedó": {700, 0}, "entera": {1000, 0}, "otro monto": {500, 700}, "sin factura": {0, 700}} {
		t.Run(nombre, func(t *testing.T) {
			e := dominio.EntradaConciliacion{Mes: mes, Cobros: []dominio.CobroConc{{ID: 7, CUIT: "20111111112", Cuenta: "MP",
				Estado: "AFacturar", Fecha: cuando, Monto: 1000, Devuelto: 300, Medio: "TRANSFERENCIA"}}}
			if c.facturado != 0 {
				e.ComprobantesDeCobros = []dominio.ComprobanteConc{{ID: 1, TipoCbte: 11, CobroRecibidoID: 7, CUIT: "20111111112",
					Monto: dinero.Centavos(c.facturado), Estado: "FacturadaCAE", CAE: "1", FechaCbte: "20261210"}}
			}
			r := dominio.Conciliar(e)
			var got int64
			if len(r.Inconsistencias) > 0 {
				got = int64(r.Inconsistencias[0].Monto)
			}
			if got != c.quiero || len(r.Inconsistencias) > 1 {
				t.Errorf("inconsistencias = %+v; quiero monto %d", r.Inconsistencias, c.quiero)
			}
		})
	}
}

// RF-89 RN-23 (N-08): un cobro devuelto entero y sin factura no se reclama, y los totales suman solo lo que quedó.
func TestConciliar_LoDevueltoNoSeReclama_N08(t *testing.T) {
	mes, err := dominio.ParsearMes("2026-12")
	if err != nil {
		t.Fatal(err)
	}
	const cuando = "2026-12-10T21:10:00.000Z"
	cobro := func(id, devuelto int64) dominio.CobroConc {
		return dominio.CobroConc{ID: id, CUIT: "20111111112", Cuenta: "MP", Estado: "ARevisar", Fecha: cuando,
			Monto: 1000, Devuelto: dinero.Centavos(devuelto), Medio: "TRANSFERENCIA"}
	}
	r := dominio.Conciliar(dominio.EntradaConciliacion{Mes: mes, Cobros: []dominio.CobroConc{cobro(1, 1000), cobro(2, 300)}})
	if len(r.Inconsistencias) != 1 || r.Inconsistencias[0].Ref.CobroRecibidoID != 2 || r.Inconsistencias[0].Monto != 700 {
		t.Errorf("inconsistencias = %+v; quiero solo el cobro 2 por 700", r.Inconsistencias)
	}
	if len(r.Totales) != 1 || r.Totales[0].CobradoDigital != 700 {
		t.Errorf("totales = %+v; quiero 700 cobrado", r.Totales)
	}
}
