// RF-89 RN-19 @PC-5 (CIERRE-PC-5, H16): una Nota de Crédito trabada (RechazadaARCA, o PendienteCAE de más de 24 h) es una
// inconsistencia de su CUIT, igual que una factura (ADR 0045: la NC rechazada se reenvía y no se descarta; ADR 0056).
package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
)

// deComprobante devuelve las inconsistencias que apuntan al comprobante dado.
func deComprobante(incs []dominio.Inconsistencia, id int64) []dominio.Inconsistencia {
	var out []dominio.Inconsistencia
	for _, i := range incs {
		if i.Ref.ComprobanteID == id {
			out = append(out, i)
		}
	}
	return out
}

func TestConciliacion_H16_NCTrabadaEsInconsistencia(t *testing.T) {
	casos := []struct {
		nombre string
		estado string        // "Pendiente", "Rechazada" o "CAE"
		espera time.Duration // lo que corre el reloj después de crear la NC
		quiero string        // tipo esperado; "" = ninguna
		// quieroEstadoDev: nota_credito_estado de la devolución (HU-12, RF-89)
		quieroEstadoDev string
	}{
		{"rechazada sin resolver", "Rechazada", time.Hour, dominio.IncRechazado, "trabada"},
		{"pendiente de más de 24 h", "Pendiente", 25 * time.Hour, dominio.IncPendienteVencido, "trabada"},
		{"pendiente reciente no es todavía", "Pendiente", 23 * time.Hour, "", "en_tramite"},
		{"pendiente a 24 h justas no es todavía", "Pendiente", 24 * time.Hour, "", "en_tramite"},
		{"con CAE está en orden", "CAE", 72 * time.Hour, "", "con_cae"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoConc(t)
			v := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 300_000, Cuit: fiscaltest.CuitA},
				fiscaltest.PagoFx{Medio: "QR", Monto: 200_000, Cuit: fiscaltest.CuitB})
			e.facturaDePago(v.ID, v.Pagos[0], fiscaltest.CuitA, 300_000, false)
			fQ := e.facturaDePago(v.ID, v.Pagos[1], fiscaltest.CuitB, 200_000, false)
			dev := e.devolver(v.ID, "QR", fiscaltest.CuitB, 80_000, fQ)
			var nc int64
			if err := e.Base.Lector().QueryRowContext(t.Context(), `SELECT nota_credito_id FROM devolucion_nc WHERE devolucion_id = ?`, dev).Scan(&nc); err != nil || nc == 0 {
				t.Fatalf("NC de la devolución %d: %d, %v", dev, nc, err)
			}
			switch c.estado {
			case "Rechazada":
				e.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, nc)
			case "CAE":
				e.emitir(nc, e.Reloj.Ahora().UTC().Format("2006-01-02"))
			}
			e.Reloj.Avanzar(c.espera)

			conc := e.conciliar("2026-12", "")
			var estadoDev, hallada = "", false
			for _, d := range conc.Devoluciones {
				if d.ID == dev {
					estadoDev, hallada = d.EstadoNC, true
				}
			}
			if !hallada || estadoDev != c.quieroEstadoDev {
				t.Errorf("EstadoNC de la devolución %d = %q (hallada %v); quiero %q", dev, estadoDev, hallada, c.quieroEstadoDev)
			}
			got := deComprobante(conc.Inconsistencias, nc)
			if c.quiero == "" {
				if len(got) != 0 {
					t.Fatalf("inconsistencias de la NC = %+v; quiero ninguna", got)
				}
				return
			}
			if len(got) != 1 {
				t.Fatalf("inconsistencias de la NC %d = %+v; quiero una %s", nc, got, c.quiero)
			}
			i := got[0]
			if i.Tipo != c.quiero || i.CUIT != fiscaltest.CuitB || i.Monto != 80_000 || i.MontoComprobante == nil || *i.MontoComprobante != 80_000 ||
				i.Pantalla != dominio.PantallaContingencia || !i.NotaCredito || i.Ref.DevolucionID != dev || i.Ref.VentaID != v.ID || i.Fecha == "" {
				t.Fatalf("inconsistencia = %+v; quiero %s de B por 80000, contingencia, devolución %d, venta %d", i, c.quiero, dev, v.ID)
			}
			// Tiene NC: no es además una devolución sin NC.
			if n := len(sinNC(e.conciliar("2026-12", "").Inconsistencias)); n != 0 {
				t.Errorf("devolucion_sin_nc = %d; quiero 0 (la NC existe, está trabada)", n)
			}
			// Sale filtrando por el CUIT de la NC y no por el otro.
			if n := len(deComprobante(e.conciliar("2026-12", fiscaltest.CuitB).Inconsistencias, nc)); n != 1 {
				t.Errorf("filtrando por B: %d; quiero 1", n)
			}
			if n := len(deComprobante(e.conciliar("2026-12", fiscaltest.CuitA).Inconsistencias, nc)); n != 0 {
				t.Errorf("filtrando por A: %d; quiero 0", n)
			}
			// Es del mes en que nació la NC: el mes siguiente no la repite.
			if n := len(deComprobante(e.conciliar("2027-01", "").Inconsistencias, nc)); n != 0 {
				t.Errorf("enero: %d; quiero 0", n)
			}
		})
	}
}

// La NC de un cobro recibido (ADR 0048), sin devolución, también se reporta, con el cobro como referencia.
func TestConciliacion_H16_NCDeCobroRecibidoRechazada(t *testing.T) {
	e := nuevoEntornoConc(t)
	v := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 200_000, Cuit: fiscaltest.CuitB})
	e.CobroRecibidoFacturado(v.Pagos[0], fiscaltest.CuitB)
	var fc, cobro int64
	if err := e.Base.Lector().QueryRowContext(t.Context(), `SELECT id, cobro_recibido_id FROM comprobante_fiscal ORDER BY id DESC LIMIT 1`).Scan(&fc, &cobro); err != nil || cobro == 0 {
		t.Fatalf("factura del cobro: %d, %v", cobro, err)
	}
	e.emitir(fc, e.Reloj.Ahora().UTC().Format("2006-01-02"))
	nc := e.NuevaNC(fc, 200_000)
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, nc)

	got := deComprobante(e.conciliar("2026-12", "").Inconsistencias, nc)
	if len(got) != 1 || got[0].Tipo != dominio.IncRechazado || got[0].CUIT != fiscaltest.CuitB || got[0].Ref.CobroRecibidoID != cobro || got[0].Monto != 200_000 {
		t.Fatalf("inconsistencias de la NC = %+v; quiero una rechazada de B por 200000 del cobro %d", got, cobro)
	}
}
