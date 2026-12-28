// RF-36 (propuesta 0143): producto.vence_el es un día "AAAA-MM-DD" o NULL.
package migrations_test

import "testing"

func TestMigracion_VenceEl(t *testing.T) {
	b := abrir(t)
	id := productoDePrueba(t, b, "Queso cremoso")
	if n := contar(t, b, "SELECT count(*) FROM producto WHERE id = "+itoa(id)+" AND vence_el IS NULL"); n != 1 {
		t.Error("un producto nuevo no nació sin vencimiento")
	}
	const cambiar = `UPDATE producto SET vence_el = ? WHERE id = ?`
	for _, v := range []any{nil, "2027-01-20", "2028-02-29"} {
		if err := exec(t, b, cambiar, v, id); err != nil {
			t.Errorf("%v rechazado: %v", v, err)
		}
	}
	for _, v := range []any{"", "20/1", "2027-02-30", "2027-13-01", "2027-01-20T10:00", "Vence 20/1"} {
		if err := exec(t, b, cambiar, v, id); err == nil {
			t.Errorf("%q aceptado; el CHECK lo tiene que rechazar", v)
		}
	}
}
