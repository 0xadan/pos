package servicio

import "pos/backend/internal/shared/cableado"

// SinConectar nombra las dependencias opcionales que el arranque no conectó (B-104a).
func (s *Servicio) SinConectar() []string { return cableado.SinConectar(s) }
