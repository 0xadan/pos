// Filtros nuevos de la lista de productos (texto, rubro, marca sin distinguir
// mayúsculas, proveedor; en Y con los actuales) y códigos de un producto,
// para la pantalla #/productos. RF-12, RF-13. T-PC1-20 (C).
package servicio_test

import (
	"errors"
	"slices"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
)

func ids(t *testing.T, e *entorno, f servicio.FiltroProductos) []int64 {
	t.Helper()
	l, err := e.svc.Productos(conCaja(t), f)
	if err != nil {
		t.Fatalf("Productos(%+v): %v", f, err)
	}
	out := []int64{}
	for _, p := range l {
		out = append(out, p.ID)
	}
	return out
}

// RF-12, RF-13: texto, rubro, marca y proveedor, combinables en Y.
func TestProductos_FiltrosNuevos_RF13(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov, err := e.svc.CrearProveedor(conCaja(t), dominio.DatosProveedor{Nombre: "Distribuidora Sur"})
	if err != nil {
		t.Fatal(err)
	}
	y := e.crear(e.yerba("5001"))
	j := e.crear(e.jamon())
	g := e.yerba("6002")
	g.Nombre, g.Marca, g.ProveedorID = "Galletitas de agua", ptr("Terrabusi"), &prov.ID
	gal := e.crear(g)
	if _, err := e.svc.AgregarCodigo(conCaja(t), gal.ID, "7790040000015", dominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		nombre string
		f      servicio.FiltroProductos
		quiero []int64
	}{
		{"texto en el nombre, sin mayúsculas", servicio.FiltroProductos{Texto: "PLAYADITO 1"}, []int64{y.ID}},
		{"texto en la referencia", servicio.FiltroProductos{Texto: "6002"}, []int64{gal.ID}},
		{"texto = código de barras", servicio.FiltroProductos{Texto: "7790040000015"}, []int64{gal.ID}},
		{"rubro", servicio.FiltroProductos{RubroID: e.rubro("Fiambrería"), Tipo: dominio.TipoPesable}, []int64{j.ID}},
		{"marca sin distinguir mayúsculas", servicio.FiltroProductos{Marca: " terrabusi "}, []int64{gal.ID}},
		{"proveedor", servicio.FiltroProductos{ProveedorID: prov.ID}, []int64{gal.ID}},
		{"rubro y marca en Y", servicio.FiltroProductos{RubroID: e.rubro("Almacén"), Marca: "playadito"}, []int64{y.ID}},
		{"rubro y marca sin coincidencias", servicio.FiltroProductos{RubroID: e.rubro("Fiambrería"), Marca: "playadito"}, []int64{}},
		{"categoría y texto en Y", servicio.FiltroProductos{CategoriaID: e.categoria("Almacén", "General"), Texto: "galle"}, []int64{gal.ID}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := ids(t, e, c.f); !slices.Equal(got, c.quiero) {
				t.Errorf("ids = %v; quiero %v", got, c.quiero)
			}
		})
	}
}

// RF-12: códigos del producto con su pack, en orden de código; no existe → ErrNoExiste.
func TestCodigosDeProducto_RF12(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.crear(e.yerba("5001"))
	for _, c := range []struct {
		cod string
		d   dominio.DatosCodigoBarra
	}{
		{"7790387000013", dominio.DatosCodigoBarra{UnidadesPorPack: 1}},
		{"17790387000010", dominio.DatosCodigoBarra{UnidadesPorPack: 6, PrecioPackCentavos: centavos(2_500_000)}},
	} {
		if _, err := e.svc.AgregarCodigo(conCaja(t), y.ID, c.cod, c.d); err != nil {
			t.Fatal(err)
		}
	}
	cs, err := e.svc.CodigosProducto(conCaja(t), y.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 2 || cs[0].Codigo != "17790387000010" || cs[0].UnidadesPorPack != 6 ||
		cs[0].PrecioPackCentavos == nil || *cs[0].PrecioPackCentavos != 2_500_000 || cs[1].Codigo != "7790387000013" {
		t.Errorf("códigos = %+v", cs)
	}
	if _, err := e.svc.CodigosProducto(conCaja(t), 9999); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("producto inexistente: err = %v; quiero ErrNoExiste", err)
	}
}
