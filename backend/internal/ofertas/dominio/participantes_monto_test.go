package dominio_test

import (
	"testing"

	"pos/backend/internal/ofertas/dominio"
)

// RF-14 RN-31: el precio libre tiene su motivo solo en la oferta por monto, y el resumen cuenta por motivo y los que
// esperan «Sumarlo».
func TestMonto_PrecioLibreYCuentasDelResumen(t *testing.T) {
	libre := dominio.ItemOferta{ProductoID: 1, TipoProducto: dominio.TipoProductoPrecioLibre}
	for tipo, quiero := range map[dominio.TipoOferta]dominio.Motivo{
		dominio.TipoMonto: dominio.MotivoPrecioLibre, dominio.TipoCategoria: dominio.MotivoNoAdmitido,
	} {
		p := dominio.EvaluarParaOferta(libre, dominio.Oferta{Tipo: tipo, DescuentoPB: 500}, dominio.ComisionAlta{})
		if p.Motivo != quiero || p.Participa {
			t.Errorf("%s: motivo %q; quiero %q", tipo, p.Motivo, quiero)
		}
	}
	r := dominio.Resumir([]dominio.ProductoEvaluado{
		{ProductoID: 1, Motivo: dominio.MotivoPrecioLibre},
		{ProductoID: 2, Motivo: dominio.MotivoSinCosto},
		{ProductoID: 3, Participa: true}, // nuevo
		{ProductoID: 4, Participa: true}, // sigue adentro
	}, map[int64]dominio.FilaParticipante{4: {ID: 1, ProductoID: 4, Participa: true, Participo: true}})
	if r.Total != 4 || r.Participan != 1 || r.ParaSumar != 1 || len(r.PorMotivo) != 2 ||
		r.PorMotivo[dominio.MotivoPrecioLibre] != 1 || r.PorMotivo[dominio.MotivoSinCosto] != 1 {
		t.Errorf("resumen = %+v", r)
	}
}
