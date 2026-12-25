// RF-89 RF-38 RN-04 CP-83 @PC-3 (ADR 0124): la factura anulada y sin rehacer de un pago de una venta se muestra; rehecha,
// se compara contra la nueva y la anulada no cuenta como duplicada ni tapa la nota que le falta a la nueva.
package servicio_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/dinero"
)

// anular saca y autoriza la nota por el total y deja la factura AnuladaConNC, como una nota sin devolución.
func (e *entornoConc) anular(venta, factura, monto int64) {
	e.T.Helper()
	nc := e.NuevaNC(factura, dinero.Centavos(monto))
	e.emitir(nc, "2026-12-11")
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'AnuladaConNC' WHERE id = ?`, factura)
	e.SQL(`INSERT INTO nota_credito_venta (venta_id, comprobante_id, nota_credito_id, monto_centavos, total, motivo, clave_solicitud,
		usuario_id, autorizado_por, created_at) SELECT ?, ?, id, monto_centavos, 1, 'Mal cliente', 'k' || id, ?, ?, created_at FROM comprobante_fiscal WHERE id = ?`,
		venta, factura, e.Dueno, e.Dueno, nc)
}

func TestConciliacion_AnuladaSinRehacer(t *testing.T) {
	e := nuevoEntornoConc(t)
	venta, pago, f := e.semilla(fiscaltest.CuitA, 800_000, 800_000, "2026-12-08T15:00:00.000Z", "CAE", "2026-12-08")
	e.anular(venta, f, 800_000)
	c := e.conciliar("2026-12", "")
	if got := tipos(c); !reflect.DeepEqual(got, []string{"anulada_sin_rehacer"}) {
		t.Fatalf("tipos = %v", got)
	}
	i := c.Inconsistencias[0]
	if i.Ref.PagoID != pago || i.Ref.VentaID != venta || i.Ref.ComprobanteID != f || i.Monto != 800_000 || i.CUIT != fiscaltest.CuitA ||
		i.Pantalla != dominio.PantallaComprobantes || !reflect.DeepEqual(i.Acciones, []string{dominio.AccionFacturar}) {
		t.Errorf("inconsistencia = %+v", i)
	}
	_, zip, err := e.c.Paquete(t.Context(), "2026-12", "")
	if err != nil {
		t.Fatal(err)
	}
	if s := fmt.Sprint(leerZip(t, zip)); !strings.Contains(s, "Factura anulada y sin rehacer") {
		t.Fatalf("paquete: %s", s)
	}

	nueva := e.facturaDePago(venta, pago, fiscaltest.CuitA, 800_000, false)
	if c := e.conciliar("2026-12", ""); len(c.Inconsistencias) != 0 {
		t.Fatalf("rehecha: %+v", c.Inconsistencias)
	}
	// Devuelta sin la nota de la nueva: la de la vieja no la tapa.
	dev := e.devolver(venta, "TRANSFERENCIA", fiscaltest.CuitA, 100_000, 0)
	if got := sinNC(e.conciliar("2026-12", "").Inconsistencias); len(got) != 1 || got[0].Ref.DevolucionID != dev {
		t.Fatalf("devolucion_sin_nc = %+v; quiero la de la factura %d", got, nueva)
	}
}

// Con devoluciones no hay nada para rehacer, y una sola anulada entre varias no es un duplicado.
func TestConciliacion_AnuladaConDevolucionQuedaResuelta(t *testing.T) {
	e := nuevoEntornoConc(t)
	venta, pago, f := e.semilla(fiscaltest.CuitA, 800_000, 800_000, "2026-12-08T15:00:00.000Z", "CAE", "2026-12-08")
	e.anular(venta, f, 800_000)
	nueva := e.facturaDePago(venta, pago, fiscaltest.CuitA, 800_000, false)
	e.anular(venta, nueva, 800_000)
	if got := tipos(e.conciliar("2026-12", "")); !reflect.DeepEqual(got, []string{"anulada_sin_rehacer"}) {
		t.Fatalf("anulada dos veces: %v", got)
	}
	e.devolver(venta, "TRANSFERENCIA", fiscaltest.CuitA, 800_000, 0)
	e.SQL(`UPDATE venta SET estado = 'Anulada' WHERE id = ?`, venta)
	if got := tipos(e.conciliar("2026-12", "")); len(got) != 0 {
		t.Fatalf("devuelta: %v", got)
	}
}

// RN-23.3: anulada la factura del cobro unido, la propia del pago es la que vale.
func TestConciliacion_CobroAnuladoYFacturaPropia(t *testing.T) {
	e := nuevoEntornoConc(t)
	v := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: fiscaltest.CuitA})
	e.CobroRecibidoFacturado(v.Pagos[0], fiscaltest.CuitA)
	fac := int64(e.Contar(`SELECT max(id) FROM comprobante_fiscal`))
	e.emitir(fac, "2026-12-10")
	e.emitir(e.NuevaNC(fac, 1_300_000), "2026-12-11")
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'AnuladaConNC' WHERE id = ?`, fac)
	if got := tipos(e.conciliar("2026-12", "")); !reflect.DeepEqual(got, []string{"anulada_sin_rehacer"}) {
		t.Fatalf("anulada: %v", got)
	}
	e.facturaDePago(v.ID, v.Pagos[0], fiscaltest.CuitA, 1_300_000, false)
	if got := tipos(e.conciliar("2026-12", "")); len(got) != 0 {
		t.Fatalf("rehecha: %v", got)
	}
}
