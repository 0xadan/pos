// RF-16, 7.2 (T-DIS-14, propuesta 0060, ADR 0078, migración 0060_modelo_cartel): tabla modelo_cartel
// (sin DELETE, campos inmutables, baja final, nombre único entre activos, tope de 20) y la columna
// modelo_cartel_id de cola_cartel (inmutable y solo con oferta).
package migrations_test

import (
	"fmt"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
)

const insModeloCartel = `INSERT INTO modelo_cartel (nombre, svg, alto_px, activo, created_at, updated_at)
	VALUES (?, ?, ?, ?, ?, ?)`

func subirModeloCartel(t *testing.T, b *db.Base, nombre string) (int64, error) {
	t.Helper()
	r, err := b.Escritor().ExecContext(t.Context(), insModeloCartel, nombre, svgMin, 200, 1, ahora, ahora)
	if err != nil {
		return 0, err
	}
	id, _ := r.LastInsertId()
	return id, nil
}

// RF-16 (7.2): CHECKs de la tabla y nombre único entre los activos.
func TestModeloCartel_Checks(t *testing.T) {
	b := abrir(t)
	if _, err := subirModeloCartel(t, b, "Cartel rojo"); err != nil {
		t.Fatalf("alta válida: %v", err)
	}
	grande := strings.Repeat("x", 262_145)
	for _, c := range []struct {
		nombre string
		args   []any
	}{
		{"nombre vacío", []any{"", svgMin, 200, 1, ahora, ahora}},
		{"nombre de 61", []any{strings.Repeat("n", 61), svgMin, 200, 1, ahora, ahora}},
		{"sin svg", []any{"A", nil, 200, 1, ahora, ahora}},
		{"svg de más de 256 KiB", []any{"A", grande, 200, 1, ahora, ahora}},
		{"alto 0", []any{"A", svgMin, 0, 1, ahora, ahora}},
		{"alto 4001", []any{"A", svgMin, 4001, 1, ahora, ahora}},
		{"activo 2", []any{"A", svgMin, 200, 2, ahora, ahora}},
		{"fecha mal", []any{"A", svgMin, 200, 1, "ayer", ahora}},
		{"nombre repetido (mayúsculas)", []any{"CARTEL ROJO", svgMin, 200, 1, ahora, ahora}},
	} {
		if _, err := b.Escritor().ExecContext(t.Context(), insModeloCartel, c.args...); err == nil {
			t.Errorf("%s: aceptó la fila", c.nombre)
		}
	}
}

// RF-16 (7.2): solo agregado; el modelo no se edita y la baja es final; dado de baja, el nombre se libera.
func TestModeloCartel_Inmutable(t *testing.T) {
	b := abrir(t)
	id, err := subirModeloCartel(t, b, "Estrella")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		"UPDATE modelo_cartel SET id = 99 WHERE id = ?",
		"UPDATE modelo_cartel SET nombre = 'Otro' WHERE id = ?",
		"UPDATE modelo_cartel SET svg = 'x' WHERE id = ?",
		"UPDATE modelo_cartel SET alto_px = 300 WHERE id = ?",
		"UPDATE modelo_cartel SET created_at = '" + luego + "' WHERE id = ?",
		"DELETE FROM modelo_cartel WHERE id = ?",
	} {
		debeFallarModelo(t, b, q, id)
	}
	debeFallarModelo(t, b, "INSERT OR REPLACE INTO modelo_cartel (id, nombre, svg, alto_px, activo, created_at, updated_at) VALUES (?, 'X', 'y', 1, 1, ?, ?)", id, ahora, ahora)
	if err := exec(t, b, "UPDATE modelo_cartel SET activo = 0, updated_at = ? WHERE id = ?", luego, id); err != nil {
		t.Fatalf("baja: %v", err)
	}
	debeFallarModelo(t, b, "UPDATE modelo_cartel SET activo = 1 WHERE id = ?", id)
	if _, err := subirModeloCartel(t, b, "Estrella"); err != nil {
		t.Errorf("el nombre de un modelo dado de baja tiene que quedar libre: %v", err)
	}
}

// RF-16: tope de 20 modelos activos (respaldo del servicio).
func TestModeloCartel_Tope(t *testing.T) {
	b := abrir(t)
	for i := range 20 {
		if _, err := subirModeloCartel(t, b, fmt.Sprintf("M%d", i)); err != nil {
			t.Fatalf("modelo %d: %v", i, err)
		}
	}
	if _, err := subirModeloCartel(t, b, "M20"); err == nil {
		t.Error("aceptó el modelo 21")
	}
}

// RF-16, ADR 0078: cola_cartel.modelo_cartel_id existe, apunta a un modelo, no cambia y solo va con oferta.
func TestColaCartel_ModeloCartel(t *testing.T) {
	b := abrir(t)
	oferta := debeAndar(t, b, altaOferta, "PRECIO", "ACTIVA", 100000, nil, nil, nil, ahora, hastaOferta, ahora, ahora)
	modelo, err := subirModeloCartel(t, b, "Mío")
	if err != nil {
		t.Fatal(err)
	}
	ins := `INSERT INTO cola_cartel (oferta_id, modelo_cartel_id, version, descripcion, copias, alto_px, huella, imagen_png,
		estado, created_at, updated_at) VALUES (?, ?, '0123456789abcdef', 'Cartel', 1, 200, ?, x'89', 'PENDIENTE', ?, ?)`
	id := debeAndar(t, b, ins, oferta, modelo, huella('a'), ahora, ahora)
	if err := exec(t, b, ins, oferta, 9999, huella('b'), ahora, ahora); err == nil {
		t.Error("aceptó un modelo inexistente")
	}
	if err := exec(t, b, ins, nil, modelo, huella('c'), ahora, ahora); err == nil {
		t.Error("aceptó un modelo subido en la lista de ofertas (sin oferta)")
	}
	if err := exec(t, b, ins, oferta, nil, huella('d'), ahora, ahora); err != nil {
		t.Errorf("sin modelo (los fijos de siempre): %v", err)
	}
	if err := exec(t, b, "UPDATE cola_cartel SET modelo_cartel_id = NULL WHERE id = ?", id); err == nil {
		t.Error("dejó cambiar el modelo de un cartel de la cola")
	}
	if err := exec(t, b, "UPDATE cola_cartel SET intento_en = ?, updated_at = ? WHERE id = ?", luego, luego, id); err != nil {
		t.Errorf("lo permitido tiene que seguir andando: %v", err)
	}
}
