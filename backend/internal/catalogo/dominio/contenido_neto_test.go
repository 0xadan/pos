// RF-16, 7.2 PRODUCTO (T-PC6-18, tanda 1): contenido neto opcional (1 = 1 g o 1 ml): cantidad y
// unidad juntas o ninguna, de 1 a 1.000.000, G o ML, solo en productos por unidad.
package dominio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/catalogo/dominio"
)

func conContenido(d dominio.DatosProducto, cont *int64, unidad *string) dominio.DatosProducto {
	d.ContenidoMilesimas, d.UnidadContenido, d.ContenidoEnPedido = cont, unidad, true
	return d
}

// RF-16: reglas del contenido neto al validar un producto.
func TestContenidoNeto_Dominio(t *testing.T) {
	casos := []struct {
		nombre string
		datos  dominio.DatosProducto
		quiero string // mensaje; "" = válido
	}{
		{"500 g", conContenido(normal(), ptr(int64(500)), ptr("G")), ""},
		{"1500 ml", conContenido(normal(), ptr(int64(1500)), ptr("ML")), ""},
		{"en el tope", conContenido(normal(), ptr(int64(1_000_000)), ptr("G")), ""},
		{"ninguno pedido (null y null)", conContenido(normal(), nil, nil), ""},
		{"sin pedir nada", normal(), ""},
		{"contenido sin unidad", conContenido(normal(), ptr(int64(500)), nil), "Cargá el contenido y su unidad, o ninguno."},
		{"unidad sin contenido", conContenido(normal(), nil, ptr("G")), "Cargá el contenido y su unidad, o ninguno."},
		{"cero", conContenido(normal(), ptr(int64(0)), ptr("G")), "El contenido neto no es válido."},
		{"negativo", conContenido(normal(), ptr(int64(-1)), ptr("G")), "El contenido neto no es válido."},
		{"sobre el tope", conContenido(normal(), ptr(int64(1_000_001)), ptr("G")), "El contenido neto no es válido."},
		{"unidad inventada", conContenido(normal(), ptr(int64(500)), ptr("KG")), "El contenido neto no es válido."},
		{"unidad en minúscula", conContenido(normal(), ptr(int64(500)), ptr("g")), "El contenido neto no es válido."},
		{"en un pesable", conContenido(pesable(), ptr(int64(500)), ptr("G")), "El contenido neto va solo en productos por unidad."},
		{"en un precio libre", conContenido(libre(), ptr(int64(500)), ptr("G")), "El contenido neto va solo en productos por unidad."},
		{"pesable con null y null", conContenido(pesable(), nil, nil), ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := dominio.ValidarProducto(c.datos)
			if c.quiero == "" {
				if err != nil {
					t.Fatalf("error inesperado: %v", err)
				}
				return
			}
			var e *dominio.Error
			if !errors.As(err, &e) || e.Codigo != dominio.CodigoDatosInvalidos || e.Mensaje != c.quiero {
				t.Fatalf("error = %v; quiero datos_invalidos %q", err, c.quiero)
			}
		})
	}
}
