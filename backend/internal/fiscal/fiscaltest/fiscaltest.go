// Package fiscaltest arma el entorno de las pruebas de integración del módulo
// fiscal: base SQLite temporal, Dueño con PIN, reloj falso, WSAA falso y
// certificados generados en la prueba. Solo lo importan archivos _test.go.
package fiscaltest

import (
	"bytes"
	"context"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/fiscal/adaptadores/falso"
	"pos/backend/internal/fiscal/adaptadores/sqlite"
	fiscalusuarios "pos/backend/internal/fiscal/adaptadores/usuarios"
	"pos/backend/internal/fiscal/certprueba"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

// Datos de referencia (los CUIT tienen dígito verificador válido).
const (
	PIN          = registro.Secreto("7391")
	CuitA        = "20123456786"
	CuitB        = "27123456780"
	EntornoFalso = "falso"
)

// Ahora es la hora inicial del reloj falso.
var Ahora = time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)

// Entorno es todo lo que las pruebas necesitan.
type Entorno struct {
	T     testing.TB
	Ctx   context.Context // con dispositivo de sesión (Caja PC)
	Base  *db.Base
	Repo  *sqlite.Repositorio
	Cif   *cifrado.Cifrador
	Reloj *reloj.Falso
	Aud   *auditoria.Servicio
	Usu   *usuarios.Servicio
	WSAA  *falso.WSAA
	TA    *servicio.ProveedorTA
	Svc   *servicio.Servicio
	Dueno int64
	Logs  *bytes.Buffer // slog por defecto durante la prueba
}

// Nuevo arma el entorno completo con el WSAA falso y entorno "falso".
func Nuevo(t testing.TB) *Entorno {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	e := &Entorno{T: t, Base: b, Logs: &bytes.Buffer{},
		Ctx: sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"})}

	logger, err := registro.Nuevo(e.Logs, "json", slog.LevelDebug)
	if err != nil {
		t.Fatal(err)
	}
	anterior := slog.Default()
	slog.SetDefault(logger)
	t.Cleanup(func() { slog.SetDefault(anterior) })

	e.Reloj = reloj.NuevoFalso(Ahora)
	e.Aud = auditoria.NuevoServicio(e.Reloj, b, append(servicio.Acciones(), usuarios.Acciones()...)...)
	e.Usu = usuarios.NuevoServicio(b, e.Reloj, usuarios.NuevoHasheador(cifrado.ClaveAleatoria(),
		cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1}), e.Aud)
	u, _, err := e.Usu.AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	e.Dueno = u.ID
	if err := e.Usu.FijarPINDueno(t.Context(), PIN, 1); err != nil {
		t.Fatal(err)
	}
	if e.Cif, err = cifrado.NuevoCifrador(cifrado.ClaveAleatoria()); err != nil {
		t.Fatal(err)
	}
	e.Repo = sqlite.NuevoRepositorio(b, e.Cif)
	e.WSAA = falso.NuevoWSAA(e.Reloj)
	e.TA = servicio.NuevoProveedorTA(b, e.Repo, e.WSAA, e.Reloj, EntornoFalso)
	e.Svc = servicio.Nuevo(b, e.Repo, fiscalusuarios.Nuevo(e.Usu), e.Reloj, e.Aud).ConTA(e.TA)
	return e
}

// Sembrar inserta un CUIT de monotributo (el alta real vive en pagos).
func (e *Entorno) Sembrar(cuit string, activo bool) {
	e.T.Helper()
	f := db.Fecha(e.Reloj.Ahora())
	baja := any(nil)
	act := 1
	if !activo {
		baja, act = f, 0
	}
	e.SQL(`INSERT INTO cuit_monotributo (cuit, razon_social, activo, created_at, updated_at, deleted_at)
		VALUES (?, 'Almacén de prueba', ?, ?, ?, ?)`, cuit, act, f, f, baja)
}

// SQL ejecuta una escritura en una transacción.
func (e *Entorno) SQL(q string, args ...any) {
	e.T.Helper()
	if err := e.Base.EnTransaccion(e.T.Context(), func(tx db.Ejecutor) error {
		_, err := tx.ExecContext(e.T.Context(), q, args...)
		return err
	}); err != nil {
		e.T.Fatalf("%s: %v", q, err)
	}
}

// Contar ejecuta un SELECT count(*).
func (e *Entorno) Contar(q string, args ...any) int {
	e.T.Helper()
	var n int
	if err := e.Base.Lector().QueryRowContext(e.T.Context(), q, args...).Scan(&n); err != nil {
		e.T.Fatalf("%s: %v", q, err)
	}
	return n
}

// Par genera un par de prueba para el CUIT que vence a los dias días de Ahora.
func Par(t testing.TB, cuit string, dias int) certprueba.Par {
	t.Helper()
	p, err := certprueba.Generar(cuit, Ahora.AddDate(0, 0, dias))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// GuardarPar guarda el par directamente por el repositorio (sin PIN ni auditoría).
func (e *Entorno) GuardarPar(cuit string, p certprueba.Par) {
	e.T.Helper()
	if err := e.Base.EnTransaccion(e.T.Context(), func(tx db.Ejecutor) error {
		return e.Repo.GuardarCertificado(e.T.Context(), tx, cuit, p.CertPEM, registro.Secreto(p.ClavePEM), p.NotAfter, e.Reloj.Ahora())
	}); err != nil {
		e.T.Fatalf("guardar par: %v", err)
	}
}

// ConCertificado siembra el CUIT activo con un par que vence a los 200 días.
func (e *Entorno) ConCertificado(cuit string) certprueba.Par {
	e.T.Helper()
	e.Sembrar(cuit, true)
	p := Par(e.T, cuit, 200)
	e.GuardarPar(cuit, p)
	return p
}
