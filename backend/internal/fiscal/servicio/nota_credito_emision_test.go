// RF-38 CP-11 RN-10 RN-11 RN-16 RN-04 @PC-3 (T-PC3-07, tanda 2): emisión de la Nota de Crédito C (tipo 13) con el Emisor
// de ADR 0039: CbtesAsoc y condición IVA en el pedido, serie 13 propia, FECompConsultar antes de reenviar, rechazo que
// libera el saldo, entrega repetida sin duplicar, y la factura que pasa a ConNCParcial/AnuladaConNC con el CAE de la NC.
// SQLite temporal, WSFE falso, reloj falso. Importes en centavos ($1.500 = 150.000).
//
// Símbolos nuevos que fijan estas pruebas: fiscaltest.(*Entorno).NuevaNC y .Facturar (ya escritos).
package servicio_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
)

// facturaEmitida crea y emite una Factura C de $1.500 (receptor DNI 30.123.456) y devuelve su id.
func (m *em) facturaEmitida() int64 {
	m.T.Helper()
	id := m.NuevoComprobante(m.cuit, fiscaltest.DatosComprobante{DocTipo: 96, DocNro: 30123456})
	m.debeEmitir(id)
	return id
}

func (m *em) estado(id int64) string { return m.fila(id).Estado }

// ultimaSolicitud13 devuelve el último pedido de CAE de tipo 13 que recibió ARCA.
func (m *em) solicitudes13() []dominio.SolicitudCAE {
	var out []dominio.SolicitudCAE
	for _, s := range m.w.Solicitudes() {
		if s.CbteTipo == 13 {
			out = append(out, s)
		}
	}
	return out
}

// RF-38 CP-11 RN-11 RN-16: la NC lleva el comprobante asociado (tipo 11, PV, número, CUIT, fecha de la factura), el
// receptor y la condición IVA de la factura; el CAE de la NC deja la factura en ConNCParcial.
func TestEmitirNC_LlevaCbtesAsocYCondicionIVA(t *testing.T) {
	m := nuevoEm(t)
	fac := m.facturaEmitida() // fecha 2026-12-11
	m.Reloj.Avanzar(24 * time.Hour)
	nc := m.NuevaNC(fac, 50000)
	m.debeEmitir(nc)

	sol := m.solicitudes13()
	if len(sol) != 1 {
		t.Fatalf("ARCA recibió %d pedidos tipo 13; quiero 1", len(sol))
	}
	s := sol[0]
	if s.PtoVta != puntoVenta || s.Nro != 1 || s.ImpTotalCentavos != 50000 || s.DocTipo != 96 || s.DocNro != 30123456 ||
		s.CondicionIVAReceptorId != 5 || s.Concepto != 1 {
		t.Errorf("pedido = %+v; quiero PV %d, nº 1, $500, DNI 30123456, condición 5", s, puntoVenta)
	}
	quiero := dominio.CbteAsoc{Tipo: 11, PtoVta: puntoVenta, Nro: 1, Cuit: m.cuit, CbteFch: "20261211"}
	if s.Asociado == nil || *s.Asociado != quiero {
		t.Errorf("CbtesAsoc = %+v; quiero %+v (la fecha es la de la factura, no la de hoy)", s.Asociado, quiero)
	}
	if got := dominio.FechaCbte(s.Fecha); got != "20261212" {
		t.Errorf("fecha de la NC = %s; quiero 20261212 (la de hoy)", got)
	}
	f := m.debeFacturada(nc, 1)
	if f.CAE.String == "" {
		t.Error("la NC no tiene CAE")
	}
	var cuit, doc string
	var tipoDoc, cond, pv int
	var monto, asoc, venta, ventaFac int64
	if err := m.Base.Lector().QueryRowContext(t.Context(), `SELECT n.cuit, n.punto_venta, n.doc_tipo, n.doc_nro, n.condicion_iva_receptor,
		n.monto_centavos, n.cbte_asociado_id, n.venta_id, f.venta_id FROM comprobante_fiscal n JOIN comprobante_fiscal f ON f.id = n.cbte_asociado_id
		WHERE n.id = ?`, nc).Scan(&cuit, &pv, &tipoDoc, &doc, &cond, &monto, &asoc, &venta, &ventaFac); err != nil {
		t.Fatal(err)
	}
	if cuit != m.cuit || pv != puntoVenta || tipoDoc != 96 || doc != "30123456" || cond != 5 || monto != 50000 || asoc != fac || venta != ventaFac {
		t.Errorf("NC guardada = %s/%d doc %d/%s cond %d monto %d asoc %d venta %d/%d; quiero copia de la factura", cuit, pv, tipoDoc, doc, cond, monto, asoc, venta, ventaFac)
	}
	if got := m.estado(fac); got != "ConNCParcial" {
		t.Errorf("factura = %s; quiero ConNCParcial (NC con CAE por $500 de $1.500)", got)
	}
}

// RF-38 CP-11: dos NC parciales que suman el monto dejan la factura AnuladaConNC; una NC total, también.
func TestEmitirNC_TotalAnulaLaFactura(t *testing.T) {
	m := nuevoEm(t)
	fac := m.facturaEmitida()
	n1 := m.NuevaNC(fac, 50000)
	m.debeEmitir(n1)
	if got := m.estado(fac); got != "ConNCParcial" {
		t.Fatalf("tras $500: %s; quiero ConNCParcial", got)
	}
	n2 := m.NuevaNC(fac, 100000)
	m.debeEmitir(n2)
	m.debeFacturada(n2, 2)
	if got := m.estado(fac); got != "AnuladaConNC" {
		t.Errorf("tras $500 + $1.000: %s; quiero AnuladaConNC", got)
	}

	g := nuevoEm(t)
	fac2 := g.facturaEmitida()
	g.debeEmitir(g.NuevaNC(fac2, 150000))
	if got := g.estado(fac2); got != "AnuladaConNC" {
		t.Errorf("NC por el total: %s; quiero AnuladaConNC directo", got)
	}
}

// ADR 0039: la serie 13 de un CUIT + PV es propia; ni numera con la 11 ni la frena una factura incierta.
func TestSerie13IndependienteDe11(t *testing.T) {
	m := nuevoEm(t)
	fac := m.facturaEmitida() // Factura Nº 1
	otra := m.nuevo()
	m.esp.guion = []paso{incierto}
	esperarError(t, m.emitir(otra), dominio.ErrResultadoIncierto) // la 11 Nº 2 queda en vuelo
	m.debePendiente(otra, 2)

	nc := m.NuevaNC(fac, 50000)
	m.debeEmitir(nc) // no espera a la serie 11
	m.debeFacturada(nc, 1)
	if got := m.solicitudes13()[0].Nro; got != 1 {
		t.Errorf("la primera NC es la Nº %d; quiero 1 (serie 13 propia)", got)
	}
	// Al revés: una NC incierta no frena la emisión de facturas.
	m2 := nuevoEm(t)
	fac2 := m2.facturaEmitida()
	m2.w.PerderRespuestaVeces = 1
	nc2 := m2.NuevaNC(fac2, 50000)
	esperarError(t, m2.emitir(nc2), dominio.ErrResultadoIncierto)
	m2.debePendiente(nc2, 1)
	m2.debeEmitir(m2.nuevo()) // la Factura Nº 2 sale igual
}

// RN-10 CP-24: ARCA emitió la NC y la respuesta se perdió; el reintento consulta (FECompConsultar) y adopta el CAE: ni
// segundo pedido ni segunda NC, y la factura recién pasa a ConNCParcial con ese CAE.
func TestNCInciertaConsultaAntesDeReintentar(t *testing.T) {
	m := nuevoEm(t)
	fac := m.facturaEmitida()
	m.w.PerderRespuestaVeces = 1
	nc := m.NuevaNC(fac, 50000)
	esperarError(t, m.emitir(nc), dominio.ErrResultadoIncierto)
	f := m.debePendiente(nc, 1)
	if f.Intentos != 1 {
		t.Errorf("intentos = %d; quiero 1", f.Intentos)
	}
	if got := m.estado(fac); got != "FacturadaCAE" {
		t.Errorf("factura con la NC incierta = %s; quiero FacturadaCAE (no pasa a ConNCParcial sin CAE)", got)
	}
	reinicio := m.emisorCon(m.esp)
	if err := reinicio.Emitir(m.Ctx, nc); err != nil {
		t.Fatalf("reintento tras el reinicio: %v", err)
	}
	m.debeFacturada(nc, 1)
	if n := len(m.solicitudes13()); n != 1 {
		t.Errorf("ARCA recibió %d pedidos tipo 13; quiero 1 (se consultó, no se reenvió)", n)
	}
	if got := m.estado(fac); got != "ConNCParcial" {
		t.Errorf("factura = %s; quiero ConNCParcial con el CAE adoptado", got)
	}
}

// Decisión 13: una NC rechazada queda RechazadaARCA sin número, la factura no cambia y el saldo se libera (se puede
// reservar otra NC por el total).
func TestNCRechazadaLiberaSaldo(t *testing.T) {
	m := nuevoEm(t)
	fac := m.facturaEmitida()
	m.esp.guion = []paso{rechazo10016}
	nc := m.NuevaNC(fac, 150000)
	if err := m.emitir(nc); err == nil {
		t.Fatal("Emitir de una NC rechazada devolvió nil; quiero *RechazoARCA")
	}
	f := m.fila(nc)
	if f.Estado != "RechazadaARCA" || f.Numero.Valid {
		t.Errorf("NC = %+v; quiero RechazadaARCA sin número", f)
	}
	if got := m.estado(fac); got != "FacturadaCAE" {
		t.Errorf("factura = %s; quiero FacturadaCAE", got)
	}
	otra := m.NuevaNC(fac, 150000) // el trigger de 0025 ya no cuenta la rechazada
	m.debeEmitir(otra)
	if got := m.estado(fac); got != "AnuladaConNC" {
		t.Errorf("factura = %s; quiero AnuladaConNC con la segunda NC", got)
	}
}

// RN-10 / outbox al menos una vez: Emitir de una NC ya autorizada no vuelve a pedir CAE ni cambia la factura.
func TestOutboxReentregaNoDuplicaNC_Emisor(t *testing.T) {
	m := nuevoEm(t)
	fac := m.facturaEmitida()
	nc := m.NuevaNC(fac, 50000)
	m.debeEmitir(nc)
	llamadas := m.w.Llamadas()
	m.debeEmitir(nc)
	m.debeEmitir(nc)
	if m.w.Llamadas() != llamadas || len(m.solicitudes13()) != 1 {
		t.Errorf("la reentrega llamó a ARCA (%d → %d llamadas, %d pedidos tipo 13)", llamadas, m.w.Llamadas(), len(m.solicitudes13()))
	}
	if got := m.estado(fac); got != "ConNCParcial" {
		t.Errorf("factura = %s; quiero ConNCParcial", got)
	}
	if n := m.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 13`); n != 1 {
		t.Errorf("NC en la base = %d; quiero 1", n)
	}
}

// repoQueFallaAplicarNC es un repositorio cuyo AplicarNC falla: la transacción del CAE de la NC tiene que deshacerse entera.
type repoQueFallaAplicarNC struct {
	servicio.RepoComprobantes
	llamadas int
}

func (r *repoQueFallaAplicarNC) AplicarNC(context.Context, db.Ejecutor, int64, time.Time) error {
	r.llamadas++
	return errors.New("falla de prueba al aplicar la NC")
}

// RF-38 RN-10 7.4: el CAE de la NC y el estado de la factura se guardan en una sola transacción. Si AplicarNC falla,
// Emitir devuelve error, la NC no queda FacturadaCAE (rollback) y el reintento adopta el CAE que ya tiene ARCA con
// FECompConsultar, sin pedir otro (el falso rechazaría un reenvío ciego del mismo número).
func TestEmitirNC_AplicarNCFallaDeshaceElCAE(t *testing.T) {
	m := nuevoEm(t)
	fac := m.facturaEmitida()
	nc := m.NuevaNC(fac, 50000)

	roto := &repoQueFallaAplicarNC{RepoComprobantes: m.Repo}
	cli := servicio.NuevoClienteWSFE(m.Base, m.Repo, m.TA, m.esp)
	if err := servicio.NuevoEmisor(m.Base, roto, cli, m.Reloj).Emitir(m.Ctx, nc); err == nil {
		t.Fatal("Emitir devolvió nil aunque AplicarNC falló")
	}
	if roto.llamadas != 1 {
		t.Fatalf("AplicarNC se llamó %d veces; quiero 1", roto.llamadas)
	}
	f := m.fila(nc)
	if f.Estado != "PendienteCAE" || f.CAE.Valid {
		t.Fatalf("NC tras la falla = %+v; quiero PendienteCAE sin CAE (rollback)", f)
	}
	if got := m.estado(fac); got != "FacturadaCAE" {
		t.Fatalf("factura = %s; quiero FacturadaCAE (no se tocó)", got)
	}
	pedidos := len(m.solicitudes13())

	m.debeEmitir(nc) // con el repositorio sano: consulta, adopta el CAE y aplica la NC
	m.debeFacturada(nc, f.Numero.Int64)
	if got := len(m.solicitudes13()); got != pedidos {
		t.Errorf("ARCA recibió %d pedidos tipo 13 tras el reintento; quiero %d (se adopta, no se reenvía)", got, pedidos)
	}
	if got := m.estado(fac); got != "ConNCParcial" {
		t.Errorf("factura = %s; quiero ConNCParcial", got)
	}
}

// RN-09 pendiente 3 ADR-0045 @PC-3 (T-PC3-08): un evento de facturación cerrado con "omitido_receptor" no es una falla:
// no da facturacion_con_error ni facturacion_en_curso en la devolución (bloqueoDeVenta) y la venta se puede devolver.
func TestOmitidoNoEsFalla(t *testing.T) {
	c := nuevoCt(t)
	v := c.NuevaVentaConPagos(
		fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: cuitB}, // sobre el tope y sin receptor: omitido
		fiscaltest.PagoFx{Medio: "QR", Monto: 100_000, Cuit: cuitA})
	ev := c.pedirVenta(v.ID, map[string]any{"tope_centavos": topeOmitir})
	c.procesar()
	if estado, ultimo := c.cierre(ev); estado != "PROCESADO" || ultimo != dominio.CierreOmitidoReceptor {
		t.Fatalf("evento = %s/%q; quiero PROCESADO con omitido_receptor", estado, ultimo)
	}
	err := c.Base.EnLectura(c.Ctx, func(q db.Ejecutor) error {
		return c.svc.PlanNCEnLectura(c.Ctx, q, servicio.PedidoNC{VentaID: v.ID, Total: true})
	})
	for _, bloqueo := range []error{servicio.ErrFacturacionConError, servicio.ErrFacturacionEnCurso} {
		if errors.Is(err, bloqueo) {
			t.Errorf("PlanNCEnLectura = %v; un omitido no es falla ni facturación en curso", err)
		}
	}
}
