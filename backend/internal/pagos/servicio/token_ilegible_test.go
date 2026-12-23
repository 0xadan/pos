package servicio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
)

// Auditoría 2026-12-22, B6 (RF-07): un token que no se puede leer se avisa antes de abrir el cobro, no con el cobro abierto.
func TestCobroIntegrado_TokenIlegibleSeAvisaAntes(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.sql(`UPDATE cuenta_cobro SET mp_store_id = 'S1', mp_external_pos_id = 'CAJA1', admite_qr = 1, admite_tarjeta = 1, terminal_id = 'T1' WHERE id = ?`, e.cuentaMP)
	leer := func() (errQR, errPoint error) {
		_ = e.base.EnLectura(e.ctx, func(q db.Ejecutor) error {
			_, errQR = e.svc.CajaQR(e.ctx, q, e.cuentaMP)
			_, errPoint = e.svc.CuentaPoint(e.ctx, q, e.cuentaMP)
			return nil
		})
		return errQR, errPoint
	}
	if a, b := leer(); a != nil || b != nil {
		t.Fatalf("con el token sano = %v, %v", a, b)
	}
	e.sql(`UPDATE cuenta_cobro SET token_cifrado = substr(token_cifrado, 1, length(token_cifrado) - 8) || 'AAAAAAA=' WHERE id = ?`, e.cuentaMP)
	if a, b := leer(); !errors.Is(a, dominio.ErrTokenIlegible) || !errors.Is(b, dominio.ErrTokenIlegible) {
		t.Errorf("con el token roto = %v, %v; quiero ErrTokenIlegible", a, b)
	}
}
