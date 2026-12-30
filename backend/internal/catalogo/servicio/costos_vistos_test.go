// RF-42, RN-17 (T-AND2-02): el costo visto en un mayorista queda como cotización y nunca toca el costo del producto.
package servicio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
)

func visto(clave string, prov, producto, unidades int64, pack int64) servicio.CostoVisto {
	return servicio.CostoVisto{ClaveSolicitud: clave, ProveedorID: prov, ProductoID: producto, UnidadesPorPack: unidades,
		PrecioPack: *centavos(pack)}
}

func TestCostoVisto_RepetirNoDuplicaNiAlOtroDia_RF42(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov, yerba := e.proveedor("Maxiconsumo"), e.yerbaConCosto()
	c, nueva, err := e.svc.GuardarCostoVisto(conCaja(t), visto("v-1", prov, yerba.ID, 12, 2_640_000))
	if err != nil || !nueva || len(c.Items) != 1 || c.Items[0].CostoUnitarioCentavos != 220_000 || !c.CostoVisto {
		t.Fatalf("= %+v, nueva %v, %v", c, nueva, err)
	}
	if c.PreciosConIVA == nil || !*c.PreciosConIVA {
		t.Error("lo que se escribe es el precio final")
	}
	// La respuesta se perdió y se repite pasada la medianoche.
	e.reloj.Avanzar(24 * time.Hour)
	otra, nueva, err := e.svc.GuardarCostoVisto(conCaja(t), visto("v-1", prov, yerba.ID, 12, 2_640_000))
	if err != nil || nueva || otra.ID != c.ID || otra.VigenciaDesde != c.VigenciaDesde {
		t.Fatalf("repetido = %+v, nueva %v, %v", otra, nueva, err)
	}
	if _, _, err := e.svc.GuardarCostoVisto(conCaja(t), visto("v-1", prov, yerba.ID, 12, 2_650_000)); !errors.Is(err, dominio.ErrClaveRepetida) {
		t.Errorf("misma clave con otro precio = %v; quiero clave_repetida", err)
	}
	if n := e.contar("SELECT count(*) FROM lista_proveedor_item"); n != 1 {
		t.Errorf("cotizaciones = %d; quiero 1", n)
	}
}

func TestCostoVisto_NoEsUnaListaCargada_RF17(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov, soloVisto, yerba := e.proveedor("Maxiconsumo"), e.proveedor("Vital"), e.yerbaConCosto()
	e.cargar(pedidoLista("c-1", "tok-1", prov, "2026-11-01", itemLista(yerba.ID, "Y1", 1, 250_000)))
	for clave, p := range map[string]int64{"v-1": prov, "v-2": soloVisto} {
		if _, _, err := e.svc.GuardarCostoVisto(conCaja(t), visto(clave, p, yerba.ID, 12, 2_640_000)); err != nil {
			t.Fatal(err)
		}
	}
	l, err := e.svc.ListasCargadas(t.Context())
	if err != nil || len(l) != 1 || l[0].ListaToken != "tok-1" {
		t.Fatalf("listas cargadas = %+v, %v; quiero solo la lista", l, err)
	}
	cs, err := e.svc.CompararListas(t.Context(), servicio.FiltroComparacion{ProductoID: yerba.ID})
	if err != nil || len(cs) != 1 || len(cs[0].Cotizaciones) != 2 {
		t.Fatalf("comparación = %+v, %v", cs, err)
	}
	for _, k := range cs[0].Cotizaciones {
		if !k.CostoVisto || k.CostoUnitarioCentavos != 220_000 || k.Estimado {
			t.Errorf("%s = %+v; quiero el costo visto, que es más nuevo que la lista", k.ProveedorNombre, k)
		}
	}
}

func TestCostoVisto_Rechazos(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov, yerba, jamon := e.proveedor("Maxiconsumo"), e.yerbaConCosto(), e.crear(e.jamon())
	for nombre, v := range map[string]servicio.CostoVisto{
		"sin clave":             visto("", prov, yerba.ID, 12, 2_640_000),
		"sin proveedor":         visto("v-1", 0, yerba.ID, 12, 2_640_000),
		"sin unidades":          visto("v-1", prov, yerba.ID, 0, 2_640_000),
		"sin precio":            visto("v-1", prov, yerba.ID, 12, 0),
		"unidades negativas":    visto("v-1", prov, yerba.ID, -12, 2_640_000),
		"precio negativo":       visto("v-1", prov, yerba.ID, 12, -2_640_000),
		"menos de un centavo":   visto("v-1", prov, yerba.ID, 9999, 1),
		"un pesable por pack":   visto("v-1", prov, jamon.ID, 6, 2_640_000),
		"un genérico":           visto("v-1", prov, e.generico("04"), 1, 100_000),
		"un producto que no es": visto("v-1", prov, 99_999, 12, 2_640_000),
	} {
		_, _, err := e.svc.GuardarCostoVisto(conCaja(t), v)
		var de *dominio.Error
		if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
			t.Errorf("%s = %v; quiero datos_invalidos", nombre, err)
		}
	}
	if n := e.contar("SELECT count(*) FROM lista_proveedor_carga"); n != 0 {
		t.Errorf("los rechazos dejaron %d cargas", n)
	}
	// Por kilo sí.
	if _, _, err := e.svc.GuardarCostoVisto(conCaja(t), visto("v-2", prov, jamon.ID, 1, 920_000)); err != nil {
		t.Error(err)
	}
}
