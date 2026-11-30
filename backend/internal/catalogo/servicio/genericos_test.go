// Genéricos de precio libre (RF-59, RN-17, RN-20): carga inicial 01–06 y
// edición por API (sin PIN hasta T-PC1-24, criterio 10). Resolución 4: un
// genérico se puede dar de baja y su código queda libre. Precondición de
// HU-01 (genérico 02 Pan). T-PC1-05 (a).
package servicio_test

import (
	"fmt"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
)

// RF-59: la lista de PRECIO_LIBRE trae los seis iniciales con su margen.
func TestGenericos_Iniciales_RF59(t *testing.T) {
	e := nuevoEntorno(t, true)
	lista, err := e.svc.Productos(t.Context(), servicio.FiltroProductos{Tipo: dominio.TipoPrecioLibre})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range lista {
		if p.Tipo != dominio.TipoPrecioLibre {
			t.Errorf("el filtro trajo un %s", p.Tipo)
		}
		if p.CodigoGenerico == nil || p.MargenEstimadoPB == nil {
			t.Errorf("genérico sin código o margen: %+v", p)
			continue
		}
		if *p.MargenEstimadoPB != 3000 || p.CostoReal || p.CostoCentavos != 0 || p.PrecioVentaCentavos != nil {
			t.Errorf("genérico %s: margen %d, costo %d real=%v, precio %v", *p.CodigoGenerico,
				*p.MargenEstimadoPB, p.CostoCentavos, p.CostoReal, p.PrecioVentaCentavos)
		}
		got = append(got, *p.CodigoGenerico+" "+p.Nombre)
	}
	quiero := []string{"01 Fiambres", "02 Pan", "03 Facturas", "04 Verdulería", "05 Huevos", "06 Oferta"}
	if fmt.Sprint(got) != fmt.Sprint(quiero) {
		t.Errorf("genéricos = %v; quiero %v", got, quiero)
	}

	// HU-01: el 02 es Pan, de Panadería.
	pan, err := e.svc.Producto(t.Context(), e.generico("02"))
	if err != nil {
		t.Fatal(err)
	}
	if pan.Nombre != "Pan" || pan.CategoriaID != e.categoria("Panadería", "Panadería") || !pan.Activo {
		t.Errorf("genérico 02 = %+v; quiero Pan en Panadería, activo", pan)
	}
}

// RF-59 RN-17: el genérico se edita por API (nombre, margen, código) sin PIN
// y sin historial (el margen no es precio ni costo).
func TestGenericos_Edicion_RF59(t *testing.T) {
	e := nuevoEntorno(t, true)
	id := e.generico("02")
	p, _ := e.svc.Producto(t.Context(), id)
	d := datosDe(p)
	d.Nombre = "Pan francés"
	d.MargenEstimadoPB = pb(3500)
	m, err := e.svc.ModificarProducto(t.Context(), id, d)
	if err != nil {
		t.Fatal(err)
	}
	if m.Nombre != "Pan francés" || *m.MargenEstimadoPB != 3500 {
		t.Errorf("genérico editado = %+v", m)
	}
	if h, a := e.historial(id), e.auditoria(id); len(h) != 0 || len(a) != 0 {
		t.Errorf("editar nombre y margen dejó historial %+v / auditoría %+v", h, a)
	}

	// Margen obligatorio en PRECIO_LIBRE (criterio 16).
	d = datosDe(m)
	d.MargenEstimadoPB = nil
	_, err = e.svc.ModificarProducto(t.Context(), id, d)
	quiereCodigo(t, err, "datos_invalidos")

	// Pasar el 06 al 07 (libre) deja el 06 libre.
	oferta := e.generico("06")
	o, _ := e.svc.Producto(t.Context(), oferta)
	d = datosDe(o)
	d.CodigoGenerico = ptr("07")
	if _, err := e.svc.ModificarProducto(t.Context(), oferta, d); err != nil {
		t.Fatalf("06 → 07: %v", err)
	}
	nuevo := dominio.DatosProducto{Nombre: "Promo del día", CategoriaID: e.categoria("Almacén", "Almacén"),
		Tipo: dominio.TipoPrecioLibre, CodigoGenerico: ptr("06"), MargenEstimadoPB: pb(2000)}
	if _, err := e.svc.CrearProducto(t.Context(), nuevo); err != nil {
		t.Errorf("06 libre después de mover la Oferta: %v", err)
	}
	// Y pasar otro al 07 ocupado choca.
	f, _ := e.svc.Producto(t.Context(), e.generico("03"))
	d = datosDe(f)
	d.CodigoGenerico = ptr("07")
	_, err = e.svc.ModificarProducto(t.Context(), f.ID, d)
	quiereCodigo(t, err, "codigo_generico_repetido")
}

// Resolución 4: baja del genérico 05; el código queda libre para otro.
func TestGenericos_BajaLiberaCodigo_Resolucion4(t *testing.T) {
	e := nuevoEntorno(t, true)
	huevos := e.generico("05")
	if err := e.svc.BajaProducto(t.Context(), huevos); err != nil {
		t.Fatalf("baja del genérico 05: %v", err)
	}
	d := dominio.DatosProducto{Nombre: "Huevos de campo", CategoriaID: e.categoria("Almacén", "Almacén"),
		Tipo: dominio.TipoPrecioLibre, CodigoGenerico: ptr("05"), MargenEstimadoPB: pb(2500)}
	if _, err := e.svc.CrearProducto(t.Context(), d); err != nil {
		t.Errorf("05 con el inicial de baja: %v", err)
	}
	quiereCodigo(t, e.svc.ReactivarProducto(t.Context(), huevos), "codigo_generico_repetido")
}
