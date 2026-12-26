// Package dominio compone y codifica lo que va a la impresora Epson TM-T20II
// (ESC/POS crudo, página PC858) y valida su configuración. Es puro: no hace
// IO ni lee el reloj. RF-04 RF-39 RF-47 RNF-05 11.1. T-PC1-17.
package dominio

import (
	"errors"
	"unicode/utf8"
)

var (
	// ErrColumnasInvalidas: el ancho tiene que ser 42 o 48 (memory switch de la TM-T20II).
	ErrColumnasInvalidas = errors.New("columnas inválidas: tiene que ser 42 o 48")
	// ErrPinCajonInvalido: el cajón se conecta al pin 2 o al 5.
	ErrPinCajonInvalido = errors.New("pin del cajón inválido: tiene que ser 2 o 5")
	// ErrComercioInvalido: los datos del comercio no admiten caracteres de control.
	ErrComercioInvalido = errors.New("datos del comercio con caracteres no permitidos")
	// ErrMensajePieLargo: el mensaje al pie entra en un renglón de 42 letras.
	ErrMensajePieLargo = errors.New("el mensaje al pie del ticket puede tener hasta 42 letras")
)

// ConfigImpresora es config/impresora.json. Es comparable.
type ConfigImpresora struct {
	Columnas int
	CajonPin int
}

// ConfigImpresoraPorDefecto es {48, 2}, igual que config/impresora.json del repositorio.
func ConfigImpresoraPorDefecto() ConfigImpresora {
	return ConfigImpresora{Columnas: 48, CajonPin: 2}
}

// Validar exige columnas 42/48 y pin 2/5.
func (c ConfigImpresora) Validar() error {
	if err := validarColumnas(c.Columnas); err != nil {
		return err
	}
	if _, err := pinAPulso(c.CajonPin); err != nil {
		return err
	}
	return nil
}

func validarColumnas(n int) error {
	if n != 42 && n != 48 {
		return ErrColumnasInvalidas
	}
	return nil
}

// maxMensajePie es el ancho de la impresora más angosta.
const maxMensajePie = 42

// Comercio son los datos del encabezado y el pie del ticket (config/comercio.json).
// Un dato vacío no se imprime. Es comparable.
type Comercio struct {
	NombreFantasia string
	Direccion      string
	Telefono       string
	MensajePie     string // último renglón del ticket (11.1); vacío no se imprime
}

// Validar rechaza UTF-8 inválido y caracteres de control (C0, DEL, C1), que
// irían crudos a la impresora.
func (c Comercio) Validar() error {
	if utf8.RuneCountInString(c.MensajePie) > maxMensajePie {
		return ErrMensajePieLargo
	}
	for _, s := range []string{c.NombreFantasia, c.Direccion, c.Telefono, c.MensajePie} {
		if !utf8.ValidString(s) {
			return ErrComercioInvalido
		}
		for _, r := range s {
			if esControl(r) {
				return ErrComercioInvalido
			}
		}
	}
	return nil
}

func esControl(r rune) bool {
	return r < 0x20 || (r >= 0x7F && r <= 0x9F)
}
