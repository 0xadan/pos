// T-NUE-154, RN-03, RN-23, ADR 0084 y 0114: «es otra» no saltea las esperas de factura. La que ya se facturó como cobro
// recibido la elige solo el Dueño, con su PIN. SQLite temporal, Mercado Pago y ARCA falsos.
package servicio_test

import (
	"testing"
	"time"

	conttransf "pos/backend/internal/contabilidad/adaptadores/transferencias"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
)

const (
	pagosQueEsperan = "SELECT count(*) FROM transferencia_a_elegir WHERE ninguna_en IS NULL"
	ventasCobradas  = "SELECT count(*) FROM venta WHERE estado = 'Confirmada'"
)

func (e *entornoEspera) quiero(paso string, ventas, facturas, esperan int) {
	e.t.Helper()
	if v, f, p := e.contar(ventasCobradas), e.facturas(), e.contar(pagosQueEsperan); v != ventas || f != facturas || p != esperan {
		e.t.Fatalf("%s: ventas %d, facturas %d, pagos que esperan %d; quiero %d, %d y %d", paso, v, f, p, ventas, facturas, esperan)
	}
}

// conPagoQueEspera: llega 9001 y se factura sin venta; después se cobra A a mano y su factura espera al Dueño. Queda abierto
// B, del mismo importe y creado antes del cobro.
func conPagoQueEspera(t *testing.T) *entornoEspera {
	t.Helper()
	e := nuevoEntornoEspera(t, true)
	b := e.escanear(e.codigo("Queso", queso.Precio), 1).ID
	e.pausar()
	a := e.escanear(e.codigo("Queso", queso.Precio), 1).ID
	e.pausar()
	e.llega(9001, totalEspera)
	e.reloj.Avanzar(30 * time.Minute)
	e.retomar(a)
	e.escanear(e.codigo("Jamón", jamon.Precio), 1)
	e.yaPago()
	e.quiero("A a mano", 1, 1, 1)
	e.reloj.Avanzar(time.Minute)
	e.retomar(b)
	e.escanear(e.codigo("Jamón", jamon.Precio), 1)
	return e
}

func (e *entornoEspera) pasaElPoller() {
	e.t.Helper()
	e.reloj.Avanzar(2 * time.Minute)
	e.drenar()
	if err := e.pagos.ConsultarCobrosCuenta(e.t.Context(), e.cuentaT); err != nil {
		e.t.Fatal(err)
	}
	e.reloj.Avanzar(2 * time.Minute)
	e.drenar()
}

// Usar en B el cobro que A tiene como candidato suelta la factura de A: lo decide el Dueño con su PIN, no el Cajero.
func TestTransferenciaRepetida_LaQueEsperaAlDueno_PidePIN_TNUE154(t *testing.T) {
	e := conPagoQueEspera(t)
	e.abrirTransferencia()
	e.reloj.Avanzar(3 * time.Second)
	e.seguir()
	quieroIDs(t, e.actual(), 9001)
	ctx, marta := e.marta()
	p := servicio.PedidoConfirmarTransferencia{PagoID: 9001}

	_, err := e.pos.ConfirmarTransferencia(ctx, p)
	p.TransferenciasVistas = clavesParecidas(t, err) // primero la pregunta
	if _, err := e.pos.ConfirmarTransferencia(ctx, p); codigoPos(err) != "pin_requerido" {
		t.Fatalf("es otra, sin PIN = %v; quiero pin_requerido", err)
	}
	p.PIN = "0000"
	if _, err := e.pos.ConfirmarTransferencia(ctx, p); err == nil || codigoPos(err) == "transferencia_repetida" {
		t.Fatalf("con un PIN malo = %v; quiero que lo rechace", err)
	}
	e.pasaElPoller()
	e.quiero("sin el PIN del Dueño", 1, 1, 1)
	quieroIDs(t, e.actual(), 9001) // la espera sigue

	p.PIN = pinDuenoPrueba
	if _, err := e.pos.ConfirmarTransferencia(ctx, p); err != nil {
		t.Fatal(err)
	}
	if n := e.contar(auditoriasOtra+" AND usuario_id = ? AND autorizado_por = ? AND detalle_json LIKE '%\"esperaba_elegir\":true%'", marta, e.dueno); n != 1 || e.contar(auditoriasOtra) != 1 {
		t.Fatalf("auditorías = %d; quiero 1, de la Cajera y con el Dueño que autorizó", n)
	}
	// El Dueño dijo que 9001 es de B: la factura de A ya no espera.
	e.pasaElPoller()
	e.quiero("con el PIN del Dueño", 2, 2, 0)
}

// Las dos a mano con el cobro ya facturado: aunque se diga «es otra», las dos facturas esperan al Dueño.
func TestTransferenciaRepetida_EsOtraNoSalteaLaEspera_TNUE154(t *testing.T) {
	e := conPagoQueEspera(t)
	p := servicio.CobrarPedido{Tramos: []dominio.TramoCobro{e.transfEn(e.cuentaT, totalEspera)}, Receptor: dni()}
	_, err := e.pos.CobrarTicket(conCaja(t), p)
	p.TransferenciasVistas = clavesParecidas(t, err)
	if _, err := e.pos.CobrarTicket(conCaja(t), p); err != nil {
		t.Fatal(err)
	}
	e.pasaElPoller()
	e.quiero("las dos a mano", 2, 1, 2)
}

// Dos a mano con «es otra» y después llega un solo cobro: queda a revisar y no sale una tercera factura.
func TestTransferenciaRepetida_LlegaUnSoloCobro_NoFacturaDeMas_TNUE154(t *testing.T) {
	e := nuevoEntornoEspera(t, true)
	e.ticket()
	e.yaPago()
	e.reloj.Avanzar(time.Minute)
	e.ticket()
	p := servicio.CobrarPedido{Tramos: []dominio.TramoCobro{e.transfEn(e.cuentaT, totalEspera)}, Receptor: dni()}
	_, err := e.pos.CobrarTicket(conCaja(t), p)
	p.TransferenciasVistas = clavesParecidas(t, err)
	if _, err := e.pos.CobrarTicket(conCaja(t), p); err != nil {
		t.Fatal(err)
	}
	e.drenar()
	e.llega(9001, totalEspera)
	e.pasaElPoller()
	e.quiero("con un solo cobro", 2, 2, 0)
	if estado, pago := e.cobro(9001); estado != "ARevisar" || pago != 0 {
		t.Fatalf("cobro = %s, pago %d; quiero ARevisar y sin unir", estado, pago)
	}
}

// T-NUE-155: el cobro de una deuda le hace la misma pregunta a pagos: 9001 es de un pago que espera al Dueño; otra, no.
func TestTransferenciaRepetida_LaDeudaSabeCualEsperaAlDueno_TNUE155(t *testing.T) {
	e := conPagoQueEspera(t)
	cc := conttransf.Nuevo(e.pagos)
	for id, quiero := range map[string]bool{"mp:9001": true, "mp:9002": false} {
		if espera, err := cc.EsperaEleccion(t.Context(), e.base.Lector(), id); err != nil || espera != quiero {
			t.Errorf("%s = %v, %v; quiero %v", id, espera, err, quiero)
		}
	}
}
