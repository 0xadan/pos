// RF-07, RN-16: migración 0014_cuentas_cobro_mp.sql (T-PC2-02, tanda 1). Sin
// columnas nuevas: MP exige token y mp_user_id, la caja exige sucursal y no se
// repite mp_user_id entre cuentas MP activas.
package migrations_test

import (
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

// RF-07
func TestMigracion0014_CuentasMP(t *testing.T) {
	previas := fstest.MapFS{}
	hasta0014 := fstest.MapFS{}
	entradas, err := fs.ReadDir(migrations.Archivos, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entradas {
		if e.Name() >= "0015" {
			continue
		}
		raw, err := fs.ReadFile(migrations.Archivos, e.Name())
		if err != nil {
			t.Fatal(err)
		}
		hasta0014[e.Name()] = &fstest.MapFile{Data: raw}
		if e.Name() < "0014" {
			previas[e.Name()] = &fstest.MapFile{Data: raw}
		}
	}

	ruta := filepath.Join(t.TempDir(), "pos.db")
	vieja, err := db.Abrir(t.Context(), ruta, previas)
	if err != nil {
		t.Fatal(err)
	}
	debeAndar(t, vieja, `INSERT INTO cuit_monotributo (cuit, razon_social, created_at, updated_at)
		VALUES ('20123456786', 'Almacén', ?, ?)`, ahora, ahora)
	const insManual = `INSERT INTO cuenta_cobro (cuit, tipo, nombre, alias, admite_transferencia, created_at, updated_at)
		VALUES ('20123456786', 'MANUAL', ?, 'almacen.b.mp', 1, ?, ?)`
	manual := debeAndar(t, vieja, insManual, "Cuenta B", ahora, ahora)
	debeAndar(t, vieja, insManual, "Cuenta C", ahora, ahora)
	columnas := contar(t, vieja, "SELECT count(*) FROM pragma_table_info('cuenta_cobro')")
	if err := vieja.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b, err := db.Abrir(t.Context(), ruta, hasta0014)
	if err != nil {
		t.Fatalf("abrir con 0014 sobre base con cuentas: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 14 AND nombre = '0014_cuentas_cobro_mp.sql'"); n != 1 {
		t.Fatal("falta 0014_cuentas_cobro_mp.sql aplicada")
	}
	if n := contar(t, b, "SELECT count(*) FROM pragma_table_info('cuenta_cobro')"); n != columnas {
		t.Errorf("columnas = %d; quiero %d (sin columnas nuevas)", n, columnas)
	}
	if n := contar(t, b, `SELECT count(*) FROM cuenta_cobro WHERE tipo = 'MANUAL' AND alias = 'almacen.b.mp'
		AND activo = 1 AND token_cifrado IS NULL AND mp_user_id IS NULL`); n != 2 {
		t.Errorf("cuentas Manual conservadas = %d; quiero 2", n)
	}

	const ins = `INSERT INTO cuenta_cobro (cuit, tipo, nombre, token_cifrado, mp_user_id, mp_store_id,
		mp_external_pos_id, admite_transferencia, activo, deleted_at, created_at, updated_at)
		VALUES ('20123456786', ?, ?, ?, ?, ?, ?, 1, ?, ?, ?, ?)`
	alta := func(tipo, nombre string, token, user, sucursal, caja any, activo bool) error {
		var baja any
		if !activo {
			baja = ahora
		}
		return exec(t, b, ins, tipo, nombre, token, user, sucursal, caja, activo, baja, ahora, ahora)
	}

	for _, c := range []struct {
		nombre                      string
		tipo                        string
		token, user, sucursal, caja any
	}{
		{"MP sin token", "MP", nil, "900", nil, nil},
		{"MP con token vacío", "MP", "", "900", nil, nil},
		{"MP sin mp_user_id", "MP", "v1:x", nil, nil, nil},
		{"MP con mp_user_id vacío", "MP", "v1:x", "", nil, nil},
		{"MP con caja sin sucursal", "MP", "v1:x", "900", nil, "CAJA1"},
		{"Manual con caja sin sucursal", "MANUAL", nil, "900", nil, "CAJA1"},
	} {
		if alta(c.tipo, c.nombre, c.token, c.user, c.sucursal, c.caja, true) == nil {
			t.Errorf("alta %s: se aceptó", c.nombre)
		}
	}

	// Conectar: la cuenta Manual pasa a MP.
	const conectar = `UPDATE cuenta_cobro SET tipo = 'MP', token_cifrado = 'v1:a', mp_user_id = '111' WHERE id = ?`
	if err := exec(t, b, conectar, manual); err != nil {
		t.Fatalf("conectar la cuenta Manual: %v", err)
	}
	for _, set := range []string{
		"token_cifrado = NULL",
		"mp_user_id = NULL",
		"mp_external_pos_id = 'CAJA1'",
	} {
		if exec(t, b, "UPDATE cuenta_cobro SET "+set+" WHERE id = ?", manual) == nil {
			t.Errorf("cambio en cuenta MP aceptado: %s", set)
		}
	}
	if err := exec(t, b, "UPDATE cuenta_cobro SET mp_store_id = 'S1', mp_external_pos_id = 'CAJA1' WHERE id = ?", manual); err != nil {
		t.Fatalf("elegir sucursal y caja: %v", err)
	}
	if exec(t, b, "UPDATE cuenta_cobro SET mp_store_id = NULL WHERE id = ?", manual) == nil {
		t.Error("se quitó la sucursal dejando la caja")
	}

	// mp_user_id repetido: solo cuenta entre MP activas.
	if alta("MP", "Repetida", "v1:b", "111", nil, nil, true) == nil {
		t.Error("alta con mp_user_id repetido en activas: se aceptó")
	}
	if err := alta("MP", "Baja 1", "v1:b", "111", nil, nil, false); err != nil {
		t.Errorf("MP inactiva con mp_user_id repetido: %v", err)
	}
	if err := alta("MP", "Baja 2", "v1:b", "111", nil, nil, false); err != nil {
		t.Errorf("segunda MP inactiva repetida: %v", err)
	}
	if err := alta("MANUAL", "Quitada", nil, "111", nil, nil, true); err != nil {
		t.Errorf("Manual activa que conserva mp_user_id: %v", err)
	}
	for _, q := range []string{
		"UPDATE cuenta_cobro SET activo = 1, deleted_at = NULL WHERE nombre = 'Baja 1'",
		"UPDATE cuenta_cobro SET tipo = 'MP', token_cifrado = 'v1:c' WHERE nombre = 'Quitada'",
		"UPDATE OR REPLACE cuenta_cobro SET tipo = 'MP', token_cifrado = 'v1:c' WHERE nombre = 'Quitada'",
		`INSERT OR REPLACE INTO cuenta_cobro (cuit, tipo, nombre, token_cifrado, mp_user_id, admite_transferencia, created_at, updated_at)
			SELECT cuit, 'MP', 'Pisadora', 'v1:d', '111', 1, created_at, updated_at FROM cuenta_cobro WHERE nombre = 'Cuenta B'`,
	} {
		if exec(t, b, q) == nil {
			t.Errorf("se permitió: %s", q)
		}
	}
	if n := contar(t, b, `SELECT count(*) FROM cuenta_cobro WHERE id = ? AND tipo = 'MP' AND activo = 1
		AND token_cifrado = 'v1:a' AND mp_user_id = '111'`, manual); n != 1 {
		t.Error("la cuenta conectada cambió o desapareció")
	}

	// Baja conserva el token; quitar vuelve a Manual y conserva mp_user_id.
	if err := exec(t, b, "UPDATE cuenta_cobro SET activo = 0, deleted_at = ? WHERE id = ?", ahora, manual); err != nil {
		t.Errorf("baja de cuenta MP: %v", err)
	}
	if err := exec(t, b, `UPDATE cuenta_cobro SET activo = 1, deleted_at = NULL, tipo = 'MANUAL', token_cifrado = NULL,
		mp_store_id = NULL, mp_external_pos_id = NULL WHERE id = ?`, manual); err != nil {
		t.Errorf("quitar la conexión: %v", err)
	}
}
