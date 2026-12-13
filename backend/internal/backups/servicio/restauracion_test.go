// RF-25 RN-07 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (T-PC4-03 a, tanda C).
// Restauración de prueba: el archivo que quedó en el Drive falso se abre con la frase
// y reconstruye la base; con una frase equivocada falla sin instalar nada.
package servicio_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/backups"
	"pos/backend/internal/shared/registro"

	_ "modernc.org/sqlite"
)

const fraseBackup = registro.Secreto("frase-del-duenio-de-prueba")

// crearPaqueteReal arma el .posbkp real del turno con backups.Crear (frase del Dueño).
func (e *entorno) crearPaqueteReal(turno int64) string {
	e.t.Helper()
	ruta, err := backups.Crear(context.Background(), backups.Config{
		DirDatos: filepath.Join(e.dir, "datos"), DirConfig: filepath.Join(e.dir, "config"),
		DirSecretos: e.dirSecretos, DirBackups: e.dirBackups,
	}, e.clave, fraseBackup, turno)
	if err != nil {
		e.t.Fatalf("backups.Crear = %v", err)
	}
	return ruta
}

func filasTurno(t *testing.T, ruta string) (turno7 int, usuarios int) {
	t.Helper()
	b, err := sql.Open("sqlite", ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if err := b.QueryRow("SELECT count(*) FROM caja_turno WHERE id = 7 AND estado = 'CERRADO'").Scan(&turno7); err != nil {
		t.Fatalf("base restaurada: %v", err)
	}
	if err := b.QueryRow("SELECT count(*) FROM usuario").Scan(&usuarios); err != nil {
		t.Fatal(err)
	}
	return
}

// RF-25 RN-07 CP-19 «restauración de prueba exitosa»: Z → backup real → subida al falso
// → se lee el archivo de drive-falso → Restaurar con la frase reconstruye la base;
// con la frase equivocada falla y no instala nada.
func TestRestauracionDePrueba_ConArchivoDelFalso_CP19(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	e.turno(7)
	ruta := e.crearPaqueteReal(7)
	if err := e.svc.RegistrarBackup(conCaja(t), 7, ruta, nil, false); err != nil {
		t.Fatalf("RegistrarBackup = %v", err)
	}
	id := int64(e.contar("SELECT id FROM backup WHERE turno_id = 7"))
	e.procesar()
	s := e.subida(id)
	if s.estado != "SUBIDO" {
		t.Fatalf("subida = %+v; quiero SUBIDO", s)
	}
	_, bajado, ok := e.drv.Archivo(s.driveFileID)
	if !ok {
		t.Fatal("el archivo no está en el Drive falso")
	}
	original, err := os.ReadFile(ruta)
	if err != nil || string(original) != string(bajado) {
		t.Fatalf("lo que está en Drive no es el backup local (%v)", err)
	}
	enDisco := filepath.Join(e.dir, "bajado.posbkp")
	if err := os.WriteFile(enDisco, bajado, 0o600); err != nil {
		t.Fatal(err)
	}

	destino := filepath.Join(e.dir, "restaurada")
	if err := backups.Restaurar(context.Background(), enDisco, destino, fraseBackup); err != nil {
		t.Fatalf("Restaurar con la frase = %v", err)
	}
	if tur, usu := filasTurno(t, filepath.Join(destino, "datos", "pos.db")); tur != 1 || usu < 1 {
		t.Errorf("base restaurada: turno 7 cerrado = %d, usuarios = %d; quiero 1 y ≥ 1", tur, usu)
	}

	malo := filepath.Join(e.dir, "restaurada-mala")
	err = backups.Restaurar(context.Background(), enDisco, malo, registro.Secreto("frase-equivocada"))
	if !errors.Is(err, backups.ErrFrase) {
		t.Fatalf("Restaurar con la frase equivocada = %v; quiero ErrFrase", err)
	}
	if _, err := os.Stat(malo); err == nil {
		t.Error("la restauración con frase equivocada instaló algo")
	}
}

// RF-25: el aviso mensual de restauración de prueba sigue andando (la subida a Drive
// no lo toca).
func TestAvisoMensual_RestauracionDePrueba_SigueAndando(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	e.registrar(7)
	e.procesar()
	datos := filepath.Join(e.dir, "datos")
	ahora := e.reloj.Ahora()

	if avisa, err := backups.AvisoRestauracionPrueba(datos, ahora); err != nil || !avisa {
		t.Fatalf("aviso sin restauración de prueba = %v, %v; quiero true (subir a Drive no cuenta como prueba)", avisa, err)
	}
	if err := backups.RegistrarRestauracionPrueba(datos, ahora); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		dias  time.Duration
		avisa bool
	}{{29 * 24 * time.Hour, false}, {30 * 24 * time.Hour, true}} {
		if avisa, err := backups.AvisoRestauracionPrueba(datos, ahora.Add(c.dias)); err != nil || avisa != c.avisa {
			t.Errorf("aviso a %v = %v, %v; quiero %v", c.dias, avisa, err, c.avisa)
		}
	}
}
