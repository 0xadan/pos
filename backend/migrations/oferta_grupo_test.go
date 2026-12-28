// RF-14, RF-93 (propuesta 0144): los productos de una oferta de grupo siguen al grupo hasta que termina.
package migrations_test

import "testing"

func TestMigracion_OfertaDeGrupo(t *testing.T) {
	b := abrir(t)
	const f = "'2026-12-26T12:00:00.000Z'"
	hacer := func(sql string, args ...any) {
		t.Helper()
		if err := exec(t, b, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	hacer(`INSERT INTO grupo_precio (id, nombre, created_at, updated_at) VALUES (4, 'Gaseosas', ` + f + `, ` + f + `)`)
	comun, zero, light := productoDePrueba(t, b, "Común"), productoDePrueba(t, b, "Zero"), productoDePrueba(t, b, "Light")
	const mover = `UPDATE producto SET grupo_precio_id = ? WHERE id = ?`
	hacer(mover, 4, comun)
	hacer(mover, 4, zero)
	const alta = `INSERT INTO oferta (id, titulo, tipo, estado, precio_centavos, cantidad_minima, margen_minimo_pb, vigencia_desde, vigencia_hasta, created_at, updated_at, grupo_precio_id)
		VALUES (?, 'x', ?, ?, 100, ?, 0, ` + f + `, '2027-01-02T12:00:00.000Z', ` + f + `, ` + f + `, 4)`
	hacer(alta, 1, "CANTIDAD", "ACTIVA", 2)
	hacer(alta, 2, "PRECIO", "FINALIZADA", nil)
	if err := exec(t, b, alta, 3, "COMBO", "ACTIVA", nil); err == nil {
		t.Error("un combo de grupo tendría que rechazarse")
	}
	for _, o := range []int{1, 2} {
		for _, p := range []int64{comun, zero} {
			hacer(`INSERT INTO oferta_item (oferta_id, producto_id, cantidad_milesimas, rol) VALUES (?, ?, 1000, 'ITEM')`, o, p)
		}
	}
	quiero := func(paso string, activa, terminada int) {
		t.Helper()
		if n := contar(t, b, "SELECT count(*) FROM oferta_item WHERE oferta_id = 1"); n != activa {
			t.Errorf("%s: la activa tiene %d productos; quiero %d", paso, n, activa)
		}
		if n := contar(t, b, "SELECT count(*) FROM oferta_item WHERE oferta_id = 2"); n != terminada {
			t.Errorf("%s: la terminada tiene %d productos; quiero %d", paso, n, terminada)
		}
	}
	hacer(mover, 4, light)
	quiero("entra uno", 3, 2)
	hacer(mover, nil, comun)
	quiero("sale uno", 2, 2)
	hacer(mover, nil, zero)
	hacer(mover, nil, light)
	quiero("el último se queda", 1, 2)
	hacer(mover, 4, comun)
	quiero("entra otro y reemplaza al que quedó", 1, 2)
	if n := contar(t, b, "SELECT count(*) FROM oferta_item WHERE oferta_id = 1 AND producto_id = "+itoa(comun)); n != 1 {
		t.Error("tendría que quedar el que entró")
	}
}

// N-16: un alta que ya nace con grupo entra en las ofertas del grupo, sin esperar a un cambio.
func TestMigracion_OfertaDeGrupo_AltaConGrupo(t *testing.T) {
	b := abrir(t)
	const f = "'2026-12-26T12:00:00.000Z'"
	hacer := func(sql string, args ...any) {
		t.Helper()
		if err := exec(t, b, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	hacer(`INSERT INTO grupo_precio (id, nombre, created_at, updated_at) VALUES (4, 'Gaseosas', ` + f + `, ` + f + `)`)
	comun := productoDePrueba(t, b, "Común")
	hacer(`UPDATE producto SET grupo_precio_id = 4 WHERE id = ?`, comun)
	const alta = `INSERT INTO oferta (id, titulo, tipo, estado, precio_centavos, margen_minimo_pb, vigencia_desde, vigencia_hasta, created_at, updated_at, grupo_precio_id)
		VALUES (?, 'x', 'PRECIO', ?, 100, 0, ` + f + `, '2027-01-02T12:00:00.000Z', ` + f + `, ` + f + `, 4)`
	hacer(alta, 1, "ACTIVA")
	hacer(alta, 2, "FINALIZADA")
	for _, o := range []int{1, 2} {
		hacer(`INSERT INTO oferta_item (oferta_id, producto_id, cantidad_milesimas, rol) VALUES (?, ?, 1000, 'ITEM')`, o, comun)
	}
	// Copia de «Común», que ya está en el grupo.
	hacer(`INSERT INTO producto (nombre, categoria_id, tipo, grupo_precio_id, precio_venta_centavos, precio_actualizado_en, created_at, updated_at)
		SELECT 'Zero', categoria_id, tipo, 4, precio_venta_centavos, precio_actualizado_en, created_at, updated_at FROM producto WHERE id = ?`, comun)
	if n := contar(t, b, "SELECT count(*) FROM oferta_item WHERE oferta_id = 1"); n != 2 {
		t.Errorf("la activa tiene %d productos; quiero 2", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM oferta_item WHERE oferta_id = 2"); n != 1 {
		t.Errorf("la terminada tiene %d productos; quiero 1", n)
	}
}
