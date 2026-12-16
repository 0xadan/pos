// RF-90, CP-70, RNF-14 (T-PC6-02, migración 0046): pedido_proveedor y pedido_proveedor_item.
// BORRADOR editable; desde ENVIADO solo agregado; ENVIADO abre a RECIBIDO|ANULADO (T-PC6-03).
package migrations_test

import (
	"database/sql"
	"net/url"
	"path/filepath"
	"testing"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

const insPedido = `INSERT INTO pedido_proveedor (proveedor_id, usuario_id, estado, incluye_costos, texto_enviado, enviado_en, cerrado_en, created_at, updated_at)
	VALUES (?, ?, ?, 0, ?, ?, ?, ?, ?)`

const insPedidoItem = `INSERT INTO pedido_proveedor_item (pedido_id, producto_id, descripcion, cantidad_milesimas, unidades_por_pack, cantidad_sugerida_milesimas, created_at)
	VALUES (?, ?, 'Yerba', ?, ?, ?, ?)`

func borrador(t *testing.T, b *db.Base, prov, usuario int64) int64 {
	t.Helper()
	return debeAndar(t, b, insPedido, prov, usuario, "BORRADOR", nil, nil, nil, ahora, ahora)
}

func TestMigracion0046_ChecksEInmutabilidad(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 46 AND nombre = '0046_pedidos_proveedor.sql'"); n != 1 {
		t.Fatal("falta 0046_pedidos_proveedor.sql")
	}
	prov := nuevoProveedor(t, b, "Distribuidora Sur")
	usuario := nuevoUsuario(t, b)
	prod, err := insertarProducto(t, b, nil)
	if err != nil {
		t.Fatal(err)
	}

	// CHECKs de cabecera por estado.
	for nombre, args := range map[string][]any{
		"BORRADOR con texto":      {prov, usuario, "BORRADOR", "hola", nil, nil, ahora, ahora},
		"BORRADOR con enviado_en": {prov, usuario, "BORRADOR", nil, ahora, nil, ahora, ahora},
		"ENVIADO sin texto":       {prov, usuario, "ENVIADO", nil, ahora, nil, ahora, ahora},
		"ENVIADO texto vacío":     {prov, usuario, "ENVIADO", "", ahora, nil, ahora, ahora},
		"ENVIADO sin enviado_en":  {prov, usuario, "ENVIADO", "hola", nil, nil, ahora, ahora},
		"ENVIADO con cerrado_en":  {prov, usuario, "ENVIADO", "hola", ahora, ahora, ahora, ahora},
		"RECIBIDO sin cerrado_en": {prov, usuario, "RECIBIDO", "hola", ahora, nil, ahora, ahora},
		"estado inventado":        {prov, usuario, "PENDIENTE", nil, nil, nil, ahora, ahora},
		"proveedor inexistente":   {9999, usuario, "BORRADOR", nil, nil, nil, ahora, ahora},
		"fecha con formato malo":  {prov, usuario, "BORRADOR", nil, nil, nil, "2026-11-29", ahora},
		"usuario inexistente":     {prov, 9999, "BORRADOR", nil, nil, nil, ahora, ahora},
		"ANULADO sin enviado_en":  {prov, usuario, "ANULADO", "hola", nil, ahora, ahora, ahora},
	} {
		if err := exec(t, b, insPedido, args...); err == nil {
			t.Errorf("%s: aceptó el pedido", nombre)
		}
	}
	debeAndar(t, b, insPedido, prov, usuario, "ENVIADO", "hola", ahora, nil, ahora, ahora)
	debeAndar(t, b, insPedido, prov, usuario, "RECIBIDO", "hola", ahora, luego, ahora, ahora)

	// CHECKs de ítem.
	p1 := borrador(t, b, prov, usuario)
	for nombre, args := range map[string][]any{
		"cantidad 0":           {p1, prod, 0, 1, nil, ahora},
		"cantidad sobre tope":  {p1, prod, 1_000_000_000, 1, nil, ahora},
		"pack 0":               {p1, prod, 1000, 0, nil, ahora},
		"pack 10000":           {p1, prod, 1000, 10000, nil, ahora},
		"sugerida 0":           {p1, prod, 1000, 1, 0, ahora},
		"producto inexistente": {p1, 9999, 1000, 1, nil, ahora},
		"pedido inexistente":   {9999, prod, 1000, 1, nil, ahora},
	} {
		if err := exec(t, b, insPedidoItem, args...); err == nil {
			t.Errorf("%s: aceptó el ítem", nombre)
		}
	}
	it := debeAndar(t, b, insPedidoItem, p1, prod, 36000, 1, 24000, ahora)
	if err := exec(t, b, insPedidoItem, p1, prod, 1000, 1, nil, ahora); err == nil {
		t.Error("aceptó el mismo producto dos veces en el pedido")
	}

	// BORRADOR: se edita, pasa a ENVIADO y se descarta con sus ítems.
	debeAndar(t, b, "UPDATE pedido_proveedor_item SET cantidad_milesimas = 48000 WHERE id = ?", it)
	debeAndar(t, b, "UPDATE pedido_proveedor SET incluye_costos = 1, updated_at = ? WHERE id = ?", luego, p1)
	otro := borrador(t, b, prov, usuario)
	debeAndar(t, b, insPedidoItem, otro, prod, 1000, 1, nil, ahora)
	debeAndar(t, b, "DELETE FROM pedido_proveedor_item WHERE pedido_id = ?", otro)
	debeAndar(t, b, "DELETE FROM pedido_proveedor WHERE id = ?", otro)

	// Pasar a ENVIADO sin texto, o saltar a RECIBIDO desde BORRADOR, no se puede.
	if err := exec(t, b, "UPDATE pedido_proveedor SET estado = 'ENVIADO' WHERE id = ?", p1); err == nil {
		t.Error("BORRADOR pasó a ENVIADO sin texto ni fecha")
	}
	if err := exec(t, b, "UPDATE pedido_proveedor SET estado = 'RECIBIDO', texto_enviado = 'x', enviado_en = ?, cerrado_en = ? WHERE id = ?", luego, luego, p1); err == nil {
		t.Error("BORRADOR pasó a RECIBIDO")
	}
	if err := exec(t, b, "UPDATE pedido_proveedor SET proveedor_id = ? WHERE id = ?", nuevoProveedor(t, b, "Otro"), p1); err == nil {
		t.Error("cambió el proveedor de un borrador")
	}
	debeAndar(t, b, "UPDATE pedido_proveedor SET estado = 'ENVIADO', texto_enviado = 'Pedido', enviado_en = ?, updated_at = ? WHERE id = ?", luego, luego, p1)

	// ENVIADO inmutable.
	inmutables := map[string]string{
		"texto":        "UPDATE pedido_proveedor SET texto_enviado = 'otro' WHERE id = ?",
		"enviado_en":   "UPDATE pedido_proveedor SET enviado_en = '2026-11-29T12:00:09.000Z' WHERE id = ?",
		"usuario":      "UPDATE pedido_proveedor SET usuario_id = usuario_id + 1 WHERE id = ?",
		"costos":       "UPDATE pedido_proveedor SET incluye_costos = 0 WHERE id = ?",
		"vuelta":       "UPDATE pedido_proveedor SET estado = 'BORRADOR', texto_enviado = NULL, enviado_en = NULL WHERE id = ?",
		"mismo estado": "UPDATE pedido_proveedor SET updated_at = '2026-11-29T12:00:09.000Z' WHERE id = ?",
		"delete":       "DELETE FROM pedido_proveedor WHERE id = ?",
		"item update":  "UPDATE pedido_proveedor_item SET cantidad_milesimas = 1000 WHERE pedido_id = ?",
		"item delete":  "DELETE FROM pedido_proveedor_item WHERE pedido_id = ?",
		"item insert":  "",
	}
	prod2, err := insertarProducto(t, b, map[string]any{"nombre": "Azúcar 1 kg"})
	if err != nil {
		t.Fatal(err)
	}
	for nombre, q := range inmutables {
		if nombre == "item insert" {
			q = "INSERT INTO pedido_proveedor_item (pedido_id, producto_id, descripcion, cantidad_milesimas, unidades_por_pack, created_at) VALUES (?, " +
				itoa(prod2) + ", 'x', 1000, 1, '" + ahora + "')"
		}
		if err := exec(t, b, q, p1); err == nil {
			t.Errorf("ENVIADO: %s se pudo", nombre)
		}
	}
	// Mover un ítem de otro borrador a un ENVIADO, y de un ENVIADO a un borrador.
	b2 := borrador(t, b, prov, usuario)
	mov := debeAndar(t, b, insPedidoItem, b2, prod2, 1000, 1, nil, ahora)
	if err := exec(t, b, "UPDATE pedido_proveedor_item SET pedido_id = ? WHERE id = ?", p1, mov); err == nil {
		t.Error("movió un ítem a un pedido ENVIADO")
	}
	if err := exec(t, b, "UPDATE pedido_proveedor_item SET pedido_id = ? WHERE id = ?", b2, it); err == nil {
		t.Error("sacó un ítem de un pedido ENVIADO")
	}

	// ENVIADO abre a RECIBIDO y ANULADO (T-PC6-03), sin tocar lo enviado.
	debeAndar(t, b, "UPDATE pedido_proveedor SET estado = 'RECIBIDO', cerrado_en = ?, updated_at = ? WHERE id = ?", luego, luego, p1)
	for _, q := range []string{
		"UPDATE pedido_proveedor SET estado = 'ANULADO' WHERE id = ?",
		"UPDATE pedido_proveedor SET texto_enviado = 'x' WHERE id = ?",
		"DELETE FROM pedido_proveedor WHERE id = ?",
	} {
		if err := exec(t, b, q, p1); err == nil {
			t.Errorf("un RECIBIDO aceptó %q", q)
		}
	}
	p3 := debeAndar(t, b, insPedido, prov, usuario, "ENVIADO", "hola", ahora, nil, ahora, ahora)
	debeAndar(t, b, "UPDATE pedido_proveedor SET estado = 'ANULADO', cerrado_en = ? WHERE id = ?", luego, p3)

	// Sin recursive_triggers: INSERT OR REPLACE no borra un pedido ni un ítem.
	otraConexion, err := sql.Open("sqlite", (&url.URL{Scheme: "file", OmitHost: true, Path: ruta}).String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = otraConexion.Close() })
	var recursivos int
	if err := otraConexion.QueryRowContext(t.Context(), "PRAGMA recursive_triggers").Scan(&recursivos); err != nil || recursivos != 0 {
		t.Fatalf("recursive_triggers = %d, %v; quiero 0", recursivos, err)
	}
	if _, err := otraConexion.ExecContext(t.Context(), `INSERT OR REPLACE INTO pedido_proveedor
		(id, proveedor_id, usuario_id, estado, incluye_costos, created_at, updated_at) VALUES (?, ?, ?, 'BORRADOR', 0, ?, ?)`,
		p1, prov, usuario, ahora, ahora); err == nil {
		t.Error("INSERT OR REPLACE reemplazó un pedido")
	}
	if _, err := otraConexion.ExecContext(t.Context(), `INSERT OR REPLACE INTO pedido_proveedor_item
		(id, pedido_id, producto_id, descripcion, cantidad_milesimas, unidades_por_pack, created_at) VALUES (?, ?, ?, 'x', 1000, 1, ?)`,
		mov, b2, prod, ahora); err == nil {
		t.Error("INSERT OR REPLACE reemplazó un ítem")
	}
	if n := contar(t, b, "SELECT count(*) FROM pedido_proveedor_item WHERE id = ? AND pedido_id = ?", it, p1); n != 1 {
		t.Error("el ítem del pedido enviado cambió")
	}
}
