// RF-25 RN-07 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (T-PC4-03 a, tanda C).
// Migración 0033_backup_drive.sql: tablas backup, backup_subida y drive_conexion,
// y sus triggers de solo agregado. SQLite en t.TempDir() con las migraciones embebidas.
package sqlite_test

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

var (
	ahora  = time.Date(2026, 12, 12, 21, 0, 0, 0, time.UTC)
	sha64  = strings.Repeat("ab", 32)
	turnoZ = int64(7)
)

type bd struct {
	t    *testing.T
	base *db.Base
}

func nuevaBD(t *testing.T) *bd {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	e := &bd{t: t, base: b}
	var usuario int64
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT id FROM usuario ORDER BY id LIMIT 1").Scan(&usuario); err != nil {
		// Sin Dueño sembrado: una fila mínima alcanza para la clave foránea.
		r := e.exec("INSERT INTO usuario (nombre, rol, activo, created_at, updated_at) VALUES ('Dueño', 'DUENO', 1, ?, ?)", db.Fecha(ahora), db.Fecha(ahora))
		usuario = r
	}
	var caja int64
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&caja); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{turnoZ, 8} {
		f := db.Fecha(ahora)
		e.exec(`INSERT INTO caja_turno (id, usuario_id, dispositivo_id, estado, fondo_fijo_centavos,
			esperado_efectivo_centavos, contado_efectivo_centavos, diferencia_centavos, apertura, cierre, created_at)
			VALUES (?, ?, ?, 'CERRADO', 2000000, 2000000, 2000000, 0, ?, ?, ?)`, id, usuario, caja, f, f, f)
	}
	return e
}

func (e *bd) exec(q string, args ...any) int64 {
	e.t.Helper()
	r, err := e.base.Escritor().ExecContext(e.t.Context(), q, args...)
	if err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	id, _ := r.LastInsertId()
	return id
}

// falla exige que la sentencia sea rechazada por la base.
func (e *bd) falla(que, q string, args ...any) {
	e.t.Helper()
	if _, err := e.base.Escritor().ExecContext(e.t.Context(), q, args...); err == nil {
		e.t.Errorf("%s: la base lo aceptó; quiero que lo rechace", que)
	}
}

func (e *bd) contar(q string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.base.Lector().QueryRowContext(e.t.Context(), q, args...).Scan(&n); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	return n
}

func (e *bd) backupCreado(turno int64) int64 {
	e.t.Helper()
	return e.exec(`INSERT INTO backup (turno_id, origen, estado, archivo, tamano_bytes, sha256, created_at)
		VALUES (?, 'CIERRE_Z', 'CREADO', 'pos-backup-20261212-turno7.posbkp', 3145738, ?, ?)`, turno, sha64, db.Fecha(ahora))
}

func (e *bd) cola(backup int64, estado string) {
	e.t.Helper()
	f := db.Fecha(ahora)
	e.exec(`INSERT INTO backup_subida (backup_id, estado, intentos, proximo_intento, created_at, updated_at)
		VALUES (?, ?, 0, ?, ?, ?)`, backup, estado, f, f, f)
}

// RF-25 RN-07 CP-19: las tres tablas existen, son STRICT y drive_conexion
// nace como fila única DESCONECTADA.
func TestMigracion0033_TablasYTriggers(t *testing.T) {
	e := nuevaBD(t)
	for _, tabla := range []string{"backup", "backup_subida", "drive_conexion"} {
		var estricta int
		err := e.base.Lector().QueryRowContext(t.Context(), "SELECT strict FROM pragma_table_list WHERE name = ?", tabla).Scan(&estricta)
		if err == sql.ErrNoRows {
			t.Errorf("no existe la tabla %s (migración 0033_backup_drive.sql)", tabla)
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if estricta != 1 {
			t.Errorf("la tabla %s no es STRICT", tabla)
		}
	}

	var estado string
	var carpeta sql.NullString
	if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT estado, carpeta_id FROM drive_conexion WHERE id = 1").Scan(&estado, &carpeta); err != nil {
		t.Fatalf("drive_conexion id=1: %v", err)
	}
	if estado != "DESCONECTADA" || carpeta.Valid {
		t.Errorf("drive_conexion inicial = %q carpeta=%v; quiero DESCONECTADA sin carpeta", estado, carpeta)
	}
	if n := e.contar("SELECT count(*) FROM drive_conexion"); n != 1 {
		t.Errorf("drive_conexion tiene %d filas; quiero 1", n)
	}
	e.falla("segunda fila de drive_conexion", "INSERT INTO drive_conexion (id, estado, updated_at) VALUES (2, 'DESCONECTADA', ?)", db.Fecha(ahora))
	e.falla("estado de conexión inválido", "UPDATE drive_conexion SET estado = 'LISTA' WHERE id = 1")

	t.Run("backup: CREADO exige archivo, tamaño y sha256", func(t *testing.T) {
		f := db.Fecha(ahora)
		e.falla("CREADO sin archivo", "INSERT INTO backup (turno_id, origen, estado, tamano_bytes, sha256, created_at) VALUES (7, 'CIERRE_Z', 'CREADO', 10, ?, ?)", sha64, f)
		e.falla("CREADO sin tamaño", "INSERT INTO backup (turno_id, origen, estado, archivo, sha256, created_at) VALUES (7, 'CIERRE_Z', 'CREADO', 'a.posbkp', ?, ?)", sha64, f)
		e.falla("CREADO sin sha256", "INSERT INTO backup (turno_id, origen, estado, archivo, tamano_bytes, created_at) VALUES (7, 'CIERRE_Z', 'CREADO', 'a.posbkp', 10, ?)", f)
		e.falla("sha256 de 63 caracteres", "INSERT INTO backup (turno_id, origen, estado, archivo, tamano_bytes, sha256, created_at) VALUES (7, 'CIERRE_Z', 'CREADO', 'a.posbkp', 10, ?, ?)", sha64[:63], f)
		e.falla("FALLIDO con archivo", "INSERT INTO backup (turno_id, origen, estado, archivo, tamano_bytes, sha256, error, created_at) VALUES (7, 'CIERRE_Z', 'FALLIDO', 'a.posbkp', 10, ?, 'fallo_crear', ?)", sha64, f)
		e.falla("estado inexistente", "INSERT INTO backup (turno_id, origen, estado, created_at) VALUES (7, 'CIERRE_Z', 'LISTO', ?)", f)
		e.falla("origen inexistente", "INSERT INTO backup (turno_id, origen, estado, created_at) VALUES (7, 'MANUAL', 'SIN_FRASE', ?)", f)
		e.falla("turno inexistente", "INSERT INTO backup (turno_id, origen, estado, created_at) VALUES (999, 'CIERRE_Z', 'SIN_FRASE', ?)", f)
		e.falla("fecha mal formada", "INSERT INTO backup (turno_id, origen, estado, created_at) VALUES (7, 'CIERRE_Z', 'SIN_FRASE', '2026-12-12 21:00')")
		if n := e.contar("SELECT count(*) FROM backup"); n != 0 {
			t.Fatalf("quedaron %d filas de backup tras los rechazos", n)
		}
		e.backupCreado(7)
		e.exec("INSERT INTO backup (turno_id, origen, estado, error, created_at) VALUES (8, 'CIERRE_Z', 'SIN_FRASE', 'sin_frase', ?)", f)
	})

	t.Run("backup: UNIQUE(turno_id) y sin reemplazo", func(t *testing.T) {
		e.falla("segundo backup del mismo turno", "INSERT INTO backup (turno_id, origen, estado, error, created_at) VALUES (7, 'CIERRE_Z', 'SIN_FRASE', 'sin_frase', ?)", db.Fecha(ahora))
		e.falla("INSERT OR REPLACE del mismo turno", "INSERT OR REPLACE INTO backup (turno_id, origen, estado, error, created_at) VALUES (7, 'CIERRE_Z', 'SIN_FRASE', 'sin_frase', ?)", db.Fecha(ahora))
		if n := e.contar("SELECT count(*) FROM backup WHERE turno_id = 7 AND estado = 'CREADO'"); n != 1 {
			t.Errorf("el backup CREADO del turno 7 no sobrevivió al reemplazo (%d filas)", n)
		}
	})

	t.Run("backup_subida: SUBIDO exige subido_en y drive_file_id", func(t *testing.T) {
		id := e.contar("SELECT id FROM backup WHERE turno_id = 7")
		f := db.Fecha(ahora)
		e.falla("SUBIDO sin subido_en ni id", "INSERT INTO backup_subida (backup_id, estado, intentos, proximo_intento, created_at, updated_at) VALUES (?, 'SUBIDO', 1, ?, ?, ?)", id, f, f, f)
		e.falla("SUBIDO sin id", "INSERT INTO backup_subida (backup_id, estado, intentos, proximo_intento, subido_en, created_at, updated_at) VALUES (?, 'SUBIDO', 1, ?, ?, ?, ?)", id, f, f, f, f)
		e.falla("PENDIENTE con subido_en", "INSERT INTO backup_subida (backup_id, estado, intentos, proximo_intento, subido_en, drive_file_id, created_at, updated_at) VALUES (?, 'PENDIENTE', 0, ?, ?, 'x', ?, ?)", id, f, f, f, f)
		e.falla("estado inexistente", "INSERT INTO backup_subida (backup_id, estado, intentos, proximo_intento, created_at, updated_at) VALUES (?, 'LISTA', 0, ?, ?, ?)", id, f, f, f)
		e.falla("ultimo_error de texto libre", "INSERT INTO backup_subida (backup_id, estado, intentos, proximo_intento, ultimo_error, created_at, updated_at) VALUES (?, 'PENDIENTE', 1, ?, 'connection refused 10.0.0.1', ?, ?)", id, f, f, f)
		e.exec(`INSERT INTO backup_subida (backup_id, estado, intentos, proximo_intento, created_at, updated_at)
			VALUES (?, 'PENDIENTE', 0, ?, ?, ?)`, id, f, f, f)
		for _, c := range []string{"sin_red", "limite", "servidor", "drive_lleno", "archivo_faltante", "archivo_alterado", "rechazado"} {
			if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE backup_subida SET ultimo_error = ? WHERE backup_id = ?", c, id); err != nil {
				t.Errorf("ultimo_error %q de la lista cerrada rechazado: %v", c, err)
			}
		}
		e.falla("ultimo_error de texto libre en UPDATE", "UPDATE backup_subida SET ultimo_error = 'timeout' WHERE backup_id = ?", id)
	})

	t.Run("backup_subida: solo para backups CREADO", func(t *testing.T) {
		sinFrase := e.contar("SELECT id FROM backup WHERE turno_id = 8")
		f := db.Fecha(ahora)
		e.falla("cola de un backup SIN_FRASE", "INSERT INTO backup_subida (backup_id, estado, intentos, proximo_intento, created_at, updated_at) VALUES (?, 'PENDIENTE', 0, ?, ?, ?)", sinFrase, f, f, f)
		e.falla("cola de un backup inexistente", "INSERT INTO backup_subida (backup_id, estado, intentos, proximo_intento, created_at, updated_at) VALUES (999, 'PENDIENTE', 0, ?, ?, ?)", f, f, f)
	})

	t.Run("índice parcial de la cola", func(t *testing.T) {
		var sqlIdx string
		err := e.base.Lector().QueryRowContext(t.Context(),
			"SELECT sql FROM sqlite_master WHERE type = 'index' AND tbl_name = 'backup_subida' AND sql LIKE '%proximo_intento%' AND sql LIKE '%PENDIENTE%'").Scan(&sqlIdx)
		if err != nil {
			t.Errorf("falta el índice parcial (proximo_intento) WHERE estado = 'PENDIENTE': %v", err)
		}
	})
}

// RF-25 RN-07: backup y backup_subida son tablas de registro (solo agregado).
func TestSoloAgregar_Backup(t *testing.T) {
	e := nuevaBD(t)
	bk := e.backupCreado(7)
	e.cola(bk, "PENDIENTE")

	e.falla("UPDATE de backup", "UPDATE backup SET archivo = 'otro.posbkp' WHERE id = ?", bk)
	e.falla("UPDATE del sha256", "UPDATE backup SET sha256 = ? WHERE id = ?", strings.Repeat("cd", 32), bk)
	e.falla("DELETE de backup", "DELETE FROM backup WHERE id = ?", bk)
	e.falla("DELETE de backup_subida", "DELETE FROM backup_subida WHERE backup_id = ?", bk)
	e.falla("cambiar backup_id de la cola", "UPDATE backup_subida SET backup_id = 999 WHERE backup_id = ?", bk)

	t.Run("drive_file_id no cambia una vez puesto, salvo volver a NULL fuera de SUBIDO", func(t *testing.T) {
		e.exec("UPDATE backup_subida SET drive_file_id = 'id-a' WHERE backup_id = ?", bk)
		e.falla("cambiar el id", "UPDATE backup_subida SET drive_file_id = 'id-b' WHERE backup_id = ?", bk)
		e.exec("UPDATE backup_subida SET drive_file_id = NULL WHERE backup_id = ?", bk)
		e.exec("UPDATE backup_subida SET drive_file_id = 'id-c' WHERE backup_id = ?", bk)
	})

	t.Run("transiciones normales de la cola se permiten", func(t *testing.T) {
		f := db.Fecha(ahora)
		e.exec("UPDATE backup_subida SET estado = 'SUBIENDO', ultimo_intento_en = ?, updated_at = ? WHERE backup_id = ?", f, f, bk)
		e.exec("UPDATE backup_subida SET estado = 'PENDIENTE', intentos = 1, ultimo_error = 'sin_red', updated_at = ? WHERE backup_id = ?", f, bk)
		e.exec("UPDATE backup_subida SET estado = 'ERROR', ultimo_error = 'drive_lleno', updated_at = ? WHERE backup_id = ?", f, bk)
		e.exec("UPDATE backup_subida SET estado = 'PENDIENTE', updated_at = ? WHERE backup_id = ?", f, bk)
	})

	t.Run("SUBIDO es final", func(t *testing.T) {
		f := db.Fecha(ahora)
		e.exec("UPDATE backup_subida SET estado = 'SUBIDO', subido_en = ?, updated_at = ? WHERE backup_id = ?", f, f, bk)
		e.falla("SUBIDO → PENDIENTE", "UPDATE backup_subida SET estado = 'PENDIENTE', subido_en = NULL WHERE backup_id = ?", bk)
		e.falla("SUBIDO → ERROR", "UPDATE backup_subida SET estado = 'ERROR', subido_en = NULL WHERE backup_id = ?", bk)
		e.falla("tocar los intentos de un SUBIDO", "UPDATE backup_subida SET intentos = 9 WHERE backup_id = ?", bk)
		e.falla("borrar el id de un SUBIDO", "UPDATE backup_subida SET drive_file_id = NULL WHERE backup_id = ?", bk)
		e.falla("DELETE de un SUBIDO", "DELETE FROM backup_subida WHERE backup_id = ?", bk)
		if n := e.contar("SELECT count(*) FROM backup_subida WHERE estado = 'SUBIDO'"); n != 1 {
			t.Errorf("SUBIDO = %d filas; quiero 1", n)
		}
	})
}

// RF-25 RN-07 (revisión T-PC4-03, hallazgos 1 y 8): INSERT OR REPLACE no dispara
// los triggers de DELETE, y el drive_file_id de una subida en vuelo no se borra.
func TestSoloAgregar_Backup_ReplaceYSubiendo(t *testing.T) {
	e := nuevaBD(t)
	bk := e.backupCreado(7)
	e.cola(bk, "PENDIENTE")
	f := db.Fecha(ahora)

	e.falla("INSERT OR REPLACE de backup_subida", `INSERT OR REPLACE INTO backup_subida (backup_id, estado, intentos, proximo_intento, created_at, updated_at)
		VALUES (?, 'PENDIENTE', 0, ?, ?, ?)`, bk, f, f, f)
	if n := e.contar("SELECT count(*) FROM backup_subida"); n != 1 {
		t.Errorf("backup_subida = %d filas; quiero 1", n)
	}

	e.exec("UPDATE backup_subida SET drive_file_id = 'id-a' WHERE backup_id = ?", bk)
	e.exec("UPDATE backup_subida SET estado = 'SUBIENDO', ultimo_intento_en = ?, updated_at = ? WHERE backup_id = ?", f, f, bk)
	e.falla("borrar el id de una subida en vuelo", "UPDATE backup_subida SET drive_file_id = NULL WHERE backup_id = ?", bk)
	e.exec("UPDATE backup_subida SET estado = 'ERROR', ultimo_error = 'rechazado', updated_at = ? WHERE backup_id = ?", f, bk)
	e.exec("UPDATE backup_subida SET drive_file_id = NULL WHERE backup_id = ?", bk)
}
