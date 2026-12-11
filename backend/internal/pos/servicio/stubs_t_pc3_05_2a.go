package servicio

import "pos/backend/internal/shared/dinero"

// STUB T-PC3-05 tanda 2a (qa-pruebas): dev-backend lo reemplaza por la implementación y borra este archivo.

// ReceptorPedido es el receptor que manda la caja al abrir el cobro (RN-09, RN-11).
type ReceptorPedido struct {
	DocTipo      int
	DocNro       string
	CondicionIVA int
}

// ConTopeReceptor conecta el tope de RN-09 (centavos; 0 = sin tope), leído en vivo.
func (s *Servicio) ConTopeReceptor(tope func() dinero.Centavos) *Servicio { return s }
