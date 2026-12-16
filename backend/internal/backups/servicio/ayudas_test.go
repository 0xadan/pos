// Ayudas de las pruebas de integración del backup en Drive (T-PC4-03 a, tanda C):
// SQLite real en t.TempDir() (datos/pos.db), reloj falso, Drive falso, Dueño con
// PIN falso y cifrador real con clave de datos temporal. Nada sale a la red.
package servicio_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/backups/adaptadores/falso"
	bsqlite "pos/backend/internal/backups/adaptadores/sqlite"
	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/backups/servicio"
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

	clienteID      = "centinela-cliente.apps.googleusercontent.com"
	clienteSecreto = "CENTINELA-SECRETO-CLIENTE"
	otroClienteID  = "otro-centinela.apps.googleusercontent.com"

	formatoFecha = "2006-01-02T15:04:05.000Z"
	// 3 MiB + 10 bytes: el paquete de ejemplo del plan.
	tamanoPaquete = 3<<20 + 10
)

// Día del Z de los ejemplos: 2026-12-12 (Buenos Aires), turno 7.
var inicio = time.Date(2026, 12, 12, 23, 0, 0, 0, time.UTC)

var cajaPC = sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}

func conCaja(t *testing.T) context.Context { return sesion.ConDispositivo(t.Context(), cajaPC) }

// autorizadorFalso simula usuarios.RequierePIN: PIN correcto → Dueño; otro → ErrPINIncorrecto.
type autorizadorFalso struct {
	mu          sync.Mutex
	dueno       int64
	solicitudes []usuarios.Solicitud
}

func (a *autorizadorFalso) RequierePIN(_ context.Context, s usuarios.Solicitud) (usuarios.Autorizacion, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.solicitudes = append(a.solicitudes, s)
	if s.PIN != pinBueno {
		return usuarios.Autorizacion{}, usuarios.ErrPINIncorrecto
	}
	return usuarios.Autorizacion{AutorizadoPor: a.dueno}, nil
}

func (a *autorizadorFalso) pedidos() []usuarios.Solicitud {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]usuarios.Solicitud(nil), a.solicitudes...)
}

type entorno struct {
	t           *testing.T
	dir         string
	dirBackups  string
	dirSecretos string
	base        *db.Base
	reloj       *reloj.Falso
	clave       *cifrado.ClaveDatos
	cifrador    *cifrado.Cifrador
	aut         *autorizadorFalso
	drv         *falso.Drive
	log         *bytes.Buffer
	svc         *servicio.Servicio
	dueno       int64
	caja        int64
}

func nuevoEntorno(t *testing.T) *entorno {
	t.Helper()
	dir := t.TempDir()
	e := &entorno{t: t, dir: dir, log: &bytes.Buffer{}}
	datos := filepath.Join(dir, "datos")
	e.dirBackups = filepath.Join(dir, "backups")
	e.dirSecretos = filepath.Join(dir, "secretos")
	for _, d := range []string{datos, e.dirBackups, e.dirSecretos, filepath.Join(dir, "config")} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	clave, err := cifrado.GenerarClave(e.dirSecretos)
	if err != nil {
		t.Fatal(err)
	}
	e.clave = clave
	if e.cifrador, err = cifrado.NuevoCifrador(clave); err != nil {
		t.Fatal(err)
	}
	b, err := db.Abrir(t.Context(), filepath.Join(datos, "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	e.base = b
	e.reloj = reloj.NuevoFalso(inicio)
	aud := auditoria.NuevoServicio(e.reloj, b, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...)
	u, _, err := usuarios.NuevoServicio(b, e.reloj, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	e.dueno = u.ID
	e.aut = &autorizadorFalso{dueno: u.ID}
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&e.caja); err != nil {
		t.Fatal(err)
	}
	if e.caja != cajaPC.ID {
		t.Fatalf("«Caja PC» tiene id %d; conCaja supone %d", e.caja, cajaPC.ID)
	}
	e.drv = falso.NuevoDrive(datos)
	e.svc = e.nuevoServicio(aud)
	return e
}

// nuevoServicio arma un servicio sobre la misma base (un arranque nuevo del servidor).
func (e *entorno) nuevoServicio(aud *auditoria.Servicio) *servicio.Servicio {
	e.t.Helper()
	return servicio.Nuevo(e.deps(aud))
}

// deps son las dependencias reales del entorno (aud nil = una auditoría nueva), para cambiarles una.
func (e *entorno) deps(aud *auditoria.Servicio) servicio.Deps {
	if aud == nil {
		aud = auditoria.NuevoServicio(e.reloj, e.base, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...)
	}
	return servicio.Deps{
		Base: e.base, Reloj: e.reloj, Auditoria: aud, Autorizador: e.aut,
		Repo: bsqlite.NuevoRepositorio(), Secretos: bsqlite.NuevoSecretos(e.cifrador),
		Auth: e.drv, Archivos: e.drv, DirBackups: e.dirBackups, DuenoID: e.dueno,
		Logger:     slog.New(slog.NewTextHandler(e.log, &slog.HandlerOptions{Level: slog.LevelDebug})),
		AzarPermil: func() int { return 500 }, // sin jitter: esperas exactas
		Frase:      bsqlite.NuevoFrase(e.cifrador), CrearPaquete: e.crearPaquete,
	}
}

func (e *entorno) exec(q string, args ...any) int64 {
	e.t.Helper()
	r, err := e.base.Escritor().ExecContext(e.t.Context(), q, args...)
	if err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	id, _ := r.LastInsertId()
	return id
}

func (e *entorno) contar(q string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.base.Lector().QueryRowContext(e.t.Context(), q, args...).Scan(&n); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	return n
}

func (e *entorno) texto(q string, args ...any) string {
	e.t.Helper()
	var s sql.NullString
	if err := e.base.Lector().QueryRowContext(e.t.Context(), q, args...).Scan(&s); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	return s.String
}

func fechaDe(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(formatoFecha, s)
	if err != nil {
		t.Fatalf("fecha %q: %v", s, err)
	}
	return v
}

// ahora es la hora del reloj falso como la guarda la base (milisegundos).
func (e *entorno) ahora() time.Time { return e.reloj.Ahora().UTC().Truncate(time.Millisecond) }

// turno inserta un turno CERRADO con ese id (clave foránea de backup).
func (e *entorno) turno(id int64) {
	e.t.Helper()
	f := db.Fecha(e.reloj.Ahora())
	e.exec(`INSERT INTO caja_turno (id, usuario_id, dispositivo_id, estado, fondo_fijo_centavos,
		esperado_efectivo_centavos, contado_efectivo_centavos, diferencia_centavos, apertura, cierre, created_at)
		VALUES (?, ?, ?, 'CERRADO', 2000000, 2000000, 2000000, 0, ?, ?, ?)`, id, e.dueno, e.caja, f, f, f)
}

// paquete escribe un .posbkp falso de tamanoPaquete bytes en DirBackups.
func (e *entorno) paquete(turno int64) (ruta string, contenido []byte) {
	e.t.Helper()
	contenido = make([]byte, tamanoPaquete)
	r := rand.New(rand.NewPCG(uint64(turno), 99))
	for i := range contenido {
		contenido[i] = byte(r.UintN(256))
	}
	ruta = filepath.Join(e.dirBackups, dominio.NombreRemoto(turno, e.reloj.Ahora()))
	if err := os.WriteFile(ruta, contenido, 0o600); err != nil {
		e.t.Fatal(err)
	}
	return ruta, contenido
}

func sha256Hex(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

// registrar crea el turno, su paquete y lo anota como lo haría el gancho del Z.
func (e *entorno) registrar(turno int64) (backupID int64, contenido []byte) {
	e.t.Helper()
	e.turno(turno)
	ruta, contenido := e.paquete(turno)
	if err := e.svc.RegistrarBackup(conCaja(e.t), turno, ruta, nil, false); err != nil {
		e.t.Fatalf("RegistrarBackup(turno %d) = %v", turno, err)
	}
	return int64(e.contar("SELECT id FROM backup WHERE turno_id = ?", turno)), contenido
}

// conectar hace el flujo completo con el falso (código, 1.er sondeo pendiente, 2.º autoriza).
func (e *entorno) conectar() {
	e.t.Helper()
	e.conectarCon(clienteID)
}

func (e *entorno) conectarCon(id string) {
	e.t.Helper()
	cli := &dominio.ClienteOAuth{ClientID: id, ClientSecret: clienteSecreto}
	if _, err := e.svc.Conectar(conCaja(e.t), pinBueno, cli); err != nil {
		e.t.Fatalf("Conectar = %v", err)
	}
	if ok, err := e.svc.Sondear(conCaja(e.t)); err != nil || ok {
		e.t.Fatalf("1.er Sondear = %v, %v; quiero (false, nil): el falso autoriza al 2.º", ok, err)
	}
	if ok, err := e.svc.Sondear(conCaja(e.t)); err != nil || !ok {
		e.t.Fatalf("2.º Sondear = %v, %v; quiero (true, nil)", ok, err)
	}
	e.drv.ReiniciarLlamadas()
}

// subida es la fila de backup_subida de un backup.
type subida struct {
	estado      string
	driveFileID string
	intentos    int
	proximo     time.Time
	ultimoError string
	subidoEn    sql.NullString
}

func (e *entorno) subida(backupID int64) subida {
	e.t.Helper()
	var s subida
	var id, ue, prox sql.NullString
	err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT estado, drive_file_id, intentos, proximo_intento, ultimo_error, subido_en FROM backup_subida WHERE backup_id = ?", backupID).
		Scan(&s.estado, &id, &s.intentos, &prox, &ue, &s.subidoEn)
	if err != nil {
		e.t.Fatalf("backup_subida del backup %d: %v", backupID, err)
	}
	s.driveFileID, s.ultimoError = id.String, ue.String
	if prox.Valid {
		s.proximo = fechaDe(e.t, prox.String)
	}
	return s
}

func (e *entorno) procesar() bool {
	e.t.Helper()
	ok, err := e.svc.ProcesarSiguiente(conCaja(e.t))
	if err != nil {
		e.t.Fatalf("ProcesarSiguiente = %v", err)
	}
	return ok
}

// conexion devuelve estado y carpeta_id de drive_conexion.
func (e *entorno) conexion() (estado, carpeta string) {
	e.t.Helper()
	var c sql.NullString
	if err := e.base.Lector().QueryRowContext(e.t.Context(), "SELECT estado, carpeta_id FROM drive_conexion WHERE id = 1").Scan(&estado, &c); err != nil {
		e.t.Fatal(err)
	}
	return estado, c.String
}

type filaAudit struct {
	usuario, dispositivo int64
	autorizado           sql.NullInt64
	detalle              string
}

func (e *entorno) auditorias() []filaAudit {
	e.t.Helper()
	rows, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT usuario_id, dispositivo_id, autorizado_por, detalle_json
		FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA' ORDER BY id`)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var fs []filaAudit
	for rows.Next() {
		var f filaAudit
		if err := rows.Scan(&f.usuario, &f.dispositivo, &f.autorizado, &f.detalle); err != nil {
			e.t.Fatal(err)
		}
		fs = append(fs, f)
	}
	return fs
}

// ajustes devuelve el campo "ajuste" de cada CONFIGURACION_CAMBIADA, en orden.
func (e *entorno) ajustes() []string {
	e.t.Helper()
	var out []string
	for _, f := range e.auditorias() {
		var d map[string]any
		if err := json.Unmarshal([]byte(f.detalle), &d); err != nil {
			e.t.Fatalf("detalle_json = %q: %v", f.detalle, err)
		}
		out = append(out, fmt.Sprint(d["ajuste"]))
	}
	return out
}

// volcado devuelve todo el contenido de todas las tablas como texto, para
// buscar secretos en cualquier lado de la base.
func (e *entorno) volcado() string {
	e.t.Helper()
	var sb strings.Builder
	rows, err := e.base.Lector().QueryContext(e.t.Context(), "SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'")
	if err != nil {
		e.t.Fatal(err)
	}
	var tablas []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			e.t.Fatal(err)
		}
		tablas = append(tablas, n)
	}
	rows.Close()
	for _, tb := range tablas {
		r, err := e.base.Lector().QueryContext(e.t.Context(), "SELECT * FROM "+tb)
		if err != nil {
			e.t.Fatal(err)
		}
		cols, _ := r.Columns()
		for r.Next() {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := r.Scan(ptrs...); err != nil {
				e.t.Fatal(err)
			}
			for _, v := range vals {
				switch x := v.(type) {
				case []byte:
					sb.Write(x)
				default:
					fmt.Fprint(&sb, x)
				}
				sb.WriteByte('|')
			}
			sb.WriteByte('\n')
		}
		r.Close()
	}
	return sb.String()
}
