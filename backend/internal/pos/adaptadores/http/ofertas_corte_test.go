package http

import (
	"bytes"
	"context"
	"log/slog"
	"net/http/httptest"
	"testing"

	"pos/backend/internal/pos/servicio"
)

// RF-84 T-NUE-111 (I22): la caja corta el aviso viejo al cambiar el ticket; ese corte no es una
// falla y no llena el registro de errores.
func TestAvisoOferta_CortadoNoEsError(t *testing.T) { // RF-84
	for _, k := range []struct {
		nombre  string
		cortado bool
	}{{"cortado", true}, {"en curso", false}} {
		t.Run(k.nombre, func(t *testing.T) {
			var log bytes.Buffer
			m := &manejador{svc: &servicio.Servicio{}, logger: slog.New(slog.NewTextHandler(&log, nil))}
			ctx, cortar := context.WithCancel(t.Context())
			defer cortar()
			if k.cortado {
				cortar()
			}
			// Sin dispositivo en el contexto, el servicio falla.
			m.avisoOferta(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, "GET", "/api/caja/ofertas/aviso", nil))
			if hay := log.Len() > 0; hay == k.cortado {
				t.Errorf("registro = %q", log.String())
			}
		})
	}
}
