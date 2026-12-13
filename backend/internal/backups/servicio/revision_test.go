package servicio_test

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pos/backend/internal/backups/adaptadores/falso"
	bsqlite "pos/backend/internal/backups/adaptadores/sqlite"
	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/backups/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/usuarios"
)

// servicioCon arma un servicio sobre la misma base con un repositorio y un
// Drive de archivos a medida (pruebas de falla).
func (e *entorno) servicioCon(repo servicio.Repositorio, archivos dominio.ArchivosDrive) *servicio.Servicio {
	e.t.Helper()
	aud := auditoria.NuevoServicio(e.reloj, e.base, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...)
	return servicio.Nuevo(servicio.Deps{
		Base: e.base, Reloj: e.reloj, Auditoria: aud, Autorizador: e.aut,
		Repo: repo, Secretos: bsqlite.NuevoSecretos(e.cifrador),
		Auth: e.drv, Archivos: archivos, DirBackups: e.dirBackups, DuenoID: e.dueno,
		Logger:     slog.New(slog.NewTextHandler(e.log, &slog.HandlerOptions{Level: slog.LevelDebug})),
		AzarPermil: func() int { return 500 },
	})
}

// repoFalla hace fallar MarcarSubido las primeras `fallas` veces.
type repoFalla struct {
	servicio.Repositorio
	fallas atomic.Int32
}

func (r *repoFalla) MarcarSubido(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error {
	if r.fallas.Add(-1) >= 0 {
		return errors.New("base caida (simulada)")
	}
	return r.Repositorio.MarcarSubido(ctx, q, id, ahora)
}

// RF-25 (hallazgo 1): un cambio de client_id durante una subida en vuelo espera a
// que termine la pasada; la fila no pierde su drive_file_id y queda SUBIDO.
func TestConectar_OtroClientID_DuranteSubida_NoTrabaLaFila(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	id, _ := e.registrar(7)

	cli := &dominio.ClienteOAuth{ClientID: otroClienteID, ClientSecret: clienteSecreto}
	if _, err := e.svc.Conectar(conCaja(t), pinBueno, cli); err != nil {
		t.Fatalf("Conectar = %v", err)
	}
	if ok, err := e.svc.Sondear(conCaja(t)); err != nil || ok {
		t.Fatalf("1.er Sondear = %v, %v", ok, err)
	}
	hecho := make(chan error, 1)
	var una sync.Once
	e.drv.GanchoSubirTrozo(func() {
		una.Do(func() {
			go func() {
				ok, err := e.svc.Sondear(conCaja(t))
				if err == nil && !ok {
					err = errors.New("no autorizo")
				}
				hecho <- err
			}()
			time.Sleep(300 * time.Millisecond) // sin la correccion, completar corre aca mismo
		})
	})
	e.procesar()
	if err := <-hecho; err != nil {
		t.Fatalf("Sondear (2.º) = %v", err)
	}
	if s := e.subida(id); s.estado != "SUBIDO" || s.driveFileID == "" {
		t.Errorf("subida = %+v; quiero SUBIDO con su drive_file_id", s)
	}
}

// RF-25 (hallazgo 3): si la base falla al cerrar, la fila SUBIENDO se recupera sola.
func TestSubidor_FallaElCierre_BarridoDeSubiendoViejas(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	id, _ := e.registrar(7)
	repo := &repoFalla{Repositorio: bsqlite.NuevoRepositorio()}
	repo.fallas.Store(2) // el cierre y su reintento inmediato
	svc := e.servicioCon(repo, e.drv)

	if _, err := svc.ProcesarSiguiente(conCaja(t)); err == nil {
		t.Fatal("ProcesarSiguiente sin error; quiero el de la base")
	}
	if s := e.subida(id); s.estado != "SUBIENDO" {
		t.Fatalf("estado = %s; quiero SUBIENDO (cierre caido)", s.estado)
	}
	e.reloj.Avanzar(servicio.LimiteSubiendo + time.Minute)
	if hizo, err := svc.ProcesarSiguiente(conCaja(t)); err != nil || !hizo {
		t.Fatalf("ProcesarSiguiente = %v, %v; quiero (true, nil)", hizo, err)
	}
	s := e.subida(id)
	if s.estado != "SUBIDO" {
		t.Errorf("estado = %s; quiero SUBIDO tras el barrido", s.estado)
	}
	if n := e.drv.CantidadArchivos(); n != 1 {
		t.Errorf("Drive tiene %d archivos; quiero 1 (el ID se conserva)", n)
	}
}

// Una sola falla del cierre se reintenta en el momento.
func TestSubidor_FallaElCierreUnaVez_SeReintenta(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	id, _ := e.registrar(7)
	repo := &repoFalla{Repositorio: bsqlite.NuevoRepositorio()}
	repo.fallas.Store(1)
	svc := e.servicioCon(repo, e.drv)
	if _, err := svc.ProcesarSiguiente(conCaja(t)); err != nil {
		t.Fatalf("ProcesarSiguiente = %v", err)
	}
	if s := e.subida(id); s.estado != "SUBIDO" {
		t.Errorf("estado = %s; quiero SUBIDO", s.estado)
	}
}

// archivosSinAvance es un Drive que dice haber recibido siempre lo mismo.
type archivosSinAvance struct {
	*falso.Drive
	trozos atomic.Int32
}

func (a *archivosSinAvance) SubirTrozo(_ context.Context, _ string, desde int64, _ []byte, _ int64) (dominio.ProgresoSubida, error) {
	if a.trozos.Add(1) > 50 {
		panic("bucle: Drive no avanza y el subidor insiste")
	}
	return dominio.ProgresoSubida{Recibido: desde}, nil
}

// RF-25 (hallazgo 4): un Drive que no avanza no genera un bucle: ERROR rechazado.
func TestSubidor_DriveNoAvanza_ErrorRechazado(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	id, _ := e.registrar(7)
	a := &archivosSinAvance{Drive: e.drv}
	svc := e.servicioCon(bsqlite.NuevoRepositorio(), a)
	if _, err := svc.ProcesarSiguiente(conCaja(t)); err != nil {
		t.Fatalf("ProcesarSiguiente = %v", err)
	}
	if s := e.subida(id); s.estado != "ERROR" || s.ultimoError != "rechazado" {
		t.Errorf("subida = %+v; quiero ERROR rechazado", s)
	}
	if n := a.trozos.Load(); n != 1 {
		t.Errorf("SubirTrozo = %d veces; quiero 1", n)
	}
}
