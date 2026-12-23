package configuracion_test

import (
	"testing"

	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

// RN-21 (auditoría B1): la fila de CONFIGURACION_CAMBIADA lleva como usuario al que opera (el Cajero) y
// como autorizado_por al Dueño que puso su PIN.
func TestGuardar_ConCajeroOperandoAuditaAlCajero(t *testing.T) {
	e := normal(t)
	c, err := e.usu.CrearCajero(t.Context(), "Ana", registro.Secreto("4321"),
		usuarios.Autorizacion{AutorizadoPor: e.dueno}, e.dueno, 1)
	if err != nil {
		t.Fatal(err)
	}
	nuevo := e.flagsCon(func(f *flags.Features) { f.ImpresionModo = "siempre" })
	e.ctx = operador.Con(e.ctx, operador.Operador{UsuarioID: c.ID, Rol: operador.RolCajero, DispositivoID: 1})
	if _, err := e.guardar("flags", nuevo, string(pin)); err != nil {
		t.Fatal(err)
	}
	var usuario, autorizo int64
	if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT usuario_id, autorizado_por FROM log_auditoria
		WHERE accion = 'CONFIGURACION_CAMBIADA'`).Scan(&usuario, &autorizo); err != nil {
		t.Fatal(err)
	}
	if usuario != c.ID || autorizo != e.dueno {
		t.Errorf("usuario_id=%d autorizado_por=%d; quiero %d (Cajero) y %d (Dueño)", usuario, autorizo, c.ID, e.dueno)
	}
}
