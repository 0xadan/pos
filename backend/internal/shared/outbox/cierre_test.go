// RN-10 (T-PC3-03, revisión F4): Resultado.Cierre deja un código fijo en ultimo_error al cerrar sin reintento.
package outbox_test

import (
	"context"
	"testing"

	"pos/backend/internal/shared/outbox"
)

func TestResultado_Cierre(t *testing.T) {
	t.Run("con Cierre: PROCESADO y el código queda en ultimo_error", func(t *testing.T) {
		e := nuevoEntorno(t)
		e.ob.Registrar("Prueba", manejadorFunc(func(context.Context, outbox.Evento) (outbox.Resultado, error) {
			return outbox.Resultado{Cierre: "rechazo_arca"}, nil
		}), outbox.Politica{})
		id := e.publicar("Prueba", map[string]any{})
		e.procesar()
		if f := e.fila(id); f.estado != "PROCESADO" || f.ultimoError.String != "rechazo_arca" {
			t.Fatalf("fila = %+v; quiero PROCESADO con ultimo_error rechazo_arca", f)
		}
	})
	t.Run("vacío: mantiene lo anterior", func(t *testing.T) {
		e := nuevoEntorno(t)
		vez := 0
		e.ob.Registrar("Prueba", manejadorFunc(func(context.Context, outbox.Evento) (outbox.Resultado, error) {
			vez++
			if vez == 1 {
				return outbox.Resultado{}, errCierre
			}
			return outbox.Resultado{}, nil
		}), outbox.Politica{})
		id := e.publicar("Prueba", map[string]any{})
		e.procesar()
		e.reloj.Avanzar(outbox.Espera(1))
		e.procesar()
		if f := e.fila(id); f.estado != "PROCESADO" || f.ultimoError.String != errCierre.Error() {
			t.Fatalf("fila = %+v; quiero PROCESADO conservando %q", f, errCierre.Error())
		}
	})
}

var errCierre = errorFijo("falla previa")

type errorFijo string

func (e errorFijo) Error() string { return string(e) }
