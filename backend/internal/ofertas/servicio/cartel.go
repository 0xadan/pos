package servicio

import (
	"context"
	_ "time/tzdata" // la zona de Argentina va dentro del binario

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/reloj"
)

// ConComercio fija el nombre del comercio que encabeza el cartel (RF-16).
func (s *Servicio) ConComercio(nombre string) *Servicio {
	s.comercio = nombre
	return s
}

// Cartel arma los textos del cartel de una oferta en cualquier estado y vigencia.
// Solo lectura: no audita ni escribe nada.
func (s *Servicio) Cartel(ctx context.Context, id int64) (dominio.Cartel, error) {
	o, err := s.Oferta(ctx, id)
	if err != nil {
		return dominio.Cartel{}, err
	}
	c, err := dominio.ArmarCartel(o.Oferta, s.comercio, reloj.ZonaAR())
	if err == nil && o.Categoria != nil {
		c.Productos = []string{o.Categoria.Nombre}
	}
	return c, err
}
