// RF-25 RN-07 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (T-PC4-03 a, tanda C).
// Registro del backup del Z: con y sin Drive, fallido, sin frase, sha256 y tamaño.
// SQLite real en t.TempDir(), Drive falso, reloj falso. Contrato en ayudas_test.go.
//
// Decisiones de firma que el plan no fijaba (el implementador las respeta o avisa):
//   - backup.error: "fallo_crear" (FALLIDO) y "sin_frase" (SIN_FRASE); nunca el texto del error original.
//   - RegistrarBackup no devuelve error por un backup FALLIDO o SIN_FRASE: el rastro es la fila.
//   - Con Drive REAUTORIZAR la cola igual recibe el backup (sale al reconectar).
package servicio_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/backups/adaptadores/falso"
	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/backups/servicio"
)

type filaBackup struct {
	estado, archivo, sha, errCorto string
	tamano                         int64
	hayArchivo                     bool
}

func (e *entorno) backup(turno int64) filaBackup {
	e.t.Helper()
	var f filaBackup
	var archivo, sha, ec *string
	var tam *int64
	err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT estado, archivo, tamano_bytes, sha256, error FROM backup WHERE turno_id = ?", turno).Scan(&f.estado, &archivo, &tam, &sha, &ec)
	if err != nil {
		e.t.Fatalf("backup del turno %d: %v", turno, err)
	}
	if archivo != nil {
		f.archivo, f.hayArchivo = *archivo, true
	}
	if tam != nil {
		f.tamano = *tam
	}
	if sha != nil {
		f.sha = *sha
	}
	if ec != nil {
		f.errCorto = *ec
	}
	return f
}

// RF-25 RN-07 CP-19: con Drive conectado, el backup se anota y entra en la cola
// PENDIENTE para salir de inmediato, sin llamar a Google desde el cierre.
func TestRegistrarBackup_ConDrive_CreaCola(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	id, _ := e.registrar(7)

	f := e.backup(7)
	if f.estado != servicio.BackupCreado || f.archivo != dominio.NombreRemoto(7, e.reloj.Ahora()) {
		t.Fatalf("backup = %+v; quiero CREADO con el nombre base del archivo local", f)
	}
	s := e.subida(id)
	if s.estado != "PENDIENTE" || s.intentos != 0 || s.driveFileID != "" || s.ultimoError != "" {
		t.Errorf("subida = %+v; quiero PENDIENTE, 0 intentos, sin id ni error", s)
	}
	if s.proximo.After(e.ahora()) {
		t.Errorf("proximo_intento = %v; quiero ya vencido (ahora %v)", s.proximo, e.ahora())
	}
	if n := e.drv.Llamadas(falso.OpTodas); n != 0 {
		t.Errorf("RegistrarBackup llamó %d veces a Drive; el cierre no espera a la subida", n)
	}
	if estado, _ := e.conexion(); estado != servicio.ConexionConectada {
		t.Errorf("drive_conexion = %s; quiero CONECTADA", estado)
	}
}

// RF-25 RN-07: sin Drive conectado no se crea cola; el backup local queda anotado.
func TestRegistrarBackup_SinDrive_NoCreaCola(t *testing.T) {
	e := nuevoEntorno(t)
	e.registrar(7)
	if f := e.backup(7); f.estado != servicio.BackupCreado || !f.hayArchivo {
		t.Fatalf("backup = %+v; quiero CREADO", f)
	}
	if n := e.contar("SELECT count(*) FROM backup_subida"); n != 0 {
		t.Errorf("backup_subida tiene %d filas sin Drive conectado; quiero 0", n)
	}
}

// RN-07: si el backup local falló, queda el rastro «Falló» (sin el texto del error) y no hay cola.
func TestRegistrarBackup_Fallido_Rastro(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	e.turno(7)
	err := e.svc.RegistrarBackup(conCaja(t), 7, "", errors.New("write /srv/datos/backups: no space left on device"), false)
	if err != nil {
		t.Fatalf("RegistrarBackup con backup fallido = %v; quiero nil (el Z ya está confirmado)", err)
	}
	f := e.backup(7)
	if f.estado != servicio.BackupFallido || f.errCorto != servicio.ErrorFalloCrear || f.hayArchivo {
		t.Errorf("backup = %+v; quiero FALLIDO / %q sin archivo", f, servicio.ErrorFalloCrear)
	}
	if n := e.contar("SELECT count(*) FROM backup_subida"); n != 0 {
		t.Errorf("backup_subida = %d filas; un backup FALLIDO no se sube", n)
	}
	if v := e.volcado(); strings.Contains(v, "no space left") || strings.Contains(v, "/srv/datos") {
		t.Error("el texto del error original quedó guardado en la base")
	}
}

// RN-07: un Z sin frase_backup deja SIN_FRASE, sin cola, y el Z queda confirmado igual.
func TestRegistrarBackup_SinFrase_SIN_FRASE(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	e.turno(7)
	if err := e.svc.RegistrarBackup(conCaja(t), 7, "", nil, true); err != nil {
		t.Fatalf("RegistrarBackup sin frase = %v; quiero nil", err)
	}
	f := e.backup(7)
	if f.estado != servicio.BackupSinFrase || f.errCorto != servicio.ErrorSinFrase || f.hayArchivo {
		t.Errorf("backup = %+v; quiero SIN_FRASE / %q sin archivo", f, servicio.ErrorSinFrase)
	}
	if n := e.contar("SELECT count(*) FROM backup_subida"); n != 0 {
		t.Errorf("backup_subida = %d filas; un Z sin frase no se sube", n)
	}
	if n := e.contar("SELECT count(*) FROM caja_turno WHERE id = 7 AND estado = 'CERRADO'"); n != 1 {
		t.Error("el turno 7 no quedó cerrado")
	}
}

// Con Drive en REAUTORIZAR el backup igual entra en la cola: sale al reconectar.
func TestRegistrarBackup_Reautorizar_IgualEncola(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	e.exec("UPDATE drive_conexion SET estado = 'REAUTORIZAR' WHERE id = 1")
	id, _ := e.registrar(7)
	if s := e.subida(id); s.estado != "PENDIENTE" {
		t.Errorf("subida = %+v; quiero PENDIENTE", s)
	}
}

// RF-25 RN-07: el tamaño y el sha256 guardados son los del archivo real.
func TestRegistrarBackup_SHA256YTamano(t *testing.T) {
	e := nuevoEntorno(t)
	_, contenido := e.registrar(7)
	f := e.backup(7)
	if f.tamano != int64(tamanoPaquete) || f.tamano != int64(len(contenido)) {
		t.Errorf("tamano_bytes = %d; quiero %d", f.tamano, len(contenido))
	}
	if f.sha != sha256Hex(contenido) {
		t.Errorf("sha256 = %s; quiero %s", f.sha, sha256Hex(contenido))
	}
	// La base no guarda la ruta absoluta: solo el nombre base.
	if f.archivo != filepath.Base(f.archivo) {
		t.Errorf("archivo = %q; quiero el nombre base", f.archivo)
	}
}

// Un archivo que no existe al registrar no deja un CREADO falso: queda FALLIDO.
func TestRegistrarBackup_ArchivoInexistente_Fallido(t *testing.T) {
	e := nuevoEntorno(t)
	e.turno(7)
	ruta := filepath.Join(e.dirBackups, "no-existe.posbkp")
	if _, err := os.Stat(ruta); err == nil {
		t.Fatal("el archivo de prueba existe")
	}
	if err := e.svc.RegistrarBackup(conCaja(t), 7, ruta, nil, false); err != nil {
		t.Fatalf("RegistrarBackup = %v; quiero nil", err)
	}
	if f := e.backup(7); f.estado != servicio.BackupFallido || f.hayArchivo {
		t.Errorf("backup = %+v; quiero FALLIDO sin archivo", f)
	}
}

// Estado y Listar: el último primero, con su subida; nunca secretos.
func TestListar_UltimosPrimero_ConSubida(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	e.registrar(5)
	e.reloj.Avanzar(time.Hour)
	e.registrar(6)
	e.turno(7)
	if err := e.svc.RegistrarBackup(conCaja(t), 7, "", nil, true); err != nil {
		t.Fatal(err)
	}

	l, err := e.svc.Listar(conCaja(t), 2)
	if err != nil {
		t.Fatalf("Listar = %v", err)
	}
	if len(l) != 2 || l[0].TurnoID != 7 || l[1].TurnoID != 6 {
		t.Fatalf("Listar(2) = %+v; quiero turnos 7 y 6", l)
	}
	if l[0].Estado != servicio.BackupSinFrase || l[0].Subida != nil {
		t.Errorf("turno 7 = %+v; quiero SIN_FRASE sin subida", l[0])
	}
	if l[1].Estado != servicio.BackupCreado || l[1].Subida == nil || l[1].Subida.Estado != dominio.SubidaPendiente {
		t.Errorf("turno 6 = %+v; quiero CREADO con subida PENDIENTE", l[1])
	}
	if l[1].SHA256 == "" || l[1].TamanoBytes != tamanoPaquete {
		t.Errorf("turno 6 sin tamaño ni sha256: %+v", l[1])
	}
}
