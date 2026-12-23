// RF-92, RN-21: cambios en la lista de impuestos de compra.
package servicio_test

import (
	"slices"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/registro"
)

func (e *entorno) reemplazarImpuestos(l ...servicio.EntradaImpuestoCompra) []dominio.ImpuestoCompra {
	e.t.Helper()
	c := servicio.NuevaConfigImpuestosCompra(e.svc, pinQueMueve{func() {}})
	out, err := c.Reemplazar(conCaja(e.t), l, registro.Secreto("1234"))
	if err != nil {
		e.t.Fatalf("Reemplazar: %v", err)
	}
	var otros []dominio.ImpuestoCompra
	for _, i := range out {
		if !i.EsIVA {
			otros = append(otros, i)
		}
	}
	return otros
}

// conImpuesto crea la yerba con costo sin impuestos $1.000 más el impuesto: costo final dado.
func (e *entorno) conImpuesto(id, final int64) dominio.Producto {
	d := e.yerba("7790387000013")
	d.CostoNetoCentavos, d.CostoImpuestosIDs, d.CostoCentavos = centavos(100_000), []int64{id}, *centavos(final)
	return e.crear(d)
}

// M8: cambiar el porcentaje conserva el costo y saca el tilde; editar después el nombre no toca el costo.
// Cambiar solo el nombre no destilda.
func TestImpuestos_CambiarPorcentajeSacaElTilde(t *testing.T) {
	e := armar(t, duenoConPIN, append(servicio.Acciones(), auditoria.AccionConfiguracionCambiada))
	viejo := e.reemplazarImpuestos(servicio.EntradaImpuestoCompra{Nombre: "IIBB", PB: 300})[0]
	p := e.conImpuesto(viejo.ID, 103_000)

	renombrado := e.reemplazarImpuestos(servicio.EntradaImpuestoCompra{ID: &viejo.ID, Nombre: "Ingresos brutos", PB: 300})[0]
	if renombrado.ID != viejo.ID || !slices.Equal(e.producto(p.ID).CostoImpuestosIDs, []int64{viejo.ID}) {
		t.Fatalf("renombrar destildó: impuesto %+v, producto %+v", renombrado, e.producto(p.ID))
	}

	nuevo := e.reemplazarImpuestos(servicio.EntradaImpuestoCompra{ID: &viejo.ID, Nombre: "Ingresos brutos", PB: 500})
	if len(nuevo) != 1 || nuevo[0].ID == viejo.ID || nuevo[0].PB != 500 || nuevo[0].Nombre != "Ingresos brutos" {
		t.Fatalf("lista = %+v; quiero el impuesto dado de alta de nuevo al 5 %%", nuevo)
	}
	got := e.producto(p.ID)
	if got.CostoCentavos != 103_000 || got.CostoNetoCentavos != nil || got.CostoImpuestosIDs != nil {
		t.Fatalf("producto = costo %d, neto %v, impuestos %v; quiero 103000 sin desglose",
			got.CostoCentavos, got.CostoNetoCentavos, got.CostoImpuestosIDs)
	}
	d := datosDe(got)
	d.Nombre = "Yerba suave 1 kg"
	d.CostoNetoCentavos, d.CostoImpuestosIDs = got.CostoNetoCentavos, got.CostoImpuestosIDs
	editado, err := e.svc.ModificarProducto(conCaja(t), p.ID, d)
	if err != nil || editado.CostoCentavos != 103_000 {
		t.Fatalf("editar el nombre = costo %d, %v; quiero 103000", editado.CostoCentavos, err)
	}
}

// B2: intercambiar los nombres de dos impuestos no choca con el nombre único.
func TestImpuestos_IntercambiarNombres(t *testing.T) {
	e := armar(t, duenoConPIN, append(servicio.Acciones(), auditoria.AccionConfiguracionCambiada))
	l := e.reemplazarImpuestos(
		servicio.EntradaImpuestoCompra{Nombre: "IIBB", PB: 300},
		servicio.EntradaImpuestoCompra{Nombre: "Flete", PB: 500})
	out := e.reemplazarImpuestos(
		servicio.EntradaImpuestoCompra{ID: &l[0].ID, Nombre: "Flete", PB: 300},
		servicio.EntradaImpuestoCompra{ID: &l[1].ID, Nombre: "IIBB", PB: 500})
	if len(out) != 2 || out[0].ID != l[0].ID || out[0].Nombre != "Flete" || out[1].ID != l[1].ID || out[1].Nombre != "IIBB" {
		t.Errorf("lista = %+v", out)
	}
}
