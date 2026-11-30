package outbox

import (
	"context"
	"time"
)

// Correr procesa eventos al arrancar, al recibir un tick o con Despertar(),
// hasta que ctx se cancela; entonces devuelve nil. El tick se inyecta (en
// producción, un time.Ticker de 1 s). En cada pasada procesa todo lo vencido.
func (o *Outbox) Correr(ctx context.Context, tick <-chan time.Time) error {
	defer o.log.Info("worker del outbox detenido")
	for {
		if ctx.Err() != nil {
			return nil
		}
		o.pasada(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-tick:
		case <-o.despertar:
		}
	}
}

// pasada procesa eventos hasta que no queden vencidos, se cancele el contexto
// o haya un error de base (se reintenta en la próxima pasada).
func (o *Outbox) pasada(ctx context.Context) {
	for ctx.Err() == nil {
		hubo, err := o.ProcesarUno(ctx)
		if err != nil {
			if ctx.Err() == nil {
				o.log.Error("outbox: no se pudo procesar un evento", "error", err)
			}
			return
		}
		if !hubo {
			return
		}
	}
}

// Despertar pide una pasada sin esperar al tick. No bloquea.
func (o *Outbox) Despertar() {
	select {
	case o.despertar <- struct{}{}:
	default:
	}
}
