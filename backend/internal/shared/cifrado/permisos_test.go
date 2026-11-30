// RNF-04 (clave 0600 en carpeta 0700) y hueco 10 de 01-analisis.md / ADR 0005
// (verificar dueño y permisos de la carpeta de datos y de secretos).
// T-PC1-04 (a): pruebas a9 y a10 del plan.
package cifrado_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"pos/backend/internal/shared/cifrado"
)

// carpetaCon crea una carpeta con exactamente perm.
func carpetaCon(t *testing.T, perm os.FileMode) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "c")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, perm); err != nil {
		t.Fatal(err)
	}
	return dir
}

// Hueco 10, ADR 0005 (a9): secretos sin bits de grupo ni otros (0o077);
// datos sin escritura de grupo ni otros (0o022); ni enlaces, ni archivos.
func TestVerificarCarpetaPrivada_Casos(t *testing.T) {
	casos := []struct {
		nombre   string
		armar    func(t *testing.T) string
		sinBits  fs.FileMode
		quiero   error // nil = ok
		noExiste bool
		otro     bool // cualquier error
	}{
		{nombre: "secretos 0700", armar: func(t *testing.T) string { return carpetaCon(t, 0o700) }, sinBits: 0o077},
		{nombre: "secretos 0750", armar: func(t *testing.T) string { return carpetaCon(t, 0o750) }, sinBits: 0o077, quiero: cifrado.ErrPermisos},
		{nombre: "secretos 0705", armar: func(t *testing.T) string { return carpetaCon(t, 0o705) }, sinBits: 0o077, quiero: cifrado.ErrPermisos},
		{nombre: "secretos 0710", armar: func(t *testing.T) string { return carpetaCon(t, 0o710) }, sinBits: 0o077, quiero: cifrado.ErrPermisos},
		{nombre: "datos 0755", armar: func(t *testing.T) string { return carpetaCon(t, 0o755) }, sinBits: 0o022},
		{nombre: "datos 0700", armar: func(t *testing.T) string { return carpetaCon(t, 0o700) }, sinBits: 0o022},
		{nombre: "datos 0775", armar: func(t *testing.T) string { return carpetaCon(t, 0o775) }, sinBits: 0o022, quiero: cifrado.ErrPermisos},
		{nombre: "datos 0757", armar: func(t *testing.T) string { return carpetaCon(t, 0o757) }, sinBits: 0o022, quiero: cifrado.ErrPermisos},
		{nombre: "datos 0777", armar: func(t *testing.T) string { return carpetaCon(t, 0o777) }, sinBits: 0o022, quiero: cifrado.ErrPermisos},
		{nombre: "enlace a una carpeta 0700", armar: func(t *testing.T) string {
			destino := carpetaCon(t, 0o700)
			enlace := filepath.Join(t.TempDir(), "enlace")
			if err := os.Symlink(destino, enlace); err != nil {
				t.Fatal(err)
			}
			return enlace
		}, sinBits: 0o077, otro: true},
		{nombre: "archivo común 0600", armar: func(t *testing.T) string {
			r := filepath.Join(t.TempDir(), "archivo")
			escribirArchivo(t, r, []byte("x"), 0o600)
			return r
		}, sinBits: 0o077, otro: true},
		{nombre: "inexistente", armar: func(t *testing.T) string {
			return filepath.Join(t.TempDir(), "no-existe")
		}, sinBits: 0o077, noExiste: true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			ruta := c.armar(t)
			err := cifrado.VerificarCarpetaPrivada(ruta, c.sinBits)
			switch {
			case c.noExiste:
				if !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("VerificarCarpetaPrivada = %v; quiero fs.ErrNotExist (para avisar \"Falta la carpeta…\")", err)
				}
			case c.otro:
				if err == nil {
					t.Error("VerificarCarpetaPrivada = nil; quiero error")
				}
			case c.quiero == nil:
				if err != nil {
					t.Errorf("VerificarCarpetaPrivada = %v; quiero nil", err)
				}
			default:
				if !errors.Is(err, c.quiero) {
					t.Errorf("VerificarCarpetaPrivada = %v; quiero %v", err, c.quiero)
				}
			}
			if _, errL := os.Lstat(ruta); c.noExiste && !errors.Is(errL, fs.ErrNotExist) {
				t.Errorf("VerificarCarpetaPrivada creó %s", ruta)
			}
		})
	}
}

// Hueco 10 (a10): VerificarArchivoPrivado sobre un archivo ya abierto (fstat):
// común y sin bits de grupo ni otros.
func TestVerificarArchivoPrivado_Casos(t *testing.T) {
	abrirCon := func(t *testing.T, perm os.FileMode) *os.File {
		t.Helper()
		r := filepath.Join(t.TempDir(), "a")
		escribirArchivo(t, r, []byte("x"), perm)
		f, err := os.Open(r)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	casos := []struct {
		nombre string
		abrir  func(t *testing.T) *os.File
		quiero error // nil = ok
		otro   bool
	}{
		{nombre: "0600", abrir: func(t *testing.T) *os.File { return abrirCon(t, 0o600) }},
		{nombre: "0400", abrir: func(t *testing.T) *os.File { return abrirCon(t, 0o400) }},
		{nombre: "0640", abrir: func(t *testing.T) *os.File { return abrirCon(t, 0o640) }, quiero: cifrado.ErrPermisos},
		{nombre: "0644", abrir: func(t *testing.T) *os.File { return abrirCon(t, 0o644) }, quiero: cifrado.ErrPermisos},
		{nombre: "0602", abrir: func(t *testing.T) *os.File { return abrirCon(t, 0o602) }, quiero: cifrado.ErrPermisos},
		{nombre: "carpeta", abrir: func(t *testing.T) *os.File {
			f, err := os.Open(carpetaCon(t, 0o700))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { f.Close() })
			return f
		}, otro: true},
		{nombre: "FIFO", abrir: func(t *testing.T) *os.File {
			r := filepath.Join(t.TempDir(), "fifo")
			if err := syscall.Mkfifo(r, 0o600); err != nil {
				t.Fatal(err)
			}
			// O_RDWR no se bloquea con una FIFO en Linux.
			f, err := os.OpenFile(r, os.O_RDWR, 0)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { f.Close() })
			return f
		}, otro: true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := cifrado.VerificarArchivoPrivado(c.abrir(t))
			switch {
			case c.otro:
				if err == nil {
					t.Error("VerificarArchivoPrivado = nil; quiero error")
				}
			case c.quiero == nil:
				if err != nil {
					t.Errorf("VerificarArchivoPrivado = %v; quiero nil", err)
				}
			default:
				if !errors.Is(err, c.quiero) {
					t.Errorf("VerificarArchivoPrivado = %v; quiero %v", err, c.quiero)
				}
			}
		})
	}
}
