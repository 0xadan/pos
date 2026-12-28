// RF-10 RN-21 @PC-3 (auditoría 2026-12-26, F-010; decisión D3 del Dueño; enmienda del ADR 0045): corregir y reenviar una
// factura rechazada es solo del Dueño. Operando un Cajero se rechaza antes de mirar el PIN; la nota de crédito
// rechazada la sigue reenviando un Cajero con el PIN del Dueño.
package servicio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/operador"
)

// cajeroF010 opera la caja; sin usuario propio en la base de prueba, la auditoría queda a nombre del Dueño que puso el PIN.
var cajeroF010 = operador.Operador{Rol: operador.RolCajero, DispositivoID: 1}

func TestReenviar_FacturaSoloElDueno_F010(t *testing.T) {
	t.Run("un Cajero no reenvía una factura, ni con el PIN del Dueño", func(t *testing.T) {
		c := nuevoCt(t)
		id := c.rechazado(dniMalo)
		ctx := operador.Con(c.Ctx, cajeroF010)
		for nombre, p := range map[string]servicio.PedidoReenvio{
			"con el PIN y el receptor corregido": {PIN: fiscaltest.PIN, Receptor: recDNI(dniBueno)},
			"con el PIN, sin corregir":           {PIN: fiscaltest.PIN},
			"con un PIN malo":                    {PIN: pinMalo},
			"sin PIN":                            {},
		} {
			if _, err := c.svc.Reenviar(ctx, id, p); !errors.Is(err, dominio.ErrSoloDueno) {
				t.Errorf("%s: err = %v; quiero ErrSoloDueno", nombre, err)
			}
		}
		c.exigirEstado(id, "RechazadaARCA")
		c.sinAuditoria(servicio.AccionComprobanteReenviado)
		if n := c.emisionesDe(id); n != 0 {
			t.Errorf("eventos de emisión = %d; quiero 0", n)
		}
	})
	t.Run("el Dueño sí", func(t *testing.T) {
		c := nuevoCt(t)
		id := c.rechazado(dniMalo)
		ctx := operador.Con(c.Ctx, operador.Operador{UsuarioID: 1, Rol: operador.RolDueno, DispositivoID: 1})
		if _, err := c.svc.Reenviar(ctx, id, servicio.PedidoReenvio{PIN: fiscaltest.PIN, Receptor: recDNI(dniBueno)}); err != nil {
			t.Fatal(err)
		}
		c.exigirEstado(id, "PendienteCAE")
	})
	t.Run("un Cajero sí reenvía una nota de crédito con el PIN", func(t *testing.T) {
		c := nuevoCt(t)
		fac := c.nuevo(0, dniBueno)
		if err := c.emi.Emitir(c.Ctx, fac); err != nil {
			t.Fatal(err)
		}
		nc := c.NuevaNC(fac, 50000)
		c.w.Rechazar(10015)
		var rech *dominio.RechazoARCA
		if err := c.emi.Emitir(c.Ctx, nc); !errors.As(err, &rech) {
			t.Fatalf("NC = %v; quiero rechazo", err)
		}
		c.w.Rechazar(0)
		ctx := operador.Con(c.Ctx, cajeroF010)
		if _, err := c.svc.Reenviar(ctx, nc, servicio.PedidoReenvio{PIN: fiscaltest.PIN}); err != nil {
			t.Fatalf("Reenviar la NC operando un Cajero = %v", err)
		}
		c.exigirEstado(nc, "PendienteCAE")
	})
	t.Run("un comprobante que no existe sigue dando su error", func(t *testing.T) {
		c := nuevoCt(t)
		ctx := operador.Con(c.Ctx, cajeroF010)
		if _, err := c.svc.Reenviar(ctx, 9999, servicio.PedidoReenvio{PIN: fiscaltest.PIN}); !errors.Is(err, dominio.ErrComprobanteNoExiste) {
			t.Fatalf("id inexistente = %v", err)
		}
	})
}
