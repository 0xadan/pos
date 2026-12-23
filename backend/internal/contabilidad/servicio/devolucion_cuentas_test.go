package servicio_test

import (
	"fmt"
	"testing"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
)

// RF-33, RF-24 (auditoría 2026-12-22, M4): si una venta se cobró con el mismo medio en dos cuentas, cada cuenta recibe
// solo su parte de la devolución. Antes todo salía de la última y los informes por cuenta y por CUIT quedaban mal.
func TestDevolucion_MismoMedioEnDosCuentas(t *testing.T) {
	t.Run("factura del pago", func(t *testing.T) { probarDosCuentas(t, false) })
	t.Run("factura del cobro recibido (RN-23.3)", func(t *testing.T) { probarDosCuentas(t, true) })
}

func probarDosCuentas(t *testing.T, porCobro bool) {
	e := nuevoCCDigital(t)
	f := db.Fecha(apertura)
	cuentaA := e.cuenta
	cuentaB := e.exec(`INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_transferencia, admite_qr, admite_tarjeta, created_at, updated_at)
		VALUES (?, 'MANUAL', 'Caja C', 1, 1, 1, ?, ?)`, cuitContB, f, f)
	var turno int64
	if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT id FROM caja_turno WHERE estado = 'ABIERTO'`).Scan(&turno); err != nil {
		t.Fatal(err)
	}
	venta := e.venta(turno, 100_000, "Confirmada")
	e.item(venta, false)
	pagoQR := func(cuenta, monto int64) int64 {
		return e.exec(`INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, vuelto_centavos, estado, aprobado_manual, created_at)
			VALUES (?, ?, ?, 'QR', ?, 0, 'APROBADO', 1, ?)`, venta, turno, cuenta, monto, f)
	}
	pagoQR(cuentaA, 60_000)
	pagoB := pagoQR(cuentaB, 40_000)
	var ventaF, pagoF, cobroF any = venta, pagoB, nil
	if porCobro {
		ventaF, pagoF, cobroF = nil, nil, e.exec(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, pago_id, created_at)
			VALUES (?, 'mp:1', 40000, ?, 'TRANSFERENCIA_CVU', 'AFacturar', ?, ?)`, cuentaB, f, pagoB, f)
	}
	factura := e.exec(`INSERT INTO comprobante_fiscal (venta_id, pago_id, cobro_recibido_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
		condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
		VALUES (?, ?, ?, ?, 1, 11, 99, '0', 5, 40000, 'PendienteCAE', 0, ?, ?)`, ventaF, pagoF, cobroF, cuitContB, f, f)

	devolver := func(tr dominio.TramoDevolucion) {
		t.Helper()
		dev := e.exec(`INSERT INTO devolucion (venta_id, tipo, usuario_id, motivo, total, monto_centavos, fecha_hora, created_at)
			VALUES (?, 'VENTA', ?, 'x', 0, ?, ?, ?)`, venta, e.dueno, int64(tr.MontoCentavos), f, f)
		if err := e.base.EnTransaccion(conCaja(t), func(tx db.Ejecutor) error {
			return e.svc.RegistrarDevolucionEnTx(conCaja(t), tx, dominio.PedidoDevolucionTx{DevolucionID: dev, VentaID: &venta,
				UsuarioID: e.dueno, Motivo: "x", Tramos: []dominio.TramoDevolucion{tr}})
		}); err != nil {
			t.Fatal(err)
		}
	}
	quiero := func(que string, a, b int) {
		t.Helper()
		neto := func(cuenta int64) int {
			return e.contar(`SELECT COALESCE(SUM(monto_centavos), 0) FROM pago WHERE cuenta_cobro_id = ?`, cuenta)
		}
		if got := fmt.Sprint(neto(cuentaA), neto(cuentaB)); got != fmt.Sprint(a, b) {
			t.Fatalf("%s: neto por cuenta = %s; quiero %d %d", que, got, a, b)
		}
	}
	devolver(dominio.TramoDevolucion{Medio: "QR", MontoCentavos: 10_000, ComprobanteID: factura})
	quiero("la factura elegida es de la cuenta B", 60_000, 30_000)
	devolver(dominio.TramoDevolucion{Medio: "QR", MontoCentavos: 20_000, SinNotaCredito: true})
	quiero("sin nota de crédito: el pago sin factura, cuenta A", 40_000, 30_000)
	devolver(dominio.TramoDevolucion{Medio: "QR", MontoCentavos: 70_000})
	quiero("el resto, entre las dos", 0, 0)
}
