// T-AND1-02 (RF-21), migración 0135: PAGO_CELULAR es de solo agregado.
package migrations_test

import "testing"

func TestMigracionPagoCelular_SoloAgregado(t *testing.T) {
	b := abrir(t)
	disp := cajaPC(t, b)
	// La prueba es de los disparadores: el pago 1 no hace falta que exista.
	if err := exec(t, b, "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
	if err := exec(t, b, "INSERT INTO pago_celular (pago_id, dispositivo_id) VALUES (1, ?)", disp); err != nil {
		t.Fatalf("alta válida: %v", err)
	}
	for nombre, q := range map[string]string{
		"repetir":    "INSERT INTO pago_celular (pago_id, dispositivo_id) VALUES (1, 1)",
		"reemplazar": "INSERT OR REPLACE INTO pago_celular (pago_id, dispositivo_id) VALUES (1, 2)",
		"cambiar":    "UPDATE pago_celular SET dispositivo_id = 2",
		"borrar":     "DELETE FROM pago_celular",
	} {
		if err := exec(t, b, q); err == nil {
			t.Errorf("%s: se aceptó", nombre)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM pago_celular WHERE pago_id = 1 AND dispositivo_id = ?", disp); n != 1 {
		t.Errorf("filas intactas = %d; quiero 1", n)
	}
}
