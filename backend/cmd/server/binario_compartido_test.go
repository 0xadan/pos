// T-PC6-11: el binario real (sin tags, como make build) se compila una sola vez por corrida y lo comparten las
// pruebas de subproceso (fallas_proceso_test.go) y la de seguridad del tag e2e (semilla_test.go). TestMain lo borra.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

var (
	binOnce  sync.Once
	binRuta  string
	binDir   string
	binErr   error
	errSinGo = errors.New("no hay go en el PATH para compilar el binario")
)

// binarioCompartido devuelve la ruta del binario compilado sin -tags e2e. La carpeta sale de os.TempDir() ($TMPDIR),
// no de t.TempDir(): la comparten varias pruebas.
func binarioCompartido(t *testing.T) string {
	t.Helper()
	binOnce.Do(func() {
		goBin, err := exec.LookPath("go")
		if err != nil {
			binErr = errSinGo
			return
		}
		binDir, err = os.MkdirTemp("", "pos-bin-")
		if err != nil {
			binErr = err
			return
		}
		binRuta = filepath.Join(binDir, "pos-server")
		ctx, cancelar := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancelar()
		cmd := exec.CommandContext(ctx, goBin, "build", "-trimpath", "-o", binRuta, ".")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOFLAGS=")
		if out, err := cmd.CombinedOutput(); err != nil {
			binErr = fmt.Errorf("go build sin tags: %w\n%s", err, out)
		}
	})
	if errors.Is(binErr, errSinGo) {
		t.Skip(binErr.Error())
	}
	if binErr != nil {
		t.Fatal(binErr)
	}
	return binRuta
}

// limpiarBinarioCompartido lo llama TestMain después de m.Run.
func limpiarBinarioCompartido() {
	if binDir != "" {
		_ = os.RemoveAll(binDir)
	}
}
