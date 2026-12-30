package configuracion_test

import (
	"bytes"
	"testing"

	"pos/backend/internal/shared/configuracion"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

// RN-21 (auditoría B1): la fila de CONFIGURACION_CAMBIADA lleva como usuario al que opera (el Cajero) y
// como autorizado_por al Dueño que puso su PIN.
func TestGuardar_ConCajeroOperandoAuditaAlCajero(t *testing.T) {
	e := normal(t)
	c, err := e.usu.CrearUsuario(t.Context(), "CAJERO", "Ana", registro.Secreto("4321"),
		usuarios.Autorizacion{AutorizadoPor: e.dueno}, e.dueno, 1)
	if err != nil {
		t.Fatal(err)
	}
	e.ctx = operador.Con(e.ctx, operador.Operador{UsuarioID: c.ID, Rol: operador.RolCajero, DispositivoID: 1})
	// Se guarda lo que leyó el Cajero: sin el monto del aviso de retiro y con su huella (RF-20, T-NUE-130).
	est, err := e.svc.LeerPara(e.ctx, "flags")
	if err != nil {
		t.Fatal(err)
	}
	nuevo := bytes.Replace(est.Contenido, []byte(`"impresion_modo":"preguntar"`), []byte(`"impresion_modo":"siempre"`), 1)
	if _, err := e.svc.Guardar(e.ctx, configuracion.Pedido{Seccion: "flags", Contenido: nuevo, Huella: est.Huella, PIN: pin}); err != nil {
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
