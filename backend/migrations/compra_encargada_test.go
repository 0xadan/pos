// T-AND2-03 (RF-78, RF-94, RF-18), migración 0142: las tablas de la compra encargada son de solo agregado, el permiso es
// solo de un Cajero y el nivel de lo anotado no cambia.
package migrations_test

import (
	"strings"
	"testing"
)

func TestMigracionCompraEncargada(t *testing.T) {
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

	const insEnc = `INSERT INTO pedido_encargo (pedido_id, comprador_id, tope_centavos, efectivo_centavos, consultar_desde_pb, mandado_por,
		dispositivo_id, clave_solicitud, huella_solicitud, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	debeAndar(t, b, insEnc, ped, usuario, 100, 0, 1000, usuario, disp, "k1", huella, ahora)
	const insResp = `INSERT INTO pedido_encargo_respuesta (pedido_id, item_id, resultado, cantidad_milesimas, unidades_por_bulto,
		precio_bulto_centavos, reemplazo_producto_id, usuario_id, anotada_en, created_at) VALUES (?, ?, ?, ?, 1, ?, ?, ?, ?, ?)`
	debeAndar(t, b, insResp, ped, it, "CARO", 0, 500, nil, usuario, ahora, ahora)
	debeAndar(t, b, insResp, ped, it, "LLEVADO", 6000, 500, nil, usuario, ahora, ahora)
	const insFoto = "INSERT INTO pedido_encargo_foto (pedido_id, sha256, extension, usuario_id, created_at) VALUES (?, ?, ?, ?, ?)"
	debeAndar(t, b, insFoto, ped, huella, "jpg", usuario, ahora)
	const insCierre = "INSERT INTO pedido_encargo_cierre (pedido_id, gastado_centavos, usuario_id, anotada_en, created_at) VALUES (?, ?, ?, ?, ?)"
	debeAndar(t, b, insCierre, ped, 3000, usuario, ahora, ahora)

	type mal struct {
		q    string
		args []any
	}
	for nombre, x := range map[string]mal{
		"clave repetida":         {insEnc, []any{otro, usuario, 100, 0, 1000, usuario, disp, "k1", huella, ahora}},
		"pedido repetido":        {insEnc, []any{ped, usuario, 100, 0, 1000, usuario, disp, "k2", huella, ahora}},
		"sin tope":               {insEnc, []any{otro, usuario, 0, 0, 1000, usuario, disp, "k3", huella, ahora}},
		"efectivo negativo":      {insEnc, []any{otro, usuario, 100, -1, 1000, usuario, disp, "k4", huella, ahora}},
		"sin porcentaje":         {insEnc, []any{otro, usuario, 100, 0, 0, usuario, disp, "k5", huella, ahora}},
		"renglón de otro pedido": {insResp, []any{ped, itOtro, "NO_HABIA", 0, nil, nil, usuario, ahora, ahora}},
		"llevado sin precio":     {insResp, []any{ped, it, "LLEVADO", 6000, nil, nil, usuario, ahora, ahora}},
		"llevado sin cantidad":   {insResp, []any{ped, it, "LLEVADO", 0, 500, nil, usuario, ahora, ahora}},
		"no había con cantidad":  {insResp, []any{ped, it, "NO_HABIA", 1000, 500, nil, usuario, ahora, ahora}},
		"reemplazo sin producto": {insResp, []any{ped, it, "REEMPLAZO", 1000, 500, nil, usuario, ahora, ahora}},
		"otro resultado":         {insResp, []any{ped, it, "OTRO", 0, nil, nil, usuario, ahora, ahora}},
		"foto repetida":          {insFoto, []any{ped, huella, "jpg", usuario, ahora}},
		"foto de otro tipo":      {insFoto, []any{ped, strings.Repeat("b", 64), "gif", usuario, ahora}},
		"terminar dos veces":     {insCierre, []any{ped, 1, usuario, ahora, ahora}},
		"motivo inventado":       {"UPDATE pedido_proveedor_item SET motivo = 'OTRO' WHERE id = ?", []any{it}},
	} {
		if exec(t, b, x.q, x.args...) == nil {
			t.Errorf("%s: la base lo aceptó", nombre)
		}
	}
	for tabla, col := range map[string]string{"pedido_encargo": "tope_centavos", "pedido_encargo_respuesta": "unidades_por_bulto",
		"pedido_encargo_cierre": "gastado_centavos", "pedido_encargo_foto": "usuario_id"} {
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

	// «Hace las compras» nace apagado y es solo de un Cajero.
	insUsuario := `INSERT INTO usuario (nombre, rol, activo, puede_comprar, created_at, updated_at) VALUES (?, ?, 1, ?, '` + ahora + `', '` + ahora + `')`
	debeAndar(t, b, insUsuario, "Carla", "CAJERO", 1)
	if exec(t, b, insUsuario, "Marta", "ENCARGADO", 1) == nil {
		t.Error("un Encargado quedó con «Hace las compras»")
	}
	if n := contar(t, b, "SELECT puede_comprar FROM usuario WHERE id = ?", usuario); n != 0 {
		t.Error("nace encendido")
	}

	// Lo anotado sin nivel es «Se acabó», y el nivel no cambia.
	id := debeAndar(t, b, "INSERT INTO faltante_anotado (producto_id, usuario_id, created_at) VALUES (?, ?, ?)", prod, usuario, ahora)
	if n := contar(t, b, "SELECT count(*) FROM faltante_anotado WHERE id = ? AND nivel = 'ACABADO'", id); n != 1 {
		t.Error("el nivel por defecto no es ACABADO")
	}
	if exec(t, b, "UPDATE faltante_anotado SET nivel = 'POCO' WHERE id = ?", id) == nil {
		t.Error("cambió el nivel")
	}
}
