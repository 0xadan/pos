// RF-90, RF-43, RNF-14 (T-PC6-03, migración 0051): compra.pedido_id y
// pago_pendiente_proveedor.
package migrations_test

import (
	"database/sql"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

const insCompraPedido = `INSERT INTO compra (proveedor_id, usuario_id, fecha, numero_comprobante, total_centavos, origen, clave_solicitud, created_at, pedido_id)
	VALUES (?, ?, '2026-11-29', NULL, 0, 'MANUAL', ?, ?, ?)`

const insPagoPend = `INSERT INTO pago_pendiente_proveedor
	(proveedor_id, usuario_id, concepto, monto_centavos, vence, estado, cerrado_por_usuario_id, cerrado_en, clave_solicitud, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

// RF-90 CP-71 @PC-6 HU-14 "Faltantes al recibir la compra": el vínculo compra-pedido.
func TestMigracion0049_CompraPedido(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 51 AND nombre = '0051_agenda_proveedores.sql'"); n != 1 {
		t.Fatal("falta 0051_agenda_proveedores.sql")
	}
	prov := nuevoProveedor(t, b, "Distribuidora Sur")
	otroProv := nuevoProveedor(t, b, "Mayorista Norte")
	usuario := nuevoUsuario(t, b)

	// Compras viejas: pedido_id nulo, y la columna existe y admite NULL.
	vieja := debeAndar(t, b, insCompraPedido, prov, usuario, "k-vieja", ahora, nil)
	if n := contar(t, b, "SELECT count(*) FROM compra WHERE id = ? AND pedido_id IS NULL", vieja); n != 1 {
		t.Error("una compra sin pedido tiene que quedar con pedido_id nulo")
	}
	if n := contar(t, b, "SELECT count(*) FROM pragma_table_info('compra') WHERE name = 'pedido_id' AND \"notnull\" = 0"); n != 1 {
		t.Error("compra.pedido_id tiene que existir y ser nullable")
	}
	if n := contar(t, b, "SELECT count(*) FROM pragma_index_list('compra') WHERE name = 'compra_pedido' AND partial = 1"); n != 1 {
		t.Error("falta el índice parcial compra_pedido")
	}

	// El trigger valida el pedido al insertar la compra.
	borr := borrador(t, b, prov, usuario)
	env := debeAndar(t, b, insPedido, prov, usuario, "ENVIADO", "hola", ahora, nil, ahora, ahora)
	envOtro := debeAndar(t, b, insPedido, otroProv, usuario, "ENVIADO", "hola", ahora, nil, ahora, ahora)
	rec := debeAndar(t, b, insPedido, prov, usuario, "RECIBIDO", "hola", ahora, luego, ahora, ahora)
	anu := debeAndar(t, b, insPedido, prov, usuario, "ANULADO", "hola", ahora, luego, ahora, ahora)
	for nombre, pedido := range map[string]any{
		"BORRADOR":           borr,
		"RECIBIDO":           rec,
		"ANULADO":            anu,
		"otro proveedor":     envOtro,
		"pedido inexistente": int64(9999),
	} {
		if err := exec(t, b, insCompraPedido, prov, usuario, "k-"+nombre, ahora, pedido); err == nil {
			t.Errorf("aceptó una compra con pedido %s", nombre)
		}
	}
	c1 := debeAndar(t, b, insCompraPedido, prov, usuario, "k-ok-1", ahora, env)
	// Entregas parciales: varias compras al mismo pedido ENVIADO.
	debeAndar(t, b, insCompraPedido, prov, usuario, "k-ok-2", ahora, env)
	if n := contar(t, b, "SELECT count(*) FROM compra WHERE pedido_id = ?", env); n != 2 {
		t.Errorf("compras del pedido = %d; quiero 2", n)
	}

	// compra sigue de solo agregado: el vínculo no se cambia ni se borra.
	for nombre, q := range map[string]string{
		"cambiar pedido_id": "UPDATE compra SET pedido_id = NULL WHERE id = ?",
		"delete":            "DELETE FROM compra WHERE id = ?",
	} {
		if err := exec(t, b, q, c1); err == nil {
			t.Errorf("compra: %s se pudo", nombre)
		}
	}
	if err := exec(t, b, "UPDATE compra SET pedido_id = ? WHERE id = ?", env, vieja); err == nil {
		t.Error("se vinculó una compra vieja a un pedido después de guardarla")
	}

	// Anular un pedido con compras lo rechaza el trigger; RECIBIDO sí; sin compras se puede anular.
	if err := exec(t, b, "UPDATE pedido_proveedor SET estado = 'ANULADO', cerrado_en = ? WHERE id = ?", luego, env); err == nil {
		t.Error("anuló un pedido con compras")
	}
	if n := contar(t, b, "SELECT count(*) FROM pedido_proveedor WHERE id = ? AND estado = 'ENVIADO'", env); n != 1 {
		t.Error("el pedido con compras cambió de estado")
	}
	sinCompras := debeAndar(t, b, insPedido, prov, usuario, "ENVIADO", "hola", ahora, nil, ahora, ahora)
	debeAndar(t, b, "UPDATE pedido_proveedor SET estado = 'ANULADO', cerrado_en = ?, updated_at = ? WHERE id = ?", luego, luego, sinCompras)
	debeAndar(t, b, "UPDATE pedido_proveedor SET estado = 'RECIBIDO', cerrado_en = ?, updated_at = ? WHERE id = ?", luego, luego, env)
	// Con el pedido ya cerrado no entran más compras.
	if err := exec(t, b, insCompraPedido, prov, usuario, "k-tarde", ahora, env); err == nil {
		t.Error("aceptó una compra para un pedido RECIBIDO")
	}
}

// RF-43 RNF-14: pago_pendiente_proveedor.
func TestMigracion0049_PagosPendientes(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	prov := nuevoProveedor(t, b, "Distribuidora Sur")
	usuario := nuevoUsuario(t, b)
	if n := contar(t, b, "SELECT count(*) FROM pragma_table_list WHERE name = 'pago_pendiente_proveedor' AND strict = 1"); n != 1 {
		t.Fatal("pago_pendiente_proveedor no existe o no es STRICT")
	}

	// CHECKs.
	invalidos := map[string][]any{
		"concepto vacío":          {prov, usuario, "", 15000000, "2026-12-17", "PENDIENTE", nil, nil, "c1", ahora},
		"concepto de 121":         {prov, usuario, strings.Repeat("a", 121), 15000000, "2026-12-17", "PENDIENTE", nil, nil, "c2", ahora},
		"monto 0":                 {prov, usuario, "Factura", 0, "2026-12-17", "PENDIENTE", nil, nil, "c3", ahora},
		"monto negativo":          {prov, usuario, "Factura", -1, "2026-12-17", "PENDIENTE", nil, nil, "c4", ahora},
		"monto sobre el máximo":   {prov, usuario, "Factura", 10_000_000_001, "2026-12-17", "PENDIENTE", nil, nil, "c5", ahora},
		"vence con formato malo":  {prov, usuario, "Factura", 1000, "17/12/2026", "PENDIENTE", nil, nil, "c6", ahora},
		"estado inventado":        {prov, usuario, "Factura", 1000, "2026-12-17", "VENCIDO", nil, nil, "c7", ahora},
		"PENDIENTE con cierre":    {prov, usuario, "Factura", 1000, "2026-12-17", "PENDIENTE", usuario, ahora, "c8", ahora},
		"PAGADO sin cierre":       {prov, usuario, "Factura", 1000, "2026-12-17", "PAGADO", nil, nil, "c9", ahora},
		"PAGADO sin quién":        {prov, usuario, "Factura", 1000, "2026-12-17", "PAGADO", nil, ahora, "c10", ahora},
		"ANULADO sin fecha":       {prov, usuario, "Factura", 1000, "2026-12-17", "ANULADO", usuario, nil, "c11", ahora},
		"proveedor inexistente":   {9999, usuario, "Factura", 1000, "2026-12-17", "PENDIENTE", nil, nil, "c12", ahora},
		"usuario inexistente":     {prov, 9999, "Factura", 1000, "2026-12-17", "PENDIENTE", nil, nil, "c13", ahora},
		"clave vacía":             {prov, usuario, "Factura", 1000, "2026-12-17", "PENDIENTE", nil, nil, "", ahora},
		"created_at mal formado":  {prov, usuario, "Factura", 1000, "2026-12-17", "PENDIENTE", nil, nil, "c14", "2026-11-29"},
		"monto como texto STRICT": {prov, usuario, "Factura", "mucho", "2026-12-17", "PENDIENTE", nil, nil, "c15", ahora},
	}
	for nombre, args := range invalidos {
		if err := exec(t, b, insPagoPend, args...); err == nil {
			t.Errorf("%s: aceptó el pago pendiente", nombre)
		}
	}

	// Válidos: $ 150.000,00 el del documento; el tope exacto; finales con cierre completo.
	p := debeAndar(t, b, insPagoPend, prov, usuario, "Factura 0001-123", 15_000_000, "2026-12-17", "PENDIENTE", nil, nil, "ok-1", ahora)
	debeAndar(t, b, insPagoPend, prov, usuario, "Tope", 10_000_000_000, "2026-12-17", "PENDIENTE", nil, nil, "ok-2", ahora)
	debeAndar(t, b, insPagoPend, prov, usuario, "Ya pagado", 1000, "2026-12-17", "PAGADO", usuario, luego, "ok-3", ahora)
	if err := exec(t, b, insPagoPend, prov, usuario, "Otra", 1000, "2026-12-17", "PENDIENTE", nil, nil, "ok-1", ahora); err == nil {
		t.Error("aceptó dos pagos con la misma clave_solicitud")
	}

	// Transiciones: solo PENDIENTE→PAGADO|ANULADO y solo cambian estado y cierre.
	for nombre, q := range map[string]string{
		"cambiar monto":         "UPDATE pago_pendiente_proveedor SET monto_centavos = 1 WHERE id = ?",
		"cambiar vence":         "UPDATE pago_pendiente_proveedor SET vence = '2026-12-31' WHERE id = ?",
		"cambiar concepto":      "UPDATE pago_pendiente_proveedor SET concepto = 'otro' WHERE id = ?",
		"cambiar proveedor":     "UPDATE pago_pendiente_proveedor SET proveedor_id = proveedor_id + 1 WHERE id = ?",
		"cambiar clave":         "UPDATE pago_pendiente_proveedor SET clave_solicitud = 'nueva' WHERE id = ?",
		"cerrar sin estado":     "UPDATE pago_pendiente_proveedor SET cerrado_en = '" + luego + "' WHERE id = ?",
		"borrar":                "DELETE FROM pago_pendiente_proveedor WHERE id = ?",
		"pagar y cambiar monto": "UPDATE pago_pendiente_proveedor SET estado = 'PAGADO', monto_centavos = 1, cerrado_por_usuario_id = " + itoa(usuario) + ", cerrado_en = '" + luego + "' WHERE id = ?",
	} {
		if err := exec(t, b, q, p); err == nil {
			t.Errorf("PENDIENTE: %s se pudo", nombre)
		}
	}
	debeAndar(t, b, "UPDATE pago_pendiente_proveedor SET estado = 'PAGADO', cerrado_por_usuario_id = ?, cerrado_en = ? WHERE id = ?", usuario, luego, p)
	// PAGADO es final: ni anular, ni volver, ni tocar nada.
	for nombre, q := range map[string]string{
		"anular":      "UPDATE pago_pendiente_proveedor SET estado = 'ANULADO' WHERE id = ?",
		"volver":      "UPDATE pago_pendiente_proveedor SET estado = 'PENDIENTE', cerrado_por_usuario_id = NULL, cerrado_en = NULL WHERE id = ?",
		"cerrado_en":  "UPDATE pago_pendiente_proveedor SET cerrado_en = '2026-11-29T12:00:09.000Z' WHERE id = ?",
		"delete":      "DELETE FROM pago_pendiente_proveedor WHERE id = ?",
		"monto final": "UPDATE pago_pendiente_proveedor SET monto_centavos = 2 WHERE id = ?",
	} {
		if err := exec(t, b, q, p); err == nil {
			t.Errorf("PAGADO: %s se pudo", nombre)
		}
	}
	a := debeAndar(t, b, insPagoPend, prov, usuario, "A anular", 500, "2026-12-18", "PENDIENTE", nil, nil, "ok-4", ahora)
	debeAndar(t, b, "UPDATE pago_pendiente_proveedor SET estado = 'ANULADO', cerrado_por_usuario_id = ?, cerrado_en = ? WHERE id = ?", usuario, luego, a)
	if err := exec(t, b, "UPDATE pago_pendiente_proveedor SET estado = 'PAGADO' WHERE id = ?", a); err == nil {
		t.Error("un ANULADO pasó a PAGADO")
	}

	// Sin recursive_triggers: INSERT OR REPLACE no reemplaza un pago.
	otra, err := sql.Open("sqlite", (&url.URL{Scheme: "file", OmitHost: true, Path: ruta}).String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = otra.Close() })
	if _, err := otra.ExecContext(t.Context(), `INSERT OR REPLACE INTO pago_pendiente_proveedor
		(id, proveedor_id, usuario_id, concepto, monto_centavos, vence, estado, clave_solicitud, created_at)
		VALUES (?, ?, ?, 'x', 1, '2026-12-17', 'PENDIENTE', 'otra-clave', ?)`, p, prov, usuario, ahora); err == nil {
		t.Error("INSERT OR REPLACE reemplazó un pago pendiente")
	}
	if _, err := otra.ExecContext(t.Context(), `INSERT OR REPLACE INTO pago_pendiente_proveedor
		(proveedor_id, usuario_id, concepto, monto_centavos, vence, estado, clave_solicitud, created_at)
		VALUES (?, ?, 'x', 1, '2026-12-17', 'PENDIENTE', 'ok-1', ?)`, prov, usuario, ahora); err == nil {
		t.Error("INSERT OR REPLACE reemplazó por clave_solicitud")
	}
	if n := contar(t, b, "SELECT count(*) FROM pago_pendiente_proveedor WHERE id = ? AND monto_centavos = 15000000 AND estado = 'PAGADO'", p); n != 1 {
		t.Error("el pago pendiente cambió")
	}
}
