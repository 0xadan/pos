package migrations_test

import "testing"

// RF-71 (0069): solo las claves conocidas y un valor positivo dentro del tope de los importes.
func TestMigracion0069_AjusteSistema(t *testing.T) {
	b := abrir(t)
	insertar := func(clave string, valor int64) error {
		_, err := b.Escritor().ExecContext(t.Context(),
			"INSERT INTO ajuste_sistema (clave, valor, updated_at) VALUES (?, ?, '2026-12-23T00:00:00.000Z')", clave, valor)
		return err
	}
	if err := insertar("fiado_limite_defecto_centavos", 15_000_000); err != nil {
		t.Fatal(err)
	}
	if err := insertar("primer_uso_terminado", 1); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		clave string
		valor int64
	}{{"otra", 1}, {"primer_uso_terminado", 0}} {
		if err := insertar(c.clave, c.valor); err == nil {
			t.Errorf("aceptó %s=%d", c.clave, c.valor)
		}
	}
}
