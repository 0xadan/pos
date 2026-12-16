package dominio

import (
	"fmt"
	"regexp"
	"slices"
)

var nombreHerramientaRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

// CatalogoAsistente es el conjunto cerrado de funciones que el asistente puede
// ejecutar (RN-24). Hay funciones de LECTURA y, solo para una lista fija de
// cuatro nombres, de BORRADOR; todo lo demás está fuera del catálogo.
type CatalogoAsistente struct {
	orden []string
	por   map[string]Herramienta
}

// NuevoCatalogoAsistente arma el catálogo. Rechaza una clase distinta de LECTURA o BORRADOR (esta solo para NombresBorrador),
// un nombre inválido o repetido y una herramienta nula.
func NuevoCatalogoAsistente(hs ...Herramienta) (*CatalogoAsistente, error) {
	if len(hs) == 0 {
		return nil, ErrCatalogoVacio
	}
	c := &CatalogoAsistente{por: make(map[string]Herramienta, len(hs))}
	for _, h := range hs {
		if h == nil {
			return nil, fmt.Errorf("%w: nula", ErrHerramientaInvalida)
		}
		d := h.Declaracion()
		switch d.Clase {
		case ClaseLectura:
		case ClaseBorrador:
			if !slices.Contains(NombresBorrador, d.Nombre) {
				return nil, fmt.Errorf("%w: %s no puede ser borrador", ErrHerramientaInvalida, d.Nombre)
			}
		default:
			return nil, fmt.Errorf("%w: %s con clase no admitida", ErrHerramientaInvalida, d.Nombre)
		}
		if !nombreHerramientaRe.MatchString(d.Nombre) {
			return nil, fmt.Errorf("%w: nombre %q", ErrHerramientaInvalida, d.Nombre)
		}
		if _, ya := c.por[d.Nombre]; ya {
			return nil, fmt.Errorf("%w: %s repetida", ErrHerramientaInvalida, d.Nombre)
		}
		c.por[d.Nombre] = h
		c.orden = append(c.orden, d.Nombre)
	}
	return c, nil
}

// Buscar devuelve la función por su nombre exacto; ok es false si está fuera del catálogo.
func (c *CatalogoAsistente) Buscar(nombre string) (Herramienta, bool) {
	h, ok := c.por[nombre]
	return h, ok
}

// Declaraciones devuelve las declaraciones en el orden de alta (copia).
func (c *CatalogoAsistente) Declaraciones() []Declaracion {
	out := make([]Declaracion, 0, len(c.orden))
	for _, n := range c.orden {
		out = append(out, c.por[n].Declaracion())
	}
	return out
}
