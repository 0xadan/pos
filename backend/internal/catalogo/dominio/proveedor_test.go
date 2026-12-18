// PROVEEDOR (7.2, RF-66): nombre obligatorio (1–100), CUIT opcional con
// dígito verificador, días de visita en texto libre (criterio 19 de
// 01-analisis.md); se aceptan guiones y se guarda sin ellos (resolución 6);
// topes de texto de 0002 (teléfono 40, contacto 100, días de visita 100,
// notas 500). Precondición de HU-20 ('Distribuidora Sur'). T-PC1-05 (b).
package dominio_test

import (
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
)

// HU-20: 'Distribuidora Sur' con CUIT con guiones y los textos recortados.
func TestValidarProveedor_DistribuidoraSur_HU20(t *testing.T) {
	d, err := dominio.ValidarProveedor(dominio.DatosProveedor{
		Nombre:     "  Distribuidora Sur ",
		CUIT:       ptr("30-71234567-1"),
		Telefono:   ptr(" 011 4567-8900 "),
		Contacto:   ptr("Marcelo"),
		DiasVisita: ptr("martes y viernes"),
		Notas:      ptr("Trae lácteos y fiambres."),
	})
	if err != nil {
		t.Fatalf("ValidarProveedor = %v", err)
	}
	if d.Nombre != "Distribuidora Sur" {
		t.Errorf("Nombre = %q; quiero recortado", d.Nombre)
	}
	if d.CUIT == nil || *d.CUIT != "30712345671" {
		t.Errorf("CUIT = %v; quiero 30712345671 sin guiones (resolución 6)", d.CUIT)
	}
	if d.Telefono == nil || *d.Telefono != "011 4567-8900" {
		t.Errorf("Telefono = %v; quiero recortado", d.Telefono)
	}
	if d.DiasVisita == nil || *d.DiasVisita != "martes y viernes" {
		t.Errorf("DiasVisita = %v", d.DiasVisita)
	}
}

// Criterio 19: todo menos el nombre es opcional; en blanco queda nil (NULL).
func TestValidarProveedor_OpcionalesEnBlanco(t *testing.T) {
	d, err := dominio.ValidarProveedor(dominio.DatosProveedor{
		Nombre:     "Distribuidora Sur",
		CUIT:       ptr("   "),
		Telefono:   ptr(""),
		Contacto:   ptr(" "),
		DiasVisita: ptr(""),
		Notas:      ptr("  "),
	})
	if err != nil {
		t.Fatalf("ValidarProveedor = %v", err)
	}
	if d.CUIT != nil || d.Telefono != nil || d.Contacto != nil || d.DiasVisita != nil || d.Notas != nil {
		t.Errorf("opcionales en blanco = %+v; quiero todos nil", d)
	}
	if _, err := dominio.ValidarProveedor(dominio.DatosProveedor{Nombre: "Solo nombre"}); err != nil {
		t.Errorf("proveedor solo con nombre = %v; quiero nil", err)
	}
}

// RF-66 criterio 19 y topes de 0002: rechazos con datos_invalidos. Los
// topes son en caracteres (una ñ cuenta como una).
func TestValidarProveedor_Rechazos_RF66(t *testing.T) {
	ok := func(f func(*dominio.DatosProveedor)) dominio.DatosProveedor {
		d := dominio.DatosProveedor{Nombre: "Distribuidora Sur"}
		f(&d)
		return d
	}
	validos := []struct {
		nombre string
		d      dominio.DatosProveedor
	}{
		{"nombre de 100", ok(func(d *dominio.DatosProveedor) { d.Nombre = strings.Repeat("ñ", 100) })},
		{"teléfono de 40", ok(func(d *dominio.DatosProveedor) { d.Telefono = ptr(strings.Repeat("ñ", 40)) })},
		{"contacto de 100", ok(func(d *dominio.DatosProveedor) { d.Contacto = ptr(strings.Repeat("ñ", 100)) })},
		{"días de visita de 100", ok(func(d *dominio.DatosProveedor) { d.DiasVisita = ptr(strings.Repeat("ñ", 100)) })},
		{"notas de 500", ok(func(d *dominio.DatosProveedor) { d.Notas = ptr(strings.Repeat("ñ", 500)) })},
		{"CUIT sin guiones", ok(func(d *dominio.DatosProveedor) { d.CUIT = ptr("33693450239") })},
		{"CUIT con prefijo raro (no se validan prefijos)", ok(func(d *dominio.DatosProveedor) { d.CUIT = ptr("99-12345678-1") })},
	}
	for _, c := range validos {
		t.Run("acepta "+c.nombre, func(t *testing.T) {
			if _, err := dominio.ValidarProveedor(c.d); err != nil {
				t.Errorf("ValidarProveedor = %v; quiero nil", err)
			}
		})
	}
	invalidos := []struct {
		nombre string
		d      dominio.DatosProveedor
	}{
		{"sin nombre", ok(func(d *dominio.DatosProveedor) { d.Nombre = "  " })},
		{"nombre de 101", ok(func(d *dominio.DatosProveedor) { d.Nombre = strings.Repeat("a", 101) })},
		{"teléfono de 41", ok(func(d *dominio.DatosProveedor) { d.Telefono = ptr(strings.Repeat("1", 41)) })},
		{"contacto de 101", ok(func(d *dominio.DatosProveedor) { d.Contacto = ptr(strings.Repeat("a", 101)) })},
		{"días de visita de 101", ok(func(d *dominio.DatosProveedor) { d.DiasVisita = ptr(strings.Repeat("a", 101)) })},
		{"notas de 501", ok(func(d *dominio.DatosProveedor) { d.Notas = ptr(strings.Repeat("a", 501)) })},
		{"CUIT con dígito verificador mal", ok(func(d *dominio.DatosProveedor) { d.CUIT = ptr("30-71234567-2") })},
		{"CUIT corto", ok(func(d *dominio.DatosProveedor) { d.CUIT = ptr("3071234567") })},
		{"CUIT con letras", ok(func(d *dominio.DatosProveedor) { d.CUIT = ptr("30-7123456A-1") })},
	}
	for _, c := range invalidos {
		t.Run("rechaza "+c.nombre, func(t *testing.T) {
			_, err := dominio.ValidarProveedor(c.d)
			quiereCodigo(t, err, "datos_invalidos")
		})
	}
}

// 7.2 PRODUCTO.proveedor_id: opcional; si viene, es un id positivo.
func TestValidarProducto_ProveedorID_RF66(t *testing.T) {
	d := normal()
	d.ProveedorID = nil
	if _, err := dominio.ValidarProducto(d); err != nil {
		t.Errorf("sin proveedor = %v; quiero nil", err)
	}
	d.ProveedorID = ptr(int64(3))
	if got, err := dominio.ValidarProducto(d); err != nil || got.ProveedorID == nil || *got.ProveedorID != 3 {
		t.Errorf("con proveedor 3 = %+v, %v; quiero el 3", got.ProveedorID, err)
	}
	for _, malo := range []int64{0, -1} {
		d.ProveedorID = ptr(malo)
		_, err := dominio.ValidarProducto(d)
		quiereCodigo(t, err, "datos_invalidos")
	}
}

// RF-92 7.2 (T-PC6-20): preferencia de impuestos del proveedor. nil = valores
// por defecto en el alta (el servicio los completa); si viene, se valida.
func TestValidarProveedor_Impuestos(t *testing.T) {
	base := dominio.DatosProveedor{Nombre: "Distribuidora Sur"}

	sin, err := dominio.ValidarProveedor(base)
	if err != nil || sin.Impuestos != nil {
		t.Errorf("sin preferencia = %+v, %v; quiero nil sin error", sin.Impuestos, err)
	}

	buena := base
	buena.Impuestos = &dominio.PreferenciaImpuestos{CostoSinImpuestos: true, IVAPB: 1050, OtrosPB: 300}
	d, err := dominio.ValidarProveedor(buena)
	if err != nil || d.Impuestos == nil || *d.Impuestos != *buena.Impuestos {
		t.Errorf("preferencia válida = %+v, %v", d.Impuestos, err)
	}

	for nombre, p := range map[string]dominio.PreferenciaImpuestos{
		"IVA 27 %":    {IVAPB: 2700},
		"otros 10001": {IVAPB: 2100, OtrosPB: 10001},
		"otros -1":    {IVAPB: 2100, OtrosPB: -1},
	} {
		m := base
		m.Impuestos = &p
		var e *dominio.Error
		if _, err := dominio.ValidarProveedor(m); !errors.As(err, &e) || e.Codigo != dominio.CodigoDatosInvalidos {
			t.Errorf("%s: err = %v; quiero datos_invalidos", nombre, err)
		}
	}
}
