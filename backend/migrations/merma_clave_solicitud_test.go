package migrations_test

import (
	"strings"
	"testing"
)

// RF-51 (F-044): merma_consumo.clave_solicitud es única, opcional y no se pisa.
func TestMigracionMermaClaveSolicitud(t *testing.T) {
	b := abrir(t)
	if _, err := b.Escritor().ExecContext(t.Context(), "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
	insertar := func(verbo string, clave any) error {
		_, err := b.Escritor().ExecContext(t.Context(), verbo+` INTO merma_consumo (producto_id, usuario_id, tipo, cantidad_milesimas,
			costo_unitario_centavos, costo_real, motivo, fecha_hora, clave_solicitud) VALUES (1, 1, 'MERMA', 1000, 100, 1, 'Rota', ?, ?)`, ahora, clave)
		return err
	}
	for i, clave := range []any{nil, nil, "b-1", "b-2", strings.Repeat("x", 100)} {
		if err := insertar("INSERT", clave); err != nil {
			t.Fatalf("alta %d: %v", i, err)
		}
	}
	for nombre, clave := range map[string]any{"vacía": "", "larga": strings.Repeat("x", 101)} {
		if insertar("INSERT", clave) == nil {
			t.Errorf("se aceptó la clave %s", nombre)
		}
	}
	for _, verbo := range []string{"INSERT", "INSERT OR REPLACE"} {
		if err := insertar(verbo, "b-1"); err == nil || !strings.Contains(err.Error(), "clave de solicitud") {
			t.Errorf("%s con la clave usada = %v", verbo, err)
		}
	}
	if _, err := b.Escritor().ExecContext(t.Context(), "DROP TRIGGER merma_consumo_clave_solicitud_alta"); err != nil {
		t.Fatal(err)
	}
	if err := insertar("INSERT", "b-1"); err == nil || !strings.Contains(err.Error(), "UNIQUE") {
		t.Errorf("sin el trigger = %v; quiero el índice único", err)
	}
	if n := contar(t, b, "SELECT count(*) FROM merma_consumo"); n != 5 {
		t.Errorf("bajas = %d; quiero 5", n)
	}
}
