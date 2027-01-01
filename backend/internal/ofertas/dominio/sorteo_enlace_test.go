// T-NUE-161 (tanda 1): el enlace del grupo de WhatsApp se valida sin conectarse a nada. RN-32.
//
// Contrato (ofertas/dominio/enlace_whatsapp.go):
//
//	func NormalizarEnlaceGrupo(s string) (enlace string, ok bool)
//
// Recorta espacios y lo que siga a «?» o «#». Vacío es válido (el enlace es opcional) y devuelve "". Solo https,
// host exacto, sin usuario ni puerto; código de letras, números, «-» y «_»; hasta 120 caracteres en total.
package dominio_test

import (
	"strings"
	"testing"

	"pos/backend/internal/ofertas/dominio"
)

// RN-32: solo chat.whatsapp.com/<código> y whatsapp.com/channel/<código>.
func TestSorteoEnlaceGrupo(t *testing.T) {
	const base = "https://chat.whatsapp.com/"
	justo := base + strings.Repeat("a", 120-len(base))
	for entrada, quiero := range map[string]string{
		"":                                       "",
		"   ":                                    "",
		base + "Ab_-9":                           base + "Ab_-9",
		"  " + base + "Ab12Cd34  ":               base + "Ab12Cd34",
		base + "Ab12Cd34?mode=r_t":               base + "Ab12Cd34",
		base + "Ab12Cd34#x":                      base + "Ab12Cd34",
		"https://whatsapp.com/channel/0029VaXyz": "https://whatsapp.com/channel/0029VaXyz",
		justo:                                    justo,
	} {
		if got, ok := dominio.NormalizarEnlaceGrupo(entrada); !ok || got != quiero {
			t.Errorf("%q = %q, %v; quiero %q, true", entrada, got, ok, quiero)
		}
	}
	for _, mal := range []string{
		"http://chat.whatsapp.com/Ab12", "chat.whatsapp.com/Ab12", "https://wa.me/5491144445555",
		"https://x.chat.whatsapp.com/Ab12", "https://chat.whatsapp.com.evil.test/Ab12", "https://yo@chat.whatsapp.com/Ab12",
		"https://chat.whatsapp.com:443/Ab12", "https://chat.whatsapp.com/", "https://chat.whatsapp.com/Ab12/otra",
		"https://chat.whatsapp.com/Ab 12", "https://chat.whatsapp.com/Ab%2F12", "https://whatsapp.com/Ab12",
		"https://whatsapp.com/channel/", justo + "a",
	} {
		if got, ok := dominio.NormalizarEnlaceGrupo(mal); ok {
			t.Errorf("%q pasó como %q", mal, got)
		}
	}
}
