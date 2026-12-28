// Tope de copias locales (auditoría 2026-12-26, decisión D13): se conservan las últimas 30.
package servicio_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	bsqlite "pos/backend/internal/backups/adaptadores/sqlite"
	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/backups/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/usuarios"
)

// copiaZ anota la copia chica del Z de un turno, como el gancho del cierre, y devuelve su ruta.
func (e *entorno) copiaZ(turno int64) string {
	e.t.Helper()
	e.turno(turno)
	ruta := filepath.Join(e.dirBackups, fmt.Sprintf("pos-backup-z%03d.posbkp", turno))
	if err := os.WriteFile(ruta, []byte("copia"), 0o600); err != nil {
		e.t.Fatal(err)
	}
	if err := e.svc.RegistrarBackup(conCaja(e.t), turno, ruta, nil, false); err != nil {
		e.t.Fatalf("RegistrarBackup(turno %d) = %v", turno, err)
	}
	return ruta
}

func existe(ruta string) bool { _, err := os.Lstat(ruta); return err == nil }

// RF-25 RN-07 (D13): sin Drive quedan las últimas 30; las filas del registro no se tocan y un archivo que la base no
// conoce (el de `crear-backup`, o el de antes de restaurar) no se borra.
func TestTopeDeCopiasLocales_D13(t *testing.T) {
	e := nuevoEntorno(t)
	suelta := filepath.Join(e.dirBackups, "pos-backup-suelta.posbkp")
	if err := os.WriteFile(suelta, []byte("sin anotar"), 0o600); err != nil {
		t.Fatal(err)
	}
	var rutas []string
	for turno := int64(1); turno <= 33; turno++ {
		rutas = append(rutas, e.copiaZ(turno))
	}
	for i, ruta := range rutas {
		if quiero := i >= 3; existe(ruta) != quiero {
			t.Errorf("copia del turno %d: existe = %v; quiero %v", i+1, existe(ruta), quiero)
		}
	}
	if !existe(suelta) {
		t.Error("se borró un archivo que no está anotado")
	}
	if n := e.contar("SELECT count(*) FROM backup"); n != 33 {
		t.Errorf("filas de backup = %d; quiero 33", n)
	}
}

// RF-25 RF-74 (D13): no se borra una copia que todavía tiene que subir a Drive (pendiente, subiendo o con error) ni la
// previa a una actualización; una ya subida sí.
func TestTopeDeCopiasLocales_NoBorraSinSubirNiLaDeActualizar_D13(t *testing.T) {
	e := nuevoEntorno(t)
	previa := filepath.Join(e.dirBackups, "pos-backup-previa.posbkp")
	if err := os.WriteFile(previa, []byte("antes de actualizar"), 0o600); err != nil {
		t.Fatal(err)
	}
	anot := servicio.Anotador{Base: e.base, Repo: bsqlite.NuevoRepositorio(), Reloj: e.reloj,
		Auditoria: auditoria.NuevoServicio(e.reloj, e.base, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada, servicio.AccionBackupCreado)...)}
	if err := anot.AnotarActualizacion(conCaja(t), previa, servicio.Autoria{UsuarioID: e.dueno, AutorizadoPor: e.dueno, DispositivoID: e.caja}); err != nil {
		t.Fatal(err)
	}
	e.conectar()
	pendiente, subiendo, conError, subida := e.copiaZ(1), e.copiaZ(2), e.copiaZ(3), e.copiaZ(4)
	estado := func(turno int64, st dominio.EstadoSubida) {
		e.exec(`UPDATE backup_subida SET estado = ? WHERE backup_id = (SELECT id FROM backup WHERE turno_id = ?)`, string(st), turno)
	}
	estado(2, dominio.SubidaSubiendo)
	estado(3, dominio.SubidaError)
	e.exec(`UPDATE backup_subida SET estado = 'SUBIDO', drive_file_id = 'id-4', subido_en = created_at
		WHERE backup_id = (SELECT id FROM backup WHERE turno_id = 4)`)
	for turno := int64(5); turno <= 34; turno++ {
		e.copiaZ(turno)
	}
	for nombre, ruta := range map[string]string{"pendiente": pendiente, "subiendo": subiendo, "con error": conError, "previa a actualizar": previa} {
		if !existe(ruta) {
			t.Errorf("se borró la copia %s", nombre)
		}
	}
	if existe(subida) {
		t.Error("la copia ya subida y fuera de las últimas 30 sigue ahí")
	}
}

// D13: si una copia vieja no se puede borrar, la nueva se anota igual y el problema queda en el registro.
func TestTopeDeCopiasLocales_ElBorradoNoFrenaLaCopia_D13(t *testing.T) {
	e := nuevoEntorno(t)
	primera := e.copiaZ(1)
	for turno := int64(2); turno <= 30; turno++ {
		e.copiaZ(turno)
	}
	// Una carpeta con algo adentro en su lugar: os.Remove falla también corriendo como root.
	if err := os.Remove(primera); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(primera, "algo"), 0o700); err != nil {
		t.Fatal(err)
	}
	nueva := e.copiaZ(31)
	if !existe(nueva) || e.contar("SELECT count(*) FROM backup WHERE turno_id = 31 AND estado = 'CREADO'") != 1 {
		t.Error("la copia nueva no quedó")
	}
	if !strings.Contains(e.log.String(), "no se pudo borrar una copia vieja") {
		t.Errorf("el registro no avisa: %s", e.log.String())
	}
}
