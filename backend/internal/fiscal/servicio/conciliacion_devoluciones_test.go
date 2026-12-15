// RF-89 RN-04 RN-16 @PC-5 (CIERRE-PC-5, H15): la devolución sin NC se juzga por cada pago digital devuelto, contra la
// factura de su propio pago y con el CUIT de esa factura, no por venta (ADR 0044 #8, ADR 0056 #5).
package servicio_test

import (
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// facturaDePago crea la Factura C del pago (CUIT y monto dados) y la lleva a FacturadaCAE, o a Descartado si descartada.
func (e *entornoConc) facturaDePago(venta, pago int64, cuit string, monto int64, descartada bool) int64 {
	e.T.Helper()
	f := db.Fecha(e.Reloj.Ahora())
	e.SQL(`INSERT INTO comprobante_fiscal (venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at) VALUES (?, ?, ?, 2, 11, 99, '0', 5, ?, 'PendienteCAE', 0, ?, ?)`,
		venta, pago, cuit, monto, f, f)
	var id int64
	e.Base.Lector().QueryRowContext(e.T.Context(), `SELECT max(id) FROM comprobante_fiscal`).Scan(&id)
	if descartada {
		e.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, id)
		e.SQL(`UPDATE comprobante_fiscal SET estado = 'Descartado' WHERE id = ?`, id)
		return id
	}
	e.emitir(id, e.Reloj.Ahora().UTC().Format("2006-01-02"))
	return id
}

// devolver registra una devolución parcial de la venta con un pago negativo del medio (de la cuenta del CUIT) y, si
// ncContra no es 0, la NC contra esa factura con su vínculo en devolucion_nc. Devuelve el id de la devolución.
func (e *entornoConc) devolver(venta int64, medio, cuit string, monto, ncContra int64) int64 {
	e.T.Helper()
	f := db.Fecha(e.Reloj.Ahora())
	e.SQL(`INSERT INTO devolucion (venta_id, tipo, usuario_id, motivo, total, monto_centavos, fecha_hora, created_at)
		VALUES (?, 'VENTA', ?, 'Devuelve una parte', 0, ?, ?, ?)`, venta, e.Dueno, monto, f, f)
	var dev int64
	e.Base.Lector().QueryRowContext(e.T.Context(), `SELECT max(id) FROM devolucion`).Scan(&dev)
	e.SQL(`INSERT INTO pago (devolucion_id, turno_id, cuenta_cobro_id, medio, monto_centavos, created_at)
		VALUES (?, (SELECT id FROM caja_turno LIMIT 1), (SELECT id FROM cuenta_cobro WHERE cuit = ? ORDER BY id LIMIT 1), ?, ?, ?)`,
		dev, cuit, medio, -monto, f)
	if ncContra != 0 {
		nc := e.NuevaNC(ncContra, dinero.Centavos(monto))
		e.SQL(`INSERT INTO devolucion_nc (devolucion_id, comprobante_id, nota_credito_id, monto_centavos, created_at) VALUES (?, ?, ?, ?, ?)`,
			dev, ncContra, nc, monto, f)
	}
	return dev
}

func sinNC(incs []dominio.Inconsistencia) []dominio.Inconsistencia {
	var out []dominio.Inconsistencia
	for _, i := range incs {
		if i.Tipo == dominio.IncDevolucionSinNC {
			out = append(out, i)
		}
	}
	return out
}

func TestConciliacion_H15_DevolucionSeJuzgaPorPago(t *testing.T) {
	casos := []struct {
		nombre       string
		qrDescartada bool
		ncContra     string // "": sin NC; "qr": NC contra la factura del QR; "transferencia": NC contra la otra factura
		medio        string // medio devuelto
		quiero       string // CUIT esperado de la inconsistencia; "" = ninguna
	}{
		// Se devuelve el QR (CUIT B) sin NC: la inconsistencia es de B, no de A (min de los CUIT de la venta).
		{"qr devuelto sin NC sale bajo su CUIT", false, "", "QR", fiscaltest.CuitB},
		// El QR tenía la factura descartada: no hay nada que anular, no es una inconsistencia.
		{"qr con factura descartada no pide NC", true, "", "QR", ""},
		// La NC del QR va contra su propia factura: todo en orden.
		{"qr devuelto con su NC", false, "qr", "QR", ""},
		// La NC apunta a la factura de la transferencia: el QR devuelto sigue sin la suya.
		{"NC contra otra factura no cubre el QR", false, "transferencia", "QR", fiscaltest.CuitB},
		// Se devuelve la transferencia (CUIT A) sin NC.
		{"transferencia devuelta sin NC sale bajo A", false, "", "TRANSFERENCIA", fiscaltest.CuitA},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoConc(t)
			v := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 300_000, Cuit: fiscaltest.CuitA},
				fiscaltest.PagoFx{Medio: "QR", Monto: 200_000, Cuit: fiscaltest.CuitB})
			fT := e.facturaDePago(v.ID, v.Pagos[0], fiscaltest.CuitA, 300_000, false)
			fQ := e.facturaDePago(v.ID, v.Pagos[1], fiscaltest.CuitB, 200_000, c.qrDescartada)
			cuit, monto := fiscaltest.CuitB, int64(200_000)
			if c.medio == "TRANSFERENCIA" {
				cuit, monto = fiscaltest.CuitA, 100_000
			}
			var contra int64
			switch c.ncContra {
			case "qr":
				contra = fQ
			case "transferencia":
				contra = fT
			}
			dev := e.devolver(v.ID, c.medio, cuit, monto, contra)

			got := sinNC(e.conciliar("2026-12", "").Inconsistencias)
			if c.quiero == "" {
				if len(got) != 0 {
					t.Fatalf("devolucion_sin_nc = %+v; quiero ninguna", got)
				}
				return
			}
			if len(got) != 1 || got[0].CUIT != c.quiero || got[0].Monto != dinero.Centavos(monto) || got[0].Ref.DevolucionID != dev {
				t.Fatalf("devolucion_sin_nc = %+v; quiero una de %s por %d (devolución %d)", got, c.quiero, monto, dev)
			}
			// Con el filtro del CUIT que cobró sale; con el del otro, no.
			otro := fiscaltest.CuitA
			if c.quiero == fiscaltest.CuitA {
				otro = fiscaltest.CuitB
			}
			if n := len(sinNC(e.conciliar("2026-12", c.quiero).Inconsistencias)); n != 1 {
				t.Errorf("filtrando por %s: %d devoluciones sin NC; quiero 1", c.quiero, n)
			}
			if n := len(sinNC(e.conciliar("2026-12", otro).Inconsistencias)); n != 0 {
				t.Errorf("filtrando por %s: %d devoluciones sin NC; quiero 0", otro, n)
			}
		})
	}
}

// Una devolución con dos tramos (transferencia de A y QR de B, ninguno con NC) da dos inconsistencias, cada una bajo su
// CUIT, y la devolución aparece en la lista filtrada por cualquiera de los dos.
func TestConciliacion_H15_DevolucionConDosTramos(t *testing.T) {
	e := nuevoEntornoConc(t)
	v := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 300_000, Cuit: fiscaltest.CuitA},
		fiscaltest.PagoFx{Medio: "QR", Monto: 200_000, Cuit: fiscaltest.CuitB})
	e.facturaDePago(v.ID, v.Pagos[0], fiscaltest.CuitA, 300_000, false)
	e.facturaDePago(v.ID, v.Pagos[1], fiscaltest.CuitB, 200_000, false)
	dev := e.devolver(v.ID, "TRANSFERENCIA", fiscaltest.CuitA, 100_000, 0)
	f := db.Fecha(e.Reloj.Ahora())
	e.SQL(`INSERT INTO pago (devolucion_id, turno_id, cuenta_cobro_id, medio, monto_centavos, created_at)
		VALUES (?, (SELECT id FROM caja_turno LIMIT 1), (SELECT id FROM cuenta_cobro WHERE cuit = ? ORDER BY id LIMIT 1), 'QR', -150000, ?)`,
		dev, fiscaltest.CuitB, f)

	got := sinNC(e.conciliar("2026-12", "").Inconsistencias)
	if len(got) != 2 || got[0].CUIT != fiscaltest.CuitA || got[0].Monto != 100_000 || got[1].CUIT != fiscaltest.CuitB || got[1].Monto != 150_000 {
		t.Fatalf("devolucion_sin_nc = %+v; quiero A por 100000 y B por 150000", got)
	}
	for _, cuit := range []string{fiscaltest.CuitA, fiscaltest.CuitB} {
		c := e.conciliar("2026-12", cuit)
		if n := len(sinNC(c.Inconsistencias)); n != 1 {
			t.Errorf("filtrando por %s: %d devoluciones sin NC; quiero 1", cuit, n)
		}
		if len(c.Devoluciones) != 1 || c.Devoluciones[0].ID != dev {
			t.Errorf("filtrando por %s: devoluciones = %+v; quiero la %d", cuit, c.Devoluciones, dev)
		}
	}
}

// Dos QR de B en la venta, uno facturado ($2.000) y otro sin factura ($1.000): devolver hasta lo no facturado sin NC es
// legítimo (`sin_nota_credito`, ADR 0044 #8); devolver más, no.
func TestConciliacion_H15_MedioConUnPagoSinFactura(t *testing.T) {
	for _, c := range []struct {
		devuelto int64
		reporta  bool
	}{{100_000, false}, {100_001, true}, {150_000, true}} {
		e := nuevoEntornoConc(t)
		v := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 200_000, Cuit: fiscaltest.CuitB},
			fiscaltest.PagoFx{Medio: "QR", Monto: 100_000, Cuit: fiscaltest.CuitB})
		e.facturaDePago(v.ID, v.Pagos[0], fiscaltest.CuitB, 200_000, false)
		e.devolver(v.ID, "QR", fiscaltest.CuitB, c.devuelto, 0)
		got := sinNC(e.conciliar("2026-12", "").Inconsistencias)
		if !c.reporta && len(got) != 0 {
			t.Errorf("devuelto %d: devolucion_sin_nc = %+v; quiero ninguna", c.devuelto, got)
		}
		if c.reporta && (len(got) != 1 || got[0].CUIT != fiscaltest.CuitB || got[0].Monto != dinero.Centavos(c.devuelto)) {
			t.Errorf("devuelto %d: devolucion_sin_nc = %+v; quiero una de B", c.devuelto, got)
		}
	}
}

// El pago QR se facturó por su cobro recibido vinculado (la factura lleva cobro_recibido_id, no pago_id): devolverlo sin
// NC es una inconsistencia de su CUIT, y con la NC contra esa factura deja de serlo.
func TestConciliacion_H15_FacturaDelCobroRecibidoVinculado(t *testing.T) {
	for _, conNC := range []bool{false, true} {
		e := nuevoEntornoConc(t)
		v := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 200_000, Cuit: fiscaltest.CuitB})
		e.CobroRecibidoFacturado(v.Pagos[0], fiscaltest.CuitB)
		var fc int64
		e.Base.Lector().QueryRowContext(t.Context(), `SELECT max(id) FROM comprobante_fiscal`).Scan(&fc)
		e.emitir(fc, e.Reloj.Ahora().UTC().Format("2006-01-02"))
		contra := int64(0)
		if conNC {
			contra = fc
		}
		e.devolver(v.ID, "QR", fiscaltest.CuitB, 200_000, contra)
		got := sinNC(e.conciliar("2026-12", "").Inconsistencias)
		if conNC && len(got) != 0 {
			t.Errorf("con NC: devolucion_sin_nc = %+v; quiero ninguna", got)
		}
		if !conNC && (len(got) != 1 || got[0].CUIT != fiscaltest.CuitB || got[0].Monto != 200_000) {
			t.Errorf("sin NC: devolucion_sin_nc = %+v; quiero una de B por 200000", got)
		}
	}
}
