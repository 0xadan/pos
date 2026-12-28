package dominio

import (
	"testing"
	"time"
)

func ofertaDeGrupo(tipo TipoOferta) Oferta {
	it := func(id int64, nombre string) ItemOferta {
		return ItemOferta{ProductoID: id, Nombre: nombre, Rol: RolItem, CantidadMilesimas: 1000, TipoProducto: TipoProductoNormal,
			PrecioNormalCentavos: 200_000, CostoCentavos: 120_000, CostoReal: true, CodigoBarras: "7790895000997", ContenidoMilesimas: 1500, UnidadContenido: "ML"}
	}
	desde := time.Date(2026, 12, 26, 3, 0, 0, 0, time.UTC)
	return Oferta{Titulo: "Gaseosas", Tipo: tipo, PrecioCentavos: 350_000, CantidadMinima: 2, VigenciaDesde: desde, VigenciaHasta: desde.AddDate(0, 0, 7),
		Grupo: GrupoOferta{ID: 4, Nombre: "Coca-Cola 1,5 L"}, Items: []ItemOferta{it(1, "Común"), it(2, "Zero"), it(3, "Light")}}
}

// RF-14, RF-93, RN-25, RF-16 (propuesta 0144): un grupo vale, se evalúa y se anuncia como un producto.
func TestOfertaDeGrupo(t *testing.T) {
	o := ofertaDeGrupo(TipoCantidad)
	if err := o.Validar(); err != nil {
		t.Fatal(err)
	}
	ev, err := Evaluar(o)
	if err != nil {
		t.Fatal(err)
	}
	if ev.PrecioNormalCentavos != 400_000 || ev.CostoTotalCentavos != 240_000 || ev.MargenCentavos != 110_000 {
		t.Errorf("evaluación %+v; quiero la de 2 unidades de un producto", ev)
	}
	p, err := ArmarPartes(EntradaPartes{OfertaID: 1, Oferta: o, Estado: EstadoOfertaActiva, Ahora: o.VigenciaDesde, Zona: time.UTC})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Productos) != 1 || p.Productos[0].Nombre != "Coca-Cola 1,5 L" || p.Productos[0].CodigoBarras != nil || *p.AhorroCentavos != 50_000 {
		t.Errorf("cartel %+v", p)
	}
	if o.Tipo = TipoCombo; o.Validar() == nil {
		t.Error("un combo de grupo tendría que rechazarse")
	}
	o = ofertaDeGrupo(TipoCantidad)
	if o.Grupo = (GrupoOferta{}); o.Validar() == nil {
		t.Error("sin grupo, tres productos en una por cantidad tendrían que rechazarse")
	}
}
