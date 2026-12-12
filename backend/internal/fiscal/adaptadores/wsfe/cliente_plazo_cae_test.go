// RN-13 RN-10 @PC-3 (T-PC3-06, decisión del Dueño): FECAESolicitar tiene un timeout acotado (8 s, menor que la
// espera del CAE del ticket, 10 s) porque comparte worker con la impresión. Al vencer, el comprobante queda
// incierto (se resuelve con FECompConsultar antes de reintentar). Las demás operaciones no cambian de timeout.
package wsfe_test

import (
	"net/http"
	"testing"
	"time"

	"pos/backend/internal/fiscal/adaptadores/wsfe"
)

func lento(demora time.Duration, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(demora):
			h(w, r)
		case <-r.Context().Done():
		}
	}
}

// La constante: por debajo de la espera del CAE (10 s) y por encima de lo normal.
func TestPlazoSolicitarCAE_Constante(t *testing.T) {
	if wsfe.PlazoSolicitarCAE != 8*time.Second {
		t.Errorf("PlazoSolicitarCAE = %v; quiero 8 s", wsfe.PlazoSolicitarCAE)
	}
	if wsfe.PlazoSolicitarCAE >= 10*time.Second {
		t.Error("tiene que ser menor que la espera del CAE (10 s)")
	}
}

// FECAESolicitar vence con su plazo propio aunque el general sea largo: incierto, un solo pedido.
func TestFECAESolicitar_PlazoPropio_Incierto(t *testing.T) {
	s := nuevoServidor(t, lento(2*time.Second, texto(200, okResp().xml())))
	cl := wsfe.NuevoCliente(s.URL).ConTimeout(30 * time.Second).ConTimeoutCAE(150 * time.Millisecond)
	inicio := time.Now()
	r, err := cl.SolicitarCAE(t.Context(), auth, solicitud())
	if !esIncierto(err) || r.CAE != "" {
		t.Fatalf("err = %v, CAE %q; quiero ErrResultadoIncierto sin CAE", err, r.CAE)
	}
	if d := time.Since(inicio); d > time.Second {
		t.Errorf("tardó %v; tenía que vencer a los ~150 ms", d)
	}
	if s.pedidos.Load() != 1 {
		t.Errorf("pedidos = %d; quiero 1 (sin reintentos)", s.pedidos.Load())
	}
}

// El plazo acotado no toca a las demás operaciones: la misma demora no las corta.
func TestPlazoSolicitarCAE_NoAfectaOtrasOperaciones(t *testing.T) {
	s := nuevoServidor(t, lento(400*time.Millisecond, texto(200, ultimoResp("7", ""))))
	cl := wsfe.NuevoCliente(s.URL).ConTimeout(5 * time.Second).ConTimeoutCAE(100 * time.Millisecond)
	n, err := cl.UltimoAutorizado(t.Context(), auth, 1, 11)
	if err != nil || n != 7 {
		t.Fatalf("UltimoAutorizado = %d, %v; el plazo de FECAESolicitar no rige acá", n, err)
	}
}

// El timeout general más corto sigue mandando sobre el de FECAESolicitar.
func TestPlazoSolicitarCAE_MandaElMenor(t *testing.T) {
	s := nuevoServidor(t, lento(2*time.Second, texto(200, okResp().xml())))
	cl := wsfe.NuevoCliente(s.URL).ConTimeout(150 * time.Millisecond)
	inicio := time.Now()
	if _, err := cl.SolicitarCAE(t.Context(), auth, solicitud()); !esIncierto(err) {
		t.Fatalf("err = %v; quiero incierto", err)
	}
	if d := time.Since(inicio); d > time.Second {
		t.Errorf("tardó %v; el timeout general de 150 ms tenía que cortar", d)
	}
}
