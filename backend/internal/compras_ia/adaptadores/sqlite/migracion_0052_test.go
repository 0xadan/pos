// RF-83 RN-24 7.2: migración 0053_asistente_borradores (T-PC6-09, tanda 1).
// Guardas de datos del plan, sección «Datos»: asistente_adjunto solo agregado;
// cola_etiqueta.origen/asistente_paso_id coherentes y con transición única;
// oferta.asistente_paso_id con paso existente, una sola vez y solo ASISTENTE;
// lectura_boleta.asistente_adjunto_id; lectura_boleta_revision solo agregado;
// UNIQUE(mensaje_id, numero) en asistente_paso. SQLite en t.TempDir().
package sqlite_test

import (
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
)

type sembrado struct {
	e                              *entorno
	conv, men1, men2, paso1, paso2 int64
	proveedor, prod1, prod2, prod3 int64
	lectura                        int64
}

func (s *sembrado) exec(q string, args ...any) (int64, error) {
	s.e.t.Helper()
	r, err := s.e.base.Escritor().ExecContext(s.e.t.Context(), q, args...)
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}

func (s *sembrado) debeAndar(q string, args ...any) int64 {
	s.e.t.Helper()
	id, err := s.exec(q, args...)
	if err != nil {
		s.e.t.Fatalf("%s: %v", q, err)
	}
	return id
}

func (s *sembrado) debeFallar(motivo, q string, args ...any) {
	s.e.t.Helper()
	if _, err := s.exec(q, args...); err == nil {
		s.e.t.Errorf("%s: se aceptó %s", motivo, q)
	}
}

func sembrar(t *testing.T) *sembrado {
	t.Helper()
	s := &sembrado{e: nuevoEntorno(t)}
	f := db.Fecha(inicio)
	usuario := s.debeAndar(`INSERT INTO usuario (nombre, rol, activo, created_at, updated_at) VALUES ('Dueño', 'DUENO', 1, ?, ?)`, f, f)
	s.conv = s.debeAndar(`INSERT INTO asistente_conversacion (usuario_id, dispositivo_id, created_at) VALUES (?, 1, ?)`, usuario, f)
	msg := func() int64 {
		return s.debeAndar(`INSERT INTO asistente_mensaje (conversacion_id, rol, texto, created_at) VALUES (?, 'DUENO', 'hola', ?)`, s.conv, f)
	}
	s.men1, s.men2 = msg(), msg()
	paso := func(men, n int64) int64 {
		return s.debeAndar(`INSERT INTO asistente_paso (conversacion_id, mensaje_id, numero, herramienta, argumentos_json,
			estado, resultado_json, filas, recortado, created_at) VALUES (?, ?, ?, 'encolar_etiquetas', '{}', 'OK', '{}', 0, 0, ?)`, s.conv, men, n, f)
	}
	s.paso1, s.paso2 = paso(s.men1, 1), paso(s.men2, 1)
	s.proveedor = s.debeAndar(`INSERT INTO proveedor (nombre, activo, created_at, updated_at) VALUES ('Distribuidora', 1, ?, ?)`, f, f)
	prod := func(n string) int64 {
		return s.debeAndar(`INSERT INTO producto (nombre, categoria_id, tipo, precio_venta_centavos, precio_actualizado_en, activo, created_at, updated_at)
			VALUES (?, (SELECT min(id) FROM categoria), 'NORMAL', 100000, ?, 1, ?, ?)`, n, f, f, f)
	}
	s.prod1, s.prod2, s.prod3 = prod("Yerba"), prod("Azúcar"), prod("Fideos")
	s.lectura = s.debeAndar(`INSERT INTO lectura_boleta (boleta_token, proveedor_id, usuario_id, dispositivo_id, sha256_imagen, funcion, modelo, fecha_hora, created_at)
		VALUES ('tok-1', ?, ?, 1, ?, 'leer_boleta', 'm', ?, ?)`, s.proveedor, usuario, strings.Repeat("a", 64), f, f)
	return s
}

const (
	insAdjunto = `INSERT INTO asistente_adjunto (conversacion_id, mensaje_id, tipo, proveedor_id, mime, bytes, sha256, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	insEtiqueta = `INSERT INTO cola_etiqueta (producto_id, motivo, estado, origen, asistente_paso_id, created_at, updated_at)
		VALUES (?, 'MANUAL', 'PENDIENTE', ?, ?, ?, ?)`
	insOferta = `INSERT INTO oferta (titulo, tipo, estado, origen, precio_centavos, margen_minimo_pb, vigencia_desde, vigencia_hasta,
		asistente_paso_id, created_at, updated_at) VALUES ('Combo', 'PRECIO', 'BORRADOR', ?, 5000, 1000, ?, ?, ?, ?, ?)`
)

// RF-83 RN-24 7.2
func TestMigracion0052_Guardas(t *testing.T) {
	s := sembrar(t)
	f := db.Fecha(inicio)
	hasta := db.Fecha(inicio.AddDate(0, 0, 7))
	sha := strings.Repeat("b", 64)

	t.Run("asistente_adjunto: valores y solo agregado", func(t *testing.T) {
		adj := s.debeAndar(insAdjunto, s.conv, s.men1, "BOLETA", s.proveedor, "image/jpeg", 2048, sha, f)
		s.debeFallar("mismo mensaje dos veces", insAdjunto, s.conv, s.men1, "BOLETA", s.proveedor, "image/png", 10, sha, f)
		s.debeFallar("tipo desconocido", insAdjunto, s.conv, s.men2, "FACTURA", s.proveedor, "image/png", 10, sha, f)
		s.debeFallar("mime gif", insAdjunto, s.conv, s.men2, "BOLETA", s.proveedor, "image/gif", 10, sha, f)
		s.debeFallar("mime pdf", insAdjunto, s.conv, s.men2, "BOLETA", s.proveedor, "application/pdf", 10, sha, f)
		s.debeFallar("0 bytes", insAdjunto, s.conv, s.men2, "BOLETA", s.proveedor, "image/png", 0, sha, f)
		s.debeFallar("más de 10 MiB", insAdjunto, s.conv, s.men2, "BOLETA", s.proveedor, "image/png", 10485761, sha, f)
		s.debeFallar("sha corto", insAdjunto, s.conv, s.men2, "BOLETA", s.proveedor, "image/png", 10, sha[:63], f)
		s.debeFallar("sha no hexa", insAdjunto, s.conv, s.men2, "BOLETA", s.proveedor, "image/png", 10, strings.Repeat("z", 64), f)
		s.debeFallar("proveedor inexistente", insAdjunto, s.conv, s.men2, "BOLETA", 9999, "image/png", 10, sha, f)
		s.debeFallar("mensaje inexistente", insAdjunto, s.conv, 9999, "BOLETA", s.proveedor, "image/png", 10, sha, f)
		s.debeAndar(insAdjunto, s.conv, s.men2, "BOLETA", s.proveedor, "image/png", 10485760, sha, f) // el tope exacto entra
		s.debeFallar("UPDATE", `UPDATE asistente_adjunto SET bytes = 5 WHERE id = ?`, adj)
		s.debeFallar("DELETE", `DELETE FROM asistente_adjunto WHERE id = ?`, adj)
		s.debeFallar("INSERT OR REPLACE", `INSERT OR REPLACE INTO asistente_adjunto (id, conversacion_id, mensaje_id, tipo, proveedor_id, mime, bytes, sha256, created_at)
			VALUES (?, ?, ?, 'BOLETA', ?, 'image/png', 10, ?, ?)`, adj, s.conv, s.men1, s.proveedor, sha, f)
		s.debeFallar("INSERT OR REPLACE con otro id y el mismo mensaje", `INSERT OR REPLACE INTO asistente_adjunto (id, conversacion_id, mensaje_id, tipo, proveedor_id, mime, bytes, sha256, created_at)
			VALUES (?, ?, ?, 'BOLETA', ?, 'image/png', 10, ?, ?)`, adj+100, s.conv, s.men1, s.proveedor, sha, f)
	})

	t.Run("cola_etiqueta: origen y paso coherentes, transición única", func(t *testing.T) {
		s.debeAndar(insEtiqueta, s.prod1, "MANUAL", nil, f, f)
		s.debeFallar("ASISTENTE sin paso", insEtiqueta, s.prod2, "ASISTENTE", nil, f, f)
		s.debeFallar("MANUAL con paso", insEtiqueta, s.prod2, "MANUAL", s.paso1, f, f)
		s.debeFallar("origen desconocido", insEtiqueta, s.prod2, "IA", nil, f, f)
		s.debeFallar("ASISTENTE con paso inexistente", insEtiqueta, s.prod2, "ASISTENTE", 9999, f, f)
		asist := s.debeAndar(insEtiqueta, s.prod2, "ASISTENTE", s.paso1, f, f)

		// El origen por defecto de las filas de siempre es MANUAL.
		var origen string
		err := s.e.base.Lector().QueryRowContext(t.Context(), `SELECT origen FROM cola_etiqueta WHERE producto_id = ?`, s.prod1).Scan(&origen)
		if err != nil || origen != "MANUAL" {
			t.Errorf("origen = %q, %v; quiero MANUAL", origen, err)
		}

		// Una ASISTENTE sigue su vida (imprimir/descartar) con origen y paso intactos.
		s.debeAndar(`UPDATE cola_etiqueta SET estado = 'DESCARTADA', updated_at = ? WHERE id = ?`, f, asist)
		s.debeFallar("ASISTENTE vuelve a MANUAL", `UPDATE cola_etiqueta SET origen = 'MANUAL', asistente_paso_id = NULL WHERE id = ?`, asist)
		s.debeFallar("ASISTENTE cambia de paso", `UPDATE cola_etiqueta SET asistente_paso_id = ? WHERE id = ?`, s.paso2, asist)
		s.debeFallar("ASISTENTE sin paso", `UPDATE cola_etiqueta SET asistente_paso_id = NULL WHERE id = ?`, asist)

		// Única transición permitida: (MANUAL, NULL) -> (ASISTENTE, paso existente).
		man := s.debeAndar(insEtiqueta, s.prod3, "MANUAL", nil, f, f)
		s.debeFallar("origen sin paso", `UPDATE cola_etiqueta SET origen = 'ASISTENTE' WHERE id = ?`, man)
		s.debeFallar("paso sin origen", `UPDATE cola_etiqueta SET asistente_paso_id = ? WHERE id = ?`, s.paso1, man)
		s.debeFallar("paso inexistente", `UPDATE cola_etiqueta SET origen = 'ASISTENTE', asistente_paso_id = 9999 WHERE id = ?`, man)
		s.debeAndar(`UPDATE cola_etiqueta SET origen = 'ASISTENTE', asistente_paso_id = ? WHERE id = ?`, s.paso1, man)
		s.debeFallar("segunda transición", `UPDATE cola_etiqueta SET asistente_paso_id = ? WHERE id = ?`, s.paso2, man)
	})

	t.Run("oferta: paso existente, una vez, solo ASISTENTE, origen inmutable", func(t *testing.T) {
		s.debeAndar(insOferta, "MANUAL", f, hasta, nil, f, f)
		s.debeFallar("MANUAL con paso", insOferta, "MANUAL", f, hasta, s.paso1, f, f)
		s.debeFallar("SUGERIDA con paso", insOferta, "SUGERIDA", f, hasta, s.paso1, f, f)
		s.debeFallar("ASISTENTE con paso inexistente", insOferta, "ASISTENTE", f, hasta, 9999, f, f)
		s.debeAndar(insOferta, "ASISTENTE", f, hasta, s.paso1, f, f)

		// El flujo real: insertar sin paso, registrar y recién ahí fijar el paso.
		of := s.debeAndar(insOferta, "ASISTENTE", f, hasta, nil, f, f)
		s.debeFallar("paso inexistente", `UPDATE oferta SET asistente_paso_id = 9999 WHERE id = ?`, of)
		s.debeAndar(`UPDATE oferta SET asistente_paso_id = ? WHERE id = ?`, s.paso1, of)
		s.debeFallar("fijar otra vez", `UPDATE oferta SET asistente_paso_id = ? WHERE id = ?`, s.paso2, of)
		s.debeFallar("borrar el paso", `UPDATE oferta SET asistente_paso_id = NULL WHERE id = ?`, of)
		s.debeFallar("origen a MANUAL", `UPDATE oferta SET origen = 'MANUAL' WHERE id = ?`, of)
		s.debeAndar(`UPDATE oferta SET estado = 'ACTIVA', publicada_en = ?, updated_at = ? WHERE id = ?`, f, f, of) // activar sigue andando

		man := s.debeAndar(insOferta, "MANUAL", f, hasta, nil, f, f)
		s.debeFallar("paso a una MANUAL", `UPDATE oferta SET asistente_paso_id = ? WHERE id = ?`, s.paso1, man)
		s.debeFallar("origen a ASISTENTE", `UPDATE oferta SET origen = 'ASISTENTE' WHERE id = ?`, man)
		sug := s.debeAndar(insOferta, "SUGERIDA", f, hasta, nil, f, f)
		s.debeFallar("origen de SUGERIDA a ASISTENTE con paso", `UPDATE oferta SET origen = 'ASISTENTE', asistente_paso_id = ? WHERE id = ?`, s.paso1, sug)
	})

	t.Run("lectura_boleta.asistente_adjunto_id", func(t *testing.T) {
		var id int64
		if err := s.e.base.Lector().QueryRowContext(t.Context(), `SELECT id FROM asistente_adjunto WHERE mensaje_id = ?`, s.men1).Scan(&id); err != nil {
			t.Fatal(err)
		}
		const ins = `INSERT INTO lectura_boleta (boleta_token, proveedor_id, usuario_id, dispositivo_id, sha256_imagen, funcion, modelo,
			fecha_hora, created_at, asistente_adjunto_id) VALUES (?, ?, (SELECT min(id) FROM usuario), 1, ?, 'leer_boleta', 'm', ?, ?, ?)`
		s.debeAndar(ins, "tok-a", s.proveedor, sha, f, f, id)
		s.debeAndar(ins, "tok-b", s.proveedor, sha, f, f, nil) // las lecturas manuales siguen sin adjunto
		s.debeFallar("adjunto inexistente", ins, "tok-c", s.proveedor, sha, f, f, 9999)
		s.debeFallar("la tabla sigue sin UPDATE", `UPDATE lectura_boleta SET asistente_adjunto_id = ? WHERE id = ?`, id, s.lectura)
	})

	t.Run("lectura_boleta_revision: solo agregado y json válido", func(t *testing.T) {
		const ins = `INSERT INTO lectura_boleta_revision (lectura_id, lineas_json, created_at) VALUES (?, ?, ?)`
		s.debeFallar("json inválido", ins, s.lectura, "no es json", f)
		s.debeFallar("lectura inexistente", ins, 9999, `[]`, f)
		s.debeFallar("más de 512 KiB", ins, s.lectura, `["`+strings.Repeat("x", 512*1024)+`"]`, f)
		s.debeAndar(ins, s.lectura, `[{"linea":1}]`, f)
		s.debeFallar("lectura repetida", ins, s.lectura, `[]`, f)
		s.debeFallar("UPDATE", `UPDATE lectura_boleta_revision SET lineas_json = '[]' WHERE lectura_id = ?`, s.lectura)
		s.debeFallar("DELETE", `DELETE FROM lectura_boleta_revision WHERE lectura_id = ?`, s.lectura)
	})
}

// RN-24 7.2: un paso por número y por mensaje, aunque el gancho y el bucle se crucen.
func TestMigracion0052_PasoUnico(t *testing.T) {
	s := sembrar(t) // sembrar ya dejó el paso 1 de cada mensaje
	f := db.Fecha(inicio)
	const ins = `INSERT INTO asistente_paso (conversacion_id, mensaje_id, numero, herramienta, argumentos_json,
		estado, resultado_json, filas, recortado, created_at) VALUES (?, ?, ?, 'cargar_boleta', '{}', 'ERROR', '{}', 0, 0, ?)`
	s.debeFallar("mismo (mensaje, numero)", ins, s.conv, s.men1, 1, f)
	s.debeFallar("INSERT OR REPLACE tampoco", `INSERT OR REPLACE INTO asistente_paso (id, conversacion_id, mensaje_id, numero, herramienta,
		argumentos_json, estado, resultado_json, filas, recortado, created_at) VALUES (?, ?, ?, 1, 'x', '{}', 'OK', '{}', 0, 0, ?)`, s.paso1, s.conv, s.men1, f)
	s.debeAndar(ins, s.conv, s.men1, 2, f) // otro número del mismo mensaje
	s.debeAndar(ins, s.conv, s.men2, 2, f) // el mismo número en otro mensaje
	s.debeFallar("repetido otra vez", ins, s.conv, s.men2, 2, f)
}
