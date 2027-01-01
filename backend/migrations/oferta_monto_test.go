// T-NUE-160 (tanda 2a), migración 0150: monto_minimo_centavos en «oferta», la regla y la pausa en item_venta, y la
// marca item_venta_monto (solo agregado). RF-14, RN-18, RN-31, documento maestro 7.2.
package migrations_test

import (
	"path/filepath"
	"slices"
	"testing"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

func TestMigracion0150_OfertaMonto(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, migracionesAntesDe(t, "0150"))
	if err != nil {
		t.Fatal(err)
	}
	usuario, disp := nuevoUsuario(t, b), cajaPC(t, b)
	turno := nuevoTurno(t, b, usuario, disp, 0, ahora)
	prod, rubro := productoNormalDePrueba(t, b)
	venta := nuevaVenta(t, b, 1, turno, usuario, disp, "EnCurso")
	vieja := nuevoItemVenta(t, b, venta, prod, rubro)
	precio := debeAndar(t, b, `INSERT INTO oferta (titulo, tipo, estado, origen, precio_centavos, margen_minimo_pb,
		vigencia_desde, vigencia_hasta, created_at, updated_at) VALUES ('Precio', 'PRECIO', 'ACTIVA', 'MANUAL', 100, 1500, ?, ?, ?, ?)`,
		ahora, luego, ahora, ahora)
	const ajusteViejo = `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion, cantidad_milesimas,
		unidades_por_pack, precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado,
		devuelto_milesimas, created_at, oferta_id) VALUES (?, NULL, NULL, 'AJUSTE', 'x', 1000, 1, -10, -10, 0, 0, 0, ?, ?)`
	debeAndar(t, b, ajusteViejo, venta, ahora, precio)
	consultas := []string{
		`SELECT id, venta_id, producto_id, tipo, cantidad_milesimas, precio_unitario_centavos, importe_centavos, oferta_id
			FROM item_venta ORDER BY id`,
		"SELECT id, tipo, estado, precio_centavos, descuento_pb, categoria_id FROM oferta ORDER BY id",
	}
	antes := map[string][]string{}
	for _, q := range consultas {
		antes[q] = filasDe(t, b, q)
	}
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b, err = db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatalf("migrar: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	for _, q := range consultas {
		if despues := filasDe(t, b, q); !slices.Equal(antes[q], despues) {
			t.Errorf("%s cambió:\nantes   %v\ndespués %v", q, antes[q], despues)
		}
	}
	if n := contar(t, b, `SELECT count(*) FROM item_venta WHERE monto_minimo_centavos IS NULL AND monto_descuento_pb IS NULL
		AND en_pausa = 0`); n != 2 {
		t.Errorf("renglones viejos sin regla ni pausa = %d; quiero 2", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM oferta WHERE monto_minimo_centavos IS NULL"); n != 1 {
		t.Errorf("ofertas viejas sin monto = %d; quiero 1", n)
	}
	if rotas := filasDe(t, b, "PRAGMA foreign_key_check"); len(rotas) != 0 {
		t.Errorf("claves foráneas rotas: %v", rotas)
	}

	// oferta.monto_minimo_centavos: siempre en MONTO, mayor que 0, y solo ahí.
	const alta = `INSERT INTO oferta (titulo, tipo, estado, origen, precio_centavos, descuento_pb, margen_minimo_pb,
		vigencia_desde, vigencia_hasta, created_at, updated_at, monto_minimo_centavos)
		VALUES ('x', ?, 'ACTIVA', 'MANUAL', ?, ?, 1000, ?, ?, ?, ?, ?)`
	for nombre, v := range map[string][]any{
		"monto sin importe":     {"MONTO", nil, 500, nil},
		"monto en 0":            {"MONTO", nil, 500, 0},
		"monto negativo":        {"MONTO", nil, 500, -1},
		"de precio con importe": {"PRECIO", 100, nil, 3_000_000},
	} {
		if exec(t, b, alta, v[0], v[1], v[2], ahora, luego, ahora, ahora, v[3]) == nil {
			t.Errorf("%s: la base lo aceptó", nombre)
		}
	}
	monto := debeAndar(t, b, alta, "MONTO", nil, 500, ahora, luego, ahora, ahora, 3_000_000)

	// item_venta: la regla va entera, solo en un AJUSTE con oferta.
	const ajuste = `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion, cantidad_milesimas,
		unidades_por_pack, precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado,
		devuelto_milesimas, created_at, oferta_id, monto_minimo_centavos, monto_descuento_pb, en_pausa)
		VALUES (?, NULL, NULL, 'AJUSTE', 'x', ?, 1, -10, ?, 0, 0, 0, ?, ?, ?, ?, ?)`
	conRegla := debeAndar(t, b, ajuste, venta, 1000, -10, ahora, monto, 3_000_000, 500, 0)
	pausado := debeAndar(t, b, ajuste, venta, 0, 0, ahora, nil, nil, nil, 1)
	for nombre, v := range map[string][]any{
		"solo el importe":         {venta, 1000, -10, ahora, monto, 3_000_000, nil, 0},
		"solo el porcentaje":      {venta, 1000, -10, ahora, monto, nil, 500, 0},
		"regla sin oferta":        {venta, 1000, -10, ahora, nil, 3_000_000, 500, 0},
		"en pausa con oferta":     {venta, 0, 0, ahora, monto, nil, nil, 1},
		"en pausa con importe":    {venta, 0, -10, ahora, nil, nil, nil, 1},
		"en pausa con cantidad":   {venta, 1000, 0, ahora, nil, nil, nil, 1},
		"en_pausa fuera de rango": {venta, 0, 0, ahora, nil, nil, nil, 2},
	} {
		if exec(t, b, ajuste, v...) == nil {
			t.Errorf("%s: la base lo aceptó", nombre)
		}
	}
	if exec(t, b, "UPDATE item_venta SET monto_minimo_centavos = 3000000, monto_descuento_pb = 500 WHERE id = ?", vieja) == nil {
		t.Error("la regla se puso en un renglón de producto")
	}
	for _, q := range []string{
		"UPDATE item_venta SET monto_minimo_centavos = 1 WHERE id = ?",
		"UPDATE item_venta SET monto_descuento_pb = 1 WHERE id = ?",
	} {
		if exec(t, b, q, conRegla) == nil {
			t.Errorf("%s: la regla se pudo cambiar", q)
		}
	}
	// Con la venta abierta la pausa va y viene.
	debeAndar(t, b, "UPDATE item_venta SET en_pausa = 0, cantidad_milesimas = 1000, importe_centavos = -10 WHERE id = ?", pausado)
	debeAndar(t, b, "UPDATE item_venta SET en_pausa = 1, cantidad_milesimas = 0, importe_centavos = 0 WHERE id = ?", pausado)

	// item_venta_monto: STRICT, una por renglón y oferta, solo de una MONTO y solo agregado.
	if n := contar(t, b, "SELECT strict FROM pragma_table_list WHERE name = 'item_venta_monto'"); n != 1 {
		t.Errorf("item_venta_monto no es STRICT")
	}
	const marca = "INSERT INTO item_venta_monto (item_venta_id, oferta_id, created_at) VALUES (?, ?, ?)"
	debeAndar(t, b, marca, vieja, monto, ahora)
	for nombre, v := range map[string][]any{
		"repetida":            {vieja, monto, ahora},
		"de una de precio":    {vieja, precio, ahora},
		"oferta inexistente":  {vieja, 9999, ahora},
		"renglón inexistente": {9999, monto, ahora},
	} {
		if exec(t, b, marca, v...) == nil {
			t.Errorf("%s: la base lo aceptó", nombre)
		}
	}
	for nombre, q := range map[string]string{
		"cambiar":    "UPDATE item_venta_monto SET created_at = created_at",
		"borrar":     "DELETE FROM item_venta_monto",
		"reemplazar": "INSERT OR REPLACE INTO item_venta_monto SELECT * FROM item_venta_monto",
	} {
		if exec(t, b, q) == nil {
			t.Errorf("%s: la base lo aceptó", nombre)
		}
	}

	// Cobrada la venta, la pausa no cambia.
	debeAndar(t, b, "UPDATE venta SET estado = 'Confirmada' WHERE id = ?", venta)
	if exec(t, b, "UPDATE item_venta SET en_pausa = 0 WHERE id = ?", pausado) == nil {
		t.Error("en_pausa cambió con la venta confirmada")
	}
}
