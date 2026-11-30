// Worker del outbox (RNF-08): procesa al recibir Despertar() o un tick (canal
// inyectado, precisión del plan) y termina al cancelar el contexto. Sin sleep:
// se espera a señales del manejador, con un tope de tiempo solo como guarda.
package outbox_test

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

const guarda = 5 * time.Second

// correr arranca Correr en una goroutine y devuelve cómo pararlo.
func correr(t *testing.T, e *entorno, tick <-chan time.Time) (parar func() error) {
	t.Helper()
	ctx, cancelar := context.WithCancel(t.Context())
	fin := make(chan error, 1)
	go func() { fin <- e.ob.Correr(ctx, tick) }()
	parado := false
	var errFin error
	parar = func() error {
		if parado {
			return errFin
		}
		parado = true
		cancelar()
		select {
		case errFin = <-fin:
		case <-time.After(guarda):
			errFin = errors.New("Correr no terminó después de cancelar el contexto")
		}
		return errFin
	}
	t.Cleanup(func() { _ = parar() })
	return parar
}

// avisador registra un manejador que avisa por canal cada evento manejado.
func avisador(e *entorno) <-chan int64 {
	vistos := make(chan int64, 16)
	e.ob.Registrar("Prueba", manejadorFunc(func(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
		vistos <- ev.ID
		return outbox.Resultado{}, nil
	}), outbox.Politica{})
	return vistos
}

func esperarEvento(t *testing.T, vistos <-chan int64, id int64, motivo string) {
	t.Helper()
	select {
	case got := <-vistos:
		if got != id {
			t.Fatalf("%s: manejó %d; quiero %d", motivo, got, id)
		}
	case <-time.After(guarda):
		t.Fatalf("%s: el worker no manejó el evento %d", motivo, id)
	}
}

// relojBarrera envuelve al reloj falso: armado, la próxima lectura avisa por
// entro y espera a soltar. Sirve para saber que la pasada del worker ya leyó
// la hora (y con qué valor) sin usar sleep.
type relojBarrera struct {
	*reloj.Falso
	mu     sync.Mutex
	armado bool
	entro  chan time.Time
	soltar chan struct{}
}

func (r *relojBarrera) Ahora() time.Time {
	r.mu.Lock()
	armado := r.armado
	r.armado = false
	r.mu.Unlock()
	t := r.Falso.Ahora()
	if armado {
		r.entro <- t
		<-r.soltar
	}
	return t
}

func (r *relojBarrera) armar() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.armado = true
}

// conBarrera cambia el reloj del outbox por una barrera sobre el mismo reloj falso.
func conBarrera(t *testing.T, e *entorno) *relojBarrera {
	t.Helper()
	b := &relojBarrera{Falso: e.reloj, entro: make(chan time.Time), soltar: make(chan struct{})}
	lg, err := registro.Nuevo(e.log, "json", slog.LevelDebug)
	if err != nil {
		t.Fatal(err)
	}
	e.ob = outbox.Nuevo(e.base, b, lg)
	return b
}

// frenarPasada fuerza una pasada (o toma la del arranque) y la deja frenada en
// su lectura de la hora. Devuelve la hora leída; hay que soltar después.
func frenarPasada(t *testing.T, b *relojBarrera, tick chan<- time.Time, ahora time.Time) time.Time {
	t.Helper()
	b.armar()
	select {
	case tick <- ahora:
		select {
		case leida := <-b.entro:
			return leida
		case <-time.After(guarda):
			t.Fatal("la pasada del worker no leyó la hora")
		}
	case leida := <-b.entro:
		return leida
	case <-time.After(guarda):
		t.Fatal("el worker no leyó el tick")
	}
	return time.Time{}
}

// RNF-08: con Despertar() procesa sin esperar el tick. Para que sea
// determinista, el evento se publica con una hora posterior a la que leyó la
// última pasada: sin Despertar (y sin tick) no lo vería nunca.
func TestWorker_Despertar(t *testing.T) {
	e := nuevoEntorno(t)
	barrera := conBarrera(t, e)
	vistos := avisador(e)
	tick := make(chan time.Time) // sin búfer: el envío sincroniza con el worker
	parar := correr(t, e, tick)

	for i := range 3 {
		leida := frenarPasada(t, barrera, tick, e.reloj.Ahora())
		e.reloj.Avanzar(time.Millisecond)
		barrera.soltar <- struct{}{}

		id := e.publicar("Prueba", map[string]any{"vuelta": i})
		if f := e.fila(id); f.proximo <= db.Fecha(leida) {
			t.Fatalf("el evento vence en %s, no después de la hora leída %s", f.proximo, db.Fecha(leida))
		}
		e.ob.Despertar()
		esperarEvento(t, vistos, id, "tras Despertar")
		// Que termine de cerrar el evento: si lee este tick, volvió a esperar.
		select {
		case tick <- e.reloj.Ahora():
		case <-time.After(guarda):
			t.Fatal("el worker no volvió a esperar")
		}
	}
	if err := parar(); err != nil {
		t.Errorf("Correr = %v; quiero nil al cancelar", err)
	}
}

// RNF-08: Despertar no bloquea aunque el worker no esté corriendo ni lo lea.
func TestWorker_DespertarNoBloquea(t *testing.T) {
	e := nuevoEntorno(t)
	hecho := make(chan struct{})
	go func() {
		for range 100 {
			e.ob.Despertar()
		}
		close(hecho)
	}()
	select {
	case <-hecho:
	case <-time.After(guarda):
		t.Fatal("Despertar bloqueó sin worker")
	}
}

// RNF-08 y precisión del plan: el tick llega por un canal inyectado.
func TestWorker_Tick(t *testing.T) {
	e := nuevoEntorno(t)
	vistos := avisador(e)
	tick := make(chan time.Time)
	parar := correr(t, e, tick)

	for i := range 5 {
		id := e.publicar("Prueba", map[string]any{"vuelta": i})
		select {
		case tick <- e.reloj.Ahora():
		case <-time.After(guarda):
			t.Fatal("el worker no leyó el tick")
		}
		esperarEvento(t, vistos, id, "tras el tick")
	}
	if err := parar(); err != nil {
		t.Errorf("Correr = %v; quiero nil al cancelar", err)
	}
}

// RNF-08: un evento que falla se reintenta cuando vence (reloj inyectado) y llega un tick.
func TestWorker_ReintentaAlVencer(t *testing.T) {
	e := nuevoEntorno(t)
	vistos := make(chan int, 16)
	llamadas := 0
	e.ob.Registrar("Prueba", manejadorFunc(func(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
		llamadas++
		vistos <- ev.Intento
		if llamadas == 1 {
			return outbox.Resultado{}, errors.New("sin conexión")
		}
		return outbox.Resultado{}, nil
	}), outbox.Politica{})
	tick := make(chan time.Time) // sin búfer: el envío sincroniza con el worker
	parar := correr(t, e, tick)
	enviarTick := func() {
		t.Helper()
		select {
		case tick <- e.reloj.Ahora():
		case <-time.After(guarda):
			t.Fatal("el worker no leyó el tick")
		}
	}

	id := e.publicar("Prueba", map[string]any{})
	e.ob.Despertar()
	select {
	case n := <-vistos:
		if n != 1 {
			t.Fatalf("primera entrega con Intento %d", n)
		}
	case <-time.After(guarda):
		t.Fatal("no hubo primera entrega")
	}
	// Que el worker termine de registrar la falla antes de mover el reloj:
	// si lee este tick, ya volvió a esperar.
	enviarTick()
	e.reloj.Avanzar(outbox.Espera(1))
	enviarTick()
	select {
	case n := <-vistos:
		if n != 2 {
			t.Errorf("segunda entrega con Intento %d; quiero 2", n)
		}
	case <-time.After(guarda):
		t.Fatal("no reintentó al vencer la espera")
	}
	// Que termine de marcarlo antes de cancelar (si se cancela a mitad, queda
	// EN_PROCESO y se recupera al arrancar: eso lo cubre reinicio_test.go).
	enviarTick()
	if err := parar(); err != nil {
		t.Errorf("Correr = %v; quiero nil", err)
	}
	if f := e.fila(id); f.estado != "PROCESADO" || f.intentos != 2 {
		t.Errorf("fila = %+v; quiero PROCESADO con 2 intentos", f)
	}
}

// RNF-08: Correr termina al cancelar el contexto, también si ya venía cancelado.
func TestWorker_TerminaAlCancelar(t *testing.T) {
	t.Run("cancelado enseguida", func(t *testing.T) {
		e := nuevoEntorno(t)
		parar := correr(t, e, make(chan time.Time))
		if err := parar(); err != nil {
			t.Errorf("Correr = %v; quiero nil", err)
		}
	})

	t.Run("cancelado a mitad de una pasada", func(t *testing.T) {
		e := nuevoEntorno(t)
		barrera := conBarrera(t, e)
		avisador(e)
		tick := make(chan time.Time)
		parar := correr(t, e, tick)
		frenarPasada(t, barrera, tick, e.reloj.Ahora()) // ya pasó cualquier chequeo inicial
		fin := make(chan error, 1)
		go func() { fin <- parar() }()
		barrera.soltar <- struct{}{}
		if err := <-fin; err != nil {
			t.Errorf("Correr = %v; quiero nil", err)
		}
	})

	t.Run("contexto ya cancelado", func(t *testing.T) {
		e := nuevoEntorno(t)
		ctx, cancelar := context.WithCancel(t.Context())
		cancelar()
		fin := make(chan error, 1)
		go func() { fin <- e.ob.Correr(ctx, nil) }()
		select {
		case err := <-fin:
			if err != nil {
				t.Errorf("Correr = %v; quiero nil", err)
			}
		case <-time.After(guarda):
			t.Fatal("Correr no terminó con el contexto cancelado")
		}
	})
}
