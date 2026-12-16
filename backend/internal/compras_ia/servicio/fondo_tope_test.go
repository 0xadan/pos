// RF-56 RN-24 T-PC6-13: tope diario de «Quitar fondo» (foto_quitar_fondo_por_dia). El uso se
// registra en una transacción corta antes de llamar a la IA; un error de la IA también cuenta; el
// día corta a las 03:00:00Z (Buenos Aires).
package servicio_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/compras_ia/adaptadores/sqlite"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/registro"
)

func entornoConTope(t *testing.T, tope int) *entornoFondo {
	t.Helper()
	e := nuevoEntornoFondo(t, func(d *servicio.Deps) {
		d.Config.FotoQuitarFondoPorDia = tope
		d.UsosFondo = sqlite.NuevoUsosFondo(d.Base)
	})
	e.cargarClave()
	return e
}

func TestQuitarFondo_TopeDiario(t *testing.T) {
	e := entornoConTope(t, 2)
	a, _ := e.productoConFoto("A", jpegDeFoto(t, 20, 20))
	b, _ := e.productoConFoto("B", jpegDeFoto(t, 20, 20))
	c, _ := e.productoConFoto("C", jpegDeFoto(t, 20, 20))
	for _, id := range []int64{a, b} {
		if _, err := e.svc.QuitarFondo(conCaja(t), id); err != nil {
			t.Fatalf("QuitarFondo(%d) = %v", id, err)
		}
	}
	if _, err := e.svc.QuitarFondo(conCaja(t), c); !errors.Is(err, dominio.ErrTopeQuitarFondo) {
		t.Fatalf("tercero = %v; quiero ErrTopeQuitarFondo", err)
	}
	if e.llamadas() != 2 {
		t.Errorf("llamadas a la IA = %d; quiero 2 (el tope no llama)", e.llamadas())
	}
}

// Lo que se rechaza antes de la IA no cuenta: sin foto, ya sin fondo.
func TestQuitarFondo_TopeNoCuentaValidaciones(t *testing.T) {
	e := entornoConTope(t, 1)
	sin := e.producto("SinFoto", "", e.categoriaID("Almacén", "General"))
	if _, err := e.svc.QuitarFondo(conCaja(t), sin); !errors.Is(err, dominio.ErrSinFoto) {
		t.Fatalf("sin foto = %v", err)
	}
	ya, _ := e.productoConFoto("Ya", imagenConAlfa(t, 20, 20, true))
	if _, err := e.svc.QuitarFondo(conCaja(t), ya); !errors.Is(err, dominio.ErrYaSinFondo) {
		t.Fatalf("ya sin fondo = %v", err)
	}
	ok, _ := e.productoConFoto("Ok", jpegDeFoto(t, 20, 20))
	if _, err := e.svc.QuitarFondo(conCaja(t), ok); err != nil {
		t.Fatalf("el primero válido = %v (las validaciones no cuentan)", err)
	}
}

// Un error de la IA cuenta.
func TestQuitarFondo_TopeCuentaErrorDeIA(t *testing.T) {
	e := entornoConTope(t, 1)
	e.llm.ResponderFondo = func(context.Context, registro.Secreto, dominio.ImagenEntrada) ([]byte, error) {
		return nil, dominio.ErrLLMNoDisponible
	}
	a, _ := e.productoConFoto("A", jpegDeFoto(t, 20, 20))
	b, _ := e.productoConFoto("B", jpegDeFoto(t, 20, 20))
	if _, err := e.svc.QuitarFondo(conCaja(t), a); !errors.Is(err, dominio.ErrLLMNoDisponible) {
		t.Fatalf("primero = %v", err)
	}
	if _, err := e.svc.QuitarFondo(conCaja(t), b); !errors.Is(err, dominio.ErrTopeQuitarFondo) {
		t.Fatalf("segundo = %v; quiero tope", err)
	}
}

// El día local corta a las 03:00:00Z.
func TestQuitarFondo_TopeCorteDelDia(t *testing.T) {
	e := entornoConTope(t, 1)
	a, _ := e.productoConFoto("A", jpegDeFoto(t, 20, 20))
	b, _ := e.productoConFoto("B", jpegDeFoto(t, 20, 20))
	c, _ := e.productoConFoto("C", jpegDeFoto(t, 20, 20))
	e.reloj.Avanzar(time.Date(2026, 12, 2, 2, 59, 59, 0, time.UTC).Sub(inicio))
	if _, err := e.svc.QuitarFondo(conCaja(t), a); err != nil {
		t.Fatalf("02:59:59Z = %v", err)
	}
	if _, err := e.svc.QuitarFondo(conCaja(t), b); !errors.Is(err, dominio.ErrTopeQuitarFondo) {
		t.Fatalf("02:59:59Z segundo = %v; quiero tope", err)
	}
	e.reloj.Avanzar(time.Second) // 03:00:00Z: otro día local
	if _, err := e.svc.QuitarFondo(conCaja(t), c); err != nil {
		t.Fatalf("03:00:00Z = %v; quiero que ande", err)
	}
}

// Dos productos distintos a la vez con tope 1: exactamente uno pasa. Se corre con -race.
func TestQuitarFondo_TopeConcurrente(t *testing.T) {
	e := entornoConTope(t, 1)
	a, _ := e.productoConFoto("A", jpegDeFoto(t, 20, 20))
	b, _ := e.productoConFoto("B", jpegDeFoto(t, 20, 20))
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, id := range []int64{a, b} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = e.svc.QuitarFondo(conCaja(t), id)
		}()
	}
	wg.Wait()
	ok, tope := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, dominio.ErrTopeQuitarFondo):
			tope++
		default:
			t.Errorf("error inesperado: %v", err)
		}
	}
	if ok != 1 || tope != 1 {
		t.Errorf("ok=%d tope=%d; quiero 1 y 1", ok, tope)
	}
}

// RNF-06 (revisión F4 de T-PC6-13): sin registro de usos no se llama a la IA:
// «Quitar fondo» falla cerrado en lugar de quedar sin tope.
func TestQuitarFondo_SinRegistroFallaCerrado(t *testing.T) {
	e := nuevoEntornoFondo(t, func(d *servicio.Deps) { d.UsosFondo = nil })
	e.cargarClave()
	id, _ := e.productoConFoto("A", jpegDeFoto(t, 20, 20))
	if _, err := e.svc.QuitarFondo(conCaja(t), id); !errors.Is(err, dominio.ErrLLMNoDisponible) {
		t.Fatalf("err = %v; quiero ErrLLMNoDisponible", err)
	}
	if n := len(e.llm.LlamadasFondo()); n != 0 {
		t.Fatalf("la IA recibió %d pedidos sin tope", n)
	}
}
