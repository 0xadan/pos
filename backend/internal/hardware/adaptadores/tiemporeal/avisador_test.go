// RF-47 RF-39 (T-PC1-17): el aviso de la impresora llega a la caja por el
// WebSocket como {"tipo":"impresora","datos":{"estado","objeto",
// "numero_ticket","dispositivo_id","mensaje"}} (contrato con el frontend).
//
// Contrato que asume esta prueba (backend/internal/hardware/adaptadores/tiemporeal):
//
//	func NuevoAvisador(d *tiemporeal.Difusor) *Avisador // implementa hwservicio.Avisador
package tiemporeal_test

import (
	"encoding/json"
	"testing"
	"time"

	hwtiemporeal "pos/backend/internal/hardware/adaptadores/tiemporeal"
	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/tiemporeal"
)

var _ servicio.Avisador = (*hwtiemporeal.Avisador)(nil)

// RF-47
func TestAvisador_MensajeWS(t *testing.T) {
	d := tiemporeal.NuevoDifusor()
	t.Cleanup(d.Cerrar)
	cola, baja, err := d.Registrar(1, func() {})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(baja)

	hwtiemporeal.NuevoAvisador(d).Avisar(servicio.Aviso{
		Estado:        servicio.AvisoDescartado,
		Objeto:        servicio.ObjetoTicket,
		NumeroTicket:  123,
		DispositivoID: 1,
		Mensaje:       "No se imprimió el ticket Nº 123. Revisá la impresora y apretá Alt+P para reimprimir.",
	})

	select {
	case b := <-cola:
		var m struct {
			Tipo  string                     `json:"tipo"`
			Datos map[string]json.RawMessage `json:"datos"`
		}
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatalf("%s: %v", b, err)
		}
		quiero := map[string]string{
			"estado":         `"descartado"`,
			"objeto":         `"ticket"`,
			"numero_ticket":  `123`,
			"dispositivo_id": `1`,
			"mensaje":        `"No se imprimió el ticket Nº 123. Revisá la impresora y apretá Alt+P para reimprimir."`,
		}
		if m.Tipo != "impresora" || len(m.Datos) != len(quiero) {
			t.Fatalf("mensaje = %s", b)
		}
		for k, v := range quiero {
			if string(m.Datos[k]) != v {
				t.Errorf("datos.%s = %s; quiero %s", k, m.Datos[k], v)
			}
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no llegó el mensaje")
	}
}
