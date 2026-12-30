// Un cobro de cuenta anulado (T-NUE-123, propuesta 0122, ADR 0126) y los cobros recibidos: ya no es un pago anotado a mano
// (RN-23.3), y la compra que había pagado y facturado vuelve a deberse sin factura (RN-01, propuesta 0124).
package servicio_test

import (
	"context"
	"errors"
	"testing"
	"time"

	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscal "pos/backend/internal/fiscal/servicio"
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
	// RN-03, T-NUE-154: el cobro de una deuda también puede ser la misma transferencia que la de una venta.
	parecidas := func() int {
		t.Helper()
		l, err := e.repo.TransferenciasParecidas(e.ctx, e.base.Lector(), dominio.BusquedaParecidas{CuentaCobroID: e.manualID, Monto: montoFiado,
			Desde: e.reloj.Ahora().Add(-12 * time.Hour)})
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range l {
			if p.NumeroTicket != nil {
				t.Errorf("un cobro de cuenta no tiene ticket: %d", *p.NumeroTicket)
			}
		}
		return len(l)
	}
	if candidatos() != 1 || manuales() != 1 || parecidas() != 1 {
		t.Fatalf("antes de anular: %d, %d y %d; quiero 1, 1 y 1", candidatos(), manuales(), parecidas())
	}
	e.sql(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE pago_id = ?`, pago)
	e.sql(`UPDATE comprobante_fiscal SET estado = 'Descartado' WHERE pago_id = ?`, pago)
	if err := e.anularCobro(m, pago); err != nil {
		t.Fatal(err)
	}
	if candidatos() != 0 || manuales() != 0 || parecidas() != 0 {
		t.Errorf("anulado: %d, %d y %d; quiero 0, 0 y 0", candidatos(), manuales(), parecidas())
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

// RF-21 RF-38 RN-23.3: si la factura es la de la transferencia que Mercado Pago ya había traído, la Nota de Crédito se pide
// desde la ficha con esa factura y, autorizada, el cobro se anula.
func TestCobroDeCuentaAnulado_FacturaDelCobroRecibido(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.svc.ConVentanaVinculo(ventanaRN03)
	cobro := e.cvu(101, montoFiado)
	e.cerrar()
	e.procesar()
	factura := int64(e.n(`SELECT id FROM comprobante_fiscal WHERE cobro_recibido_id = ? AND tipo_cbte = 11`, cobro))
	e.ponerCAE(factura, 1)
	e.abrirTurno()
	m := e.cliente("Marta G.")
	e.fiar(m, 900, montoFiado, false)
	pago := e.transferenciaDeCuenta(m, montoFiado)
	e.sql(`UPDATE cobro_recibido SET pago_id = ? WHERE id = ?`, pago, cobro)
	e.procesar()
	if err := e.anularCobro(m, pago); !errors.Is(err, contabilidaddominio.ErrAnularConFactura) {
		t.Fatalf("con la factura del cobro recibido: %v; quiero %v", err, contabilidaddominio.ErrAnularConFactura)
	}
	d, err := e.cont.DetallePagoCC(e.ctx, m, pago)
	if err != nil || d.Factura == nil || d.Factura.ComprobanteID != factura {
		t.Fatalf("factura en la ficha = %+v, %v; quiero la %d", d.Factura, err, factura)
	}
	nc, err := e.fiscal().NotaCreditoCuenta(e.ctx, d.Factura.ComprobanteID, fiscal.PedidoNCVenta{PIN: pin, Motivo: "Cliente equivocado", Clave: "nc-1"})
	if err != nil || nc.MontoCentavos != montoFiado {
		t.Fatalf("nota de crédito = %+v, %v", nc, err)
	}
	if err := e.anularCobro(m, pago); !errors.Is(err, contabilidaddominio.ErrAnularNCEnTramite) {
		t.Fatalf("con la nota en trámite: %v", err)
	}
	e.ponerCAE(nc.NCID, 1)
	e.sql(`UPDATE comprobante_fiscal SET estado = 'AnuladaConNC' WHERE id = ?`, factura)
	if err := e.anularCobro(m, pago); err != nil {
		t.Fatal(err)
	}
	if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE id = ? AND pago_id = ?`, cobro, pago); n != 1 {
		t.Error("el pago de Mercado Pago tiene que seguir unido al cobro anulado")
	}
}

// RF-38: la factura de un cobro recibido sin unir, o unido a una venta, no es de un cobro de cuenta.
func TestNotaCreditoCuenta_SoloDeCobrosDeCuenta(t *testing.T) {
	e := nuevoEntornoCierre(t)
	cobro := e.cvu(101, montoFiado)
	e.cerrar()
	e.procesar()
	factura := int64(e.n(`SELECT id FROM comprobante_fiscal WHERE cobro_recibido_id = ? AND tipo_cbte = 11`, cobro))
	e.ponerCAE(factura, 1)
	pedir := func(que string) {
		t.Helper()
		_, err := e.fiscal().NotaCreditoCuenta(e.ctx, factura, fiscal.PedidoNCVenta{PIN: pin, Motivo: "x", Clave: "nc-1"})
		var d *fiscaldominio.Error
		if !errors.As(err, &d) || d.Codigo != fiscaldominio.CodigoNoExiste {
			t.Errorf("%s: %v; quiero %s", que, err, fiscaldominio.CodigoNoExiste)
		}
	}
	pedir("sin unir")
	e.ventaAMano(900, "TRANSFERENCIA", e.cuentaMP, montoFiado)
	e.sql(`UPDATE cobro_recibido SET pago_id = 900 WHERE id = ?`, cobro)
	pedir("unido a una venta")
}
