package migrations_test

import (
	"strings"
	"testing"
)

// RF-50 RF-69 (ADR 0019): movimiento_caja.clave_solicitud es única, opcional y no se pisa.
func TestMigracionMovimientoCajaClaveSolicitud(t *testing.T) {
	b := abrir(t)
	for _, q := range []string{"PRAGMA foreign_keys = OFF", "DROP TRIGGER movimiento_caja_turno_abierto"} {
		if _, err := b.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	insertar := func(verbo string, clave any) error {
		_, err := b.Escritor().ExecContext(t.Context(), verbo+` INTO movimiento_caja (turno_id, usuario_id, tipo, monto_centavos, fecha_hora, created_at, clave_solicitud)
			VALUES (1, 1, 'RETIRO', 100, ?, ?, ?)`, ahora, ahora, clave)
		return err
	}
	for i, clave := range []any{nil, nil, "m-1", "m-2", strings.Repeat("x", 100)} {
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
		if err := insertar(verbo, "m-1"); err == nil || !strings.Contains(err.Error(), "clave de solicitud") {
			t.Errorf("%s con la clave usada = %v", verbo, err)
		}
	}
	if _, err := b.Escritor().ExecContext(t.Context(), "DROP TRIGGER movimiento_caja_clave_solicitud_alta"); err != nil {
		t.Fatal(err)
	}
	if err := insertar("INSERT", "m-1"); err == nil || !strings.Contains(err.Error(), "UNIQUE") {
		t.Errorf("sin el trigger = %v; quiero el índice único", err)
	}
	if n := contar(t, b, "SELECT count(*) FROM movimiento_caja"); n != 5 {
		t.Errorf("movimientos = %d; quiero 5", n)
	}
}
