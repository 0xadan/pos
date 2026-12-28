// RF-26, auditoría 2026-12-25 (M173): el motivo de «no arranca» queda en un archivo propio que la caja puede leer sin
// acceso al registro del sistema.
package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestNoArrancaDejaElMotivo(t *testing.T) {
	env, dir := envBase(t)
	env["RUNTIME_DIRECTORY"] = t.TempDir()
	archivo := filepath.Join(env["RUNTIME_DIRECTORY"], "no-arranca")
	leer := func() string {
		t.Helper()
		b, err := os.ReadFile(archivo)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	// Motivo en el mensaje; el detalle técnico queda solo en el registro.
	comercio := filepath.Join(env["POS_DIR_CONFIG"], "comercio.json")
	if err := os.WriteFile(comercio, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	esperarError(t, env)
	if g := leer(); g != "Comercio.json inválido\n" {
		t.Errorf("motivo = %q", g)
	}
	if info, err := os.Stat(archivo); err != nil || info.Mode().Perm() != 0o644 {
		t.Errorf("la caja no puede leerlo: %v %v", info, err)
	}

	// Motivo en su campo: reemplaza al anterior.
	if err := os.Remove(comercio); err != nil {
		t.Fatal(err)
	}
	secretos := filepath.Join(dir, "secretos")
	if err := os.Chmod(secretos, 0o755); err != nil {
		t.Fatal(err)
	}
	esperarError(t, env)
	if g := leer(); g != msjSecretosInseguro+"\n" {
		t.Errorf("motivo = %q", g)
	}

	// Cuando arranca, el motivo viejo se borra.
	if err := os.Chmod(secretos, 0o700); err != nil {
		t.Fatal(err)
	}
	apagar(t, arrancar(t, env))
	if _, err := os.Stat(archivo); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("arrancó y quedó el motivo viejo: %v", err)
	}
}
