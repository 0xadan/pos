// RNF-04 (la frase del Dueño deriva con Argon2id la clave de los backups;
// deja lista la función para T-PC1-25 y CP-44), RNF-02 y hueco 13 (parámetros).
// T-PC1-04 (a): pruebas a22 a a25 del plan, con el vector de referencia de P5.
package cifrado_test

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	"golang.org/x/crypto/argon2"

	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
)

// liviano son parámetros chicos para que las pruebas sean rápidas.
var liviano = cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1}

// salFija son 16 bytes reconocibles.
var salFija = []byte("sal-fija-16bytes")

func derivar(t *testing.T, frase string, sal []byte, p cifrado.ParametrosArgon2) [32]byte {
	t.Helper()
	k, err := cifrado.DerivarClaveFrase(registro.Secreto(frase), sal, p)
	if err != nil {
		t.Fatalf("DerivarClaveFrase: %v", err)
	}
	return k
}

// Hueco 13, RNF-02 (a22): parámetros por defecto del plan.
func TestParametrosArgon2_PorDefecto(t *testing.T) {
	if quiero := (cifrado.ParametrosArgon2{MemoriaKiB: 19456, Pasadas: 2, Hilos: 1}); cifrado.ParametrosPIN != quiero {
		t.Errorf("ParametrosPIN = %+v; quiero %+v (19 MiB, t=2, p=1)", cifrado.ParametrosPIN, quiero)
	}
	if quiero := (cifrado.ParametrosArgon2{MemoriaKiB: 65536, Pasadas: 3, Hilos: 1}); cifrado.ParametrosFrase != quiero {
		t.Errorf("ParametrosFrase = %+v; quiero %+v (64 MiB, t=3, p=1)", cifrado.ParametrosFrase, quiero)
	}
}

// RNF-04, CP-44 (a23): vectores fijos de testdata (liviano y por defecto de la
// frase) y, por P5, el vector de referencia de phc-winner-argon2 (Argon2id sin
// secret ni ad) más la comprobación de que DerivarClaveFrase es Argon2id puro.
func TestDerivarClaveFrase_Golden(t *testing.T) {
	v := leerVectores(t)

	t.Run("vector de referencia", func(t *testing.T) {
		r := v.Referencia
		// El hash del PHC de referencia es el mismo que hash_hex (testdata coherente).
		partes := strings.Split(r.PHC, "$")
		desdePHC, err := base64.RawStdEncoding.DecodeString(partes[len(partes)-1])
		if err != nil || hex.EncodeToString(desdePHC) != r.HashHex {
			t.Fatalf("testdata incoherente: PHC %q no corresponde a %s (%v)", r.PHC, r.HashHex, err)
		}
		got := argon2.IDKey([]byte(r.Password), []byte(r.Sal), r.Pasadas, r.MemoriaKiB, r.Hilos, 32)
		if hex.EncodeToString(got) != r.HashHex {
			t.Errorf("argon2.IDKey(referencia) = %x; quiero %s: la versión fijada de x/crypto no cumple la referencia", got, r.HashHex)
		}
	})

	t.Run("DerivarClaveFrase es Argon2id sin transformaciones", func(t *testing.T) {
		for _, frase := range []string{fraseCentinela, "password", "una frase larga con espacios y ñ"} {
			p := cifrado.ParametrosArgon2{MemoriaKiB: 256, Pasadas: 2, Hilos: 2}
			got := derivar(t, frase, salFija, p)
			quiero := argon2.IDKey([]byte(frase), salFija, p.Pasadas, p.MemoriaKiB, p.Hilos, 32)
			if !bytes.Equal(got[:], quiero) {
				t.Errorf("DerivarClaveFrase(%q) = %x; quiero argon2.IDKey = %x", frase, got, quiero)
			}
		}
	})

	for _, c := range v.Argon2 {
		t.Run("golden "+c.Nombre, func(t *testing.T) {
			p := cifrado.ParametrosArgon2{MemoriaKiB: c.MemoriaKiB, Pasadas: c.Pasadas, Hilos: c.Hilos}
			got := derivar(t, c.Frase, deHex(t, c.SalHex), p)
			if hex.EncodeToString(got[:]) != c.ClaveHex {
				t.Errorf("DerivarClaveFrase = %x; quiero %s (golden)", got, c.ClaveHex)
			}
		})
	}

	t.Run("golden con ParametrosFrase", func(t *testing.T) {
		var quiero string
		for _, c := range v.Argon2 {
			if c.MemoriaKiB == 65536 && c.Pasadas == 3 && c.Hilos == 1 {
				quiero = c.ClaveHex
			}
		}
		if quiero == "" {
			t.Fatal("testdata sin el vector con los parámetros por defecto de la frase")
		}
		got := derivar(t, fraseCentinela, salFija, cifrado.ParametrosFrase)
		if hex.EncodeToString(got[:]) != quiero {
			t.Errorf("DerivarClaveFrase con ParametrosFrase = %x; quiero %s", got, quiero)
		}
	})
}

// RNF-04 (a24): misma entrada → misma clave; cualquier cambio → otra.
func TestDerivarClaveFrase_Varia(t *testing.T) {
	base := derivar(t, fraseCentinela, salFija, liviano)
	if again := derivar(t, fraseCentinela, salFija, liviano); again != base {
		t.Error("misma entrada dio claves distintas")
	}
	otraSal := []byte("sal-fija-16bytez")
	casos := map[string][32]byte{
		"sal distinta":    derivar(t, fraseCentinela, otraSal, liviano),
		"frase distinta":  derivar(t, fraseCentinela+"!", salFija, liviano),
		"frase sin tilde": derivar(t, "frase-centinela-ñandu", salFija, liviano),
		"más pasadas":     derivar(t, fraseCentinela, salFija, cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 2, Hilos: 1}),
		"más memoria":     derivar(t, fraseCentinela, salFija, cifrado.ParametrosArgon2{MemoriaKiB: 128, Pasadas: 1, Hilos: 1}),
	}
	for nombre, k := range casos {
		if k == base {
			t.Errorf("%s dio la misma clave", nombre)
		}
	}
	if base == ([32]byte{}) {
		t.Error("la clave derivada son 32 ceros")
	}
}

// RNF-04 (a25): frase vacía o sal de menos de 16 bytes → error, sin la frase
// en el mensaje. Parámetros en cero → error, sin pánico (x/crypto entra en
// pánico con t < 1 o p < 1).
func TestDerivarClaveFrase_Validaciones(t *testing.T) {
	casos := []struct {
		nombre string
		frase  string
		sal    []byte
		p      cifrado.ParametrosArgon2
		ok     bool
	}{
		{"frase vacía", "", salFija, liviano, false},
		{"sal nil", fraseCentinela, nil, liviano, false},
		{"sal de 15 bytes", fraseCentinela, salFija[:15], liviano, false},
		{"sal de 16 bytes", fraseCentinela, salFija, liviano, true},
		{"sal de 32 bytes", fraseCentinela, append(append([]byte{}, salFija...), salFija...), liviano, true},
		{"cero pasadas", fraseCentinela, salFija, cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 0, Hilos: 1}, false},
		{"cero hilos", fraseCentinela, salFija, cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 0}, false},
		// Revisión (a), hallazgo 3: topes m ≤ 262144 KiB, t ≤ 10, p ≤ 4 (los mismos del PHC).
		{"memoria en el tope", fraseCentinela, salFija, cifrado.ParametrosArgon2{MemoriaKiB: 262144, Pasadas: 1, Hilos: 1}, true},
		{"memoria sobre el tope", fraseCentinela, salFija, cifrado.ParametrosArgon2{MemoriaKiB: 262145, Pasadas: 1, Hilos: 1}, false},
		{"pasadas en el tope", fraseCentinela, salFija, cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 10, Hilos: 1}, true},
		{"pasadas sobre el tope", fraseCentinela, salFija, cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 11, Hilos: 1}, false},
		{"hilos en el tope", fraseCentinela, salFija, cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 4}, true},
		{"hilos sobre el tope", fraseCentinela, salFija, cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 5}, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			sinPanico(t, func() {
				k, err := cifrado.DerivarClaveFrase(registro.Secreto(c.frase), c.sal, c.p)
				if c.ok {
					if err != nil {
						t.Errorf("DerivarClaveFrase = %v; quiero nil", err)
					}
					return
				}
				if err == nil {
					t.Fatal("DerivarClaveFrase = nil; quiero error")
				}
				if k != ([32]byte{}) {
					t.Error("devolvió una clave junto con el error")
				}
				if c.frase != "" && strings.Contains(err.Error(), c.frase) {
					t.Errorf("el error contiene la frase: %q", err.Error())
				}
			})
		})
	}
}
