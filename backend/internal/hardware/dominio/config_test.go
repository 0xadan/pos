// RF-39 RNF-05 11.1: configuración de la impresora (columnas 42 o 48 según el
// memory switch de la TM-T20II; pin del cajón 2 o 5 según el cajón) y datos
// del comercio para el encabezado. Por defecto {48, 2}. Los datos del
// comercio no pueden traer caracteres de control (irían crudos a la
// impresora). T-PC1-17.
package dominio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/hardware/dominio"
)

// RF-39 RNF-05
func TestConfigImpresora_Validacion(t *testing.T) {
	if got, want := dominio.ConfigImpresoraPorDefecto(), (dominio.ConfigImpresora{Columnas: 48, CajonPin: 2}); got != want {
		t.Errorf("ConfigImpresoraPorDefecto() = %+v; quiero %+v", got, want)
	}

	casos := []struct {
		nombre string
		cfg    dominio.ConfigImpresora
		err    error
	}{
		{"48 y pin 2", dominio.ConfigImpresora{Columnas: 48, CajonPin: 2}, nil},
		{"42 y pin 5", dominio.ConfigImpresora{Columnas: 42, CajonPin: 5}, nil},
		{"42 y pin 2", dominio.ConfigImpresora{Columnas: 42, CajonPin: 2}, nil},
		{"columnas 0", dominio.ConfigImpresora{Columnas: 0, CajonPin: 2}, dominio.ErrColumnasInvalidas},
		{"columnas 40", dominio.ConfigImpresora{Columnas: 40, CajonPin: 2}, dominio.ErrColumnasInvalidas},
		{"columnas 64", dominio.ConfigImpresora{Columnas: 64, CajonPin: 2}, dominio.ErrColumnasInvalidas},
		{"columnas negativas", dominio.ConfigImpresora{Columnas: -48, CajonPin: 2}, dominio.ErrColumnasInvalidas},
		{"pin 0", dominio.ConfigImpresora{Columnas: 48, CajonPin: 0}, dominio.ErrPinCajonInvalido},
		{"pin 1", dominio.ConfigImpresora{Columnas: 48, CajonPin: 1}, dominio.ErrPinCajonInvalido},
		{"pin 3", dominio.ConfigImpresora{Columnas: 48, CajonPin: 3}, dominio.ErrPinCajonInvalido},
		{"pin 6", dominio.ConfigImpresora{Columnas: 48, CajonPin: 6}, dominio.ErrPinCajonInvalido},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := c.cfg.Validar()
			if c.err == nil && err != nil {
				t.Errorf("Validar() = %v; quiero nil", err)
			}
			if c.err != nil && !errors.Is(err, c.err) {
				t.Errorf("Validar() = %v; quiero %v", err, c.err)
			}
		})
	}
}

// 11.1: el comercio vacío es válido (no se imprime encabezado); texto con
// acentos también; caracteres de control no.
func TestComercio_Validacion(t *testing.T) {
	validos := []dominio.Comercio{
		{},
		comercioEjemplo,
		{NombreFantasia: "Fiambrería Ñandú", Direccion: "Güemes 1234, Peñaflor", Telefono: "+54 11 5555-0000"},
	}
	for _, c := range validos {
		if err := c.Validar(); err != nil {
			t.Errorf("Validar(%+v) = %v; quiero nil", c, err)
		}
	}

	for _, malo := range []string{"a\nb", "a\rb", "a\tb", "\x1bp\x00", "\x1dV", "a\x7f", "a\u0085", "a\x00"} {
		for _, c := range []dominio.Comercio{
			{NombreFantasia: malo},
			{Direccion: malo},
			{Telefono: malo},
		} {
			if err := c.Validar(); !errors.Is(err, dominio.ErrComercioInvalido) {
				t.Errorf("Validar(%+q) = %v; quiero ErrComercioInvalido", c, err)
			}
		}
	}
}
