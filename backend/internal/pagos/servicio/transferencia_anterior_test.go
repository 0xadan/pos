// RN-03, RN-23.3 @PC-3 (propuesta 0072, ADR 0085): la transferencia se hizo mucho antes de anotar el pago. No se une sola:
// la factura espera y una persona elige.
package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/db"
)

func entornoAnterior(t *testing.T) *entornoCobros {
	t.Helper()
	e := nuevoEntornoCobros(t)
	e.sinClavesAjenas()
	e.svc.ConVentanaVinculo(dominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute})
	return e
}

// pagoDeCuenta es un cobro de Alt+W por transferencia, confirmado a mano ahora.
func (e *entornoCobros) pagoDeCuenta(id, monto int64) {
	e.t.Helper()
	f := db.Fecha(e.reloj.Ahora())
	e.sql(`INSERT INTO movimiento_cc (id, cliente_id, turno_id, usuario_id, tipo, monto_centavos, fecha_hora, created_at) VALUES (?, 1, 1, 1, 'PAGO', ?, ?, ?)`, id, -monto, f, f)
	e.sql(`INSERT INTO pago (id, movimiento_cc_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, created_at)
		VALUES (?, ?, 1, ?, 'TRANSFERENCIA', ?, 'APROBADO', 1, ?)`, id, id, e.cuentaMP, monto, f)
}

func TestTransferenciaAnterior_CobroDeCuentaPregunta(t *testing.T) {
	const horas8 = 8 * time.Hour
	casos := []struct {
		nombre string
		estado dominio.EstadoCobroRecibido
		antes  time.Duration
		monto  int64
		quiero bool
	}{
		{"8 horas antes, ya facturada", dominio.CobroRecibidoAFacturar, horas8, montoIgual, true},
		{"8 horas antes, sin facturar", dominio.CobroRecibidoRecibido, horas8, montoIgual, true},
		{"8 horas antes, a revisar", dominio.CobroRecibidoARevisar, horas8, montoIgual, true},
		{"7 días justos", dominio.CobroRecibidoAFacturar, dominio.AntesParaElegir, montoIgual, true},
		{"más de 7 días", dominio.CobroRecibidoAFacturar, dominio.AntesParaElegir + time.Second, montoIgual, false},
		{"otro monto", dominio.CobroRecibidoAFacturar, horas8, montoIgual + 1, false},
		{"marcada No es venta", dominio.CobroRecibidoNoEsVenta, horas8, montoIgual, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := entornoAnterior(t)
			cobro := e.cobroEn(c.estado, dominio.TipoCobroTransferenciaCVU, "7001", c.monto, e.reloj.Ahora().Add(-c.antes))
			e.pagoDeCuenta(1, montoIgual)
			res := e.vincular(1)
			if res.HayQueElegir != c.quiero || len(res.Pares) != 0 {
				t.Fatalf("resultado = %+v; quiero HayQueElegir=%v y nada unido solo", res, c.quiero)
			}
			l := e.aElegir()
			if !c.quiero {
				if len(l) != 0 {
					t.Errorf("a elegir = %+v; quiero ninguna", l)
				}
				return
			}
			if len(l) != 1 || l[0].VentaID != nil || len(l[0].Candidatos) != 1 || l[0].Candidatos[0].ID != cobro {
				t.Fatalf("a elegir = %+v; quiero el pago 1 con el cobro %d", l, cobro)
			}
			if err := e.svc.ElegirTransferencia(e.ctx, 1, &cobro, pin); err != nil {
				t.Fatal(err)
			}
			if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE id = ? AND pago_id = 1`, cobro); n != 1 {
				t.Error("el cobro elegido no quedó unido al pago")
			}
		})
	}
}

// En una venta espera si hay un cobro de ese monto, de los 7 días anteriores, ya facturado o por facturarse (ADR 0114).
func TestTransferenciaAnterior_Venta(t *testing.T) {
	for _, c := range []struct {
		nombre string
		estado dominio.EstadoCobroRecibido
		cola   string // manual del evento pendiente; vacío = sin evento
		antes  time.Duration
		quiero bool
	}{
		{"facturadas del momento", dominio.CobroRecibidoAFacturar, "", 2 * time.Minute, true},
		{"facturadas 8 horas antes", dominio.CobroRecibidoAFacturar, "", 8 * time.Hour, true},
		{"facturadas 8 días antes", dominio.CobroRecibidoAFacturar, "", 8 * 24 * time.Hour, false},
		{"a revisar: la automática ya no sale", dominio.CobroRecibidoARevisar, "false", 2 * time.Minute, false},
		{"a revisar con «Facturar» tocado", dominio.CobroRecibidoARevisar, "true", 2 * time.Minute, true},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			e := entornoAnterior(t)
			ahora := e.reloj.Ahora()
			for i, op := range []string{"7001", "7002"} { // dos iguales: con una sola se une sin preguntar
				id := e.cobroEn(c.estado, dominio.TipoCobroTransferenciaCVU, op, montoIgual, ahora.Add(-c.antes).Add(time.Duration(i)*time.Second))
				if c.estado == dominio.CobroRecibidoAFacturar { // siempre tiene su factura
					e.facturaDe(id)
				}
				if c.cola != "" {
					f := db.Fecha(ahora)
					e.sql(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at) VALUES (?, json_object('cobro_recibido_id', ?, 'manual', json(?)), 'PENDIENTE', 0, ?, ?)`,
						servicio.EventoCobroRecibidoFacturacionPedida, id, c.cola, f, f)
				}
			}
			e.pagoManual(1, 1, 41, montoIgual, ahora.Add(-time.Minute))
			if res := e.vincular(1); res.HayQueElegir != c.quiero || len(res.Pares) != 0 {
				t.Errorf("resultado = %+v; quiero HayQueElegir=%v", res, c.quiero)
			}
		})
	}
}

// «Facturar» sobre un cobro que puede ser un pago ya anotado: avisa, y solo sigue con la confirmación.
func TestTransferenciaAnterior_FacturarAManoAvisa(t *testing.T) {
	e := entornoAnterior(t)
	pub := e.conFacturacion()
	if _, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, true, pin); err != nil {
		t.Fatal(err)
	}
	e.activarFacturacion()
	transferida := e.reloj.Ahora().Add(time.Minute)
	e.reloj.Avanzar(8 * time.Hour)
	e.pagoDeCuenta(1, montoIgual)
	e.vincular(1)
	e.mpPagos.pagos = []dominio.PagoMP{ingresoCVU(7001, montoIgual, transferida)}
	id := e.consultar()["7001"].ID
	vista, _, err := e.svc.ListarCobrosRecibidos(e.ctx, 0, "", 10)
	if err != nil || len(vista) != 1 {
		t.Fatalf("lista = %+v, %v; quiero un cobro", vista, err)
	}
	if c := vista[0]; c.MotivoARevisar != dominio.MotivoPagoAnotado {
		t.Errorf("motivo = %q; quiero %q", c.MotivoARevisar, dominio.MotivoPagoAnotado)
	}
	if err := e.svc.FacturarCobroAMano(e.ctx, id, false, pin); !esError(err, dominio.ErrCobroYaAnotado) || len(pub.eventos) != 0 {
		t.Fatalf("sin confirmar = %v con %d pedidos; quiero ErrCobroYaAnotado y ninguno", err, len(pub.eventos))
	}
	if err := e.svc.FacturarCobroAMano(e.ctx, id, true, pin); err != nil || len(pub.eventos) != 1 {
		t.Fatalf("confirmado = %v con %d pedidos; quiero uno", err, len(pub.eventos))
	}
}

// La del momento se une sola aunque haya otra igual de días antes.
func TestTransferenciaAnterior_LaDelMomentoSeUneSola(t *testing.T) {
	e := entornoAnterior(t)
	ahora := e.reloj.Ahora()
	e.cobroEn(dominio.CobroRecibidoAFacturar, dominio.TipoCobroTransferenciaCVU, "7001", montoIgual, ahora.Add(-8*time.Hour))
	e.cobroEn(dominio.CobroRecibidoRecibido, dominio.TipoCobroTransferenciaCVU, "7002", montoIgual, ahora.Add(-time.Minute))
	e.pagoDeCuenta(1, montoIgual)
	if res := e.vincular(1); res.HayQueElegir || len(res.Pares) != 1 {
		t.Fatalf("resultado = %+v; quiero un par y no esperar", res)
	}
	if id, _ := e.idExternoDelPago(1); id != "mp:7002" {
		t.Errorf("id_externo = %q; quiero mp:7002", id)
	}
}

// «No es venta» sobre el único candidato suelta el pago: ya no hay nada que elegir.
func TestTransferenciaAnterior_NoEsVentaSuelta(t *testing.T) {
	e := entornoAnterior(t)
	id := e.cobroEn(dominio.CobroRecibidoRecibido, dominio.TipoCobroTransferenciaCVU, "7001", montoIgual, e.reloj.Ahora().Add(-8*time.Hour))
	e.pagoDeCuenta(1, montoIgual)
	if !e.vincular(1).HayQueElegir {
		t.Fatal("tenía que esperar")
	}
	// Es el candidato que hace esperar al pago: pide el PIN del Dueño (N-37).
	if _, err := e.svc.MarcarNoEsVenta(e.ctx, id, pin); err != nil {
		t.Fatal(err)
	}
	if l := e.aElegir(); len(l) != 0 {
		t.Errorf("a elegir = %+v; quiero ninguna", l)
	}
}

// La PC estuvo apagada: la transferencia aparece después de anotar el pago. No se factura sola.
func TestTransferenciaAnterior_ApareceDespuesDelPago(t *testing.T) {
	for _, c := range []struct {
		nombre string
		monto  int64
		estado string
		pedida int
	}{{"mismo monto", montoIgual, "ARevisar", 0}, {"otro monto", montoIgual + 60_000, "Recibido", 1}} {
		t.Run(c.nombre, func(t *testing.T) {
			e := entornoAnterior(t)
			pub := e.conFacturacion()
			if _, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, true, pin); err != nil {
				t.Fatal(err)
			}
			e.activarFacturacion()
			transferida := e.reloj.Ahora().Add(time.Minute)
			e.reloj.Avanzar(8 * time.Hour)
			e.pagoDeCuenta(1, montoIgual)
			e.vincular(1)
			e.mpPagos.pagos = []dominio.PagoMP{ingresoCVU(7001, c.monto, transferida)}
			cobros := e.consultar()
			e.cerrarCaja()
			if got := string(cobros["7001"].Estado); got != c.estado {
				t.Errorf("estado = %q; quiero %q (%+v)", got, c.estado, cobros)
			}
			if n := len(pub.eventos); n != c.pedida {
				t.Errorf("facturas pedidas = %d; quiero %d", n, c.pedida)
			}
		})
	}
}

// facturaDe deja al cobro con una factura en trámite, sin validar sus claves.
func (e *entornoCobros) facturaDe(cobro int64) {
	e.t.Helper()
	f := db.Fecha(e.reloj.Ahora())
	e.sql(`INSERT INTO comprobante_fiscal (cobro_recibido_id, cuit, punto_venta, tipo_cbte, monto_centavos, doc_tipo, doc_nro,
		condicion_iva_receptor, estado, intentos, created_at, updated_at) VALUES (?, ?, 4, 11, ?, 99, '0', 5, 'PendienteCAE', 0, ?, ?)`, cobro, cuit1, montoIgual, f, f)
}

// RN-04 RN-21 RN-23.3 (auditoría, N-42): el pago P (cuenta A) espera elección por un cobro ya facturado de la cuenta B.
// Anotar otra transferencia igual en la cuenta B no puede llevarse ese cobro solo: soltaría a P sin el PIN del Dueño y
// saldrían dos facturas si era su plata. El pago nuevo queda esperando también, ahora y en la vuelta del poller.
func TestCobroCandidatoDeOtraCuentaNoSeUneSolo_N42(t *testing.T) {
	e := entornoAnterior(t)
	ahora := e.reloj.Ahora()
	c := e.cobroEn(dominio.CobroRecibidoAFacturar, dominio.TipoCobroTransferenciaCVU, "6001", montoIgual, ahora.Add(-time.Minute))
	f := db.Fecha(ahora)
	e.sql(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at)
		VALUES (?, json_object('cobro_recibido_id', ?, 'manual', json('true')), 'PENDIENTE', 0, ?, ?)`,
		servicio.EventoCobroRecibidoFacturacionPedida, c, f, f)
	// P: un cobro de cuenta por transferencia anotado a mano en la otra cuenta.
	e.sql(`INSERT INTO movimiento_cc (id, cliente_id, turno_id, usuario_id, tipo, monto_centavos, fecha_hora, created_at) VALUES (1, 1, 1, 1, 'PAGO', ?, ?, ?)`, -montoIgual, f, f)
	e.sql(`INSERT INTO pago (id, movimiento_cc_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, created_at)
		VALUES (1, 1, 1, ?, 'TRANSFERENCIA', ?, 'APROBADO', 1, ?)`, e.manualID, montoIgual, f)
	if !e.vincular(1).HayQueElegir {
		t.Fatal("P tenía que esperar")
	}

	e.pagoManual(2, 2, 42, montoIgual, ahora.Add(-2*time.Minute))
	res := e.vincular(2)
	sigue := func(paso string) {
		t.Helper()
		if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE pago_id IS NOT NULL`); n != 0 {
			t.Errorf("%s: el cobro facturado se unió solo", paso)
		}
		if n := e.n(`SELECT count(*) FROM transferencia_a_elegir WHERE pago_id IN (1, 2) AND ninguna_en IS NULL`); n != 2 {
			t.Errorf("%s: esperando = %d; quiero los dos pagos", paso, n)
		}
	}
	if !res.HayQueElegir || len(res.Pares) != 0 {
		t.Errorf("anotar el segundo = %+v; quiero que espere", res)
	}
	sigue("al anotar")
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		_, err := e.repo.AplicarVinculos(e.ctx, tx, e.cuentaMP, dominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	sigue("en la vuelta del poller")
}
