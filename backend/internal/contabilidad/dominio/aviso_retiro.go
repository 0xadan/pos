package dominio

import "pos/backend/internal/shared/dinero"

// ConvieneRetirar dice si el efectivo esperado (RN-22) llegó al monto del aviso de retiro (RF-20). aviso 0 = apagado.
func ConvieneRetirar(esperado, aviso dinero.Centavos) bool {
	return aviso > 0 && esperado >= aviso
}
