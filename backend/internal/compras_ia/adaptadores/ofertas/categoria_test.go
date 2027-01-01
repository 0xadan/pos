// RN-30 RN-24 T-NUE-159: lo que sale a la IA de una oferta por categoría no lleva precios (no tiene uno solo).
package ofertas_test

import (
	"context"
	"testing"

	"pos/backend/internal/compras_ia/adaptadores/ofertas"
	ofdominio "pos/backend/internal/ofertas/dominio"
	ofservicio "pos/backend/internal/ofertas/servicio"
)

type soloCategoria struct{}

func (soloCategoria) PublicacionVarias(context.Context, []int64, []int64) (ofservicio.Pieza, error) {
	return ofservicio.Pieza{Ofertas: []ofservicio.Publicacion{{OfertaID: 7, Tipo: ofdominio.TipoCategoria}}}, nil
}

func (soloCategoria) Cartel(context.Context, int64) (ofdominio.Cartel, error) {
	return ofdominio.Cartel{Titulo: "Lácteos 10 % menos", Destacado: "10 % menos", Detalle: "en productos participantes"}, nil
}

func TestOfertasParaTexto_CategoriaSinPrecios_RN30(t *testing.T) {
	out, err := ofertas.Nuevo(soloCategoria{}).OfertasParaTexto(t.Context(), []int64{7})
	if err != nil || len(out) != 1 {
		t.Fatalf("ofertas = %+v, %v", out, err)
	}
	if o := out[0]; o.PrecioNormal != "" || o.PrecioOferta != "" || o.Oferta != "10 % menos" || o.Detalle != "en productos participantes" {
		t.Errorf("sale %+v; quiero sin precios", o)
	}
}
