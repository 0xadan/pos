package migrations_test

import (
	"strings"
	"testing"
)

// RF-33 RF-35 (ADR 0084): devolucion.clave_solicitud es única, opcional y no se pisa.
func TestMigracionDevolucionClaveSolicitud(t *testing.T) {
	b := abrir(t)
	if _, err := b.Escritor().ExecContext(t.Context(), `PRAGMA foreign_keys = OFF`); err != nil {
		t.Fatal(err)
	}
	insertar := func(verbo string, clave any) error {
		_, err := b.Escritor().ExecContext(t.Context(), verbo+` INTO devolucion (tipo, usuario_id, motivo, total, monto_centavos, fecha_hora, created_at, clave_solicitud)
			VALUES ('SENA', 1, 'x', 1, 100, ?, ?, ?)`, ahora, ahora, clave)
		return err
	}
	for i, clave := range []any{nil, nil, "d-1", "d-2", strings.Repeat("x", 100)} {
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
		if err := insertar(verbo, "d-1"); err == nil || !strings.Contains(err.Error(), "clave de solicitud") {
			t.Errorf("%s con la clave usada = %v", verbo, err)
		}
	}
	if _, err := b.Escritor().ExecContext(t.Context(), "DROP TRIGGER devolucion_clave_solicitud_alta"); err != nil {
		t.Fatal(err)
	}
	if err := insertar("INSERT", "d-1"); err == nil || !strings.Contains(err.Error(), "UNIQUE") {
		t.Errorf("sin el trigger = %v; quiero el índice único", err)
	}
	if n := contar(t, b, "SELECT count(*) FROM devolucion"); n != 5 {
		t.Errorf("devoluciones = %d; quiero 5", n)
	}
}
