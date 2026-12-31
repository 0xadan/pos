// RF-98 (T-AND3-06), migración 0145: lo recibido de un pedido es de solo agregado y sus renglones son de ese pedido.
package migrations_test

import (
	"strings"
	"testing"
)

func TestMigracionRecepcionPedido(t *testing.T) {
	b := abrir(t)
	disp, usuario := cajaPC(t, b), nuevoUsuario(t, b)
	prov := nuevoProveedor(t, b, "Makro")
	prod, err := insertarProducto(t, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	ped, otro := borrador(t, b, prov, usuario), borrador(t, b, prov, usuario)
	it := debeAndar(t, b, insPedidoItem, ped, prod, 6000, 1, nil, ahora)
	itOtro := debeAndar(t, b, insPedidoItem, otro, prod, 6000, 1, nil, ahora)
	huella := strings.Repeat("a", 64)
	const insRec = `INSERT INTO pedido_recepcion (pedido_id, usuario_id, dispositivo_id, clave_solicitud, huella_solicitud, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`
	const insItem = "INSERT INTO pedido_recepcion_item (recepcion_id, item_id, esperada_milesimas, recibida_milesimas) VALUES (?, ?, ?, ?)"
	const insFoto = "INSERT INTO pedido_recepcion_foto (pedido_id, sha256, extension, usuario_id, created_at) VALUES (?, ?, ?, ?, ?)"
	if exec(t, b, insRec, ped, usuario, disp, "k1", huella, ahora) == nil {
		t.Error("se recibió un borrador")
	}
	debeAndar(t, b, "UPDATE pedido_proveedor SET estado = 'ENVIADO', texto_enviado = 'x', enviado_en = ? WHERE id = ?", ahora, ped)
	rec := debeAndar(t, b, insRec, ped, usuario, disp, "k1", huella, ahora)
	debeAndar(t, b, insItem, rec, it, 6000, 0)
	debeAndar(t, b, insFoto, ped, huella, "jpg", usuario, ahora)

	for nombre, x := range map[string]struct {
		q    string
		args []any
	}{
		"clave repetida":         {insRec, []any{ped, usuario, disp, "k1", huella, ahora}},
		"renglón repetido":       {insItem, []any{rec, it, 6000, 1000}},
		"renglón de otro pedido": {insItem, []any{rec, itOtro, 6000, 1000}},
		"foto repetida":          {insFoto, []any{ped, huella, "jpg", usuario, ahora}},
		"foto de otro tipo":      {insFoto, []any{ped, strings.Repeat("b", 64), "gif", usuario, ahora}},
	} {
		if exec(t, b, x.q, x.args...) == nil {
			t.Errorf("%s: la base lo aceptó", nombre)
		}
	}
	segunda := debeAndar(t, b, insRec, ped, usuario, disp, "k2", huella, ahora)
	for nombre, c := range map[string][2]int{"recibido negativo": {6000, -1}, "nada que esperar": {0, 1000}} {
		if exec(t, b, insItem, segunda, it, c[0], c[1]) == nil {
			t.Errorf("%s: la base lo aceptó", nombre)
		}
	}
	for tabla, col := range map[string]string{"pedido_recepcion": "usuario_id", "pedido_recepcion_item": "recibida_milesimas", "pedido_recepcion_foto": "usuario_id"} {
		antes := contar(t, b, "SELECT count(*) FROM "+tabla)
		for _, q := range []string{"UPDATE " + tabla + " SET " + col + " = " + col + " + 1", "DELETE FROM " + tabla,
			"INSERT OR REPLACE INTO " + tabla + " SELECT * FROM " + tabla} {
			if exec(t, b, q) == nil {
				t.Errorf("%s: la base lo aceptó", q)
			}
		}
		if n := contar(t, b, "SELECT count(*) FROM "+tabla); n != antes || n == 0 {
			t.Errorf("%s: filas %d → %d", tabla, antes, n)
		}
	}
}
