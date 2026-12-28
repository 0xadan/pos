// RN-23.3 RN-04 @PC-3 (auditoría 2026-12-22, C1): Alt+W por transferencia liga su PAGO con el cobro recibido de Mercado Pago en
// la misma transacción y antes de pedir la factura, para que la misma plata no salga con dos Facturas C.
package servicio_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
)

func TestCobroCC_VinculaElCobroRecibidoAntesDePedirLaFactura(t *testing.T) {
	e := nuevoCCDigital(t, 500_000)
	var vistos []int64
	eventosAlVincular := -1
	e.svc.ConVinculoCobros(func(ctx context.Context, tx db.Ejecutor, pagoID int64) error {
		vistos = append(vistos, pagoID)
		return tx.QueryRowContext(ctx, `SELECT count(*) FROM outbox WHERE evento = 'CobroCCFacturacionPedida'`).Scan(&eventosAlVincular)
	})
	res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente,
		dominio.PedidoCobroCC{MontoCentavos: 200_000, Medio: "TRANSFERENCIA", CuentaCobroID: ptr(e.cuenta)})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(vistos, []int64{res.Pago.ID}) || eventosAlVincular != 0 {
		t.Errorf("vínculos = %v con %d eventos; quiero [%d] con 0", vistos, eventosAlVincular, res.Pago.ID)
	}
	if ev := e.eventos(); !slices.Equal(ev, []int64{res.Pago.ID}) {
		t.Errorf("eventos = %v; quiero uno", ev)
	}
	// El QR a mano también se busca: puede ser un cobro recibido que ya se facturó (ADR 0114).
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qr(100_000)); err != nil {
		t.Fatal(err)
	}
	if len(vistos) != 2 {
		t.Errorf("un cobro con QR a mano tiene que buscar el cobro ya facturado: %v", vistos)
	}
}

// Un vínculo que falla no traba el cobro de la deuda: se deshace solo lo suyo y queda auditado.
func TestCobroCC_VinculoFallidoNoTrabaElCobro(t *testing.T) {
	e := nuevoCCDigital(t, 500_000)
	e.svc.ConVinculoCobros(func(ctx context.Context, tx db.Ejecutor, pagoID int64) error {
		if _, err := tx.ExecContext(ctx, `UPDATE pago SET id_externo = 'mp:1' WHERE id = ?`, pagoID); err != nil {
			return err
		}
		return errors.New("falla de prueba")
	})
	res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente,
		dominio.PedidoCobroCC{MontoCentavos: 200_000, Medio: "TRANSFERENCIA", CuentaCobroID: ptr(e.cuenta)})
	if err != nil {
		t.Fatalf("el cobro se cayó: %v", err)
	}
	if n := e.contar(`SELECT count(*) FROM pago WHERE id = ? AND id_externo IS NULL`, res.Pago.ID); n != 1 {
		t.Error("quedó el vínculo a medias")
	}
	if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'VINCULO_COBRO_FALLIDO' AND entidad = 'pago'
		AND entidad_id = ? AND detalle_json NOT LIKE '%falla de prueba%'`, res.Pago.ID); n != 1 {
		t.Errorf("VINCULO_COBRO_FALLIDO = %d; quiero 1, sin texto técnico", n)
	}
}
