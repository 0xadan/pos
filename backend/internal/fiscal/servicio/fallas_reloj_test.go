// RNF-15 RN-10 RN-19 CP-24 ADR-0039 @PC-3 T-PC6-11 §7 "Reloj corrido" (fiscal): solo lo que ya
// garantizan RN-10 y ADR 0039. Con el reloj atrasado respecto del último comprobante de la
// serie, el falso rechaza (10016) y el comprobante sigue el camino de rechazo firme: sin número
// ni CAE, sin dos números en vuelo y sin huecos. Un salto adelante que vence el TA pide uno
// nuevo y no genera un segundo CAE.
package servicio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/fiscal/adaptadores/falso"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/servicio"
)

// RNF-15 RN-10 RN-19 ADR-0039 CP-24 @PC-3: reloj atrasado dos días respecto de la última factura.
func TestFallas_RelojCorrido_Fiscal_Atrasado(t *testing.T) {
	m := nuevoEm(t)
	primero := m.nuevo()
	m.debeEmitir(primero)
	f1 := m.debeFacturada(primero, 1)

	m.Reloj.Avanzar(-48 * time.Hour) // fecha del comprobante anterior a la del último autorizado
	atrasado := m.nuevo()
	var r *dominio.RechazoARCA
	if err := m.emitir(atrasado); !errors.As(err, &r) || !r.Tiene(10016) {
		t.Fatalf("Emitir con el reloj atrasado = %v; quiero *RechazoARCA 10016", err)
	}
	f := m.fila(atrasado)
	if f.Estado != "RechazadaARCA" || f.Numero.Valid || f.CAE.Valid {
		t.Fatalf("fila = %+v; quiero RechazadaARCA sin número ni CAE (ADR 0039)", f)
	}
	if n := m.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE estado = 'PendienteCAE'`); n != 0 {
		t.Fatalf("hay %d números en vuelo; quiero 0", n)
	}
	// El anterior no se tocó y ARCA no recibió un segundo CAE para el número 1.
	if g := m.fila(primero); g != f1 {
		t.Fatalf("el primer comprobante cambió: %+v → %+v", f1, g)
	}
	if n := m.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE numero = 1`); n != 1 {
		t.Fatalf("comprobantes con el número 1 = %d; quiero 1", n)
	}

	// Con el reloj de vuelta en hora, la serie sigue sin huecos ni repetidos.
	m.Reloj.Avanzar(48 * time.Hour)
	siguiente := m.nuevo()
	m.debeEmitir(siguiente)
	g := m.debeFacturada(siguiente, 2)
	if g.CAE.String == f1.CAE.String {
		t.Fatalf("CAE repetido %q entre el 1 y el 2", g.CAE.String)
	}
}

// RF-09 RN-10 CP-24 @PC-3: un salto adelante que vence el TA pide uno nuevo; reemitir lo ya emitido no genera otro CAE.
func TestFallas_RelojCorrido_Fiscal_SaltoAdelanteVenceTA(t *testing.T) {
	m := nuevoEm(t)
	primero := m.nuevo()
	m.debeEmitir(primero)
	f1 := m.debeFacturada(primero, 1)
	if n := m.WSAA.Llamadas(); n != 1 {
		t.Fatalf("llamadas a WSAA = %d; quiero 1", n)
	}

	m.Reloj.Avanzar(falso.DuracionTA + servicio.MargenTA + time.Hour) // el TA ya no sirve
	segundo := m.nuevo()
	m.debeEmitir(segundo)
	g := m.debeFacturada(segundo, 2)
	if n := m.WSAA.Llamadas(); n != 2 {
		t.Fatalf("llamadas a WSAA = %d; quiero 2 (un TA nuevo)", n)
	}
	if g.CAE.String == f1.CAE.String {
		t.Fatalf("CAE repetido %q", g.CAE.String)
	}

	// Reemitir el primero (entrega repetida del outbox) no vuelve a pedir CAE.
	solicitudes := len(m.w.Solicitudes())
	m.debeEmitir(primero)
	if h := m.fila(primero); h != f1 {
		t.Fatalf("el primero cambió: %+v → %+v", f1, h)
	}
	if n := len(m.w.Solicitudes()); n != solicitudes || n != 2 {
		t.Fatalf("SolicitarCAE = %d (antes %d); quiero 2 en total, sin uno más", n, solicitudes)
	}
}
