// RF-89 (T-NUE-09): la conciliación desglosada por medio de cobro.
package servicio_test

import (
	"reflect"
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
)

// RF-89: cobrado y facturado por medio, con el filtro de CUIT; suman lo mismo que los totales por CUIT.
func TestConciliacion_PorMedio_RF89(t *testing.T) {
	e := nuevoEntornoConc(t)
	hace3 := "2026-12-08T15:00:00.000Z"
	e.semilla(fiscaltest.CuitA, 100_000, 100_000, hace3, "CAE", "2026-12-08")
	e.semilla(fiscaltest.CuitA, 40_000, 0, hace3, "", "") // cobrado sin factura
	e.semilla(fiscaltest.CuitB, 7_000, 7_000, hace3, "CAE", "2026-12-08")
	// Cobros recibidos sin venta: un envío cuenta como transferencia; otro ingreso, aparte.
	f := e.Reloj.Ahora().UTC().Format(iso)
	var cuenta int64
	e.Base.Lector().QueryRowContext(t.Context(), `SELECT id FROM cuenta_cobro WHERE cuit = ?`, fiscaltest.CuitA).Scan(&cuenta)
	for _, c := range []struct {
		id    string
		monto int
		tipo  string
	}{{"mp:1", 500, "ENVIO_MP"}, {"mp:2", 900, "OTRO_INGRESO"}} {
		e.SQL(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
			VALUES (?, ?, ?, ?, ?, 'ARevisar', ?)`, cuenta, c.id, c.monto, f, c.tipo, f)
	}

	quiero := func(cuit string, m []dominio.TotalMedio) {
		t.Helper()
		c := e.conciliar("2026-12", cuit)
		if !reflect.DeepEqual(c.Medios, m) {
			t.Errorf("medios(%q) = %+v; quiero %+v", cuit, c.Medios, m)
		}
		var porMedio, porCuit int64
		for _, x := range c.Medios {
			porMedio += int64(x.Cobrado)
		}
		for _, x := range c.Cuits {
			porCuit += int64(x.CobradoDigital)
		}
		if porMedio != porCuit {
			t.Errorf("medios suman %d y los CUIT %d", porMedio, porCuit)
		}
	}
	vacio := func(medio string) dominio.TotalMedio { return dominio.TotalMedio{Medio: medio} }
	quiero("", []dominio.TotalMedio{
		{Medio: "TRANSFERENCIA", Cobros: 4, Cobrado: 147_500, Facturado: 107_000},
		vacio("QR"), vacio("TARJETA_POINT"), vacio("TARJETA_MANUAL"),
		{Medio: "OTRO", Cobros: 1, Cobrado: 900},
	})
	quiero(fiscaltest.CuitB, []dominio.TotalMedio{
		{Medio: "TRANSFERENCIA", Cobros: 1, Cobrado: 7_000, Facturado: 7_000},
		vacio("QR"), vacio("TARJETA_POINT"), vacio("TARJETA_MANUAL"),
	})
}

// RF-89: la tarjeta se separa entre Point y a mano (también lo devuelto) y la NC resta del medio de su factura.
func TestConciliacion_PorMedio_TarjetaYNotaDeCredito_RF89(t *testing.T) {
	e := nuevoEntornoConc(t)
	hace3 := "2026-12-08T15:00:00.000Z"
	var cuenta int64
	e.Base.Lector().QueryRowContext(t.Context(), `SELECT id FROM cuenta_cobro WHERE cuit = ?`, fiscaltest.CuitA).Scan(&cuenta)
	// Venta facturada que después se anula con NC: queda en 0 facturado y 0 cobrado.
	venta, _, fact := e.semilla(fiscaltest.CuitA, 60_000, 60_000, hace3, "CAE", "2026-12-08")
	creado := e.Reloj.Ahora().UTC().Format(iso)
	e.SQL(`INSERT INTO comprobante_fiscal (venta_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, cbte_asociado_id, created_at, updated_at) VALUES (?, ?, 2, 13, 99, '0', 5, 20000, 'PendienteCAE', 0, ?, ?, ?)`,
		venta, fiscaltest.CuitA, fact, creado, creado)
	var nc int64
	e.Base.Lector().QueryRowContext(t.Context(), `SELECT max(id) FROM comprobante_fiscal`).Scan(&nc)
	e.emitir(nc, "2026-12-09")

	// La misma venta, con un cobro por Point y otro a mano.
	e.SQL(`INSERT INTO intento_cobro (venta_id, numero, medio, cuenta_cobro_id, monto_centavos, idempotency_key, external_reference,
		estado, vence_en, imprimir, created_at) VALUES (?, 1, 'POINT', ?, 3000, 'k-1', 'ref-1', 'Aprobado', ?, 0, ?)`, venta, cuenta, hace3, hace3)
	e.SQL(`INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, intento_cobro_id, created_at)
		VALUES (?, (SELECT id FROM caja_turno LIMIT 1), ?, 'TARJETA', 3000, (SELECT max(id) FROM intento_cobro), ?)`, venta, cuenta, hace3)
	e.SQL(`INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, created_at)
		VALUES (?, (SELECT id FROM caja_turno LIMIT 1), ?, 'TARJETA', 800, ?)`, venta, cuenta, hace3)
	// Devolución de parte del cobro con tarjeta: resta de Point.
	e.SQL(`INSERT INTO devolucion (venta_id, tipo, usuario_id, motivo, total, monto_centavos, fecha_hora, created_at)
		VALUES (?, 'VENTA', ?, 'Devuelve', 0, 1000, ?, ?)`, venta, e.Dueno, creado, creado)
	e.SQL(`INSERT INTO pago (devolucion_id, turno_id, cuenta_cobro_id, medio, monto_centavos, created_at)
		VALUES ((SELECT max(id) FROM devolucion), (SELECT id FROM caja_turno LIMIT 1), ?, 'TARJETA', -1000, ?)`, cuenta, creado)

	quiero := []dominio.TotalMedio{
		{Medio: "TRANSFERENCIA", Cobros: 1, Cobrado: 60_000, Facturado: 40_000},
		{Medio: "QR"},
		{Medio: "TARJETA_POINT", Cobros: 1, Cobrado: 2_000},
		{Medio: "TARJETA_MANUAL", Cobros: 1, Cobrado: 800},
	}
	if c := e.conciliar("2026-12", ""); !reflect.DeepEqual(c.Medios, quiero) {
		t.Errorf("medios = %+v; quiero %+v", c.Medios, quiero)
	}
}
