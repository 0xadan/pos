package servicio_test

import (
	"context"
	"testing"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
)

// RF-20, RN-22, HU-18 @PC-4, CP-96 (T-NUE-130, propuesta 0135): con el aviso en $200.000 y fondo de $20.000, avisa al
// Dueño verificado desde el monto justo; una venta por transferencia no lo cambia y un retiro lo saca; no audita ni avisa
// a los demás.
func TestAvisoRetiro(t *testing.T) {
	e := nuevoCCDigital(t) // turno abierto con fondo fijo de $20.000
	aviso := dinero.Centavos(0)
	e.svc.ConAvisoRetiro(func() dinero.Centavos { return aviso })
	dueno := operador.Con(conCaja(t), operador.Operador{UsuarioID: e.dueno, Rol: "DUENO", DispositivoID: e.caja, DuenoVerificado: true})
	cajero := operador.Con(conCaja(t), operador.Operador{UsuarioID: e.cajero("Caro"), Rol: "CAJERO", DispositivoID: e.caja})
	quiere := func(paso string, ctx context.Context, quiero bool) {
		t.Helper()
		if got, err := e.svc.AvisoRetiro(ctx); err != nil || got != quiero {
			t.Errorf("%s: AvisoRetiro = %v, %v; quiero %v", paso, got, err, quiero)
		}
	}
	mover := func(tipo dominio.TipoMovimiento, monto dinero.Centavos) {
		t.Helper()
		if _, err := e.svc.RegistrarMovimiento(dueno, dominio.PedidoMovimiento{Tipo: tipo, MontoCentavos: monto, Concepto: ptr("Cambio")}); err != nil {
			t.Fatal(err)
		}
	}

	e.svc.ConPIN(pinVerificado{pinFijo{e.dueno}})
	mover(dominio.MovCajaIngreso, 17_999_999) // esperado: $199.999,99
	quiere("apagado", dueno, false)
	aviso = 20_000_000
	quiere("un centavo menos", dueno, false)
	v := e.venta(e.turnoAbierto(), 5_000_000, "Confirmada")
	e.item(v, false)
	e.exec(`INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, vuelto_centavos, estado, aprobado_manual, created_at)
		VALUES (?, ?, ?, 'TRANSFERENCIA', 5000000, 0, 'APROBADO', 1, ?)`, v, e.turnoAbierto(), e.cuenta, db.Fecha(e.reloj.Ahora()))
	quiere("con una venta por transferencia", dueno, false)
	mover(dominio.MovCajaIngreso, 1)
	quiere("justo", dueno, true)

	e.svc.ConPIN(pinFijo{e.dueno}) // sin el Dueño verificado
	quiere("Cajero", cajero, false)
	quiere("Dueño sin PIN", dueno, false)

	e.svc.ConPIN(pinVerificado{pinFijo{e.dueno}})
	mover(dominio.MovCajaRetiro, 15_000_000)
	quiere("después del retiro", dueno, false)
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'EFECTIVO_ESPERADO_VISTO'"); n != 0 {
		t.Errorf("auditorías = %d; el aviso no muestra el efectivo y no se audita", n)
	}
	aviso = 1
	e.exec(`UPDATE caja_turno SET estado = 'CERRADO', cierre = apertura, esperado_efectivo_centavos = 0, contado_efectivo_centavos = 0, diferencia_centavos = 0`)
	quiere("sin turno abierto", dueno, false)
}
