// RNF-04 (T-PC6-14, ADR 0063): la clave derivada de la frase del Dueño se guarda cifrada con la clave de
// datos; la frase nunca, y ningún formato muestra la clave.
package cifrado

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"pos/backend/internal/shared/registro"
)

const frasePrueba = registro.Secreto("la ñandú come 3 alfajores")

func cifradorPrueba(t *testing.T) *Cifrador {
	t.Helper()
	x, err := NuevoCifrador(ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func claveFrasePrueba(t *testing.T) *ClaveFrase {
	t.Helper()
	c, err := NuevaClaveFrase(frasePrueba)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// RNF-04: la clave guardada es la misma que sale de la frase con su sal y sus parámetros.
func TestClaveFrase_IdaYVuelta(t *testing.T) {
	x, c := cifradorPrueba(t), claveFrasePrueba(t)
	sellada, err := x.CifrarClaveFrase(c)
	if err != nil {
		t.Fatal(err)
	}
	k := c.CopiaPlano()
	for _, mal := range []string{string(frasePrueba), string(k[:]), hex.EncodeToString(k[:]), base64.StdEncoding.EncodeToString(k[:])} {
		if strings.Contains(sellada, mal) {
			t.Error("el texto guardado muestra la frase o la clave")
		}
	}
	d, err := x.DescifrarClaveFrase(sellada)
	if err != nil {
		t.Fatal(err)
	}
	quiero, err := DerivarClaveFrase(frasePrueba, d.Sal(), d.Parametros())
	if err != nil {
		t.Fatal(err)
	}
	if d.CopiaPlano() != quiero || d.Parametros() != ParametrosFrase || len(d.Sal()) != 16 {
		t.Errorf("la clave descifrada no es Argon2id(frase, sal) con ParametrosFrase (%+v, sal %d)", d.Parametros(), len(d.Sal()))
	}
}

func TestClaveFrase_SalNuevaCadaVez(t *testing.T) {
	a, b := claveFrasePrueba(t), claveFrasePrueba(t)
	if bytes.Equal(a.Sal(), b.Sal()) || a.CopiaPlano() == b.CopiaPlano() {
		t.Error("dos cargas de la misma frase comparten sal o clave")
	}
	if _, err := NuevaClaveFrase(""); err == nil {
		t.Error("NuevaClaveFrase aceptó una frase vacía")
	}
}

func TestClaveFrase_NoDescifra(t *testing.T) {
	x := cifradorPrueba(t)
	buena, err := x.CifrarClaveFrase(claveFrasePrueba(t))
	if err != nil {
		t.Fatal(err)
	}
	sellar := func(plano, proposito string) string {
		s, err := x.Cifrar([]byte(plano), proposito)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	k32, sal := base64.StdEncoding.EncodeToString(make([]byte, 32)), base64.StdEncoding.EncodeToString(make([]byte, 16))
	armar := func(v int, clave, sal string, mem, pas, hil int) string {
		return fmt.Sprintf(`{"v":%d,"clave":%q,"sal":%q,"memoria_kib":%d,"pasadas":%d,"hilos":%d}`, v, clave, sal, mem, pas, hil)
	}
	if _, err := x.DescifrarClaveFrase(sellar(armar(1, k32, sal, 65536, 3, 1), PropositoClaveFrase)); err != nil {
		t.Fatalf("el contenido de control no descifra: %v (los casos de abajo no probarían nada)", err)
	}
	medio := len(buena) / 2
	otro := byte('A')
	if buena[medio] == otro {
		otro = 'B'
	}
	casos := map[string]string{
		"otro propósito":  sellar(armar(1, k32, sal, 65536, 3, 1), "drive.refresh_token"),
		"alterado":        buena[:medio] + string(otro) + buena[medio+1:],
		"sin prefijo":     "hola",
		"no es JSON":      sellar("hola", PropositoClaveFrase),
		"otra versión":    sellar(armar(2, k32, sal, 65536, 3, 1), PropositoClaveFrase),
		"clave corta":     sellar(armar(1, sal, sal, 65536, 3, 1), PropositoClaveFrase),
		"sal corta":       sellar(armar(1, k32, "AAAA", 65536, 3, 1), PropositoClaveFrase),
		"memoria enorme":  sellar(armar(1, k32, sal, 1<<30, 3, 1), PropositoClaveFrase),
		"pasadas en cero": sellar(armar(1, k32, sal, 65536, 0, 1), PropositoClaveFrase),
	}
	for nombre, texto := range casos {
		if c, err := x.DescifrarClaveFrase(texto); c != nil || !errors.Is(err, ErrSecretoDanado) && !errors.Is(err, ErrFormatoCifrado) {
			t.Errorf("%s: err = %v; quiero ErrSecretoDanado o ErrFormatoCifrado", nombre, err)
		}
	}
	if _, err := cifradorPrueba(t).DescifrarClaveFrase(buena); !errors.Is(err, ErrSecretoDanado) {
		t.Errorf("con otra clave de datos: err = %v; quiero ErrSecretoDanado", err)
	}
}

// RNF-04: ningún verbo, JSON ni slog muestra la clave.
func TestClaveFrase_NuncaSeMuestra(t *testing.T) {
	c := claveFrasePrueba(t)
	var b bytes.Buffer
	for _, v := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
		fmt.Fprintf(&b, v+"\n", c)
		fmt.Fprintf(&b, v+"\n", *c)
	}
	j, err := json.Marshal(map[string]any{"p": c, "v": *c})
	if err != nil {
		t.Fatal(err)
	}
	b.Write(j)
	slog.New(slog.NewTextHandler(&b, nil)).Info("x", "p", c, "v", *c)
	k, sal := c.CopiaPlano(), c.Sal()
	for _, mal := range []string{string(k[:]), hex.EncodeToString(k[:]), fmt.Sprint(k[:]), base64.StdEncoding.EncodeToString(k[:]), hex.EncodeToString(sal)} {
		if strings.Contains(b.String(), mal) {
			t.Fatal("un formato muestra la clave de la frase")
		}
	}
	if n := strings.Count(b.String(), registro.Redactado); n != 18 {
		t.Errorf("%q aparece %d veces; quiero 18", registro.Redactado, n)
	}
}
