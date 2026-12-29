// RF-74, RNF-08 (SIM-20261229 G2; ADR 0083): un corte de luz en cualquier paso de `restaurar-backup` se arregla
// repitiendo el comando, sin perder lo que había y pidiendo siempre el PIN del Dueño.
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/shared/config"
)

// copiarDisco copia la carpeta entera con sus permisos: es el disco como queda si se corta la luz en ese momento. La
// marca lleva rutas completas: se pasan a la carpeta nueva.
func copiarDisco(t *testing.T, de, a string) {
	t.Helper()
	if out, err := exec.CommandContext(t.Context(), "cp", "-a", de, a).CombinedOutput(); err != nil {
		t.Fatalf("copiar %s: %v\n%s", de, err, out)
	}
	marca := filepath.Join(a, archivoRestauracionPendiente)
	if b, err := os.ReadFile(marca); err == nil {
		if err := os.WriteFile(marca, bytes.ReplaceAll(b, []byte(`"`+de+`/`), []byte(`"`+a+`/`)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func envEn(dir string) map[string]string {
	return map[string]string{
		"POS_DIR_DATOS": dir, "POS_DIR_CONFIG": filepath.Join(dir, "config"),
		"POS_DIRECCION": "127.0.0.1:0", "POS_LOG_FORMATO": "json",
	}
}

// cortesDeRestaurar restaura una copia de 1 venta sobre una base con 2 y devuelve el disco antes de cada paso.
func cortesDeRestaurar(t *testing.T) (discos []string, paquete string) {
	t.Helper()
	env, dir, original := backupDePrueba(t)
	venderOtra(t, env, dir)
	afuera := t.TempDir()
	paquete = filepath.Join(afuera, "copia.posbkp")
	copiarDisco(t, original, paquete)
	pasoRestauracion = func() {
		d := filepath.Join(afuera, fmt.Sprintf("corte-%02d", len(discos)+1))
		copiarDisco(t, dir, d)
		discos = append(discos, d)
	}
	defer func() { pasoRestauracion = func() {} }()
	var out, errOut bufferSeguro
	if err := runRestaurarBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct, "recuperar"),
		[]string{paquete}, &out, &errOut); err != nil {
		t.Fatalf("restaurar = %v\n%s", err, errOut.String())
	}
	if n := ventasEn(t, dir); n != 1 {
		t.Fatalf("ventas = %d; quiero la de la copia", n)
	}
	// Marca, tres cosas apartadas, tres puestas, sacar la marca y borrar lo apartado.
	if len(discos) < 9 {
		t.Fatalf("pasos = %d; quiero todos los cambios en el disco", len(discos))
	}
	return discos, paquete
}

func TestRestaurarBackup_CortarEnCadaPaso(t *testing.T) {
	discos, paquete := cortesDeRestaurar(t)
	repetir := func(t *testing.T, disco string) {
		t.Helper()
		lector := nuevoLectorFalso(pinBueno, frasePruebaAct, "recuperar")
		var out, errOut bufferSeguro
		if err := runRestaurarBackup(t.Context(), entorno(envEn(disco)), lector, []string{paquete}, &out, &errOut); err != nil {
			t.Fatalf("repetir = %v\n%s", err, errOut.String())
		}
		if l := lector.lecturas(); len(l) == 0 || !strings.Contains(l[0], "PIN") {
			t.Errorf("lo primero que pidió = %q; quiero el PIN del Dueño", l)
		}
		if n := ventasEn(t, disco); n != 1 {
			t.Errorf("ventas = %d; quiero la de la copia", n)
		}
		apagar(t, arrancar(t, envEn(disco)))
	}
	for i, disco := range discos {
		nombre := fmt.Sprintf("paso %d de %d", i+1, len(discos))
		arranque, sinMarca := disco+"-arranque", disco+"-sin-marca"
		copiarDisco(t, disco, arranque)
		copiarDisco(t, disco, sinMarca)
		marca := filepath.Join(sinMarca, archivoRestauracionPendiente)
		_, errMarca := os.Stat(marca)

		t.Run(nombre+", repetir", func(t *testing.T) {
			t.Parallel()
			repetir(t, disco)
		})
		t.Run(nombre+", arrancar", func(t *testing.T) {
			t.Parallel()
			apagar(t, arrancar(t, envEn(arranque)))
			quiero := 2 // hasta confirmar, lo que había
			if i > 0 && errMarca != nil {
				quiero = 1 // sin la marca la copia ya quedó puesta y auditada
			}
			if n := ventasEn(t, arranque); n != quiero {
				t.Errorf("ventas = %d; quiero %d", n, quiero)
			}
			if _, err := os.Stat(filepath.Join(arranque, archivoRestauracionPendiente)); err == nil {
				t.Error("quedó la marca")
			}
		})
		// Así lo dejaba la versión anterior del programa: a medias y sin marca.
		if errMarca == nil {
			t.Run(nombre+", repetir sin marca", func(t *testing.T) {
				t.Parallel()
				if err := os.Remove(marca); err != nil {
					t.Fatal(err)
				}
				repetir(t, sinMarca)
			})
		}
	}
}

// A medias, con el PIN mal no se restaura nada y vuelve lo que había.
func TestRestaurarBackup_CortadaConPINIncorrecto(t *testing.T) {
	discos, paquete := cortesDeRestaurar(t)
	for i, disco := range discos {
		t.Run(fmt.Sprintf("paso %d de %d", i+1, len(discos)), func(t *testing.T) {
			t.Parallel()
			_, errMarca := os.Stat(filepath.Join(disco, archivoRestauracionPendiente))
			var out, errOut bufferSeguro
			if err := runRestaurarBackup(t.Context(), entorno(envEn(disco)), nuevoLectorFalso("9999", frasePruebaAct, "recuperar"),
				[]string{paquete}, &out, &errOut); err == nil {
				t.Fatal("restauró con el PIN mal")
			}
			quiero := 2
			if i > 0 && errMarca != nil {
				quiero = 1
			}
			if n := ventasEn(t, disco); n != quiero {
				t.Errorf("ventas = %d; quiero %d", n, quiero)
			}
		})
	}
}

// Sin marca no se sabe si la base puesta es la de la copia o la de siempre (con un «.rollback» viejo al lado y la clave
// perdida): lo que se saca se guarda aparte, no se borra.
func TestReponerSinMarca_NoBorraLaBasePuesta(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{DirDatos: dir, DirConfig: filepath.Join(dir, "config"), DirSecretos: filepath.Join(dir, "secretos")}
	for ruta, texto := range map[string]string{
		"pos.db": "ventas de hoy", "pos.db-wal": "wal de hoy", "pos.db.rollback": "vieja",
		"config/a.json": "config", "secretos.rollback/clave-datos": "clave vieja",
	} {
		ruta = filepath.Join(dir, ruta)
		if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if repuesto, err := reponerRestauracionSinMarca(cfg); err != nil || !repuesto {
		t.Fatalf("reponer = %v, %v; quiero true", repuesto, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "pos.db")); string(b) != "vieja" {
		t.Errorf("pos.db = %q; quiero la apartada", b)
	}
	for patron, quiero := range map[string]string{"pos.db.anterior-*[0-9]": "ventas de hoy", "pos.db.anterior-*-wal": "wal de hoy"} {
		guardadas, _ := filepath.Glob(filepath.Join(dir, patron))
		if len(guardadas) != 1 {
			t.Fatalf("%s = %v; quiero una guardada", patron, guardadas)
		}
		if b, _ := os.ReadFile(guardadas[0]); string(b) != quiero {
			t.Errorf("%s = %q; quiero %q", patron, b, quiero)
		}
	}
}

// Una carpeta apartada de una restauración más vieja no pisa la que está en uso.
func TestReponerSinMarca_NoUsaApartadosAjenos(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{DirDatos: dir, DirConfig: filepath.Join(dir, "config"), DirSecretos: filepath.Join(dir, "secretos")}
	poner := func(ruta, texto string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Se cortó con solo la base apartada; config.rollback es de otra vez.
	poner(filepath.Join(dir, "pos.db.rollback"), "base")
	poner(filepath.Join(dir, "pos.db-wal"), "wal")
	poner(filepath.Join(cfg.DirConfig, "a.json"), "config en uso")
	poner(filepath.Join(cfg.DirConfig+".rollback", "a.json"), "config vieja")
	poner(filepath.Join(cfg.DirSecretos, "clave-datos"), "clave")
	if repuesto, err := reponerRestauracionSinMarca(cfg); err != nil || !repuesto {
		t.Fatalf("reponer = %v, %v; quiero true", repuesto, err)
	}
	for ruta, quiero := range map[string]string{
		filepath.Join(dir, "pos.db"): "base", filepath.Join(dir, "pos.db-wal"): "wal",
		filepath.Join(cfg.DirConfig, "a.json"): "config en uso", filepath.Join(cfg.DirSecretos, "clave-datos"): "clave",
	} {
		if b, _ := os.ReadFile(ruta); string(b) != quiero {
			t.Errorf("%s = %q; quiero %q", filepath.Base(ruta), b, quiero)
		}
	}
	if viejas, _ := filepath.Glob(cfg.DirConfig + ".anterior-*"); len(viejas) != 1 {
		t.Errorf("config de la otra vez = %v; quiero una guardada", viejas)
	}
	// Con todo en su lugar no hace nada.
	if repuesto, err := reponerRestauracionSinMarca(cfg); err != nil || repuesto {
		t.Errorf("segunda vez = %v, %v; quiero false", repuesto, err)
	}
}
