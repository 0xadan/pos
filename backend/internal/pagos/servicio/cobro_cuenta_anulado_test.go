// Un cobro de cuenta anulado (T-NUE-123, propuesta 0122, ADR 0126) y los cobros recibidos: ya no es un pago anotado a mano
// (RN-23.3), y la compra que había pagado y facturado vuelve a deberse sin factura (RN-01, propuesta 0124).
package servicio_test

import (
	"context"
	"testing"
	"time"

	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// anularCobro anula el cobro con el PIN del Dueño. Devuelve el error, si lo hay.
func (e *entornoCierre) anularCobro(cliente, pago int64) error {
	e.t.Helper()
	e.reloj.Avanzar(time.Minute)
	e.cont.ConPIN(e.usu)
	_, err := e.cont.AnularCobroCC(e.ctx, cliente, pago, contabilidaddominio.PedidoAnulacionCobro{Motivo: "Cliente equivocado", ClaveSolicitud: "a-1", PIN: pin})
	return err
}

func (e *entornoCierre) transferenciaDeCuenta(cliente, monto int64) int64 {
	e.t.Helper()
	e.cont.ConReceptorCC(func() dinero.Centavos { return topeFx }, fiscaldominio.ExigeIdentificacion,
		func(context.Context, db.Ejecutor, contabilidaddominio.ReceptorCC) error { return nil })
	return e.pagarCuenta(cliente, contabilidaddominio.PedidoCobroCC{MontoCentavos: dinero.Centavos(monto), Medio: "TRANSFERENCIA", CuentaCobroID: &e.manualID}).Pago.ID
}

func TestCobroDeCuentaAnulado_NoEsUnPagoAnotado(t *testing.T) {
	e := nuevoEntornoCierre(t)
	m := e.cliente("Marta G.")
	e.fiar(m, 900, montoFiado, false)
	pago := e.transferenciaDeCuenta(m, montoFiado)
	e.procesar()
	candidatos := func() int {
		t.Helper()
		ahora := e.reloj.Ahora()
		l, err := e.repo.PagosAnotadosPosibles(e.ctx, e.base.Lector(), dominio.BusquedaPagoAnotado{Desde: ahora.Add(-24 * time.Hour), Hasta: ahora,
			DiaDesde: ahora.Add(-24 * time.Hour), DiaHasta: ahora, Monto: montoFiado})
		if err != nil {
			t.Fatal(err)
		}
		return len(l)
	}
	manuales := func() int {
		t.Helper()
		l, err := e.repo.PagosTransferenciaManualPendientes(e.ctx, e.base.Lector(), e.manualID)
		if err != nil {
			t.Fatal(err)
		}
		return len(l)
	}
	if candidatos() != 1 || manuales() != 1 {
		t.Fatalf("antes de anular: %d y %d; quiero 1 y 1", candidatos(), manuales())
	}
	e.sql(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE pago_id = ?`, pago)
	e.sql(`UPDATE comprobante_fiscal SET estado = 'Descartado' WHERE pago_id = ?`, pago)
	if err := e.anularCobro(m, pago); err != nil {
		t.Fatal(err)
	}
	if candidatos() != 0 || manuales() != 0 {
		t.Errorf("anulado: %d y %d; quiero 0 y 0", candidatos(), manuales())
	}
}

// La compra que facturó el cobro anulado no es un «fiado ya facturado»; la que facturó la «C» lo sigue siendo.
func TestCobroDeCuentaAnulado_FiadoYaFacturado(t *testing.T) {
	for nombre, c := range map[string]struct {
		conC   bool
		quiero int
	}{"la facturó el cobro": {false, 0}, "la facturó la «C»": {true, 1}} {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			m := e.cliente("Marta G.")
			e.fiar(m, 900, montoFiado, c.conC)
			pago := e.transferenciaDeCuenta(m, montoFiado)
			e.procesar()
			if e.pendientesFiado() != 0 {
				t.Fatal("pagado no debe nada")
			}
			e.sql(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE pago_id = ?`, pago)
			e.sql(`UPDATE comprobante_fiscal SET estado = 'Descartado' WHERE pago_id = ?`, pago)
			if err := e.anularCobro(m, pago); err != nil {
				t.Fatal(err)
			}
			if n := e.pendientesFiado(); n != c.quiero {
				t.Errorf("fiados facturados sin pagar = %d; quiero %d", n, c.quiero)
			}
			// El cobro correcto factura solo lo que nadie facturó.
			nuevo := e.transferenciaDeCuenta(m, montoFiado)
			e.procesar()
			if n := e.n(`SELECT count(*) FROM comprobante_fiscal WHERE pago_id = ? AND monto_centavos = ?`, nuevo, montoFiado); n != 1-c.quiero {
				t.Errorf("facturas del cobro correcto = %d; quiero %d", n, 1-c.quiero)
			}
		})
	}
}
