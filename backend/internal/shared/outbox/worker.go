package outbox

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"
)

// Correr procesa eventos al arrancar, al recibir un tick o con Despertar(),
// hasta que ctx se cancela; entonces devuelve nil. El tick se inyecta (en
// producción, un time.Ticker de 1 s). En cada pasada procesa todo lo vencido.
//
// El carril de la caja corre acá y el fiscal en su propia goroutine (ADR 0074).
// Vuelve recién cuando terminaron los dos: después se puede cerrar la base.
func (o *Outbox) Correr(ctx context.Context, tick <-chan time.Time) error {
	defer o.log.Info("worker del outbox detenido")
	avisoFiscal := make(chan struct{}, 1)
	var fin sync.WaitGroup
	defer fin.Wait()
	fin.Go(func() { o.correrFiscal(ctx, avisoFiscal) })
	for {
		if ctx.Err() != nil {
			return nil
		}
		// Antes de la pasada propia (que puede tardar por la impresora) y tras cada evento, por si publicó uno fiscal.
		avisar(avisoFiscal)
		o.pasada(ctx, CarrilCaja, func() { avisar(avisoFiscal) })
		select {
		case <-ctx.Done():
			return nil
		case <-tick:
		case <-o.despertar:
		}
	}
}

// correrFiscal hace una pasada del carril fiscal por cada aviso. Al terminar un evento sigue con los de la caja que lo
// esperaban.
func (o *Outbox) correrFiscal(ctx context.Context, aviso <-chan struct{}) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-aviso:
			o.pasada(ctx, CarrilFiscal, func() {
				o.muEsperan.Lock()
				o.fiscales++
				o.muEsperan.Unlock()
				o.seguirEsperas(ctx)
			})
		}
	}
}

// seguirEsperas adelanta los eventos que esperaban al carril fiscal (EsperaFiscal) y despierta al de la caja. Si algo
// falla no pasa nada: el evento sigue solo al vencer su SeguirEn.
func (o *Outbox) seguirEsperas(ctx context.Context) {
	o.muEsperan.Lock()
	ids := slices.Sorted(maps.Keys(o.esperan))
	clear(o.esperan)
	o.muEsperan.Unlock()
	for _, id := range ids {
		if _, err := o.Adelantar(ctx, id); err != nil && ctx.Err() == nil {
			o.log.Warn("outbox: no se pudo adelantar un evento que esperaba", "evento_id", id, "error", err)
		}
	}
	o.Despertar()
}

// pasada procesa los eventos de un carril hasta que no queden vencidos, se
// cancele el contexto o haya un error de base (se reintenta en la próxima
// pasada). tras corre después de cada evento.
func (o *Outbox) pasada(ctx context.Context, carril Carril, tras func()) {
	for ctx.Err() == nil {
		hubo, err := o.procesarUno(ctx, carril)
		if err != nil {
			if ctx.Err() == nil {
				o.log.Error("outbox: no se pudo procesar un evento", "error", err)
			}
			return
		}
		if !hubo {
			return
		}
		tras()
	}
}

// Despertar pide una pasada sin esperar al tick. No bloquea.
func (o *Outbox) Despertar() { avisar(o.despertar) }

// avisar deja un aviso en un canal con lugar para uno. No bloquea.
func avisar(c chan<- struct{}) {
	select {
	case c <- struct{}{}:
	default:
	}
}
