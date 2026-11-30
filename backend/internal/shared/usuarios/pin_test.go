// Formato y hash del PIN del Dueño (RF-26 parte PC-1, RNF-04): de 4 a 8
// números (decisión del Dueño), Argon2id con pepper de la clave de datos y
// formato PHC (plan T-PC1-04, "Formatos"), un solo cálculo a la vez
// (contrato 7, RNF-02). T-PC1-04 (b), pruebas b1 a b9.
package usuarios_test

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

// Valores centinela del plan de pruebas.
const (
	pinCentinela     = "7391"  // formato válido, el PIN "bueno"
	pinOtro          = "73915" // formato válido, el PIN "malo"
	pinFormatoMalo   = "12a4"  // formato inválido
	accionDePrueba   = "ACCION_PRUEBA"
	usoPepper        = "pin/pepper/v1"
	archivoClaveDato = "clave-datos"
)

// liviano son parámetros de Argon2id rápidos para las pruebas (plan).
var liviano = cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1}

// vectoresPIN es testdata/vectores.json.
type vectoresPIN struct {
	ClaveHex  string `json:"clave_hex"`
	PepperHex string `json:"pepper_hex"`
	PIN       string `json:"pin"`
	SalHex    string `json:"sal_hex"`
	Hashes    []struct {
		Nombre     string `json:"nombre"`
		MemoriaKiB uint32 `json:"memoria_kib"`
		Pasadas    uint32 `json:"pasadas"`
		Hilos      uint8  `json:"hilos"`
		PHC        string `json:"phc"`
	} `json:"hashes"`
}

func leerVectores(t *testing.T) vectoresPIN {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "vectores.json"))
	if err != nil {
		t.Fatal(err)
	}
	var v vectoresPIN
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("testdata/vectores.json: %v", err)
	}
	return v
}

func deHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("hex %q: %v", s, err)
	}
	return b
}

// claveFija carga la clave de prueba 00..1f por la API pública de cifrado.
func claveFija(t *testing.T) *cifrado.ClaveDatos {
	t.Helper()
	v := leerVectores(t)
	dir := filepath.Join(t.TempDir(), "secretos")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(dir, archivoClaveDato)
	if err := os.WriteFile(ruta, deHex(t, v.ClaveHex), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ruta, 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := cifrado.CargarClave(dir)
	if err != nil {
		t.Fatalf("CargarClave con la clave de prueba: %v", err)
	}
	return c
}

// hashear hashea o corta la prueba.
func hashear(t *testing.T, h *usuarios.Hasheador, pin string) string {
	t.Helper()
	phc, err := h.Hashear(registro.Secreto(pin))
	if err != nil {
		t.Fatalf("Hashear: %v", err)
	}
	return phc
}

// verificar verifica o corta la prueba si da error.
func verificar(t *testing.T, h *usuarios.Hasheador, pin, phc string) bool {
	t.Helper()
	ok, err := h.Verificar(registro.Secreto(pin), phc)
	if err != nil {
		t.Fatalf("Verificar(%q): %v", phc, err)
	}
	return ok
}

// contarCalculos envuelve el cálculo de h y devuelve cuántas veces se llamó
// y con qué memoria la última vez.
func contarCalculos(h *usuarios.Hasheador) (llamadas *atomic.Int64, ultimaMemoria *atomic.Uint32) {
	llamadas, ultimaMemoria = &atomic.Int64{}, &atomic.Uint32{}
	usuarios.EnvolverCalculo(h, func(sig usuarios.FuncArgon2) usuarios.FuncArgon2 {
		return func(clave, sal []byte, t, m uint32, p uint8, largo uint32) []byte {
			llamadas.Add(1)
			ultimaMemoria.Store(m)
			return sig(clave, sal, t, m, p, largo)
		}
	})
	return llamadas, ultimaMemoria
}

// b1 — Decisión del Dueño: el PIN son solo números ASCII, de 4 a 8.
func TestValidarFormatoPIN_Casos(t *testing.T) {
	casos := []struct {
		nombre string
		pin    string
		ok     bool
	}{
		{"4 dígitos", "1234", true},
		{"8 dígitos", "12345678", true},
		{"ceros", "0000", true},
		{"centinela", pinCentinela, true},
		{"5 dígitos", pinOtro, true},
		{"3 dígitos", "123", false},
		{"9 dígitos", "123456789", false},
		{"vacío", "", false},
		{"con letra", pinFormatoMalo, false},
		{"espacio adelante", " 1234", false},
		{"espacio atrás", "1234 ", false},
		{"fin de línea", "1234\n", false},
		{"retorno de carro", "1234\r", false},
		{"negativo", "-123", false},
		{"con signo +", "+1234", false},
		{"ancho completo", "１２３４", false},
		{"arábigos", "١٢٣٤", false},
		{"con NUL", "12\x0034", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := usuarios.ValidarFormatoPIN(registro.Secreto(c.pin))
			if c.ok && err != nil {
				t.Errorf("ValidarFormatoPIN = %v; quiero nil", err)
			}
			if !c.ok && !errors.Is(err, usuarios.ErrFormatoPIN) {
				t.Errorf("ValidarFormatoPIN = %v; quiero ErrFormatoPIN", err)
			}
		})
	}
}

// b2 — RNF-04, RF-26: con los parámetros por defecto (19456/2/1) el hash es
// un PHC de Argon2id con sal de 16 bytes y hash de 32, y no contiene el PIN.
func TestHasheador_FormatoPHC(t *testing.T) {
	h := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosPIN)
	phc := hashear(t, h, pinCentinela)
	re := regexp.MustCompile(`^\$argon2id\$v=19\$m=19456,t=2,p=1\$[A-Za-z0-9+/]{22}\$[A-Za-z0-9+/]{43}$`)
	if !re.MatchString(phc) {
		t.Errorf("pin_hash = %q; no es el PHC esperado", phc)
	}
	if strings.Contains(phc, pinCentinela) {
		t.Error("el pin_hash contiene el PIN")
	}
	if !verificar(t, h, pinCentinela, phc) {
		t.Error("el hash por defecto no verifica con su propio PIN")
	}
}

// b3 — RF-26: verifica el PIN correcto y rechaza los demás.
func TestHasheador_VerificaCorrectoEIncorrecto(t *testing.T) {
	h := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), liviano)
	casos := []struct {
		nombre    string
		guardado  string
		ingresado string
		quiero    bool
	}{
		{"correcto", pinCentinela, pinCentinela, true},
		{"un dígito más", pinCentinela, pinOtro, false},
		{"un dígito distinto", pinCentinela, "7392", false},
		{"mismos dígitos en otro orden", pinCentinela, "1739", false},
		{"8 dígitos correcto", "12345678", "12345678", true},
		{"8 dígitos, falta uno", "12345678", "1234567", false},
		{"ceros", "0000", "0000", true},
		{"ceros, uno de más", "0000", "00000", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			phc := hashear(t, h, c.guardado)
			if got := verificar(t, h, c.ingresado, phc); got != c.quiero {
				t.Errorf("Verificar = %v; quiero %v", got, c.quiero)
			}
		})
	}
}

// b4 — RNF-04: la sal es aleatoria: el mismo PIN da dos hashes distintos y
// los dos verifican.
func TestHasheador_SalAleatoria(t *testing.T) {
	h := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), liviano)
	a := hashear(t, h, pinCentinela)
	b := hashear(t, h, pinCentinela)
	if a == b {
		t.Fatalf("dos hashes del mismo PIN son iguales: %q", a)
	}
	salDe := func(phc string) string {
		p := strings.Split(phc, "$")
		if len(p) != 6 {
			t.Fatalf("PHC con %d partes: %q", len(p), phc)
		}
		return p[4]
	}
	if salDe(a) == salDe(b) {
		t.Error("los dos hashes usan la misma sal")
	}
	if !verificar(t, h, pinCentinela, a) || !verificar(t, h, pinCentinela, b) {
		t.Error("alguno de los dos hashes no verifica con su PIN")
	}
}

// b5 — Parada 1 punto 3: el pepper sale de la clave de datos. Un hash hecho
// con la clave A no verifica con la clave B, aunque el PIN sea el correcto.
func TestHasheador_PepperDeLaClave(t *testing.T) {
	a := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), liviano)
	b := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), liviano)
	phc := hashear(t, a, pinCentinela)
	if !verificar(t, a, pinCentinela, phc) {
		t.Fatal("no verifica con su propia clave")
	}
	if verificar(t, b, pinCentinela, phc) {
		t.Error("un hash hecho con otra clave de datos verifica: el pepper no sale de la clave")
	}

	// Y el pepper es la subclave "pin/pepper/v1" de la clave fija (golden).
	v := leerVectores(t)
	sub := claveFija(t).Subclave(usoPepper)
	if got := hex.EncodeToString(sub[:]); got != v.PepperHex {
		t.Errorf("Subclave(%q) = %s; quiero %s", usoPepper, got, v.PepperHex)
	}
}

// b6 — Hueco 13: al verificar se usan los parámetros del hash guardado, así
// se pueden subir sin migrar.
func TestHasheador_UsaParametrosDelHash(t *testing.T) {
	clave := cifrado.ClaveAleatoria()
	phcLiviano := hashear(t, usuarios.NuevoHasheador(clave, liviano), pinCentinela)

	h := usuarios.NuevoHasheador(clave, cifrado.ParametrosPIN)
	llamadas, memoria := contarCalculos(h)
	if !verificar(t, h, pinCentinela, phcLiviano) {
		t.Error("un hash liviano no verifica con un hasheador configurado por defecto")
	}
	if llamadas.Load() != 1 || memoria.Load() != liviano.MemoriaKiB {
		t.Errorf("cálculos = %d con m=%d; quiero 1 con m=%d (la del hash guardado)",
			llamadas.Load(), memoria.Load(), liviano.MemoriaKiB)
	}
	if verificar(t, h, pinOtro, phcLiviano) {
		t.Error("verificó un PIN incorrecto")
	}
}

// b7 — Formatos: un pin_hash fuera del formato PHC acordado (o fuera de los
// límites m ≤ 262144, t ≤ 10, p ≤ 4, sal 16 y hash 32) da ErrHashInvalido,
// sin pánico y sin calcular Argon2.
func TestHasheador_HashInvalido(t *testing.T) {
	b64 := base64.RawStdEncoding.EncodeToString
	sal := b64(bytes.Repeat([]byte{1}, 16))
	hash := b64(bytes.Repeat([]byte{2}, 32))
	phc := func(alg, ver, params, s, hs string) string {
		return "$" + alg + "$" + ver + "$" + params + "$" + s + "$" + hs
	}
	const ok = "m=64,t=1,p=1"

	casos := []struct{ nombre, phc string }{
		{"vacío", ""},
		{"argon2i", phc("argon2i", "v=19", ok, sal, hash)},
		{"argon2d", phc("argon2d", "v=19", ok, sal, hash)},
		{"bcrypt", "$2y$10$abcdefghijklmnopqrstuuABCDEFGHIJKLMNOPQRSTUVWXYZ01234"},
		{"v=16", phc("argon2id", "v=16", ok, sal, hash)},
		{"sin versión", "$argon2id$" + ok + "$" + sal + "$" + hash},
		{"m=262145", phc("argon2id", "v=19", "m=262145,t=1,p=1", sal, hash)},
		{"t=11", phc("argon2id", "v=19", "m=64,t=11,p=1", sal, hash)},
		{"p=5", phc("argon2id", "v=19", "m=64,t=1,p=5", sal, hash)},
		{"m=0", phc("argon2id", "v=19", "m=0,t=1,p=1", sal, hash)},
		{"t=0", phc("argon2id", "v=19", "m=64,t=0,p=1", sal, hash)},
		{"p=0", phc("argon2id", "v=19", "m=64,t=1,p=0", sal, hash)},
		{"m negativa", phc("argon2id", "v=19", "m=-64,t=1,p=1", sal, hash)},
		{"m desborda uint32", phc("argon2id", "v=19", "m=4294967360,t=1,p=1", sal, hash)},
		{"m no numérica", phc("argon2id", "v=19", "m=abc,t=1,p=1", sal, hash)},
		{"falta p", phc("argon2id", "v=19", "m=64,t=1", sal, hash)},
		{"parámetro de más", phc("argon2id", "v=19", "m=64,t=1,p=1,x=2", sal, hash)},
		{"sal de 15 bytes", phc("argon2id", "v=19", ok, b64(bytes.Repeat([]byte{1}, 15)), hash)},
		{"sal de 17 bytes", phc("argon2id", "v=19", ok, b64(bytes.Repeat([]byte{1}, 17)), hash)},
		{"hash de 31 bytes", phc("argon2id", "v=19", ok, sal, b64(bytes.Repeat([]byte{2}, 31)))},
		{"hash de 33 bytes", phc("argon2id", "v=19", ok, sal, b64(bytes.Repeat([]byte{2}, 33)))},
		{"sal con relleno", phc("argon2id", "v=19", ok, base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 16)), hash)},
		{"hash con relleno", phc("argon2id", "v=19", ok, sal, base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32)))},
		{"sal con base64 inválida", phc("argon2id", "v=19", ok, "*"+sal[1:], hash)},
		{"hash en base64 URL", phc("argon2id", "v=19", ok, sal, strings.Repeat("_", 43))},
		{"sin hash", "$argon2id$v=19$" + ok + "$" + sal},
		{"campo de más", phc("argon2id", "v=19", ok, sal, hash) + "$extra"},
		{"sin $ inicial", strings.TrimPrefix(phc("argon2id", "v=19", ok, sal, hash), "$")},
		{"texto libre", "no-es-un-hash"},
	}

	h := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), liviano)
	llamadas, _ := contarCalculos(h)
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var ok bool
			var err error
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("entró en pánico: %v", r)
					}
				}()
				ok, err = h.Verificar(registro.Secreto(pinCentinela), c.phc)
			}()
			if ok || !errors.Is(err, usuarios.ErrHashInvalido) {
				t.Errorf("Verificar(%q) = %v, %v; quiero false, ErrHashInvalido", c.phc, ok, err)
			}
			if err != nil && strings.Contains(err.Error(), pinCentinela) {
				t.Error("el error contiene el PIN")
			}
		})
	}
	if n := llamadas.Load(); n != 0 {
		t.Errorf("se calculó Argon2 %d veces con hashes inválidos; quiero 0", n)
	}
}

// b8 — Formatos (compatibilidad): con la clave fija y la sal fija, el PHC es
// exactamente el de testdata; y el PHC de testdata verifica con un
// hasheador normal (sin costuras).
func TestHasheador_Golden(t *testing.T) {
	v := leerVectores(t)
	clave := claveFija(t)
	sal := deHex(t, v.SalHex)
	for _, g := range v.Hashes {
		t.Run(g.Nombre, func(t *testing.T) {
			p := cifrado.ParametrosArgon2{MemoriaKiB: g.MemoriaKiB, Pasadas: g.Pasadas, Hilos: g.Hilos}

			h := usuarios.NuevoHasheador(clave, p)
			usuarios.CambiarAleatorio(h, bytes.NewReader(sal))
			if got := hashear(t, h, v.PIN); got != g.PHC {
				t.Errorf("Hashear con sal fija = %q;\nquiero              %q", got, g.PHC)
			}

			normal := usuarios.NuevoHasheador(clave, cifrado.ParametrosPIN)
			if !verificar(t, normal, v.PIN, g.PHC) {
				t.Error("el PHC de testdata no verifica con la clave de prueba")
			}
			if verificar(t, normal, pinOtro, g.PHC) {
				t.Error("el PHC de testdata verifica con otro PIN")
			}
		})
	}
}

// b9 — Contrato 7, RNF-02: un solo cálculo de Argon2 a la vez. Cada cálculo
// espera un rato a que entre otro; con el semáforo, nunca entra un segundo.
// Todas las verificaciones responden bien. Correr con -race.
func TestHasheador_UnSoloCalculoALaVez(t *testing.T) {
	const n = 6
	clave := cifrado.ClaveAleatoria()
	phc := hashear(t, usuarios.NuevoHasheador(clave, liviano), pinCentinela)

	h := usuarios.NuevoHasheador(clave, liviano)
	var activos, maximo atomic.Int64
	segundo := make(chan struct{})
	var cerrar sync.Once
	usuarios.EnvolverCalculo(h, func(sig usuarios.FuncArgon2) usuarios.FuncArgon2 {
		return func(c, s []byte, tt, m uint32, p uint8, largo uint32) []byte {
			a := activos.Add(1)
			defer activos.Add(-1)
			for {
				mx := maximo.Load()
				if a <= mx || maximo.CompareAndSwap(mx, a) {
					break
				}
			}
			if a >= 2 {
				cerrar.Do(func() { close(segundo) })
			}
			// Plazo acotado (no es una espera para sincronizar): si no hay
			// semáforo, otro cálculo entra en este tiempo y cierra "segundo".
			select {
			case <-segundo:
			case <-time.After(100 * time.Millisecond):
			}
			return sig(c, s, tt, m, p, largo)
		}
	})

	var wg sync.WaitGroup
	resultados := make([]string, n)
	for i := range n {
		pin := pinCentinela
		quiero := true
		if i%2 == 1 {
			pin, quiero = pinOtro, false
		}
		wg.Go(func() {
			ok, err := h.Verificar(registro.Secreto(pin), phc)
			if err != nil || ok != quiero {
				resultados[i] = fmt.Sprintf("Verificar(%d) = %v, %v; quiero %v, nil", i, ok, err, quiero)
			}
		})
	}
	wg.Wait()
	for _, r := range resultados {
		if r != "" {
			t.Error(r)
		}
	}
	if m := maximo.Load(); m != 1 {
		t.Errorf("máximo de cálculos simultáneos = %d; quiero 1", m)
	}
}
