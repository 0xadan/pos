package servicio

import (
	"context"
	"fmt"
	"time"
	_ "time/tzdata" // la zona de Argentina va dentro del binario

	"pos/backend/internal/ofertas/dominio"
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
	zona, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		return dominio.Cartel{}, fmt.Errorf("cartel: zona horaria: %w", err)
	}
	return dominio.ArmarCartel(o.Oferta, s.comercio, zona)
}
