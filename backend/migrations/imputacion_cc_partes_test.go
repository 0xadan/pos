package migrations_test

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

// RF-21 RN-01 (0110): las imputaciones que ya existían y lo que se volvió a facturar quedan iguales; un abono puede
// cubrir la misma deuda en dos partes, una ya facturada y otra no, y ninguna de las dos se repite.
func TestMigracion0110_ImputacionEnDosPartes(t *testing.T) {
	previas := fstest.MapFS{}
	nombres, err := fs.Glob(migrations.Archivos, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, nombre := range nombres {
		if strings.HasSuffix(nombre, "_imputacion_cc_partes.sql") {
			break
		}
		raw, err := fs.ReadFile(migrations.Archivos, nombre)
		if err != nil {
			t.Fatal(err)
		}
		previas[nombre] = &fstest.MapFile{Data: raw}
	}
	ruta := filepath.Join(t.TempDir(), "pos.db")
	vieja, err := db.Abrir(t.Context(), ruta, previas)
	if err != nil {
		t.Fatal(err)
	}
	usuario := nuevoUsuario(t, vieja)
	turno := nuevoTurno(t, vieja, usuario, cajaPC(t, vieja), 0, ahora)
	f := &fixtureImp{t: t, b: vieja, usuario: usuario, turno: turno, cliente: nuevoClienteSQL(t, vieja, "Juan Pérez", nil, nil, 0)}
	cargo, pago := f.mov("CARGO", 800_000), f.mov("PAGO", -500_000)
	f.debeImputar(pago, cargo, 200_000, 0)
	if err := exec(t, vieja, `INSERT INTO imputacion_cc_refacturada (imputacion_id, monto_centavos, created_at) VALUES (1, 150000, ?)`, ahora); err != nil {
		t.Fatal(err)
	}
	f.debeFallar(f.imputar(pago, cargo, 100_000, 1), "antes de 0110 el par no se repite")
	if err := vieja.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	f.b = b
	if n := contar(t, b, `SELECT count(*) FROM imputacion_cc i JOIN imputacion_cc_refacturada r ON r.imputacion_id = i.id
		WHERE i.id = 1 AND i.abono_movimiento_id = ? AND i.cargo_movimiento_id = ? AND i.monto_centavos = 200000 AND i.facturable = 0
		AND i.created_at = ? AND r.monto_centavos = 150000`, pago, cargo, ahora); n != 1 {
		t.Fatal("la imputación vieja cambió")
	}
	if n := contar(t, b, `SELECT count(*) FROM pragma_foreign_key_check`); n != 0 {
		t.Fatalf("claves foráneas rotas: %d", n)
	}
	f.debeImputar(pago, cargo, 100_000, 1)
	f.debeFallar(f.imputar(pago, cargo, 1, 1), "la parte ya facturada, dos veces")
	f.debeFallar(f.imputar(pago, cargo, 1, 0), "la otra parte, dos veces")
	if n := contar(t, b, `SELECT SUM(monto_centavos) FROM imputacion_facturable WHERE abono_movimiento_id = ?`, pago); n != 250_000 {
		t.Fatalf("facturable = %d; quiero 250000", n)
	}
	otro := f.mov("CARGO", 900_000)
	f.debeFallar(f.imputar(pago, otro, 200_001, 0), "por encima del abono, sumando las dos partes")
	for _, q := range []string{
		`UPDATE imputacion_cc SET monto_centavos = 1`, `DELETE FROM imputacion_cc`,
		`UPDATE imputacion_cc_refacturada SET monto_centavos = 1`, `DELETE FROM imputacion_cc_refacturada`,
		`INSERT OR REPLACE INTO imputacion_cc_refacturada (imputacion_id, monto_centavos, created_at) VALUES (1, 1, '` + ahora + `')`,
	} {
		f.debeFallar(exec(t, b, q), q)
	}
}
