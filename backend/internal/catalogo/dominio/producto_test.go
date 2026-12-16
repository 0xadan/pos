// Reglas de PRODUCTO por tipo (criterios 4, 5, 6, 16, 18 y 22 de
// 01-analisis.md; resolución 13 de 02-plan.md), formato de referencia y
// rangos reservados (RN-20), límites de nombre y marca (plan, "Reglas del
// servicio"). 7.2 PRODUCTO. RF-59 (genéricos 01–09), HU-02 (PLU 101 Jamón
// cocido $12.000/kg). T-PC1-05 (a).
package dominio_test

import (
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// normal, libre y pesable devuelven datos válidos de cada tipo.
func normal() dominio.DatosProducto {
	return dominio.DatosProducto{
		Referencia:          ptr("7790387000013"),
		Nombre:              "Yerba Playadito 1 kg",
		Marca:               ptr("Playadito"),
		CategoriaID:         1,
		Tipo:                dominio.TipoNormal,
		CostoCentavos:       0,
		PrecioVentaCentavos: centavos(450000),
	}
}

func libre() dominio.DatosProducto {
	return dominio.DatosProducto{
		Nombre:           "Pan",
		CategoriaID:      1,
		Tipo:             dominio.TipoPrecioLibre,
		CodigoGenerico:   ptr("02"),
		MargenEstimadoPB: pb(3000),
	}
}

// HU-02: PLU 101 Jamón cocido a $12.000/kg.
func pesable() dominio.DatosProducto {
	return dominio.DatosProducto{
		Nombre:           "Jamón cocido",
		CategoriaID:      1,
		Tipo:             dominio.TipoPesable,
		PLU:              ptr(int64(101)),
		PrecioKgCentavos: centavos(1_200_000),
	}
}

func TestTipos_ValoresDe72(t *testing.T) {
	if dominio.TipoNormal != "NORMAL" || dominio.TipoPrecioLibre != "PRECIO_LIBRE" || dominio.TipoPesable != "PESABLE" {
		t.Errorf("tipos = %q %q %q; quiero NORMAL, PRECIO_LIBRE, PESABLE (7.2)",
			dominio.TipoNormal, dominio.TipoPrecioLibre, dominio.TipoPesable)
	}
}

// RN-20 criterios 4 y 5: referencia de 1 a 20 dígitos ASCII, fuera de
// 01–09 (genéricos) y 100–399 (PLU). Los rangos son por cantidad de dígitos:
// "099" y "0100" no chocan con nada.
func TestValidarReferencia_RN20(t *testing.T) {
	casos := []struct {
		ref string
		ok  bool
	}{
		{"1", true},
		{"9", true},
		{"00", true},
		{"10", true},
		{"99", true},
		{"099", true},
		{"400", true},
		{"999", true},
		{"0100", true},
		{"3990", true},
		{"7790387000013", true},
		{"12345678901234567890", true},
		{"01", false},
		{"05", false},
		{"09", false},
		{"100", false},
		{"101", false},
		{"250", false},
		{"399", false},
		{"", false},
		{"123456789012345678901", false},
		{"12a", false},
		{" 123", false},
		{"123 ", false},
		{"-5", false},
		{"1.5", false},
		{"１２", false}, // dígitos de ancho completo
		{"٣", false},  // dígito árabe-índico
	}
	for _, c := range casos {
		t.Run(c.ref, func(t *testing.T) {
			err := dominio.ValidarReferencia(c.ref)
			if c.ok && err != nil {
				t.Errorf("ValidarReferencia(%q) = %v; quiero nil", c.ref, err)
			}
			if !c.ok {
				quiereCodigo(t, err, "datos_invalidos")
			}
		})
	}
}

// Criterios 6 y 16, RN-17, resolución 13: reglas por tipo.
func TestValidarProducto_ReglasPorTipo(t *testing.T) {
	con := func(base func() dominio.DatosProducto, f func(*dominio.DatosProducto)) dominio.DatosProducto {
		d := base()
		f(&d)
		return d
	}
	validos := []struct {
		nombre string
		d      dominio.DatosProducto
	}{
		{"NORMAL", normal()},
		{"NORMAL a $0 (criterio 6)", con(normal, func(d *dominio.DatosProducto) { d.PrecioVentaCentavos = centavos(0) })},
		{"NORMAL sin referencia (opcional)", con(normal, func(d *dominio.DatosProducto) { d.Referencia = nil })},
		{"NORMAL sin marca", con(normal, func(d *dominio.DatosProducto) { d.Marca = nil })},
		{"NORMAL con margen", con(normal, func(d *dominio.DatosProducto) { d.MargenEstimadoPB = pb(2500) })},
		{"NORMAL con costo", con(normal, func(d *dominio.DatosProducto) { d.CostoCentavos = 300000 })},
		{"margen 0", con(normal, func(d *dominio.DatosProducto) { d.MargenEstimadoPB = pb(0) })},
		{"margen tope 1.000.000", con(normal, func(d *dominio.DatosProducto) { d.MargenEstimadoPB = pb(1_000_000) })},
		{"PRECIO_LIBRE 02", libre()},
		{"PRECIO_LIBRE 09", con(libre, func(d *dominio.DatosProducto) { d.CodigoGenerico = ptr("09") })},
		{"PRECIO_LIBRE 01", con(libre, func(d *dominio.DatosProducto) { d.CodigoGenerico = ptr("01") })},
		{"PESABLE PLU 101", pesable()},
		{"PESABLE PLU 100", con(pesable, func(d *dominio.DatosProducto) { d.PLU = ptr(int64(100)) })},
		{"PESABLE PLU 399", con(pesable, func(d *dominio.DatosProducto) { d.PLU = ptr(int64(399)) })},
		{"PESABLE con referencia", con(pesable, func(d *dominio.DatosProducto) { d.Referencia = ptr("2000123") })},
	}
	for _, c := range validos {
		t.Run("válido "+c.nombre, func(t *testing.T) {
			if _, err := dominio.ValidarProducto(c.d); err != nil {
				t.Errorf("ValidarProducto = %v; quiero nil", err)
			}
		})
	}

	invalidos := []struct {
		nombre string
		d      dominio.DatosProducto
	}{
		{"tipo vacío", con(normal, func(d *dominio.DatosProducto) { d.Tipo = "" })},
		{"tipo desconocido", con(normal, func(d *dominio.DatosProducto) { d.Tipo = "OTRO" })},
		{"tipo en minúsculas", con(normal, func(d *dominio.DatosProducto) { d.Tipo = "normal" })},
		{"NORMAL sin precio", con(normal, func(d *dominio.DatosProducto) { d.PrecioVentaCentavos = nil })},
		{"NORMAL con genérico", con(normal, func(d *dominio.DatosProducto) { d.CodigoGenerico = ptr("07") })},
		{"NORMAL con PLU", con(normal, func(d *dominio.DatosProducto) { d.PLU = ptr(int64(150)) })},
		{"NORMAL con precio/kg", con(normal, func(d *dominio.DatosProducto) { d.PrecioKgCentavos = centavos(100) })},
		{"NORMAL con referencia 05", con(normal, func(d *dominio.DatosProducto) { d.Referencia = ptr("05") })},
		{"NORMAL con referencia 101", con(normal, func(d *dominio.DatosProducto) { d.Referencia = ptr("101") })},
		{"PRECIO_LIBRE sin genérico", con(libre, func(d *dominio.DatosProducto) { d.CodigoGenerico = nil })},
		{"PRECIO_LIBRE con precio", con(libre, func(d *dominio.DatosProducto) { d.PrecioVentaCentavos = centavos(1000) })},
		{"PRECIO_LIBRE con precio 0", con(libre, func(d *dominio.DatosProducto) { d.PrecioVentaCentavos = centavos(0) })},
		{"PRECIO_LIBRE con precio/kg", con(libre, func(d *dominio.DatosProducto) { d.PrecioKgCentavos = centavos(1000) })},
		{"PRECIO_LIBRE con PLU", con(libre, func(d *dominio.DatosProducto) { d.PLU = ptr(int64(150)) })},
		{"PRECIO_LIBRE sin margen (criterio 16)", con(libre, func(d *dominio.DatosProducto) { d.MargenEstimadoPB = nil })},
		{"genérico 00", con(libre, func(d *dominio.DatosProducto) { d.CodigoGenerico = ptr("00") })},
		{"genérico 10", con(libre, func(d *dominio.DatosProducto) { d.CodigoGenerico = ptr("10") })},
		{"genérico 2", con(libre, func(d *dominio.DatosProducto) { d.CodigoGenerico = ptr("2") })},
		{"genérico 002", con(libre, func(d *dominio.DatosProducto) { d.CodigoGenerico = ptr("002") })},
		{"genérico 0a", con(libre, func(d *dominio.DatosProducto) { d.CodigoGenerico = ptr("0a") })},
		{"PESABLE sin PLU", con(pesable, func(d *dominio.DatosProducto) { d.PLU = nil })},
		{"PESABLE PLU 99", con(pesable, func(d *dominio.DatosProducto) { d.PLU = ptr(int64(99)) })},
		{"PESABLE PLU 400", con(pesable, func(d *dominio.DatosProducto) { d.PLU = ptr(int64(400)) })},
		{"PESABLE PLU negativo", con(pesable, func(d *dominio.DatosProducto) { d.PLU = ptr(int64(-101)) })},
		{"PESABLE sin precio/kg", con(pesable, func(d *dominio.DatosProducto) { d.PrecioKgCentavos = nil })},
		{"PESABLE con precio por unidad", con(pesable, func(d *dominio.DatosProducto) { d.PrecioVentaCentavos = centavos(1000) })},
		{"PESABLE con genérico", con(pesable, func(d *dominio.DatosProducto) { d.CodigoGenerico = ptr("07") })},
		{"costo negativo", con(normal, func(d *dominio.DatosProducto) { d.CostoCentavos = -1 })},
		{"precio negativo", con(normal, func(d *dominio.DatosProducto) { d.PrecioVentaCentavos = centavos(-1) })},
		{"precio/kg negativo", con(pesable, func(d *dominio.DatosProducto) { d.PrecioKgCentavos = centavos(-1) })},
		{"margen negativo", con(normal, func(d *dominio.DatosProducto) { d.MargenEstimadoPB = pb(-1) })},
		{"margen 1.000.001", con(libre, func(d *dominio.DatosProducto) { d.MargenEstimadoPB = pb(1_000_001) })},
		{"sin categoría", con(normal, func(d *dominio.DatosProducto) { d.CategoriaID = 0 })},
		{"categoría negativa", con(normal, func(d *dominio.DatosProducto) { d.CategoriaID = -1 })},
	}
	for _, c := range invalidos {
		t.Run("inválido "+c.nombre, func(t *testing.T) {
			_, err := dominio.ValidarProducto(c.d)
			quiereCodigo(t, err, "datos_invalidos")
		})
	}
}

// Plan "Reglas del servicio": nombre 1–100 caracteres y marca hasta 60
// (en runas: los acentos cuentan uno), recortados (criterio 22).
func TestValidarProducto_NombreYMarca(t *testing.T) {
	t.Run("recorta nombre y marca", func(t *testing.T) {
		d := normal()
		d.Nombre = "  Jamón cocido  "
		d.Marca = ptr("\tPaladini ")
		got, err := dominio.ValidarProducto(d)
		if err != nil {
			t.Fatal(err)
		}
		if got.Nombre != "Jamón cocido" {
			t.Errorf("Nombre = %q; quiero recortado", got.Nombre)
		}
		if got.Marca == nil || *got.Marca != "Paladini" {
			t.Errorf("Marca = %v; quiero \"Paladini\"", got.Marca)
		}
	})
	t.Run("marca en blanco queda vacía", func(t *testing.T) {
		d := normal()
		d.Marca = ptr("   ")
		got, err := dominio.ValidarProducto(d)
		if err != nil {
			t.Fatal(err)
		}
		if got.Marca != nil && *got.Marca != "" {
			t.Errorf("Marca = %q; quiero nil o vacía", *got.Marca)
		}
	})
	t.Run("no toca precios ni códigos", func(t *testing.T) {
		got, err := dominio.ValidarProducto(pesable())
		if err != nil {
			t.Fatal(err)
		}
		if got.PLU == nil || *got.PLU != 101 || got.PrecioKgCentavos == nil || *got.PrecioKgCentavos != 1_200_000 {
			t.Errorf("ValidarProducto cambió PLU o precio/kg: %+v", got)
		}
	})

	limites := []struct {
		nombre string
		f      func(*dominio.DatosProducto)
		ok     bool
	}{
		{"nombre de 1", func(d *dominio.DatosProducto) { d.Nombre = "X" }, true},
		{"nombre de 100 con ñ", func(d *dominio.DatosProducto) { d.Nombre = strings.Repeat("ñ", 100) }, true},
		{"nombre de 101", func(d *dominio.DatosProducto) { d.Nombre = strings.Repeat("a", 101) }, false},
		{"nombre vacío", func(d *dominio.DatosProducto) { d.Nombre = "" }, false},
		{"nombre en blanco", func(d *dominio.DatosProducto) { d.Nombre = "   " }, false},
		{"marca de 60 con acentos", func(d *dominio.DatosProducto) { d.Marca = ptr(strings.Repeat("é", 60)) }, true},
		{"marca de 61", func(d *dominio.DatosProducto) { d.Marca = ptr(strings.Repeat("a", 61)) }, false},
	}
	for _, c := range limites {
		t.Run(c.nombre, func(t *testing.T) {
			d := normal()
			c.f(&d)
			_, err := dominio.ValidarProducto(d)
			if c.ok && err != nil {
				t.Errorf("err = %v; quiero nil", err)
			}
			if !c.ok {
				quiereCodigo(t, err, "datos_invalidos")
			}
		})
	}
}

// Criterio 18: el cambio de tipo se valida contra el tipo nuevo. Un NORMAL
// que pasa a PESABLE tiene que dejar el precio por unidad (queda NULL).
func TestValidarProducto_CambioDeTipo(t *testing.T) {
	d := normal()
	d.Tipo = dominio.TipoPesable
	d.PLU = ptr(int64(102))
	d.PrecioKgCentavos = centavos(900000)
	if _, err := dominio.ValidarProducto(d); codigo(err) != "datos_invalidos" {
		t.Errorf("PESABLE con el precio por unidad del NORMAL: err = %v; quiero datos_invalidos", err)
	}
	d.PrecioVentaCentavos = nil
	if _, err := dominio.ValidarProducto(d); err != nil {
		t.Errorf("PESABLE sin precio por unidad: err = %v; quiero nil", err)
	}
}

// RNF-12, RF-49: tope máximo de importes ($100.000.000 = 10_000_000_000 centavos)
// en costo, precio de venta y precio por kilo. T-PC1-06.
func TestValidarProducto_TopeMaximoImportes(t *testing.T) {
	tope := dinero.MaxImporteCentavos
	if tope != 10_000_000_000 {
		t.Fatalf("MaxImporteCentavos = %d; quiero 10_000_000_000", tope)
	}

	validos := []struct {
		nombre string
		armar  func() dominio.DatosProducto
	}{
		{"costo en el tope", func() dominio.DatosProducto {
			d := normal()
			d.CostoCentavos = tope
			return d
		}},
		{"precio venta en el tope", func() dominio.DatosProducto {
			d := normal()
			d.PrecioVentaCentavos = centavos(int64(tope))
			return d
		}},
		{"precio/kg en el tope", func() dominio.DatosProducto {
			d := pesable()
			d.PrecioKgCentavos = centavos(int64(tope))
			return d
		}},
	}
	for _, c := range validos {
		t.Run("acepta "+c.nombre, func(t *testing.T) {
			if _, err := dominio.ValidarProducto(c.armar()); err != nil {
				t.Errorf("ValidarProducto(%s) = %v; quiero nil", c.nombre, err)
			}
		})
	}

	invalidos := []struct {
		nombre string
		armar  func() dominio.DatosProducto
	}{
		{"costo supera tope", func() dominio.DatosProducto {
			d := normal()
			d.CostoCentavos = tope + 1
			return d
		}},
		{"precio venta supera tope", func() dominio.DatosProducto {
			d := normal()
			d.PrecioVentaCentavos = centavos(int64(tope) + 1)
			return d
		}},
		{"precio/kg supera tope", func() dominio.DatosProducto {
			d := pesable()
			d.PrecioKgCentavos = centavos(int64(tope) + 1)
			return d
		}},
	}
	for _, c := range invalidos {
		t.Run("rechaza "+c.nombre, func(t *testing.T) {
			_, err := dominio.ValidarProducto(c.armar())
			quiereCodigo(t, err, "datos_invalidos")
		})
	}
}

// RF-36, 7.2 (PRODUCTO.nota_vencimiento): texto libre de 1 a 120 letras.
// Se recorta; vacío o solo espacios = sin nota (nil); sin caracteres de control.
func TestValidarNotaVencimiento(t *testing.T) {
	_ = dominio.Producto{}.NotaVencimiento // campo *string en la entidad
	var _ *string = dominio.Producto{}.NotaVencimiento

	ok := []struct {
		nombre, entra string
		quiero        *string
	}{
		{"nota normal", "Vence 20/1, 6 unidades", ptr("Vence 20/1, 6 unidades")},
		{"se recorta", "  vence 20/1  ", ptr("vence 20/1")},
		{"vacía borra", "", nil},
		{"solo espacios borra", "   \t ", nil},
		{"120 runas con acentos", strings.Repeat("é", 120), ptr(strings.Repeat("é", 120))},
		{"1 letra", "x", ptr("x")},
	}
	for _, c := range ok {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.ValidarNotaVencimiento(&c.entra)
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			switch {
			case c.quiero == nil && got != nil:
				t.Errorf("got %q; quiero nil", *got)
			case c.quiero != nil && (got == nil || *got != *c.quiero):
				t.Errorf("got %v; quiero %q", got, *c.quiero)
			}
		})
	}
	t.Run("nil entra, nil sale", func(t *testing.T) {
		got, err := dominio.ValidarNotaVencimiento(nil)
		if err != nil || got != nil {
			t.Errorf("= %v, %v; quiero nil, nil", got, err)
		}
	})

	mal := map[string]string{
		"121 runas":      strings.Repeat("é", 121),
		"salto de línea": "Vence 20/1\nsegunda línea",
		"nulo":           "Vence\x00 20/1",
		"tabulación":     "Vence\t20/1",
	}
	for nombre, entra := range mal {
		t.Run("inválida "+nombre, func(t *testing.T) {
			got, err := dominio.ValidarNotaVencimiento(&entra)
			if err == nil {
				t.Fatalf("aceptó %q", entra)
			}
			if got != nil {
				t.Errorf("devolvió %q junto con el error", *got)
			}
			var e *dominio.Error
			if !errors.As(err, &e) || e.Codigo != dominio.CodigoDatosInvalidos {
				t.Errorf("error = %v; quiero código datos_invalidos", err)
			}
		})
	}
	t.Run("mensaje del largo", func(t *testing.T) {
		largo := strings.Repeat("a", 121)
		_, err := dominio.ValidarNotaVencimiento(&largo)
		var e *dominio.Error
		if !errors.As(err, &e) || e.Mensaje != "La nota de vencimiento puede tener hasta 120 letras." {
			t.Errorf("error = %v", err)
		}
	})
}
