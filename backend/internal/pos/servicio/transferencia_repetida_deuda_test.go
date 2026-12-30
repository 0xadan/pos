// T-NUE-155, RN-03, RN-12, RN-23, ADR 0146: el cobro de una deuda con el módulo de pagos real. SQLite temporal, Mercado Pago
// y ARCA falsos.
package servicio_test

import (
	"context"
	"errors"
	"testing"
	"time"

	conttransf "pos/backend/internal/contabilidad/adaptadores/transferencias"
	contdominio "pos/backend/internal/contabilidad/dominio"
	contservicio "pos/backend/internal/contabilidad/servicio"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	pagosservicio "pos/backend/internal/pagos/servicio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// La que se confirmó con su ID es otra plata para una espera, pero para una cargada a mano puede ser la misma.
func TestTransferenciaRepetida_LaDeudaSeparaLasUnidas_TNUE155(t *testing.T) {
	e := nuevoEntornoEspera(t, false)
	e.ticket()
	e.abrirTransferencia()
	e.mpp.agregar(e.pago(9001, e.reloj.Ahora(), totalEspera))
	e.reloj.Avanzar(3 * time.Second)
	e.seguir()
	if _, err := e.pos.ConfirmarTransferencia(conCaja(t), servicio.PedidoConfirmarTransferencia{PagoID: 9001}); err != nil {
		t.Fatal(err)
	}
	cc := conttransf.Nuevo(e.pagos)
	for sinUnir, quiero := range map[bool]int{false: 1, true: 0} {
		ps, err := cc.Parecidas(t.Context(), e.base.Lector(), e.cuentaT, totalEspera, e.reloj.Ahora().Add(-time.Hour), sinUnir)
		if err != nil || len(ps) != quiero {
			t.Errorf("sinUnir %v: %+v, %v; quiero %d", sinUnir, ps, err, quiero)
		}
	}
}

// Una deuda cargada a mano con «es otra» no le saca el cobro 9001 al pago que espera al Dueño: su factura espera también.
func TestTransferenciaRepetida_LaDeudaAManoNoSalteaLaEspera_TNUE155(t *testing.T) {
	e := conPagoQueEspera(t)
	e.cont.ConOutbox(e.outbox).
		ConReceptorCC(func() dinero.Centavos { return 100_000_000 }, fiscaldominio.ExigeIdentificacion,
			func(context.Context, db.Ejecutor, contdominio.ReceptorCC) error { return nil }).
		ConVinculoCobros(func(ctx context.Context, tx db.Ejecutor, pagoID int64) error {
			_, err := e.pagos.VincularTransferenciaManual(ctx, tx, pagoID)
			return err
		}).
		ConTransferencias(conttransf.Nuevo(e.pagos), pagosservicio.NuevoControlLimiteMP(), func() contservicio.ConfigTransferencia {
			return contservicio.ConfigTransferencia{Integrado: true}
		})
	cli, err := e.cont.CrearCliente(conCaja(t), contdominio.DatosCliente{Nombre: "Juan", SaldoInicialCentavos: totalEspera})
	if err != nil {
		t.Fatal(err)
	}
	clave := "deuda-1"
	p := contdominio.PedidoCobroCC{MontoCentavos: totalEspera, Medio: "TRANSFERENCIA", CuentaCobroID: &e.cuentaT, ClaveSolicitud: &clave,
		Receptor: &contdominio.ReceptorCC{DocTipo: 96, DocNro: prefijoDNI, CondicionIVA: 5}}
	_, err = e.cont.CobrarCuentaCorriente(conCaja(t), cli.ID, p)
	r, ok := errors.AsType[*contdominio.TransferenciaRepetida](err)
	if !ok || len(r.Parecidas) != 1 {
		t.Fatalf("err = %v; quiero transferencia_repetida con el cobro de la venta", err)
	}
	p.TransferenciasVistas = []string{r.Parecidas[0].Clave}
	if _, err := e.cont.CobrarCuentaCorriente(conCaja(t), cli.ID, p); err != nil {
		t.Fatal(err)
	}
	e.pasaElPoller()
	e.quiero("la venta y la deuda a mano", 1, 1, 2)
	if _, pago := e.cobro(9001); pago != 0 {
		t.Errorf("9001 quedó unido al pago %d; lo elige el Dueño", pago)
	}
}
