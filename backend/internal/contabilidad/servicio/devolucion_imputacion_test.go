// RF-33 RF-38 RN-01 RN-04 RF-86 CP-11 CP-47 @PC-3 (T-PC3-07, enmienda V1, ADR 0040 punto 7): la devolución de fiado
// imputa su AJUSTE negativo al CARGO de su propia venta (en la misma transacción, facturable = 0), por
// min(tramo, monto del cargo − lo ya imputado). Si ese mínimo es 0 no se inserta imputación (el CHECK > 0 de 0020
// abortaría la devolución) y el ajuste sigue por FIFO como hoy. Importes en centavos ($10.000 = 1.000.000).
package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
)

// cargoDeVenta inserta una venta fiada Confirmada y su CARGO (con venta_id) del cliente; devuelve (venta, cargo).
func (e *ccDigital) cargoDeVenta(monto int64, facturado bool, d time.Duration) (venta, cargo int64) {
	e.t.Helper()
	var turno int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT id FROM caja_turno WHERE estado = 'ABIERTO'`).Scan(&turno); err != nil {
		e.t.Fatal(err)
	}
	venta = e.venta(turno, monto, "Confirmada")
	e.item(venta, false)
	e.pago(venta, turno, "FIADO", monto, 0)
	fact := 0
	if facturado {
		fact = 1
	}
	f := db.Fecha(apertura.Add(d))
	cargo = e.exec(`INSERT INTO movimiento_cc (cliente_id, venta_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		VALUES (?, ?, ?, ?, 'CARGO', ?, ?, ?, ?)`, e.cliente, venta, turno, e.dueno, monto, fact, f, f)
	return venta, cargo
}

// devolverFiado corre el tramo FIADO de una devolución de la venta (lo que hace pos en su transacción).
func (e *ccDigital) devolverFiado(venta, monto int64) {
	e.t.Helper()
	cli := e.cliente
	err := e.base.EnTransaccion(conCaja(e.t), func(tx db.Ejecutor) error {
		return e.svc.RegistrarDevolucionEnTx(conCaja(e.t), tx, dominio.PedidoDevolucionTx{
			DevolucionID: 1, VentaID: &venta, UsuarioID: e.dueno, ClienteID: &cli, Motivo: "Devolución",
			Tramos: []dominio.TramoDevolucion{{Medio: "FIADO", MontoCentavos: dineroDe(monto)}},
		})
	})
	if err != nil {
		e.t.Fatalf("devolución de fiado por %d: %v", monto, err)
	}
}

// ajuste devuelve el id del último AJUSTE del cliente.
func (e *ccDigital) ajuste() int64 {
	e.t.Helper()
	var id int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		`SELECT id FROM movimiento_cc WHERE cliente_id = ? AND tipo = 'AJUSTE' ORDER BY id DESC LIMIT 1`, e.cliente).Scan(&id); err != nil {
		e.t.Fatalf("no hay AJUSTE: %v", err)
	}
	return id
}

// sinImputarDe es lo que le queda por imputar a un abono (−monto − Σ imputado).
func (e *ccDigital) sinImputarDe(abono int64) int {
	e.t.Helper()
	var n int
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT -m.monto_centavos - COALESCE((SELECT SUM(monto_centavos) FROM imputacion_cc
		WHERE abono_movimiento_id = m.id), 0) FROM movimiento_cc m WHERE m.id = ?`, abono).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

// V1: el AJUSTE de la devolución se imputa a su propio cargo, no facturable, por el monto devuelto.
func TestDevolucionFiadoImputaAjusteASuCargo(t *testing.T) {
	for _, c := range []struct {
		nombre     string
		facturado  bool
		devolucion int64
	}{
		{"cargo sin facturar, devuelve $3.000 de $10.000", false, 300_000},
		{"cargo ya facturado por Alt+W, devuelve $3.000 de $10.000", true, 300_000},
		{"devolución total del cargo", false, 1_000_000},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoCCDigital(t)
			_, otro := e.cargoDeVenta(500_000, false, time.Minute) // más viejo: el FIFO lo elegiría primero
			venta, cargo := e.cargoDeVenta(1_000_000, c.facturado, 2*time.Minute)
			e.devolverFiado(venta, c.devolucion)
			aj := e.ajuste()
			exigirImputaciones(t, e.imputaciones(), []imput{{aj, cargo, c.devolucion, false}})
			if e.contar(`SELECT count(*) FROM imputacion_cc WHERE cargo_movimiento_id = ?`, otro) != 0 {
				t.Error("el ajuste se imputó al cargo más viejo y no al de su venta")
			}
			if e.contar(`SELECT count(*) FROM imputacion_cc WHERE facturable = 1`) != 0 {
				t.Error("una imputación de devolución quedó como facturable")
			}
			if got := e.sinImputarDe(aj); got != 0 {
				t.Errorf("remanente del ajuste = %d; quiero 0", got)
			}
			if e.facturado(cargo) != c.facturado {
				t.Errorf("la devolución cambió facturado del cargo a %v", e.facturado(cargo))
			}
			if len(e.eventos()) != 0 {
				t.Errorf("la devolución publicó facturación de cuenta: %v", e.eventos())
			}
		})
	}
}

// V1: cargo de $10.000 con $8.000 ya pagados; devolver $5.000 imputa solo los $2.000 que le quedan al cargo y
// deja $3.000 como remanente del ajuste (sigue por FIFO como crédito).
func TestDevolucionFiadoCargoPagadoEnParteDejaResto(t *testing.T) {
	e := nuevoCCDigital(t)
	venta, cargo := e.cargoDeVenta(1_000_000, false, time.Minute)
	pago := e.exec(`INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		VALUES (?, (SELECT id FROM caja_turno WHERE estado = 'ABIERTO'), ?, 'PAGO', -800000, 0, ?, ?)`,
		e.cliente, e.dueno, db.Fecha(apertura), db.Fecha(apertura))
	e.exec(`INSERT INTO imputacion_cc (abono_movimiento_id, cargo_movimiento_id, monto_centavos, facturable, created_at) VALUES (?, ?, 800000, 0, ?)`,
		pago, cargo, db.Fecha(apertura))
	e.devolverFiado(venta, 500_000)
	aj := e.ajuste()
	exigirImputaciones(t, e.imputaciones(), []imput{{pago, cargo, 800_000, false}, {aj, cargo, 200_000, false}})
	if got := e.sinImputarDe(aj); got != 300_000 {
		t.Errorf("remanente del ajuste = %d; quiero 300000", got)
	}
}

// V1: cargo pagado entero; no se inserta imputación (CHECK monto > 0 de 0020) y la devolución igual se registra.
func TestDevolucionFiadoCargoPagadoEnteroNoImputa(t *testing.T) {
	e := nuevoCCDigital(t)
	venta, cargo := e.cargoDeVenta(1_000_000, false, time.Minute)
	pago := e.exec(`INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		VALUES (?, (SELECT id FROM caja_turno WHERE estado = 'ABIERTO'), ?, 'PAGO', -1000000, 0, ?, ?)`,
		e.cliente, e.dueno, db.Fecha(apertura), db.Fecha(apertura))
	e.exec(`INSERT INTO imputacion_cc (abono_movimiento_id, cargo_movimiento_id, monto_centavos, facturable, created_at) VALUES (?, ?, 1000000, 0, ?)`,
		pago, cargo, db.Fecha(apertura))
	e.devolverFiado(venta, 400_000)
	exigirImputaciones(t, e.imputaciones(), []imput{{pago, cargo, 1_000_000, false}})
	if got := e.sinImputarDe(e.ajuste()); got != 400_000 {
		t.Errorf("remanente del ajuste = %d; quiero 400000 (sigue por FIFO)", got)
	}
}

// V1, escenario A del plan: cargo A (viejo, $10.000) y cargo B (venta fiada con C, $10.000). Se devuelve B entero.
// El AJUSTE queda en B; el Alt+W QR de $10.000 que sigue factura A: facturable $10.000 sobre A (no sobre B, ya devuelto).
func TestAltWTrasDevolucionFiadoConCFacturaElOtroCargo(t *testing.T) {
	e := nuevoCCDigital(t)
	_, cargoA := e.cargoDeVenta(1_000_000, false, time.Minute)
	ventaB, cargoB := e.cargoDeVenta(1_000_000, false, 2*time.Minute)
	e.devolverFiado(ventaB, 1_000_000)
	aj := e.ajuste()
	exigirImputaciones(t, e.imputaciones(), []imput{{aj, cargoB, 1_000_000, false}})

	e.conTope(0)
	ap, err := e.svc.AptitudCobroCC(conCaja(t), e.cliente, "QR", dineroDe(1_000_000))
	if err != nil {
		t.Fatalf("AptitudCobroCC: %v", err)
	}
	if ap.FacturableCentavos != 1_000_000 {
		t.Errorf("facturable previo = %d; quiero 1000000", ap.FacturableCentavos)
	}
	res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qr(1_000_000))
	if err != nil {
		t.Fatalf("CobrarCuentaCorriente: %v", err)
	}
	exigirImputaciones(t, e.imputaciones(), []imput{
		{aj, cargoB, 1_000_000, false},
		{res.Movimiento.ID, cargoA, 1_000_000, true},
	})
	if !e.facturado(cargoA) || e.facturado(cargoB) {
		t.Errorf("facturado A=%v B=%v; quiero A facturado y B no", e.facturado(cargoA), e.facturado(cargoB))
	}
	if ev := e.eventos(); len(ev) != 1 || ev[0] != res.Pago.ID {
		t.Errorf("CobroCCFacturacionPedida = %v; quiero [%d]", ev, res.Pago.ID)
	}
}
