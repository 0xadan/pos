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

// RF-25 RN-07 (0074): las copias que ya existían y su cola de subida quedan igual, entra la copia a mano (sin turno) y
// el registro sigue siendo de solo agregado.
func TestMigracion0074_BackupManual(t *testing.T) {
	hasta := func(n int) fstest.MapFS {
		out := fstest.MapFS{}
		nombres, err := fs.Glob(migrations.Archivos, "*.sql")
		if err != nil {
			t.Fatal(err)
		}
		for _, nombre := range nombres[:n] {
			b, err := fs.ReadFile(migrations.Archivos, nombre)
			if err != nil {
				t.Fatal(err)
			}
			out[nombre] = &fstest.MapFile{Data: b}
		}
		return out
	}
	ruta := filepath.Join(t.TempDir(), "pos.db")
	vieja, err := db.Abrir(t.Context(), ruta, hasta(73))
	if err != nil {
		t.Fatal(err)
	}
	const f = "'2026-12-23T00:00:00.000Z'"
	sha := strings.Repeat("a", 64)
	for _, q := range []string{
		`INSERT INTO usuario (id, nombre, rol, activo, created_at, updated_at) VALUES (1, 'Dueño', 'DUENO', 1, ` + f + `, ` + f + `)`,
		`INSERT INTO caja_turno (id, usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, cierre, esperado_efectivo_centavos,
			contado_efectivo_centavos, diferencia_centavos, created_at) VALUES (1, 1, 1, 'CERRADO', 0, ` + f + `, ` + f + `, 0, 0, 0, ` + f + `)`,
		`INSERT INTO backup (id, turno_id, origen, estado, archivo, tamano_bytes, sha256, created_at)
			VALUES (7, 1, 'CIERRE_Z', 'CREADO', 'a.posbkp', 10, '` + sha + `', ` + f + `)`,
		`INSERT INTO backup_subida (backup_id, estado, drive_file_id, intentos, subido_en, created_at, updated_at)
			VALUES (7, 'SUBIDO', 'remoto', 2, ` + f + `, ` + f + `, ` + f + `)`,
	} {
		if _, err := vieja.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
	}
	if err := vieja.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Cerrar() }()
	var turno, intentos int
	var remoto, origen string
	if err := b.Lector().QueryRowContext(t.Context(), `SELECT b.turno_id, b.origen, s.drive_file_id, s.intentos
		FROM backup b JOIN backup_subida s ON s.backup_id = b.id WHERE b.id = 7`).Scan(&turno, &origen, &remoto, &intentos); err != nil {
		t.Fatal(err)
	}
	if turno != 1 || origen != "CIERRE_Z" || remoto != "remoto" || intentos != 2 {
		t.Errorf("la copia vieja cambió: %d %s %s %d", turno, origen, remoto, intentos)
	}
	ejecutar := func(q string) error {
		_, err := b.Escritor().ExecContext(t.Context(), q)
		return err
	}
	manual := `INSERT INTO backup (turno_id, origen, estado, archivo, tamano_bytes, sha256, created_at)
		VALUES (NULL, 'MANUAL', 'CREADO', 'm.posbkp', 10, '` + sha + `', ` + f + `)`
	for range 2 { // varias copias a mano, sin turno
		if err := ejecutar(manual); err != nil {
			t.Fatal(err)
		}
	}
	for _, mala := range []string{
		`INSERT INTO backup (turno_id, origen, estado, created_at) VALUES (NULL, 'CIERRE_Z', 'SIN_FRASE', ` + f + `)`,
		`INSERT INTO backup (turno_id, origen, estado, created_at) VALUES (1, 'MANUAL', 'SIN_FRASE', ` + f + `)`,
		`INSERT OR REPLACE INTO backup (turno_id, origen, estado, created_at) VALUES (1, 'CIERRE_Z', 'SIN_FRASE', ` + f + `)`,
		"UPDATE backup SET estado = 'FALLIDO' WHERE id = 7",
		"DELETE FROM backup WHERE id = 7",
		"DELETE FROM backup_subida WHERE backup_id = 7",
		"UPDATE backup_subida SET intentos = 3 WHERE backup_id = 7",
		`INSERT INTO backup_subida (backup_id, estado, intentos, created_at, updated_at) VALUES (99, 'PENDIENTE', 0, ` + f + `, ` + f + `)`,
	} {
		if err := ejecutar(mala); err == nil {
			t.Errorf("aceptó: %s", mala)
		}
	}
	var rotas int
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM pragma_foreign_key_check").Scan(&rotas); err != nil || rotas != 0 {
		t.Errorf("claves foráneas rotas = %d (%v)", rotas, err)
	}
}
