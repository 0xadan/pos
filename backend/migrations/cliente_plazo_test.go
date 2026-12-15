// T-PC4-07 (RF-86, 7.2): migración 0036_cliente_plazo_dias.sql. Agrega cliente.plazo_dias
// (NULL = usa el plazo general), con CHECK de 1 a 365.
package migrations_test

import "testing"

const insClientePlazo = `INSERT INTO cliente (nombre, limite_centavos, activo, created_at, updated_at, plazo_dias)
	VALUES (?, 0, 1, '2026-12-02T00:30:00.000Z', '2026-12-02T00:30:00.000Z', ?)`

// RF-86, 10.5: 0036 aplicada; NULL, 1 y 365 entran; 0, 366 y negativos fallan.
func TestMigracion0036_PlazoDias(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 36 AND nombre = '0036_cliente_plazo_dias.sql'"); n != 1 {
		t.Fatal("falta 0036_cliente_plazo_dias.sql en schema_migraciones")
	}
	var tipo string
	var notnull int
	if err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT type, \"notnull\" FROM pragma_table_info('cliente') WHERE name = 'plazo_dias'").Scan(&tipo, &notnull); err != nil {
		t.Fatalf("falta cliente.plazo_dias: %v", err)
	}
	if tipo != "INTEGER" || notnull != 0 {
		t.Errorf("columna = %s notnull=%d; quiero INTEGER nullable", tipo, notnull)
	}
	for _, ok := range []any{nil, 1, 30, 365} {
		if _, err := b.Escritor().ExecContext(t.Context(), insClientePlazo, "ok", ok); err != nil {
			t.Errorf("plazo %v rechazado: %v", ok, err)
		}
	}
	for _, mal := range []any{0, 366, -1} {
		if _, err := b.Escritor().ExecContext(t.Context(), insClientePlazo, "mal", mal); err == nil {
			t.Errorf("aceptó plazo %v", mal)
		}
	}
}

// RF-86: los clientes que ya existían (el cliente de mostrador, si lo hay, o cualquier fila vieja) quedan en NULL.
func TestMigracion0036_ExistentesEnNull(t *testing.T) {
	b := abrir(t)
	if _, err := b.Escritor().ExecContext(t.Context(),
		`INSERT INTO cliente (nombre, limite_centavos, activo, created_at, updated_at) VALUES ('Viejo', 0, 1, '2026-12-02T00:30:00.000Z', '2026-12-02T00:30:00.000Z')`); err != nil {
		t.Fatal(err)
	}
	if n := contar(t, b, "SELECT count(*) FROM cliente WHERE plazo_dias IS NOT NULL"); n != 0 {
		t.Errorf("%d clientes con plazo sin pedirlo; quiero 0", n)
	}
}
