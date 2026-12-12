// RF-38, CP-11, RN-10 @PC-3 (T-PC3-07, tanda 1): el WSFE falso con Nota de Crédito.
//
// Contrato fijado: SolicitarCAE de un tipo 13 guarda el asociado y ConsultarComprobante lo devuelve en
// ComprobanteARCA.Asociados; si el asociado (CUIT del auth, su PV, tipo y número) no fue emitido antes, rechaza con
// *RechazoARCA código 10151 y no consume número. Una NC cuyo asociado tiene otro CUIT que el de auth también se rechaza.
package falso_test

import (
	"fmt"
	"testing"

	"pos/backend/internal/fiscal/adaptadores/falso"
	"pos/backend/internal/fiscal/dominio"
)

func ncContra(pv int, nro, nroAsoc int64) dominio.SolicitudCAE {
	return dominio.NuevaNotaCreditoC(pv, nro, hoy, 99, 0, 50000, 0,
		dominio.CbteAsoc{Tipo: 11, PtoVta: pv, Nro: nroAsoc, Cuit: cuitA, CbteFch: "20261211"})
}

// RF-38 RN-10 @PC-3 "El asociado tiene que existir"
func TestFalsoRechazaAsociadoInexistente(t *testing.T) {
	w := falso.NuevoWSFE()
	_, err := w.SolicitarCAE(bgContxt, authA, ncContra(3, 1, 40))
	r := rechazo(t, err)
	if len(r.Observaciones) != 1 || r.Observaciones[0].Codigo != 10151 {
		t.Fatalf("observaciones = %+v; quiero un rechazo 10151", r.Observaciones)
	}
	// El rechazo no consumió el número 1 de la serie 13.
	if _, err := w.SolicitarCAE(bgContxt, authA, pedido(3, 1, hoy)); err != nil {
		t.Fatalf("Factura C 1: %v", err)
	}
	if n, _ := w.UltimoAutorizado(bgContxt, authA, 3, 13); n != 0 {
		t.Errorf("último de la serie 13 = %d; quiero 0", n)
	}
}

// RF-38 CP-11 @PC-3: con la factura emitida, la NC sale y ARCA devuelve su asociado.
func TestFalsoNCGuardaYDevuelveAsociado(t *testing.T) {
	w := falso.NuevoWSFE()
	if _, err := w.SolicitarCAE(bgContxt, authA, pedido(3, 1, hoy)); err != nil {
		t.Fatal(err)
	}
	resp, err := w.SolicitarCAE(bgContxt, authA, ncContra(3, 1, 1))
	if err != nil || !reCAE14.MatchString(resp.CAE) {
		t.Fatalf("CAE = %q err = %v", resp.CAE, err)
	}
	c, ok, err := w.ConsultarComprobante(bgContxt, authA, 3, 13, 1)
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	quiero := []dominio.CbteAsoc{{Tipo: 11, PtoVta: 3, Nro: 1, Cuit: cuitA, CbteFch: "20261211"}}
	if c.CbteTipo != 13 || fmt.Sprint(c.Asociados) != fmt.Sprint(quiero) {
		t.Errorf("tipo %d, asociados %+v; quiero 13 y %+v", c.CbteTipo, c.Asociados, quiero)
	}
	// La serie 13 es independiente de la 11 (RN-10).
	if n, _ := w.UltimoAutorizado(bgContxt, authA, 3, 13); n != 1 {
		t.Errorf("último de la 13 = %d; quiero 1", n)
	}
}

// RF-38 RN-16 @PC-3: el asociado de otro CUIT no existe para este emisor.
func TestFalsoRechazaAsociadoDeOtroCUIT(t *testing.T) {
	w := falso.NuevoWSFE()
	if _, err := w.SolicitarCAE(bgContxt, authA, pedido(3, 1, hoy)); err != nil {
		t.Fatal(err)
	}
	s := ncContra(3, 1, 1)
	s.Asociado.Cuit = "20111111112"
	_, err := w.SolicitarCAE(bgContxt, authA, s)
	rechazo(t, err)
}
