// RN-09 RN-11 RN-01 CP-08 CP-47 @PC-3 HU-08 (T-PC3-12, tanda dominio/servicio): Alt+W digital identifica al receptor desde el
// tope de RN-09 (igual o superior; tope 0 = nunca) comparando LO FACTURABLE imputado, no el abono. SQLite temporal, outbox
// real vía espía, reloj falso. Importes en centavos ($5.000 = 500.000).
//
// Símbolos nuevos que esperan estas pruebas (backend):
//
//	dominio.ReceptorCC{DocTipo int; DocNro string; CondicionIVA int}
//	dominio.PedidoCobroCC.Receptor *dominio.ReceptorCC
//	dominio.ErrFaltaReceptor = &Error{"falta_receptor", "Pedí DNI, CUIT o CUIL."}   // 400
//	(*Servicio).ConReceptorCC(tope func() dinero.Centavos,
//	    exige func(monto, tope dinero.Centavos) bool,
//	    validar func(ctx context.Context, q db.Ejecutor, r dominio.ReceptorCC) error) *Servicio
//	    // cualquiera nil + cobro digital = error (sin escribir ni publicar); el error de validar se devuelve como datos_invalidos
//	(*Servicio).AptitudCobroCC(ctx, clienteID int64, medio string, monto dinero.Centavos) (dominio.AptitudCobroCC, error)
//	dominio.AptitudCobroCC{ExigeReceptor bool; FacturableCentavos, TopeCentavos dinero.Centavos}   // solo lectura
//	Migración 0022: movimiento_cc.receptor_doc_tipo / receptor_doc_nro / receptor_condicion_iva.
//	Evento CobroCCFacturacionPedida: {pago_id, tope_centavos} (tope siempre presente, incluso 0); nunca el receptor.
package servicio_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"testing"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

const (
	topeCC    = 500_000 // $5.000: tope de estas pruebas
	dniJuan   = "30123456"
	cuitJuanC = "20123456786" // CUIT con dígito verificador válido
)

// validarReceptorCC cablea las reglas reales de fiscal (ADR 0041 #12) leyendo la caché de condiciones con la q que recibe.
func validarReceptorCC(ctx context.Context, q db.Ejecutor, r dominio.ReceptorCC) error {
	filas, err := q.QueryContext(ctx, `SELECT id FROM arca_condicion_iva ORDER BY id`)
	if err != nil {
		return err
	}
	defer filas.Close()
	var conds []int
	for filas.Next() {
		var c int
		if err := filas.Scan(&c); err != nil {
			return err
		}
		conds = append(conds, c)
	}
	if err := filas.Err(); err != nil {
		return err
	}
	err = fiscaldominio.ValidarReceptor(fiscaldominio.Receptor{DocTipo: r.DocTipo, DocNro: r.DocNro, CondicionIVA: r.CondicionIVA}, conds)
	if forma, ok := errors.AsType[*fiscaldominio.ErrReceptor](err); ok {
		return dominio.DatosInvalidos(forma.Mensaje)
	}
	return err
}

func cablearReceptorCC(svc *servicio.Servicio, tope int64) {
	svc.ConReceptorCC(func() dinero.Centavos { return dinero.Centavos(tope) }, fiscaldominio.ExigeIdentificacion, validarReceptorCC)
}

func (e *ccDigital) conTope(tope int64) *ccDigital {
	cablearReceptorCC(e.svc, tope)
	return e
}

func (e *ccDigital) qrCon(monto int64, r *dominio.ReceptorCC) dominio.PedidoCobroCC {
	p := e.qr(monto)
	p.Receptor = r
	return p
}

func dni(nro string) *dominio.ReceptorCC {
	return &dominio.ReceptorCC{DocTipo: 96, DocNro: nro, CondicionIVA: 5}
}

type receptorGuardado struct {
	tipo, cond *int
	nro        *string
}

func (e *ccDigital) receptorDe(mov int64) receptorGuardado {
	e.t.Helper()
	var g receptorGuardado
	err := e.base.Lector().QueryRowContext(e.t.Context(),
		`SELECT receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva FROM movimiento_cc WHERE id = ?`, mov).Scan(&g.tipo, &g.nro, &g.cond)
	if err != nil {
		e.t.Fatal(err)
	}
	return g
}

func (e *ccDigital) exigirReceptorGuardado(mov int64, tipo int, nro string, cond int) {
	e.t.Helper()
	g := e.receptorDe(mov)
	if g.tipo == nil || g.nro == nil || g.cond == nil || *g.tipo != tipo || *g.nro != nro || *g.cond != cond {
		e.t.Errorf("receptor guardado = %+v; quiero %d/%q/%d", g, tipo, nro, cond)
	}
}

func (e *ccDigital) exigirSinReceptor(mov int64) {
	e.t.Helper()
	if g := e.receptorDe(mov); g.tipo != nil || g.nro != nil || g.cond != nil {
		e.t.Errorf("hay receptor guardado %+v; quiero todo NULL", g)
	}
}

func esFalta(err error) bool { return errors.Is(err, dominio.ErrFaltaReceptor) }

func esDatosInvalidos(err error) bool {
	var de *dominio.Error
	return errors.As(err, &de) && de.Codigo == dominio.CodigoDatosInvalidos
}

// rastro cuenta lo que un cobro rechazado no debe dejar.
func (e *ccDigital) rastro() [6]int {
	return [6]int{
		e.contar(`SELECT count(*) FROM movimiento_cc WHERE tipo = 'PAGO'`),
		e.contar(`SELECT count(*) FROM pago WHERE movimiento_cc_id IS NOT NULL`),
		e.contar(`SELECT count(*) FROM imputacion_cc`),
		e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_DIGITAL_MANUAL'`),
		e.contar(`SELECT count(*) FROM outbox WHERE evento = 'CobroCCFacturacionPedida'`),
		e.contar(`SELECT count(*) FROM movimiento_cc WHERE facturado = 1`),
	}
}

// RN-09 CP-08: facturable igual al tope pide receptor. Sin él, ErrFaltaReceptor; con él, se guarda en la fila del abono.
func TestCobroCC_TopeExacto_PideReceptor(t *testing.T) {
	e := nuevoCCDigital(t, 800_000).conTope(topeCC)
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qr(topeCC)); !esFalta(err) {
		t.Fatalf("QR de $5.000 igual al tope sin receptor: err = %v; quiero ErrFaltaReceptor", err)
	}
	res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qrCon(topeCC, dni(dniJuan)))
	if err != nil {
		t.Fatalf("con DNI: %v", err)
	}
	e.exigirReceptorGuardado(res.Movimiento.ID, 96, dniJuan, 5)
	if ev := e.eventos(); len(ev) != 1 || ev[0] != res.Pago.ID {
		t.Errorf("eventos = %v; quiero uno con el pago %d", ev, res.Pago.ID)
	}
}

// RN-09 CP-08: un centavo menos que el tope no pide receptor.
func TestCobroCC_TopeMenosUnCentavo_NoPide(t *testing.T) {
	e := nuevoCCDigital(t, 800_000).conTope(topeCC)
	res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qr(topeCC-1))
	if err != nil {
		t.Fatalf("QR de $4.999,99 bajo el tope: %v", err)
	}
	e.exigirSinReceptor(res.Movimiento.ID)
}

// RN-09 CP-08: tope 0 = nunca pide; si el receptor viene, se guarda (ADR 0041 #8). El evento lleva tope_centavos = 0.
func TestCobroCC_Tope0_NuncaPide_PeroGuardaSiViene(t *testing.T) {
	e := nuevoCCDigital(t, 800_000).conTope(0)
	r1, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qr(300_000))
	if err != nil {
		t.Fatalf("tope 0 sin receptor: %v", err)
	}
	e.exigirSinReceptor(r1.Movimiento.ID)
	r2, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qrCon(300_000, dni(dniJuan)))
	if err != nil {
		t.Fatalf("tope 0 con receptor: %v", err)
	}
	e.exigirReceptorGuardado(r2.Movimiento.ID, 96, dniJuan, 5)
	for _, p := range e.payloads() {
		if v, ok := p["tope_centavos"]; !ok || v != float64(0) {
			t.Errorf("payload %v; quiero tope_centavos = 0 presente (apagado, no evento viejo)", p)
		}
	}
}

// RN-01 RN-09: el monto que cuenta es lo facturable imputado, no el abono entero.
func TestCobroCC_FacturableEsElMontoQueCuenta(t *testing.T) {
	t.Run("abono grande con facturable bajo el tope no pide", func(t *testing.T) {
		e := nuevoCCDigital(t)
		// Un cargo viejo de $7.000 ya facturado va primero (FIFO): del abono de $10.000, $7.000 no facturan.
		e.cargo(700_000, true, time1m)
		e.cargo(400_000, false, 2*time1m)
		e.conTope(topeCC)
		res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qr(1_000_000))
		if err != nil {
			t.Fatalf("abono de $10.000 con $3.000 facturables (<$5.000): %v", err)
		}
		e.exigirSinReceptor(res.Movimiento.ID)
	})
	t.Run("facturable sobre el tope pide aunque el abono sea parcial", func(t *testing.T) {
		e := nuevoCCDigital(t, 300_000, 700_000).conTope(topeCC)
		if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qr(600_000)); !esFalta(err) {
			t.Fatalf("$6.000 facturables sobre cargos sin facturar: err = %v; quiero ErrFaltaReceptor", err)
		}
	})
	t.Run("abono a cargos ya facturados no pide ni guarda", func(t *testing.T) {
		e := nuevoCCDigital(t)
		e.cargo(800_000, true, time1m)
		e.conTope(topeCC)
		res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qrCon(600_000, dni(dniJuan)))
		if err != nil {
			t.Fatalf("abono de $6.000 a un cargo ya facturado: %v", err)
		}
		e.exigirSinReceptor(res.Movimiento.ID)
		if len(e.eventos()) != 0 {
			t.Errorf("eventos = %v; quiero ninguno (facturable 0)", e.eventos())
		}
	})
}

// RN-09: rechazar por falta de receptor no deja movimiento, pago, imputación, auditoría, evento ni marca; el saldo no cambia.
func TestCobroCC_SinReceptor_RechazaYNoDejaRastro(t *testing.T) {
	e := nuevoCCDigital(t, 300_000, 500_000).conTope(topeCC)
	antes := e.rastro()
	_, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qr(600_000))
	if !esFalta(err) {
		t.Fatalf("err = %v; quiero ErrFaltaReceptor", err)
	}
	if despues := e.rastro(); despues != antes {
		t.Errorf("rastro %v -> %v; quiero idéntico", antes, despues)
	}
	if saldo := e.saldo(); saldo != 800_000 {
		t.Errorf("saldo = %d; quiero 800000 intacto", saldo)
	}
}

func (e *ccDigital) saldo() int64 {
	e.t.Helper()
	var s int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT COALESCE(SUM(monto_centavos), 0) FROM movimiento_cc WHERE cliente_id = ?`, e.cliente).Scan(&s); err != nil {
		e.t.Fatal(err)
	}
	return s
}

// ADR 0041 #10: con tope 0 el efectivo y el facturable 0 nunca guardan el receptor aunque venga.
func TestCobroCC_Tope0_Efectivo_NoGuardaReceptor(t *testing.T) {
	e := nuevoCCDigital(t, 800_000).conTope(0)
	res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, dominio.PedidoCobroCC{MontoCentavos: 300_000, Receptor: dni(dniJuan)})
	if err != nil {
		t.Fatalf("efectivo con receptor y tope 0: %v", err)
	}
	e.exigirSinReceptor(res.Movimiento.ID)
}

func TestCobroCC_Tope0_FacturableCero_NoGuarda(t *testing.T) {
	e := nuevoCCDigital(t)
	e.cargo(800_000, true, time1m)
	e.conTope(0)
	res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qrCon(300_000, dni(dniJuan)))
	if err != nil {
		t.Fatalf("facturable 0 con receptor y tope 0: %v", err)
	}
	e.exigirSinReceptor(res.Movimiento.ID)
}

// Sin cablear (alguna dependencia nil) el cobro digital falla y no publica nada: nunca vale tope 0 por olvido.
func TestCobroCC_SinCablear_ErrorYNoPublica(t *testing.T) {
	tope := func() dinero.Centavos { return topeCC }
	validar := validarReceptorCC
	casos := map[string]func(*servicio.Servicio){
		"sin nada":    func(s *servicio.Servicio) { s.ConReceptorCC(nil, nil, nil) },
		"sin tope":    func(s *servicio.Servicio) { s.ConReceptorCC(nil, fiscaldominio.ExigeIdentificacion, validar) },
		"sin exige":   func(s *servicio.Servicio) { s.ConReceptorCC(tope, nil, validar) },
		"sin validar": func(s *servicio.Servicio) { s.ConReceptorCC(tope, fiscaldominio.ExigeIdentificacion, nil) },
	}
	for nombre, cablear := range casos {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoCCDigital(t, 800_000)
			cablear(e.svc)
			antes := e.rastro()
			if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qrCon(300_000, dni(dniJuan))); err == nil {
				t.Fatal("cobro digital sin cableado: quiero error")
			}
			if e.rastro() != antes {
				t.Errorf("rastro %v -> %v; quiero idéntico", antes, e.rastro())
			}
		})
	}
	// El efectivo no usa el receptor: sigue andando sin cablear.
	e := nuevoCCDigital(t, 800_000)
	e.svc.ConReceptorCC(nil, nil, nil)
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, dominio.PedidoCobroCC{MontoCentavos: 300_000}); err != nil {
		t.Errorf("efectivo sin cablear: %v", err)
	}
}

// RN-09: el efectivo (sin comprobante) nunca pide receptor, ni sobre el tope.
func TestCobroCC_Efectivo_NuncaPideReceptor(t *testing.T) {
	e := nuevoCCDigital(t, 800_000).conTope(topeCC)
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, dominio.PedidoCobroCC{MontoCentavos: 800_000}); err != nil {
		t.Fatalf("efectivo de $8.000 con tope $5.000: %v", err)
	}
}

// ADR 0107: bajo el tope el receptor enviado también se guarda (antes se ignoraba, ADR 0041 #14).
func TestCobroCC_BajoTope_GuardaReceptorEnviado(t *testing.T) {
	e := nuevoCCDigital(t, 800_000).conTope(topeCC)
	res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qrCon(300_000, dni(dniJuan)))
	if err != nil {
		t.Fatal(err)
	}
	e.exigirReceptorGuardado(res.Movimiento.ID, 96, dniJuan, 5)
}

// ADR 0107: bajo el tope, el documento de la ficha identifica solo la factura; repetir la clave devuelve el mismo
// cobro, y un documento de la ficha que no sirve no frena.
func TestCobroCC_BajoTope_DocumentoDeLaFicha_RN09(t *testing.T) {
	for _, c := range []struct {
		nombre, doc string
		tipo        int
	}{{"DNI", dniJuan, 96}, {"CUIT inválido", "20111111119", 0}, {"sin documento", "", 0}} {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoCCDigital(t, 800_000).conTope(topeCC)
			if c.doc != "" {
				e.exec("UPDATE cliente SET doc_nro = ? WHERE id = ?", c.doc, e.cliente)
			}
			p := e.qrCon(300_000, nil)
			clave := "clave-ficha-" + strconv.Itoa(len(c.doc))
			p.ClaveSolicitud = &clave
			res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, p)
			if err != nil {
				t.Fatal(err)
			}
			if c.tipo == 0 {
				e.exigirSinReceptor(res.Movimiento.ID)
			} else {
				e.exigirReceptorGuardado(res.Movimiento.ID, c.tipo, c.doc, 5)
			}
			otra, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, p)
			if err != nil || !otra.Repetido || otra.Pago.ID != res.Pago.ID {
				t.Fatalf("repetido = %+v, %v", otra, err)
			}
		})
	}
}

// RN-11 ADR 0041 #12: las condiciones 1, 4 y 6 exigen CUIT; 5 admite DNI; el CUIT con dígito verificador malo se rechaza.
func TestCobroCC_Receptor_CondicionesExigenCUIT(t *testing.T) {
	casos := []struct {
		nombre string
		r      dominio.ReceptorCC
		ok     bool
	}{
		{"DNI cond 5", dominio.ReceptorCC{DocTipo: 96, DocNro: dniJuan, CondicionIVA: 5}, true},
		{"DNI cond 1", dominio.ReceptorCC{DocTipo: 96, DocNro: dniJuan, CondicionIVA: 1}, false},
		{"DNI cond 4", dominio.ReceptorCC{DocTipo: 96, DocNro: dniJuan, CondicionIVA: 4}, false},
		{"DNI cond 6", dominio.ReceptorCC{DocTipo: 96, DocNro: dniJuan, CondicionIVA: 6}, false},
		{"CUIT cond 6", dominio.ReceptorCC{DocTipo: 80, DocNro: cuitJuanC, CondicionIVA: 6}, true},
		{"CUIT cond 1", dominio.ReceptorCC{DocTipo: 80, DocNro: cuitJuanC, CondicionIVA: 1}, true},
		{"CUIT con DV malo", dominio.ReceptorCC{DocTipo: 80, DocNro: "20123456787", CondicionIVA: 6}, false},
		{"condición fuera de la caché", dominio.ReceptorCC{DocTipo: 96, DocNro: dniJuan, CondicionIVA: 9}, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoCCDigital(t, 800_000).conTope(topeCC)
			r := c.r
			res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qrCon(topeCC, &r))
			if c.ok {
				if err != nil {
					t.Fatalf("quiero ok: %v", err)
				}
				e.exigirReceptorGuardado(res.Movimiento.ID, r.DocTipo, r.DocNro, r.CondicionIVA)
				return
			}
			if !esDatosInvalidos(err) {
				t.Fatalf("err = %v; quiero datos_invalidos", err)
			}
			if e.contar(`SELECT count(*) FROM movimiento_cc WHERE tipo = 'PAGO'`) != 0 {
				t.Error("el rechazo dejó un movimiento")
			}
		})
	}
}

// Paridad: lo que calcula el dry-run (AptitudCobroCC) es exactamente lo que imputa el cobro (misma secuencia que imputar).
func TestCobroCC_FacturableDe_ParidadConImputar(t *testing.T) {
	type escenario struct {
		nombre string
		armar  func(e *ccDigital)
		monto  int64
		quiero int64 // -1 = solo paridad
	}
	for _, c := range []escenario{
		{"cargos sin facturar", func(e *ccDigital) { e.cargo(300_000, false, time1m); e.cargo(500_000, false, 2*time1m) }, 500_000, 500_000},
		{"cargo viejo ya facturado primero", func(e *ccDigital) { e.cargo(300_000, true, time1m); e.cargo(500_000, false, 2*time1m) }, 500_000, 200_000},
		{"abono parcial a cargos facturados", func(e *ccDigital) { e.cargo(800_000, true, time1m) }, 600_000, 0},
		{"remanente de un abono anterior", func(e *ccDigital) {
			e.remanente(200_000)
			e.cargo(300_000, false, 2*time1m)
			e.cargo(300_000, false, 3*time1m)
		}, 300_000, -1},
		{"ajuste de una devolución de fiado ya imputado a su cargo (T-PC3-07)", func(e *ccDigital) {
			e.cargo(300_000, false, time1m)
			venta, _ := e.cargoDeVenta(500_000, true, 2*time1m) // el más nuevo ya facturado por Alt+W
			e.devolverFiado(venta, 200_000)
		}, 300_000, 300_000},
		{"remanente y cargo facturado", func(e *ccDigital) {
			e.remanente(100_000)
			e.cargo(150_000, true, 2*time1m)
			e.cargo(400_000, false, 3*time1m)
		}, 350_000, -1},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoCCDigital(t)
			c.armar(e)
			e.conTope(0)
			ap, err := e.svc.AptitudCobroCC(conCaja(t), e.cliente, "QR", dinero.Centavos(c.monto))
			if err != nil {
				t.Fatalf("AptitudCobroCC: %v", err)
			}
			res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qr(c.monto))
			if err != nil {
				t.Fatalf("CobrarCuentaCorriente: %v", err)
			}
			var real int64
			if err := e.base.Lector().QueryRowContext(t.Context(),
				`SELECT COALESCE(SUM(monto_centavos), 0) FROM imputacion_cc WHERE abono_movimiento_id = ? AND facturable = 1`, res.Movimiento.ID).Scan(&real); err != nil {
				t.Fatal(err)
			}
			if int64(ap.FacturableCentavos) != real {
				t.Errorf("aptitud dice %d facturable; el cobro imputó %d", ap.FacturableCentavos, real)
			}
			if c.quiero >= 0 && real != c.quiero {
				t.Errorf("facturable = %d; quiero %d", real, c.quiero)
			}
		})
	}
}

const time1m = 60_000_000_000 // 1 minuto en ns (time.Duration)

// remanente deja un abono en efectivo sin imputar (pago adelantado): AbonosConRemanente lo ve.
func (e *ccDigital) remanente(monto int64) {
	e.t.Helper()
	var turno int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT id FROM caja_turno WHERE estado = 'ABIERTO'`).Scan(&turno); err != nil {
		e.t.Fatal(err)
	}
	f := db.Fecha(apertura)
	e.exec(`INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		VALUES (?, ?, ?, 'PAGO', ?, 0, ?, ?)`, e.cliente, turno, e.dueno, -monto, f, f)
}

// ADR 0107: bajo el tope un receptor inválido enviado se rechaza, sin dejar rastro.
func TestCobroCC_BajoTope_ReceptorInvalido_Rechaza(t *testing.T) {
	e := nuevoCCDigital(t, 800_000).conTope(topeCC)
	antes := e.rastro()
	_, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qrCon(300_000, &dominio.ReceptorCC{DocTipo: 96, DocNro: "123", CondicionIVA: 5}))
	if !esDatosInvalidos(err) {
		t.Fatalf("err = %v; quiero datos_invalidos", err)
	}
	if g := e.rastro(); g != antes {
		t.Errorf("rastro = %v; quiero %v", g, antes)
	}
}

// ADR 0041 #8: con tope 0 y facturable > 0 un receptor enviado se guarda, así que se valida: inválido = rechazo sin rastro.
func TestCobroCC_Tope0_ReceptorInvalido_Rechaza(t *testing.T) {
	e := nuevoCCDigital(t, 800_000).conTope(0)
	antes := e.rastro()
	_, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qrCon(300_000, &dominio.ReceptorCC{DocTipo: 96, DocNro: "123", CondicionIVA: 5}))
	if !esDatosInvalidos(err) {
		t.Fatalf("err = %v; quiero datos_invalidos", err)
	}
	if e.rastro() != antes {
		t.Errorf("rastro %v -> %v; quiero idéntico", antes, e.rastro())
	}
}

// Un error inesperado del validador (no de forma) no se devuelve como datos_invalidos ni con su texto: error interno sin rastro.
func TestCobroCC_ValidarReceptor_ErrorInesperado_NoEsDatosInvalidos(t *testing.T) {
	e := nuevoCCDigital(t, 800_000)
	e.svc.ConReceptorCC(func() dinero.Centavos { return topeCC }, fiscaldominio.ExigeIdentificacion,
		func(ctx context.Context, q db.Ejecutor, r dominio.ReceptorCC) error {
			return errors.New("fallo de base con " + r.DocNro)
		})
	antes := e.rastro()
	_, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qrCon(600_000, dni(dniJuan)))
	if err == nil || esDatosInvalidos(err) {
		t.Fatalf("err = %v; quiero un error interno (no datos_invalidos)", err)
	}
	if e.rastro() != antes {
		t.Errorf("rastro %v -> %v; quiero idéntico", antes, e.rastro())
	}
}

// El validador corre con la q de la transacción del POST (una sola conexión de escritura): puede escribir sin deadlock ni error
// y la caché de condiciones que lee es la vigente (solo {5} en la caché: 6 con CUIT se rechaza).
func TestCobroCC_ValidarReceptor_UsaLaTxDelPOST(t *testing.T) {
	e := nuevoCCDigital(t, 800_000)
	f := db.Fecha(apertura)
	e.exec(`INSERT INTO arca_condicion_iva (id, descripcion, actualizado_at) VALUES (5, 'Consumidor Final', ?)`, f)
	var escribio error
	e.svc.ConReceptorCC(func() dinero.Centavos { return topeCC }, fiscaldominio.ExigeIdentificacion,
		func(ctx context.Context, q db.Ejecutor, r dominio.ReceptorCC) error {
			// Una q de lectura aparte rechazaría esto: es la tx de escritura del POST.
			_, escribio = q.ExecContext(ctx, `UPDATE cliente SET updated_at = updated_at WHERE id = -1`)
			return validarReceptorCC(ctx, q, r)
		})
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qrCon(topeCC, &dominio.ReceptorCC{DocTipo: 80, DocNro: cuitJuanC, CondicionIVA: 6})); !esDatosInvalidos(err) {
		t.Fatalf("CUIT cond 6 con caché {5}: err = %v; quiero datos_invalidos", err)
	}
	if escribio != nil {
		t.Errorf("el validador no recibió la tx de escritura: %v", escribio)
	}
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qrCon(topeCC, dni(dniJuan))); err != nil {
		t.Errorf("DNI cond 5 con caché {5}: %v", err)
	}
}

func (e *ccDigital) payloads() []map[string]any {
	e.t.Helper()
	filas, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT payload_json FROM outbox WHERE evento = 'CobroCCFacturacionPedida' ORDER BY id`)
	if err != nil {
		e.t.Fatal(err)
	}
	defer filas.Close()
	var out []map[string]any
	for filas.Next() {
		var s string
		if err := filas.Scan(&s); err != nil {
			e.t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, m)
	}
	return out
}

// ADR 0041 Consecuencias: el evento lleva el tope vigente y NUNCA el receptor (dato personal).
func TestCobroCC_EventoLlevaTopeYNoLlevaReceptor(t *testing.T) {
	e := nuevoCCDigital(t, 800_000).conTope(topeCC)
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qrCon(topeCC, dni(dniJuan))); err != nil {
		t.Fatal(err)
	}
	ps := e.payloads()
	if len(ps) != 1 {
		t.Fatalf("eventos = %v; quiero 1", ps)
	}
	if ps[0]["tope_centavos"] != float64(topeCC) {
		t.Errorf("payload %v; quiero tope_centavos = %d", ps[0], topeCC)
	}
	crudo, _ := json.Marshal(ps[0])
	for _, malo := range []string{"doc_nro", "receptor", dniJuan, "doc_tipo"} {
		if strings.Contains(string(crudo), malo) {
			t.Errorf("el payload lleva %q: %s", malo, crudo)
		}
	}
}

// El documento nunca llega a logs, auditoría ni outbox.
func TestCobroCC_Logs_NoContienenDocumento(t *testing.T) {
	var buf bytes.Buffer
	previo := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previo) })

	e := nuevoCCDigital(t, 800_000).conTope(topeCC)
	_, _ = e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qr(topeCC))                                                                           // rechazo
	_, _ = e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qrCon(topeCC, &dominio.ReceptorCC{DocTipo: 96, DocNro: "9999999x", CondicionIVA: 5})) // inválido
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qrCon(topeCC, dni(dniJuan))); err != nil {
		t.Fatal(err)
	}
	if l := buf.String(); strings.Contains(l, dniJuan) || strings.Contains(l, "9999999x") {
		t.Errorf("el log lleva un documento: %s", l)
	}
	var det string
	if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT COALESCE(group_concat(detalle_json), '') FROM log_auditoria`).Scan(&det); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(det, dniJuan) || strings.Contains(det, "doc_nro") {
		t.Errorf("la auditoría lleva el documento: %s", det)
	}
}

// Aptitud (dry-run): exige / no exige / tope 0 / efectivo / facturable 0 con medio digital. No escribe nada.
func TestAptitudCobroCC_Tabla(t *testing.T) {
	casos := []struct {
		nombre    string
		tope      int64
		medio     string
		monto     int64
		facturado bool // el único cargo ya está facturado
		exige     bool
		facturab  int64
	}{
		{"exige: facturable igual al tope", topeCC, "QR", topeCC, false, true, topeCC},
		{"no exige: un centavo menos", topeCC, "QR", topeCC - 1, false, false, topeCC - 1},
		{"tope 0 nunca exige", 0, "QR", 800_000, false, false, 800_000},
		{"efectivo nunca exige", topeCC, "EFECTIVO", 800_000, false, false, 0},
		{"medio vacío es efectivo", topeCC, "", 800_000, false, false, 0},
		{"digital con facturable 0 no exige", topeCC, "TRANSFERENCIA", 600_000, true, false, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoCCDigital(t)
			e.cargo(800_000, c.facturado, time1m)
			e.conTope(c.tope)
			antes := e.rastro()
			cuentas := [3]int{e.contar(`SELECT count(*) FROM movimiento_cc`), e.contar(`SELECT count(*) FROM outbox`), e.contar(`SELECT count(*) FROM log_auditoria`)}
			ap, err := e.svc.AptitudCobroCC(conCaja(t), e.cliente, c.medio, dinero.Centavos(c.monto))
			if err != nil {
				t.Fatal(err)
			}
			if ap.ExigeReceptor != c.exige || int64(ap.FacturableCentavos) != c.facturab || int64(ap.TopeCentavos) != c.tope {
				t.Errorf("aptitud = %+v; quiero exige=%v facturable=%d tope=%d", ap, c.exige, c.facturab, c.tope)
			}
			despues := [3]int{e.contar(`SELECT count(*) FROM movimiento_cc`), e.contar(`SELECT count(*) FROM outbox`), e.contar(`SELECT count(*) FROM log_auditoria`)}
			if e.rastro() != antes || despues != cuentas {
				t.Errorf("la consulta escribió filas: %v -> %v, %v -> %v", antes, e.rastro(), cuentas, despues)
			}
		})
	}
}

// Sin cablear, la aptitud falla igual que el cobro (no inventa tope 0).
func TestAptitudCobroCC_SinCablear_Error(t *testing.T) {
	e := nuevoCCDigital(t, 800_000)
	e.svc.ConReceptorCC(nil, nil, nil)
	if _, err := e.svc.AptitudCobroCC(conCaja(t), e.cliente, "QR", 500_000); err == nil {
		t.Error("AptitudCobroCC sin cablear: quiero error")
	}
}

// ADR 0107: la vista previa dice a nombre de quién saldría la factura, sin escribir.
func TestPreviaCobroCC_Receptor_RN09(t *testing.T) {
	e := nuevoCCDigital(t, 800_000).conTope(topeCC)
	e.exec("UPDATE cliente SET doc_nro = ? WHERE id = ?", dniJuan, e.cliente)
	p, err := e.svc.PrevisualizarCobroCC(conCaja(t), e.cliente, "TRANSFERENCIA", 300_000)
	if err != nil || p.Receptor == nil || p.Receptor.DocNro != dniJuan || p.Receptor.DocTipo != 96 || p.ReceptorNombre == "" {
		t.Fatalf("previa = %+v, %v", p, err)
	}
	if p, err = e.svc.PrevisualizarCobroCC(conCaja(t), e.cliente, "EFECTIVO", 300_000); err != nil || p.Receptor != nil {
		t.Fatalf("efectivo sin factura = %+v, %v", p, err)
	}
}
