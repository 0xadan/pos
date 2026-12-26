// RF-90, RNF-14, CP-97 (T-NUE-138, propuesta 0136, ADR 0129): compra_pedido_cambio, el pedido vigente de una compra
// y la vuelta de RECIBIDO a ENVIADO.
package migrations_test

import "testing"

const insPedidoCambio = "INSERT INTO compra_pedido_cambio (compra_id, pedido_id, usuario_id, created_at) VALUES (?, ?, ?, ?)"

const recibirPedido = "UPDATE pedido_proveedor SET estado = 'RECIBIDO', cerrado_en = ?, updated_at = ? WHERE id = ?"
const reabrirPedido = "UPDATE pedido_proveedor SET estado = 'ENVIADO', cerrado_en = NULL, updated_at = ? WHERE id = ?"

func TestMigracion_CompraPedidoCambio(t *testing.T) {
	b := abrir(t)
	prov, usuario := nuevoProveedor(t, b, "Distribuidora Sur"), nuevoUsuario(t, b)
	prod, err := insertarProducto(t, b, map[string]any{"nombre": "Yerba 1kg"})
	if err != nil {
		t.Fatal(err)
	}
	enviado := func(prov int64) int64 {
		p := borrador(t, b, prov, usuario)
		debeAndar(t, b, insPedidoItem, p, prod, 12000, 1, nil, ahora)
		debeAndar(t, b, "UPDATE pedido_proveedor SET estado = 'ENVIADO', texto_enviado = 'x', enviado_en = ? WHERE id = ?", ahora, p)
		return p
	}
	compraDe := func(clave string, cantidad int64, pedido any) int64 {
		c := debeAndar(t, b, insCompraPedido, prov, usuario, clave, ahora, pedido)
		debeAndar(t, b, `INSERT INTO compra_item (compra_id, producto_id, descripcion, cantidad_milesimas, unidades_por_pack,
			costo_unitario_centavos, created_at) VALUES (?, ?, 'Yerba', ?, 1, 100, ?)`, c, prod, cantidad, ahora)
		return c
	}
	vigente := func(compra int64, pedido any) {
		t.Helper()
		if n := contar(t, b, "SELECT count(*) FROM compra_pedido_vigente WHERE compra_id = ? AND pedido_id IS ?", compra, pedido); n != 1 {
			t.Errorf("el pedido vigente de la compra %d no es %v", compra, pedido)
		}
		if n := contar(t, b, "SELECT count(*) FROM compra_pedido_vigente WHERE compra_id = ?", compra); n != 1 {
			t.Errorf("la compra %d tiene %d pedidos vigentes", compra, n)
		}
	}
	noAnda := func(que, q string, args ...any) {
		t.Helper()
		if err := exec(t, b, q, args...); err == nil {
			t.Errorf("%s: se pudo", que)
		}
	}
	p1, p2, otro := enviado(prov), enviado(prov), enviado(nuevoProveedor(t, b, "Mayorista Norte"))
	recibido, anulado, borr := enviado(prov), enviado(prov), borrador(t, b, prov, usuario)
	debeAndar(t, b, recibirPedido, luego, luego, recibido)
	debeAndar(t, b, "UPDATE pedido_proveedor SET estado = 'ANULADO', cerrado_en = ? WHERE id = ?", luego, anulado)
	c, suelta, mala := compraDe("k-1", 12000, p1), compraDe("k-2", 12000, nil), compraDe("k-3", 12000, p2)
	vigente(c, p1)
	vigente(suelta, nil)
	debeAndar(t, b, "INSERT INTO compra_anulacion (compra_id, usuario_id, created_at) VALUES (?, ?, ?)", mala, usuario, ahora)

	for que, args := range map[string][]any{
		"otro proveedor": {c, otro, usuario, ahora}, "recibido": {c, recibido, usuario, ahora}, "anulado": {c, anulado, usuario, ahora},
		"borrador": {c, borr, usuario, ahora}, "inexistente": {c, 9999, usuario, ahora}, "compra anulada": {mala, nil, usuario, ahora},
		"compra inexistente": {9999, p1, usuario, ahora}, "el mismo pedido": {c, p1, usuario, ahora}, "sin pedido, igual": {suelta, nil, usuario, ahora},
		"fecha mal formada": {c, p2, usuario, "2026-12-25"}, "usuario inexistente": {c, p2, 9999, ahora},
	} {
		noAnda(que, insPedidoCambio, args...)
	}

	// Un recibido no se reabre sin haberle sacado una compra, aunque le falte todo.
	noAnda("reabrir sin sacarle nada", reabrirPedido, luego, recibido)
	noAnda("reabrir un anulado", reabrirPedido, luego, anulado)

	debeAndar(t, b, recibirPedido, luego, luego, p1)
	noAnda("reabrir con la compra puesta", reabrirPedido, luego, p1)
	cambio := debeAndar(t, b, insPedidoCambio, c, p2, usuario, ahora)
	vigente(c, p2)
	noAnda("reabrir y tocar lo enviado", "UPDATE pedido_proveedor SET estado = 'ENVIADO', cerrado_en = NULL, texto_enviado = 'y' WHERE id = ?", p1)
	debeAndar(t, b, reabrirPedido, luego, p1)

	// Anular mira el pedido vigente.
	noAnda("anular el que recibió la compra", "UPDATE pedido_proveedor SET estado = 'ANULADO', cerrado_en = ? WHERE id = ?", luego, p2)
	debeAndar(t, b, insPedidoCambio, c, nil, usuario, ahora)
	vigente(c, nil)
	debeAndar(t, b, insPedidoCambio, c, p2, usuario, ahora)
	vigente(c, p2)
	debeAndar(t, b, "UPDATE pedido_proveedor SET estado = 'ANULADO', cerrado_en = ? WHERE id = ?", luego, p1)

	// Sin faltantes no se reabre: a p2 le sacan una compra pero otra lo cubre.
	debeAndar(t, b, insPedidoCambio, suelta, p2, usuario, ahora)
	debeAndar(t, b, recibirPedido, luego, luego, p2)
	debeAndar(t, b, insPedidoCambio, c, nil, usuario, ahora)
	noAnda("reabrir sin faltantes", reabrirPedido, luego, p2)

	// Solo agregado.
	noAnda("editar", "UPDATE compra_pedido_cambio SET pedido_id = NULL WHERE id = ?", cambio)
	noAnda("borrar", "DELETE FROM compra_pedido_cambio WHERE id = ?", cambio)
	noAnda("reemplazar", "INSERT OR REPLACE INTO compra_pedido_cambio (id, compra_id, pedido_id, usuario_id, created_at) VALUES (?, ?, NULL, ?, ?)",
		cambio, suelta, usuario, ahora)
}
