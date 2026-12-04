// Correcciones de la revisión F4 de T-PC1-13 (ronda 1) en la búsqueda de la
// caja: el corte de filas no deja referencias afuera y B no mira
// CODIGO_BARRA (punto 2), candidatos con la misma condición de vendible que
// el detalle (punto 4) y `codigo` solo de unidad (punto 6). RF-01, RF-34,
// RNF-01. T-PC1-13.
package servicio_test

import (
	"testing"

	"pos/backend/internal/catalogo/dominio"
)

// RF-01 RNF-01 (punto 2): con más de 5.000 códigos que empiezan igual, una
// referencia que ordena después de todos los códigos igual entra, y primera
// por nombre. B no trae los productos que solo coinciden por CODIGO_BARRA.
func TestBuscarProductos_ReferenciaNoQuedaAfuera_RF01(t *testing.T) {
	e := nuevoEntorno(t, true)
	sembrarMasivo(t, e.base, 60, 5100) // códigos 7790000000000…7790000005099 (60 productos)
	ref := e.normal("Aaa con referencia", nil, ptr("7799999"), 1000)

	r := e.buscar(t, dominio.BusquedaArticulo, "779")
	if len(r.Filas) != 50 || !r.HayMas || r.Filas[0].ProductoID != ref.ID {
		t.Errorf("A 779: %d filas hayMas=%v primero=%d; quiero 50 true y la referencia %d primera",
			len(r.Filas), r.HayMas, r.Filas[0].ProductoID, ref.ID)
	}
	quiereIDs(t, "B 779", e.buscar(t, dominio.BusquedaReferencia, "779"), ref.ID)
	quiereIDs(t, "B 7790000000001 (solo código de barras)", e.buscar(t, dominio.BusquedaReferencia, "7790000000001"))

	r = e.buscar(t, dominio.BusquedaArticulo, "7799999")
	quiereIDs(t, "A referencia exacta", r, ref.ID)
	if r.Filas[0].CodigoExacto {
		t.Errorf("A referencia exacta = %+v; una referencia no es codigo_exacto", r.Filas[0])
	}
}

// RF-01 (punto 4): un producto activo con la categoría o el rubro dados de
// baja (por SQL: el servicio no lo permite) no aparece ni por nombre, ni por
// referencia, ni por código.
func TestBuscarProductos_SoloVendibles_RF01(t *testing.T) {
	e := nuevoEntorno(t, true)
	ctx := conCaja(t)
	rubro, err := e.svc.CrearRubro(ctx, "Bazar")
	if err != nil {
		t.Fatal(err)
	}
	catA, err := e.svc.CrearCategoria(ctx, dominio.DatosCategoria{RubroID: rubro.ID, Nombre: "Vasos"})
	if err != nil {
		t.Fatal(err)
	}
	otroRubro, err := e.svc.CrearRubro(ctx, "Jardín")
	if err != nil {
		t.Fatal(err)
	}
	catB, err := e.svc.CrearCategoria(ctx, dominio.DatosCategoria{RubroID: otroRubro.ID, Nombre: "Macetas"})
	if err != nil {
		t.Fatal(err)
	}
	crear := func(nombre, ref, cod string, cat int64) {
		t.Helper()
		p := e.crear(dominio.DatosProducto{Referencia: ptr(ref), Nombre: nombre, CategoriaID: cat,
			Tipo: dominio.TipoNormal, PrecioVentaCentavos: centavos(1000)})
		e.codigoPack(p.ID, cod, 1, nil)
	}
	crear("Vasito bazarito", "5551", "7795550000001", catA.ID)
	// 50 vasitos vendibles: con el de la categoría de baja serían 51 y
	// prendería «hay más» si los candidatos no filtraran igual que el detalle.
	for i := range 50 {
		e.normal("Vasito vendible "+string(rune('A'+i/26))+string(rune('a'+i%26)), nil, nil, 1000)
	}
	crear("Maceta jardinera", "5552", "7795550000002", catB.ID)

	// Antes de la baja aparecen.
	if r := e.buscar(t, dominio.BusquedaArticulo, "555"); len(r.Filas) != 2 {
		t.Fatalf("antes de la baja: %d filas; quiero 2", len(r.Filas))
	}
	const baja = "2026-12-03T12:00:00.000Z"
	if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE categoria SET deleted_at = ? WHERE id = ?", baja, catA.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE rubro SET deleted_at = ? WHERE id = ?", baja, otroRubro.ID); err != nil {
		t.Fatal(err)
	}
	if r := e.buscar(t, dominio.BusquedaNombre, "vasito"); len(r.Filas) != 50 || r.HayMas {
		t.Errorf("vasito después de la baja: %d filas hayMas=%v; quiero 50 false", len(r.Filas), r.HayMas)
	}
	for _, c := range []struct {
		tipo  dominio.TipoBusqueda
		texto string
	}{
		{dominio.BusquedaNombre, "bazarito"}, {dominio.BusquedaNombre, "jardinera"},
		{dominio.BusquedaReferencia, "5551"}, {dominio.BusquedaReferencia, "555"},
		{dominio.BusquedaArticulo, "7795550000001"}, {dominio.BusquedaArticulo, "7795550000002"},
		{dominio.BusquedaArticulo, "555"}, {dominio.BusquedaArticulo, "779555"},
	} {
		quiereIDs(t, string(c.tipo)+" "+c.texto, e.buscar(t, c.tipo, c.texto))
	}
}

// RF-34 (punto 6): sin coincidencia exacta, `codigo` es solo un código de
// unidad; con solo códigos de pack, nil. El pack exacto sigue saliendo como pack.
func TestBuscarProductos_CodigoSoloDeUnidad_RF34(t *testing.T) {
	e := nuevoEntorno(t, true)
	soloPack := e.normal("Gaseosa solo pack", nil, nil, 100_000)
	e.codigoPack(soloPack.ID, "7791111000028", 6, ptr(int64(500_000)))
	ambos := e.normal("Gaseosa unidad y pack", nil, nil, 90_000)
	e.codigoPack(ambos.ID, "7792222000011", 12, ptr(int64(900_000))) // pack, ordena antes
	e.codigoPack(ambos.ID, "7792222000099", 1, nil)

	r := e.buscar(t, dominio.BusquedaNombre, "gaseosa")
	sp := fila(t, r, soloPack.ID)
	if sp.Codigo != nil || sp.CodigoExacto || sp.UnidadesPorPack != 1 || sp.PrecioPackCentavos != nil {
		t.Errorf("solo pack por nombre = %+v (código %s); quiero código nil y la unidad", sp, txt(sp.Codigo))
	}
	am := fila(t, r, ambos.ID)
	if txt(am.Codigo) != "7792222000099" || am.UnidadesPorPack != 1 || am.PrecioPackCentavos != nil {
		t.Errorf("unidad y pack por nombre = %+v (código %s); quiero el de unidad", am, txt(am.Codigo))
	}
	// Prefijo de código (no exacto): igual, solo unidad.
	r = e.buscar(t, dominio.BusquedaArticulo, "7791111")
	if f := fila(t, r, soloPack.ID); f.Codigo != nil || f.CodigoExacto {
		t.Errorf("solo pack por prefijo = %+v; quiero código nil", f)
	}
	// Exacto del pack: sale el pack.
	r = e.buscar(t, dominio.BusquedaArticulo, "7791111000028")
	if f := fila(t, r, soloPack.ID); !f.CodigoExacto || txt(f.Codigo) != "7791111000028" || f.UnidadesPorPack != 6 {
		t.Errorf("pack exacto = %+v", f)
	}
}
