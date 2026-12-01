// RNF-04 (secretos cifrados con la clave de datos), RNF-14 y RNF-15:
// migración 0004_secreto.sql (plan T-PC1-07, "Datos"; ADR 0009). Tabla
// STRICT de configuración: propósito ASCII imprimible de 1 a 128, valor
// "v1:…", fechas UTC; admite DELETE (es configuración, no registro).
// 0001–0003 intactas. T-PC1-07 (a).
package migrations_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
	"testing"
)

const sha0003 = "52541214d0b88be8e6f3ce86c451065e5a7525281ad0abf57ba98effd5a51ab0"

// RNF-04 RNF-14 RNF-15
func TestSecreto_0004(t *testing.T) {
	for _, m := range []struct{ archivo, want string }{
		{"0001_inicial.sql", sha0001},
		{"0002_catalogo.sql", sha0002},
		{"0003_importador_mapeo.sql", sha0003},
	} {
		raw, err := os.ReadFile(m.archivo)
		if err != nil {
			t.Fatalf("leer %s: %v", m.archivo, err)
		}
		h := sha256.Sum256(raw)
		if got := hex.EncodeToString(h[:]); got != m.want {
			t.Fatalf("%s cambió (sha256 %s); las migraciones aplicadas no se editan", m.archivo, got)
		}
	}

	raw, err := os.ReadFile("0004_secreto.sql")
	if err != nil {
		t.Fatalf("falta 0004_secreto.sql: %v", err)
	}
	suma := sha256.Sum256(raw)

	b := abrir(t)
	if n := contar(t, b,
		"SELECT count(*) FROM schema_migraciones WHERE version = 4 AND nombre = '0004_secreto.sql' AND checksum = ?",
		hex.EncodeToString(suma[:])); n != 1 {
		t.Error("falta 0004_secreto.sql en schema_migraciones con su sha256")
	}

	var strict int
	if err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT strict FROM pragma_table_list WHERE schema = 'main' AND name = 'secreto'").Scan(&strict); err != nil {
		t.Fatalf("la tabla secreto no existe: %v", err)
	}
	if strict != 1 {
		t.Errorf("secreto strict = %d; quiero 1", strict)
	}

	hay := columnasDe(t, b, "secreto")
	esperadas := []columna{
		{"proposito", "TEXT", 1, 1},
		{"valor_cifrado", "TEXT", 1, 0},
		{"created_at", "TEXT", 1, 0},
		{"updated_at", "TEXT", 1, 0},
	}
	if len(hay) != len(esperadas) {
		t.Errorf("secreto tiene %d columnas; quiero %d", len(hay), len(esperadas))
	}
	for _, q := range esperadas {
		c, ok := hay[q.nombre]
		if !ok {
			t.Errorf("falta secreto.%s", q.nombre)
			continue
		}
		if !strings.EqualFold(c.tipo, q.tipo) || c.notNull != q.notNull || c.pk != q.pk {
			t.Errorf("columna %s = %+v; quiero %+v", q.nombre, c, q)
		}
	}

	var esquema string
	if err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT sql FROM sqlite_schema WHERE type = 'table' AND name = 'secreto'").Scan(&esquema); err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"created_at", "updated_at"} {
		if !strings.Contains(esquema, c+" GLOB '"+patronFecha+"'") {
			t.Errorf("secreto.%s sin CHECK de formato de fecha UTC", c)
		}
	}

	ins := "INSERT INTO secreto (proposito, valor_cifrado, created_at, updated_at) VALUES (?, ?, ?, ?)"
	const valor = "v1:AAAAbbbbCCCC"

	aceptados := []struct {
		nombre string
		args   []any
	}{
		{"propósito de la IA", []any{"llm.clave_api", valor, ahora, ahora}},
		{"propósito de 1", []any{"x", valor, ahora, luego}},
		{"propósito de 128", []any{strings.Repeat("p", 128), valor, ahora, ahora}},
		{"propósito con espacio y signos", []any{"a b~!", "v1:x", ahora, ahora}},
	}
	for _, a := range aceptados {
		t.Run("acepta "+a.nombre, func(t *testing.T) {
			if err := exec(t, b, ins, a.args...); err != nil {
				t.Errorf("se rechazó %s: %v", a.nombre, err)
			}
		})
	}

	rechazos := []struct {
		nombre string
		args   []any
	}{
		{"propósito vacío", []any{"", valor, ahora, ahora}},
		{"propósito de 129", []any{strings.Repeat("q", 129), valor, ahora, ahora}},
		{"propósito no ASCII", []any{"llm.contraseña", valor, ahora, ahora}},
		{"propósito con control", []any{"llm\nclave", valor, ahora, ahora}},
		{"propósito NULL", []any{nil, valor, ahora, ahora}},
		{"valor sin prefijo", []any{"otro.1", "AAAAbbbb", ahora, ahora}},
		{"valor solo prefijo", []any{"otro.2", "v1:", ahora, ahora}},
		{"valor otra versión", []any{"otro.3", "v2:AAAA", ahora, ahora}},
		{"valor vacío", []any{"otro.4", "", ahora, ahora}},
		{"valor NULL", []any{"otro.5", nil, ahora, ahora}},
		{"valor blob (STRICT)", []any{"otro.6", []byte("v1:AAAA"), ahora, ahora}},
		{"created_at sin milisegundos", []any{"otro.7", valor, "2026-12-01T12:00:00Z", ahora}},
		{"updated_at con zona", []any{"otro.8", valor, ahora, "2026-12-01T09:00:00.000-03:00"}},
		{"created_at NULL", []any{"otro.9", valor, nil, ahora}},
		{"updated_at NULL", []any{"otro.10", valor, ahora, nil}},
		{"propósito repetido (PK)", []any{"llm.clave_api", valor, ahora, ahora}},
	}
	for _, r := range rechazos {
		t.Run("rechaza "+r.nombre, func(t *testing.T) {
			if err := exec(t, b, ins, r.args...); err == nil {
				t.Errorf("se aceptó %s", r.nombre)
			}
		})
	}

	// Es configuración, no registro: se puede reemplazar y borrar.
	if err := exec(t, b, "UPDATE secreto SET valor_cifrado = 'v1:ZZZZ', updated_at = ? WHERE proposito = 'llm.clave_api'", luego); err != nil {
		t.Errorf("UPDATE de secreto rechazado: %v", err)
	}
	if err := exec(t, b, "DELETE FROM secreto WHERE proposito = 'llm.clave_api'"); err != nil {
		t.Errorf("DELETE de secreto rechazado: %v", err)
	}
	if n := contar(t, b, "SELECT count(*) FROM secreto WHERE proposito = 'llm.clave_api'"); n != 0 {
		t.Errorf("después del DELETE quedan %d filas", n)
	}
}
