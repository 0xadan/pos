package servicio

import (
	"context"
	"errors"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
)

// ConAvisoRetiro conecta el monto del aviso de retiro (efectivo_aviso_retiro_centavos), que se lee en cada llamada.
// Sin él, o en 0, no avisa nunca.
func (s *Servicio) ConAvisoRetiro(f func() dinero.Centavos) *Servicio {
	s.avisoRetiro = f
	return s
}

// AvisoRetiro dice si conviene hacer un retiro (RF-20): solo al Dueño verificado, con la caja abierta y el efectivo
// esperado (RN-22) en el monto elegido o más. Responde sí o no, sin decir por qué es no. No se audita porque no
// muestra el efectivo.
func (s *Servicio) AvisoRetiro(ctx context.Context) (bool, error) {
	if s.avisoRetiro == nil || !s.duenoVerificado(ctx) {
		return false, nil
	}
	aviso := s.avisoRetiro()
	if aviso <= 0 {
		return false, nil
	}
	esp, err := s.EfectivoEsperadoTurnoAbierto(ctx)
	if errors.Is(err, dominio.ErrSinTurno) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return dominio.ConvieneRetirar(esp.EsperadoEfectivoCentavos, aviso), nil
}
