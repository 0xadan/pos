// RN-03, ADR 0031, RF-77, Dueño @PC-2: el poller de la transferencia automática
// (ventana fija + 30 s, Revisar ahora, 429 y cortes). Reloj falso, sin
// time.Sleep. T-PC2-05, tanda 2.
package servicio_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	pagosdominio "pos/backend/internal/pagos/dominio"
)

// Dueño: pasada la ventana el intento sigue esperando (sin Vencido ni Timeout);
// el poller busca hasta hasta+30 s y después no sale a la red.
func TestPoller_PasadaLaVentana_SigueEsperando(t *testing.T) {
	e := nuevoEntornoTransf(t)
	v, _ := e.vender()
	t0 := e.reloj.Ahora()
	hasta := t0.Add(5 * time.Minute)
	tardio := e.pago(1001, hasta.Add(-time.Second), totalTransf) // MP lo indexa recién tarde

	e.irA(t0.Add(2 * time.Minute))
	n := e.mpp.llamadas()
	e.seguir()
	if e.mpp.llamadas() != n+1 {
		t.Fatalf("dentro de la ventana busca una vez por vuelta (%d -> %d)", n, e.mpp.llamadas())
	}
	for _, cuando := range []time.Time{hasta, hasta.Add(30 * time.Second)} {
		e.irA(cuando)
		n = e.mpp.llamadas()
		e.seguir()
		if e.mpp.llamadas() != n+1 {
			t.Errorf("a %v tiene que buscar (hasta + 30 s inclusive)", cuando.Sub(hasta))
		}
		e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
	}

	e.irA(hasta.Add(31 * time.Second))
	n = e.mpp.llamadas()
	e.seguir()
	e.seguir()
	e.irA(hasta.Add(time.Hour))
	e.seguir()
	if e.mpp.llamadas() != n {
		t.Errorf("pasados hasta+30 s hizo %d llamadas; quiero 0", e.mpp.llamadas()-n)
	}
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
	if a := e.actual(); a.Estado != "EsperandoPago" || a.SinConexion {
		t.Errorf("cobro = %+v; sigue esperando, sin corte", a)
	}
	if !slices.Contains(e.pos.PollersQRActivos(), e.cuentaT) {
		t.Error("la cuenta tiene que seguir viva (sin llamadas)")
	}

	// Revisar ahora repite la búsqueda con la misma ventana y encuentra el tardío.
	e.mpp.agregar(tardio)
	c, err := e.pos.VerificarCobroQR(conCaja(t))
	if err != nil || e.mpp.llamadas() != n+1 {
		t.Fatalf("Revisar ahora = %+v, %v (llamadas %d -> %d)", c, err, n, e.mpp.llamadas())
	}
	if f := e.mpp.ultimo(); !f.Desde.Equal(t0.Add(-3*time.Minute)) || !f.Hasta.Equal(hasta) {
		t.Errorf("la ventana cambió: %+v", f)
	}
	quieroIDs(t, c, 1001)
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
	e.sinPagos()
}

// ADR 0031: un 429 espera lo pedido; un corte habilita Manual; nada se confirma.
func TestPoller_429_400_NoConfirma(t *testing.T) {
	t.Run("429", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		v, _ := e.vender()
		t0 := e.reloj.Ahora()
		e.mpp.agregar(e.pago(1001, t0.Add(5*time.Second), totalTransf))
		e.mpp.fallar(&pagosdominio.LimiteMP{Espera: 5 * time.Second})
		n := e.mpp.llamadas()
		e.seguir()
		a := e.actual()
		if e.mpp.llamadas() != n+1 || !a.Limitado || a.ReintentoEn == nil || !a.ReintentoEn.Equal(t0.Add(5*time.Second)) || len(a.Candidatas) != 0 {
			t.Fatalf("tras el 429 = %+v (llamadas %d -> %d)", a, n, e.mpp.llamadas())
		}
		e.irA(t0.Add(2 * time.Second))
		e.seguir()
		_, err := e.pos.VerificarCobroQR(conCaja(t))
		if codigoPos(err) != "mp_limite" || !strings.Contains(mensajePos(err), "Probá en 3 s") || e.mpp.llamadas() != n+1 {
			t.Fatalf("Revisar ahora en espera = %v (llamadas %d); quiero mp_limite «Probá en 3 s» sin llamar", err, e.mpp.llamadas()-n)
		}
		e.sinPagos()
		e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")

		e.mpp.fallar(nil) // pasó la espera y Mercado Pago vuelve
		e.irA(t0.Add(5 * time.Second))
		e.seguir()
		a = e.actual()
		quieroIDs(t, a, 1001)
		if a.Limitado || e.mpp.llamadas() != n+2 {
			t.Errorf("tras la espera = %+v", a)
		}
		e.sinPagos() // aparece como tarjeta, no se cierra sola
	})
	t.Run("400, 5xx o sin conexión", func(t *testing.T) {
		e := nuevoEntornoTransf(t)
		v, _ := e.vender()
		e.mpp.agregar(e.pago(1001, e.reloj.Ahora().Add(5*time.Second), totalTransf))
		e.mpp.fallar(pagosdominio.ErrMPSinConexion)
		for i := range 2 {
			e.seguir()
			if e.actual().SinConexion {
				t.Fatalf("a la búsqueda %d ya avisa sin conexión", i+1)
			}
		}
		e.seguir()
		a := e.actual()
		if !a.SinConexion || a.Estado != "EsperandoPago" || len(a.Candidatas) != 0 {
			t.Fatalf("tras 3 búsquedas sin respuesta = %+v", a)
		}
		e.sinPagos()
		e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
		if _, err := e.pos.PasarCobroQRAManual(conCaja(t)); err != nil {
			t.Errorf("sin conexión se pasa a Manual: %v", err)
		}
		e.quieroEstados(v.ID, "EnCurso/Cancelado")
	})
}
