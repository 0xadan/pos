// RN-10 RNF-13 RNF-08 CP-24 CP-48 @PC-3 T-PC6-11 §4 "Ventanas de corte fiscal": solo las
// ventanas que no tenían prueba (la matriz está en docs/tareas/T-PC6-11/03-implementacion.md).
// Un corte real deja el evento EN_PROCESO: se arma con SQL, como en CP-24 del manejador.
package servicio_test

import (
	"bytes"
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/outbox"
)

// reiniciar arma el reinicio: Emisor y Outbox nuevos sobre la misma base y el mismo ARCA, y recupera huérfanos.
func (m *mj) reiniciar(esperado int) *mj {
	m.T.Helper()
	r := m.conOutboxDe(m.emisorCon(m.esp), &bytes.Buffer{})
	n, err := r.o.RecuperarHuerfanos(m.Ctx)
	if err != nil || n != esperado {
		m.T.Fatalf("RecuperarHuerfanos = (%d, %v); quiero (%d, nil)", n, err, esperado)
	}
	m.Reloj.Avanzar(outbox.EsperaMaxima)
	return r
}

// Ventana 2 (número reservado sin envío): el proceso muere después de guardar número y fecha y
// antes de que el pedido salga hacia ARCA. Al reiniciar se consulta y se reenvía el MISMO número.
func TestFallas_CorteFiscal_NumeroReservadoSinEnvio_RN10(t *testing.T) {
	m := nuevoMj(t)
	id := m.nuevo()
	ev := m.publicar(id)
	m.esp.guion = []paso{func(dominio.SolicitudCAE) (dominio.RespuestaCAE, error) { panic("corte antes de enviar") }}
	func() {
		defer func() { _ = recover() }()
		_ = m.emitir(id)
	}()
	m.debePendiente(id, 1)
	if n := len(m.w.Solicitudes()); n != 0 {
		t.Fatalf("ARCA recibió %d solicitudes antes del corte; quiero 0", n)
	}
	m.SQL(`UPDATE outbox SET estado = 'EN_PROCESO' WHERE id = ?`, ev)

	r := m.reiniciar(1)
	r.procesar()
	r.debeFacturada(id, 1)
	if n := len(m.w.Solicitudes()); n != 1 {
		t.Fatalf("ARCA recibió %d solicitudes; quiero 1 (el mismo número, sin otro)", n)
	}
	if n := m.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE numero IS NOT NULL`); n != 1 {
		t.Fatalf("comprobantes con número = %d; quiero 1", n)
	}
	if e := r.evento(ev); e.Estado != "PROCESADO" {
		t.Fatalf("evento %+v; quiero PROCESADO", e)
	}
	r.nadaPendiente()
}

// Ventana 4 (CAE guardado y evento sin PROCESADO): la entrega vuelve y no llama a ARCA ni a WSAA.
func TestFallas_CorteFiscal_CAEGuardadoEventoSinProcesar_RN10(t *testing.T) {
	m := nuevoMj(t)
	id := m.nuevo()
	ev := m.publicar(id)
	m.debeEmitir(id) // el CAE queda guardado; el proceso muere antes de cerrar el evento
	f := m.debeFacturada(id, 1)
	m.SQL(`UPDATE outbox SET estado = 'EN_PROCESO' WHERE id = ?`, ev)
	llamadas, ta := m.w.Llamadas(), m.WSAA.Llamadas()

	r := m.reiniciar(1)
	r.procesar()
	if g := r.fila(id); g != f {
		t.Fatalf("fila %+v; quiero la misma %+v", g, f)
	}
	if m.w.Llamadas() != llamadas || m.WSAA.Llamadas() != ta {
		t.Fatalf("la reentrega llamó a ARCA (%d) o a WSAA (%d); quiero 0 y 0", m.w.Llamadas()-llamadas, m.WSAA.Llamadas()-ta)
	}
	if n := len(m.w.Solicitudes()); n != 1 {
		t.Fatalf("SolicitarCAE = %d; quiero 1", n)
	}
	if e := r.evento(ev); e.Estado != "PROCESADO" || e.Error.Valid {
		t.Fatalf("evento %+v; quiero PROCESADO sin error", e)
	}
	r.nadaPendiente()
}

// Ventana 1 (evento de facturación EN_PROCESO sin comprobante todavía): tras el reinicio sale
// exactamente 1 comprobante por pago y 1 pedido de emisión, y una entrega más no agrega nada.
func TestFallas_CorteFiscal_FacturacionEnProcesoSinComprobante_RN10(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: cuitB})
	ev := f.pedirVenta(v.ID, nil)
	f.SQL(`UPDATE outbox SET estado = 'EN_PROCESO' WHERE id = ?`, ev) // tomado y el proceso murió antes de escribir
	if cs := f.comprobantes(); len(cs) != 0 {
		t.Fatalf("comprobantes antes del reinicio = %+v; quiero 0", cs)
	}

	if n, err := f.o.RecuperarHuerfanos(f.Ctx); err != nil || n != 1 {
		t.Fatalf("RecuperarHuerfanos = (%d, %v); quiero (1, nil)", n, err)
	}
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 {
		t.Fatalf("comprobantes = %+v; quiero 1", cs)
	}
	f.exigirEmisionPorFila(cs)
	if est, _, _ := f.estadoEvento(ev); est != "PROCESADO" {
		t.Fatalf("evento %s; quiero PROCESADO", est)
	}

	// Entrega repetida (al menos una vez): nada nuevo.
	f.pedirVenta(v.ID, nil)
	f.procesar()
	if cs := f.comprobantes(); len(cs) != 1 {
		t.Fatalf("comprobantes tras otra entrega = %+v; quiero 1", cs)
	}
	if em := f.emisiones(); len(em) != 1 {
		t.Fatalf("emisiones = %v; quiero 1", em)
	}
}
