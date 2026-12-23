package usuarios_test

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/usuarios"
)

// relojConCorte corre antes() la primera vez que se pide la hora: el servicio la pide justo después de la
// primera lectura del bloqueo, así que ahí caen los pedidos «paralelos», sin depender de tiempos.
type relojConCorte struct {
	reloj.Reloj
	usado atomic.Bool
	antes func()
}

func (r *relojConCorte) Ahora() time.Time {
	if r.usado.CompareAndSwap(false, true) {
		r.antes()
	}
	return r.Reloj.Ahora()
}

// RN-21 (auditoría M9): un PIN correcto que se verifica en paralelo a los fallos que bloquean no puede
// autorizar. Los cinco fallos se confirman entre la primera lectura del PIN correcto y su resultado.
func TestBloqueo_PINCorrectoEnParaleloNoPasaElBloqueo(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	ctx := t.Context()
	corte := &relojConCorte{Reloj: e.reloj}
	corte.antes = func() {
		fines := make(chan error, usuarios.MaxIntentos)
		for range usuarios.MaxIntentos {
			go func() { fines <- e.pedirDueno(ctx, e.caja, pinOtro) }()
		}
		for range usuarios.MaxIntentos {
			if err := <-fines; !errors.Is(err, usuarios.ErrPINIncorrecto) {
				t.Errorf("fallo en paralelo: %v; quiero PIN incorrecto", err)
			}
		}
	}
	e.svc = usuarios.NuevoServicio(e.base, corte, e.hash, e.aud)

	if err := e.pedirDueno(ctx, e.caja, pinCentinela); !errors.As(err, new(usuarios.ErrPINBloqueado)) {
		t.Errorf("PIN correcto con el Dueño ya bloqueado: err = %v; quiero bloqueado", err)
	}
	if n, h := e.intentos(id); n != usuarios.MaxIntentos || h == "" {
		t.Errorf("intentos=%d bloqueado=%q; el bloqueo no se tiene que borrar", n, h)
	}
}
