// RNF-04: ayudas comunes de las pruebas de cifrado (T-PC1-04 parte a).
// Todo en t.TempDir(); la carpeta secretos/ la crea la prueba con 0700
// porque el programa no crea carpetas (ADR 0003, hueco 11).
package cifrado_test

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"pos/backend/internal/shared/cifrado"
)

// archivoClave es el nombre del archivo de la clave dentro de secretos/.
const archivoClave = "clave-datos"

// Valores centinela del plan de pruebas (reconocibles en logs y errores).
const (
	planoCentinela = "secreto-centinela-llm"
	fraseCentinela = "frase-centinela-ñandú"
	propositoLLM   = "llm.clave_api"
)

// vectores es testdata/vectores.json.
type vectores struct {
	ClaveHex  string            `json:"clave_hex"`
	Subclaves map[string]string `json:"subclaves"`
	Cifrados  []struct {
		Proposito string `json:"proposito"`
		Plano     string `json:"plano"`
		Texto     string `json:"texto"`
	} `json:"cifrados"`
	Argon2 []struct {
		Nombre     string `json:"nombre"`
		Frase      string `json:"frase"`
		SalHex     string `json:"sal_hex"`
		MemoriaKiB uint32 `json:"memoria_kib"`
		Pasadas    uint32 `json:"pasadas"`
		Hilos      uint8  `json:"hilos"`
		ClaveHex   string `json:"clave_hex"`
	} `json:"argon2"`
	Referencia struct {
		Password   string `json:"password"`
		Sal        string `json:"sal"`
		MemoriaKiB uint32 `json:"memoria_kib"`
		Pasadas    uint32 `json:"pasadas"`
		Hilos      uint8  `json:"hilos"`
		HashHex    string `json:"hash_hex"`
		PHC        string `json:"phc"`
	} `json:"argon2_referencia"`
}

func leerVectores(t *testing.T) vectores {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "vectores.json"))
	if err != nil {
		t.Fatal(err)
	}
	var v vectores
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("testdata/vectores.json: %v", err)
	}
	return v
}

// deHex decodifica hex o corta la prueba.
func deHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("hex %q: %v", s, err)
	}
	return b
}

// nuevaCarpetaSecretos crea <tmp>/secretos con 0700 y la devuelve.
func nuevaCarpetaSecretos(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "secretos")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o700); err != nil { // sin depender del umask
		t.Fatal(err)
	}
	return dir
}

// escribirArchivo escribe b en ruta y le pone exactamente perm.
func escribirArchivo(t *testing.T, ruta string, b []byte, perm os.FileMode) {
	t.Helper()
	if err := os.WriteFile(ruta, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ruta, perm); err != nil {
		t.Fatal(err)
	}
}

// claveFija carga la clave de prueba 00..1f de los vectores (por la API pública).
func claveFija(t *testing.T) *cifrado.ClaveDatos {
	t.Helper()
	v := leerVectores(t)
	dir := nuevaCarpetaSecretos(t)
	escribirArchivo(t, filepath.Join(dir, archivoClave), deHex(t, v.ClaveHex), 0o600)
	c, err := cifrado.CargarClave(dir)
	if err != nil {
		t.Fatalf("CargarClave con la clave de prueba: %v", err)
	}
	if c == nil {
		t.Fatal("CargarClave devolvió nil sin error")
	}
	return c
}

// nuevoCifrador arma un Cifrador o corta la prueba.
func nuevoCifrador(t *testing.T, c *cifrado.ClaveDatos) *cifrado.Cifrador {
	t.Helper()
	x, err := cifrado.NuevoCifrador(c)
	if err != nil {
		t.Fatalf("NuevoCifrador: %v", err)
	}
	if x == nil {
		t.Fatal("NuevoCifrador devolvió nil sin error")
	}
	return x
}

// cifrar cifra o corta la prueba.
func cifrar(t *testing.T, x *cifrado.Cifrador, plano []byte, proposito string) string {
	t.Helper()
	s, err := x.Cifrar(plano, proposito)
	if err != nil {
		t.Fatalf("Cifrar(%d bytes, %q): %v", len(plano), proposito, err)
	}
	return s
}

// sinPanico corre f y convierte un pánico en falla de la prueba.
func sinPanico(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("entró en pánico: %v", r)
		}
	}()
	f()
}
