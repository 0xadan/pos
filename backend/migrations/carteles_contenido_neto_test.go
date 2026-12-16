// RF-16, 7.2 (T-PC6-18, tanda 1, migración 0055_carteles_contenido_neto): contenido neto
// opcional del producto (CHECK y triggers, solo NORMAL) y cola_cartel (STRICT, imagen solo
// mientras está PENDIENTE, una pendiente por huella, solo agregado).
package migrations_test

import (
	"fmt"
	"strings"
	"testing"
)

const insProdContenido = `INSERT INTO producto (nombre, categoria_id, tipo, costo_centavos, costo_real,
	precio_venta_centavos, precio_kg_centavos, plu, contenido_milesimas, unidad_contenido,
	precio_actualizado_en, activo, created_at, updated_at)
	VALUES ('Fideos', ?, ?, 90000, 1, ?, ?, ?, ?, ?, ?, 1, ?, ?)`

// RF-16: las dos o ninguna, valores acotados, solo tipo NORMAL, también al cambiar el tipo.
func TestContenidoNeto_Migracion(t *testing.T) {
	b := abrir(t)
	var cat int64
	if err := b.Escritor().QueryRowContext(t.Context(), "SELECT id FROM categoria ORDER BY id LIMIT 1").Scan(&cat); err != nil {
		t.Fatal(err)
	}
	normal := func(cont, unidad any) error {
		return exec(t, b, insProdContenido, cat, "NORMAL", 150000, nil, nil, cont, unidad, ahora, ahora, ahora)
	}
	if err := normal(nil, nil); err != nil {
		t.Fatalf("sin contenido: %v", err)
	}
	if err := normal(500, "G"); err != nil {
		t.Fatalf("500 g: %v", err)
	}
	if err := normal(1500, "ML"); err != nil {
		t.Fatalf("1500 ml: %v", err)
	}
	if err := normal(1_000_000, "G"); err != nil {
		t.Fatalf("tope 1.000.000: %v", err)
	}
	for _, c := range []struct {
		nombre       string
		cont, unidad any
	}{
		{"solo contenido", 500, nil},
		{"solo unidad", nil, "G"},
		{"cero", 0, "G"},
		{"negativo", -5, "G"},
		{"sobre el tope", 1_000_001, "G"},
		{"unidad inventada", 500, "KG"},
		{"unidad en minúscula", 500, "g"},
	} {
		if err := normal(c.cont, c.unidad); err == nil {
			t.Errorf("%s: aceptó la fila", c.nombre)
		}
	}
	// Un pesable no lleva contenido neto, ni al insertar...
	if err := exec(t, b, insProdContenido, cat, "PESABLE", nil, 800000, 120, 500, "G", ahora, ahora, ahora); err == nil {
		t.Error("pesable con contenido: aceptó la fila")
	} else if !strings.Contains(err.Error(), "contenido") {
		t.Errorf("el rechazo del pesable no viene del trigger: %v", err)
	}
	if err := exec(t, b, insProdContenido, cat, "PESABLE", nil, 800000, 121, nil, nil, ahora, ahora, ahora); err != nil {
		t.Fatalf("pesable sin contenido: %v", err)
	}
	// ...ni al actualizar el contenido, ni al pasar el tipo de un producto que ya lo tiene.
	conContenido := debeAndar(t, b, insProdContenido, cat, "NORMAL", 99900, nil, nil, 250, "G", ahora, ahora, ahora)
	if err := exec(t, b, "UPDATE producto SET contenido_milesimas = NULL WHERE id = ?", conContenido); err == nil {
		t.Error("dejó el contenido sin unidad")
	}
	if err := exec(t, b, "UPDATE producto SET contenido_milesimas = NULL, unidad_contenido = NULL WHERE id = ?", conContenido); err != nil {
		t.Fatalf("sacar el contenido: %v", err)
	}
	if err := exec(t, b, "UPDATE producto SET contenido_milesimas = 250, unidad_contenido = 'G' WHERE id = ?", conContenido); err != nil {
		t.Fatalf("volver a cargarlo: %v", err)
	}
	if err := exec(t, b, `UPDATE producto SET tipo = 'PESABLE', precio_venta_centavos = NULL, precio_kg_centavos = 400000, plu = 130
		WHERE id = ?`, conContenido); err == nil {
		t.Error("pasó a pesable conservando el contenido neto")
	}
	sinContenido := debeAndar(t, b, insProdContenido, cat, "PESABLE", nil, 800000, 122, nil, nil, ahora, ahora, ahora)
	if err := exec(t, b, "UPDATE producto SET contenido_milesimas = 100, unidad_contenido = 'G' WHERE id = ?", sinContenido); err == nil {
		t.Error("cargó contenido neto a un pesable")
	}
	// Las filas anteriores quedan sin contenido.
	if n := contar(t, b, "SELECT count(*) FROM producto WHERE contenido_milesimas IS NOT NULL AND unidad_contenido IS NULL"); n != 0 {
		t.Errorf("%d productos con contenido sin unidad", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 55 AND nombre = '0055_carteles_contenido_neto.sql'"); n != 1 {
		t.Fatal("falta 0055_carteles_contenido_neto.sql en schema_migraciones")
	}
}

const insCartel = `INSERT INTO cola_cartel (oferta_id, version, descripcion, copias, alto_px, huella, imagen_png,
	estado, intento_en, impresa_en, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

func huella(c byte) string { return strings.Repeat(string(c), 64) }

// 7.2: columnas y restricciones de cola_cartel.
func TestColaCartel_Restricciones(t *testing.T) {
	b := abrir(t)
	oferta := debeAndar(t, b, altaOferta, "PRECIO", "ACTIVA", 100000, nil, nil, nil, ahora, hastaOferta, ahora, ahora)
	png := []byte("\x89PNG")
	alta := func(oferta any, version, desc string, copias, alto int, h string, img any, estado string, impresa any) error {
		return exec(t, b, insCartel, oferta, version, desc, copias, alto, h, img, estado, nil, impresa, ahora, ahora)
	}
	if err := alta(oferta, "0123456789abcdef", "Cartel", 1, 500, huella('a'), png, "PENDIENTE", nil); err != nil {
		t.Fatalf("alta válida: %v", err)
	}
	if err := alta(nil, "0123456789abcdef", "Lista de ofertas", 10, 4000, huella('b'), png, "PENDIENTE", nil); err != nil {
		t.Fatalf("lista sin oferta: %v", err)
	}
	for _, c := range []struct {
		nombre string
		err    error
	}{
		{"huella repetida PENDIENTE", alta(oferta, "0123456789abcdef", "x", 1, 10, huella('a'), png, "PENDIENTE", nil)},
		{"oferta inexistente", alta(9999, "0123456789abcdef", "x", 1, 10, huella('c'), png, "PENDIENTE", nil)},
		{"versión corta", alta(oferta, "0123456789abcde", "x", 1, 10, huella('c'), png, "PENDIENTE", nil)},
		{"versión no hex", alta(oferta, "0123456789abcdeg", "x", 1, 10, huella('c'), png, "PENDIENTE", nil)},
		{"descripción vacía", alta(oferta, "0123456789abcdef", "", 1, 10, huella('c'), png, "PENDIENTE", nil)},
		{"descripción de 121", alta(oferta, "0123456789abcdef", strings.Repeat("x", 121), 1, 10, huella('c'), png, "PENDIENTE", nil)},
		{"0 copias", alta(oferta, "0123456789abcdef", "x", 0, 10, huella('c'), png, "PENDIENTE", nil)},
		{"11 copias", alta(oferta, "0123456789abcdef", "x", 11, 10, huella('c'), png, "PENDIENTE", nil)},
		{"alto 0", alta(oferta, "0123456789abcdef", "x", 1, 0, huella('c'), png, "PENDIENTE", nil)},
		{"alto 4001", alta(oferta, "0123456789abcdef", "x", 1, 4001, huella('c'), png, "PENDIENTE", nil)},
		{"huella corta", alta(oferta, "0123456789abcdef", "x", 1, 10, "abc", png, "PENDIENTE", nil)},
		{"PENDIENTE sin imagen", alta(oferta, "0123456789abcdef", "x", 1, 10, huella('c'), nil, "PENDIENTE", nil)},
		{"imagen de más de 1 MiB", alta(oferta, "0123456789abcdef", "x", 1, 10, huella('c'), make([]byte, 1<<20+1), "PENDIENTE", nil)},
		{"IMPRESA con imagen", alta(oferta, "0123456789abcdef", "x", 1, 10, huella('c'), png, "IMPRESA", ahora)},
		{"IMPRESA sin impresa_en", alta(oferta, "0123456789abcdef", "x", 1, 10, huella('c'), nil, "IMPRESA", nil)},
		{"PENDIENTE con impresa_en", alta(oferta, "0123456789abcdef", "x", 1, 10, huella('c'), png, "PENDIENTE", ahora)},
		{"estado inventado", alta(oferta, "0123456789abcdef", "x", 1, 10, huella('c'), nil, "OTRO", nil)},
	} {
		if c.err == nil {
			t.Errorf("%s: aceptó la fila", c.nombre)
		}
	}
	// Cerrada, la huella queda libre para otro cartel igual.
	if err := alta(oferta, "0123456789abcdef", "Otra", 1, 10, huella('d'), nil, "IMPRESA", ahora); err != nil {
		t.Fatalf("alta ya impresa, sin imagen: %v", err)
	}
	if err := alta(oferta, "0123456789abcdef", "Otra", 1, 10, huella('d'), png, "PENDIENTE", nil); err != nil {
		t.Fatalf("misma huella que una IMPRESA: %v", err)
	}
}

// 7.2: solo agregado; un UPDATE solo cambia estado, imagen (a NULL), impresa_en, intento_en y
// updated_at; IMPRESA y DESCARTADA son finales; tope de 20 pendientes.
func TestColaCartel_TriggerInmutable(t *testing.T) {
	b := abrir(t)
	oferta := debeAndar(t, b, altaOferta, "PRECIO", "ACTIVA", 100000, nil, nil, nil, ahora, hastaOferta, ahora, ahora)
	otra := debeAndar(t, b, altaOferta, "PRECIO", "ACTIVA", 100000, nil, nil, nil, ahora, hastaOferta, ahora, ahora)
	png := []byte("\x89PNG")
	nuevo := func(h string) int64 {
		return debeAndar(t, b, insCartel, oferta, "0123456789abcdef", "Cartel", 2, 500, h, png, "PENDIENTE", nil, nil, ahora, ahora)
	}
	id := nuevo(huella('a'))
	for _, c := range []struct{ nombre, sql string }{
		{"id", "UPDATE cola_cartel SET id = 999 WHERE id = ?"},
		{"oferta_id", fmt.Sprintf("UPDATE cola_cartel SET oferta_id = %d WHERE id = ?", otra)},
		{"version", "UPDATE cola_cartel SET version = 'fedcba9876543210' WHERE id = ?"},
		{"descripcion", "UPDATE cola_cartel SET descripcion = 'Otro' WHERE id = ?"},
		{"copias", "UPDATE cola_cartel SET copias = 3 WHERE id = ?"},
		{"alto_px", "UPDATE cola_cartel SET alto_px = 600 WHERE id = ?"},
		{"huella", "UPDATE cola_cartel SET huella = '" + huella('z') + "' WHERE id = ?"},
		{"imagen cambiada", "UPDATE cola_cartel SET imagen_png = x'00' WHERE id = ?"},
		{"created_at", "UPDATE cola_cartel SET created_at = '" + luego + "' WHERE id = ?"},
	} {
		if err := exec(t, b, c.sql, id); err == nil {
			t.Errorf("%s: aceptó el UPDATE", c.nombre)
		}
	}
	// Lo permitido mientras está PENDIENTE: intento_en y updated_at.
	if err := exec(t, b, "UPDATE cola_cartel SET intento_en = ?, updated_at = ? WHERE id = ?", luego, luego, id); err != nil {
		t.Fatalf("grabar intento_en: %v", err)
	}
	// Sin DELETE ni REPLACE.
	if err := exec(t, b, "DELETE FROM cola_cartel WHERE id = ?", id); err == nil {
		t.Error("aceptó un DELETE")
	}
	if err := exec(t, b, `INSERT OR REPLACE INTO cola_cartel (id, oferta_id, version, descripcion, copias, alto_px, huella,
		imagen_png, estado, created_at, updated_at) VALUES (?, ?, '0123456789abcdef', 'x', 1, 10, ?, x'89', 'PENDIENTE', ?, ?)`,
		id, oferta, huella('q'), ahora, ahora); err == nil {
		t.Error("aceptó un REPLACE")
	}
	// Cerrar: estado, imagen a NULL e impresa_en juntos.
	if err := exec(t, b, "UPDATE cola_cartel SET estado = 'IMPRESA', updated_at = ? WHERE id = ?", luego, id); err == nil {
		t.Error("cerró sin vaciar la imagen ni poner impresa_en")
	}
	if err := exec(t, b, "UPDATE cola_cartel SET estado = 'IMPRESA', imagen_png = NULL, impresa_en = ?, updated_at = ? WHERE id = ?", luego, luego, id); err != nil {
		t.Fatalf("cerrar como IMPRESA: %v", err)
	}
	for _, sql := range []string{
		"UPDATE cola_cartel SET estado = 'PENDIENTE', imagen_png = x'89' WHERE id = ?",
		"UPDATE cola_cartel SET estado = 'DESCARTADA', impresa_en = NULL WHERE id = ?",
		"UPDATE cola_cartel SET updated_at = '" + luego + "' WHERE id = ?",
	} {
		if err := exec(t, b, sql, id); err == nil {
			t.Errorf("%s: salió de un estado final", sql)
		}
	}
	// DESCARTADA también cierra sin impresa_en.
	id2 := nuevo(huella('b'))
	if err := exec(t, b, "UPDATE cola_cartel SET estado = 'DESCARTADA', imagen_png = NULL, updated_at = ? WHERE id = ?", luego, id2); err != nil {
		t.Fatalf("descartar: %v", err)
	}
	// Tope de 20 PENDIENTE en la base (el servicio lo cuenta antes).
	pend := contar(t, b, "SELECT count(*) FROM cola_cartel WHERE estado = 'PENDIENTE'")
	for i := pend; i < 20; i++ {
		nuevo(fmt.Sprintf("%064x", i+100))
	}
	if err := exec(t, b, insCartel, oferta, "0123456789abcdef", "Cartel", 1, 500, huella('9'), png, "PENDIENTE", nil, nil, ahora, ahora); err == nil {
		t.Error("aceptó la 21.ª pendiente")
	}
}
