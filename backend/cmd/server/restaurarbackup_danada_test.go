// RF-74, RNF-04, RNF-11 (auditoría 2026-12-22, A2 y M10; ADR 0083): se puede restaurar con la base actual rota, y una restauración que
// falla después de instalar deja todo como estaba.
package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"pos/backend/internal/shared/config"
)

func backupDePrueba(t *testing.T) (env map[string]string, dir, ruta string) {
	t.Helper()
	env, dir = envMigrada(t)
	fijarPINPrevio(t, env)
	dirBackups := crearDirBackups(t, dir)
	sembrarVentaEnN(t, env, dir)
	var out, errOut bufferSeguro
	if err := runCrearBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct), &out, &errOut); err != nil {
		t.Fatalf("crear-backup: %v", err)
	}
	return env, dir, archivosBackup(t, dirBackups)[0]
}

func TestRestaurarBackup_BaseActualDanada(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		romper func(b []byte) []byte
	}{
		{"no es una base", func([]byte) []byte { return bytes.Repeat([]byte("basura "), 4000) }},
		{"vacía", func([]byte) []byte { return []byte{} }},
		{"páginas rotas", func(b []byte) []byte {
			for i := 4096; i < len(b); i++ {
				b[i] = 0xFF
			}
			return b
		}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			env, dir, paquete := backupDePrueba(t)
			rutaDB := filepath.Join(dir, "pos.db")
			sano, err := os.ReadFile(rutaDB)
			if err != nil {
				t.Fatal(err)
			}
			rota := caso.romper(sano)
			if err := os.WriteFile(rutaDB, rota, 0o600); err != nil {
				t.Fatal(err)
			}

			var out, errOut bufferSeguro
			if err := runRestaurarBackup(t.Context(), entorno(env), nuevoLectorFalso("no", frasePruebaAct), []string{paquete}, &out, &errOut); !errors.Is(err, errRestauracionSinConfirmar) {
				t.Fatalf("sin confirmar = %v; quiero errRestauracionSinConfirmar", err)
			}
			if b, _ := os.ReadFile(rutaDB); !bytes.Equal(b, rota) {
				t.Fatal("sin confirmar tocó la base")
			}

			var ok, okErr bufferSeguro
			if err := runRestaurarBackup(t.Context(), entorno(env), nuevoLectorFalso("recuperar", frasePruebaAct), []string{paquete}, &ok, &okErr); err != nil {
				t.Fatalf("restaurar = %v\n%s", err, okErr.String())
			}
			if !strings.Contains(ok.String(), "dañada") {
				t.Errorf("salida = %q", ok.String())
			}
			if n := ventasEn(t, dir); n != 1 {
				t.Errorf("ventas = %d; quiero la del backup", n)
			}
			apartadas, _ := filepath.Glob(rutaDB + ".danada-*")
			apartadas = slices.DeleteFunc(apartadas, func(r string) bool { return strings.HasSuffix(r, "-wal") || strings.HasSuffix(r, "-shm") })
			if len(apartadas) != 1 {
				t.Fatalf("base apartada = %v; quiero una", apartadas)
			}
			if b, _ := os.ReadFile(apartadas[0]); !bytes.Equal(b, rota) {
				t.Error("la base apartada no es la que estaba")
			}
			if r, _ := filepath.Glob(filepath.Join(dir, "*.rollback")); len(r) != 0 {
				t.Errorf("quedó %v", r)
			}
			apagar(t, arrancar(t, env))
		})
	}
}

// Si la base instalada no abre, vuelve lo anterior (base, configuración y clave).
func TestInstalarBackup_DeshacerReponeLoAnterior(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{DirDatos: dir, DirConfig: filepath.Join(dir, "config"), DirSecretos: filepath.Join(dir, "secretos")}
	staging := filepath.Join(dir, ".restauracion-1")
	poner := func(ruta, texto string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	rutas := map[string]string{
		filepath.Join(dir, "pos.db"): "base vieja", filepath.Join(dir, "pos.db-wal"): "wal viejo",
		filepath.Join(cfg.DirConfig, "a.json"): "config vieja", filepath.Join(cfg.DirSecretos, "clave-datos"): "clave vieja",
	}
	for r, v := range rutas {
		poner(r, v)
	}
	poner(filepath.Join(staging, "datos", "pos.db"), "base nueva")
	poner(filepath.Join(staging, "config", "b.json"), "config nueva")
	poner(filepath.Join(staging, "secretos", "clave-datos"), "clave nueva")

	inst, err := instalarBackupCompleto(staging, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "pos.db")); string(b) != "base nueva" {
		t.Fatalf("instalada = %q", b)
	}
	poner(filepath.Join(dir, "pos.db-wal"), "wal nuevo") // lo que dejó la base nueva al abrirse
	poner(filepath.Join(dir, "pos.db-shm"), "shm nuevo")
	inst.deshacer()
	comprobarViejos := func() {
		t.Helper()
		for r, v := range rutas {
			if b, _ := os.ReadFile(r); string(b) != v {
				t.Errorf("%s = %q; quiero %q", filepath.Base(r), b, v)
			}
		}
	}
	comprobarViejos()
	for _, r := range []string{filepath.Join(dir, "pos.db-shm"), filepath.Join(cfg.DirConfig, "b.json")} {
		if _, err := os.Stat(r); err == nil {
			t.Errorf("quedó %s de la base nueva", filepath.Base(r))
		}
	}

	// Si falla antes de poner nada nuevo (acá, falta la base en staging), no se pierde el -wal original.
	if _, err := instalarBackupCompleto(filepath.Join(dir, ".restauracion-vacia"), cfg); err == nil {
		t.Fatal("instalar sin base no falló")
	}
	comprobarViejos()
}

// Un corte entre instalar y confirmar deja lo original en .rollback: repetir el comando no lo borra.
func TestRestaurarBackup_RepetirTrasUnCorteNoBorraLoOriginal(t *testing.T) {
	env, dir, paquete := backupDePrueba(t)
	original := []byte("la base original, con ventas que no están en el backup")
	if err := os.WriteFile(filepath.Join(dir, "pos.db.rollback"), original, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pos.db-wal.rollback"), []byte("wal"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bufferSeguro
	if err := runRestaurarBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct), []string{paquete}, &out, &errOut); err != nil {
		t.Fatalf("restaurar = %v\n%s", err, errOut.String())
	}
	if w, _ := filepath.Glob(filepath.Join(dir, "pos.db.anterior-*-wal")); len(w) != 1 {
		t.Errorf("el -wal guardado = %v; quiero uno con el nombre de su base", w)
	}
	guardadas, _ := filepath.Glob(filepath.Join(dir, "pos.db.anterior-*[0-9]"))
	if len(guardadas) != 1 {
		t.Fatalf("guardadas = %v; quiero una", guardadas)
	}
	if b, _ := os.ReadFile(guardadas[0]); !bytes.Equal(b, original) {
		t.Error("la copia guardada no es la original")
	}
	if !strings.Contains(out.String(), guardadas[0]) {
		t.Errorf("la salida no dice dónde quedó:\n%s", out.String())
	}
}

// Una restauración que falla después de instalar (acá, al auditar) no se lleva la base que andaba.
func TestRestaurarBackup_FallaDespuesDeInstalar(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	dirBackups := crearDirBackups(t, dir)
	sembrarVentaEnN(t, env, dir)
	trigger := func(q string) {
		t.Helper()
		b := abrirBase(t, dir)
		defer b.Cerrar()
		if _, err := b.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	trigger(`CREATE TRIGGER falla_prueba BEFORE INSERT ON log_auditoria WHEN NEW.accion = 'RESTAURAR_BACKUP' BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END`)
	var out, errOut bufferSeguro
	if err := runCrearBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct), &out, &errOut); err != nil {
		t.Fatalf("crear-backup: %v", err)
	}
	trigger(`DROP TRIGGER falla_prueba`)
	venderOtra(t, env, dir)
	var sal, salErr bufferSeguro
	if err := runRestaurarBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct, "recuperar"),
		[]string{archivosBackup(t, dirBackups)[0]}, &sal, &salErr); err == nil || !strings.Contains(err.Error(), "falla de prueba") {
		t.Fatalf("restaurar = %v; quiero la falla de prueba", err)
	}
	if n := ventasEn(t, dir); n != 2 {
		t.Errorf("ventas = %d; quiero las 2 de antes de restaurar", n)
	}
	apagar(t, arrancar(t, env))
}

// El corte cayó con la base y los secretos ya apartados: repetir el comando los repone, pide el PIN de siempre y restaura.
func TestRestaurarBackup_RepetirSinSecretos(t *testing.T) {
	env, dir, paquete := backupDePrueba(t)
	cfg, err := config.Cargar(entorno(env))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []string{filepath.Join(dir, "pos.db"), cfg.DirSecretos} {
		if err := os.Rename(r, r+".rollback"); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bufferSeguro
	if err := runRestaurarBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct), []string{paquete}, &out, &errOut); err != nil {
		t.Fatalf("restaurar = %v\n%s", err, errOut.String())
	}
	if !strings.Contains(out.String(), "Volvió a su lugar lo que había") {
		t.Errorf("la salida no dice que volvió lo anterior:\n%s", out.String())
	}
	apagar(t, arrancar(t, env))
}
