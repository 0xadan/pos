// RF-80, RN-03, RN-23, ADR 0113 (T-NUE-103): la ventana de una venta arranca al crear el ticket, pero solo dentro de la de
// RN-03 se une solo.
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
)

func TestVentanaDelTicket_UnionSolaSoloEnLaVentanaCorta(t *testing.T) {
	ahora := time.Date(2026, 12, 24, 15, 0, 0, 0, time.UTC)
	v := dominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute}
	pago := func(creado time.Duration) dominio.PagoTransferenciaManual {
		return dominio.PagoTransferenciaManual{ID: 1, CuentaCobroID: 1, Monto: 100, VentaID: 7, InicioCobro: ahora, CreadoEn: ahora,
			InicioVenta: ahora.Add(-creado)}
	}
	cobro := func(id int64, antes time.Duration, estado dominio.EstadoCobroRecibido, retenido ...int64) dominio.CobroRecibido {
		return dominio.CobroRecibido{ID: id, CuentaCobroID: 1, Monto: 100, FechaPago: ahora.Add(-antes), Estado: estado,
			Tipo: dominio.TipoCobroTransferenciaCVU, RetenidoPor: retenido}
	}
	for _, c := range []struct {
		nombre    string
		ticket    time.Duration
		cobros    []dominio.CobroRecibido
		unidos    int
		preguntar bool
	}{
		{"uno en la ventana corta", time.Hour, []dominio.CobroRecibido{cobro(1, time.Minute, dominio.CobroRecibidoRecibido)}, 1, false},
		{"uno solo, más atrás: no se une", time.Hour, []dominio.CobroRecibido{cobro(1, 20*time.Minute, dominio.CobroRecibidoAFacturar)}, 0, true},
		{"frenado, más atrás: se pregunta", time.Hour, []dominio.CobroRecibido{cobro(1, 20*time.Minute, dominio.CobroRecibidoARevisar, 7)}, 0, true},
		{"frenado por este ticket, en la corta: se une", time.Hour, []dominio.CobroRecibido{cobro(1, time.Minute, dominio.CobroRecibidoARevisar, 7)}, 1, false},
		{"frenado por otro ticket, en la corta: se pregunta", time.Hour, []dominio.CobroRecibido{cobro(1, time.Minute, dominio.CobroRecibidoARevisar, 9)}, 0, true},
		{"dos desde que se creó el ticket: no se une", time.Hour, []dominio.CobroRecibido{
			cobro(1, time.Minute, dominio.CobroRecibidoRecibido), cobro(2, 30*time.Minute, dominio.CobroRecibidoAFacturar)}, 0, true},
		{"antes de crear el ticket: no cuenta", 10 * time.Minute, []dominio.CobroRecibido{cobro(1, 11*time.Minute, dominio.CobroRecibidoAFacturar)}, 0, false},
		{"más de 12 h: fuera del tope", 20 * time.Hour, []dominio.CobroRecibido{cobro(1, 13*time.Hour, dominio.CobroRecibidoAFacturar)}, 0, false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			p := pago(c.ticket)
			res := dominio.EmparejarTransferenciaManual([]dominio.PagoTransferenciaManual{p}, c.cobros, v)
			if len(res.Pares) != c.unidos {
				t.Errorf("pares = %+v; quiero %d", res.Pares, c.unidos)
			}
			if got := len(res.Pares) == 0 && dominio.HayQueElegir(p, c.cobros, v); got != c.preguntar {
				t.Errorf("hay que elegir = %v; quiero %v", got, c.preguntar)
			}
		})
	}
}
