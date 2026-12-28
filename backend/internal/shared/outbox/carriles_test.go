// Carriles del outbox (ADR 0074, RNF-08, RN-13): ARCA lento no frena el cajón ni el ticket de la venta siguiente.
// Sin sleep: el manejador fiscal queda frenado por un canal y se espera a señales.
package outbox_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"pos/backend/internal/shared/outbox"
)

// frenado registra en el carril fiscal un manejador que avisa al entrar y espera a soltar.
func frenado(e *entorno, tipo string) (entro chan int64, soltar chan struct{}) {
	entro, soltar = make(chan int64, 16), make(chan struct{})
	e.ob.Registrar(tipo, manejadorFunc(func(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
		entro <- ev.ID
		<-soltar
		return outbox.Resultado{}, nil
	}), outbox.Politica{MaxIntentos: outbox.SinTope, Carril: outbox.CarrilFiscal})
	return entro, soltar
}

// esperarEstado consulta la fila hasta que tenga ese estado (la guarda es solo el tope).
func esperarEstado(t *testing.T, e *entorno, id int64, estado string) {
	t.Helper()
	fin := time.Now().Add(guarda)
	for e.fila(id).estado != estado {
		if time.Now().After(fin) {
			t.Fatalf("evento %d = %s; quiero %s", id, e.fila(id).estado, estado)
		}
		time.Sleep(time.Millisecond)
	}
}

// RNF-08 RN-13: con una emisión colgada, los eventos de la caja publicados antes y después salen igual.
func TestCarriles_FiscalFrenadoNoFrenaLaCaja(t *testing.T) {
	e := nuevoEntorno(t)
	vistos := avisador(e)
	entro, soltar := frenado(e, "Emision")
	emision := e.publicar("Emision", map[string]any{"n": 1})
	otraEmision := e.publicar("Emision", map[string]any{"n": 2})
	cajon := e.publicar("Prueba", map[string]any{"n": 3})
	parar := correr(t, e, make(chan time.Time))

	esperarEvento(t, entro, emision, "la emisión")
	esperarEvento(t, vistos, cajon, "el cajón con la emisión frenada")
	ticket := e.publicar("Prueba", map[string]any{"n": 4})
	e.ob.Despertar()
	esperarEvento(t, vistos, ticket, "el ticket con la emisión frenada")
	esperarEstado(t, e, ticket, "PROCESADO")

	// Dentro del carril fiscal sigue de a uno: la segunda emisión espera a la primera.
	if f := e.fila(emision); f.estado != "EN_PROCESO" {
		t.Errorf("emisión = %s; quiero EN_PROCESO", f.estado)
	}
	if f := e.fila(otraEmision); f.estado != "PENDIENTE" {
		t.Errorf("segunda emisión = %s; quiero PENDIENTE (una por vez)", f.estado)
	}
	close(soltar)
	esperarEvento(t, entro, otraEmision, "la segunda emisión")
	esperarEstado(t, e, otraEmision, "PROCESADO")
	if err := parar(); err != nil {
		t.Errorf("Correr = %v; quiero nil", err)
	}
}

// RNF-08: un evento de la caja que publica uno fiscal despierta al otro carril sin esperar un tick.
func TestCarriles_UnDerivadoDespiertaAlOtroCarril(t *testing.T) {
	e := nuevoEntorno(t)
	entro, soltar := frenado(e, "Emision")
	close(soltar)
	publicado := make(chan int64, 1)
	manejadas := make(chan struct{}, 2)
	e.ob.Registrar("Facturacion", manejadorFunc(func(_ context.Context, _ outbox.Evento) (outbox.Resultado, error) {
		manejadas <- struct{}{}
		// Publica dentro del manejador; el cierre de este evento tiene que avisar al carril fiscal.
		publicado <- e.publicar("Emision", map[string]any{})
		return outbox.Resultado{}, nil
	}), outbox.Politica{})
	correr(t, e, make(chan time.Time)) // sin ticks

	e.publicar("Facturacion", map[string]any{})
	e.ob.Despertar()
	select {
	case id := <-publicado:
		esperarEvento(t, entro, id, "la emisión derivada")
	case <-time.After(guarda):
		t.Fatal("no se manejó la facturación")
	}
}

// RNF-08: una falla del carril fiscal se reintenta al vencer, con un tick.
func TestCarriles_FiscalReintentaConElTick(t *testing.T) {
	e := nuevoEntorno(t)
	intentos := make(chan int64, 4)
	e.ob.Registrar("Emision", manejadorFunc(func(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
		intentos <- int64(ev.Intento)
		if ev.Intento == 1 {
			return outbox.Resultado{}, errors.New("sin conexión")
		}
		return outbox.Resultado{}, nil
	}), outbox.Politica{Carril: outbox.CarrilFiscal})
	id := e.publicar("Emision", map[string]any{})
	tick := make(chan time.Time)
	correr(t, e, tick)
	esperarEvento(t, intentos, 1, "primer intento")
	esperarEstado(t, e, id, "PENDIENTE")
	e.reloj.Avanzar(outbox.Espera(1))
	select {
	case tick <- e.reloj.Ahora():
	case <-time.After(guarda):
		t.Fatal("el worker no leyó el tick")
	}
	esperarEvento(t, intentos, 2, "reintento")
	esperarEstado(t, e, id, "PROCESADO")
}

// RNF-08: Correr no vuelve hasta que termina también el carril fiscal (después se cierra la base).
func TestCarriles_CorrerEsperaAlFiscal(t *testing.T) {
	e := nuevoEntorno(t)
	entro, soltar := frenado(e, "Emision")
	id := e.publicar("Emision", map[string]any{})
	ctx, cancelar := context.WithCancel(t.Context())
	fin := make(chan error, 1)
	go func() { fin <- e.ob.Correr(ctx, nil) }()
	esperarEvento(t, entro, id, "la emisión")
	cancelar()
	select {
	case <-fin:
		t.Fatal("Correr volvió con una emisión en curso")
	case <-time.After(50 * time.Millisecond):
	}
	close(soltar)
	select {
	case err := <-fin:
		if err != nil {
			t.Errorf("Correr = %v; quiero nil", err)
		}
	case <-time.After(guarda):
		t.Fatal("Correr no terminó")
	}
}

// RN-13, ADR 0074: el ticket que espera el CAE sigue apenas termina la emisión, sin esperar los 2 s de SeguirEn.
func TestCarriles_ElQueEsperaSigueAlTerminarElFiscal(t *testing.T) {
	e := nuevoEntorno(t)
	entro, soltar := frenado(e, "Emision")
	vueltas := make(chan int64, 8)
	var emision int64
	e.ob.Registrar("Ticket", manejadorFunc(func(ctx context.Context, ev outbox.Evento) (outbox.Resultado, error) {
		ok, err := outbox.EstaProcesado(ctx, e.base.Lector(), emision)
		if err != nil {
			return outbox.Resultado{}, err
		}
		vueltas <- int64(ev.Intento)
		if !ok {
			return outbox.Resultado{SeguirEn: 2 * time.Second, EsperaFiscal: true}, nil
		}
		return outbox.Resultado{}, nil
	}), outbox.Politica{})
	emision = e.publicar("Emision", map[string]any{})
	ticket := e.publicar("Ticket", map[string]any{})
	correr(t, e, make(chan time.Time)) // sin ticks y con el reloj quieto

	esperarEvento(t, entro, emision, "la emisión")
	esperarEvento(t, vueltas, 1, "primera mirada del ticket")
	esperarEstado(t, e, ticket, "PENDIENTE")
	close(soltar)
	esperarEvento(t, vueltas, 1, "segunda mirada, al terminar la emisión")
	esperarEstado(t, e, ticket, "PROCESADO")
}

// RN-13, ADR 0074: el que ya dejó de esperar al carril fiscal (falló la impresora) conserva la espera de su reintento.
func TestCarriles_ElQueYaNoEsperaNoSeAdelanta(t *testing.T) {
	e := nuevoEntorno(t)
	_, soltar := frenado(e, "Emision")
	close(soltar)
	vueltas := 0
	e.ob.Registrar("Ticket", manejadorFunc(func(_ context.Context, _ outbox.Evento) (outbox.Resultado, error) {
		if vueltas++; vueltas == 1 {
			return outbox.Resultado{SeguirEn: 2 * time.Second, EsperaFiscal: true}, nil
		}
		return outbox.Resultado{}, errors.New("impresora apagada")
	}), outbox.Politica{})
	ticket := e.publicar("Ticket", map[string]any{})
	e.procesar()
	e.reloj.Avanzar(2 * time.Second)
	e.procesar()
	antes := e.fila(ticket)

	e.publicar("Emision", map[string]any{"n": 1})
	// Cuando termina la segunda emisión, lo que siguió a la primera ya corrió.
	segunda := e.publicar("Emision", map[string]any{"n": 2})
	correr(t, e, make(chan time.Time))
	esperarEstado(t, e, segunda, "PROCESADO")
	if f := e.fila(ticket); vueltas != 2 || f.proximo != antes.proximo {
		t.Errorf("ticket = %+v tras %d vueltas; quiero próximo %s y 2 vueltas", f, vueltas, antes.proximo)
	}
}

// M5, RN-13, RF-39: sin papel, el reintento de un ticket viejo no pasa adelante de la venta nueva (cajón y pedido de
// factura). Solo en el carril de la caja: el fiscal sigue por id (ADR 0039, ADR 0074).
func TestCarriles_LaCajaTomaPrimeroLoQueNoFallo(t *testing.T) {
	for _, c := range []struct {
		nombre string
		carril outbox.Carril
		orden  []int // índices de publicación
	}{
		{"caja: primero lo nuevo, después los reintentos por id", outbox.CarrilCaja, []int{2, 3, 0, 1}},
		{"fiscal: por id", outbox.CarrilFiscal, []int{0, 1, 2, 3}},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t)
			vistos := make(chan int64, 16)
			e.ob.Registrar("Prueba", manejadorFunc(func(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
				vistos <- ev.ID
				return outbox.Resultado{}, nil
			}), outbox.Politica{Carril: c.carril})
			ids := []int64{
				e.insertarFila("Prueba", "PENDIENTE", 3), // reintentos ya vencidos
				e.insertarFila("Prueba", "PENDIENTE", 1),
				e.publicar("Prueba", map[string]any{"n": 3}),
				e.publicar("Prueba", map[string]any{"n": 4}),
			}
			correr(t, e, make(chan time.Time))
			for i, k := range c.orden {
				esperarEvento(t, vistos, ids[k], fmt.Sprintf("lugar %d", i+1))
			}
		})
	}
}
