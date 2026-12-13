package dominio_test

import (
	"fmt"
	"strings"
	"testing"

	"pos/backend/internal/backups/dominio"
)

// RNF-04 (revision T-PC4-03, hallazgo 5): ninguna credencial sale al formatear
// la estructura entera.
func TestCredenciales_NoSeFormatean(t *testing.T) {
	for nombre, v := range map[string]any{
		"cliente":  dominio.ClienteOAuth{ClientID: "id", ClientSecret: "SECRETO-1"},
		"codigo":   dominio.CodigoDispositivo{DeviceCode: "SECRETO-1", CodigoUsuario: "ABCD"},
		"tokens":   dominio.TokensDrive{AccessToken: "SECRETO-1", RefreshToken: "SECRETO-1"},
		"acceso":   dominio.AccesoDrive{AccessToken: "SECRETO-1"},
		"cliente*": &dominio.ClienteOAuth{ClientID: "id", ClientSecret: "SECRETO-1"},
	} {
		for _, f := range []string{"%v", "%+v", "%#v", "%s"} {
			if s := fmt.Sprintf(f, v); strings.Contains(s, "SECRETO-1") {
				t.Errorf("%s con %s = %q; quiero sin secretos", nombre, f, s)
			}
		}
	}
}
