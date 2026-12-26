//go:build e2e

// Subcomando e2e-semilla (solo con -tags e2e; plan T-PC1-08 a, "Archivos" y
// "Riesgos"): fija el PIN del Dueño sin terminal para Playwright, y SOLO si
// POS_DIR_DATOS es una ruta absoluta, limpia (sin ".."), dentro de
// os.TempDir(), fuera de la carpeta de datos de producción y con el último
// segmento pos-e2e… (revisión ronda 1, ítem 9). Fuera de eso se niega sin
// tocar nada. RN-21 RNF-04. Se corre
// en make test-e2e: go test -tags e2e ./cmd/server -run E2ESemilla.
// T-PC1-08 (a).
//
// Contrato que asumen estas pruebas:
//
//	// runE2ESemilla inicializa como dueno-pin (base, clave, Dueño) y fija
//	// el PIN tomado de POS_E2E_PIN. Mismo resultado que dueno-pin (audita
//	// PIN_DUENO_CONFIGURADO en «Caja PC»).
//	func runE2ESemilla(ctx context.Context, getenv func(string) string, stdout, stderr io.Writer) error
package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"pos/backend/internal/shared/registro"
	"strings"
	"testing"
)

func correrSemilla(t *testing.T, env map[string]string) (string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	err := runE2ESemilla(t.Context(), entorno(env), &out, &errOut)
	return out.String() + errOut.String(), err
}

// Seguridad: fuera de la carpeta temporal, relativa o con "..", se niega.
func TestE2ESemilla_SoloEnTemporal(t *testing.T) {
	tmp := os.TempDir()
	dentro := t.TempDir()
	casos := map[string]string{
		"producción":             "/var/lib/pos", // guardarrailes:permitir ruta que la semilla tiene que rechazar sin tocarla
		"raíz":                   "/",
		"relativa":               "datos",
		"relativa con punto":     "./datos",
		"vacía":                  "",
		"sube desde el temporal": filepath.Join(tmp, "..", "pos"),
		"sube con texto crudo":   tmp + "/../var/lib/pos", // guardarrailes:permitir ruta que la semilla tiene que rechazar sin tocarla
		"dentro pero con ..":     dentro + "/x/../",
		"el temporal mismo":      tmp,
		"prefijo parecido":       strings.TrimRight(tmp, "/") + "-falso/pos",
		"home":                   os.Getenv("HOME"),
	}
	for nombre, ruta := range casos {
		t.Run(nombre, func(t *testing.T) {
			antes := existe(ruta)
			env := map[string]string{
				"POS_DIR_DATOS":  ruta,
				"POS_DIR_CONFIG": filepath.Join(dentro, "config"),
				"POS_E2E_PIN":    pinBueno,
			}
			salida, err := correrSemilla(t, env)
			if err == nil {
				t.Fatalf("e2e-semilla con POS_DIR_DATOS=%q = nil; quiero que se niegue", ruta)
			}
			if ruta != "" && existe(ruta) != antes {
				t.Errorf("e2e-semilla creó %q", ruta)
			}
			if ruta != "" && existe(filepath.Join(ruta, "pos.db")) && !antes {
				t.Errorf("e2e-semilla creó pos.db en %q", ruta)
			}
			if registro.PINEnSalida(salida, pinBueno) {
				t.Error("el PIN aparece en la salida")
			}
		})
	}
}

// Seguridad: una carpeta de datos válida (secretos 0700, config) que no
// está bajo os.TempDir(), o que se nombra con "..", se rechaza igual: el
// rechazo es por la ruta, no porque falle otra cosa después.
func TestE2ESemilla_ValidaPeroFueraDelTemporal(t *testing.T) {
	t.Run("fuera de TMPDIR", func(t *testing.T) {
		env, dir := envE2E(t)
		t.Setenv("TMPDIR", t.TempDir()) // ahora dir no está bajo os.TempDir()
		if strings.HasPrefix(dir, filepath.Clean(os.TempDir())+string(filepath.Separator)) {
			t.Fatalf("la preparación falló: %q sigue bajo %q", dir, os.TempDir())
		}
		env["POS_E2E_PIN"] = pinBueno
		if _, err := correrSemilla(t, env); err == nil {
			t.Fatalf("e2e-semilla con %q fuera de TMPDIR = nil; quiero que se niegue", dir)
		}
		if existe(filepath.Join(dir, "pos.db")) {
			t.Error("creó pos.db fuera del temporal")
		}
	})
	t.Run("con .. que vuelve a la misma carpeta", func(t *testing.T) {
		env, dir := envE2E(t)
		env["POS_DIR_DATOS"] = dir + "/../" + filepath.Base(dir)
		env["POS_E2E_PIN"] = pinBueno
		if _, err := correrSemilla(t, env); err == nil {
			t.Fatalf("e2e-semilla con %q = nil; quiero que se niegue por el ..", env["POS_DIR_DATOS"])
		}
		if existe(filepath.Join(dir, "pos.db")) {
			t.Error("creó pos.db a pesar del ..")
		}
	})
	t.Run("enlace simbólico desde el temporal hacia afuera", func(t *testing.T) {
		env, dir := envE2E(t)
		t.Setenv("TMPDIR", t.TempDir())
		enlace := filepath.Join(os.TempDir(), "pos-e2e-enlace")
		if err := os.Symlink(dir, enlace); err != nil {
			t.Fatal(err)
		}
		env["POS_DIR_DATOS"] = enlace
		env["POS_E2E_PIN"] = pinBueno
		if _, err := correrSemilla(t, env); err == nil {
			t.Fatalf("e2e-semilla por un enlace hacia %q = nil; quiero que se niegue", dir)
		}
		if existe(filepath.Join(dir, "pos.db")) {
			t.Error("creó pos.db siguiendo el enlace")
		}
	})
}

// Dentro de la carpeta temporal: fija el PIN (verifica con Argon2 real) y
// audita PIN_DUENO_CONFIGURADO. PIN faltante o con formato malo: error.
func TestE2ESemilla_FijaPINEnTemporal(t *testing.T) {
	env, dir := envE2E(t)
	if !strings.HasPrefix(dir, filepath.Clean(os.TempDir())+string(filepath.Separator)) {
		t.Skipf("t.TempDir() %q no está bajo os.TempDir()", dir)
	}

	for nombre, pin := range map[string]string{"sin PIN": "", "PIN con letras": pinSinFormato, "PIN corto": "12"} {
		t.Run(nombre, func(t *testing.T) {
			e := map[string]string{}
			for k, v := range env {
				e[k] = v
			}
			e["POS_E2E_PIN"] = pin
			if _, err := correrSemilla(t, e); err == nil {
				t.Errorf("e2e-semilla con %s = nil; quiero error", nombre)
			}
		})
	}

	env["POS_E2E_PIN"] = pinBueno
	salida, err := correrSemilla(t, env)
	if err != nil {
		t.Fatalf("e2e-semilla en %s = %v\n%s", dir, err, salida)
	}
	if registro.PINEnSalida(salida, pinBueno) {
		t.Error("el PIN aparece en la salida")
	}
	b := abrirBase(t, dir)
	_, h := unDueno(t, b)
	if !h.Valid || !verificaPIN(t, dir, pinBueno, h.String) {
		t.Fatal("el PIN del Dueño no quedó fijado")
	}
	if n := filasAuditoria(t, b, "PIN_DUENO_CONFIGURADO"); n != 1 {
		t.Errorf("PIN_DUENO_CONFIGURADO = %d; quiero 1", n)
	}
	// M172: las specs entran directo a la caja, sin la guía de primeros pasos.
	var guia int
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM ajuste_sistema WHERE clave = 'primer_uso_terminado'").Scan(&guia); err != nil || guia != 1 {
		t.Errorf("guía terminada = %d, %v; quiero 1", guia, err)
	}
}

// Revisión ronda 1, ítem 9: dentro del temporal pero con un nombre que no
// empieza con pos-e2e, se niega sin crear la base.
func TestE2ESemilla_ExigeNombrePosE2E(t *testing.T) {
	env, dir := envBase(t) // t.TempDir(): último segmento numérico
	if strings.HasPrefix(filepath.Base(dir), prefijoDatosE2E) {
		t.Fatalf("la preparación falló: %q ya empieza con %s", dir, prefijoDatosE2E)
	}
	env["POS_E2E_PIN"] = pinBueno
	if _, err := correrSemilla(t, env); err == nil {
		t.Fatalf("e2e-semilla con %q = nil; quiero que se niegue por el nombre", dir)
	}
	if existe(filepath.Join(dir, "pos.db")) {
		t.Error("creó pos.db con un nombre que no es pos-e2e…")
	}
}

// Revisión ronda 1, ítem 9: con TMPDIR apuntado a la carpeta de datos de
// producción (o adentro), la ruta queda "bajo el temporal" pero se niega.
func TestE2ESemilla_NoBajoProduccion(t *testing.T) {
	prod := filepath.Join(t.TempDir(), "var-lib-pos")
	datos := filepath.Join(prod, "tmp", "pos-e2e-datos")
	if err := os.MkdirAll(datos, 0o700); err != nil {
		t.Fatal(err)
	}
	for nombre, tmpdir := range map[string]string{
		"TMPDIR es producción":        prod,
		"TMPDIR dentro de producción": filepath.Join(prod, "tmp"),
	} {
		t.Run(nombre, func(t *testing.T) {
			t.Setenv("TMPDIR", tmpdir)
			if err := datosE2E(datos, prod); !errors.Is(err, errFueraDelTemporal) {
				t.Errorf("datosE2E(%q) con producción %q = %v; quiero errFueraDelTemporal", datos, prod, err)
			}
		})
	}
	t.Run("control: fuera de producción pasa", func(t *testing.T) {
		t.Setenv("TMPDIR", filepath.Join(prod, "tmp"))
		if err := datosE2E(datos, filepath.Join(t.TempDir(), "otra")); err != nil {
			t.Errorf("datosE2E = %v; quiero nil", err)
		}
	})
}

// envE2E es envBase con la carpeta de datos llamada pos-e2e-datos (como
// frontend/e2e/servidor.sh).
func envE2E(t *testing.T) (map[string]string, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "pos-e2e-datos")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	dirConfig := filepath.Join(dir, "config")
	copiarFeatures(t, dirConfig)
	prepararSecretos(t, dir)
	return map[string]string{
		"POS_DIR_DATOS":   dir,
		"POS_DIR_CONFIG":  dirConfig,
		"POS_DIRECCION":   "127.0.0.1:0",
		"POS_LOG_FORMATO": "json",
	}, dir
}

func existe(ruta string) bool {
	_, err := os.Stat(ruta)
	return err == nil
}
