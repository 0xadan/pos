// RF-36, 7.2 (PRODUCTO.nota_vencimiento): migración provisoria de T-PC6-05
// (0050_producto_nota_vencimiento.sql; el número puede cambiar, por eso no está
// en los nombres). Columna TEXT nula con CHECK de 1 a 120 caracteres.
package migrations_test

import (
	"strings"
	"testing"
)

const actualizarNota = `UPDATE producto SET nota_vencimiento = ? WHERE id = ?`

// RF-36: columna nullable de tipo TEXT; un producto nuevo nace sin nota.
func TestMigracion_NotaVencimiento(t *testing.T) {
	b := abrir(t)
	var tipo string
	var notnull int
	if err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT type, \"notnull\" FROM pragma_table_info('producto') WHERE name = 'nota_vencimiento'").Scan(&tipo, &notnull); err != nil {
		t.Fatalf("falta producto.nota_vencimiento: %v", err)
	}
	if tipo != "TEXT" || notnull != 0 {
		t.Errorf("columna = %s notnull=%d; quiero TEXT nullable", tipo, notnull)
	}
	id := productoDePrueba(t, b, "Queso cremoso")
	if n := contar(t, b, "SELECT count(*) FROM producto WHERE id = "+itoa(id)+" AND nota_vencimiento IS NULL"); n != 1 {
		t.Error("un producto nuevo no nació con nota_vencimiento NULL")
	}

	ok := []any{nil, "Vence 20/1, 6 unidades", "x", strings.Repeat("a", 120)}
	for _, v := range ok {
		if err := exec(t, b, actualizarNota, v, id); err != nil {
			t.Errorf("nota %.20v rechazada: %v", v, err)
		}
	}
	if err := exec(t, b, actualizarNota, "último bueno", id); err != nil {
		t.Fatal(err)
	}
	for nombre, mal := range map[string]string{"vacía": "", "121 caracteres": strings.Repeat("a", 121)} {
		if err := exec(t, b, actualizarNota, mal, id); err == nil {
			t.Errorf("nota %s aceptada; el CHECK la tiene que rechazar", nombre)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM producto WHERE id = "+itoa(id)+" AND nota_vencimiento = 'último bueno'"); n != 1 {
		t.Error("un UPDATE rechazado cambió nota_vencimiento")
	}
}
