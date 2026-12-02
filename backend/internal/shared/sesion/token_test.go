// RNF-04 (token por dispositivo; nunca secretos en logs): el token de sesión
// es aleatorio (32 bytes de crypto/rand, base64url sin relleno), viaja como
// registro.Secreto y en la base solo se guarda su SHA-256 en hex. Plan
// T-PC1-08 (a), "Archivos" (sesion/token.go). T-PC1-08 (a).
package sesion_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

// RNF-04: 43 caracteres base64url sin relleno (32 bytes), 1.000 distintos,
// y como registro.Secreto ninguna salida formateada muestra el valor.
func TestNuevoToken_FormatoYUnicidad(t *testing.T) {
	vistos := make(map[string]bool, 1000)
	for i := range 1000 {
		tok := sesion.NuevoToken()
		crudo := string(tok)
		if len(crudo) != 43 {
			t.Fatalf("token %d con %d caracteres; quiero 43 (32 bytes en base64url sin relleno)", i, len(crudo))
		}
		if strings.ContainsAny(crudo, "=+/") {
			t.Fatalf("token %d no es base64url sin relleno", i)
		}
		b, err := base64.RawURLEncoding.Strict().DecodeString(crudo)
		if err != nil || len(b) != 32 {
			t.Fatalf("token %d: decodifica a %d bytes (%v); quiero 32", i, len(b), err)
		}
		if vistos[crudo] {
			t.Fatalf("token repetido en la vuelta %d", i)
		}
		vistos[crudo] = true
	}

	// Es registro.Secreto: String, %v, %q, %#v, JSON y slog no lo muestran.
	tok := sesion.NuevoToken()
	var _ registro.Secreto = tok
	crudo := string(tok)
	var buf bytes.Buffer
	lg := slog.New(slog.NewJSONHandler(&buf, nil)) // sin filtro: lo oculta el tipo
	lg.Info("prueba", "valor", tok)
	j, _ := json.Marshal(map[string]any{"valor": tok})
	salidas := []string{
		tok.String(), fmt.Sprint(tok), fmt.Sprintf("%v %s %q %#v", tok, tok, tok, tok),
		string(j), buf.String(),
	}
	for _, s := range salidas {
		if strings.Contains(s, crudo) {
			t.Errorf("el token aparece en una salida formateada: %q", s)
		}
	}
}

// RNF-04: SHA-256 en hex (64 caracteres en minúscula) con vectores fijos; el
// hash no contiene el token; distintos tokens dan distintos hashes.
func TestHashToken_VectorFijo(t *testing.T) {
	casos := []struct {
		nombre string
		token  registro.Secreto
		quiero string
	}{
		// sha256("abc") (FIPS 180-2, ejemplo B.1).
		{"abc", "abc", "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"},
		// sha256("") — vacío da el hash de vacío (Verificar lo rechaza antes).
		{"vacío", "", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		// Un token con la forma real (43 caracteres base64url).
		{"token de 43", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
			"0f007385b6f9d4b7eeb2748605afe1a984a0a3bfa3f014d09e2a784ce9e5cd1a"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := sesion.HashToken(c.token)
			if len(got) != 64 || strings.ToLower(got) != got {
				t.Fatalf("HashToken = %q; quiero 64 caracteres hex en minúscula", got)
			}
			if got != c.quiero {
				t.Errorf("HashToken(%s) = %s; quiero %s", c.nombre, got, c.quiero)
			}
			if c.token != "" && strings.Contains(got, string(c.token)) {
				t.Error("el hash contiene el token")
			}
			if sesion.HashToken(c.token) != got {
				t.Error("HashToken no es determinista")
			}
		})
	}
	a, b := sesion.NuevoToken(), sesion.NuevoToken()
	if sesion.HashToken(a) == sesion.HashToken(b) {
		t.Error("dos tokens distintos dan el mismo hash")
	}
}
