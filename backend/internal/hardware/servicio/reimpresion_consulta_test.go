// RF-47, RN-13 (T-PC1-22, tanda 2): TicketImpresionPedida con desde_consulta
// imprime igual (golden REIMPRESIÓN) y, si se descarta, el aviso manda a Alt+T.
// Sin desde_consulta el aviso con P queda igual (TestAvisos).
package servicio_test

import (
	"bytes"
	"testing"
	"time"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
)

func (e *entornoHW) ticketDeConsulta() int64 {
	return e.publicar(servicio.EventoTicketImpresionPedida, map[string]any{
		"venta_id": 10, "numero_ticket": 123, "dispositivo_id": 1,
		"reimpresion": true, "desde_consulta": true, "vence_en": vence(120 * time.Second),
	})
}

// RF-47 RN-13 @PC-1
func TestTicketDesdeConsulta(t *testing.T) {
	t.Run("golden REIMPRESIÓN", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		e.correr(e.ticketDeConsulta())
		if env := e.imp.Envios(); len(env) != 1 || !bytes.Equal(env[0], golden(t, "reimpresion")) {
			t.Fatalf("envíos = %d; quiero el golden reimpresion", len(env))
		}
	})

	t.Run("sin impresora: aviso con Alt+T", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		e.imp.FallarProximos(muchos(servicio.ErrNoEnviado, 20)...)
		e.correr(e.ticketDeConsulta())
		avisos := e.avisos.todos()
		const quiero = "No se imprimió el ticket Nº 123. Revisá la impresora y reimprimilo desde Alt+T."
		if len(avisos) == 0 || avisos[len(avisos)-1].Mensaje != quiero {
			t.Fatalf("avisos = %+v; quiero al final %q", avisos, quiero)
		}
	})
}
