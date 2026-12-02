// Seguridad del build tag e2e (plan T-PC1-08 a, "Riesgos"): el subcomando
// e2e-semilla fija el PIN del Dueño sin terminal y solo existe en el binario
// de make test-e2e (-tags e2e). Sin el tag (make build) es un comando
// desconocido y el binario no lo menciona. RNF-04 RN-21. T-PC1-08 (a).
package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// compilarSinTag compila ./cmd/server como make build (sin -tags e2e).
func compilarSinTag(t *testing.T) string {
	t.Helper()
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no hay go en el PATH para compilar el binario")
	}
	bin := filepath.Join(t.TempDir(), "pos-server")
	ctx, cancelar := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancelar()
	cmd := exec.CommandContext(ctx, goBin, "build", "-trimpath", "-o", bin, ".")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOFLAGS=")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build sin tags: %v\n%s", err, out)
	}
	return bin
}

func TestE2ESemilla_NoExisteSinTag(t *testing.T) {
	bin := compilarSinTag(t)

	// El binario de producción no tiene el subcomando ni su variable.
	contenido, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"e2e-semilla", "POS_E2E_PIN", "runE2ESemilla"} {
		if bytes.Contains(contenido, []byte(s)) {
			t.Errorf("el binario sin -tags e2e contiene %q", s)
		}
	}

	// Correrlo: comando desconocido, sale con error, sin tocar la carpeta.
	dir := t.TempDir()
	ctx, cancelar := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancelar()
	cmd := exec.CommandContext(ctx, bin, "e2e-semilla")
	cmd.Env = []string{"POS_DIR_DATOS=" + dir, "POS_DIR_CONFIG=" + filepath.Join(dir, "config"), "POS_E2E_PIN=7391"}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err = cmd.Run()
	var salida *exec.ExitError
	if !errors.As(err, &salida) || salida.ExitCode() == 0 {
		t.Fatalf("pos-server e2e-semilla sin tag = %v; quiero salida con error", err)
	}
	if !strings.Contains(stderr.String(), "Uso:") {
		t.Errorf("stderr = %q; quiero la ayuda de uso", stderr.String())
	}
	if l := listar(t, dir); len(l) != 1 || l[0] != "." {
		t.Errorf("e2e-semilla sin tag tocó la carpeta: %v", l)
	}
}
