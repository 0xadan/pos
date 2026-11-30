// RNF-04 (secretos cifrados con AES-256-GCM), hueco 12 (AAD por propósito) y
// plan T-PC1-04 "Formatos": "v1:" + base64url(nonce[12] ‖ cifrado ‖ tag[16]),
// propósito ASCII imprimible de 1 a 128 bytes, texto plano hasta 1 MiB.
// T-PC1-04 (a): pruebas a11 a a20 del plan (bordes del Acepta 1 y Acepta 3).
package cifrado_test

import (
	"bytes"
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/shared/cifrado"
)

const unMiB = 1 << 20

// RNF-04 (a11): ida y vuelta.
func TestCifrador_IdaYVuelta(t *testing.T) {
	x := nuevoCifrador(t, cifrado.ClaveAleatoria())
	mib := bytes.Repeat([]byte("abcdefgh"), unMiB/8)
	casos := []struct {
		nombre string
		plano  []byte
	}{
		{"vacío", nil},
		{"vacío no nil", []byte{}},
		{"1 byte", []byte("x")},
		{"centinela", []byte(planoCentinela)},
		{"UTF-8 con ñ y acentos", []byte("Ñandú, pingüino, acción: áéíóú ÁÉÍÓÚ")},
		{"binario con \\x00", []byte{0x00, 0xff, 0x00, 0x01, 0x80, 0x00}},
		{"exactamente 1 MiB", mib},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			texto := cifrar(t, x, c.plano, propositoLLM)
			got, err := x.Descifrar(texto, propositoLLM)
			if err != nil {
				t.Fatalf("Descifrar: %v", err)
			}
			if !bytes.Equal(got, c.plano) {
				t.Errorf("Descifrar devolvió %d bytes distintos de los %d cifrados", len(got), len(c.plano))
			}
		})
	}
}

// Formatos (a12): prefijo "v1:", base64url sin relleno, largo 12 + n + 16.
func TestCifrador_FormatoV1(t *testing.T) {
	x := nuevoCifrador(t, cifrado.ClaveAleatoria())
	for _, n := range []int{0, 1, 21, 1000} {
		texto := cifrar(t, x, bytes.Repeat([]byte("a"), n), propositoLLM)
		cuerpo, ok := strings.CutPrefix(texto, "v1:")
		if !ok {
			t.Fatalf("n=%d: %q no empieza con v1:", n, texto)
		}
		if strings.ContainsAny(cuerpo, "=+/ \n") {
			t.Errorf("n=%d: el cuerpo no es base64 URL sin relleno: %q", n, cuerpo)
		}
		crudo, err := base64.RawURLEncoding.DecodeString(cuerpo)
		if err != nil {
			t.Fatalf("n=%d: base64 inválido: %v", n, err)
		}
		if len(crudo) != 12+n+16 {
			t.Errorf("n=%d: %d bytes decodificados; quiero 12 + %d + 16 = %d", n, len(crudo), n, 12+n+16)
		}
	}
}

// RNF-04 (a13): nonce nuevo en cada Cifrar.
func TestCifrador_NonceNuevoCadaVez(t *testing.T) {
	x := nuevoCifrador(t, cifrado.ClaveAleatoria())
	textos := map[string]bool{}
	nonces := map[string]bool{}
	for range 100 {
		texto := cifrar(t, x, []byte(planoCentinela), propositoLLM)
		textos[texto] = true
		crudo, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(texto, "v1:"))
		if err != nil || len(crudo) < 12 {
			t.Fatalf("texto inválido %q: %v", texto, err)
		}
		nonces[string(crudo[:12])] = true
	}
	if len(textos) != 100 || len(nonces) != 100 {
		t.Errorf("100 cifrados dieron %d textos y %d nonces distintos; quiero 100 y 100", len(textos), len(nonces))
	}
}

// Acepta 1, bordes (a14): texto alterado → ErrSecretoDanado; formato
// desconocido → ErrFormatoCifrado; nunca pánico.
func TestCifrador_TextoAlterado(t *testing.T) {
	x := nuevoCifrador(t, cifrado.ClaveAleatoria())
	texto := cifrar(t, x, []byte(planoCentinela), propositoLLM)
	cuerpo := strings.TrimPrefix(texto, "v1:")
	crudo, err := base64.RawURLEncoding.DecodeString(cuerpo)
	if err != nil {
		t.Fatal(err)
	}
	conBit := func(i int) string {
		b := append([]byte{}, crudo...)
		b[i] ^= 0x01
		return "v1:" + base64.RawURLEncoding.EncodeToString(b)
	}
	recorte := func(b []byte) string { return "v1:" + base64.RawURLEncoding.EncodeToString(b) }

	casos := []struct {
		nombre string
		texto  string
		quiero error
	}{
		{"bit cambiado en el nonce", conBit(0), cifrado.ErrSecretoDanado},
		{"bit cambiado en el último byte del nonce", conBit(11), cifrado.ErrSecretoDanado},
		{"bit cambiado en el cuerpo", conBit(12), cifrado.ErrSecretoDanado},
		{"bit cambiado en el tag", conBit(len(crudo) - 1), cifrado.ErrSecretoDanado},
		{"truncado un byte", recorte(crudo[:len(crudo)-1]), cifrado.ErrSecretoDanado},
		{"sin tag", recorte(crudo[:len(crudo)-16]), cifrado.ErrSecretoDanado},
		{"solo el nonce", recorte(crudo[:12]), cifrado.ErrSecretoDanado},
		{"cinco bytes", recorte(crudo[:5]), cifrado.ErrSecretoDanado},
		{"un byte de más", recorte(append(append([]byte{}, crudo...), 0)), cifrado.ErrSecretoDanado},
		{"sin prefijo", cuerpo, cifrado.ErrFormatoCifrado},
		{"prefijo v2", "v2:" + cuerpo, cifrado.ErrFormatoCifrado},
		{"prefijo V1 en mayúscula", "V1:" + cuerpo, cifrado.ErrFormatoCifrado},
		{"base64 inválido", "v1:@@@@####", cifrado.ErrFormatoCifrado},
		{"base64 estándar con relleno", "v1:" + base64.StdEncoding.EncodeToString(crudo) + "==", cifrado.ErrFormatoCifrado},
		{"vacío", "", cifrado.ErrFormatoCifrado},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			sinPanico(t, func() {
				got, err := x.Descifrar(c.texto, propositoLLM)
				if !errors.Is(err, c.quiero) {
					t.Errorf("Descifrar = %v; quiero %v", err, c.quiero)
				}
				if got != nil {
					t.Errorf("Descifrar devolvió %d bytes junto con el error", len(got))
				}
			})
		})
	}
}

// Acepta 1, borde (a15): un secreto de otra instalación (otra clave) da "dañado".
func TestCifrador_ClaveDeOtraInstalacion(t *testing.T) {
	a := nuevoCifrador(t, cifrado.ClaveAleatoria())
	b := nuevoCifrador(t, cifrado.ClaveAleatoria())
	texto := cifrar(t, a, []byte(planoCentinela), propositoLLM)
	if _, err := b.Descifrar(texto, propositoLLM); !errors.Is(err, cifrado.ErrSecretoDanado) {
		t.Errorf("Descifrar con otra clave = %v; quiero ErrSecretoDanado", err)
	}
}

// Hueco 12, AAD (a16): un secreto no se puede usar con otro propósito.
func TestCifrador_PropositoDistinto(t *testing.T) {
	x := nuevoCifrador(t, cifrado.ClaveAleatoria())
	casos := []struct{ cifradoCon, descifradoCon string }{
		{"mp.token:cuenta=3", "mp.token:cuenta=4"},
		{"mp.token:cuenta=3", "mp.token:cuenta=30"},
		{"llm.clave_api", "llm.clave_ap"},
		{"llm.clave_api", "LLM.clave_api"},
	}
	for _, c := range casos {
		texto := cifrar(t, x, []byte(planoCentinela), c.cifradoCon)
		if _, err := x.Descifrar(texto, c.descifradoCon); !errors.Is(err, cifrado.ErrSecretoDanado) {
			t.Errorf("cifrado con %q, Descifrar con %q = %v; quiero ErrSecretoDanado", c.cifradoCon, c.descifradoCon, err)
		}
		if got, err := x.Descifrar(texto, c.cifradoCon); err != nil || string(got) != planoCentinela {
			t.Errorf("control: Descifrar con %q = (%q, %v)", c.cifradoCon, got, err)
		}
	}
}

// Formatos (a17): propósito ASCII imprimible de 1 a 128 bytes, en Cifrar y Descifrar.
func TestCifrador_PropositoInvalido(t *testing.T) {
	x := nuevoCifrador(t, cifrado.ClaveAleatoria())
	valido := cifrar(t, x, []byte(planoCentinela), propositoLLM)

	invalidos := map[string]string{
		"vacío":     "",
		"129 bytes": strings.Repeat("a", 129),
		"no ASCII":  "llm.clave_añadida",
		"con \\x00": "llm\x00clave",
		"con \\n":   "llm.clave\n",
		"con \\t":   "llm\tclave",
		"con DEL":   "llm.clave\x7f",
	}
	for nombre, p := range invalidos {
		t.Run(nombre, func(t *testing.T) {
			sinPanico(t, func() {
				if s, err := x.Cifrar([]byte(planoCentinela), p); !errors.Is(err, cifrado.ErrProposito) || s != "" {
					t.Errorf("Cifrar = (%q, %v); quiero (\"\", ErrProposito)", s, err)
				}
				if b, err := x.Descifrar(valido, p); !errors.Is(err, cifrado.ErrProposito) || b != nil {
					t.Errorf("Descifrar = (%d bytes, %v); quiero ErrProposito", len(b), err)
				}
			})
		})
	}
	for nombre, p := range map[string]string{"1 byte": "a", "128 bytes": strings.Repeat("a", 128), "ejemplo del plan": "mp.token:cuenta=3"} {
		t.Run(nombre, func(t *testing.T) {
			texto := cifrar(t, x, []byte(planoCentinela), p)
			if got, err := x.Descifrar(texto, p); err != nil || string(got) != planoCentinela {
				t.Errorf("Descifrar = (%q, %v); quiero el plano", got, err)
			}
		})
	}
}

// Formatos (a18): más de 1 MiB de texto plano se rechaza sin cifrar.
func TestCifrador_PlanoMayorA1MiB(t *testing.T) {
	x := nuevoCifrador(t, cifrado.ClaveAleatoria())
	s, err := x.Cifrar(bytes.Repeat([]byte("a"), unMiB+1), propositoLLM)
	if err == nil {
		t.Error("Cifrar(1 MiB + 1) = nil; quiero error")
	}
	if s != "" {
		t.Errorf("Cifrar(1 MiB + 1) devolvió %d caracteres junto con el error", len(s))
	}
}

// RNF-04, Acepta 3 (a19): ningún error lleva el plano, el texto cifrado ni
// fragmentos de su base64.
func TestCifrador_ErroresSinDatos(t *testing.T) {
	x := nuevoCifrador(t, cifrado.ClaveAleatoria())
	otro := nuevoCifrador(t, cifrado.ClaveAleatoria())
	texto := cifrar(t, x, []byte(planoCentinela), propositoLLM)
	cuerpo := strings.TrimPrefix(texto, "v1:")
	crudo, _ := base64.RawURLEncoding.DecodeString(cuerpo)
	crudo[len(crudo)-1] ^= 1
	alterado := "v1:" + base64.RawURLEncoding.EncodeToString(crudo)

	errorDe := func(_ []byte, err error) error { return err }
	errorDeS := func(_ string, err error) error { return err }
	casos := map[string]error{
		"tag alterado":     errorDe(x.Descifrar(alterado, propositoLLM)),
		"otra clave":       errorDe(otro.Descifrar(texto, propositoLLM)),
		"otro propósito":   errorDe(x.Descifrar(texto, "mp.token:cuenta=4")),
		"prefijo v2":       errorDe(x.Descifrar("v2:"+cuerpo, propositoLLM)),
		"base64 inválido":  errorDe(x.Descifrar("v1:"+cuerpo+"@@", propositoLLM)),
		"plano muy grande": errorDeS(x.Cifrar(bytes.Repeat([]byte(planoCentinela), unMiB/len(planoCentinela)+1), propositoLLM)),
	}
	for nombre, err := range casos {
		t.Run(nombre, func(t *testing.T) {
			if err == nil {
				t.Fatal("no hubo error")
			}
			msg := err.Error()
			prohibidos := []string{planoCentinela, texto, cuerpo, alterado}
			const ventana = 12
			for i := 0; i+ventana <= len(cuerpo); i++ {
				prohibidos = append(prohibidos, cuerpo[i:i+ventana])
			}
			for _, p := range prohibidos {
				if strings.Contains(msg, p) {
					t.Errorf("el error filtra datos (%q): %q", p, msg)
					break
				}
			}
		})
	}
}

// RNF-04, compatibilidad del formato (a20): textos "v1:" fijos de testdata se
// siguen descifrando con la clave de prueba.
func TestCifrador_GoldenDescifra(t *testing.T) {
	v := leerVectores(t)
	x := nuevoCifrador(t, claveFija(t))
	if len(v.Cifrados) == 0 {
		t.Fatal("testdata sin cifrados")
	}
	for _, c := range v.Cifrados {
		t.Run(c.Proposito, func(t *testing.T) {
			got, err := x.Descifrar(c.Texto, c.Proposito)
			if err != nil {
				t.Fatalf("Descifrar(golden) = %v", err)
			}
			if string(got) != c.Plano {
				t.Errorf("Descifrar(golden) = %q; quiero %q", got, c.Plano)
			}
			if _, err := x.Descifrar(c.Texto, c.Proposito+"x"); !errors.Is(err, cifrado.ErrSecretoDanado) {
				t.Errorf("golden con otro propósito = %v; quiero ErrSecretoDanado", err)
			}
		})
	}
}
