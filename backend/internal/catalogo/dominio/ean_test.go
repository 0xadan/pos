// RF-12 (consulta de la API de códigos al dar de alta un EAN) y CP-13 (alta
// por API EAN): qué códigos se consultan y cómo se arma el nombre con lo que
// devuelve Open Food Facts. Plan T-PC1-20, "Diseño > Servicio EAN" y
// "Plan de pruebas" tanda A.
package dominio_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"pos/backend/internal/catalogo/dominio"
)

// RF-12: solo se consultan EAN-13 y EAN-8 con dígito verificador correcto.
// PLU, genéricos, códigos internos y cualquier otra cosa → no_consultable
// (el servicio no sale a la red).
func TestEsEANConsultable(t *testing.T) {
	casos := []struct {
		nombre string
		codigo string
		quiero bool
	}{
		{"EAN-13 del falso (Galletitas de agua)", "7790000000010", true},
		{"EAN-13 con dígito verificador 8", "7791234567898", true},
		{"EAN-13 con dígito 0", "4006381333931", true},
		{"EAN-8 válido", "96385074", true},
		{"EAN-8 válido con dígito 2", "77900012", true},
		{"EAN-13 con dígito mal", "7790000000017", false},
		{"EAN-13 con dígito mal (yerba de las pruebas viejas)", "7790387000013", false},
		{"EAN-8 con dígito mal", "96385075", false},
		{"PLU de pesable", "101", false},
		{"genérico", "05", false},
		{"código interno corto", "1234", false},
		{"12 dígitos (UPC-A sin convertir)", "779000000001", false},
		{"14 dígitos", "77900000000108", false},
		{"20 dígitos", "77900000000100000000", false},
		{"con letras", "77900000000A0", false},
		{"con espacio", "7790000 000010", false},
		{"con guion", "779-0000000010", false},
		{"vacío", "", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := dominio.EsEANConsultable(c.codigo); got != c.quiero {
				t.Errorf("EsEANConsultable(%q) = %v; quiero %v", c.codigo, got, c.quiero)
			}
		})
	}
}

// RF-12, CP-13: nombre = product_name_es || product_name; se le suma la
// cantidad si no está ya en el nombre (sin distinguir mayúsculas) y se recorta
// a 100 caracteres (runas, no bytes: los acentos y la ñ cuentan uno).
func TestNombreDesdeEAN(t *testing.T) {
	largo := strings.Repeat("ñ", 120)
	casi := strings.Repeat("a", 96)
	casos := []struct {
		nombre string
		r      dominio.ResultadoEAN
		quiero string
	}{
		{"fixture de 01b: español + cantidad",
			dominio.ResultadoEAN{Codigo: "7790000000010", Nombre: "Galletitas de agua", NombreES: "Galletitas de agua",
				Marca: "Marca Ejemplo", Cantidad: "300 g"},
			"Galletitas de agua 300 g"},
		{"prefiere product_name_es",
			dominio.ResultadoEAN{Nombre: "Water crackers", NombreES: "Galletitas de agua", Cantidad: "300 g"},
			"Galletitas de agua 300 g"},
		{"sin product_name_es usa product_name",
			dominio.ResultadoEAN{Nombre: "Yerba mate suave", Cantidad: "1 kg"},
			"Yerba mate suave 1 kg"},
		{"product_name_es en blanco cuenta como vacío",
			dominio.ResultadoEAN{Nombre: "Yerba mate suave", NombreES: "   ", Cantidad: "1 kg"},
			"Yerba mate suave 1 kg"},
		{"cantidad ya incluida no se repite",
			dominio.ResultadoEAN{NombreES: "Coca-Cola 2,25 L", Cantidad: "2,25 L"},
			"Coca-Cola 2,25 L"},
		{"cantidad incluida con otras mayúsculas no se repite",
			dominio.ResultadoEAN{NombreES: "Leche entera 1 L", Cantidad: "1 l"},
			"Leche entera 1 L"},
		{"sin cantidad queda el nombre",
			dominio.ResultadoEAN{NombreES: "Fideos tirabuzón"},
			"Fideos tirabuzón"},
		{"espacios de los extremos se recortan",
			dominio.ResultadoEAN{NombreES: "  Arroz largo fino  ", Cantidad: " 1 kg "},
			"Arroz largo fino 1 kg"},
		{"sin nombres queda vacío",
			dominio.ResultadoEAN{Cantidad: "500 g"},
			""},
		{"nombre largo se recorta a 100 runas",
			dominio.ResultadoEAN{NombreES: largo},
			strings.Repeat("ñ", 100)},
		{"el recorte va después de sumar la cantidad",
			dominio.ResultadoEAN{NombreES: casi, Cantidad: "500 g"},
			casi + " 500"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := dominio.NombreDesdeEAN(c.r)
			if got != c.quiero {
				t.Errorf("NombreDesdeEAN(%+v) = %q; quiero %q", c.r, got, c.quiero)
			}
			if n := utf8.RuneCountInString(got); n > dominio.MaxNombreEAN {
				t.Errorf("NombreDesdeEAN tiene %d runas; tope %d", n, dominio.MaxNombreEAN)
			}
		})
	}
	if dominio.MaxNombreEAN != 100 {
		t.Errorf("MaxNombreEAN = %d; quiero 100", dominio.MaxNombreEAN)
	}
}
