package dominio_test

import (
	"strings"
	"testing"

	"pos/backend/internal/compras_ia/dominio"
)

// RF-57 RN-24 T-PC6-22: el texto propuesto no puede traer precios ni números que no estén en lo que se mandó.
func TestValidarTextoOfertas(t *testing.T) {
	enviado := []dominio.OfertaParaTexto{
		{Titulo: "2 Cocas a $3.500", Productos: []string{"Coca-Cola 2,25 L"}, Oferta: "2 x $3.500", Vigencia: "Del 01/12 al 09/12",
			PrecioNormal: "$4.000", PrecioOferta: "$3.500"},
		{Titulo: "Queso", Productos: []string{"100 g de Queso"}, Oferta: "12,5 % menos", PrecioNormal: "$1.250,50", PrecioOferta: "$1.094,19"},
	}
	for _, ok := range []string{
		"¡Finde en el almacén! 2 Coca-Cola 2,25 L a $3.500, del 1/12 al 9/12.",
		"Llevá 2 por $ 3500 (antes $4.000 pesos).",
		"Queso con 12,5% menos: $1.094,19.",
		"Pasá por el local.",
	} {
		if err := dominio.ValidarTextoOfertas(ok, enviado); err != nil {
			t.Errorf("%q = %v; quiero válido", ok, err)
		}
	}
	for _, malo := range []string{
		"Coca a $3.000",
		"Coca a $2", // 2 es una cantidad, no un precio
		"Coca a 3000 pesos",
		"20% de descuento",
		"Queso con 2 % menos", // 2 no es un porcentaje mandado
		"Solo por 24 horas",
		"Todo a 3 mil",
		"A ３０００ nomás",
	} {
		if err := dominio.ValidarTextoOfertas(malo, enviado); err != dominio.ErrTextoNumeroInventado {
			t.Errorf("%q = %v; quiero número inventado", malo, err)
		}
	}
	for _, malo := range []string{"", "  ", strings.Repeat("a", dominio.MaxTextoOferta+1), "Entrá a http://x.ar", "Mirá www.algo", "a\x00b"} {
		if err := dominio.ValidarTextoOfertas(malo, enviado); err != dominio.ErrLLMRespuestaInvalida {
			t.Errorf("%q = %v; quiero respuesta inválida", malo, err)
		}
	}
}
