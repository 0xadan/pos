// RN-30 RN-24 T-NUE-160: lo que sale a la IA de una oferta por monto no lleva precios (no tiene uno).
package ofertas_test

import (
	"context"
	"testing"

	"pos/backend/internal/compras_ia/adaptadores/ofertas"
	ofdominio "pos/backend/internal/ofertas/dominio"
	ofservicio "pos/backend/internal/ofertas/servicio"
)

type soloMonto struct{}

func (soloMonto) PublicacionVarias(context.Context, []int64, []int64) (ofservicio.Pieza, error) {
	return ofservicio.Pieza{Ofertas: []ofservicio.Publicacion{{OfertaID: 7, Tipo: ofdominio.TipoMonto}}}, nil
}

func (soloMonto) Cartel(context.Context, int64) (ofdominio.Cartel, error) {
	return ofdominio.Cartel{Titulo: "5 % llevando $30.000 o más", Destacado: "5 % menos", Detalle: "en productos participantes"}, nil
}

func TestOfertasParaTexto_MontoSinPrecios_RN30(t *testing.T) {
	out, err := ofertas.Nuevo(soloMonto{}).OfertasParaTexto(t.Context(), []int64{7})
	if err != nil || len(out) != 1 {
		t.Fatalf("ofertas = %+v, %v", out, err)
	}
	if o := out[0]; o.PrecioNormal != "" || o.PrecioOferta != "" || o.Oferta != "5 % menos" {
		t.Errorf("sale %+v; quiero sin precios", o)
	}
}
