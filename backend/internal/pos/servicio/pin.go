package servicio

import (
	"context"
	"strings"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
)

// autorizarDueno pide el PIN del Dueño para una acción de RN-21. Con el Dueño
// verificado en el dispositivo no hace falta escribirlo; si no, un PIN vacío
// devuelve faltante (el aviso propio de cada acción).
func (s *Servicio) autorizarDueno(ctx context.Context, accion string, operadorID, dispositivoID int64, pin registro.Secreto, faltante error) (int64, error) {
	if strings.TrimSpace(string(pin)) == "" && !(s.pin != nil && s.pin.DuenoVerificado(ctx)) {
		return 0, faltante
	}
	if s.pin == nil {
		return 0, dominio.ErrFaltaDueno
	}
	return s.pin.VerificarDueno(ctx, accion, operadorID, dispositivoID, pin)
}

// esCajero dice si quien opera el pedido es un Cajero.
func esCajero(ctx context.Context) bool {
	op, ok := operador.De(ctx)
	return ok && op.Rol == operador.RolCajero
}
