// RN-29 (T-AND2-05): ANOTACION_CELULAR es de solo agregado y cada clave entra una vez.
package migrations_test

import (
	"strings"
	"testing"
)

const insAnotacion = `INTO anotacion_celular (clave, tipo, huella, usuario_id, subida_por, dispositivo_id, anotada_en, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

func TestAnotacionCelular_SoloAgregadoYClaveUnica(t *testing.T) {
	b := abrir(t)
	u := debeAndar(t, b, "INSERT INTO usuario (nombre, rol, activo, created_at, updated_at) VALUES ('Ana', 'CAJERO', 1, ?, ?)", ahora, ahora)
	h, caja := strings.Repeat("a", 64), cajaPC(t, b)
	debeAndar(t, b, "INSERT "+insAnotacion, "k-1", "FALTANTE", h, u, u, caja, ahora, ahora)
	for nombre, args := range map[string][]any{
		"clave repetida":  {"k-1", "NOTA", h, u, u, caja, ahora, ahora},
		"clave vacía":     {"", "NOTA", h, u, u, caja, ahora, ahora},
		"sin tipo":        {"k-2", "", h, u, u, caja, ahora, ahora},
		"huella corta":    {"k-2", "NOTA", "abc", u, u, caja, ahora, ahora},
		"usuario ajeno":   {"k-2", "NOTA", h, 999, u, caja, ahora, ahora},
		"fecha mal hecha": {"k-2", "NOTA", h, u, u, caja, "2026-12-30", ahora},
	} {
		for _, como := range []string{"INSERT ", "INSERT OR REPLACE "} {
			if err := exec(t, b, como+insAnotacion, args...); err == nil {
				t.Errorf("%s con %s: se aceptó", nombre, como)
			}
		}
	}
	for _, q := range []string{"UPDATE anotacion_celular SET tipo = 'NOTA'", "DELETE FROM anotacion_celular"} {
		if err := exec(t, b, q); err == nil {
			t.Errorf("se aceptó %s", q)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM anotacion_celular WHERE clave = 'k-1' AND tipo = 'FALTANTE'"); n != 1 {
		t.Errorf("filas = %d", n)
	}
}
