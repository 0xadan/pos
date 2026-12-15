// RF-56 (fotos de productos), 7.2 (PRODUCTO.foto_path), RNF-14: migración
// 0038_producto_foto.sql. Agrega producto.foto_path TEXT (ruta relativa a la
// carpeta de fotos; NULL = sin foto) con un CHECK que solo deja pasar los
// nombres que arma el servidor: p<id>-<hash>.jpg|png (plan T-PC5-04, «Datos»).
package migrations_test

import (
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

const actualizarFoto = `UPDATE producto SET foto_path = ? WHERE id = ?`

// RF-56: 0038 registrada y columna nullable de tipo TEXT.
func TestMigracion0038_Columna(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 38 AND nombre = '0038_producto_foto.sql'"); n != 1 {
		t.Fatal("falta 0038_producto_foto.sql en schema_migraciones")
	}
	var tipo string
	var notnull int
	if err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT type, \"notnull\" FROM pragma_table_info('producto') WHERE name = 'foto_path'").Scan(&tipo, &notnull); err != nil {
		t.Fatalf("falta producto.foto_path: %v", err)
	}
	if tipo != "TEXT" || notnull != 0 {
		t.Errorf("columna = %s notnull=%d; quiero TEXT nullable", tipo, notnull)
	}
	// Un producto nuevo nace sin foto.
	id := productoDePrueba(t, b, "Yerba Playadito 1 kg")
	if n := contar(t, b, "SELECT count(*) FROM producto WHERE id = "+itoa(id)+" AND foto_path IS NULL"); n != 1 {
		t.Error("un producto nuevo no nació con foto_path NULL")
	}
}

// RF-56: el CHECK acepta NULL y los nombres del servidor; rechaza todo lo demás.
func TestMigracion0038_Check(t *testing.T) {
	b := abrir(t)
	id := productoDePrueba(t, b, "Jamón cocido")

	for _, ok := range []any{
		nil,
		"p12-0123456789abcdef.jpg",
		"p12-0123456789abcdef.png",
		"p1-a.jpg", // largo mínimo (8)
		"p" + strings.Repeat("9", 18) + "-0123456789abcdef.png", // id grande, 36 caracteres
	} {
		if err := exec(t, b, actualizarFoto, ok, id); err != nil {
			t.Errorf("foto_path %v rechazado: %v", ok, err)
		}
	}

	for _, mal := range []string{
		"",                                        // vacío
		"../x.jpg",                                // sube de carpeta
		"p1-a/b.png",                              // subcarpeta
		"p1-a\\b.png",                             // barra invertida
		"/p1-0123456789abcdef.jpg",                // absoluta
		"p1-0123456789abcdef.gif",                 // extensión no permitida
		"p1-0123456789abcdef.jpeg",                // solo .jpg
		"p1-0123456789abcdef",                     // sin extensión
		"P12-0123456789abcdef.jpg",                // mayúscula en el prefijo
		"p12-0123456789ABCDEF.jpg",                // mayúsculas en el hash
		"p12-0123456789abcdef.JPG",                // extensión en mayúsculas
		"p-0123456789abcdef.jpg",                  // falta el id
		"pxx-0123456789abcdef.jpg",                // el id no es número
		"x12-0123456789abcdef.jpg",                // no empieza con p
		"p12 0123456789abcdef.jpg",                // espacio
		"p12-0123456789abcdé.jpg",                 // no ASCII
		"p1-.jpg",                                 // 7 caracteres: muy corto
		"p12-0123456789abcdef.jpg\n",              // salto de línea al final
		"p12-" + strings.Repeat("a", 45) + ".jpg", // 53 caracteres: muy largo
	} {
		if err := exec(t, b, actualizarFoto, mal, id); err == nil {
			t.Errorf("foto_path %q aceptado; el CHECK lo tiene que rechazar", mal)
		}
	}
	// Los rechazos no tocaron el último valor bueno.
	if n := contar(t, b, "SELECT count(*) FROM producto WHERE id = "+itoa(id)+
		" AND foto_path = 'p"+strings.Repeat("9", 18)+"-0123456789abcdef.png'"); n != 1 {
		t.Error("un UPDATE rechazado cambió foto_path")
	}
	// También vale al insertar.
	var catID int64
	if err := b.Escritor().QueryRowContext(t.Context(), "SELECT id FROM categoria ORDER BY id LIMIT 1").Scan(&catID); err != nil {
		t.Fatal(err)
	}
	const ins = `INSERT INTO producto (nombre, categoria_id, tipo, costo_centavos, costo_real,
		precio_venta_centavos, precio_actualizado_en, activo, created_at, updated_at, foto_path)
		VALUES (?, ?, 'NORMAL', 90000, 1, 150000, ?, 1, ?, ?, ?)`
	if err := exec(t, b, ins, "Con foto", catID, ahora, ahora, ahora, "p5-0123456789abcdef.png"); err != nil {
		t.Errorf("INSERT con foto_path válido: %v", err)
	}
	if err := exec(t, b, ins, "Foto mala", catID, ahora, ahora, ahora, "../x.jpg"); err == nil {
		t.Error("INSERT con foto_path '../x.jpg' aceptado")
	}
}

// RF-56, RNF-14: 0038 se aplica sobre una base 0001-0037 con datos; las filas
// viejas quedan con foto_path NULL y no se pierde nada.
func TestMigracion0038_SobreBaseConDatos(t *testing.T) {
	previas := fstest.MapFS{}
	entradas, err := fs.ReadDir(migrations.Archivos, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entradas {
		if e.Name() >= "0038" {
			continue
		}
		raw, err := fs.ReadFile(migrations.Archivos, e.Name())
		if err != nil {
			t.Fatal(err)
		}
		previas[e.Name()] = &fstest.MapFile{Data: raw}
	}
	ruta := filepath.Join(t.TempDir(), "pos.db")
	vieja, err := db.Abrir(t.Context(), ruta, previas)
	if err != nil {
		t.Fatal(err)
	}
	if n := contar(t, vieja, "SELECT count(*) FROM pragma_table_info('producto') WHERE name = 'foto_path'"); n != 0 {
		t.Fatal("la base previa ya tiene foto_path: la prueba no parte de 0037")
	}
	a := productoDePrueba(t, vieja, "Galletitas de agua 300 g")
	c := productoDePrueba(t, vieja, "Jamón cocido")
	if err := vieja.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatalf("aplicar 0038 sobre base con datos: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	if n := contar(t, b, "SELECT count(*) FROM producto WHERE id IN ("+itoa(a)+","+itoa(c)+")"); n != 2 {
		t.Errorf("después de migrar hay %d de los 2 productos viejos", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM producto WHERE foto_path IS NOT NULL"); n != 0 {
		t.Errorf("%d productos viejos con foto sin pedirla; quiero 0", n)
	}
	if err := exec(t, b, actualizarFoto, "p"+itoa(a)+"-0123456789abcdef.jpg", a); err != nil {
		t.Errorf("asignar foto a un producto viejo: %v", err)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
