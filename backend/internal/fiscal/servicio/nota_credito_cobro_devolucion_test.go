// RF-38 RF-81 RN-23.3 ADR 0044 ADR 0048 @PC-3 (T-PC3-11, revisión ronda 1, P1): una venta cuyo pago se vinculó a un cobro ya
// facturado (AFacturar) se devuelve con la NC de la factura del cobro (cobro_recibido_id, sin venta), no sin NC.
package servicio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	sdin "pos/backend/internal/shared/dinero"
)

func TestDevolucionConCobroFacturadoVinculadoEmiteNC(t *testing.T) {
	f := nuevoFzn(t)
	cobro, fac := f.facturado()
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: montoCobroFx, Cuit: cuitB})
	f.SQL(`UPDATE cobro_recibido SET pago_id = ? WHERE id = ?`, v.Pagos[0], cobro)

	var usuario int64
	if err := f.Base.Lector().QueryRowContext(f.T.Context(), `SELECT id FROM usuario LIMIT 1`).Scan(&usuario); err != nil {
		t.Fatal(err)
	}
	ahora := db.Fecha(f.Reloj.Ahora())
	f.SQL(`INSERT INTO devolucion (venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at)
		VALUES (?, 'VENTA', ?, ?, 'Producto vencido', 1, ?, ?, ?)`, v.ID, usuario, usuario, montoCobroFx, ahora, ahora)
	var dev int64
	if err := f.Base.Lector().QueryRowContext(f.T.Context(), `SELECT max(id) FROM devolucion`).Scan(&dev); err != nil {
		t.Fatal(err)
	}

	var res servicio.ResultadoNC
	err := f.Base.EnTransaccion(f.Ctx, func(tx db.Ejecutor) error {
		var err error
		res, err = f.Svc.ReservarNCEnTx(f.Ctx, tx, dev, servicio.PedidoNC{VentaID: v.ID, Total: true,
			Disponible: map[string]sdin.Centavos{"TRANSFERENCIA": montoCobroFx}})
		return err
	})
	if err != nil {
		t.Fatalf("ReservarNCEnTx = %v", err)
	}
	if len(res.Notas) != 1 || res.Notas[0].ComprobanteID != fac || res.Notas[0].MontoCentavos != montoCobroFx {
		t.Fatalf("notas = %+v; quiero una NC por %d de la factura %d del cobro", res.Notas, montoCobroFx, fac)
	}
	if n := f.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 13 AND cbte_asociado_id = ? AND cobro_recibido_id = ? AND venta_id IS NULL`, fac, cobro); n != 1 {
		t.Errorf("NC con cobro_recibido_id = %d; quiero 1 (ADR 0044: mismo CUIT, PV y receptor)", n)
	}
	// Tope Σ NC ≤ monto: la pantalla del cobro ya no ofrece saldo.
	if _, err := f.nc(cobro, 100, "1234"); err == nil {
		t.Error("NC de pantalla sobre una factura ya anulada debía fallar")
	}
}

// RN-23.3 ADR 0044 ADR 0048 (T2): la NC de otro tipo de estado del cobro vinculado traba la devolución de la venta.
func TestDevolucionConNCDelCobroVinculadoBloqueada(t *testing.T) {
	casos := []struct {
		estado string
		quiero error
	}{
		{"PendienteCAE", servicio.ErrNCPendiente},
		{"RechazadaARCA", servicio.ErrComprobanteRechazado},
	}
	for _, c := range casos {
		t.Run(c.estado, func(t *testing.T) {
			f := nuevoFzn(t)
			cobro, fac := f.facturado()
			v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: montoCobroFx, Cuit: cuitB})
			f.SQL(`UPDATE cobro_recibido SET pago_id = ? WHERE id = ?`, v.Pagos[0], cobro)
			nc := f.NuevaNC(fac, 500_000)
			f.SQL(`UPDATE comprobante_fiscal SET estado = ? WHERE id = ?`, c.estado, nc)
			var usuario int64
			if err := f.Base.Lector().QueryRowContext(f.T.Context(), `SELECT id FROM usuario LIMIT 1`).Scan(&usuario); err != nil {
				t.Fatal(err)
			}
			ahora := db.Fecha(f.Reloj.Ahora())
			f.SQL(`INSERT INTO devolucion (venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at)
				VALUES (?, 'VENTA', ?, ?, 'Producto vencido', 1, ?, ?, ?)`, v.ID, usuario, usuario, montoCobroFx, ahora, ahora)
			var dev int64
			if err := f.Base.Lector().QueryRowContext(f.T.Context(), `SELECT max(id) FROM devolucion`).Scan(&dev); err != nil {
				t.Fatal(err)
			}
			err := f.Base.EnTransaccion(f.Ctx, func(tx db.Ejecutor) error {
				_, err := f.Svc.ReservarNCEnTx(f.Ctx, tx, dev, servicio.PedidoNC{VentaID: v.ID, Total: true,
					Disponible: map[string]sdin.Centavos{"TRANSFERENCIA": montoCobroFx}})
				return err
			})
			if !errors.Is(err, c.quiero) {
				t.Errorf("ReservarNCEnTx = %v; quiero %v", err, c.quiero)
			}
		})
	}
}
