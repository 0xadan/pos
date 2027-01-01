// RN-25 (T-NUE-157), migración 0147: las ofertas viejas forzadas con PIN quedan marcadas, y la tabla del apagado.
package migrations_test

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

func TestMigracion0147_OfertaApagada(t *testing.T) {
	previas := fstest.MapFS{}
	nombres, err := fs.Glob(migrations.Archivos, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, nombre := range nombres {
		if nombre >= "0147" {
			continue
		}
		raw, err := fs.ReadFile(migrations.Archivos, nombre)
		if err != nil {
			t.Fatal(err)
		}
		previas[nombre] = &fstest.MapFile{Data: raw}
	}
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, previas)
	if err != nil {
		t.Fatal(err)
	}
	usuario, disp := nuevoUsuario(t, b), cajaPC(t, b)
	oferta := func(titulo, tipo, estado string, precio, descuento any) int64 {
		return debeAndar(t, b, `INSERT INTO oferta (titulo, tipo, estado, precio_centavos, descuento_centavos, margen_minimo_pb,
			vigencia_desde, vigencia_hasta, created_at, updated_at) VALUES (?, ?, ?, ?, ?, 1500, ?, ?, ?, ?)`,
			titulo, tipo, estado, precio, descuento, ahora, luego, ahora, ahora)
	}
	// El detalle guarda costo y margen: su suma es el precio con el que se forzó.
	forzar := func(id, costo, margen int64) {
		debeAndar(t, b, `INSERT INTO log_auditoria (usuario_id, autorizado_por, dispositivo_id, accion, entidad, entidad_id,
			detalle_json, fecha_hora, created_at) VALUES (?, ?, ?, 'OFERTA_BAJO_PISO', 'oferta', ?, ?, ?, ?)`, usuario, usuario, disp, id,
			fmt.Sprintf(`{"oferta_id":%d,"costo_total_centavos":%d,"margen_centavos":%d}`, id, costo, margen), ahora, ahora)
	}
	casos := map[string]struct {
		id     int64
		quiero int
	}{}
	caso := func(nombre string, id int64, quiero int) {
		casos[nombre] = struct {
			id     int64
			quiero int
		}{id, quiero}
	}
	igual := oferta("Forzada", "PRECIO", "ACTIVA", 165000, nil)
	forzar(igual, 170000, -5000)
	caso("forzada con el precio que sigue", igual, 1)
	borrador := oferta("Borrador", "PRECIO", "BORRADOR", 165000, nil)
	forzar(borrador, 160000, 5000)
	caso("borrador forzado", borrador, 1)
	// Por cantidad el detalle guarda el costo del juego (2 × $2.000) contra el precio del juego.
	cantidad := debeAndar(t, b, `INSERT INTO oferta (titulo, tipo, estado, precio_centavos, cantidad_minima, margen_minimo_pb,
		vigencia_desde, vigencia_hasta, created_at, updated_at) VALUES ('2 x', 'CANTIDAD', 'ACTIVA', 350000, 2, 1500, ?, ?, ?, ?)`,
		ahora, luego, ahora, ahora)
	forzar(cantidad, 400000, -50000)
	caso("por cantidad forzada", cantidad, 1)
	combo := oferta("Combo", "COMBO", "ACTIVA", 300000, nil)
	forzar(combo, 320000, -20000)
	caso("combo forzado", combo, 1)
	corregida := oferta("Corregida", "PRECIO", "ACTIVA", 200000, nil)
	forzar(corregida, 170000, -5000)
	caso("forzada con el precio corregido", corregida, 0)
	vuelta := oferta("Última distinta", "PRECIO", "ACTIVA", 165000, nil)
	forzar(vuelta, 170000, -5000)
	forzar(vuelta, 170000, -20000)
	caso("la última autorización es de otro precio", vuelta, 0)
	ultima := oferta("Última igual", "PRECIO", "ACTIVA", 165000, nil)
	forzar(ultima, 170000, -20000)
	forzar(ultima, 170000, -5000)
	caso("la última autorización es de este precio", ultima, 1)
	cruzada := oferta("Cruzada", "CRUZADA", "ACTIVA", nil, 40000)
	forzar(cruzada, 250000, -18000)
	caso("cruzada forzada", cruzada, 1)
	// La cruzada no tiene precio para comparar: la autorización vale si no es anterior al último guardado.
	mismo := oferta("Cruzada autorizada un rato después", "CRUZADA", "ACTIVA", nil, 40000)
	debeAndar(t, b, `INSERT INTO log_auditoria (usuario_id, autorizado_por, dispositivo_id, accion, entidad, entidad_id,
		detalle_json, fecha_hora, created_at) VALUES (?, ?, ?, 'OFERTA_BAJO_PISO', 'oferta', ?, '{}', ?, ?)`,
		usuario, usuario, disp, mismo, luego, luego)
	caso("cruzada con autorización posterior al guardado", mismo, 1)
	editada := oferta("Cruzada corregida", "CRUZADA", "ACTIVA", nil, 40000)
	forzar(editada, 250000, -18000)
	debeAndar(t, b, "UPDATE oferta SET descuento_centavos = 1000, updated_at = ? WHERE id = ?", luego, editada)
	caso("cruzada forzada y corregida después", editada, 0)
	terminada := oferta("Terminada", "PRECIO", "FINALIZADA", 165000, nil)
	forzar(terminada, 170000, -5000)
	caso("terminada", terminada, 0)
	caso("sin autorización", oferta("Común", "PRECIO", "ACTIVA", 165000, nil), 0)
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b, err = db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	for nombre, c := range casos {
		if n := contar(t, b, "SELECT bajo_piso_autorizada FROM oferta WHERE id = ?", c.id); n != c.quiero {
			t.Errorf("%s: bajo_piso_autorizada = %d; quiero %d", nombre, n, c.quiero)
		}
	}

	const ins = `INSERT INTO oferta_apagada (oferta_id, motivo, costo_centavos, precio_centavos, apagada_en) VALUES (?, 'SUBIO_COSTO', 170000, 165000, ?)`
	fila := debeAndar(t, b, ins, terminada, ahora) // «Ya lo saqué» tiene que andar con la oferta terminada
	debeAndar(t, b, "UPDATE oferta_apagada SET sacado_en = ?, sacado_por = ? WHERE id = ?", luego, usuario, fila)
	if exec(t, b, ins, terminada, ahora) == nil {
		t.Error("dos apagados abiertos de la misma oferta")
	}
	debeAndar(t, b, "UPDATE oferta_apagada SET resuelta_en = ? WHERE id = ?", luego, fila)
	otra := debeAndar(t, b, ins, terminada, ahora)
	for nombre, q := range map[string]string{
		"borrar":                  "DELETE FROM oferta_apagada",
		"sacado sin quién":        fmt.Sprintf("UPDATE oferta_apagada SET sacado_en = '%s' WHERE id = %d", luego, otra),
		"quién sin sacado":        fmt.Sprintf("UPDATE oferta_apagada SET sacado_por = %d WHERE id = %d", usuario, otra),
		"marca que no es sí o no": fmt.Sprintf("UPDATE oferta SET bajo_piso_autorizada = 2 WHERE id = %d", igual),
	} {
		if exec(t, b, q) == nil {
			t.Errorf("%s: la base lo aceptó", nombre)
		}
	}
}

// RN-25: lo ya resuelto y lo ya marcado como sacado no se deshace ni se pisa, y un reemplazo no borra la fila abierta.
func TestMigracion0147_OfertaApagadaSoloAgregado(t *testing.T) {
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	usuario := nuevoUsuario(t, b)
	otroUsuario := debeAndar(t, b, `INSERT INTO usuario (nombre, rol, intentos_fallidos, activo, created_at, updated_at)
		VALUES ('Beto', 'CAJERO', 0, 1, ?, ?)`, ahora, ahora)
	despues := db.Fecha(time.Date(2026, 11, 29, 12, 0, 5, 0, time.UTC))
	oferta := func() int64 {
		return debeAndar(t, b, `INSERT INTO oferta (titulo, tipo, estado, precio_centavos, margen_minimo_pb, vigencia_desde,
			vigencia_hasta, created_at, updated_at) VALUES ('Yogur', 'PRECIO', 'ACTIVA', 165000, 1500, ?, ?, ?, ?)`, ahora, luego, ahora, ahora)
	}
	const cols = `(oferta_id, motivo, costo_centavos, precio_centavos, apagada_en) VALUES (?, 'SUBIO_COSTO', 170000, 165000, ?)`
	foto := func(id int64) (s string) {
		t.Helper()
		if err := b.Lector().QueryRowContext(t.Context(), `SELECT coalesce(resuelta_en, '-') || ' ' || coalesce(sacado_en, '-') ||
			' ' || coalesce(sacado_por, '-') FROM oferta_apagada WHERE id = ?`, id).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	for _, c := range []struct {
		nombre, set string
		args        []any
	}{
		{"volver a abrir", "resuelta_en = NULL", nil},
		{"pisar resuelta_en", "resuelta_en = ?", []any{despues}},
		{"borrar el sacado", "sacado_en = NULL, sacado_por = NULL", nil},
		{"pisar sacado_en", "sacado_en = ?", []any{despues}},
		{"pisar sacado_por", "sacado_por = ?", []any{otroUsuario}},
	} {
		// Una fila por caso: si la base acepta uno, no ensucia el siguiente.
		id := debeAndar(t, b, "INSERT INTO oferta_apagada "+cols, oferta(), ahora)
		debeAndar(t, b, "UPDATE oferta_apagada SET sacado_en = ?, sacado_por = ? WHERE id = ?", luego, usuario, id)
		debeAndar(t, b, "UPDATE oferta_apagada SET resuelta_en = ? WHERE id = ?", luego, id)
		antes := foto(id)
		if exec(t, b, fmt.Sprintf("UPDATE oferta_apagada SET %s WHERE id = %d", c.set, id), c.args...) == nil {
			t.Errorf("%s: la base lo aceptó (%q pasó a %q)", c.nombre, antes, foto(id))
		}
	}

	o := oferta()
	abierta := debeAndar(t, b, "INSERT INTO oferta_apagada "+cols, o, ahora)
	err = exec(t, b, "INSERT OR REPLACE INTO oferta_apagada "+cols, o, despues)
	if n := contar(t, b, "SELECT count(*) FROM oferta_apagada WHERE id = ? AND apagada_en = ?", abierta, ahora); n != 1 {
		t.Errorf("INSERT OR REPLACE: borró la fila abierta (quedan %d, err %v)", n, err)
	}
}
