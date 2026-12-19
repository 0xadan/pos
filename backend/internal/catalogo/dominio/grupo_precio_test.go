// RF-93 CP-79 (T-DIS-23, tanda 1, 02-plan.md «Plan de pruebas»): reglas puras de los grupos de precio.
//
// Contrato que asumen estas pruebas (catalogo/dominio, grupo_precio.go):
//
//	type GrupoPrecio struct {
//		ID int64; Nombre string
//		CostoCentavos, PrecioVentaCentavos *dinero.Centavos // nil con el grupo vacío
//		CostoReal bool; MargenPB *dinero.PuntosBasicos; CantidadProductos int
//		CreatedAt, UpdatedAt time.Time
//	}
//	func ValidarNombreGrupo(nombre string) (string, error)          // recorta; 1 a 60 letras; datos_invalidos
//	func PuedeAgruparse(t Tipo) bool                                // solo NORMAL
//	func DifiereDelGrupo(g GrupoPrecio, precio *dinero.Centavos, costo dinero.Centavos) bool
package dominio_test

import (
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

func cent(v int64) *dinero.Centavos { c := dinero.Centavos(v); return &c }

// RF-93: el nombre del grupo va de 1 a 60 letras y se recorta; vacío o de 61 se rechaza.
func TestValidarNombreGrupo(t *testing.T) {
	casos := []struct {
		nombre string
		entra  string
		quiere string
		ok     bool
	}{
		{"vacío", "", "", false},
		{"solo espacios", "   ", "", false},
		{"una letra", "Y", "Y", true},
		{"recorta los costados", "  Yogur Ser 190 g  ", "Yogur Ser 190 g", true},
		{"60 letras", strings.Repeat("a", 60), strings.Repeat("a", 60), true},
		{"60 letras con ñ (cuentan letras, no bytes)", strings.Repeat("ñ", 60), strings.Repeat("ñ", 60), true},
		{"61 letras", strings.Repeat("a", 61), "", false},
		{"61 letras tras recortar", " " + strings.Repeat("a", 61) + " ", "", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.ValidarNombreGrupo(c.entra)
			if c.ok {
				if err != nil || got != c.quiere {
					t.Fatalf("ValidarNombreGrupo(%q) = %q, %v; quiero %q", c.entra, got, err, c.quiere)
				}
				return
			}
			var de *dominio.Error
			if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
				t.Fatalf("ValidarNombreGrupo(%q) = %q, %v; quiero error datos_invalidos", c.entra, got, err)
			}
			if de.Mensaje != "Escribí el nombre del grupo (hasta 60 letras)." {
				t.Errorf("mensaje = %q", de.Mensaje)
			}
		})
	}
}

// RF-93: solo los productos por unidad (NORMAL) van en grupos.
func TestPuedeAgruparse(t *testing.T) {
	for tipo, quiere := range map[dominio.Tipo]bool{
		dominio.TipoNormal:      true,
		dominio.TipoPesable:     false,
		dominio.TipoPrecioLibre: false,
		dominio.Tipo("OTRO"):    false,
	} {
		if got := dominio.PuedeAgruparse(tipo); got != quiere {
			t.Errorf("PuedeAgruparse(%s) = %v; quiero %v", tipo, got, quiere)
		}
	}
}

// RF-93 CP-79: un producto de $2.400 contra un grupo de $2.500 difiere; también si solo difiere el
// costo; el grupo vacío nunca difiere (toma los valores del primero que se suma).
func TestDifiereDelGrupo(t *testing.T) {
	grupo := dominio.GrupoPrecio{Nombre: "Coca-Cola 1,5 L", PrecioVentaCentavos: cent(250_000), CostoCentavos: cent(180_000), CostoReal: true}
	vacio := dominio.GrupoPrecio{Nombre: "Vacío"}
	casos := []struct {
		nombre string
		g      dominio.GrupoPrecio
		precio *dinero.Centavos
		costo  dinero.Centavos
		quiere bool
	}{
		{"CP-79: $2.400 contra $2.500", grupo, cent(240_000), 180_000, true},
		{"igual precio y costo distinto", grupo, cent(250_000), 150_000, true},
		{"precio y costo iguales", grupo, cent(250_000), 180_000, false},
		{"el costo 0 del producto contra costo real del grupo", grupo, cent(250_000), 0, true},
		{"grupo vacío con otro precio", vacio, cent(240_000), 100, false},
		{"grupo vacío con costo 0", vacio, cent(250_000), 0, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := dominio.DifiereDelGrupo(c.g, c.precio, c.costo); got != c.quiere {
				t.Errorf("DifiereDelGrupo = %v; quiero %v", got, c.quiere)
			}
		})
	}
}
