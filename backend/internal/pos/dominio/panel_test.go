// RF-28, RF-59, RF-63, HU-02, RNF-07, RNF-12: armado puro y determinista del
// panel lateral derecho (Más usados + pestañas dinámicas por categoría con
// prioridad Fiambrería → Panadería → Verdulería → alfabético, Alt+1..Alt+5 y
// orden interno PRECIO_LIBRE por código luego PESABLE por PLU). Plan T-PC1-12.
package dominio_test

import (
	"testing"

	"pos/backend/internal/pos/dominio"
)

func ptrStr(s string) *string { return &s }

func genPanel(id int64, cod, nombre string, catID int64, catNombre string, rubroID int64, rubroNombre string) dominio.ProductoPanel {
	return dominio.ProductoPanel{
		ProductoID:      id,
		Nombre:          nombre,
		Tipo:            "PRECIO_LIBRE",
		CodigoGenerico:  ptrStr(cod),
		CategoriaID:     catID,
		CategoriaNombre: catNombre,
		RubroID:         rubroID,
		RubroNombre:     rubroNombre,
		Activo:          true,
	}
}

func pesablePanel(id, plu int64, nombre string, precioKg int64, catID int64, catNombre string, rubroID int64, rubroNombre string) dominio.ProductoPanel {
	return dominio.ProductoPanel{
		ProductoID:       id,
		Nombre:           nombre,
		Tipo:             "PESABLE",
		PLU:              ptrID(plu),
		PrecioKgCentavos: ptrCentavos(precioKg),
		CategoriaID:      catID,
		CategoriaNombre:  catNombre,
		RubroID:          rubroID,
		RubroNombre:      rubroNombre,
		Activo:           true,
	}
}

func normalPanel(id int64, nombre string, precio int64, activo bool) dominio.ProductoPanel {
	return dominio.ProductoPanel{
		ProductoID:          id,
		Nombre:              nombre,
		Tipo:                "NORMAL",
		PrecioVentaCentavos: ptrCentavos(precio),
		CategoriaID:         1,
		CategoriaNombre:     "General",
		RubroID:             1,
		RubroNombre:         "Almacén",
		Activo:              activo,
	}
}

// RF-28, RF-59, RF-63, HU-02, RNF-07, RNF-12: orden de Más usados, prioridad de
// pestañas dinámicas, > 5 pestañas (Alt+1..Alt+5 y resto por clic), catálogo
// sin pesables excluyendo General vacía, y orden interno por código / PLU.
func TestArmarPanelLateral_PestanasYOrden_RF63(t *testing.T) {
	t.Run("Más usados en orden de posicion con inactivos y NORMAL, >5 pestañas y orden interno", func(t *testing.T) {
		hielo := normalPanel(50, "Hielo 2 kg", 100_000, true)
		hielo.Posicion = 1
		baja := normalPanel(51, "Jugo sin stock", 80_000, false)
		baja.Posicion = 2
		jamonMU := pesablePanel(10, 101, "Jamón cocido", 1_200_000, 3, "Fiambrería", 2, "Fiambrería")
		jamonMU.Posicion = 3
		panMU := genPanel(2, "02", "Pan", 4, "Panadería", 3, "Panadería")
		panMU.Posicion = 4

		// Entran desordenados a propósito para probar que ArmarPanelLateral respeta Posicion.
		masUsados := []dominio.ProductoPanel{panMU, baja, jamonMU, hielo}

		productos := []dominio.ProductoPanel{
			// Categorías adicionales (> 5 pestañas en total) en orden mezclado:
			pesablePanel(30, 350, "Pollo arrollado", 900_000, 8, "Rotisería", 1, "Almacén"),
			genPanel(31, "07", "Rotisería libre", 8, "Rotisería", 1, "Almacén"),
			pesablePanel(32, 310, "Aceitunas negras", 650_000, 6, "Bebidas y Copetín", 1, "Almacén"),
			genPanel(5, "05", "Huevos", 2, "Almacén", 1, "Almacén"),
			genPanel(6, "06", "Oferta", 2, "Almacén", 1, "Almacén"),
			// Categoría General con NORMAL o inactivos: debe quedar excluida de pestañas.
			normalPanel(99, "Coca-Cola 2.25L", 150_000, true),
			{ProductoID: 98, Nombre: "Queso de baja", Tipo: "PESABLE", PLU: ptrID(199), PrecioKgCentavos: ptrCentavos(500_000),
				CategoriaID: 9, CategoriaNombre: "Temporada", RubroID: 1, RubroNombre: "Almacén", Activo: false},
			// Verdulería, Panadería y Fiambrería con pesables desordenados por PLU:
			pesablePanel(20, 305, "Tomate redondo", 250_000, 5, "Verdulería", 4, "Verdulería"),
			genPanel(4, "04", "Verdulería", 5, "Verdulería", 4, "Verdulería"),
			genPanel(3, "03", "Facturas", 4, "Panadería", 3, "Panadería"),
			genPanel(2, "02", "Pan", 4, "Panadería", 3, "Panadería"),
			pesablePanel(12, 120, "Salame milán", 1_500_000, 3, "Fiambrería", 2, "Fiambrería"),
			pesablePanel(10, 101, "Jamón cocido", 1_200_000, 3, "Fiambrería", 2, "Fiambrería"),
			genPanel(1, "01", "Fiambres", 3, "Fiambrería", 2, "Fiambrería"),
		}

		panel := dominio.ArmarPanelLateral(7, masUsados, productos)

		if panel.TurnoID != 7 {
			t.Errorf("TurnoID = %d; quiero 7", panel.TurnoID)
		}
		if len(panel.MasUsados) != 4 {
			t.Fatalf("MasUsados = %d; quiero 4", len(panel.MasUsados))
		}
		wantMU := []int64{50, 51, 10, 2}
		for i, id := range wantMU {
			if panel.MasUsados[i].ProductoID != id || panel.MasUsados[i].Posicion != i+1 {
				t.Errorf("MasUsados[%d] = %+v; quiero producto_id=%d posicion=%d", i, panel.MasUsados[i], id, i+1)
			}
		}
		if panel.MasUsados[1].Activo {
			t.Errorf("el producto dado de baja en Más usados debe conservar Activo=false")
		}
		if panel.MasUsados[0].PrecioVentaCentavos == nil || *panel.MasUsados[0].PrecioVentaCentavos != 100_000 {
			t.Errorf("NORMAL en Más usados debe conservar PrecioVentaCentavos=100000: %+v", panel.MasUsados[0])
		}

		// 6 categorías activas (> 5 pestañas contando Más usados en Alt+1):
		// Fiambrería (Alt+2), Panadería (Alt+3), Verdulería (Alt+4),
		// Almacén (Alt+5), Bebidas y Copetín (nil), Rotisería (nil).
		wantCats := []struct {
			nombre string
			atajo  string
		}{
			{"Fiambrería", "Alt+2"},
			{"Panadería", "Alt+3"},
			{"Verdulería", "Alt+4"},
			{"Almacén", "Alt+5"},
			{"Bebidas y Copetín", ""},
			{"Rotisería", ""},
		}
		if len(panel.Categorias) != len(wantCats) {
			t.Fatalf("Categorias = %d; quiero %d (%+v)", len(panel.Categorias), len(wantCats), panel.Categorias)
		}
		for i, w := range wantCats {
			c := panel.Categorias[i]
			if c.CategoriaNombre != w.nombre {
				t.Errorf("Categorias[%d].Nombre = %q; quiero %q", i, c.CategoriaNombre, w.nombre)
			}
			if w.atajo == "" {
				if c.Atajo != nil {
					t.Errorf("Categorias[%d] (%s) Atajo = %q; quiero nil (> Alt+5 solo clic)", i, c.CategoriaNombre, *c.Atajo)
				}
			} else if c.Atajo == nil || *c.Atajo != w.atajo {
				t.Errorf("Categorias[%d] (%s) Atajo = %v; quiero %q", i, c.CategoriaNombre, c.Atajo, w.atajo)
			}
		}

		// Orden interno en Fiambrería: PRECIO_LIBRE ("01") primero, luego PESABLE por PLU (101, 120).
		fiam := panel.Categorias[0].Productos
		if len(fiam) != 3 || fiam[0].ProductoID != 1 || fiam[1].ProductoID != 10 || fiam[2].ProductoID != 12 {
			t.Errorf("orden en Fiambrería = %+v; quiero [01(1), 101(10), 120(12)]", fiam)
		}
		// Orden interno en Rotisería: 07 (PRECIO_LIBRE) antes que PLU 350 (PESABLE).
		rot := panel.Categorias[5].Productos
		if len(rot) != 2 || rot[0].ProductoID != 31 || rot[1].ProductoID != 30 {
			t.Errorf("orden en Rotisería = %+v; quiero [07(31), 350(30)]", rot)
		}
	})

	t.Run("catálogo vacío de pesables: solo genéricos 01–06 y excluye General vacía", func(t *testing.T) {
		productos := []dominio.ProductoPanel{
			genPanel(6, "06", "Oferta", 2, "Almacén", 1, "Almacén"),
			genPanel(5, "05", "Huevos", 2, "Almacén", 1, "Almacén"),
			genPanel(4, "04", "Verdulería", 5, "Verdulería", 4, "Verdulería"),
			genPanel(3, "03", "Facturas", 4, "Panadería", 3, "Panadería"),
			genPanel(2, "02", "Pan", 4, "Panadería", 3, "Panadería"),
			genPanel(1, "01", "Fiambres", 3, "Fiambrería", 2, "Fiambrería"),
			normalPanel(10, "Coca-Cola 2.25L", 150_000, true),
		}
		panel := dominio.ArmarPanelLateral(1, nil, productos)
		if panel.MasUsados == nil || len(panel.MasUsados) != 0 {
			t.Errorf("MasUsados = %v; quiero slice no nulo vacío", panel.MasUsados)
		}
		wantOrden := []string{"Fiambrería", "Panadería", "Verdulería", "Almacén"}
		if len(panel.Categorias) != len(wantOrden) {
			t.Fatalf("Categorias = %d; quiero %d", len(panel.Categorias), len(wantOrden))
		}
		for i, nom := range wantOrden {
			if panel.Categorias[i].CategoriaNombre != nom {
				t.Errorf("Categorias[%d] = %q; quiero %q", i, panel.Categorias[i].CategoriaNombre, nom)
			}
		}
		// Panadería tiene 02 antes que 03.
		pan := panel.Categorias[1].Productos
		if len(pan) != 2 || *pan[0].CodigoGenerico != "02" || *pan[1].CodigoGenerico != "03" {
			t.Errorf("Panadería = %+v; quiero [02, 03]", pan)
		}
	})

	t.Run("desempate alfabético case-insensitive por categoria_id", func(t *testing.T) {
		productos := []dominio.ProductoPanel{
			pesablePanel(2, 200, "Zeta", 100_000, 12, "lácteos", 1, "Almacén"),
			pesablePanel(1, 201, "Alfa", 100_000, 10, "Lácteos", 1, "Almacén"),
			pesablePanel(3, 202, "Bife", 100_000, 11, "carnes", 1, "Almacén"),
		}
		panel := dominio.ArmarPanelLateral(1, nil, productos)
		if len(panel.Categorias) != 3 {
			t.Fatalf("len = %d; quiero 3", len(panel.Categorias))
		}
		if panel.Categorias[0].CategoriaID != 11 || panel.Categorias[1].CategoriaID != 10 || panel.Categorias[2].CategoriaID != 12 {
			t.Errorf("desempate = [%d, %d, %d]; quiero [11(carnes), 10(Lácteos), 12(lácteos)]",
				panel.Categorias[0].CategoriaID, panel.Categorias[1].CategoriaID, panel.Categorias[2].CategoriaID)
		}
	})
}
