// RN-23.3, RN-04 @PC-3 (auditoría 2026-12-22, M18; ADR 0084; decisión del Dueño D2): con dos transferencias iguales ya
// facturadas no se sabe cuál es la de la venta. Su factura espera y una persona elige.
package servicio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/db"
)

const montoIgual = 350_000

// dosIguales: un pago a mano (1) y dos cobros iguales, los dos ya AFacturar.
func dosIguales(t *testing.T) (e *entornoCobros, a, b int64) {
	t.Helper()
	e = nuevoEntornoCobros(t)
	e.sinClavesAjenas()
	e.svc.ConVentanaVinculo(dominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute})
	ahora := e.reloj.Ahora()
	e.pagoManual(1, 1, 41, montoIgual, ahora.Add(-2*time.Minute))
	a = e.cobroEn(dominio.CobroRecibidoAFacturar, dominio.TipoCobroTransferenciaCVU, "6001", montoIgual, ahora.Add(-90*time.Second))
	b = e.cobroEn(dominio.CobroRecibidoAFacturar, dominio.TipoCobroTransferenciaCVU, "6002", montoIgual, ahora.Add(-60*time.Second))
	return e, a, b
}

// sinClavesAjenas: el entorno no tiene turno ni dispositivo para la venta de pagoManual.
func (e *entornoCobros) sinClavesAjenas() {
	e.t.Helper()
	if _, err := e.base.Escritor().ExecContext(e.ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		e.t.Fatal(err)
	}
}

func (e *entornoCobros) vincular(pago int64) dominio.ResultadoVinculo {
	e.t.Helper()
	var res dominio.ResultadoVinculo
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) (err error) {
		res, err = e.svc.VincularTransferenciaManual(e.ctx, tx, pago)
		return err
	}); err != nil {
		e.t.Fatal(err)
	}
	return res
}

func (e *entornoCobros) aElegir() []dominio.TransferenciaAElegir {
	e.t.Helper()
	l, err := e.svc.TransferenciasAElegir(e.ctx)
	if err != nil {
		e.t.Fatal(err)
	}
	return l
}

func TestM18_DosTransferenciasIgualesEsperanEleccion(t *testing.T) {
	e, a, b := dosIguales(t)
	if res := e.vincular(1); !res.HayQueElegir || len(res.Pares) != 0 {
		t.Fatalf("resultado = %+v; quiero HayQueElegir y ningún par", res)
	}
	l := e.aElegir()
	if len(l) != 1 || l[0].PagoID != 1 || l[0].NumeroTicket == nil || *l[0].NumeroTicket != 41 || l[0].Monto != montoIgual || len(l[0].Candidatos) != 2 {
		t.Fatalf("a elegir = %+v; quiero el pago 1 (ticket 41) con 2 candidatos", l)
	}
	otro := e.cobroEn(dominio.CobroRecibidoAFacturar, dominio.TipoCobroTransferenciaCVU, "6003", montoIgual+1, e.reloj.Ahora())
	if err := e.svc.ElegirTransferencia(e.ctx, 1, &otro, pin); !errors.Is(err, dominio.ErrCobroNoCorresponde) {
		t.Errorf("elegir un cobro de otro monto = %v; quiero ErrCobroNoCorresponde", err)
	}
	if err := e.svc.ElegirTransferencia(e.ctx, 1, &b, pin); err != nil {
		t.Fatal(err)
	}
	if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE pago_id = 1 AND id = ?`, b); n != 1 {
		t.Error("el cobro elegido no quedó vinculado al pago")
	}
	if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE pago_id IS NOT NULL AND id = ?`, a); n != 0 {
		t.Error("el otro cobro no tenía que vincularse")
	}
	if id, nulo := e.idExternoDelPago(1); nulo || id != "mp:6002" {
		t.Errorf("pago.id_externo = %q; quiero mp:6002", id)
	}
	if l := e.aElegir(); len(l) != 0 {
		t.Errorf("después de elegir quedan %+v", l)
	}
	if err := e.svc.ElegirTransferencia(e.ctx, 1, &a, pin); !errors.Is(err, dominio.ErrTransferenciaResuelta) {
		t.Errorf("elegir dos veces = %v; quiero ErrTransferenciaResuelta", err)
	}
	if n := e.auditorias(servicio.AccionTransferenciaElegida); n != 1 {
		t.Errorf("auditorías = %d; quiero 1", n)
	}
}

func TestM18_NingunaDeEstas(t *testing.T) {
	e, a, b := dosIguales(t)
	e.vincular(1)
	if err := e.svc.ElegirTransferencia(e.ctx, 1, nil, pin); err != nil {
		t.Fatal(err)
	}
	if l := e.aElegir(); len(l) != 0 {
		t.Errorf("quedan %+v; quiero ninguna", l)
	}
	// La próxima consulta del poller no puede volver a unir el pago con un cobro ya descartado por la persona.
	e.sql(`UPDATE cobro_recibido SET fecha_pago = fecha_pago WHERE id IN (?, ?)`, a, b)
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		_, err := e.repo.AplicarVinculos(e.ctx, tx, e.cuentaMP, dominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE pago_id IS NOT NULL`); n != 0 {
		t.Errorf("cobros vinculados = %d; quiero 0", n)
	}
}

// Dos ventas iguales y dos cobros: al elegir uno, la otra venta sigue esperando con el que queda.
func TestM18_DosVentasIguales(t *testing.T) {
	e, a, b := dosIguales(t)
	e.vincular(1)
	e.pagoManual(2, 2, 42, montoIgual, e.reloj.Ahora().Add(-2*time.Minute))
	e.vincular(2)
	if l := e.aElegir(); len(l) != 2 {
		t.Fatalf("a elegir = %d; quiero 2", len(l))
	}
	if err := e.svc.ElegirTransferencia(e.ctx, 1, &a, pin); err != nil {
		t.Fatal(err)
	}
	l := e.aElegir()
	if len(l) != 1 || l[0].PagoID != 2 || len(l[0].Candidatos) != 1 || l[0].Candidatos[0].ID != b {
		t.Fatalf("a elegir = %+v; quiero solo el pago 2 con el cobro %d", l, b)
	}
	if err := e.svc.ElegirTransferencia(e.ctx, 2, &b, pin); err != nil {
		t.Fatal(err)
	}
}

// Un solo cobro facturado se lo lleva la primera venta: la segunda deja de esperar sola.
func TestM18_SinOpcionesSeSuelta(t *testing.T) {
	e, a, b := dosIguales(t)
	e.vincular(1)
	e.pagoManual(2, 2, 42, montoIgual, e.reloj.Ahora().Add(-2*time.Minute))
	e.vincular(2)
	e.pagoManual(3, 3, 43, montoIgual, e.reloj.Ahora().Add(-2*time.Minute))
	e.vincular(3)
	for pago, cobro := range map[int64]int64{1: a, 2: b} {
		if err := e.svc.ElegirTransferencia(e.ctx, pago, &cobro, pin); err != nil {
			t.Fatal(err)
		}
	}
	if l := e.aElegir(); len(l) != 0 {
		t.Errorf("quedan %+v; el pago 3 ya no tiene qué elegir", l)
	}
	if n := e.n(`SELECT count(*) FROM transferencia_a_elegir WHERE pago_id = 3 AND ninguna_en IS NOT NULL`); n != 1 {
		t.Error("el pago 3 tenía que soltarse para facturarse")
	}
}

// Dos transferencias iguales sin facturar no retienen nada: quedan A revisar, como siempre.
func TestM18_SinFacturarNoRetiene(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.sinClavesAjenas()
	e.svc.ConVentanaVinculo(dominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute})
	ahora := e.reloj.Ahora()
	e.pagoManual(1, 1, 41, montoIgual, ahora.Add(-2*time.Minute))
	e.cobroEn(dominio.CobroRecibidoRecibido, dominio.TipoCobroTransferenciaCVU, "6001", montoIgual, ahora.Add(-90*time.Second))
	e.cobroEn(dominio.CobroRecibidoRecibido, dominio.TipoCobroTransferenciaCVU, "6002", montoIgual, ahora.Add(-60*time.Second))
	if res := e.vincular(1); res.HayQueElegir {
		t.Error("sin cobros facturados no hay doble factura posible: no tiene que retener")
	}
	if l := e.aElegir(); len(l) != 0 {
		t.Errorf("a elegir = %+v; quiero ninguna", l)
	}
}

// Un pago nuevo no le saca el cobro a otro que está esperando, aunque para él sea el único posible.
func TestM18_ElNuevoNoLeSacaElCobroAlQueEspera(t *testing.T) {
	e, a, b := dosIguales(t)
	e.vincular(1)
	e.reloj.Avanzar(105 * time.Second) // a (hace 195 s) queda fuera de la ventana de un pago nuevo; b (hace 165 s), no
	e.pagoManual(2, 2, 42, montoIgual, time.Time{})
	if res := e.vincular(2); !res.HayQueElegir || len(res.Pares) != 0 {
		t.Fatalf("resultado = %+v; quiero que el pago 2 también espere", res)
	}
	// Al elegir a para el 1, b queda solo para el 2, que sigue esperando.
	if err := e.svc.ElegirTransferencia(e.ctx, 1, &a, pin); err != nil {
		t.Fatal(err)
	}
	if l := e.aElegir(); len(l) != 1 || l[0].PagoID != 2 || len(l[0].Candidatos) != 1 || l[0].Candidatos[0].ID != b {
		t.Errorf("a elegir = %+v; quiero el pago 2 con el cobro %d", l, b)
	}
}

// Un cobro A revisar con «Facturar» ya tocado cuenta como facturado: su factura está por salir.
func TestM18_FacturaPedidaCuentaComoFacturada(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.sinClavesAjenas()
	e.svc.ConVentanaVinculo(dominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute})
	ahora := e.reloj.Ahora()
	e.pagoManual(1, 1, 41, montoIgual, ahora.Add(-2*time.Minute))
	a := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "6001", montoIgual, ahora.Add(-90*time.Second))
	e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "6002", montoIgual, ahora.Add(-60*time.Second))
	f := db.Fecha(ahora)
	e.sql(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at) VALUES (?, json_object('cobro_recibido_id', ?, 'manual', json('true')), 'PENDIENTE', 0, ?, ?)`,
		servicio.EventoCobroRecibidoFacturacionPedida, a, f, f)
	if res := e.vincular(1); !res.HayQueElegir {
		t.Error("con una factura pedida en la cola, el pago tiene que esperar")
	}
}

// RN-21 RN-23.3 (auditoría 2026-12-26, B-024 y F-018; decisión del Dueño, enmienda del ADR 0084): elegir a qué cobro
// corresponde un pago decide si ese pago se factura. Pide el PIN del Dueño y queda auditado con quién lo autorizó.
// Sin PIN o con uno malo no se vincula ni se audita nada.
func TestElegirTransferencia_PidePIN_B024(t *testing.T) {
	e, _, b := dosIguales(t)
	e.vincular(1)
	sinTocar := func(paso string) {
		t.Helper()
		if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE pago_id = 1`); n != 0 {
			t.Fatalf("%s: quedó un cobro vinculado al pago", paso)
		}
		if n := e.auditorias(servicio.AccionTransferenciaElegida); n != 0 {
			t.Fatalf("%s: auditorías = %d; quiero 0", paso, n)
		}
		if l := e.aElegir(); len(l) != 1 {
			t.Fatalf("%s: a elegir = %+v; quiero que siga esperando", paso, l)
		}
	}
	err := e.svc.ElegirTransferencia(e.ctx, 1, &b, "")
	if de, ok := errors.AsType[*dominio.Error](err); !ok || de.Codigo != dominio.CodigoPINRequerido {
		t.Fatalf("sin PIN = %v; quiero %s", err, dominio.CodigoPINRequerido)
	}
	sinTocar("sin PIN")
	if err := e.svc.ElegirTransferencia(e.ctx, 1, &b, "0000"); err == nil {
		t.Fatal("con un PIN malo = nil; quiero error")
	}
	sinTocar("PIN malo")
	if err := e.svc.ElegirTransferencia(e.ctx, 1, nil, ""); err == nil {
		t.Fatal("«Ninguna de estas» sin PIN = nil; quiero error")
	}
	sinTocar("ninguna, sin PIN")

	if err := e.svc.ElegirTransferencia(e.ctx, 1, &b, pin); err != nil {
		t.Fatalf("con el PIN: %v", err)
	}
	if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE pago_id = 1 AND id = ?`, b); n != 1 {
		t.Error("con el PIN, el cobro elegido no quedó vinculado")
	}
	if n := e.n(`SELECT count(*) FROM log_auditoria WHERE accion = ? AND autorizado_por IS NOT NULL`, servicio.AccionTransferenciaElegida); n != 1 {
		t.Errorf("auditorías con quién autorizó = %d; quiero 1", n)
	}
}

// RN-21 RN-23.3 (auditoría, N-37; decisión del Dueño, 2026-12-27): «No es venta» en un cobro que es candidato de un pago
// que espera elección decide si ese pago se factura: pide el PIN del Dueño y queda quién lo autorizó. En los demás
// cobros sigue sin PIN.
func TestNoEsVenta_CandidatoDeUnaEleccionPidePIN_N37(t *testing.T) {
	e, _, _ := dosIguales(t)
	cand := e.cobroEn(dominio.CobroRecibidoRecibido, dominio.TipoCobroTransferenciaCVU, "6003", montoIgual, e.reloj.Ahora().Add(-30*time.Second))
	otro := e.cobroEn(dominio.CobroRecibidoRecibido, dominio.TipoCobroTransferenciaCVU, "6004", montoIgual+100, e.reloj.Ahora().Add(-30*time.Second))
	e.vincular(1)
	_, err := e.svc.MarcarNoEsVenta(e.ctx, cand, "")
	if de, ok := errors.AsType[*dominio.Error](err); !ok || de.Codigo != dominio.CodigoPINRequerido {
		t.Fatalf("sin PIN = %v; quiero %s", err, dominio.CodigoPINRequerido)
	}
	if _, err := e.svc.MarcarNoEsVenta(e.ctx, cand, "0000"); err == nil {
		t.Fatal("con un PIN malo = nil; quiero error")
	}
	if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE estado = 'NoEsVenta'`); n != 0 || len(e.aElegir()) != 1 {
		t.Fatalf("sin PIN bueno quedaron %d en NoEsVenta; quiero 0 y el pago esperando", n)
	}
	if _, err := e.svc.MarcarNoEsVenta(e.ctx, otro, ""); err != nil {
		t.Errorf("cobro que no hace esperar a nadie = %v; quiero sin PIN", err)
	}
	if _, err := e.svc.MarcarNoEsVenta(e.ctx, cand, pin); err != nil {
		t.Fatalf("con el PIN: %v", err)
	}
	if n := e.n(`SELECT count(*) FROM log_auditoria WHERE accion = ? AND entidad_id = ? AND autorizado_por IS NOT NULL`, servicio.AccionCobroNoEsVenta, cand); n != 1 {
		t.Errorf("auditorías con quién autorizó = %d; quiero 1", n)
	}
}
