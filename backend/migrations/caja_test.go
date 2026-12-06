// RF-20 (apertura del turno de caja, fondo fijo), RF-63 (Más usados fijado al
// abrir), RN-21 y CLAUDE.md (tablas de registro de solo agregado), RNF-12
// (centavos INTEGER, tope $100.000.000), RNF-14 y RNF-15 (fechas UTC con
// milisegundos): migración 0005_caja_turno.sql. Plan T-PC1-09, "Migración
// 0005" y decisiones 8 y 9 (ADR 0011). 0001–0004 intactas.
package migrations_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
)

const sha0004 = "2efe759356900554e8ecc5fe41cbd546f03f284d0f91e4e6712d181ca7f05dcf"

// nuevoTurno inserta un turno ABIERTO con las columnas de cierre en NULL.
func nuevoTurno(t *testing.T, b *db.Base, usuario, dispositivo, fondo int64, apertura string) int64 {
	t.Helper()
	return debeAndar(t, b, `INSERT INTO caja_turno
		(usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
		VALUES (?, ?, 'ABIERTO', ?, ?, ?)`, usuario, dispositivo, fondo, apertura, apertura)
}

// cerrarTurno pasa un turno a CERRADO con los tres importes del cierre
// (T-PC1-18: el trigger caja_turno_cierre_valido de la 0008 los exige y
// pide diferencia = contado − esperado).
func cerrarTurno(t *testing.T, b *db.Base, id int64) {
	t.Helper()
	debeAndar(t, b, `UPDATE caja_turno SET estado = 'CERRADO', cierre = ?,
		esperado_efectivo_centavos = 0, contado_efectivo_centavos = 0, diferencia_centavos = 0
		WHERE id = ?`, luego, id)
}

// 7.2 RNF-14: 0005 existe, quedó registrada con su sha256 y no tocó 0001–0004.
func TestCaja0005_MigracionesAnterioresIntactas(t *testing.T) {
	for _, m := range []struct{ archivo, want string }{
		{"0001_inicial.sql", sha0001},
		{"0002_catalogo.sql", sha0002},
		{"0003_importador_mapeo.sql", sha0003},
		{"0004_secreto.sql", sha0004},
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
	raw, err := os.ReadFile("0005_caja_turno.sql")
	if err != nil {
		t.Fatalf("falta 0005_caja_turno.sql: %v", err)
	}
	suma := sha256.Sum256(raw)
	b := abrir(t)
	if n := contar(t, b,
		"SELECT count(*) FROM schema_migraciones WHERE version = 5 AND nombre = '0005_caja_turno.sql' AND checksum = ?",
		hex.EncodeToString(suma[:])); n != 1 {
		t.Error("falta 0005_caja_turno.sql en schema_migraciones con su sha256")
	}
}

// RF-20 C4 RNF-12: el fondo fijo va de $0 a $100.000.000 (0 a 10000000000
// centavos), entero (STRICT).
func TestCaja0005_FondoFijoLimites(t *testing.T) {
	casos := []struct {
		nombre string
		fondo  any
		ok     bool
	}{
		{"$0 (C4)", int64(0), true},
		{"$100.000.000 (tope)", int64(10_000_000_000), true},
		{"−1 centavo", int64(-1), false},
		{"tope + 1 centavo", int64(10_000_000_001), false},
		{"NULL", nil, false},
		{"texto (STRICT)", "veinte mil", false},
		{"decimal (STRICT)", 20000.5, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			// Base propia: cada aceptado deja un turno ABIERTO (uno solo por base).
			b := abrir(t)
			err := exec(t, b, `INSERT INTO caja_turno
				(usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
				VALUES (?, ?, 'ABIERTO', ?, ?, ?)`, nuevoUsuario(t, b), cajaPC(t, b), c.fondo, ahora, ahora)
			if c.ok && err != nil {
				t.Errorf("se rechazó el fondo %v: %v", c.fondo, err)
			}
			if !c.ok && err == nil {
				t.Errorf("se aceptó el fondo %v", c.fondo)
			}
		})
	}
}

// RF-20, decisión 9: con turno ABIERTO las cuatro columnas de cierre van en
// NULL (RN-22 lo calcula T-PC1-18 al cerrar); CERRADO exige cierre; contado
// y diferencia van juntas; el estado es ABIERTO o CERRADO.
func TestCaja0005_EstadoYColumnasDeCierre(t *testing.T) {
	const ins = `INSERT INTO caja_turno
		(usuario_id, dispositivo_id, estado, fondo_fijo_centavos, esperado_efectivo_centavos,
		 contado_efectivo_centavos, diferencia_centavos, apertura, cierre, created_at)
		VALUES (?, ?, ?, 2000000, ?, ?, ?, ?, ?, ?)`
	casos := []struct {
		nombre                        string
		estado                        any
		esperado, contado, diferencia any
		cierre                        any
		ok                            bool
	}{
		{"ABIERTO sin datos de cierre", "ABIERTO", nil, nil, nil, nil, true},
		{"ABIERTO con esperado", "ABIERTO", int64(2_000_000), nil, nil, nil, false},
		{"ABIERTO con contado y diferencia", "ABIERTO", nil, int64(2_000_000), int64(0), nil, false},
		{"ABIERTO con cierre", "ABIERTO", nil, nil, nil, luego, false},
		{"CERRADO sin cierre", "CERRADO", int64(2_000_000), int64(2_000_000), int64(0), nil, false},
		{"CERRADO con cierre", "CERRADO", int64(2_000_000), int64(2_000_000), int64(0), luego, true},
		{"CERRADO contado sin diferencia", "CERRADO", int64(2_000_000), int64(2_000_000), nil, luego, false},
		{"CERRADO diferencia sin contado", "CERRADO", int64(2_000_000), nil, int64(0), luego, false},
		{"estado en minúsculas", "abierto", nil, nil, nil, nil, false},
		{"estado desconocido", "PAUSADO", nil, nil, nil, nil, false},
		{"estado NULL", nil, nil, nil, nil, nil, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			b := abrir(t)
			err := exec(t, b, ins, nuevoUsuario(t, b), cajaPC(t, b), c.estado,
				c.esperado, c.contado, c.diferencia, ahora, c.cierre, ahora)
			if c.ok && err != nil {
				t.Errorf("se rechazó: %v", err)
			}
			if !c.ok && err == nil {
				t.Error("se aceptó")
			}
		})
	}
}

// RF-20, decisión 9: un solo turno ABIERTO en el local (índice único parcial
// caja_turno_un_abierto); con el anterior CERRADO, el siguiente entra.
func TestCaja0005_UnSoloTurnoAbierto(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, `SELECT count(*) FROM pragma_index_list('caja_turno')
		WHERE name = 'caja_turno_un_abierto' AND "unique" = 1 AND partial = 1`); n != 1 {
		t.Error("falta el índice único parcial caja_turno_un_abierto")
	}
	usuario, caja := nuevoUsuario(t, b), cajaPC(t, b)
	primero := nuevoTurno(t, b, usuario, caja, 2_000_000, ahora)
	err := exec(t, b, `INSERT INTO caja_turno
		(usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
		VALUES (?, ?, 'ABIERTO', 0, ?, ?)`, usuario, caja, luego, luego)
	if err == nil {
		t.Fatal("se aceptó un segundo turno ABIERTO")
	}
	// F4 r1: lo frena caja_turno_sin_reemplazo con su propio mensaje (el
	// adaptador compara contra ese texto, no contra el del driver).
	if !strings.Contains(err.Error(), msgYaHayAbierto) {
		t.Errorf("error %q; quiero %q", err, msgYaHayAbierto)
	}
	// F4 r1: INSERT OR REPLACE con id nuevo tampoco borra el abierto.
	for _, verbo := range []string{"INSERT OR REPLACE", "REPLACE"} {
		err := exec(t, b, verbo+` INTO caja_turno
			(id, usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
			VALUES (?, ?, ?, 'ABIERTO', 0, ?, ?)`, primero+100, usuario, caja, luego, luego)
		if err == nil || !strings.Contains(err.Error(), msgYaHayAbierto) {
			t.Errorf("%s con id nuevo: err = %v; quiero %q", verbo, err, msgYaHayAbierto)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM caja_turno WHERE id = ? AND estado = 'ABIERTO' AND apertura = ?",
		primero, ahora); n != 1 {
		t.Fatal("el turno ABIERTO desapareció o cambió")
	}
	cerrarTurno(t, b, primero)
	segundo := nuevoTurno(t, b, usuario, caja, 0, luego)
	if n := contar(t, b, "SELECT count(*) FROM caja_turno WHERE estado = 'ABIERTO'"); n != 1 {
		t.Errorf("turnos ABIERTO = %d; quiero 1", n)
	}
	// F4 r1: UPDATE OR REPLACE del CERRADO no lo reabre ni borra el abierto.
	err = exec(t, b, `UPDATE OR REPLACE caja_turno SET estado = 'ABIERTO', cierre = NULL WHERE id = ?`, primero)
	if err == nil {
		t.Error("UPDATE OR REPLACE reabrió un turno CERRADO")
	}
	if n := contar(t, b, "SELECT count(*) FROM caja_turno WHERE id = ? AND estado = 'ABIERTO'", segundo); n != 1 {
		t.Error("el turno ABIERTO desapareció")
	}
	if n := contar(t, b, "SELECT count(*) FROM caja_turno WHERE id = ? AND estado = 'CERRADO'", primero); n != 1 {
		t.Error("el turno CERRADO cambió")
	}
}

// msgYaHayAbierto es el RAISE de caja_turno_sin_reemplazo cuando ya hay un
// turno ABIERTO (F4 r1).
const msgYaHayAbierto = "caja_turno: ya hay un turno ABIERTO"

// CLAUDE.md (tablas de registro de solo agregado), RN-21: caja_turno no se
// borra ni se reemplaza; las columnas de apertura no cambian; CERRADO es
// final. Pasar de ABIERTO a CERRADO con cierre sí (lo usa T-PC1-18).
func TestCaja0005_SoloAgregado(t *testing.T) {
	b := abrir(t)
	usuario, caja := nuevoUsuario(t, b), cajaPC(t, b)
	otro := nuevoUsuario(t, b)
	otraCaja := debeAndar(t, b, `INSERT INTO dispositivo (nombre, tipo, activo, created_at, updated_at)
		VALUES ('Celu', 'PWA', 1, ?, ?)`, ahora, ahora)
	id := nuevoTurno(t, b, usuario, caja, 2_000_000, ahora)

	bloqueadas := []struct {
		nombre       string
		sql          string
		args         []any
		soloAgregado bool // el mensaje tiene que decir "solo agregado"
	}{
		{"DELETE", "DELETE FROM caja_turno WHERE id = ?", []any{id}, true},
		{"DELETE de todo", "DELETE FROM caja_turno", nil, true},
		{"INSERT OR REPLACE", `INSERT OR REPLACE INTO caja_turno
			(id, usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
			VALUES (?, ?, ?, 'ABIERTO', 0, ?, ?)`, []any{id, usuario, caja, luego, luego}, true},
		{"REPLACE", `REPLACE INTO caja_turno
			(id, usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
			VALUES (?, ?, ?, 'ABIERTO', 0, ?, ?)`, []any{id, usuario, caja, luego, luego}, true},
		{"UPSERT", `INSERT INTO caja_turno
			(id, usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
			VALUES (?, ?, ?, 'ABIERTO', 0, ?, ?)
			ON CONFLICT(id) DO UPDATE SET fondo_fijo_centavos = excluded.fondo_fijo_centavos`,
			[]any{id, usuario, caja, luego, luego}, true},
		{"cambiar usuario_id", "UPDATE caja_turno SET usuario_id = ? WHERE id = ?", []any{otro, id}, false},
		{"cambiar dispositivo_id", "UPDATE caja_turno SET dispositivo_id = ? WHERE id = ?", []any{otraCaja, id}, false},
		{"cambiar fondo_fijo_centavos", "UPDATE caja_turno SET fondo_fijo_centavos = 0 WHERE id = ?", []any{id}, false},
		{"cambiar apertura", "UPDATE caja_turno SET apertura = ? WHERE id = ?", []any{luego, id}, false},
		{"cambiar created_at", "UPDATE caja_turno SET created_at = ? WHERE id = ?", []any{luego, id}, false},
		{"cambiar id", "UPDATE caja_turno SET id = id + 100 WHERE id = ?", []any{id}, false},
	}
	for _, c := range bloqueadas {
		t.Run(c.nombre, func(t *testing.T) {
			err := exec(t, b, c.sql, c.args...)
			if err == nil {
				t.Fatalf("se permitió %s en caja_turno", c.nombre)
			}
			if c.soloAgregado && !strings.Contains(err.Error(), "solo agregado") {
				t.Errorf("error %q; quiero que diga \"solo agregado\"", err)
			}
		})
	}
	if n := contar(t, b, `SELECT count(*) FROM caja_turno WHERE id = ? AND usuario_id = ? AND dispositivo_id = ?
		AND estado = 'ABIERTO' AND fondo_fijo_centavos = 2000000 AND apertura = ? AND created_at = ?`,
		id, usuario, caja, ahora, ahora); n != 1 {
		t.Fatal("el turno cambió o desapareció")
	}

	// ABIERTO → CERRADO con cierre: permitido (T-PC1-18).
	r, err := b.Escritor().ExecContext(t.Context(), `UPDATE caja_turno SET estado = 'CERRADO', cierre = ?,
		esperado_efectivo_centavos = 2000000, contado_efectivo_centavos = 2000000, diferencia_centavos = 0
		WHERE id = ? AND estado = 'ABIERTO'`, luego, id)
	if err != nil {
		t.Fatalf("ABIERTO → CERRADO: %v", err)
	}
	if n, _ := r.RowsAffected(); n != 1 {
		t.Fatalf("ABIERTO → CERRADO afectó %d filas; quiero 1", n)
	}

	finales := []struct {
		nombre string
		sql    string
	}{
		{"volver a ABIERTO", `UPDATE caja_turno SET estado = 'ABIERTO', cierre = NULL, esperado_efectivo_centavos = NULL,
			contado_efectivo_centavos = NULL, diferencia_centavos = NULL WHERE id = ?`},
		{"cambiar cierre", "UPDATE caja_turno SET cierre = '2030-01-01T00:00:00.000Z' WHERE id = ?"},
		{"cambiar contado", "UPDATE caja_turno SET contado_efectivo_centavos = 1, diferencia_centavos = -1999999 WHERE id = ?"},
		{"DELETE de cerrado", "DELETE FROM caja_turno WHERE id = ?"},
	}
	for _, c := range finales {
		t.Run("CERRADO es final: "+c.nombre, func(t *testing.T) {
			if err := exec(t, b, c.sql, id); err == nil {
				t.Errorf("se permitió %s sobre un turno CERRADO", c.nombre)
			}
		})
	}
	if n := contar(t, b, `SELECT count(*) FROM caja_turno WHERE id = ? AND estado = 'CERRADO' AND cierre = ?
		AND contado_efectivo_centavos = 2000000 AND diferencia_centavos = 0`, id, luego); n != 1 {
		t.Error("el turno CERRADO cambió")
	}
}

// RF-63 ADR 0011: el snapshot de Más usados se escribe una vez al abrir y no
// cambia: sin DELETE, UPDATE ni REPLACE; posición desde 1; un producto una
// sola vez por turno; FKs a turno y producto.
func TestCaja0005_MasUsadoSoloAgregado(t *testing.T) {
	b := abrir(t)
	turno := nuevoTurno(t, b, nuevoUsuario(t, b), cajaPC(t, b), 2_000_000, ahora)
	const ins = "INSERT INTO caja_turno_mas_usado (turno_id, posicion, producto_id, created_at) VALUES (?, ?, ?, ?)"
	// Genéricos 01 y 02 sembrados por 0002 (ids 1 y 2).
	debeAndar(t, b, ins, turno, 1, 1, ahora)
	debeAndar(t, b, ins, turno, 2, 2, ahora)

	malas := []struct {
		nombre       string
		sql          string
		args         []any
		soloAgregado bool
	}{
		{"DELETE", "DELETE FROM caja_turno_mas_usado WHERE turno_id = ? AND posicion = 1", []any{turno}, true},
		{"UPDATE de producto", "UPDATE caja_turno_mas_usado SET producto_id = 3 WHERE turno_id = ? AND posicion = 1", []any{turno}, true},
		{"UPDATE de posición", "UPDATE caja_turno_mas_usado SET posicion = 9 WHERE turno_id = ? AND posicion = 2", []any{turno}, true},
		{"REPLACE", "REPLACE INTO caja_turno_mas_usado (turno_id, posicion, producto_id, created_at) VALUES (?, 1, 3, ?)", []any{turno, luego}, true},
		{"INSERT OR REPLACE", "INSERT OR REPLACE INTO caja_turno_mas_usado (turno_id, posicion, producto_id, created_at) VALUES (?, 2, 4, ?)", []any{turno, luego}, true},
		{"posición 0", ins, []any{turno, 0, 3, ahora}, false},
		{"posición negativa", ins, []any{turno, -1, 3, ahora}, false},
		{"posición repetida (PK)", ins, []any{turno, 1, 3, ahora}, false},
		{"producto repetido en el turno (UNIQUE)", ins, []any{turno, 3, 1, ahora}, false},
		{"turno inexistente (FK)", ins, []any{9999, 1, 3, ahora}, false},
		{"producto inexistente (FK)", ins, []any{turno, 3, 99999, ahora}, false},
		{"turno NULL", ins, []any{nil, 3, 3, ahora}, false},
		{"posición NULL", ins, []any{turno, nil, 3, ahora}, false},
		{"posición texto (STRICT)", ins, []any{turno, "tercera", 3, ahora}, false},
	}
	for _, c := range malas {
		t.Run(c.nombre, func(t *testing.T) {
			err := exec(t, b, c.sql, c.args...)
			if err == nil {
				t.Fatalf("se aceptó %s", c.nombre)
			}
			if c.soloAgregado && !strings.Contains(err.Error(), "solo agregado") {
				t.Errorf("error %q; quiero que diga \"solo agregado\"", err)
			}
		})
	}
	if n := contar(t, b, `SELECT count(*) FROM caja_turno_mas_usado WHERE turno_id = ?
		AND ((posicion = 1 AND producto_id = 1) OR (posicion = 2 AND producto_id = 2))`, turno); n != 2 {
		t.Errorf("el snapshot cambió: %d filas originales; quiero 2", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM caja_turno_mas_usado"); n != 2 {
		t.Errorf("caja_turno_mas_usado tiene %d filas; quiero 2", n)
	}

	// F4 r1: sin rowid no hay forma de reemplazar una fila por rowid.
	if n := contar(t, b, `SELECT count(*) FROM pragma_table_list
		WHERE schema = 'main' AND name = 'caja_turno_mas_usado' AND wr = 1 AND strict = 1`); n != 1 {
		t.Error("caja_turno_mas_usado tiene que ser STRICT y WITHOUT ROWID")
	}

	// El mismo producto en otro turno sí entra (UNIQUE por turno).
	cerrarTurno(t, b, turno)
	otro := nuevoTurno(t, b, nuevoUsuario(t, b), cajaPC(t, b), 0, luego)
	debeAndar(t, b, ins, otro, 1, 1, luego)
}

// 7.2: el turno referencia un usuario y un dispositivo existentes.
func TestCaja0005_FKUsuarioYDispositivo(t *testing.T) {
	b := abrir(t)
	usuario, caja := nuevoUsuario(t, b), cajaPC(t, b)
	const ins = `INSERT INTO caja_turno
		(usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
		VALUES (?, ?, 'ABIERTO', 0, ?, ?)`
	for _, c := range []struct {
		nombre               string
		usuario, dispositivo any
	}{
		{"usuario inexistente", int64(999), caja},
		{"dispositivo inexistente", usuario, int64(999)},
		{"sin usuario", nil, caja},
		{"sin dispositivo", usuario, nil},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			if err := exec(t, b, ins, c.usuario, c.dispositivo, ahora, ahora); err == nil {
				t.Errorf("se aceptó un turno con %s", c.nombre)
			}
		})
	}
	if n := contar(t, b, "SELECT count(*) FROM caja_turno"); n != 0 {
		t.Errorf("caja_turno tiene %d filas; quiero 0", n)
	}
}

// RNF-15: apertura, cierre y created_at del turno y created_at del snapshot
// solo en 2006-01-02T15:04:05.000Z (UTC con milisegundos).
func TestCaja0005_FormatoDeFecha(t *testing.T) {
	b := abrir(t)
	columnas := map[string][]string{
		"caja_turno":           {"apertura", "cierre", "created_at"},
		"caja_turno_mas_usado": {"created_at"},
	}
	for tabla, cols := range columnas {
		var esquema string
		if err := b.Escritor().QueryRowContext(t.Context(),
			"SELECT sql FROM sqlite_schema WHERE type = 'table' AND name = ?", tabla).Scan(&esquema); err != nil {
			t.Fatalf("la tabla %s no existe: %v", tabla, err)
		}
		for _, c := range cols {
			if !strings.Contains(esquema, c+" GLOB '"+patronFecha+"'") {
				t.Errorf("%s.%s sin CHECK de formato de fecha", tabla, c)
			}
		}
	}

	malas := []string{
		"2026-12-02T00:30:00.000+00:00", // con zona
		"2026-12-02T00:30:00Z",          // sin milisegundos
		"2026-12-01T21:30:00.000",       // hora local sin Z
		"2026-12-01T21:30:00.000-03:00", // Buenos Aires
		"2026-12-02 00:30:00.000Z",      // sin T
	}
	// Base propia por caso: un turno ABIERTO aceptado por error taparía los demás.
	casos := []struct{ nombre, sql string }{
		{"apertura", `INSERT INTO caja_turno (usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
			VALUES (?, ?, 'ABIERTO', 0, :mala, :buena)`},
		{"created_at", `INSERT INTO caja_turno (usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
			VALUES (?, ?, 'ABIERTO', 0, :buena, :mala)`},
		{"cierre", `INSERT INTO caja_turno (usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, cierre, created_at)
			VALUES (?, ?, 'CERRADO', 0, :buena, :mala, :buena)`},
	}
	for _, c := range casos {
		for _, m := range malas {
			t.Run(c.nombre+" "+m, func(t *testing.T) {
				b := abrir(t)
				q := strings.NewReplacer(":mala", "'"+m+"'", ":buena", "'"+ahora+"'").Replace(c.sql)
				if err := exec(t, b, q, nuevoUsuario(t, b), cajaPC(t, b)); err == nil {
					t.Errorf("se aceptó %s %q", c.nombre, m)
				}
			})
		}
	}
	turno := nuevoTurno(t, b, nuevoUsuario(t, b), cajaPC(t, b), 0, ahora)
	for _, m := range malas {
		t.Run("Más usados created_at "+m, func(t *testing.T) {
			if err := exec(t, b, `INSERT INTO caja_turno_mas_usado (turno_id, posicion, producto_id, created_at)
				VALUES (?, 1, 1, ?)`, turno, m); err == nil {
				t.Errorf("se aceptó created_at %q en caja_turno_mas_usado", m)
			}
		})
	}
}
