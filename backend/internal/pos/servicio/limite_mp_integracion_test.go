// 429, RF-77, CU-01 Alt. C y D, RNF-13, H3 @PC-2 (T-PC2-04, tanda 2): el
// poller ante "Mercado Pago pide esperar". SQLite temporal, reloj falso, sin
// time.Sleep. La espera es por cuenta (el límite es por token).
package servicio_test

import (
	"strings"
	"testing"
	"time"
)

const seg = time.Second

// 429: sin Retry-After la espera crece 4, 8, 16, 30, 30 s; no suma fallos ni
// envíos (no se vuelve "sin conexión" ni Timeout antes de los 60 s).
func TestPoller_429SinRetryAfter_EsperaCreciente_NoCuentaFallo(t *testing.T) {
	e := nuevoEntornoPoller(t)
	v, _ := e.vender()
	e.limite("consultar", tokenA, 0)
	t0 := e.reloj.Ahora()
	pasos := []struct {
		seg       time.Duration
		consultas int
	}{{0, 1}, {2, 1}, {3, 1}, {4, 2}, {11, 2}, {12, 3}, {27, 3}, {28, 4}, {57, 4}, {58, 5}, {87, 5}, {88, 6}}
	for _, p := range pasos {
		e.irA(t0.Add(p.seg * seg))
		e.seguir()
		if got := e.espia.contar("consultar", tokenA); got != p.consultas {
			t.Fatalf("a los %d s: %d consultas; quiero %d", p.seg, got, p.consultas)
		}
		a := e.actual()
		if p.seg < 60 && (a.SinConexion || !a.Limitado) {
			t.Fatalf("a los %d s: %+v; quiero limitado y sin sin_conexion (un 429 no es corte de red)", p.seg, a)
		}
		if p.seg == 0 && (a.ReintentoEn == nil || !a.ReintentoEn.Equal(t0.Add(4*seg))) {
			t.Fatalf("reintento_en = %v; quiero %v", a.ReintentoEn, t0.Add(4*seg))
		}
	}
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago") // nunca Timeout por 429
}

// 429 con Retry-After: se respeta; la primera respuesta válida limpia la espera.
func TestPoller_429ConRetryAfter_RespetaEspera_YVuelveA2sAlExito(t *testing.T) {
	e := nuevoEntornoPoller(t)
	e.vender()
	e.limite("consultar", tokenA, 5*seg)
	t0 := e.reloj.Ahora()
	e.seguir()
	if a := e.actual(); !a.Limitado || a.ReintentoEn == nil || !a.ReintentoEn.Equal(t0.Add(5*seg)) {
		t.Fatalf("tras el 429 = %+v; quiero limitado con reintento_en a 5 s", a)
	}
	e.irA(t0.Add(4*seg + 999*time.Millisecond))
	e.seguir()
	if n := e.espia.contar("consultar", tokenA); n != 1 {
		t.Fatalf("a 4,999 s hubo %d consultas; quiero 1", n)
	}
	e.espia.fallar("consultar", tokenA, nil) // Mercado Pago vuelve
	e.irA(t0.Add(5 * seg))
	e.seguir()
	if n := e.espia.contar("consultar", tokenA); n != 2 {
		t.Fatalf("a los 5 s hubo %d consultas; quiero 2", n)
	}
	if a := e.actual(); a.Limitado || a.ReintentoEn != nil || a.SinConexion {
		t.Errorf("tras la respuesta válida = %+v; quiero sin espera", a)
	}
	// Vuelve al ritmo de 2 s: otra consulta a los 2 s.
	e.irA(t0.Add(7 * seg))
	e.seguir()
	if n := e.espia.contar("consultar", tokenA); n != 3 {
		t.Errorf("a los 2 s de la respuesta válida hubo %d consultas; quiero 3", n)
	}
	// Un 429 nuevo empieza otra vez en 4 s (no sigue creciendo).
	e.limite("consultar", tokenA, 0)
	e.irA(t0.Add(9 * seg))
	e.seguir()
	if a := e.actual(); a.ReintentoEn == nil || !a.ReintentoEn.Equal(t0.Add(13*seg)) {
		t.Errorf("racha nueva: reintento_en = %v; quiero %v", a.ReintentoEn, t0.Add(13*seg))
	}
}

// Decisión 5: el límite es por token; una cuenta en espera no frena a la otra.
func TestPoller_429_EsPorCuenta_NoFrenaOtraCuenta(t *testing.T) {
	e := nuevoEntornoPoller(t)
	e.agregarCuentaB()
	e.vender()
	e.venderEnCelular()
	e.limite("consultar", tokenA, 0)
	t0 := e.reloj.Ahora()
	e.seguir()
	for _, d := range []time.Duration{2, 4, 6} {
		e.irA(t0.Add(d * seg))
		e.seguir()
	}
	if b := e.espia.contar("consultar", tokenB); b != 4 {
		t.Errorf("cuenta B (sin límite) hizo %d consultas en 4 vueltas; quiero 4", b)
	}
	if a := e.espia.contar("consultar", tokenA); a != 2 { // t=0 y t=4
		t.Errorf("cuenta A (limitada) hizo %d consultas; quiero 2 (a los 0 s y a los 4 s)", a)
	}
}

// RF-77, CU-01 Alt. D: 59 s de espera no habilitan Manual; 60 s sí, con el mensaje nuevo.
func TestPoller_429_60s_HabilitaManual_ConMensajeNuevo(t *testing.T) {
	e := nuevoEntornoPoller(t)
	v, _ := e.vender()
	e.limite("consultar", tokenA, 0)
	t0 := e.reloj.Ahora()
	for s := time.Duration(0); s <= 60; s++ {
		e.irA(t0.Add(s * seg))
		e.seguir()
		switch s {
		case 59:
			a := e.actual()
			if a.SinConexion {
				t.Fatalf("a los 59 s: %+v; Manual no se habilita todavía", a)
			}
			if _, err := e.pos.PasarCobroQRAManual(conCaja(t)); codigoPos(err) != "mp_responde" {
				t.Fatalf("Manual a los 59 s: %v; quiero mp_responde", err)
			}
		case 60:
			a := e.actual()
			if !a.SinConexion || !strings.Contains(a.Mensaje, "sigue pidiendo esperar") || !strings.Contains(a.Mensaje, "cobrá QR a mano") {
				t.Fatalf("a los 60 s: %+v; quiero sin_conexion y el mensaje «Mercado Pago sigue pidiendo esperar…»", a)
			}
		}
	}
	if _, err := e.pos.PasarCobroQRAManual(conCaja(t)); err != nil {
		t.Fatalf("Manual a los 60 s: %v", err)
	}
	e.quieroEstados(v.ID, "EnCurso/Timeout")
}

// RNF-13: Verificar y Cancelar no salen a la red antes de la próxima consulta.
func TestPoller_429_VerificarYCancelar_NoSalenAntesDeProxima(t *testing.T) {
	e := nuevoEntornoPoller(t)
	e.vender()
	e.limite("consultar", tokenA, 0)
	t0 := e.reloj.Ahora()
	e.seguir() // 429: próxima consulta a los 4 s
	e.irA(t0.Add(seg))
	for nombre, f := range map[string]func() error{
		"Verificar": func() error { _, err := e.pos.VerificarCobroQR(conCaja(t)); return err },
		"Cancelar":  func() error { _, err := e.pos.CancelarCobroQR(conCaja(t)); return err },
	} {
		err := f()
		if codigoPos(err) != "mp_limite" || !strings.Contains(err.Error(), "Probá en 3 s") {
			t.Errorf("%s a 1 s del 429 = %v; quiero mp_limite «Probá en 3 s»", nombre, err)
		}
	}
	if c, k := e.espia.contar("consultar", tokenA), e.espia.contar("cancelar", tokenA); c != 1 || k != 0 {
		t.Errorf("llamadas a MP: consultar = %d, cancelar = %d; quiero 1 y 0", c, k)
	}
	// Pasado el momento, el cajero sí sale a la red.
	e.irA(t0.Add(4 * seg))
	_, _ = e.pos.VerificarCobroQR(conCaja(t))
	if c := e.espia.contar("consultar", tokenA); c != 2 {
		t.Errorf("consultar a los 4 s = %d; quiero 2", c)
	}
}

// CU-01 Alt. C: con la cuenta limitada no se cierra nada; al volver MP, el
// intento vencido se cancela y se consulta antes de cerrarlo.
func TestPoller_429_IntentoVence_CancelaYConsultaAntesDeCerrar(t *testing.T) {
	e := nuevoEntornoPoller(t)
	v, c := e.vender()
	e.limite("consultar", tokenA, 0)
	e.seguir() // 429
	e.irA(c.VenceEn.Add(31 * seg))
	e.seguir() // sigue el 429: no se puede cerrar a ciegas
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
	if k := e.espia.contar("cancelar", tokenA); k != 0 {
		t.Fatalf("canceló %d veces con la cuenta limitada; quiero 0", k)
	}
	e.espia.fallar("consultar", tokenA, nil)
	e.irA(e.reloj.Ahora().Add(time.Minute)) // pasó cualquier espera
	e.seguir()
	e.quieroEstados(v.ID, "EnCurso/Cancelado")
	sec := e.espia.secuencia(tokenA)
	if n := len(sec); n < 3 || sec[n-3] != "consultar" || sec[n-2] != "cancelar" || sec[n-1] != "consultar" {
		t.Errorf("secuencia final = %v; quiero ... consultar, cancelar, consultar", sec)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", "COBRO_QR_SIN_CONFIRMAR"); n != 0 {
		t.Errorf("auditó COBRO_QR_SIN_CONFIRMAR (%d) con la orden confirmada como cancelada", n)
	}
}

// RNF-13, H3, idempotencia: un 429 al crear la orden no es rechazo ni
// reenvío a ciegas: se repite el MISMO pedido (clave y cuerpo) cuando toca.
func TestPoller_429_EnPOSTCreacion_NoEsRechazoNiReenvioCiego(t *testing.T) {
	e := nuevoEntornoPoller(t)
	v := e.escanear("7791111111111", 1)
	e.limite("crear", tokenA, 0)
	t0 := e.reloj.Ahora()
	c := e.iniciar()
	if !c.Limitado {
		t.Errorf("Iniciar con 429 = %+v; quiero limitado", c)
	}
	e.quieroEstados(v.ID, "EsperandoPago/Creado")
	crear := func() int { return e.espia.contar("crear", tokenA) }
	if crear() != 1 {
		t.Fatalf("creaciones tras Iniciar = %d; quiero 1", crear())
	}
	e.irA(t0.Add(2 * seg))
	e.seguir()
	if crear() != 1 {
		t.Fatalf("a los 2 s hubo %d creaciones; quiero 1 (espera de 4 s)", crear())
	}
	// 4 + 8 + 16 + 30 s: cuatro reintentos más, mucho más que los 4 envíos
	// máximos de un fallo de red, y sigue Creado (no Timeout ni Rechazado).
	for i, s := range []time.Duration{4, 12, 28, 58} {
		e.irA(t0.Add(s * seg))
		e.seguir()
		if crear() != i+2 {
			t.Fatalf("a los %d s: %d creaciones; quiero %d", s, crear(), i+2)
		}
		e.quieroEstados(v.ID, "EsperandoPago/Creado")
	}
	e.espia.fallar("crear", tokenA, nil)
	e.irA(t0.Add(88 * seg))
	e.seguir()
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
	if len(e.espia.pedidos) != 6 {
		t.Fatalf("pedidos de creación = %d; quiero 6", len(e.espia.pedidos))
	}
	for i, p := range e.espia.pedidos {
		if p != e.espia.pedidos[0] {
			t.Errorf("pedido %d = %+v; quiero el mismo que el primero %+v (misma clave y cuerpo)", i, p, e.espia.pedidos[0])
		}
	}
	if p := e.espia.pedidos[0]; p.ClaveIdempotencia == "" || !strings.HasSuffix(p.ReferenciaExterna, "-1") {
		t.Errorf("pedido = %+v; quiero clave de idempotencia y referencia venta-N-1", p)
	}
}
