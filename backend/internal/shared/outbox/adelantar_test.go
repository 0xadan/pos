// T-DIS-06 («Reintentar ahora» de Facturación pendiente), RNF-08, RN-19: Adelantar pone ya el próximo intento de un evento PENDIENTE que
// espera su reintento. No toca estado, intentos, payload ni ultimo_error: cambia cuándo corre el manejador, no qué hace.
package outbox_test

import (
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

func TestAdelantar(t *testing.T) {
	e := nuevoEntorno(t)
	futuro := db.Fecha(e.reloj.Ahora().Add(10 * time.Minute))
	esperando := e.insertarFila("prueba", "PENDIENTE", 4)
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		`UPDATE outbox SET proximo_intento = ?, ultimo_error = 'arca_incierto' WHERE id = ?`, futuro, esperando); err != nil {
		t.Fatal(err)
	}
	vencido := e.insertarFila("prueba", "PENDIENTE", 0) // proximo_intento = ahora: ya le toca
	enProceso := e.insertarFila("prueba", "EN_PROCESO", 1)
	conError := e.insertarFila("prueba", "ERROR", 3)
	procesado := e.insertarFila("prueba", "PROCESADO", 1)

	casos := []struct {
		nombre string
		id     int64
		quiero bool
	}{
		{"pendiente con espera", esperando, true},
		{"pendiente ya vencido", vencido, false},
		{"en proceso", enProceso, false},
		{"en error (no se reintenta a mano)", conError, false},
		{"procesado", procesado, false},
		{"no existe", 99_999, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var antes fila
			if c.id != 99_999 {
				antes = e.fila(c.id)
			}
			got, err := e.ob.Adelantar(t.Context(), c.id)
			if err != nil {
				t.Fatalf("Adelantar: %v", err)
			}
			if got != c.quiero {
				t.Fatalf("Adelantar = %v; quiero %v", got, c.quiero)
			}
			if c.id == 99_999 {
				return
			}
			despues := e.fila(c.id)
			if c.quiero {
				antes.proximo = db.Fecha(e.reloj.Ahora())
			}
			if despues != antes {
				t.Errorf("fila = %+v; quiero %+v", despues, antes)
			}
		})
	}
	// Un segundo pedido sobre el mismo evento ya no lo mueve: le toca en la próxima pasada.
	if got, err := e.ob.Adelantar(t.Context(), esperando); err != nil || got {
		t.Errorf("segundo Adelantar = (%v, %v); quiero (false, nil)", got, err)
	}
}
