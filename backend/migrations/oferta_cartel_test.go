// RF-16 (T-NUE-134, propuesta 0134, ADR 0119): el modelo de tira «Estante» y la tabla oferta_cartel.
package migrations_test

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

// baseAntesDe abre una base con las migraciones anteriores a la que termina en sufijo, corre las sentencias y la vuelve a
// abrir con todas.
func baseAntesDe(t *testing.T, sufijo string, sentencias ...string) *db.Base {
	t.Helper()
	previas := fstest.MapFS{}
	nombres, err := fs.Glob(migrations.Archivos, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	encontrada := false
	for _, nombre := range nombres {
		if encontrada = strings.HasSuffix(nombre, sufijo); encontrada {
			break
		}
		b, err := fs.ReadFile(migrations.Archivos, nombre)
		if err != nil {
			t.Fatal(err)
		}
		previas[nombre] = &fstest.MapFile{Data: b}
	}
	if !encontrada {
		t.Fatalf("falta la migración %s", sufijo)
	}
	ruta := filepath.Join(t.TempDir(), "pos.db")
	vieja, err := db.Abrir(t.Context(), ruta, previas)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range sentencias {
		if _, err := vieja.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
	}
	if err := vieja.Cerrar(); err != nil {
		t.Fatal(err)
	}
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	return b
}

// Se conservan los modelos eliminados y el que se usa siempre; «Estante» entra activo.
func TestMigracionModeloCartelEstante(t *testing.T) {
	b := baseAntesDe(t, "_modelo_cartel_estante.sql",
		"UPDATE modelo_cartel_fijo SET activo = 0, updated_at = '2026-12-23T00:00:00.000Z' WHERE clave = 'cinta'",
		"UPDATE modelo_cartel_predeterminado SET clave = 'verduleria', updated_at = '2026-12-23T00:00:00.000Z' WHERE id = 1")
	if n := contar(t, b, "SELECT count(*) FROM modelo_cartel_fijo"); n != 16 {
		t.Errorf("modelos = %d; quiero 16", n)
	}
	for q, quiero := range map[string]int{
		"SELECT count(*) FROM modelo_cartel_fijo WHERE activo = 0":                                                                 1,
		"SELECT count(*) FROM modelo_cartel_fijo WHERE clave = 'cinta' AND activo = 0 AND updated_at = '2026-12-23T00:00:00.000Z'": 1,
		"SELECT count(*) FROM modelo_cartel_fijo WHERE clave = 'estante' AND activo = 1":                                           1,
		"SELECT count(*) FROM modelo_cartel_predeterminado WHERE id = 1 AND clave = 'verduleria'":                                  1,
		"SELECT count(*) FROM pragma_foreign_key_check":                                                                            0,
	} {
		if n := contar(t, b, q); n != quiero {
			t.Errorf("%s = %d; quiero %d", q, n, quiero)
		}
	}
	for _, q := range []string{
		"DELETE FROM modelo_cartel_fijo WHERE clave = 'estante'",
		"UPDATE modelo_cartel_fijo SET clave = 'otro' WHERE clave = 'estante'",
		"UPDATE modelo_cartel_predeterminado SET clave = 'otro' WHERE id = 1",
		"INSERT INTO modelo_cartel_predeterminado (id, updated_at) VALUES (2, '2026-12-23T00:00:00.000Z')",
	} {
		if err := exec(t, b, q); err == nil {
			t.Errorf("aceptó %s", q)
		}
	}
	if err := exec(t, b, "UPDATE modelo_cartel_predeterminado SET clave = 'estante' WHERE id = 1"); err != nil {
		t.Errorf("usar siempre «Estante»: %v", err)
	}
}

// Al crear la tabla entran las ofertas que siguen vigentes y ya tienen cartel de la Epson; las terminadas, no.
func TestMigracionOfertaCartel_TomaLasVigentesConCartel(t *testing.T) {
	const (
		f      = "'2026-12-01T00:00:00.000Z'"
		vieja  = "'2020-01-01T00:00:00.000Z'"
		futura = "'2099-01-01T00:00:00.000Z'"
	)
	alta := func(id, estado, hasta string) string {
		return `INSERT INTO oferta (id, titulo, tipo, estado, precio_centavos, margen_minimo_pb, vigencia_desde, vigencia_hasta, created_at, updated_at)
			VALUES (` + id + `, 'Oferta', 'PRECIO', '` + estado + `', 100, 0, '2019-01-01T00:00:00.000Z', ` + hasta + `, ` + f + `, ` + f + `)`
	}
	n := 0
	cartel := func(oferta, estado, impresa string) string {
		n++
		imagen := "NULL"
		if estado == "PENDIENTE" {
			imagen = "x'89'"
		}
		return `INSERT INTO cola_cartel (oferta_id, version, descripcion, copias, alto_px, huella, imagen_png, estado, impresa_en, created_at, updated_at)
			VALUES (` + oferta + `, '0123456789abcdef', 'Cartel', 1, 10, '` + strings.Repeat(string(rune('a'+n%6)), 64) + `', ` + imagen + `, '` + estado + `', ` + impresa + `, ` + f + `, ` + f + `)`
	}
	b := baseAntesDe(t, "_oferta_cartel.sql",
		alta("1", "ACTIVA", futura), alta("2", "ACTIVA", vieja), alta("3", "FINALIZADA", futura), alta("4", "ACTIVA", futura), alta("5", "ACTIVA", futura),
		cartel("1", "IMPRESA", "'2026-12-02T00:00:00.000Z'"), cartel("1", "IMPRESA", "'2026-12-03T00:00:00.000Z'"),
		cartel("2", "IMPRESA", f), cartel("3", "IMPRESA", f), cartel("4", "PENDIENTE", "NULL"), cartel("NULL", "IMPRESA", f))
	if n := contar(t, b, "SELECT count(*) FROM oferta_cartel"); n != 1 {
		t.Errorf("filas = %d; quiero 1", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM oferta_cartel WHERE oferta_id = 1 AND impreso_en = '2026-12-03T00:00:00.000Z' AND sacado_en IS NULL AND sacado_por IS NULL"); n != 1 {
		t.Error("quiero la oferta 1 con la última impresión y sin marcar")
	}
}

// 7.2: una fila por oferta, sin borrar, y «sacado» lleva siempre quién y cuándo.
func TestMigracionOfertaCartel_Reglas(t *testing.T) {
	b := abrir(t)
	debeAndar(t, b, `INSERT INTO usuario (id, nombre, rol, activo, created_at, updated_at) VALUES (1, 'Dueño', 'DUENO', 1, ?, ?)`, ahora, ahora)
	oferta, otra := ofertaValida(t, b, "PRECIO"), ofertaValida(t, b, "PRECIO")
	const ins = "INSERT INTO oferta_cartel (oferta_id, impreso_en, sacado_en, sacado_por) VALUES (?, ?, ?, ?)"
	for nombre, args := range map[string][]any{
		"oferta inexistente": {9999, ahora, nil, nil}, "fecha mal": {oferta, "ayer", nil, nil}, "sin quién": {oferta, ahora, luego, nil},
		"sin cuándo": {oferta, ahora, nil, 1}, "usuario inexistente": {oferta, ahora, luego, 99},
	} {
		if err := exec(t, b, ins, args...); err == nil {
			t.Errorf("%s: aceptó la fila", nombre)
		}
	}
	debeAndar(t, b, ins, oferta, ahora, nil, nil)
	debeAndar(t, b, ins, otra, ahora, luego, 1)
	if err := exec(t, b, ins, oferta, luego, nil, nil); err == nil {
		t.Error("aceptó dos filas de la misma oferta")
	}
	if err := exec(t, b, "DELETE FROM oferta_cartel WHERE oferta_id = ?", oferta); err == nil {
		t.Error("dejó borrar")
	}
}
