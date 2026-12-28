package servicio

import (
	"slices"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

// FijarRecargosCuotas cambia la tabla de recargos en uso (se aplica al guardar la configuración).
func (s *Servicio) FijarRecargosCuotas(t dominio.TablaRecargos) {
	copia := slices.Clone(t)
	s.recargos.Store(&copia)
}

// RecargosCuotas es la tabla en uso (vacía si el Dueño no la cargó).
func (s *Servicio) RecargosCuotas() dominio.TablaRecargos {
	if t := s.recargos.Load(); t != nil {
		return slices.Clone(*t)
	}
	return dominio.TablaRecargos{}
}

// RecargoCuotas resuelve el recargo de un tramo de tarjeta contra la tabla del Dueño (RF-53).
func (s *Servicio) RecargoCuotas(cuotas int, pedido *int64) (dinero.PuntosBasicos, error) {
	var p *dinero.PuntosBasicos
	if pedido != nil {
		v := dinero.PuntosBasicos(*pedido)
		p = &v
	}
	return s.RecargosCuotas().Resolver(cuotas, p)
}
