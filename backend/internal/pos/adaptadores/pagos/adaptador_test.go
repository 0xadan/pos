// 429 (T-PC2-04) @PC-2: traducirError conserva la espera que pidió Mercado Pago.
package pagos

import (
	"errors"
	"testing"
	"time"

	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
)

func TestTraducirError_LimiteConservaEspera(t *testing.T) {
	err := traducirError(&pagosdominio.LimiteMP{Espera: 5 * time.Second})
	espera, ok := errors.AsType[*servicio.EsperaMP](err)
	if !ok || espera.Espera != 5*time.Second {
		t.Fatalf("err = %#v; quiero *servicio.EsperaMP{Espera: 5s}", err)
	}
	e, ok := errors.AsType[*dominio.Error](err)
	if !ok || e.Codigo != "mp_limite" {
		t.Errorf("código = %+v; quiero mp_limite (para codigoDe)", e)
	}
	// Sin Retry-After la espera queda en 0 (la fija el poller).
	if e, ok := errors.AsType[*servicio.EsperaMP](traducirError(&pagosdominio.LimiteMP{})); !ok || e.Espera != 0 {
		t.Errorf("sin Retry-After = %+v, %v", e, ok)
	}
	// El resto no cambia: sin conexión sigue siendo no_disponible.
	if e, ok := errors.AsType[*dominio.Error](traducirError(pagosdominio.ErrMPSinConexion)); !ok || e.Codigo != "no_disponible" {
		t.Errorf("sin conexión = %+v", e)
	}
	if _, ok := errors.AsType[*servicio.EsperaMP](traducirError(pagosdominio.ErrMPSinConexion)); ok {
		t.Error("sin conexión no es EsperaMP")
	}
}
