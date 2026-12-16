// RF-89 RF-48 RN-04 RN-16 RN-19 CP-68 @PC-5 (auditoría PC-5 H19 a-d, H20): doble comprobante, CUIT distinto, pago sin cuenta,
// tope del mes consultado y borde de las 24 h.
package servicio_test

import (
	"archive/zip"
	"bytes"
	"reflect"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
)

// H19 a: un pago con dos facturas vigentes es una sola inconsistencia, con las dos facturas.
func TestConciliacion_DobleComprobante(t *testing.T) {
	e := nuevoEntornoConc(t)
	_, pago, c1 := e.semilla(fiscaltest.CuitA, 100_000, 100_000, "2026-12-08T15:00:00.000Z", "CAE", "2026-12-08")
	creado := e.Reloj.Ahora().UTC().Format(iso)
	// El trigger y el índice único ya impiden una segunda factura vigente: se los quita para reproducir datos viejos o dañados.
	e.SQL(`DROP TRIGGER comprobante_fiscal_alta`)
	e.SQL(`DROP INDEX comprobante_fiscal_pago`)
	e.SQL(`INSERT INTO comprobante_fiscal (venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at)
		SELECT venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor, monto_centavos, 'PendienteCAE', 0, ?, ?
		FROM comprobante_fiscal WHERE id = ?`, creado, creado, c1)
	c := e.conciliar("2026-12", "")
	if got := tipos(c); !reflect.DeepEqual(got, []string{dominio.IncDobleComprobante}) {
		t.Fatalf("tipos = %v; quiero una doble_comprobante", got)
	}
	i := c.Inconsistencias[0]
	if i.Detalle != "El pago tiene más de un comprobante vigente." || i.Ref.PagoID != pago || len(i.Comprobantes) != 2 || i.Comprobantes[0] != c1 {
		t.Errorf("inconsistencia = %+v", i)
	}
}

// H19 b (RN-16): la factura es de otro CUIT que la cuenta del pago; una sola inconsistencia, aunque además esté rechazada.
func TestConciliacion_CuitDistinto(t *testing.T) {
	e := nuevoEntornoConc(t)
	venta, pago, _ := e.semilla(fiscaltest.CuitA, 100_000, 0, "2026-12-08T15:00:00.000Z", "", "")
	creado := e.Reloj.Ahora().UTC().Format(iso)
	e.SQL(`INSERT INTO comprobante_fiscal (venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at) VALUES (?, ?, ?, 2, 11, 99, '0', 5, 100000, 'PendienteCAE', 0, ?, ?)`,
		venta, pago, fiscaltest.CuitB, creado, creado)
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE pago_id = ?`, pago)
	c := e.conciliar("2026-12", "")
	if got := tipos(c); !reflect.DeepEqual(got, []string{dominio.IncCuitDistinto}) {
		t.Fatalf("tipos = %v; quiero una cuit_distinto", got)
	}
	if i := c.Inconsistencias[0]; i.Detalle != "El comprobante pertenece a otro CUIT que la cuenta del pago." || i.CUIT != fiscaltest.CuitA {
		t.Errorf("inconsistencia = %+v", i)
	}
}

// H19 c: un pago digital sin cuenta y sin comprobante figura como inconsistencia, pero no abre un CUIT "" ni su CSV.
func TestConciliacion_PagoSinCuentaNiComprobante_NoGeneraCsvVacio(t *testing.T) {
	e := nuevoEntornoConc(t)
	_, pago, _ := e.semilla(fiscaltest.CuitA, 100_000, 0, "2026-12-08T15:00:00.000Z", "", "")
	e.SQL(`DROP TRIGGER pago_inmutable`) // reproduce un pago viejo sin cuenta
	e.SQL(`UPDATE pago SET cuenta_cobro_id = NULL WHERE id = ?`, pago)
	c := e.conciliar("2026-12", "")
	if got := tipos(c); !reflect.DeepEqual(got, []string{dominio.IncSinComprobante}) {
		t.Fatalf("tipos = %v", got)
	}
	for _, k := range c.Cuits {
		if k.CUIT == "" {
			t.Errorf("hay un CUIT vacío en los totales: %+v", k)
		}
	}
	_, zipb, err := e.c.Paquete(t.Context(), "2026-12", "")
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(zipb), int64(len(zipb)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range z.File {
		if strings.HasPrefix(f.Name, "comprobantes--") {
			t.Errorf("el paquete trae %s", f.Name)
		}
	}
}

// H19 d: el tope mostrado es el del mes consultado, no el de hoy.
func TestConciliacion_TopeDelMesConsultado(t *testing.T) {
	e := nuevoEntornoConc(t)
	// Una factura de septiembre y otra de diciembre; hoy es diciembre.
	e.semilla(fiscaltest.CuitA, 100_000, 100_000, "2026-09-10T15:00:00.000Z", "CAE", "2026-09-10")
	e.semilla(fiscaltest.CuitA, 300_000, 300_000, "2026-12-08T15:00:00.000Z", "CAE", "2026-12-08")
	facturado := func(mes string) int64 {
		for _, k := range e.conciliar(mes, "").Cuits {
			if k.CUIT == fiscaltest.CuitA && k.Tope != nil {
				return int64(k.Tope.Facturado)
			}
		}
		t.Fatalf("sin tope de A en %s", mes)
		return 0
	}
	if g := facturado("2026-12"); g != 400_000 {
		t.Errorf("tope de diciembre = %d; quiero 400000", g)
	}
	if g := facturado("2026-09"); g != 100_000 {
		t.Errorf("tope de septiembre = %d; quiero 100000 (no el de hoy)", g)
	}
}

// H20 (RN-19): a 24 h exactas todavía no vence; a 24 h + 1 ms sí.
func TestConciliacion_PendienteBordeDe24Horas(t *testing.T) {
	e := nuevoEntornoConc(t)
	e.semilla(fiscaltest.CuitA, 100_000, 100_000, "2026-12-11T14:00:00.000Z", "Pendiente", "")
	e.Reloj.Avanzar(24 * time.Hour)
	if c := e.conciliar("2026-12", ""); len(c.Inconsistencias) != 0 {
		t.Fatalf("a 24 h exactas: %v; quiero ninguna", tipos(c))
	}
	e.Reloj.Avanzar(time.Millisecond)
	if c := e.conciliar("2026-12", ""); !reflect.DeepEqual(tipos(c), []string{dominio.IncPendienteVencido}) {
		t.Fatalf("a 24 h + 1 ms: %v; quiero pendiente_vencido", tipos(c))
	}
}
