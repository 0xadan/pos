// RNF-04 (clave de datos aleatoria de 256 bits, 0600, nunca en logs) y
// documento maestro 13 paso 4 (primer arranque genera la clave). T-PC1-04 (a):
// pruebas a1 a a8 del plan, huecos 5, 10 y 11 de 01-analisis.md.
package cifrado_test

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
)

// RNF-04, 13 paso 4 (a1): GenerarClave crea secretos/clave-datos como archivo
// común 0600 de 32 bytes, y CargarClave devuelve la misma clave.
func TestGenerarClave_Crea0600De32Bytes(t *testing.T) {
	for _, umask := range []int{0o022, 0o000} {
		t.Run(fmt.Sprintf("umask %04o", umask), func(t *testing.T) {
			anterior := syscall.Umask(umask)
			t.Cleanup(func() { syscall.Umask(anterior) })

			dir := nuevaCarpetaSecretos(t)
			c, err := cifrado.GenerarClave(dir)
			if err != nil {
				t.Fatalf("GenerarClave: %v", err)
			}
			if c == nil {
				t.Fatal("GenerarClave devolvió nil sin error")
			}
			ruta := filepath.Join(dir, archivoClave)
			info, err := os.Lstat(ruta)
			if err != nil {
				t.Fatalf("no está %s: %v", ruta, err)
			}
			if !info.Mode().IsRegular() {
				t.Errorf("%s no es un archivo común: %v", ruta, info.Mode())
			}
			if p := info.Mode().Perm(); p != 0o600 {
				t.Errorf("%s con permisos %04o; quiero 0600", ruta, p)
			}
			b, err := os.ReadFile(ruta)
			if err != nil {
				t.Fatal(err)
			}
			if len(b) != cifrado.TamClave || cifrado.TamClave != 32 {
				t.Fatalf("la clave tiene %d bytes (TamClave=%d); quiero 32", len(b), cifrado.TamClave)
			}
			if bytes.Equal(b, make([]byte, 32)) {
				t.Error("la clave generada son 32 ceros")
			}

			cargada, err := cifrado.CargarClave(dir)
			if err != nil {
				t.Fatalf("CargarClave después de generar: %v", err)
			}
			if c.Subclave("prueba") != cargada.Subclave("prueba") {
				t.Error("la clave cargada no es la que se generó")
			}
		})
	}

	// Dos instalaciones distintas → dos claves distintas.
	a, errA := cifrado.GenerarClave(nuevaCarpetaSecretos(t))
	b, errB := cifrado.GenerarClave(nuevaCarpetaSecretos(t))
	if errA != nil || errB != nil {
		t.Fatalf("GenerarClave: %v, %v", errA, errB)
	}
	if a.Subclave("prueba") == b.Subclave("prueba") {
		t.Error("dos GenerarClave en carpetas distintas dieron la misma clave")
	}
}

// RNF-04, hueco 5 (a2): GenerarClave nunca pisa una clave existente
// (ni la suya, ni otra cualquiera, ni sigue un enlace colgante).
func TestGenerarClave_NoPisaUnaExistente(t *testing.T) {
	t.Run("segunda llamada", func(t *testing.T) {
		dir := nuevaCarpetaSecretos(t)
		if _, err := cifrado.GenerarClave(dir); err != nil {
			t.Fatalf("primera GenerarClave: %v", err)
		}
		ruta := filepath.Join(dir, archivoClave)
		antes, _ := os.ReadFile(ruta)

		c, err := cifrado.GenerarClave(dir)
		if !errors.Is(err, fs.ErrExist) {
			t.Errorf("segunda GenerarClave = %v; quiero fs.ErrExist", err)
		}
		if c != nil {
			t.Error("segunda GenerarClave devolvió una clave")
		}
		if despues, _ := os.ReadFile(ruta); !bytes.Equal(antes, despues) {
			t.Error("la segunda GenerarClave cambió los bytes de la clave")
		}
	})

	t.Run("archivo previo cualquiera", func(t *testing.T) {
		dir := nuevaCarpetaSecretos(t)
		ruta := filepath.Join(dir, archivoClave)
		previo := []byte("no-es-una-clave-pero-no-se-pisa") // 31 bytes
		escribirArchivo(t, ruta, previo, 0o600)
		if _, err := cifrado.GenerarClave(dir); !errors.Is(err, fs.ErrExist) {
			t.Errorf("GenerarClave = %v; quiero fs.ErrExist", err)
		}
		if b, _ := os.ReadFile(ruta); !bytes.Equal(b, previo) {
			t.Error("GenerarClave pisó un archivo existente")
		}
	})

	t.Run("enlace colgante", func(t *testing.T) {
		dir := nuevaCarpetaSecretos(t)
		destino := filepath.Join(t.TempDir(), "destino")
		if err := os.Symlink(destino, filepath.Join(dir, archivoClave)); err != nil {
			t.Fatal(err)
		}
		if _, err := cifrado.GenerarClave(dir); err == nil {
			t.Error("GenerarClave siguió un enlace colgante; quiero error")
		}
		if _, err := os.Lstat(destino); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("GenerarClave creó el destino del enlace (err=%v)", err)
		}
	})
}

// RNF-04, paso 3 de inicializar (a3): con varias generaciones a la vez gana
// una sola; las demás ven fs.ErrExist y CargarClave da la ganadora.
func TestGenerarClave_Concurrente(t *testing.T) {
	const n = 16
	dir := nuevaCarpetaSecretos(t)
	largada := make(chan struct{})
	var wg sync.WaitGroup
	claves := make([]*cifrado.ClaveDatos, n)
	errs := make([]error, n)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-largada
			claves[i], errs[i] = cifrado.GenerarClave(dir)
		}()
	}
	close(largada)
	wg.Wait()

	var ganadora *cifrado.ClaveDatos
	ganadoras := 0
	for i := range n {
		switch {
		case errs[i] == nil:
			ganadoras++
			ganadora = claves[i]
		case errors.Is(errs[i], fs.ErrExist):
		default:
			t.Errorf("goroutine %d: GenerarClave = %v; quiero nil o fs.ErrExist", i, errs[i])
		}
	}
	if ganadoras != 1 {
		t.Fatalf("ganaron %d generaciones; quiero exactamente 1", ganadoras)
	}
	cargada, err := cifrado.CargarClave(dir)
	if err != nil {
		t.Fatalf("CargarClave: %v", err)
	}
	if cargada.Subclave("prueba") != ganadora.Subclave("prueba") {
		t.Error("la clave en disco no es la de la generación ganadora")
	}
}

// Hueco 11, ADR 0003 (a4): sin carpeta de secretos, GenerarClave falla y no la crea.
func TestGenerarClave_SinCarpetaNoLaCrea(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "secretos")
	c, err := cifrado.GenerarClave(dir)
	if err == nil || c != nil {
		t.Fatalf("GenerarClave sin carpeta = (%v, %v); quiero error", c, err)
	}
	if errors.Is(err, fs.ErrExist) {
		t.Errorf("GenerarClave sin carpeta = %v; no es un \"ya existe\"", err)
	}
	if _, err := os.Lstat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("GenerarClave creó %s (err=%v)", dir, err)
	}
}

// RNF-04, hueco 10, Acepta 1 bordes (a5): CargarClave valida tipo, permisos y tamaño.
func TestCargarClave_Casos(t *testing.T) {
	v := leerVectores(t)
	buena := deHex(t, v.ClaveHex)

	casos := []struct {
		nombre         string
		armar          func(t *testing.T, ruta string)
		quiero         error // nil = tiene que cargar bien
		cualquierError bool  // error distinto de ErrClaveInexistente (no regenerar)
	}{
		{nombre: "0600 de 32 bytes", armar: func(t *testing.T, r string) { escribirArchivo(t, r, buena, 0o600) }},
		{nombre: "0400 de 32 bytes", armar: func(t *testing.T, r string) { escribirArchivo(t, r, buena, 0o400) }},
		{nombre: "inexistente", armar: func(*testing.T, string) {}, quiero: cifrado.ErrClaveInexistente},
		{nombre: "0644", armar: func(t *testing.T, r string) { escribirArchivo(t, r, buena, 0o644) }, quiero: cifrado.ErrPermisos},
		{nombre: "0640", armar: func(t *testing.T, r string) { escribirArchivo(t, r, buena, 0o640) }, quiero: cifrado.ErrPermisos},
		{nombre: "0604", armar: func(t *testing.T, r string) { escribirArchivo(t, r, buena, 0o604) }, quiero: cifrado.ErrPermisos},
		{nombre: "0606", armar: func(t *testing.T, r string) { escribirArchivo(t, r, buena, 0o606) }, quiero: cifrado.ErrPermisos},
		{nombre: "0 bytes", armar: func(t *testing.T, r string) { escribirArchivo(t, r, nil, 0o600) }, quiero: cifrado.ErrClaveInvalida},
		{nombre: "31 bytes", armar: func(t *testing.T, r string) { escribirArchivo(t, r, buena[:31], 0o600) }, quiero: cifrado.ErrClaveInvalida},
		{nombre: "33 bytes", armar: func(t *testing.T, r string) { escribirArchivo(t, r, append(append([]byte{}, buena...), 0x20), 0o600) }, quiero: cifrado.ErrClaveInvalida},
		{nombre: "carpeta", armar: func(t *testing.T, r string) {
			if err := os.Mkdir(r, 0o700); err != nil {
				t.Fatal(err)
			}
		}, quiero: cifrado.ErrClaveInvalida},
		{nombre: "FIFO", armar: func(t *testing.T, r string) {
			if err := syscall.Mkfifo(r, 0o600); err != nil {
				t.Fatal(err)
			}
		}, quiero: cifrado.ErrClaveInvalida},
		{nombre: "enlace a una clave válida", armar: func(t *testing.T, r string) {
			otra := filepath.Join(t.TempDir(), "otra")
			escribirArchivo(t, otra, buena, 0o600)
			if err := os.Symlink(otra, r); err != nil {
				t.Fatal(err)
			}
		}, cualquierError: true},
		{nombre: "enlace colgante", armar: func(t *testing.T, r string) {
			if err := os.Symlink(filepath.Join(t.TempDir(), "nada"), r); err != nil {
				t.Fatal(err)
			}
		}, cualquierError: true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			dir := nuevaCarpetaSecretos(t)
			c.armar(t, filepath.Join(dir, archivoClave))

			type resultado struct {
				clave *cifrado.ClaveDatos
				err   error
			}
			fin := make(chan resultado, 1)
			go func() {
				k, err := cifrado.CargarClave(dir)
				fin <- resultado{k, err}
			}()
			var r resultado
			select {
			case r = <-fin:
			case <-time.After(5 * time.Second):
				t.Fatal("CargarClave se colgó más de 5 s")
			}

			switch {
			case c.cualquierError:
				if r.err == nil {
					t.Fatal("CargarClave siguió el enlace; quiero error")
				}
				if errors.Is(r.err, cifrado.ErrClaveInexistente) {
					t.Errorf("CargarClave = %v; no puede ser ErrClaveInexistente (llevaría a generar otra)", r.err)
				}
			case c.quiero == nil:
				if r.err != nil {
					t.Fatalf("CargarClave = %v; quiero nil", r.err)
				}
				if r.clave == nil {
					t.Fatal("CargarClave devolvió nil sin error")
				}
				if got, want := r.clave.Subclave("secretos/aes-256-gcm/v1"), deHex(t, v.Subclaves["secretos/aes-256-gcm/v1"]); !bytes.Equal(got[:], want) {
					t.Error("la clave cargada no es la del archivo")
				}
			default:
				if !errors.Is(r.err, c.quiero) {
					t.Errorf("CargarClave = %v; quiero %v", r.err, c.quiero)
				}
				if r.clave != nil {
					t.Error("CargarClave devolvió una clave junto con el error")
				}
			}
		})
	}
}

// Hueco 10, P1 (a6): una clave de otro dueño (uid) se rechaza con ErrPermisos.
// No corre en paralelo: reemplaza la costura del uid del proceso.
func TestCargarClave_DuenoAjeno(t *testing.T) {
	v := leerVectores(t)
	dir := nuevaCarpetaSecretos(t)
	escribirArchivo(t, filepath.Join(dir, archivoClave), deHex(t, v.ClaveHex), 0o600)

	if _, err := cifrado.CargarClave(dir); err != nil {
		t.Fatalf("control con el uid real: CargarClave = %v; quiero nil", err)
	}

	cifrado.FijarUIDProceso(t, os.Geteuid()+1)
	c, err := cifrado.CargarClave(dir)
	if !errors.Is(err, cifrado.ErrPermisos) {
		t.Errorf("CargarClave con dueño ajeno = %v; quiero ErrPermisos", err)
	}
	if c != nil {
		t.Error("CargarClave devolvió una clave de otro dueño")
	}
	if err := cifrado.VerificarCarpetaPrivada(dir, 0o077); !errors.Is(err, cifrado.ErrPermisos) {
		t.Errorf("VerificarCarpetaPrivada con dueño ajeno = %v; quiero ErrPermisos", err)
	}
	f, err := os.Open(filepath.Join(dir, archivoClave))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := cifrado.VerificarArchivoPrivado(f); !errors.Is(err, cifrado.ErrPermisos) {
		t.Errorf("VerificarArchivoPrivado con dueño ajeno = %v; quiero ErrPermisos", err)
	}
}

// RNF-04, Acepta 3 (a7): la clave nunca se muestra, con ningún verbo de fmt,
// ni por slog (texto y JSON, sin el filtro de registro) ni por JSON.
func TestClaveDatos_NoSeFiltra(t *testing.T) {
	v := leerVectores(t)
	c := claveFija(t)
	crudos := deHex(t, v.ClaveHex)

	prohibidos := []string{
		string(crudos),
		hex.EncodeToString(crudos),
		strings.ToUpper(hex.EncodeToString(crudos)),
		base64.StdEncoding.EncodeToString(crudos),
		base64.RawStdEncoding.EncodeToString(crudos),
		base64.URLEncoding.EncodeToString(crudos),
		base64.RawURLEncoding.EncodeToString(crudos),
		fmt.Sprint(crudos),             // [0 1 2 3 …]
		"1 2 3 4 5 6 7",                // fragmento de la forma decimal
		"0x0, 0x1, 0x2",                // forma %#v de un arreglo
		hex.EncodeToString(crudos[:8]), // fragmento hex
	}
	for _, s := range v.Subclaves {
		prohibidos = append(prohibidos, s)
	}

	revisar := func(t *testing.T, que, salida string) {
		t.Helper()
		if !strings.Contains(salida, registro.Redactado) {
			t.Errorf("%s = %q; quiero %s", que, salida, registro.Redactado)
		}
		for _, p := range prohibidos {
			if strings.Contains(salida, p) {
				t.Errorf("%s filtra la clave (%q):\n%s", que, p, salida)
			}
		}
	}

	type envoltorio struct {
		C  *cifrado.ClaveDatos
		CV cifrado.ClaveDatos
	}
	valores := map[string]any{"puntero": c, "valor": *c, "en struct": envoltorio{C: c, CV: *c}}
	for nombre, x := range valores {
		t.Run(nombre, func(t *testing.T) {
			for _, verbo := range []string{"%v", "%+v", "%#v", "%s", "%x", "%X", "%q", "%d"} {
				revisar(t, "fmt "+verbo, fmt.Sprintf(verbo, x))
			}
			revisar(t, "fmt.Sprint", fmt.Sprint(x))
			revisar(t, "fmt.Sprintln", fmt.Sprintln(x))

			b, err := json.Marshal(x)
			if err != nil {
				t.Fatalf("json.Marshal: %v", err)
			}
			revisar(t, "json.Marshal", string(b))

			for _, formato := range []string{"texto", "json"} {
				var buf bytes.Buffer
				op := &slog.HandlerOptions{Level: slog.LevelDebug}
				var lg *slog.Logger
				if formato == "json" {
					lg = slog.New(slog.NewJSONHandler(&buf, op))
				} else {
					lg = slog.New(slog.NewTextHandler(&buf, op))
				}
				// "dato" no es una clave sensible: la redacción es del tipo.
				lg.Debug("prueba", "dato", x)
				lg.Debug("prueba", slog.Any("dato", x))
				revisar(t, "slog "+formato, buf.String())
			}
		})
	}
}

// RNF-04, separación de usos (a8): subclaves HKDF deterministas, distintas por
// uso, distintas de la clave cruda y fijas para la clave de prueba.
func TestSubclave_SeparaUsos(t *testing.T) {
	v := leerVectores(t)
	c := claveFija(t)
	crudos := deHex(t, v.ClaveHex)

	for uso, esperada := range v.Subclaves {
		got := c.Subclave(uso)
		if !bytes.Equal(got[:], deHex(t, esperada)) {
			t.Errorf("Subclave(%q) = %x; quiero %s (golden)", uso, got, esperada)
		}
		if again := c.Subclave(uso); again != got {
			t.Errorf("Subclave(%q) no es determinista", uso)
		}
		if bytes.Equal(got[:], crudos) {
			t.Errorf("Subclave(%q) es la clave cruda", uso)
		}
	}

	usos := []string{"secretos/aes-256-gcm/v1", "pin/pepper/v1", "secretos/aes-256-gcm/v2", "pin/pepper/v2", "a", "b"}
	vistas := map[[32]byte]string{}
	for _, u := range usos {
		s := c.Subclave(u)
		if otro, ok := vistas[s]; ok {
			t.Errorf("Subclave(%q) = Subclave(%q)", u, otro)
		}
		vistas[s] = u
	}

	a, b := cifrado.ClaveAleatoria(), cifrado.ClaveAleatoria()
	if a == nil || b == nil {
		t.Fatal("ClaveAleatoria devolvió nil")
	}
	if a.Subclave("x") == b.Subclave("x") {
		t.Error("dos ClaveAleatoria dan la misma subclave")
	}
	if a.Subclave("x") == ([32]byte{}) {
		t.Error("Subclave de una ClaveAleatoria son 32 ceros")
	}
}
