// RN-10, RN-11, RN-19, CP-23 @PC-3 (T-PC3-02, tanda 3): WSFE falso, determinista y sin red.
//
// Contrato fijado (el stub de wsfe.go lo cumple sin lógica):
//
//	falso.NuevoWSFE() *WSFE (sin reloj: la fecha viene en la solicitud).
//	Numeración por (CUIT de auth, PtoVta, CbteTipo): Nro != último+1 o Fecha anterior a la del último -> *RechazoARCA 10016.
//	Sin CondicionIVAReceptorId -> dominio.ErrFaltaCondicionIVA (Validar). 10245 solo con Rechazar(10245).
//	CAE determinista de 14 dígitos; VenceCAE = FechaCbte(Fecha) + 10 días (yyyymmdd).
//	Perillas: Err (antes de emitir), EmitirYPerderRespuesta (emite y devuelve ErrResultadoIncierto),
//	TARechazadoVeces (las próximas N operaciones dan ErrTARechazado), Rechazar(codigo) (0 = apagado).
//	Registro: Llamadas() (todas las operaciones), Solicitudes(), Auths().
package falso_test

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"pos/backend/internal/fiscal/adaptadores/falso"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/dinero"
)

const cuitA = "20123456786"

var (
	hoy      = time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	reCAE14  = regexp.MustCompile(`^\d{14}$`)
	authA    = dominio.AuthWSFE{Token: "t", Sign: "s", CUIT: cuitA}
	importe  = dinero.Centavos(150000) // $ 1.500,00
	bgContxt = context.Background()
)

func pedido(pv int, nro int64, fecha time.Time) dominio.SolicitudCAE {
	return dominio.NuevaFacturaC(pv, nro, fecha, 99, 0, importe, 0)
}

func rechazo(t *testing.T, err error) *dominio.RechazoARCA {
	t.Helper()
	r, ok := errors.AsType[*dominio.RechazoARCA](err)
	if !ok {
		t.Fatalf("error = %v; quiero *RechazoARCA", err)
	}
	return r
}

func ultimo(t *testing.T, w *falso.WSFE, a dominio.AuthWSFE, pv int) int64 {
	t.Helper()
	n, err := w.UltimoAutorizado(bgContxt, a, pv, 11)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// RN-11 (numeración consecutiva), CP-23.
func TestWSFEFalso_Numeracion_RN11(t *testing.T) {
	w := falso.NuevoWSFE()
	if n := ultimo(t, w, authA, 3); n != 0 {
		t.Fatalf("último inicial = %d; quiero 0", n)
	}
	for nro := int64(1); nro <= 3; nro++ {
		r, err := w.SolicitarCAE(bgContxt, authA, pedido(3, nro, hoy))
		if err != nil || !reCAE14.MatchString(r.CAE) {
			t.Fatalf("nro %d: CAE %q, error %v; quiero 14 dígitos", nro, r.CAE, err)
		}
		if r.VenceCAE != "20261221" {
			t.Errorf("nro %d: VenceCAE %q; quiero 20261221 (fecha + 10 días)", nro, r.VenceCAE)
		}
	}
	if n := ultimo(t, w, authA, 3); n != 3 {
		t.Fatalf("último = %d; quiero 3", n)
	}

	for _, c := range []struct {
		nombre string
		nro    int64
		fecha  time.Time
	}{
		{"salto", 5, hoy},
		{"repetido", 3, hoy},
		{"fecha anterior a la del último", 4, hoy.AddDate(0, 0, -1)},
	} {
		t.Run(c.nombre+" -> 10016", func(t *testing.T) {
			_, err := w.SolicitarCAE(bgContxt, authA, pedido(3, c.nro, c.fecha))
			if !rechazo(t, err).Tiene(10016) {
				t.Errorf("error %v; quiero rechazo 10016", err)
			}
			if n := ultimo(t, w, authA, 3); n != 3 {
				t.Errorf("último = %d; el rechazo no emite (quiero 3)", n)
			}
		})
	}

	t.Run("el mismo día y el siguiente siguen", func(t *testing.T) {
		if _, err := w.SolicitarCAE(bgContxt, authA, pedido(3, 4, hoy)); err != nil {
			t.Fatal(err)
		}
		if _, err := w.SolicitarCAE(bgContxt, authA, pedido(3, 5, hoy.AddDate(0, 0, 1))); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("la numeración es por punto de venta, por CUIT y por tipo", func(t *testing.T) {
		if _, err := w.SolicitarCAE(bgContxt, authA, pedido(4, 1, hoy)); err != nil {
			t.Errorf("PV 4 arranca en 1: %v", err)
		}
		otro := dominio.AuthWSFE{Token: "t", Sign: "s", CUIT: "27123456780"}
		if _, err := w.SolicitarCAE(bgContxt, otro, pedido(3, 1, hoy)); err != nil {
			t.Errorf("otro CUIT arranca en 1: %v", err)
		}
		if n := ultimo(t, w, authA, 3); n != 5 {
			t.Errorf("último del CUIT A PV 3 = %d; quiero 5", n)
		}
	})
}

// RN-11, CP-23: el falso exige la condición como el real; la registrada es 5 por defecto.
func TestWSFEFalso_Condicion_CP23(t *testing.T) {
	w := falso.NuevoWSFE()
	sin := pedido(3, 1, hoy)
	sin.CondicionIVAReceptorId = 0
	if _, err := w.SolicitarCAE(bgContxt, authA, sin); !errors.Is(err, dominio.ErrFaltaCondicionIVA) {
		t.Fatalf("sin condición: error %v; quiero ErrFaltaCondicionIVA (no 10245)", err)
	}
	if n := ultimo(t, w, authA, 3); n != 0 {
		t.Errorf("no emite sin condición (último %d)", n)
	}
	if _, err := w.SolicitarCAE(bgContxt, authA, pedido(3, 1, hoy)); err != nil {
		t.Fatal(err)
	}
	if s := w.Solicitudes(); len(s) == 0 || s[len(s)-1].CondicionIVAReceptorId != 5 {
		t.Errorf("solicitudes %+v; quiero la última con condición 5", s)
	}
	w.Rechazar(10245)
	_, err := w.SolicitarCAE(bgContxt, authA, pedido(3, 2, hoy))
	if !rechazo(t, err).Tiene(10245) {
		t.Errorf("con Rechazar(10245): error %v", err)
	}
	if n := ultimo(t, w, authA, 3); n != 1 {
		t.Errorf("último = %d; el rechazo no emite (quiero 1)", n)
	}
	w.Rechazar(0)
	if _, err := w.SolicitarCAE(bgContxt, authA, pedido(3, 2, hoy)); err != nil {
		t.Errorf("con Rechazar(0) vuelve a emitir: %v", err)
	}
}

// RN-10: el CAE es determinista y consultable.
func TestWSFEFalso_CAEDeterminista_ConsultarComprobante(t *testing.T) {
	a, b := falso.NuevoWSFE(), falso.NuevoWSFE()
	ra, err := a.SolicitarCAE(bgContxt, authA, pedido(3, 1, hoy))
	if err != nil {
		t.Fatal(err)
	}
	rb, _ := b.SolicitarCAE(bgContxt, authA, pedido(3, 1, hoy))
	r2, _ := a.SolicitarCAE(bgContxt, authA, pedido(3, 2, hoy))
	if !reCAE14.MatchString(ra.CAE) || ra.CAE != rb.CAE || ra.CAE == r2.CAE {
		t.Errorf("CAE %q, %q (otra instancia), %q (nro 2); quiero 14 dígitos, igual en ambas y distinto por número", ra.CAE, rb.CAE, r2.CAE)
	}
	c, ok, err := a.ConsultarComprobante(bgContxt, authA, 3, 11, 1)
	if err != nil || !ok {
		t.Fatalf("consultar 1 = %v, %v", ok, err)
	}
	if c.CAE != ra.CAE || c.VenceCAE != ra.VenceCAE || c.Resultado != "A" || c.PtoVta != 3 || c.CbteTipo != 11 || c.Nro != 1 ||
		c.ImpTotalCentavos != importe || c.DocTipo != 99 || c.DocNro != 0 || c.CbteFch != "20261211" {
		t.Errorf("comprobante %+v no coincide con lo emitido", c)
	}
	if _, ok, err := a.ConsultarComprobante(bgContxt, authA, 3, 11, 9); ok || err != nil {
		t.Errorf("consultar inexistente = %v, %v; quiero false y sin error (602)", ok, err)
	}
}

// RN-10, RNF-13: se emitió pero la respuesta se perdió; Consultar devuelve el CAE.
func TestWSFEFalso_RespuestaPerdida_RN10(t *testing.T) {
	w := falso.NuevoWSFE()
	w.EmitirYPerderRespuesta = true
	r, err := w.SolicitarCAE(bgContxt, authA, pedido(3, 1, hoy))
	if !errors.Is(err, dominio.ErrResultadoIncierto) || r.CAE != "" {
		t.Fatalf("respuesta %+v, error %v; quiero incierto y sin CAE", r, err)
	}
	if n := ultimo(t, w, authA, 3); n != 1 {
		t.Errorf("último = %d; quiero 1 (ARCA sí emitió)", n)
	}
	c, ok, err := w.ConsultarComprobante(bgContxt, authA, 3, 11, 1)
	if err != nil || !ok || !reCAE14.MatchString(c.CAE) {
		t.Fatalf("consultar = %+v, %v, %v; quiero el CAE emitido", c, ok, err)
	}
	// Reintentar el mismo número ahora es 10016: por eso se consulta antes (T-PC3-03).
	w.EmitirYPerderRespuesta = false
	if _, err := w.SolicitarCAE(bgContxt, authA, pedido(3, 1, hoy)); !rechazo(t, err).Tiene(10016) {
		t.Errorf("reintento del mismo número: %v; quiero 10016", err)
	}
}

// Perillas Err y TARechazadoVeces, y registro de llamadas.
func TestWSFEFalso_Perillas(t *testing.T) {
	w := falso.NuevoWSFE()
	boom := errors.New("sin red")
	w.Err = boom
	if _, err := w.SolicitarCAE(bgContxt, authA, pedido(3, 1, hoy)); !errors.Is(err, boom) {
		t.Fatalf("Err: %v", err)
	}
	w.Err = nil
	if n := ultimo(t, w, authA, 3); n != 0 {
		t.Errorf("Err actúa antes de emitir (último %d)", n)
	}
	w.TARechazadoVeces = 2
	if _, err := w.UltimoAutorizado(bgContxt, authA, 3, 11); !errors.Is(err, dominio.ErrTARechazado) {
		t.Errorf("1.ª con TA rechazado: %v", err)
	}
	if _, err := w.SolicitarCAE(bgContxt, authA, pedido(3, 1, hoy)); !errors.Is(err, dominio.ErrTARechazado) {
		t.Errorf("2.ª con TA rechazado: %v", err)
	}
	if n := ultimo(t, w, authA, 3); n != 0 {
		t.Errorf("3.ª operación sana, último = %d; quiero 0 (el TA rechazado no emite)", n)
	}
	if w.Llamadas() != 5 || len(w.Auths()) != 5 || w.Auths()[4].CUIT != cuitA {
		t.Errorf("llamadas %d, auths %d; quiero 5 y 5", w.Llamadas(), len(w.Auths()))
	}
}

// RN-10, CP-24 @PC-3 (T-PC3-03, tanda T2): perillas nuevas del falso para probar la idempotencia.
//
//	EmitirPorFuera(cuit string, s dominio.SolicitudCAE): emite ese número como si lo hubiera hecho otro (la web de ARCA):
//	  avanza el último autorizado y ConsultarComprobante lo devuelve. No cuenta como Solicitud ni falla por numeración.
//	AlterarEmitido(cuit string, pv, tipo int, nro int64, monto dinero.Centavos): el comprobante ya emitido pasa a tener otro monto.
//	PerderRespuestaVeces int: las próximas N SolicitarCAE emiten y devuelven ErrResultadoIncierto (como TARechazadoVeces).

// RN-10 @PC-3 "Un número emitido por fuera ocupa la numeración"
func TestWSFEFalso_EmitirPorFuera_RN10(t *testing.T) {
	w := falso.NuevoWSFE()
	if _, err := w.SolicitarCAE(bgContxt, authA, pedido(3, 1, hoy)); err != nil {
		t.Fatal(err)
	}
	w.EmitirPorFuera(cuitA, pedido(3, 2, hoy))
	if n := ultimo(t, w, authA, 3); n != 2 {
		t.Fatalf("último = %d; quiero 2 (el 2 salió por fuera)", n)
	}
	c, ok, err := w.ConsultarComprobante(bgContxt, authA, 3, 11, 2)
	if err != nil || !ok || !reCAE14.MatchString(c.CAE) || c.ImpTotalCentavos != importe {
		t.Errorf("consulta del 2: %+v ok=%v err=%v; quiero el comprobante emitido", c, ok, err)
	}
	if got := len(w.Solicitudes()); got != 1 {
		t.Errorf("solicitudes = %d; lo de afuera no es una solicitud del POS (quiero 1)", got)
	}
	_, err = w.SolicitarCAE(bgContxt, authA, pedido(3, 2, hoy))
	if !rechazo(t, err).Tiene(10016) {
		t.Errorf("reenviar el 2 ocupado: error %v; quiero rechazo 10016", err)
	}
	if _, err := w.SolicitarCAE(bgContxt, authA, pedido(3, 3, hoy)); err != nil {
		t.Errorf("el siguiente (3) tiene que salir: %v", err)
	}
}

// RN-10, CP-24 @PC-3 "CAE con otro contenido no se adopta"
func TestWSFEFalso_AlterarEmitido_RN10(t *testing.T) {
	w := falso.NuevoWSFE()
	if _, err := w.SolicitarCAE(bgContxt, authA, pedido(3, 1, hoy)); err != nil {
		t.Fatal(err)
	}
	w.AlterarEmitido(cuitA, 3, 11, 1, 150001)
	c, ok, err := w.ConsultarComprobante(bgContxt, authA, 3, 11, 1)
	if err != nil || !ok || c.ImpTotalCentavos != 150001 {
		t.Errorf("consulta: %+v ok=%v err=%v; quiero monto 150001 ($1.500,01)", c, ok, err)
	}
	if c.DocTipo != 99 || c.CbteFch != "20261211" {
		t.Errorf("solo cambia el monto: %+v", c)
	}
}

// RN-10, CP-24 @PC-3 "La respuesta se pierde N veces"
func TestWSFEFalso_PerderRespuestaVeces_CP24(t *testing.T) {
	w := falso.NuevoWSFE()
	w.PerderRespuestaVeces = 2
	for nro := int64(1); nro <= 2; nro++ {
		r, err := w.SolicitarCAE(bgContxt, authA, pedido(3, nro, hoy))
		if !errors.Is(err, dominio.ErrResultadoIncierto) || r.CAE != "" {
			t.Fatalf("nro %d: CAE %q error %v; quiero incierto sin CAE", nro, r.CAE, err)
		}
	}
	if n := ultimo(t, w, authA, 3); n != 2 {
		t.Errorf("último = %d; quiero 2 (se emitió aunque la respuesta se perdió)", n)
	}
	c, ok, err := w.ConsultarComprobante(bgContxt, authA, 3, 11, 2)
	if err != nil || !ok || !reCAE14.MatchString(c.CAE) {
		t.Errorf("la consulta recupera el CAE del 2: %+v ok=%v err=%v", c, ok, err)
	}
	if r, err := w.SolicitarCAE(bgContxt, authA, pedido(3, 3, hoy)); err != nil || r.CAE == "" {
		t.Errorf("a la tercera responde: CAE %q error %v", r.CAE, err)
	}
	if w.PerderRespuestaVeces != 0 {
		t.Errorf("PerderRespuestaVeces = %d; quiero 0 (se descuenta)", w.PerderRespuestaVeces)
	}
}
