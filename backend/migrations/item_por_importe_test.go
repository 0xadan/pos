// RN-06 RN-18 (propuesta 0130, ADR 0125): 0120_item_por_importe.sql, solo hacia adelante.
package migrations_test

import "testing"

func TestMigracionItemPorImporte(t *testing.T) {
	b := abrir(t)
	usuario, caja := nuevoUsuario(t, b), cajaPC(t, b)
	turno := nuevoTurno(t, b, usuario, caja, 0, ahora)
	prod, rubro := productoNormalDePrueba(t, b)
	venta := nuevaVenta(t, b, 1, turno, usuario, caja, "EnCurso")
	const alta = `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion, cantidad_milesimas, unidades_por_pack,
		precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at, por_importe)
		VALUES (?, ?, ?, ?, 'x', 1000, 1, 100, 100, 0, 0, 0, ?, ?)`

	vieja := nuevoItemVenta(t, b, venta, prod, rubro)
	if n := contar(t, b, "SELECT count(*) FROM item_venta WHERE id = ? AND por_importe = 0", vieja); n != 1 {
		t.Error("una línea sin el dato tiene que quedar en 0")
	}
	id := debeAndar(t, b, alta, venta, prod, rubro, "PESABLE", ahora, 1)
	debeAndar(t, b, alta, venta, prod, rubro, "PESABLE", ahora, 0)
	for _, c := range []struct {
		tipo  string
		valor int
	}{{"PESABLE", 2}, {"PRODUCTO", 1}} {
		if _, err := b.Escritor().ExecContext(t.Context(), alta, venta, prod, rubro, c.tipo, ahora, c.valor); err == nil {
			t.Errorf("entró %s con por_importe = %d", c.tipo, c.valor)
		}
	}
	if _, err := b.Escritor().ExecContext(t.Context(), "UPDATE item_venta SET por_importe = 0 WHERE id = ?", id); err == nil {
		t.Error("por_importe se pudo cambiar")
	}
	// Lo que la caja sí cambia con el ticket abierto sigue andando.
	debeAndar(t, b, "UPDATE item_venta SET cantidad_milesimas = 0, importe_centavos = 0 WHERE id = ?", id)
}
