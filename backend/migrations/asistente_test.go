// RN-24, RF-82, 7.2: migración 0045_asistente.sql (T-PC5-10, tanda 1).
// Tablas de solo agregado: asistente_conversacion, asistente_mensaje, asistente_paso.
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

type entornoAsistente struct {
	usuario, dispositivo, conversacion, pedido int64
}

func prepararAsistente(t *testing.T) (*entornoAsistente, func(q string, args ...any) error, func(q string, args ...any) int64, func(q string, args ...any) int) {
	t.Helper()
	b := abrir(t)
	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	conv := debeAndar(t, b, `INSERT INTO asistente_conversacion (usuario_id, dispositivo_id, created_at) VALUES (?, ?, ?)`, usuario, caja, ahora)
	pedido := debeAndar(t, b, `INSERT INTO asistente_mensaje (conversacion_id, rol, texto, created_at) VALUES (?, 'DUENO', 'ventas de hoy', ?)`, conv, ahora)
	e := &entornoAsistente{usuario: usuario, dispositivo: caja, conversacion: conv, pedido: pedido}
	return e,
		func(q string, args ...any) error { return exec(t, b, q, args...) },
		func(q string, args ...any) int64 { return debeAndar(t, b, q, args...) },
		func(q string, args ...any) int { return contar(t, b, q, args...) }
}

const insertarPaso = `INSERT INTO asistente_paso (conversacion_id, mensaje_id, numero, herramienta, argumentos_json, estado, resultado_json, filas, recortado, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

// 7.2: las tres tablas son de solo agregado.
func TestMigracionAsistente_SoloAgregado(t *testing.T) {
	e, ex, ok, cuenta := prepararAsistente(t)
	if n := cuenta("SELECT count(*) FROM schema_migraciones WHERE version = 45 AND nombre = '0045_asistente.sql'"); n != 1 {
		t.Fatal("falta 0045 en schema_migraciones")
	}
	resp := ok(`INSERT INTO asistente_mensaje (conversacion_id, rol, texto, estado, modelo, created_at) VALUES (?, 'ASISTENTE', 'Listo', 'RESPONDIDO', 'gemini-3.5-flash-lite', ?)`, e.conversacion, ahora)
	paso := ok(insertarPaso, e.conversacion, e.pedido, 1, "productos_mas_vendidos", `{"dias":7}`, "OK", `{"filas":[]}`, 0, 0, ahora)

	filas := []struct {
		tabla string
		id    int64
		set   string
	}{
		{"asistente_conversacion", e.conversacion, "usuario_id = usuario_id"},
		{"asistente_mensaje", resp, "texto = 'otro'"},
		{"asistente_paso", paso, "filas = 9"},
	}
	for _, f := range filas {
		if err := ex(`UPDATE `+f.tabla+` SET `+f.set+` WHERE id = ?`, f.id); err == nil {
			t.Errorf("%s: se permitió UPDATE", f.tabla)
		}
		if err := ex(`DELETE FROM `+f.tabla+` WHERE id = ?`, f.id); err == nil {
			t.Errorf("%s: se permitió DELETE", f.tabla)
		}
	}
	if err := ex(`INSERT OR REPLACE INTO asistente_conversacion (id, usuario_id, dispositivo_id, created_at) VALUES (?, ?, ?, ?)`, e.conversacion, e.usuario, e.dispositivo, ahora); err == nil {
		t.Error("asistente_conversacion: se permitió reemplazar")
	}
	if err := ex(`INSERT OR REPLACE INTO asistente_mensaje (id, conversacion_id, rol, texto, created_at) VALUES (?, ?, 'DUENO', 'x', ?)`, e.pedido, e.conversacion, ahora); err == nil {
		t.Error("asistente_mensaje: se permitió reemplazar")
	}
	if err := ex(`INSERT OR REPLACE INTO asistente_paso (id, conversacion_id, mensaje_id, numero, herramienta, argumentos_json, estado, resultado_json, filas, recortado, created_at)
		VALUES (?, ?, ?, 1, 'x', '{}', 'OK', '{}', 0, 0, ?)`, paso, e.conversacion, e.pedido, ahora); err == nil {
		t.Error("asistente_paso: se permitió reemplazar")
	}
}

// RN-24: CHECK de rol y estado del mensaje.
func TestMigracionAsistente_Mensaje(t *testing.T) {
	e, ex, ok, _ := prepararAsistente(t)
	const ins = `INSERT INTO asistente_mensaje (conversacion_id, rol, texto, estado, modelo, created_at) VALUES (?, ?, ?, ?, ?, ?)`
	for _, est := range []string{"RESPONDIDO", "CORTADO_PASOS", "CORTADO_TIEMPO", "CANCELADO", "SIN_CONEXION", "CLAVE_RECHAZADA", "RESPUESTA_INVALIDA"} {
		ok(ins, e.conversacion, "ASISTENTE", "texto", est, nil, ahora)
	}
	ok(ins, e.conversacion, "DUENO", "otra", nil, nil, ahora)
	malos := []struct {
		nombre string
		args   []any
	}{
		{"rol desconocido", []any{e.conversacion, "SISTEMA", "x", nil, nil, ahora}},
		{"asistente sin estado", []any{e.conversacion, "ASISTENTE", "x", nil, nil, ahora}},
		{"estado desconocido", []any{e.conversacion, "ASISTENTE", "x", "MAL", nil, ahora}},
		{"dueño con estado", []any{e.conversacion, "DUENO", "x", "RESPONDIDO", nil, ahora}},
		{"texto vacío", []any{e.conversacion, "DUENO", "", nil, nil, ahora}},
		{"conversación inexistente", []any{9999, "DUENO", "x", nil, nil, ahora}},
		{"fecha mal formada", []any{e.conversacion, "DUENO", "x", nil, nil, "2026-12-15"}},
	}
	for _, m := range malos {
		if err := ex(ins, m.args...); err == nil {
			t.Errorf("%s: se aceptó", m.nombre)
		}
	}
	if err := ex(`INSERT INTO asistente_conversacion (usuario_id, dispositivo_id, created_at) VALUES (9999, ?, ?)`, e.dispositivo, ahora); err == nil {
		t.Error("usuario inexistente: se aceptó")
	}
	if err := ex(`INSERT INTO asistente_conversacion (usuario_id, dispositivo_id, created_at) VALUES (?, 9999, ?)`, e.usuario, ahora); err == nil {
		t.Error("dispositivo inexistente: se aceptó")
	}
}

// RN-24 topes de pasos y ajuste 7: nombre ≤ 64, argumentos ≤ 2048.
func TestMigracionAsistente_Paso(t *testing.T) {
	e, ex, ok, _ := prepararAsistente(t)
	ok(insertarPaso, e.conversacion, e.pedido, 6, strings.Repeat("h", 64), strings.Repeat("a", 2048), "OK", "{}", 3, 1, ahora)
	// 0052: un paso por (mensaje, número); cada estado va con su número.
	for i, est := range []string{"RECHAZADA", "ARGUMENTOS_INVALIDOS", "ERROR"} {
		ok(insertarPaso, e.conversacion, e.pedido, i+1, "x", "{}", est, "{}", 0, 0, ahora)
	}
	malos := []struct {
		nombre string
		args   []any
	}{
		{"numero 0", []any{e.conversacion, e.pedido, 0, "x", "{}", "OK", "{}", 0, 0, ahora}},
		{"numero 7", []any{e.conversacion, e.pedido, 7, "x", "{}", "OK", "{}", 0, 0, ahora}},
		{"herramienta de 65", []any{e.conversacion, e.pedido, 1, strings.Repeat("h", 65), "{}", "OK", "{}", 0, 0, ahora}},
		{"herramienta vacía", []any{e.conversacion, e.pedido, 1, "", "{}", "OK", "{}", 0, 0, ahora}},
		{"argumentos de 2049", []any{e.conversacion, e.pedido, 1, "x", strings.Repeat("a", 2049), "OK", "{}", 0, 0, ahora}},
		{"estado desconocido", []any{e.conversacion, e.pedido, 1, "x", "{}", "CORTADO", "{}", 0, 0, ahora}},
		{"filas negativas", []any{e.conversacion, e.pedido, 1, "x", "{}", "OK", "{}", -1, 0, ahora}},
		{"recortado 2", []any{e.conversacion, e.pedido, 1, "x", "{}", "OK", "{}", 0, 2, ahora}},
		{"mensaje inexistente", []any{e.conversacion, 9999, 1, "x", "{}", "OK", "{}", 0, 0, ahora}},
		{"conversación inexistente", []any{9999, e.pedido, 1, "x", "{}", "OK", "{}", 0, 0, ahora}},
		{"fecha mal formada", []any{e.conversacion, e.pedido, 1, "x", "{}", "OK", "{}", 0, 0, "ayer"}},
	}
	for _, m := range malos {
		if err := ex(insertarPaso, m.args...); err == nil {
			t.Errorf("%s: se aceptó", m.nombre)
		}
	}
}

// RN-24, 7.2: 0052 se aplica sobre una base 0001-0051 con pasos previos correlativos por mensaje.
func TestMigracion0052_SobreBaseConPasos(t *testing.T) {
	previas := fstest.MapFS{}
	entradas, err := fs.ReadDir(migrations.Archivos, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entradas {
		if e.Name() >= "0052" {
			continue
		}
		raw, err := fs.ReadFile(migrations.Archivos, e.Name())
		if err != nil {
			t.Fatal(err)
		}
		previas[e.Name()] = &fstest.MapFile{Data: raw}
	}
	ruta := filepath.Join(t.TempDir(), "pos.db")
	vieja, err := db.Abrir(t.Context(), ruta, previas)
	if err != nil {
		t.Fatal(err)
	}
	usuario := nuevoUsuario(t, vieja)
	caja := cajaPC(t, vieja)
	conv := debeAndar(t, vieja, `INSERT INTO asistente_conversacion (usuario_id, dispositivo_id, created_at) VALUES (?, ?, ?)`, usuario, caja, ahora)
	for range 2 {
		m := debeAndar(t, vieja, `INSERT INTO asistente_mensaje (conversacion_id, rol, texto, created_at) VALUES (?, 'DUENO', 'ventas', ?)`, conv, ahora)
		for n := 1; n <= 3; n++ {
			debeAndar(t, vieja, insertarPaso, conv, m, n, "ventas_del_dia", "{}", "OK", "{}", 1, 0, ahora)
		}
	}
	if err := vieja.Cerrar(); err != nil {
		t.Fatal(err)
	}
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatalf("aplicar 0052 sobre base con pasos: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	if n := contar(t, b, "SELECT count(*) FROM asistente_paso"); n != 6 {
		t.Errorf("pasos = %d; quiero 6", n)
	}
	if err := exec(t, b, insertarPaso, conv, 1, 1, "x", "{}", "OK", "{}", 0, 0, ahora); err == nil {
		t.Error("un (mensaje, número) repetido se aceptó")
	}
}
