// RF-89, RN-01, RN-23.3 (auditoría 2026-12-22, C1): cobro de deuda cuyo ingreso ya se facturó como cobro recibido.
package dominio

import (
	"testing"
	"time"

	"pos/backend/internal/shared/dinero"
)

func TestConciliar_CobroDeDeudaConFacturaDelCobroRecibido(t *testing.T) {
	const cuit = "20123456786"
	mes := Mes("2026-12")
	ahora := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	cobro := func(id int64, estado EstadoComprobante) ComprobanteConc {
		return ComprobanteConc{ID: id, PagoID: 1, CobroRecibidoID: 9, CUIT: cuit, TipoCbte: 11, Estado: string(estado), Monto: 1_000_000,
			CAE: "1", FechaCbte: "2026-12-11", Creado: "2026-12-11T14:00:00.000Z"}
	}
	propia := func(id int64, estado EstadoComprobante, monto dinero.Centavos) ComprobanteConc {
		c := cobro(id, estado)
		c.CobroRecibidoID, c.Monto = 0, monto
		return c
	}
	for _, caso := range []struct {
		nombre     string
		facturable dinero.Centavos
		cbtes      []ComprobanteConc
		quiero     string
	}{
		{"todo facturable", 1_000_000, []ComprobanteConc{cobro(1, FacturadaCAE)}, ""},
		{"parte facturable", 600_000, []ComprobanteConc{cobro(1, FacturadaCAE)}, IncMontoDistinto},
		{"nada facturable", 0, []ComprobanteConc{cobro(1, FacturadaCAE)}, IncMontoDistinto},
		{"corregida con NC parcial", 600_000, []ComprobanteConc{cobro(1, ConNCParcial)}, ""},
		{"anulada con NC", 600_000, []ComprobanteConc{cobro(1, AnuladaConNC)}, ""},
		{"anulada, y la propia rechazada", 600_000, []ComprobanteConc{cobro(1, AnuladaConNC), propia(2, RechazadaARCA, 600_000)}, IncRechazado},
		{"anulada, y la propia bien", 600_000, []ComprobanteConc{cobro(1, AnuladaConNC), propia(2, FacturadaCAE, 600_000)}, ""},
		{"dos facturas por la misma plata", 1_000_000, []ComprobanteConc{cobro(1, FacturadaCAE), propia(2, FacturadaCAE, 1_000_000)}, IncDobleComprobante},
		{"dos facturas, una con NC parcial", 1_000_000, []ComprobanteConc{cobro(1, ConNCParcial), propia(2, FacturadaCAE, 1_000_000)}, IncDobleComprobante},
		{"sin factura y nada facturable", 0, nil, ""},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			r := Conciliar(EntradaConciliacion{Mes: mes, Ahora: ahora, ComprobantesDePagos: caso.cbtes, Pagos: []PagoConc{{ID: 1, MovimientoCCID: 5,
				Medio: "TRANSFERENCIA", CUIT: cuit, Fecha: "2026-12-11T14:00:00.000Z", Monto: 1_000_000, FacturableCC: caso.facturable}}})
			got := ""
			for _, i := range r.Inconsistencias {
				got += i.Tipo
			}
			if got != caso.quiero {
				t.Errorf("inconsistencias = %q; quiero %q", got, caso.quiero)
			}
		})
	}
}
