// RF-19, RN-05, RNF-14, 7.2 (T-PC6-04, tanda 2, migración 0054_stock_opcional):
// producto/categoria.controla_stock, producto.stock_milesimas y movimiento_stock
// (solo agregado, saldo = Σ movimientos mantenido por la base).
package migrations_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
)

const insMovStock = `INSERT INTO movimiento_stock
	(producto_id, tipo, item_venta_id, devolucion_id, compra_id, delta_milesimas,
	 stock_anterior_milesimas, stock_nuevo_milesimas, usuario_id, dispositivo_id, motivo, clave_solicitud, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

type fixtureStock struct {
	b                  *db.Base
	usuario, caja      int64
	prod, venta, item  int64
	compra, devolucion int64
}

func nuevoFixtureStock(t *testing.T) fixtureStock {
	t.Helper()
	b := abrir(t)
	f := fixtureStock{b: b, usuario: nuevoUsuario(t, b), caja: cajaPC(t, b)}
	f.prod, _ = productoNormalDePrueba(t, b)
	turno := nuevoTurno(t, b, f.usuario, f.caja, 0, ahora)
	f.venta = nuevaVenta(t, b, 1, turno, f.usuario, f.caja, "Confirmada")
	var rubro int64
	if err := b.Escritor().QueryRowContext(t.Context(), "SELECT rubro_id FROM categoria ORDER BY id LIMIT 1").Scan(&rubro); err != nil {
		t.Fatal(err)
	}
	f.item = nuevoItemVenta(t, b, f.venta, f.prod, rubro)
	f.devolucion = debeAndar(t, b, insDevolucion, f.venta, "VENTA", f.usuario, f.usuario, "Producto vencido", 0, 50000, ahora, ahora)
	prov := nuevoProveedor(t, b, "Distribuidora Sur")
	f.compra = debeAndar(t, b, insCompra, prov, f.usuario, "2026-11-29", nil, 0, "MANUAL", nil, "k-compra-1", ahora)
	return f
}

func (f fixtureStock) saldo(t *testing.T, prod int64) int64 {
	t.Helper()
	var s int64
	if err := f.b.Escritor().QueryRowContext(t.Context(), "SELECT stock_milesimas FROM producto WHERE id = ?", prod).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

// mov arma un movimiento encadenado sobre el saldo actual del producto.
// tipo: VENTA (item), DEVOLUCION (devolución + item), COMPRA (compra) o AJUSTE (clave).
func (f fixtureStock) mov(t *testing.T, tipo string, delta int64, clave string) error {
	t.Helper()
	ant := f.saldo(t, f.prod)
	var item, dev, comp, motivo, k any
	switch tipo {
	case "VENTA":
		item = f.item
	case "DEVOLUCION":
		item, dev = f.item, f.devolucion
	case "COMPRA":
		comp = f.compra
	case "AJUSTE":
		motivo, k = "Conteo de góndola", clave
	}
	return exec(t, f.b, insMovStock, f.prod, tipo, item, dev, comp, delta, ant, ant+delta, f.usuario, f.caja, motivo, k, ahora)
}

func (f fixtureStock) debeMover(t *testing.T, tipo string, delta int64, clave string) {
	t.Helper()
	if err := f.mov(t, tipo, delta, clave); err != nil {
		t.Fatalf("movimiento %s %d: %v", tipo, delta, err)
	}
}

// RF-19 7.2 @PC-6: columnas nuevas con default 0, CHECK, 0052 registrada y movimiento_stock STRICT con su índice.
func TestMigracionStock_ColumnasPorDefecto(t *testing.T) {
	f := nuevoFixtureStock(t)
	b := f.b
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 54 AND nombre = '0054_stock_opcional.sql'"); n != 1 {
		t.Fatal("falta 0054_stock_opcional.sql en schema_migraciones")
	}
	for _, c := range []struct{ tabla, col string }{
		{"producto", "controla_stock"}, {"producto", "stock_milesimas"}, {"categoria", "controla_stock"},
	} {
		if n := contar(t, b, `SELECT count(*) FROM pragma_table_info(?) WHERE name = ? AND "notnull" = 1 AND dflt_value = '0' AND type = 'INTEGER'`,
			c.tabla, c.col); n != 1 {
			t.Errorf("%s.%s tiene que ser INTEGER NOT NULL DEFAULT 0", c.tabla, c.col)
		}
	}
	// Lo que ya existía queda sin control y en cero.
	if n := contar(t, b, "SELECT count(*) FROM producto WHERE controla_stock = 0 AND stock_milesimas = 0"); n < 1 {
		t.Error("el producto de prueba tiene que arrancar sin control y en cero")
	}
	if n := contar(t, b, "SELECT count(*) FROM categoria WHERE controla_stock <> 0"); n != 0 {
		t.Error("las categorías existentes tienen que arrancar sin control")
	}
	if n := contar(t, b, "SELECT count(*) FROM pragma_table_list WHERE schema = 'main' AND name = 'movimiento_stock' AND strict = 1"); n != 1 {
		t.Error("falta la tabla movimiento_stock STRICT")
	}
	if n := contar(t, b, `SELECT count(*) FROM pragma_index_info('movimiento_stock_producto') WHERE (seqno = 0 AND name = 'producto_id') OR (seqno = 1 AND name = 'id')`); n != 2 {
		t.Error("falta el índice movimiento_stock_producto (producto_id, id)")
	}
	// CHECK de las banderas y del saldo (±10¹² unidades).
	for nombre, q := range map[string]string{
		"producto.controla_stock = 2":   "UPDATE producto SET controla_stock = 2",
		"categoria.controla_stock = -1": "UPDATE categoria SET controla_stock = -1",
	} {
		if err := exec(t, b, q); err == nil {
			t.Errorf("aceptó %s", nombre)
		}
	}
	debeAndar(t, b, "UPDATE producto SET controla_stock = 1 WHERE id = ?", f.prod)
	debeAndar(t, b, "UPDATE categoria SET controla_stock = 1 WHERE id = (SELECT categoria_id FROM producto WHERE id = ?)", f.prod)
	// Un producto nuevo no puede nacer con saldo: el saldo solo lo mueve un movimiento.
	if err := exec(t, b, `INSERT INTO producto (nombre, categoria_id, tipo, costo_centavos, costo_real, precio_venta_centavos,
		precio_actualizado_en, activo, created_at, updated_at, stock_milesimas)
		SELECT 'Con saldo', categoria_id, 'NORMAL', 1, 1, 2, ?, 1, ?, ?, 5000 FROM producto WHERE id = ?`, ahora, ahora, ahora, f.prod); err == nil {
		t.Error("aceptó un producto nuevo con stock distinto de cero")
	}
	// Mismos dos tipos de dato STRICT: texto en el saldo no entra.
	if err := exec(t, b, "UPDATE producto SET controla_stock = 'si'"); err == nil {
		t.Error("aceptó texto en controla_stock (STRICT)")
	}
}

// RNF-14 7.2 @PC-6: movimiento_stock es de solo agregado (UPDATE, DELETE y REPLACE abortan).
func TestMigracionStock_MovimientosSoloAgregado_RNF14(t *testing.T) {
	f := nuevoFixtureStock(t)
	f.debeMover(t, "COMPRA", 12000, "")
	var id int64
	if err := f.b.Escritor().QueryRowContext(t.Context(), "SELECT id FROM movimiento_stock").Scan(&id); err != nil {
		t.Fatal(err)
	}
	for nombre, q := range map[string]string{
		"update": "UPDATE movimiento_stock SET motivo = 'x' WHERE id = ?",
		"delete": "DELETE FROM movimiento_stock WHERE id = ?",
		"replace": `INSERT OR REPLACE INTO movimiento_stock (id, producto_id, tipo, compra_id, delta_milesimas, stock_anterior_milesimas,
			stock_nuevo_milesimas, usuario_id, created_at) VALUES (?, 1, 'COMPRA', 1, 1000, 12000, 13000, 1, '2026-11-29T12:00:00.000Z')`,
	} {
		if err := exec(t, f.b, q, id); err == nil {
			t.Errorf("movimiento_stock: %s se pudo", nombre)
		}
	}
	if n := contar(t, f.b, "SELECT count(*) FROM movimiento_stock"); n != 1 {
		t.Errorf("movimientos = %d; quiero 1", n)
	}
}

// RF-19 @PC-6: una venta, una devolución por ítem, una compra por producto y una clave por ajuste, una sola vez.
func TestMigracionStock_UnicidadPorOrigen(t *testing.T) {
	f := nuevoFixtureStock(t)
	for _, c := range []struct {
		tipo  string
		clave string
	}{{"VENTA", ""}, {"DEVOLUCION", ""}, {"COMPRA", ""}, {"AJUSTE", "k-ajuste-1"}} {
		f.debeMover(t, c.tipo, 1000, c.clave)
		if err := f.mov(t, c.tipo, 1000, c.clave); err == nil {
			t.Errorf("%s: aceptó el mismo origen dos veces", c.tipo)
		}
	}
	// Otra clave de ajuste sí entra.
	f.debeMover(t, "AJUSTE", -500, "k-ajuste-2")
	if n := contar(t, f.b, "SELECT count(*) FROM movimiento_stock"); n != 5 {
		t.Errorf("movimientos = %d; quiero 5", n)
	}
}

// RF-19 7.2 @PC-6: saldo = Σ movimientos, mantenido por la base; el UPDATE directo se bloquea.
func TestMigracionStock_SaldoSoloPorMovimiento(t *testing.T) {
	f := nuevoFixtureStock(t)
	var actualizadoAntes string
	if err := f.b.Escritor().QueryRowContext(t.Context(), "SELECT updated_at FROM producto WHERE id = ?", f.prod).Scan(&actualizadoAntes); err != nil {
		t.Fatal(err)
	}
	f.debeMover(t, "COMPRA", 36000, "")
	f.debeMover(t, "VENTA", -2500, "")
	f.debeMover(t, "AJUSTE", -40000, "k-1") // queda negativo: permitido
	if got := f.saldo(t, f.prod); got != -6500 {
		t.Errorf("saldo = %d; quiero 36000 − 2500 − 40000 = -6500", got)
	}
	if n := contar(t, f.b, "SELECT count(*) FROM producto p WHERE p.id = ? AND p.stock_milesimas = (SELECT sum(delta_milesimas) FROM movimiento_stock WHERE producto_id = p.id)", f.prod); n != 1 {
		t.Error("saldo ≠ Σ movimientos")
	}
	var actualizadoDespues string
	if err := f.b.Escritor().QueryRowContext(t.Context(), "SELECT updated_at FROM producto WHERE id = ?", f.prod).Scan(&actualizadoDespues); err != nil {
		t.Fatal(err)
	}
	if actualizadoAntes != actualizadoDespues {
		t.Error("un movimiento no tiene que tocar producto.updated_at")
	}

	// Un movimiento con el anterior equivocado, o con nuevo ≠ anterior + delta, o con delta 0, no entra.
	for nombre, args := range map[string][]any{
		"anterior desactualizado":  {f.prod, "AJUSTE", nil, nil, nil, 1000, 0, 1000, f.usuario, f.caja, "m", "k-x1", ahora},
		"nuevo ≠ anterior + delta": {f.prod, "AJUSTE", nil, nil, nil, 1000, -6500, -5000, f.usuario, f.caja, "m", "k-x2", ahora},
		"delta cero":               {f.prod, "AJUSTE", nil, nil, nil, 0, -6500, -6500, f.usuario, f.caja, "m", "k-x3", ahora},
		"saldo sobre el CHECK":     {f.prod, "AJUSTE", nil, nil, nil, 1_000_000_000_000_000 + 6500 + 1, -6500, 1_000_000_000_000_001, f.usuario, f.caja, "m", "k-x4", ahora},
	} {
		if err := exec(t, f.b, insMovStock, args...); err == nil {
			t.Errorf("aceptó un movimiento con %s", nombre)
		}
	}
	// El UPDATE directo del saldo, aunque sea al mismo valor de otro movimiento, aborta.
	for nombre, q := range map[string]string{
		"saldo a mano":        "UPDATE producto SET stock_milesimas = 9999 WHERE id = ?",
		"saldo a cero":        "UPDATE producto SET stock_milesimas = 0 WHERE id = ?",
		"junto con otro dato": "UPDATE producto SET nombre = 'X', stock_milesimas = stock_milesimas + 1 WHERE id = ?",
	} {
		if err := exec(t, f.b, q, f.prod); err == nil {
			t.Errorf("UPDATE directo (%s) cambió el saldo", nombre)
		}
	}
	if got := f.saldo(t, f.prod); got != -6500 {
		t.Errorf("saldo = %d después de los intentos; quiero -6500", got)
	}
}

// RF-19 7.2 @PC-6: referencias según el tipo, motivo y rastro.
func TestMigracionStock_ChequeosPorTipo(t *testing.T) {
	f := nuevoFixtureStock(t)
	mot200 := strings.Repeat("ñ", 200)
	casos := []struct {
		nombre string
		args   []any // producto, tipo, item, devolucion, compra, delta, ant, nuevo, usuario, dispositivo, motivo, clave
		ok     bool
	}{
		{"VENTA con ítem", []any{f.prod, "VENTA", f.item, nil, nil, -1000, 0, -1000, f.usuario, f.caja, nil, nil}, true},
		{"VENTA sin ítem", []any{f.prod, "VENTA", nil, nil, nil, -1000, 0, -1000, f.usuario, f.caja, nil, nil}, false},
		{"VENTA con compra", []any{f.prod, "VENTA", f.item, nil, f.compra, -1000, 0, -1000, f.usuario, f.caja, nil, nil}, false},
		{"VENTA con motivo", []any{f.prod, "VENTA", f.item, nil, nil, -1000, 0, -1000, f.usuario, f.caja, "x", nil}, false},
		{"DEVOLUCION sin devolución", []any{f.prod, "DEVOLUCION", f.item, nil, nil, 1000, 0, 1000, f.usuario, f.caja, nil, nil}, false},
		{"DEVOLUCION sin ítem", []any{f.prod, "DEVOLUCION", nil, f.devolucion, nil, 1000, 0, 1000, f.usuario, f.caja, nil, nil}, false},
		{"COMPRA sin compra", []any{f.prod, "COMPRA", nil, nil, nil, 1000, 0, 1000, f.usuario, f.caja, nil, nil}, false},
		{"COMPRA con ítem de venta", []any{f.prod, "COMPRA", f.item, nil, f.compra, 1000, 0, 1000, f.usuario, f.caja, nil, nil}, false},
		{"AJUSTE sin motivo", []any{f.prod, "AJUSTE", nil, nil, nil, 1000, 0, 1000, f.usuario, f.caja, nil, "k-1"}, false},
		{"AJUSTE con motivo vacío", []any{f.prod, "AJUSTE", nil, nil, nil, 1000, 0, 1000, f.usuario, f.caja, "", "k-1"}, false},
		{"AJUSTE con motivo de 201 letras", []any{f.prod, "AJUSTE", nil, nil, nil, 1000, 0, 1000, f.usuario, f.caja, mot200 + "ñ", "k-1"}, false},
		{"AJUSTE sin clave", []any{f.prod, "AJUSTE", nil, nil, nil, 1000, 0, 1000, f.usuario, f.caja, "Conteo", nil}, false},
		{"AJUSTE con ítem de venta", []any{f.prod, "AJUSTE", f.item, nil, nil, 1000, 0, 1000, f.usuario, f.caja, "Conteo", "k-1"}, false},
		{"tipo desconocido", []any{f.prod, "MERMA", nil, nil, nil, 1000, 0, 1000, f.usuario, f.caja, "Conteo", "k-1"}, false},
		{"tipo en minúsculas", []any{f.prod, "venta", f.item, nil, nil, -1000, 0, -1000, f.usuario, f.caja, nil, nil}, false},
		{"producto inexistente", []any{int64(9999), "AJUSTE", nil, nil, nil, 1000, 0, 1000, f.usuario, f.caja, "Conteo", "k-1"}, false},
		{"usuario inexistente", []any{f.prod, "AJUSTE", nil, nil, nil, 1000, 0, 1000, int64(9999), f.caja, "Conteo", "k-1"}, false},
		{"dispositivo inexistente", []any{f.prod, "AJUSTE", nil, nil, nil, 1000, 0, 1000, f.usuario, int64(9999), "Conteo", "k-1"}, false},
		{"dispositivo nulo permitido", []any{f.prod, "AJUSTE", nil, nil, nil, 1000, 0, 1000, f.usuario, nil, "Conteo", "k-2"}, true},
		{"AJUSTE con motivo de 200 letras", []any{f.prod, "AJUSTE", nil, nil, nil, 1000, 1000, 2000, f.usuario, f.caja, mot200, "k-3"}, true},
	}
	for _, c := range casos {
		args := append(append([]any{}, c.args...), ahora)
		err := exec(t, f.b, insMovStock, args...)
		switch {
		case c.ok && err != nil:
			t.Errorf("%s: rechazó un movimiento válido: %v", c.nombre, err)
		case !c.ok && err == nil:
			t.Errorf("%s: aceptó un movimiento inválido", c.nombre)
		}
		if c.ok && err == nil && c.nombre == "VENTA con ítem" {
			// El resto de los casos válidos parten de saldo conocido: se reinicia el encadenado.
			f.encadenarDesdeCero(t)
		}
	}
}

// encadenarDesdeCero deja el producto en saldo 0 con un movimiento compensatorio, para que los
// casos siguientes (anterior = 0) partan de un saldo conocido.
func (f fixtureStock) encadenarDesdeCero(t *testing.T) {
	t.Helper()
	f.debeMover(t, "AJUSTE", -f.saldo(t, f.prod), "k-reinicio")
}

// RF-19 @PC-6: ningún UPDATE producto del código toca stock_milesimas, y ejecutarlos no cambia el saldo.
func TestMigracionStock_UpdatesDeProductoNoTocanStock(t *testing.T) {
	// 1) Ningún SQL de producto del catálogo menciona el saldo salvo lecturas.
	archivos, err := filepath.Glob("../internal/catalogo/adaptadores/sqlite/*.go")
	if err != nil || len(archivos) == 0 {
		t.Fatalf("no encontré los adaptadores del catálogo: %v", err)
	}
	upd := regexp.MustCompile("(?is)UPDATE\\s+producto\\s+SET[^`\"]*")
	var vistos int
	for _, a := range archivos {
		if strings.HasSuffix(a, "_test.go") || filepath.Base(a) == "stock.go" {
			continue
		}
		raw, err := os.ReadFile(a)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range upd.FindAllString(string(raw), -1) {
			vistos++
			if strings.Contains(strings.ToLower(m), "stock_milesimas") {
				t.Errorf("%s: un UPDATE de producto toca stock_milesimas: %.80s…", filepath.Base(a), m)
			}
		}
	}
	if vistos < 4 {
		t.Errorf("vi %d UPDATE producto en el catálogo; el repaso no está leyendo los adaptadores", vistos)
	}

	// 2) Los equivalentes (modificar, baja, reactivar, precios, proveedor, foto) dejan el saldo igual.
	f := nuevoFixtureStock(t)
	debeAndar(t, f.b, "UPDATE producto SET controla_stock = 1 WHERE id = ?", f.prod)
	f.debeMover(t, "COMPRA", 36000, "")
	for nombre, q := range map[string]string{
		"modificar": `UPDATE producto SET referencia = '9001', nombre = 'Coca 2.25', marca = 'Coca', categoria_id = categoria_id,
			proveedor_id = NULL, tipo = 'NORMAL', codigo_generico = NULL, plu = NULL, costo_centavos = 95000, costo_real = 1,
			precio_venta_centavos = 160000, precio_kg_centavos = NULL, margen_estimado_pb = NULL,
			precio_actualizado_en = '2026-11-30T12:00:00.000Z', updated_at = '2026-11-30T12:00:00.000Z' WHERE id = ?`,
		"baja":       "UPDATE producto SET activo = 0, deleted_at = '2026-11-30T12:00:00.000Z', updated_at = '2026-11-30T12:00:00.000Z' WHERE id = ?",
		"reactivar":  "UPDATE producto SET activo = 1, deleted_at = NULL, updated_at = '2026-12-01T12:00:00.000Z' WHERE id = ?",
		"precios":    "UPDATE producto SET precio_venta_centavos = 170000, costo_centavos = 99000, updated_at = '2026-12-02T12:00:00.000Z' WHERE id = ?",
		"proveedor":  "UPDATE producto SET proveedor_id = NULL, updated_at = '2026-12-03T12:00:00.000Z' WHERE id = ?",
		"marca":      "UPDATE producto SET controla_stock = 0 WHERE id = ?",
		"marca otra": "UPDATE producto SET controla_stock = 1 WHERE id = ?",
	} {
		if err := exec(t, f.b, q, f.prod); err != nil {
			t.Errorf("%s: el UPDATE se rechazó: %v", nombre, err)
		}
		if got := f.saldo(t, f.prod); got != 36000 {
			t.Errorf("%s: saldo = %d; quiero 36000", nombre, got)
		}
	}
}
