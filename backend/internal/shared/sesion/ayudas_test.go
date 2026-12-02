// Ayudas de las pruebas de sesión: SQLite en t.TempDir(), reloj falso,
// auditoría con el catálogo de usuarios + CONFIGURACION_CAMBIADA y el PIN
// del Dueño real (Argon2id liviano). RN-21 RNF-04. T-PC1-08 (a).
//
// Contrato que asumen estas pruebas (plan T-PC1-08 a, "Diseño"):
//
//	type Dispositivo struct{ ID int64; Nombre, Tipo string }
//	type Usuarios interface {
//	    Dueno(ctx) (usuarios.Usuario, error)
//	    RequierePIN(ctx, usuarios.Solicitud) (usuarios.Autorizacion, error)
//	}
//	func NuevoServicio(b *db.Base, r reloj.Reloj, u Usuarios, a *auditoria.Servicio) *Servicio
//	func (*Servicio) Emparejar(ctx, pin registro.Secreto) (Emparejamiento, error)
//	type Emparejamiento struct{ Token registro.Secreto; Dispositivo Dispositivo; Reemparejado bool }
//	func (*Servicio) Verificar(ctx, token registro.Secreto) (Dispositivo, error) // ErrSinSesion
//	func (*Servicio) MarcarUso(ctx, dispositivoID int64) error
//	var ErrSinSesion, ErrDispositivoNoDisponible error
package sesion_test

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

const (
	pinBueno = registro.Secreto("7391")
	pinMalo  = registro.Secreto("0000")
)

var inicio = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

// liviano: Argon2id con parámetros de prueba (como T-PC1-04/07).
var liviano = cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1}

type entorno struct {
	t     *testing.T
	base  *db.Base
	reloj *reloj.Falso
	aud   *auditoria.Servicio
	usu   *usuarios.Servicio
	svc   *sesion.Servicio
	dueno int64
	caja  int64 // «Caja PC» (0001_inicial.sql)
}

// modo dice cómo queda el Dueño.
type modo int

const (
	conPIN   modo = iota
	sinPIN        // como el primer arranque real
	sinDueno      // no existe el usuario
)

func nuevoEntorno(t *testing.T) *entorno { return armar(t, conPIN) }

func armar(t *testing.T, m modo) *entorno {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(inicio)
	aud := auditoria.NuevoServicio(r, b, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...)
	usu := usuarios.NuevoServicio(b, r, usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), liviano), aud)
	e := &entorno{t: t, base: b, reloj: r, aud: aud, usu: usu}
	if err := b.Lector().QueryRowContext(t.Context(),
		"SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&e.caja); err != nil {
		t.Fatal(err)
	}
	if m != sinDueno {
		u, _, err := usu.AsegurarDueno(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		e.dueno = u.ID
	}
	if m == conPIN {
		if err := usu.FijarPINDueno(t.Context(), pinBueno, e.caja); err != nil {
			t.Fatal(err)
		}
	}
	e.svc = sesion.NuevoServicio(b, r, usu, aud)
	return e
}

// emparejar exige que Emparejar ande y devuelve el resultado.
func (e *entorno) emparejar() sesion.Emparejamiento {
	e.t.Helper()
	em, err := e.svc.Emparejar(e.t.Context(), pinBueno)
	if err != nil {
		e.t.Fatalf("Emparejar con el PIN correcto = %v", err)
	}
	return em
}

// filaDispositivo es lo que interesa de la fila del dispositivo.
type filaDispositivo struct {
	tokenHash sql.NullString
	ultimoUso sql.NullString
	updatedAt string
}

func (e *entorno) dispositivo(id int64) filaDispositivo {
	e.t.Helper()
	var f filaDispositivo
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT token_hash, ultimo_uso, updated_at FROM dispositivo WHERE id = ?", id).
		Scan(&f.tokenHash, &f.ultimoUso, &f.updatedAt); err != nil {
		e.t.Fatal(err)
	}
	return f
}

func (e *entorno) ejecutar(q string, args ...any) {
	e.t.Helper()
	if _, err := e.base.Escritor().ExecContext(e.t.Context(), q, args...); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
}

func (e *entorno) contar(q string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.base.Lector().QueryRowContext(e.t.Context(), q, args...).Scan(&n); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	return n
}

// filaAudit es una fila de log_auditoria.
type filaAudit struct {
	usuario       int64
	autorizadoPor sql.NullInt64
	dispositivo   int64
	accion        string
	entidad       string
	entidadID     sql.NullInt64
	detalle       string
	fechaHora     string
}

func (e *entorno) auditorias(accion string) []filaAudit {
	e.t.Helper()
	rows, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT usuario_id, autorizado_por,
		dispositivo_id, accion, entidad, entidad_id, detalle_json, fecha_hora
		FROM log_auditoria WHERE accion = ? ORDER BY id`, accion)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var fs []filaAudit
	for rows.Next() {
		var f filaAudit
		if err := rows.Scan(&f.usuario, &f.autorizadoPor, &f.dispositivo, &f.accion, &f.entidad,
			&f.entidadID, &f.detalle, &f.fechaHora); err != nil {
			e.t.Fatal(err)
		}
		fs = append(fs, f)
	}
	if err := rows.Err(); err != nil {
		e.t.Fatal(err)
	}
	return fs
}

// todaLaAuditoria junta todas las filas de log_auditoria como texto.
func (e *entorno) todaLaAuditoria() string {
	e.t.Helper()
	var s string
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT coalesce(group_concat(detalle_json || '|' || accion || '|' || entidad, char(10)), '') FROM log_auditoria").
		Scan(&s); err != nil {
		e.t.Fatal(err)
	}
	return s
}

// revisarEmparejado verifica una fila CONFIGURACION_CAMBIADA de emparejar
// (plan, "Sesión por dispositivo").
func (e *entorno) revisarEmparejado(f filaAudit, operacion string) {
	e.t.Helper()
	if f.usuario != e.dueno || !f.autorizadoPor.Valid || f.autorizadoPor.Int64 != e.dueno {
		e.t.Errorf("usuario/autorizado_por = %d/%v; quiero el Dueño (%d) en los dos", f.usuario, f.autorizadoPor, e.dueno)
	}
	if f.dispositivo != e.caja || f.entidad != "dispositivo" || !f.entidadID.Valid || f.entidadID.Int64 != e.caja {
		e.t.Errorf("dispositivo/entidad/entidad_id = %d/%q/%v; quiero «Caja PC»/dispositivo/«Caja PC»",
			f.dispositivo, f.entidad, f.entidadID)
	}
	var det map[string]any
	if err := json.Unmarshal([]byte(f.detalle), &det); err != nil {
		e.t.Fatalf("detalle_json %q: %v", f.detalle, err)
	}
	quiero := map[string]any{"ajuste": "dispositivo_emparejado", "operacion": operacion}
	if !reflect.DeepEqual(det, quiero) {
		e.t.Errorf("detalle_json = %s; quiero %v", f.detalle, quiero)
	}
}
