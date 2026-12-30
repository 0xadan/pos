package servicio_test

import (
	"context"
	"testing"

	"pos/backend/internal/catalogo/servicio"
)

// RN-21 (T-AND1-02, D2): el precio rechazado se audita aunque el celular corte el pedido antes.
func TestPrecioBajo_SeAuditaConElPedidoCortado_RN21(t *testing.T) {
	e := nuevoEntorno(t, true)
	ctx, cortar := context.WithCancel(conCaja(t))
	cortar()
	e.svc.AnotarPrecioBajo(ctx, servicio.PrecioCelular{ProductoID: 1, Precio: 100, Visto: 200})
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPrecioBajoRechazado); n != 1 {
		t.Errorf("auditoría = %d; quiero 1", n)
	}
}
