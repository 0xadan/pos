// T-NUE-161 (tanda 2a), migración 0151: tablas del sorteo, solo agregado y únicos. RF-100, RN-32, documento maestro
// 7.2, CP-141.
//
// Contrato (todas STRICT; los «id» son INTEGER PRIMARY KEY; fechas en UTC con db.Fecha salvo retira_hasta, que es
// libre). Lo que no se nombra acá tiene que admitir NULL o tener valor por defecto:
//
//	sorteo(id, nombre, estado 'BORRADOR'|'ACTIVO'|'SUSPENDIDO', compras_desde, compras_hasta (00:00 y 23:59:59.999 de
//	    Buenos Aires), fecha_sorteo, monto_por_numero_centavos, tope_numeros_por_compra, plazo_retiro_dias, enlace_grupo,
//	    motivo_suspension, suspendido_en, creado_en, clave_solicitud UNIQUE)   -- fechas y números NULL solo en BORRADOR
//	sorteo_premio(sorteo_id, producto_id, cantidad_milesimas, costo_centavos (unitario))  UNIQUE(sorteo_id, producto_id)
//	sorteo_cupon(id, sorteo_id, venta_id UNIQUE NULL, base_centavos, fiado_centavos, tope_aplicado 0|1, usuario_id,
//	    autorizado_por NULL, clave_solicitud UNIQUE NULL, creado_en)
//	sorteo_numero(id, sorteo_id, numero, venta_id NULL, cupon_id)  UNIQUE(sorteo_id, numero); venta_id = la del cupón
//	sorteo_anulacion(id, sorteo_numero_id UNIQUE, devolucion_id NULL, motivo, creado_en)
//	sorteo_impresion(id, cupon_id, reimpresion 0|1, clave_solicitud UNIQUE NULL, usuario_id, autorizado_por NULL,
//	    pedido_en, impreso_en NULL)
//	sorteo_resultado(id, sorteo_id, sorteo_numero_id UNIQUE, orden, elegido_en, retira_hasta, usuario_id, autorizado_por,
//	    clave_solicitud UNIQUE, en_juego, gratis, anulados, indice, lista_sha256)  UNIQUE(sorteo_id, orden)
//	sorteo_retiro(id, sorteo_resultado_id UNIQUE, retirado_en, usuario_id, clave_solicitud UNIQUE)
package migrations_test

import (
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

func TestMigracion0151_Sorteo_SoloAgregadoYUnicos(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, migracionesAntesDe(t, "0151"))
	if err != nil {
		t.Fatal(err)
	}
	usuario, disp := nuevoUsuario(t, b), cajaPC(t, b)
	turno := nuevoTurno(t, b, usuario, disp, 0, ahora)
	prod, _ := productoNormalDePrueba(t, b)
	venta := nuevaVenta(t, b, 1, turno, usuario, disp, "EnCurso")
	otra := nuevaVenta(t, b, 2, turno, usuario, disp, "Cancelada")
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}
	b, err = db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatalf("migrar: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	if rotas := filasDe(t, b, "PRAGMA foreign_key_check"); len(rotas) != 0 {
		t.Errorf("claves foráneas rotas: %v", rotas)
	}

	dia := func(d int) string { return db.Fecha(time.Date(2027, 1, d, 3, 0, 0, 0, time.UTC)) }
	const alta = `INSERT INTO sorteo (nombre, estado, compras_desde, compras_hasta, fecha_sorteo, monto_por_numero_centavos,
		tope_numeros_por_compra, plazo_retiro_dias, creado_en, clave_solicitud) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	sorteo := debeAndar(t, b, alta, "Reyes", "ACTIVO", dia(2), dia(6), dia(7), 1_000_000, 5, 7, ahora, "a")
	debeAndar(t, b, `INSERT INTO sorteo (nombre, estado, creado_en, clave_solicitud) VALUES ('Borrador', 'BORRADOR', ?, 'b')`, ahora)
	for nombre, v := range map[string][]any{
		"activo sin fechas":  {"x", "ACTIVO", nil, nil, nil, 1_000_000, 5, 7, ahora, "c"},
		"estado inventado":   {"x", "CERRADO", dia(20), dia(21), dia(22), 1_000_000, 5, 7, ahora, "d"},
		"activo superpuesto": {"x", "ACTIVO", dia(5), dia(9), dia(10), 1_000_000, 5, 7, ahora, "e"},
		"clave repetida":     {"x", "ACTIVO", dia(20), dia(21), dia(22), 1_000_000, 5, 7, ahora, "a"},
	} {
		if exec(t, b, alta, v...) == nil {
			t.Errorf("%s: la base lo aceptó", nombre)
		}
	}
	// Sin números se cambian las condiciones y el premio.
	debeAndar(t, b, "UPDATE sorteo SET tope_numeros_por_compra = 4 WHERE id = ?", sorteo)
	const premio = `INSERT INTO sorteo_premio (sorteo_id, producto_id, cantidad_milesimas, costo_centavos) VALUES (?, ?, 2000, 100)`
	debeAndar(t, b, premio, sorteo, prod)
	if exec(t, b, premio, sorteo, prod) == nil {
		t.Error("el premio repite un producto")
	}

	const cupon = `INSERT INTO sorteo_cupon (sorteo_id, venta_id, base_centavos, fiado_centavos, tope_aplicado, usuario_id,
		creado_en) VALUES (?, ?, 1000000, 0, 0, ?, ?)`
	c1 := debeAndar(t, b, cupon, sorteo, venta, usuario, ahora)
	if exec(t, b, cupon, sorteo, venta, usuario, ahora) == nil {
		t.Error("una venta tiene dos cupones")
	}
	gratis := debeAndar(t, b, cupon, sorteo, nil, usuario, ahora)
	const numero = `INSERT INTO sorteo_numero (sorteo_id, numero, venta_id, cupon_id) VALUES (?, ?, ?, ?)`
	n1 := debeAndar(t, b, numero, sorteo, 1, venta, c1)
	n2 := debeAndar(t, b, numero, sorteo, 2, nil, gratis)
	if exec(t, b, numero, sorteo, 1, nil, gratis) == nil {
		t.Error("el número 1 se repite")
	}
	if exec(t, b, numero, sorteo, 3, otra, c1) == nil {
		t.Error("el número quedó con una venta que no es la de su cupón")
	}

	for _, q := range []string{
		"UPDATE sorteo SET nombre = 'Reyes 2', enlace_grupo = 'https://chat.whatsapp.com/x' WHERE id = ?",
		"UPDATE sorteo SET estado = 'SUSPENDIDO', motivo_suspension = 'lluvia', suspendido_en = '2027-01-03T12:00:00.000Z' WHERE id = ?",
		"UPDATE sorteo SET estado = 'ACTIVO' WHERE id = ?",
	} {
		debeAndar(t, b, q, sorteo)
	}
	for _, q := range []string{
		"UPDATE sorteo SET tope_numeros_por_compra = 9 WHERE id = ?",
		"UPDATE sorteo SET monto_por_numero_centavos = 5 WHERE id = ?",
		"UPDATE sorteo SET plazo_retiro_dias = 30 WHERE id = ?",
		"UPDATE sorteo SET fecha_sorteo = '2027-02-01T03:00:00.000Z' WHERE id = ?",
		"UPDATE sorteo SET compras_hasta = '2027-01-30T03:00:00.000Z' WHERE id = ?",
		"UPDATE sorteo_premio SET cantidad_milesimas = 1 WHERE sorteo_id = ?",
		"DELETE FROM sorteo_premio WHERE sorteo_id = ?",
		"DELETE FROM sorteo WHERE id = ?",
	} {
		if exec(t, b, q, sorteo) == nil {
			t.Errorf("con números entregados la base aceptó: %s", q)
		}
	}

	debeAndar(t, b, `INSERT INTO sorteo_anulacion (sorteo_numero_id, motivo, creado_en) VALUES (?, 'devolución', ?)`, n2, ahora)
	if exec(t, b, `INSERT INTO sorteo_anulacion (sorteo_numero_id, motivo, creado_en) VALUES (?, 'otra', ?)`, n2, ahora) == nil {
		t.Error("un número se anuló dos veces")
	}
	imp := debeAndar(t, b, `INSERT INTO sorteo_impresion (cupon_id, reimpresion, usuario_id, pedido_en) VALUES (?, 0, ?, ?)`, c1, usuario, ahora)
	if exec(t, b, "UPDATE sorteo_impresion SET reimpresion = 1 WHERE id = ?", imp) == nil {
		t.Error("cambió otra columna de la impresión")
	}
	debeAndar(t, b, "UPDATE sorteo_impresion SET impreso_en = ? WHERE id = ?", luego, imp)
	for _, q := range []string{
		"UPDATE sorteo_impresion SET impreso_en = '2027-01-09T00:00:00.000Z' WHERE id = ?",
		"UPDATE sorteo_impresion SET impreso_en = NULL WHERE id = ?",
		"DELETE FROM sorteo_impresion WHERE id = ?",
	} {
		if exec(t, b, q, imp) == nil {
			t.Errorf("la base aceptó: %s", q)
		}
	}

	const resultado = `INSERT INTO sorteo_resultado (sorteo_id, sorteo_numero_id, orden, elegido_en, retira_hasta, usuario_id,
		autorizado_por, clave_solicitud, en_juego, gratis, anulados, indice, lista_sha256)
		VALUES (?, ?, ?, ?, '2027-01-14', ?, ?, ?, 1, 1, 1, 0, 'x')`
	r1 := debeAndar(t, b, resultado, sorteo, n1, 1, ahora, usuario, usuario, "g1")
	for nombre, v := range map[string][]any{
		"mismo orden":  {sorteo, n2, 1, ahora, usuario, usuario, "g2"},
		"mismo número": {sorteo, n1, 2, ahora, usuario, usuario, "g3"},
		"misma clave":  {sorteo, n2, 2, ahora, usuario, usuario, "g1"},
	} {
		if exec(t, b, resultado, v...) == nil {
			t.Errorf("resultado, %s: la base lo aceptó", nombre)
		}
	}
	const retiro = `INSERT INTO sorteo_retiro (sorteo_resultado_id, retirado_en, usuario_id, clave_solicitud) VALUES (?, ?, ?, ?)`
	debeAndar(t, b, retiro, r1, ahora, usuario, "r1")
	if exec(t, b, retiro, r1, ahora, usuario, "r2") == nil {
		t.Error("el premio se retiró dos veces")
	}
	n3 := debeAndar(t, b, numero, sorteo, 3, nil, gratis)
	if exec(t, b, resultado, sorteo, n3, 2, ahora, usuario, usuario, "g4") == nil {
		t.Error("se eligió otro ganador con el premio retirado")
	}

	for _, tabla := range []string{"sorteo_cupon", "sorteo_numero", "sorteo_anulacion", "sorteo_resultado", "sorteo_retiro"} {
		if exec(t, b, "DELETE FROM "+tabla) == nil {
			t.Errorf("%s: se pudo borrar", tabla)
		}
		if exec(t, b, "UPDATE "+tabla+" SET id = id + 100") == nil {
			t.Errorf("%s: se pudo cambiar", tabla)
		}
	}
}
