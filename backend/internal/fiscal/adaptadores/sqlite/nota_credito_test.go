// RF-38 CP-11 RN-04 @PC-3 (T-PC3-07): LeerNC calcula el saldo reservable de cada factura (monto − NC en PendienteCAE o
// FacturadaCAE; una rechazada libera) y cuenta las NC pendientes y rechazadas de la venta.
package sqlite_test

import (
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

func TestLeerNC_SaldoReservable(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	const monto = 495_000
	fac := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: monto})
	e.Facturar(fac, 1)
	var venta int64
	if err := e.Base.Lector().QueryRowContext(t.Context(), `SELECT venta_id FROM comprobante_fiscal WHERE id = ?`, fac).Scan(&venta); err != nil {
		t.Fatal(err)
	}
	leer := func() (saldo dinero.Centavos, pendientes, rechazadas int) {
		t.Helper()
		var cant, pend, rech int
		var s dinero.Centavos
		if err := e.Base.EnLectura(t.Context(), func(q db.Ejecutor) error {
			d, err := e.Repo.LeerNC(t.Context(), q, venta)
			if err != nil {
				return err
			}
			cant, pend, rech = len(d.Facturas), d.NCPendientes, d.NCRechazadas
			if cant == 1 {
				s = d.Facturas[0].SaldoReservable
				if d.Facturas[0].MontoCentavos != monto {
					t.Errorf("monto = %d; quiero %d", d.Facturas[0].MontoCentavos, monto)
				}
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if cant != 1 {
			t.Fatalf("facturas = %d; quiero 1", cant)
		}
		return s, pend, rech
	}

	if s, p, r := leer(); s != monto || p != 0 || r != 0 {
		t.Fatalf("sin NC: saldo %d, pendientes %d, rechazadas %d; quiero %d, 0, 0", s, p, r, monto)
	}
	pendiente := e.NuevaNC(fac, 100_000)
	if s, p, _ := leer(); s != monto-100_000 || p != 1 {
		t.Errorf("con una NC PendienteCAE: saldo %d, pendientes %d; quiero %d y 1 (la pendiente ya reserva)", s, p, monto-100_000)
	}
	conCAE := e.NuevaNC(fac, 50_000)
	e.Facturar(conCAE, 1)
	if s, p, _ := leer(); s != monto-150_000 || p != 1 {
		t.Errorf("con una NC con CAE además: saldo %d, pendientes %d; quiero %d y 1 (la pendiente no se cuenta dos veces)", s, p, monto-150_000)
	}
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, pendiente)
	if s, p, r := leer(); s != monto-50_000 || p != 0 || r != 1 {
		t.Errorf("con la pendiente rechazada: saldo %d, pendientes %d, rechazadas %d; quiero %d, 0, 1", s, p, r, monto-50_000)
	}
}
