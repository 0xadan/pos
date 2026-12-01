// RUBRO y CATEGORIA (RF-54 parte PC-1: solo ABM). Criterio 20 y resolución 9
// de 02-plan.md: nombres únicos sin distinguir mayúsculas, pero sí acentos;
// resolución 13: margen objetivo hasta 1.000.000 pb (RN-17). T-PC1-05 (a).
package dominio_test

import (
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
)

// Resolución 9: se ignoran mayúsculas (también las acentuadas), no los acentos.
func TestMismoNombre_Resolucion9(t *testing.T) {
	casos := []struct {
		a, b  string
		mismo bool
	}{
		{"Almacén", "Almacén", true},
		{"Almacén", "almacén", true},
		{"Almacén", "ALMACÉN", true}, // É/é: fuera de ASCII (NOCASE no alcanza)
		{"Panadería", "PANADERÍA", true},
		{"Ñoquis", "ñoquis", true},
		{"Almacen", "Almacén", false}, // el acento distingue
		{"Panaderia", "Panadería", false},
		{"General", "Generales", false},
	}
	for _, c := range casos {
		if got := dominio.MismoNombre(c.a, c.b); got != c.mismo {
			t.Errorf("MismoNombre(%q, %q) = %v; quiero %v", c.a, c.b, got, c.mismo)
		}
		if got := dominio.MismoNombre(c.b, c.a); got != c.mismo {
			t.Errorf("MismoNombre(%q, %q) = %v; quiero %v (simétrico)", c.b, c.a, got, c.mismo)
		}
		if got := dominio.ClaveNombre(c.a) == dominio.ClaveNombre(c.b); got != c.mismo {
			t.Errorf("ClaveNombre(%q) == ClaveNombre(%q) = %v; quiero %v", c.a, c.b, got, c.mismo)
		}
	}
	if dominio.ClaveNombre("  Lácteos \t") != dominio.ClaveNombre("LÁCTEOS") {
		t.Errorf("ClaveNombre no normalizó espacios/mayúsculas con acento")
	}
	if dominio.ClaveNombre("s") != dominio.ClaveNombre("\u017f") || dominio.ClaveNombre("k") != dominio.ClaveNombre("\u212a") {
		t.Errorf("ClaveNombre difiere de strings.EqualFold en plegado Unicode")
	}
}

// Plan: nombres de 1 a 100 caracteres, recortados.
func TestValidarNombre(t *testing.T) {
	got, err := dominio.ValidarNombre("  Bebidas \t")
	if err != nil || got != "Bebidas" {
		t.Errorf("ValidarNombre = %q, %v; quiero \"Bebidas\", nil", got, err)
	}
	if _, err := dominio.ValidarNombre(strings.Repeat("í", 100)); err != nil {
		t.Errorf("100 caracteres con acento: %v; quiero nil", err)
	}
	for _, malo := range []string{"", "   ", strings.Repeat("a", 101)} {
		_, err := dominio.ValidarNombre(malo)
		quiereCodigo(t, err, "datos_invalidos")
	}
}

// RN-17 resolución 13: margen objetivo de 0 a 1.000.000 pb; rubro obligatorio.
func TestValidarCategoria(t *testing.T) {
	ok := dominio.DatosCategoria{RubroID: 1, Nombre: " Gaseosas ", MargenObjetivoPB: 3500}
	got, err := dominio.ValidarCategoria(ok)
	if err != nil {
		t.Fatalf("ValidarCategoria = %v; quiero nil", err)
	}
	if got.Nombre != "Gaseosas" || got.MargenObjetivoPB != 3500 || got.RubroID != 1 {
		t.Errorf("ValidarCategoria = %+v; quiero el nombre recortado y lo demás igual", got)
	}
	for _, m := range []int64{0, 1_000_000} {
		d := ok
		d.MargenObjetivoPB = dineroPB(m)
		if _, err := dominio.ValidarCategoria(d); err != nil {
			t.Errorf("margen %d: %v; quiero nil", m, err)
		}
	}
	malos := []struct {
		nombre string
		f      func(*dominio.DatosCategoria)
	}{
		{"margen negativo", func(d *dominio.DatosCategoria) { d.MargenObjetivoPB = -1 }},
		{"margen 1.000.001", func(d *dominio.DatosCategoria) { d.MargenObjetivoPB = 1_000_001 }},
		{"sin rubro", func(d *dominio.DatosCategoria) { d.RubroID = 0 }},
		{"nombre vacío", func(d *dominio.DatosCategoria) { d.Nombre = " " }},
		{"nombre de 101", func(d *dominio.DatosCategoria) { d.Nombre = strings.Repeat("x", 101) }},
	}
	for _, c := range malos {
		t.Run(c.nombre, func(t *testing.T) {
			d := ok
			c.f(&d)
			_, err := dominio.ValidarCategoria(d)
			quiereCodigo(t, err, "datos_invalidos")
		})
	}
}
