// RF-55 RN-13 @PC-3 (T-PC3-06): el adaptador verifica pertenencia y CAE del comprobante antes de reimprimir su factura.
package fiscal_test

import (
	"errors"
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
	posfiscal "pos/backend/internal/pos/adaptadores/fiscal"
	posdominio "pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
)

func TestAdaptador_ComprobanteImprimible(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	pend := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 495000})
	con := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 495000})
	e.SQL(`UPDATE comprobante_fiscal SET numero = 5, fecha_cbte = '2026-12-05' WHERE id = ?`, con)
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = '70123456789012', cae_vto = '2026-12-15' WHERE id = ?`, con)
	var ventaPend, ventaCon int64
	for id, dst := range map[int64]*int64{pend: &ventaPend, con: &ventaCon} {
		if err := e.Base.Lector().QueryRowContext(t.Context(), `SELECT venta_id FROM comprobante_fiscal WHERE id = ?`, id).Scan(dst); err != nil {
			t.Fatal(err)
		}
	}
	ad := posfiscal.Nuevo(e.Svc)
	casos := []struct {
		nombre     string
		venta, cid int64
		quiero     error
	}{
		{"con CAE de su venta", ventaCon, con, nil},
		{"sin CAE", ventaPend, pend, posdominio.ErrComprobanteSinCAE},
		{"de otra venta", ventaCon + 1000, con, posdominio.ErrNoExiste},
		{"inexistente", ventaCon, 9999, posdominio.ErrNoExiste},
	}
	for _, c := range casos {
		err := e.Base.EnLectura(t.Context(), func(q db.Ejecutor) error {
			return ad.ComprobanteImprimible(t.Context(), q, c.venta, c.cid)
		})
		if c.quiero == nil && err != nil || c.quiero != nil && !errors.Is(err, c.quiero) {
			t.Errorf("%s: error = %v; quiero %v", c.nombre, err, c.quiero)
		}
	}
}

// RF-38 11.1 (T-PC3-07): el botón «Imprimir» de una Nota de Crédito (tipo 13): con CAE y de su venta, se imprime; sin CAE, no.
func TestAdaptador_ComprobanteImprimible_NotaCredito(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	fac := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 495000})
	e.Facturar(fac, 5)
	conCAE := e.NuevaNC(fac, 100000)
	e.Facturar(conCAE, 1)
	sinCAE := e.NuevaNC(fac, 50000)
	var venta int64
	if err := e.Base.Lector().QueryRowContext(t.Context(), `SELECT venta_id FROM comprobante_fiscal WHERE id = ?`, fac).Scan(&venta); err != nil {
		t.Fatal(err)
	}
	ad := posfiscal.Nuevo(e.Svc)
	for _, c := range []struct {
		nombre     string
		venta, cid int64
		quiero     error
	}{
		{"NC con CAE de su venta", venta, conCAE, nil},
		{"NC sin CAE", venta, sinCAE, posdominio.ErrComprobanteSinCAE},
		{"NC de otra venta", venta + 1000, conCAE, posdominio.ErrNoExiste},
	} {
		err := e.Base.EnLectura(t.Context(), func(q db.Ejecutor) error {
			return ad.ComprobanteImprimible(t.Context(), q, c.venta, c.cid)
		})
		if c.quiero == nil && err != nil || c.quiero != nil && !errors.Is(err, c.quiero) {
			t.Errorf("%s: error = %v; quiero %v", c.nombre, err, c.quiero)
		}
	}
}

// RF-55 RN-23.3 (auditoría I30): la factura del cobro unido al pago de la venta se imprime desde esa venta, no desde otra.
func TestAdaptador_ComprobanteImprimible_CobroUnido(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	v := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: fiscaltest.CuitA})
	e.CobroRecibidoFacturado(v.Pagos[0], fiscaltest.CuitA)
	var fac int64
	if err := e.Base.Lector().QueryRowContext(t.Context(), `SELECT id FROM comprobante_fiscal WHERE cobro_recibido_id IS NOT NULL`).Scan(&fac); err != nil {
		t.Fatal(err)
	}
	e.Facturar(fac, 1)
	ad := posfiscal.Nuevo(e.Svc)
	if err := ad.ComprobanteImprimible(t.Context(), e.Base.Lector(), v.ID, fac); err != nil {
		t.Errorf("desde su venta: %v; quiero nil", err)
	}
	if err := ad.ComprobanteImprimible(t.Context(), e.Base.Lector(), v.ID+1000, fac); !errors.Is(err, posdominio.ErrNoExiste) {
		t.Errorf("desde otra venta: %v; quiero ErrNoExiste", err)
	}
}
