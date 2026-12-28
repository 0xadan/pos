package falso

import (
	"context"
	"sync"
	"testing"

	"pos/backend/internal/shared/reloj"
)

// B-033: el falso cuenta las llamadas con el candado tomado (se prueba con -race).
func TestOrdenesMP_DevolverSinCarrera_B033(t *testing.T) {
	f := NuevasOrdenesMP(reloj.Sistema{})
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(2)
		go func() { defer wg.Done(); _ = f.DevolverOrden(context.Background(), "TEST-qr-1", "ORD1", "k") }()
		go func() { defer wg.Done(); _, _ = f.ConsultarOrden(context.Background(), "TEST-qr-1", "ORD1") }()
	}
	wg.Wait()
	if n := f.Llamadas("TEST-qr-1"); n != 40 {
		t.Errorf("llamadas = %d; quiero 40", n)
	}
}
