// RF-33, RN-03, RN-13, RN-21, CP-36, 7.4 (T-AND1-02, F4: T1 y T7). SQLite temporal y Mercado Pago falso.
package servicio_test

import (
	"testing"

	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/operador"
)

// T1: si tras pedir la cancelación la orden sigue viva, o figura pagada sin ID de pago, no se toca nada, tampoco con
// «cancelar igual».
func TestCancelarCelular_OrdenViva_CP36(t *testing.T) {
	for nombre, preparar := range map[string]func(m *mpOrdenes){
		// Mercado Pago no tomó la cancelación y la consulta dice que sigue pendiente.
		"sigue pendiente": func(m *mpOrdenes) { m.status, m.errCancelar = "created", pagosdominio.ErrMPSinConexion },
		"dice pagada sin ID de pago": func(m *mpOrdenes) {
			m.status, m.pagoID, m.errCancelar = "processed", "", pagosdominio.ErrMPSinConexion
		},
	} {
		for modo, igual := range map[string]bool{"cancelar": false, "cancelar igual": true} {
			t.Run(nombre+" con "+modo, func(t *testing.T) {
				e, v := ventaQRDeCelular(t)
				e.mp.fijar(func() { preparar(e.mp) })
				_, err := e.cancelarDesdePC(v.ID, servicio.PedidoCancelarCelular{CancelarCobro: true, CancelarIgual: igual})
				e.quieroIntacta(err, "no_disponible", v.ID, "EsperandoPago/EsperandoPago")
				if e.cancelaciones() != 1 {
					t.Errorf("pedidos de cancelación = %d; quiero 1", e.cancelaciones())
				}
			})
		}
	}
}

// T7: vende Marta (Cajera) en el celular, el Dueño cancela en la PC y el pago ya había entrado. Lo que registra ese
// pago queda a nombre de Marta; la cancelación, a nombre del Dueño.
func TestCancelarCelular_PagoEntradoQuedaDeQuienVendio_RN21(t *testing.T) {
	// El monto que no coincide es el único caso en que el pago deja auditoría propia.
	for modo, igual := range map[string]bool{"cancelar": false, "cancelar igual": true} {
		t.Run(modo, func(t *testing.T) {
			e := nuevoEntornoQR(t)
			r, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO usuario (nombre, rol, intentos_fallidos, activo, created_at, updated_at)
				SELECT 'Marta', 'CAJERO', 0, 1, created_at, updated_at FROM usuario WHERE id = ?`, e.dueno)
			if err != nil {
				t.Fatal(err)
			}
			marta, _ := r.LastInsertId()
			d := e.celular("Celu de Marta")
			cel := operador.Con(e.ctxCelular(d), operador.Operador{UsuarioID: marta, Rol: operador.RolCajero, DispositivoID: d.ID})
			v := e.escanearEn(cel, "7791111111111")
			e.iniciarEn(cel)
			e.mp.fijar(func() {
				e.mp.status, e.mp.monto, e.mp.errCancelar = "processed", totalQR-100, pagosdominio.ErrMPSinConexion
			})
			pc := operador.Con(conCaja(t), operador.Operador{UsuarioID: e.dueno, Rol: operador.RolDueno, DispositivoID: cajaPC.ID, DuenoVerificado: true})
			_, err = e.pos.CancelarTicketCelular(pc, v.ID, servicio.PedidoCancelarCelular{Motivo: motivoPC, CancelarCobro: true, CancelarIgual: igual})
			if igual && err != nil || !igual && err == nil {
				t.Fatalf("cancelar (igual %v) = %v", igual, err)
			}
			const de = "SELECT count(*) FROM log_auditoria WHERE accion = ? AND usuario_id = ?"
			// El primer aviso es el del pago al entrar: a nombre de quien vendió.
			if n := e.contar(`SELECT usuario_id FROM log_auditoria WHERE accion = ? ORDER BY id LIMIT 1`, servicio.AccionPagoQRNoCoincide); int64(n) != marta {
				t.Errorf("el pago quedó a nombre del usuario %d; quiero el de la Cajera (%d)", n, marta)
			}
			if n := e.contar(de, servicio.AccionPagoQRNoCoincide, e.dueno); n != 0 {
				t.Errorf("auditorías del pago a nombre del Dueño = %d; quiero 0", n)
			}
			if igual {
				if n := e.contar(de, servicio.AccionTicketCancelado, e.dueno); n != 1 {
					t.Errorf("cancelaciones a nombre del Dueño = %d; quiero 1", n)
				}
			}
		})
	}
}
