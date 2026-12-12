// T-PC3-06 (RF-55, RN-13): migración 0024_comprobante_fiscal_venta.sql. Índice parcial por venta_id para listar los
// comprobantes de una venta, y el alta tampoco admite entrega sin CAE.
package migrations_test

import (
	"strings"
	"testing"
)

// RF-55: 0024 aplicada, con el índice parcial.
func TestComprobanteFiscalVenta0024_Indice(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 24 AND nombre = '0024_comprobante_fiscal_venta.sql'"); n != 1 {
		t.Fatal("falta 0024_comprobante_fiscal_venta.sql en schema_migraciones")
	}
	var sql string
	err := b.Escritor().QueryRowContext(t.Context(), "SELECT sql FROM sqlite_master WHERE type = 'index' AND name = 'comprobante_fiscal_venta'").Scan(&sql)
	if err != nil {
		t.Fatalf("falta el índice comprobante_fiscal_venta: %v", err)
	}
	if !strings.Contains(sql, "venta_id") || !strings.Contains(strings.ToUpper(sql), "WHERE") {
		t.Errorf("el índice no es parcial por venta_id: %s", sql)
	}
}

// RF-55: la consulta de ListarComprobantesVenta (WHERE venta_id = ?) usa el índice y no recorre la tabla.
func TestComprobanteFiscalVenta0024_ConsultaUsaElIndice(t *testing.T) {
	b := abrir(t)
	filas, err := b.Escritor().QueryContext(t.Context(), "EXPLAIN QUERY PLAN SELECT id FROM comprobante_fiscal WHERE venta_id = ? ORDER BY id", 1)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	var plan string
	for filas.Next() {
		var a, c, d int
		var det string
		if err := filas.Scan(&a, &c, &d, &det); err != nil {
			t.Fatal(err)
		}
		plan += det + "\n"
	}
	if !strings.Contains(plan, "comprobante_fiscal_venta") || !strings.Contains(plan, "(venta_id=?)") {
		t.Errorf("el plan no busca por venta_id con el índice: %q", plan)
	}
}

// RF-55 RN-13: un alta con entrega y sin CAE falla; con CAE no.
func TestComprobanteFiscalVenta0024_AltaConEntregaSinCAE(t *testing.T) {
	f := nuevoFixtureCF(t)
	for _, e := range []string{"IMPRESO", "DIGITAL", "RECHAZADO"} {
		if _, err := f.insertar(m{"entrega": e}); err == nil {
			t.Errorf("aceptó un alta con entrega %s y sin CAE", e)
		}
	}
	if _, err := f.insertar(m{}); err != nil {
		t.Errorf("rechazó un alta normal: %v", err)
	}
}
