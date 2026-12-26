// RNF-04 RN-07 RN-21 CP-44 (T-PC6-14, ADR 0063): la frase del Dueño se carga una vez, con PIN y auditoría, y
// desde ahí cada Cierre Z hace su backup sin pedirla. SQLite real y paquetes reales en t.TempDir().
package servicio_test

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/backups"
	bsqlite "pos/backend/internal/backups/adaptadores/sqlite"
	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/backups/servicio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

const (
	fraseA = registro.Secreto("CENTINELA ñandú uno")
	fraseB = registro.Secreto("CENTINELA ñandú dos")
)

// crearPaquete es el CrearPaquete real sobre las carpetas del entorno.
func (e *entorno) crearPaquete(ctx context.Context, cf *cifrado.ClaveFrase, turnoID int64) (string, error) {
	return backups.CrearConClave(ctx, backups.Config{DirDatos: filepath.Join(e.dir, "datos"), DirConfig: filepath.Join(e.dir, "config"),
		DirSecretos: e.dirSecretos, DirBackups: e.dirBackups}, e.clave, cf, turnoID)
}

func (e *entorno) cargar(f registro.Secreto) {
	e.t.Helper()
	if err := e.svc.CargarFrase(conCaja(e.t), pinBueno, f, f); err != nil {
		e.t.Fatalf("CargarFrase = %v", err)
	}
}

// z cierra el turno y corre el backup; devuelve la ruta del paquete (vacía si no hay) y si se ignoró la frase escrita.
func (e *entorno) z(turno int64, frase registro.Secreto) (string, bool) {
	e.t.Helper()
	e.turno(turno)
	ignorada, err := e.svc.BackupCierreZ(conCaja(e.t), turno, frase)
	if err != nil {
		e.t.Fatalf("BackupCierreZ(%d) = %v", turno, err)
	}
	if n := e.texto("SELECT archivo FROM backup WHERE turno_id = ?", turno); n != "" {
		return filepath.Join(e.dirBackups, n), ignorada
	}
	return "", ignorada
}

func (e *entorno) estadoBackup(turno int64) string {
	return e.texto("SELECT estado FROM backup WHERE turno_id = ?", turno)
}

func (e *entorno) abreCon(ruta string, f registro.Secreto) bool {
	e.t.Helper()
	err := backups.Restaurar(e.t.Context(), ruta, filepath.Join(e.t.TempDir(), "nueva"), f)
	if err != nil && !errors.Is(err, backups.ErrFrase) {
		e.t.Fatalf("Restaurar = %v", err)
	}
	return err == nil
}

func (e *entorno) filasFrase() int {
	return e.contar("SELECT count(*) FROM secreto WHERE proposito = ?", cifrado.PropositoClaveFrase)
}

// CP-44 *Acepta*: con la frase cargada, un Z sin frase crea un backup que abre con ella y no con otra.
func TestBackupCierreZ_ConFraseCargada(t *testing.T) {
	e := nuevoEntorno(t)
	e.cargar(fraseA)
	ruta, ignorada := e.z(7, "")
	if e.estadoBackup(7) != servicio.BackupCreado || ignorada {
		t.Fatalf("estado = %q, ignorada = %v; quiero CREADO, false", e.estadoBackup(7), ignorada)
	}
	if !e.abreCon(ruta, fraseA) || e.abreCon(ruta, fraseB) {
		t.Error("el backup tiene que abrir con la frase cargada y no con otra")
	}
}

// RNF-11: la PC nueva restaurada ya trae la frase cargada y sigue haciendo backups con ella.
func TestBackupCierreZ_LaPCNuevaConservaLaFrase(t *testing.T) {
	e := nuevoEntorno(t)
	e.cargar(fraseA)
	ruta, _ := e.z(7, "")
	destino := filepath.Join(t.TempDir(), "nueva")
	if err := backups.Restaurar(t.Context(), ruta, destino, fraseA); err != nil {
		t.Fatal(err)
	}
	clave, err := cifrado.CargarClave(filepath.Join(destino, "secretos"))
	if err != nil {
		t.Fatal(err)
	}
	x, err := cifrado.NuevoCifrador(clave)
	if err != nil {
		t.Fatal(err)
	}
	nueva := abrirLectura(t, filepath.Join(destino, "datos", "pos.db"))
	cf, _, hay, err := bsqlite.NuevoFrase(x).Leer(t.Context(), nueva)
	if err != nil || !hay {
		t.Fatalf("frase en la PC nueva: hay = %v, err = %v", hay, err)
	}
	quiero, err := cifrado.DerivarClaveFrase(fraseA, cf.Sal(), cf.Parametros())
	if err != nil || cf.CopiaPlano() != quiero {
		t.Errorf("la clave de la PC nueva no sale de la misma frase (%v)", err)
	}
}

// RNF-04: con frase cargada manda la cargada y la escrita se ignora. La respuesta y el log son iguales con la
// frase correcta y con otra: quien cierra el turno no puede usarlo para probar frases.
func TestBackupCierreZ_LaFraseEscritaSeIgnoraSinComparar(t *testing.T) {
	logs := map[registro.Secreto]string{}
	for _, escrita := range []registro.Secreto{fraseA, fraseB} {
		e := nuevoEntorno(t)
		e.cargar(fraseA)
		e.log.Reset()
		ruta, ignorada := e.z(7, escrita)
		if !ignorada {
			t.Error("fraseIgnorada = false; quiero true")
		}
		if !e.abreCon(ruta, fraseA) || e.abreCon(ruta, fraseB) {
			t.Error("el backup no salió con la frase cargada")
		}
		logs[escrita] = regexp.MustCompile(`time=\S+ `).ReplaceAllString(e.log.String(), "")
	}
	if logs[fraseA] != logs[fraseB] || logs[fraseA] == "" || strings.Contains(logs[fraseA]+logs[fraseB], "CENTINELA") {
		t.Errorf("el log distingue las frases o las lleva:\n%s\n%s", logs[fraseA], logs[fraseB])
	}
}

// Sin frase cargada: con frase escrita, como antes (y no queda guardada); sin nada, SIN_FRASE.
func TestBackupCierreZ_SinFraseCargada(t *testing.T) {
	e := nuevoEntorno(t)
	if ruta, _ := e.z(7, ""); ruta != "" || e.estadoBackup(7) != servicio.BackupSinFrase {
		t.Errorf("sin nada: ruta = %q, estado = %q; quiero SIN_FRASE", ruta, e.estadoBackup(7))
	}
	ruta, ignorada := e.z(8, fraseB)
	if e.estadoBackup(8) != servicio.BackupCreado || ignorada || !e.abreCon(ruta, fraseB) {
		t.Errorf("con frase escrita: estado = %q, ignorada = %v; quiero CREADO y que abra", e.estadoBackup(8), ignorada)
	}
	if e.filasFrase() != 0 {
		t.Error("la frase escrita en el Z quedó cargada sin PIN ni confirmación")
	}
}

// RN-07: la clave guardada ilegible o un paquete que falla dejan FALLIDO (grave en RF-75), nunca SIN_FRASE.
func TestBackupCierreZ_Falla(t *testing.T) {
	t.Run("clave ilegible", func(t *testing.T) {
		e := nuevoEntorno(t)
		e.cargar(fraseA)
		e.exec("UPDATE secreto SET valor_cifrado = 'v1:AAAA' WHERE proposito = ?", cifrado.PropositoClaveFrase)
		e.turno(7)
		if ignorada, err := e.svc.BackupCierreZ(conCaja(t), 7, fraseA); !errors.Is(err, dominio.ErrFraseIlegible) || !ignorada {
			t.Errorf("ignorada = %v, err = %v; quiero true y ErrFraseIlegible", ignorada, err)
		}
		if e.estadoBackup(7) != servicio.BackupFallido {
			t.Errorf("estado = %q; quiero FALLIDO", e.estadoBackup(7))
		}
		est, err := e.svc.EstadoFrase(conCaja(t))
		if err != nil || est.Cargada || est.CargadaEn != nil {
			t.Errorf("EstadoFrase con la clave ilegible = %+v, %v; quiero no cargada", est, err)
		}
		e.cargar(fraseB) // la salida: volver a cargarla
		if ruta, _ := e.z(8, ""); !e.abreCon(ruta, fraseB) {
			t.Error("después de recargarla el backup no abre")
		}
	})
	t.Run("no se puede escribir el paquete", func(t *testing.T) {
		e := nuevoEntorno(t)
		e.cargar(fraseA)
		if err := os.Chmod(e.dirBackups, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(e.dirBackups, 0o700) })
		e.turno(7)
		if _, err := e.svc.BackupCierreZ(conCaja(t), 7, ""); err == nil {
			t.Error("err = nil; quiero el error del paquete")
		}
		if e.estadoBackup(7) != servicio.BackupFallido {
			t.Errorf("estado = %q; quiero FALLIDO", e.estadoBackup(7))
		}
	})
}

// almacenCaido simula una base que no responde: no es lo mismo que una clave ilegible.
type almacenCaido struct{ servicio.AlmacenFrase }

var errBase = errors.New("base bloqueada")

func (almacenCaido) Leer(context.Context, db.Ejecutor) (*cifrado.ClaveFrase, time.Time, bool, error) {
	return nil, time.Time{}, false, errBase
}

// RN-07: si no se sabe si hay una frase cargada, el Z no usa la escrita y la pantalla no dice «sin cargar».
func TestBackupCierreZ_FallaDeLaBase(t *testing.T) {
	e := nuevoEntorno(t)
	d := e.deps(nil)
	d.Frase = almacenCaido{}
	d.CrearPaquete = func(context.Context, *cifrado.ClaveFrase, int64) (string, error) {
		t.Error("creó un paquete sin saber qué frase rige")
		return "", nil
	}
	svc := servicio.Nuevo(d)
	e.turno(7)
	if ignorada, err := svc.BackupCierreZ(conCaja(t), 7, fraseB); !errors.Is(err, errBase) || ignorada {
		t.Errorf("BackupCierreZ = %v, %v; quiero false y el error de la base", ignorada, err)
	}
	if e.estadoBackup(7) != servicio.BackupFallido {
		t.Errorf("estado = %q; quiero FALLIDO", e.estadoBackup(7))
	}
	if _, err := svc.EstadoFrase(conCaja(t)); !errors.Is(err, errBase) {
		t.Errorf("EstadoFrase = %v; quiero el error de la base", err)
	}
}

// RN-07: con el Z ya confirmado, que se corte el pedido no deja el día sin backup.
func TestBackupCierreZ_PedidoCortado(t *testing.T) {
	e := nuevoEntorno(t)
	e.cargar(fraseA)
	e.turno(7)
	ctx, cortar := context.WithCancel(conCaja(t))
	cortar()
	if _, err := e.svc.BackupCierreZ(ctx, 7, ""); err != nil || e.estadoBackup(7) != servicio.BackupCreado {
		t.Errorf("con el pedido cortado: err = %v, estado = %q; quiero CREADO", err, e.estadoBackup(7))
	}
}

// RNF-11: cambiar la frase mientras se crea un backup espera: la copia lleva la misma clave con que se cifró.
func TestBackupCierreZ_CambiarLaFraseEsperaAlBackup(t *testing.T) {
	e := nuevoEntorno(t)
	d := e.deps(nil)
	var svc *servicio.Servicio
	cambio := make(chan error, 1)
	d.CrearPaquete = func(ctx context.Context, cf *cifrado.ClaveFrase, turno int64) (string, error) {
		go func() { cambio <- svc.CargarFrase(conCaja(t), pinBueno, fraseB, fraseB) }()
		select {
		case err := <-cambio:
			t.Errorf("la frase cambió (%v) en medio del backup", err)
			cambio <- err
		case <-time.After(time.Second):
		}
		return e.crearPaquete(ctx, cf, turno)
	}
	svc = servicio.Nuevo(d)
	if err := svc.CargarFrase(conCaja(t), pinBueno, fraseA, fraseA); err != nil {
		t.Fatal(err)
	}
	e.turno(7)
	if _, err := svc.BackupCierreZ(conCaja(t), 7, ""); err != nil {
		t.Fatal(err)
	}
	if err := <-cambio; err != nil {
		t.Fatalf("el cambio de frase no se hizo después del backup: %v", err)
	}
	if n := len(e.ajustes()); n != 2 {
		t.Errorf("cambios auditados = %d; quiero 2", n)
	}
}

// RN-21: cargar y cambiar quedan auditados; el backup viejo abre con la frase vieja y el nuevo con la nueva.
func TestCargarFrase_CargarYCambiar(t *testing.T) {
	e := nuevoEntorno(t)
	if est, err := e.svc.EstadoFrase(conCaja(t)); err != nil || est.Cargada || est.CargadaEn != nil {
		t.Fatalf("EstadoFrase inicial = %+v, %v", est, err)
	}
	e.cargar(fraseA)
	viejo, _ := e.z(7, "")
	e.reloj.Avanzar(time.Hour)
	e.cargar(fraseB)
	nuevo, _ := e.z(8, "")
	if !e.abreCon(viejo, fraseA) || e.abreCon(viejo, fraseB) || !e.abreCon(nuevo, fraseB) || e.abreCon(nuevo, fraseA) {
		t.Error("cada backup tiene que abrir solo con la frase vigente cuando se hizo")
	}
	est, err := e.svc.EstadoFrase(conCaja(t))
	if err != nil || !est.Cargada || est.CargadaEn == nil || !est.CargadaEn.Equal(e.ahora()) {
		t.Errorf("EstadoFrase = %+v, %v; quiero cargada a las %v", est, err, e.ahora())
	}
	if e.filasFrase() != 1 {
		t.Errorf("filas de la frase = %d; quiero 1", e.filasFrase())
	}
	aud := e.auditorias()
	if len(aud) != 2 || aud[0].detalle != `{"ajuste":"cargada"}` || aud[1].detalle != `{"ajuste":"cambiada"}` {
		t.Fatalf("auditorías = %+v; quiero cargada y cambiada", aud)
	}
	for _, a := range aud {
		if a.usuario != e.dueno || a.dispositivo != cajaPC.ID || a.autorizado.Int64 != e.dueno {
			t.Errorf("auditoría = %+v; quiero usuario y autorizado_por %d en la caja", a, e.dueno)
		}
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE entidad = 'backup_frase' AND accion = 'CONFIGURACION_CAMBIADA'"); n != 2 {
		t.Errorf("auditorías de backup_frase = %d; quiero 2", n)
	}
	for _, p := range e.aut.pedidos() {
		if p.SiemprePIN || p.Accion != "CONFIGURACION_CAMBIADA" {
			t.Errorf("solicitud de PIN = acción %q, SiemprePIN %v; quiero que valga el Dueño verificado", p.Accion, p.SiemprePIN)
		}
	}
}

// *Acepta*: ignoradas, vacía o inválida se rechazan antes del PIN; con PIN malo tampoco cambia nada.
func TestCargarFrase_Rechazos(t *testing.T) {
	casos := []struct {
		nombre      string
		pin, f, c   registro.Secreto
		quiero      error
		pedidosDePI int
	}{
		{"distintas", pinBueno, fraseB, fraseA, dominio.ErrFrasesDistintas, 0},
		{"vacía", pinBueno, "", "", dominio.ErrFraseVacia, 0},
		{"inválida", pinBueno, fraseB + " ", fraseB + " ", dominio.ErrFraseInvalida, 0},
		{"PIN malo", pinMalo, fraseB, fraseB, usuarios.ErrPINIncorrecto, 1},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t)
			e.cargar(fraseA)
			antes := len(e.aut.pedidos())
			if err := e.svc.CargarFrase(conCaja(t), c.pin, c.f, c.c); !errors.Is(err, c.quiero) {
				t.Errorf("err = %v; quiero %v", err, c.quiero)
			}
			if n := len(e.aut.pedidos()) - antes; n != c.pedidosDePI {
				t.Errorf("se pidió el PIN %d veces; quiero %d", n, c.pedidosDePI)
			}
			if len(e.auditorias()) != 1 {
				t.Error("un rechazo dejó auditoría de cambio")
			}
			if ruta, _ := e.z(7, ""); !e.abreCon(ruta, fraseA) {
				t.Error("un rechazo cambió la frase cargada")
			}
		})
	}
	e := nuevoEntorno(t)
	if err := e.svc.CargarFrase(t.Context(), pinBueno, fraseA, fraseA); !errors.Is(err, servicio.ErrSinDispositivo) {
		t.Errorf("sin sesión = %v; quiero ErrSinDispositivo", err)
	}
}

// RNF-04 *Acepta*: ni la frase ni su clave (cruda, hex o base64) quedan en la base, el log o la auditoría.
func TestCargarFrase_NadaQuedaAlaVista(t *testing.T) {
	e := nuevoEntorno(t)
	e.cargar(fraseA)
	e.z(7, fraseB)
	cf, _, hay, err := bsqlite.NuevoFrase(e.cifrador).Leer(t.Context(), e.base.Lector())
	if err != nil || !hay {
		t.Fatal(hay, err)
	}
	k := cf.CopiaPlano()
	todo := e.log.String() + e.volcado()
	for _, f := range []string{"pos.db", "pos.db-wal"} {
		b, err := os.ReadFile(filepath.Join(e.dir, "datos", f))
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		todo += string(b)
	}
	if !strings.Contains(todo, cifrado.PropositoClaveFrase) {
		t.Fatal("el volcado no incluye la fila de la frase: la prueba no miraría nada")
	}
	for _, mal := range []string{"CENTINELA", string(k[:]), hex.EncodeToString(k[:]), base64.StdEncoding.EncodeToString(k[:]), base64.RawURLEncoding.EncodeToString(k[:])} {
		if strings.Contains(todo, mal) {
			t.Error("la frase o su clave aparecen en la base, el log o la auditoría")
		}
	}
}

func abrirLectura(t *testing.T, ruta string) *sql.DB {
	t.Helper()
	b, err := sql.Open("sqlite", ruta)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Close() })
	return b
}
