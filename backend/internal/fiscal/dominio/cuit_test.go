package dominio

import (
	"errors"
	"strings"
	"testing"
)

func ptr(n int) *int { return &n }

// RF-09 (administrar CUITs: punto de venta, categoría y datos fiscales).
func TestValidarDatosFiscales_RF09(t *testing.T) {
	ok := DatosFiscalesCuit{
		Domicilio:         "Av. Corrientes 1234, CABA",
		InicioActividades: "2019-03-01",
		IIBB:              "901-123456-7",
		PuntoVenta:        ptr(3),
		Categoria:         "C",
	}
	con := func(f func(*DatosFiscalesCuit)) DatosFiscalesCuit {
		d := ok
		f(&d)
		return d
	}
	casos := []struct {
		nombre string
		datos  DatosFiscalesCuit
		valido bool
	}{
		{"completos", ok, true},
		{"todo vacío (sin cargar)", DatosFiscalesCuit{}, true},
		{"punto de venta 0", con(func(d *DatosFiscalesCuit) { d.PuntoVenta = ptr(0) }), false},
		{"punto de venta 1", con(func(d *DatosFiscalesCuit) { d.PuntoVenta = ptr(1) }), true},
		{"punto de venta 99999", con(func(d *DatosFiscalesCuit) { d.PuntoVenta = ptr(99999) }), true},
		{"punto de venta 100000", con(func(d *DatosFiscalesCuit) { d.PuntoVenta = ptr(100000) }), false},
		{"punto de venta negativo", con(func(d *DatosFiscalesCuit) { d.PuntoVenta = ptr(-1) }), false},
		{"categoría A", con(func(d *DatosFiscalesCuit) { d.Categoria = "A" }), true},
		{"categoría K", con(func(d *DatosFiscalesCuit) { d.Categoria = "K" }), true},
		{"categoría L", con(func(d *DatosFiscalesCuit) { d.Categoria = "L" }), false},
		{"categoría minúscula", con(func(d *DatosFiscalesCuit) { d.Categoria = "c" }), false},
		{"categoría de dos letras", con(func(d *DatosFiscalesCuit) { d.Categoria = "AB" }), false},
		{"domicilio de 150", con(func(d *DatosFiscalesCuit) { d.Domicilio = strings.Repeat("a", 150) }), true},
		{"domicilio de 151", con(func(d *DatosFiscalesCuit) { d.Domicilio = strings.Repeat("a", 151) }), false},
		{"IIBB de 30", con(func(d *DatosFiscalesCuit) { d.IIBB = strings.Repeat("9", 30) }), true},
		{"IIBB de 31", con(func(d *DatosFiscalesCuit) { d.IIBB = strings.Repeat("9", 31) }), false},
		{"inicio de actividades con formato argentino", con(func(d *DatosFiscalesCuit) { d.InicioActividades = "01/03/2019" }), false},
		{"inicio de actividades inexistente", con(func(d *DatosFiscalesCuit) { d.InicioActividades = "2019-02-30" }), false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := c.datos.Validar()
			if c.valido && err != nil {
				t.Fatalf("Validar() = %v; se esperaba nil", err)
			}
			if !c.valido {
				var de *Error
				if !errors.As(err, &de) || de.Codigo != CodigoDatosInvalidos {
					t.Fatalf("Validar() = %v; se esperaba un *Error datos_invalidos", err)
				}
			}
		})
	}
}
