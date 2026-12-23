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

// RF-57 RN-24 T-PC6-22: promociones, precios disfrazados y enlaces que el modelo podría inventar.
func TestValidarTextoOfertas_Trampas(t *testing.T) {
	enviado := []dominio.OfertaParaTexto{
		{Titulo: "Yerba en oferta", Productos: []string{"Yerba 500 g"}, Oferta: "$1.800", Vigencia: "Del 14/12/2026 al 30/12/2026",
			PrecioNormal: "$2.000", PrecioOferta: "$1.800"},
		{Titulo: "2 Cocas a $3.500", Productos: []string{"Coca-Cola 2,25 L"}, Oferta: "2 x $3.500",
			PrecioNormal: "$4.000", PrecioOferta: "$3.500"},
	}
	for _, ok := range []string{
		"Yerba 500 g a $1.800.",
		"Llevate la Yerba 500 gramos a *$1.800* 🧉",
		"Yerba a 1.800$ hasta el 30/12.",
		"Del 14 al 30/12: 2 Coca-Cola 2,25 litros por $3.500.",
		"Hasta el 30 de diciembre, llevando 2 pagás $3.500.",
		"Para la familia 👨\u200d👩\u200d👧: Yerba 500g a $1.800 (30/12/2026). Antes $2.000.",
	} {
		if err := dominio.ValidarTextoOfertas(ok, enviado); err != nil {
			t.Errorf("%q = %v; quiero válido", ok, err)
		}
	}
	for _, malo := range []string{
		"¡2x1 en yerba!",
		"2 x 1 en Coca-Cola",
		"Coca-Cola 3×2",
		"Cocas 2 por 1",
		"Yerba a solo 500",
		"Yerba: 500",
		"Yerba 500$",
		"Yerba 500 $.",
		"Yerba a $*500*",
		"Yerba a $_500_",
		"Yerba a *500*$",
		"Yerba a $\u200b500",
		"Yerba a \uff04500",
		"Gratis llevando 2",
		"La segunda de regalo",
		"Te regalamos una yerba",
		"Yerba a mitad de precio",
		"Yerba a G\u200bRATIS",
		"Abrimos hasta las 30",
		"Solo 14 unidades",
		"Del 14/11 al 30/11",
	} {
		if err := dominio.ValidarTextoOfertas(malo, enviado); err != dominio.ErrTextoNumeroInventado {
			t.Errorf("%q = %v; quiero número inventado", malo, err)
		}
	}
	for _, malo := range []string{"Pedí en almacen.com.ar", "Escribinos: wa.me/algo", "Mirá bit.ly/x", "Entrá a ofertas.net", "super\u200bpromo.ar"} {
		if err := dominio.ValidarTextoOfertas(malo, enviado); err != dominio.ErrLLMRespuestaInvalida {
			t.Errorf("%q = %v; quiero respuesta inválida", malo, err)
		}
	}
	// Lo que está en los datos sí se puede repetir.
	conPromo := []dominio.OfertaParaTexto{{Titulo: "Alfajor 2x1, segundo de regalo en kiosco.ar", Productos: []string{"Alfajor"}}}
	if err := dominio.ValidarTextoOfertas("Alfajor 2x1: segundo de regalo. kiosco.ar", conPromo); err != nil {
		t.Errorf("promo de los datos = %v", err)
	}
}
