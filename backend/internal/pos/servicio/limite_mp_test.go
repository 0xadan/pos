// 429, RF-77, CU-01 Alt. D @PC-2 (T-PC2-04): cálculo puro de la espera por
// cuenta cuando Mercado Pago responde "demasiados pedidos". Prueba interna
// (package servicio): usa funciones y tipos sin exportar.
//
// Contrato esperado de limite_mp.go:
//
//	const esperaMinimaMP = 2 * time.Second; esperaMaximaMP = 120 * time.Second; limiteHastaManual = 60 * time.Second
//	type rachaLimiteMP struct{ Desde time.Time; Seguidos int } // valor cero = sin racha
//	func (r *rachaLimiteMP) Registrar(ahora time.Time, retryAfter time.Duration) time.Duration // espera hasta la próxima consulta
//	func (r rachaLimiteMP) Activa() bool
//	func (r rachaLimiteMP) HabilitaManual(ahora time.Time) bool // ahora-Desde >= limiteHastaManual
//	func (r *rachaLimiteMP) Cerrar()                            // primera respuesta válida
package servicio

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

func TestEsperaLimite_Tabla(t *testing.T) {
	s := time.Second
	t.Run("sin Retry-After: 4, 8, 16, 30, 30 s", func(t *testing.T) {
		var r rachaLimiteMP
		for i, quiero := range []time.Duration{4 * s, 8 * s, 16 * s, 30 * s, 30 * s, 30 * s} {
			if got := r.Registrar(t0, 0); got != quiero {
				t.Errorf("429 número %d: espera %v; quiero %v", i+1, got, quiero)
			}
		}
	})
	casos := []struct {
		nombre     string
		retryAfter time.Duration
		quiero     time.Duration
	}{
		{"Retry-After 5 s se respeta", 5 * s, 5 * s},
		{"Retry-After 1 s sube al mínimo de 2 s", 1 * s, 2 * s},
		{"Retry-After de 2 s justo", 2 * s, 2 * s},
		{"Retry-After de 120 s justo", 120 * s, 120 * s},
		{"Retry-After de 9999 s baja al tope de 120 s", 9999 * s, 120 * s},
	}
	for _, k := range casos {
		var r rachaLimiteMP
		if got := r.Registrar(t0, k.retryAfter); got != k.quiero {
			t.Errorf("%s: %v; quiero %v", k.nombre, got, k.quiero)
		}
		// En una racha, el encabezado manda sobre el crecimiento.
		if got := r.Registrar(t0.Add(k.quiero), k.retryAfter); got != k.quiero {
			t.Errorf("%s (segundo 429): %v; quiero %v", k.nombre, got, k.quiero)
		}
	}
	t.Run("la primera respuesta válida vuelve a empezar", func(t *testing.T) {
		var r rachaLimiteMP
		r.Registrar(t0, 0)
		r.Registrar(t0.Add(4*s), 0)
		r.Cerrar()
		if r.Activa() {
			t.Error("la racha sigue activa tras Cerrar")
		}
		if got := r.Registrar(t0.Add(time.Hour), 0); got != 4*s {
			t.Errorf("primer 429 de la racha nueva: %v; quiero 4 s", got)
		}
	})
}

func TestLimiteHastaManual_Tabla(t *testing.T) {
	s := time.Second
	if limiteHastaManual != 60*s {
		t.Fatalf("limiteHastaManual = %v; quiero 60 s", limiteHastaManual)
	}
	var r rachaLimiteMP
	if r.Activa() || r.HabilitaManual(t0.Add(time.Hour)) {
		t.Fatal("sin racha no hay espera ni Manual")
	}
	r.Registrar(t0, 0)
	if !r.Activa() {
		t.Fatal("tras el primer 429 la racha está activa")
	}
	for _, k := range []struct {
		desde  time.Duration
		quiero bool
	}{{0, false}, {30 * s, false}, {59 * s, false}, {59*s + 999*time.Millisecond, false}, {60 * s, true}, {61 * s, true}, {10 * time.Minute, true}} {
		if got := r.HabilitaManual(t0.Add(k.desde)); got != k.quiero {
			t.Errorf("racha de %v: HabilitaManual = %v; quiero %v", k.desde, got, k.quiero)
		}
	}
	// Los 429 siguientes no corren el comienzo de la racha.
	r.Registrar(t0.Add(50*s), 0)
	if !r.HabilitaManual(t0.Add(60 * s)) {
		t.Error("el comienzo de la racha es el primer 429, no el último")
	}
	// Al salir de la racha, se borra.
	r.Cerrar()
	if r.Activa() || r.HabilitaManual(t0.Add(time.Hour)) {
		t.Error("tras Cerrar no queda racha ni Manual")
	}
	r.Registrar(t0.Add(2*time.Hour), 0)
	if r.HabilitaManual(t0.Add(2*time.Hour + 59*s)) {
		t.Error("la racha nueva empieza de cero")
	}
}
