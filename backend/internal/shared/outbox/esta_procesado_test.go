// RN-13 (T-PC3-06, enmienda 3): EstaProcesado lee por clave primaria si un evento ya terminó (PROCESADO),
// sin cambiar el contrato del outbox. El manejador de impresión lo usa para saber si la facturación de la venta
// ya se resolvió.
//
// Contrato que asumen estas pruebas:
//
//	func EstaProcesado(ctx context.Context, q db.Ejecutor, id int64) (bool, error)
//	// false si PENDIENTE, EN_PROCESO o ERROR; true si PROCESADO; (false, nil) si el id no existe.
package outbox_test

import (
	"context"
	"testing"

	"pos/backend/internal/shared/outbox"
)

func TestEstaProcesado(t *testing.T) {
	e := nuevoEntorno(t)
	e.ob.Registrar("Prueba", manejadorFunc(func(context.Context, outbox.Evento) (outbox.Resultado, error) {
		return outbox.Resultado{}, nil
	}), outbox.Politica{})
	id := e.publicar("Prueba", map[string]any{})

	est := func(id int64) bool {
		t.Helper()
		ok, err := outbox.EstaProcesado(t.Context(), e.base.Lector(), id)
		if err != nil {
			t.Fatalf("EstaProcesado(%d): %v", id, err)
		}
		return ok
	}
	if est(id) {
		t.Error("PENDIENTE no está procesado")
	}
	e.procesar()
	if !est(id) {
		t.Error("PROCESADO tiene que dar true")
	}
	if est(9999) {
		t.Error("un id inexistente da false sin error")
	}
}

func TestEstaProcesado_ErrorNoCuenta(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.publicar("Prueba", map[string]any{})
	if _, err := e.base.Escritor().ExecContext(t.Context(), `UPDATE outbox SET estado = 'ERROR', ultimo_error = 'x' WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if ok, err := outbox.EstaProcesado(t.Context(), e.base.Lector(), id); err != nil || ok {
		t.Errorf("ERROR: ok=%v err=%v; quiero false", ok, err)
	}
}
