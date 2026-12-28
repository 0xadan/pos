// RN-03 RN-04 RN-12 RN-23 CP «Pago tardío de un cobro de cuenta» (T-NUE-124, propuesta 0131): la plata de un cobro de cuenta
// con QR no entra también en Cobros recibidos ni se factura dos veces.
package servicio_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/integrados"
	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	contabilidad "pos/backend/internal/contabilidad/servicio"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/pagos/adaptadores/falso"
	"pos/backend/internal/pagos/casoscobro"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

// conCobroQR conecta el cobro de cuenta con QR. El Mercado Pago falso paga a los 10 s.
func (e *entornoCierre) conCobroQR() {
	e.t.Helper()
	e.sql(`UPDATE cuenta_cobro SET mp_store_id = '1', mp_external_pos_id = 'CAJA1' WHERE id = ?`, e.cuentaMP)
	e.svc.ConOrdenesMP(falso.NuevasOrdenesMP(e.reloj))
	e.cont.ConReceptorCC(func() dinero.Centavos { return topeFx }, fiscaldominio.ExigeIdentificacion,
		func(context.Context, db.Ejecutor, contabilidaddominio.ReceptorCC) error { return nil })
	e.cont.ConCobrosIntegrados(integrados.Nuevo(e.svc), e.limite, func() contabilidad.ConfigIntegrado {
		return contabilidad.ConfigIntegrado{QR: true, Vencimiento: 10 * time.Minute}
	}, nil)
}

func (e *entornoCierre) cobrarConQR(cliente, monto int64) contabilidad.VistaCobroCC {
	e.t.Helper()
	clave := fmt.Sprintf("qr-%d", e.reloj.Ahora().UnixNano())
	v, _, err := e.cont.IniciarCobroIntegrado(e.ctx, cliente, contabilidaddominio.PedidoCobroCC{Medio: "QR",
		MontoCentavos: dinero.Centavos(monto), CuentaCobroID: &e.cuentaMP, ClaveSolicitud: &clave})
	if err != nil {
		e.t.Fatal(err)
	}
	return v
}

func (e *entornoCierre) vueltaQR(avanza time.Duration) {
	e.t.Helper()
	e.reloj.Avanzar(avanza)
	if err := e.cont.VueltaCobrosIntegrados(e.ctx); err != nil {
		e.t.Fatal(err)
	}
}

func pagoQR(id int64, monto int64, creado time.Time, ref, orden string) dominio.PagoMP {
	p := ingresoCVU(id, monto, creado) // la forma que «Cobros recibidos» tomaría
	p.ExternalReference, p.OrderID = ref, orden
	return p
}

func TestCobroDeCuentaConQR_NoEntraEnCobrosRecibidos(t *testing.T) {
	for _, momento := range []string{"esperando", "registrado", "tardío"} {
		t.Run(momento, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			e.conCobroQR()
			m := e.cliente("Marta G.")
			e.fiar(m, 900, montoFiado, false)
			v := e.cobrarConQR(m, montoFiado)
			if v.OrdenID == "" {
				t.Fatalf("cobro = %+v", v)
			}
			switch momento {
			case "registrado":
				e.vueltaQR(11 * time.Second)
			case "tardío":
				e.sql(`UPDATE intento_cobro_cc SET estado = 'Timeout', respuesta_json = json_object('pasado_manual', json('true'), 'pasado_en', ?) WHERE id = ?`,
					e.reloj.Ahora().Format(time.RFC3339Nano), v.ID)
				e.vueltaQR(11 * time.Second)
				if n := e.n(`SELECT count(*) FROM intento_cobro_cc WHERE tardio = 'PENDIENTE'`); n != 1 {
					t.Fatal("tenía que quedar pendiente de que alguien decida")
				}
			}
			ahora := e.reloj.Ahora()
			e.llega(pagoQR(101, montoFiado, ahora, v.ReferenciaExterna, v.OrdenID), pagoQR(102, montoFiado, ahora, v.ReferenciaExterna, ""),
				pagoQR(103, montoFiado, ahora, "", v.OrdenID), pagoQR(104, montoFiado+100, ahora, "", ""))
			if n := e.n(`SELECT count(*) FROM cobro_recibido`); n != 1 {
				t.Fatalf("cobros recibidos = %d; quiero 1 (el ajeno)", n)
			}
			if momento == "esperando" {
				return
			}
			e.cerrar()
			e.procesar()
			quiero := map[string]int{"registrado": 1, "tardío": 0}[momento]
			if n := e.n(`SELECT count(*) FROM comprobante_fiscal WHERE monto_centavos = ?`, montoFiado); n != quiero {
				t.Errorf("facturas por el QR = %d; quiero %d", n, quiero)
			}
		})
	}
}

// RN-26 (ADR 0127 y 0128): la comisión del QR de una deuda se anota como QR, aunque Mercado Pago lo muestre como transferencia.
func TestCobroDeCuentaConQR_ComisionInformada(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.conCobroQR()
	m := e.cliente("Marta G.")
	e.fiar(m, 900, montoFiado, false)
	v := e.cobrarConQR(m, montoFiado)
	e.vueltaQR(11 * time.Second)
	p := pagoQR(101, montoFiado, e.reloj.Ahora(), v.ReferenciaExterna, v.OrdenID)
	fee := dinero.Centavos(100)
	p.ComisionCentavos = &fee
	e.llega(p)
	if n := e.n(`SELECT count(*) FROM comision_informada WHERE medio = 'QR' AND intento_cobro_id IS NULL`); n != 1 {
		t.Errorf("comisiones anotadas como QR = %d; quiero 1", n)
	}
}

// Un cobro que ya estaba en Cobros recibidos con el mismo ID externo no se factura solo, ni a mano, ni se ofrece para unir.
func TestCobroDeCuentaConQR_YaRecibido(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.conCobroQR()
	cobro := e.cvu(101, montoFiado)
	m := e.cliente("Marta G.")
	e.fiar(m, 900, montoFiado, false)
	v := e.cobrarConQR(m, montoFiado)
	e.sql(`UPDATE intento_cobro_cc SET estado = 'Timeout' WHERE id = ?`, v.ID)
	e.sql(`UPDATE intento_cobro_cc SET estado = 'Aprobado', tardio = 'PENDIENTE', respuesta_json = '{"id_externo":"mp:101"}' WHERE id = ?`, v.ID)
	if usado, err := e.repo.PagoExternoUsado(e.ctx, e.base.Lector(), "mp:101"); err != nil || !usado {
		t.Errorf("usado = %v, %v", usado, err)
	}
	if err := e.svc.FacturarCobroAMano(e.ctx, cobro, true, pin); !errors.Is(err, dominio.ErrCobroVinculado) {
		t.Errorf("facturar a mano = %v", err)
	}
	e.cerrar()
	e.procesar()
	if n := e.cbtes(cobro); n != 0 {
		t.Errorf("facturas del cobro recibido = %d; quiero 0", n)
	}
}

// RN-03: con el cobro de una deuda esperando, esa cuenta no abre el de una venta ni cambia su conexión (D5).
func TestCobroDeCuentaConQR_OcupaLaCuenta(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.conCobroQR()
	m := e.cliente("Marta G.")
	e.fiar(m, 900, montoFiado, false)
	e.cobrarConQR(m, montoFiado)
	e.ticket(901, 5_000, "EsperandoPago")
	err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		_, err := e.svc.CrearIntento(e.ctx, tx, 901, e.cuentaMP, 5_000, time.Minute, false)
		return err
	})
	if !errors.Is(err, dominio.ErrCuentaConCobroQR) {
		t.Errorf("abrir la venta = %v", err)
	}
	if _, err := e.svc.QuitarMP(e.ctx, e.cuentaMP, pin); !errors.Is(err, dominio.ErrCuentaConCobroQR) {
		t.Errorf("desconectar = %v", err)
	}
	// B-025: tampoco se da de baja; un pago tardío suelto dejaría de verse.
	if _, err := e.svc.BajaCuenta(e.ctx, e.cuentaMP, pin); !errors.Is(err, dominio.ErrCuentaConCobroQR) {
		t.Errorf("dar de baja = %v", err)
	}
}

// B-031 (RN-03, RN-21): antes de anotar un pago tardío se consulta la orden; si ya se devolvió o Mercado Pago no contesta,
// no se anota y la deuda queda como estaba.
func TestCobroDeCuentaConQR_TardioDevueltoNoSeAnota(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.conCobroQR()
	mp := casoscobro.NuevoMP()
	e.svc.ConOrdenesMP(mp)
	m := e.cliente("Marta G.")
	e.fiar(m, 900, montoFiado, false)
	v := e.cobrarConQR(m, montoFiado)
	e.sql(`UPDATE intento_cobro_cc SET estado = 'Timeout', respuesta_json = json_object('pasado_manual', json('true'), 'pasado_en', ?) WHERE id = ?`,
		e.reloj.Ahora().Format(time.RFC3339Nano), v.ID)
	mp.Poner("processed")
	e.vueltaQR(2 * time.Second)
	if n := e.n(`SELECT count(*) FROM intento_cobro_cc WHERE tardio = 'PENDIENTE'`); n != 1 {
		t.Fatal("tenía que quedar pendiente de que alguien decida")
	}
	ctx := sesion.ConDispositivo(e.ctx, sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"})
	sinAnotar := func() {
		t.Helper()
		saldo := e.n(`SELECT SUM(monto_centavos) FROM movimiento_cc WHERE cliente_id = ?`, m)
		pend := e.n(`SELECT count(*) FROM intento_cobro_cc WHERE tardio = 'PENDIENTE'`)
		if pagos := e.n(`SELECT count(*) FROM pago WHERE id_externo IS NOT NULL`); pagos != 0 || saldo != montoFiado || pend != 1 {
			t.Errorf("pagos = %d, saldo = %d, pendientes = %d; quiero 0, %d y 1", pagos, saldo, pend, montoFiado)
		}
	}
	codigo := func(err error) string {
		if x, ok := errors.AsType[*contabilidaddominio.Error](err); ok {
			return x.Codigo
		}
		return fmt.Sprint(err)
	}

	mp.Fallar(dominio.ErrMPSinConexion, "consultar")
	_, err := e.cont.ResolverPagoTardio(ctx, m, v.ID, contabilidaddominio.TardioAnotado, pin)
	if codigo(err) != "no_disponible" {
		t.Errorf("sin respuesta = %v; quiero no_disponible", err)
	}
	sinAnotar()

	mp.Fallar(nil, "consultar")
	mp.Devolver()
	_, err = e.cont.ResolverPagoTardio(ctx, m, v.ID, contabilidaddominio.TardioAnotado, pin)
	if codigo(err) != "pago_devuelto" {
		t.Errorf("devuelto = %v; quiero pago_devuelto", err)
	}
	sinAnotar()

	// B-031: un estado que no se reconoce (un contracargo) tampoco confirma el pago.
	mp.Contracargar()
	_, err = e.cont.ResolverPagoTardio(ctx, m, v.ID, contabilidaddominio.TardioAnotado, pin)
	if codigo(err) != "pago_no_confirmado" {
		t.Errorf("estado desconocido = %v; quiero pago_no_confirmado", err)
	}
	sinAnotar()

	if _, err := e.cont.ResolverPagoTardio(ctx, m, v.ID, contabilidaddominio.TardioDevuelto, pin); err != nil {
		t.Errorf("marcar devuelto: %v", err)
	}
}

// RN-04 RN-12 RN-23: la factura del cobro recibido ya estaba pedida cuando ese mismo pago se aprobó en el cobro de cuenta. El
// worker vuelve a mirar y no emite.
func TestCobroDeCuentaConQR_ConLaFacturaYaPedida(t *testing.T) {
	const monto = 200_000 // otro que el del QR: así lo reconoce solo por su ID
	for _, c := range []struct {
		nombre, externo string
		aMano           bool
		quiero          int
	}{{"del cierre", "mp:101", false, 0}, {"del cierre, otro pago", "mp:999", false, 1},
		{"a mano", "mp:101", true, 0}, {"a mano, otro pago", "mp:999", true, 1}} {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			e.conCobroQR()
			cobro := e.cvu(101, monto)
			if c.aMano {
				if err := e.svc.FacturarCobroAMano(e.ctx, cobro, false, pin); err != nil {
					t.Fatal(err)
				}
			} else {
				e.cerrar()
				e.abrirTurno()
			}
			if e.eventos() != 1 {
				t.Fatal("la factura tenía que quedar pedida")
			}
			e.tardio(c.externo)
			e.procesar()
			if n := e.cbtes(cobro); n != c.quiero {
				t.Errorf("facturas del cobro recibido = %d; quiero %d", n, c.quiero)
			}
		})
	}
}

// tardio deja un cobro de cuenta con QR de montoFiado aprobado con ese ID externo y sin anotar.
func (e *entornoCierre) tardio(idExterno string) {
	e.t.Helper()
	m := e.cliente("Marta G.")
	e.fiar(m, 900, montoFiado, false)
	v := e.cobrarConQR(m, montoFiado)
	e.sql(`UPDATE intento_cobro_cc SET estado = 'Timeout' WHERE id = ?`, v.ID)
	e.sql(`UPDATE intento_cobro_cc SET estado = 'Aprobado', tardio = 'PENDIENTE', respuesta_json = json_object('id_externo', ?) WHERE id = ?`, idExterno, v.ID)
}

// RN-12 RN-23.3: el cobro recibido que es del cobro de cuenta no se une a una transferencia igual anotada a mano.
func TestCobroDeCuentaConQR_NoSeUneAOtroPago(t *testing.T) {
	for externo, quiero := range map[string]int{"mp:101": 0, "mp:999": 1} {
		t.Run(externo, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			e.svc.ConVentanaVinculo(ventanaRN03)
			e.conCobroQR()
			e.cvu(101, montoFiado)
			e.tardio(externo)
			e.ventaAMano(901, "TRANSFERENCIA", e.cuentaMP, montoFiado)
			e.vincular(901)
			if n := e.n(`SELECT count(*) FROM pago WHERE id = 901 AND id_externo = 'mp:101'`); n != quiero {
				t.Errorf("unidos = %d; quiero %d", n, quiero)
			}
		})
	}
}

// RN-23.3 ADR 0114: ya facturado, tampoco se ofrece para elegir ni hace esperar la factura de esa transferencia.
func TestCobroDeCuentaConQR_NoSeOfreceParaElegir(t *testing.T) {
	for externo, quiero := range map[string]int{"mp:101": 0, "mp:999": 1} {
		t.Run(externo, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			e.svc.ConVentanaVinculo(ventanaRN03)
			e.conCobroQR()
			cobro := e.cvu(101, montoFiado)
			e.cerrar()
			e.procesar()
			if e.cbtes(cobro) != 1 {
				t.Fatal("tenía que estar facturado")
			}
			e.abrirTurno()
			// Dos transferencias que ya esperaban que se elija: una en la misma cuenta y otra en una manual.
			e.reloj.Avanzar(time.Hour)
			for id, cuenta := range map[int64]int64{901: e.cuentaMP, 902: e.manualID} {
				e.ventaAMano(id, "TRANSFERENCIA", cuenta, montoFiado)
				e.vincular(id)
			}
			antes := e.candidatos()
			if antes[901] != 1 || antes[902] != 1 {
				t.Fatalf("candidatos antes = %v; quiero uno en cada una", antes)
			}
			e.tardio(externo)
			for id, n := range e.candidatos() {
				if n != quiero {
					t.Errorf("candidatos de %d = %d; quiero %d", id, n, quiero)
				}
			}
			e.ventaAMano(950, "TRANSFERENCIA", e.manualID, montoFiado)
			espera, err := e.repo.PagoPorElegir(e.ctx, e.base.Lector(), 950, ventanaRN03)
			if err != nil || espera != (quiero == 1) {
				t.Errorf("la factura espera = %v, %v", espera, err)
			}
		})
	}
}

// candidatos cuenta los cobros recibidos que se ofrecen para cada pago sin resolver.
func (e *entornoCierre) candidatos() map[int64]int {
	e.t.Helper()
	lista, err := e.svc.TransferenciasAElegir(e.ctx)
	if err != nil {
		e.t.Fatal(err)
	}
	out := map[int64]int{}
	for _, x := range lista {
		out[x.PagoID] = len(x.Candidatos)
	}
	return out
}

// B-031: con un pago tardío sin anotar no se desconecta ni se da de baja la cuenta: después no habría con qué consultarlo.
func TestCobroDeCuentaConQR_TardioPendienteFrenaQuitarMPYBaja(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.conCobroQR()
	e.tardio("mp:101")
	for nombre, f := range map[string]func() error{
		"quitar Mercado Pago": func() error { _, err := e.svc.QuitarMP(e.ctx, e.cuentaMP, pin); return err },
		"dar de baja":         func() error { _, err := e.svc.BajaCuenta(e.ctx, e.cuentaMP, pin); return err },
	} {
		if err := f(); !errors.Is(err, dominio.ErrCuentaConPagoSinAnotar) {
			t.Errorf("%s = %v; quiero ErrCuentaConPagoSinAnotar", nombre, err)
		}
	}
	e.sql(`UPDATE intento_cobro_cc SET tardio = 'DEVUELTO' WHERE tardio = 'PENDIENTE'`)
	if _, err := e.svc.QuitarMP(e.ctx, e.cuentaMP, pin); err != nil {
		t.Errorf("resuelto, quitar = %v", err)
	}
}

// RF-07 (auditoría, T10-10; decisión del Dueño, 2026-12-27): con un pago tardío sin anotar la cuenta no se reconecta con
// otro usuario de Mercado Pago, que no podría consultarlo. Con el mismo usuario (token nuevo) sí.
func TestCobroDeCuentaConQR_TardioPendienteFrenaOtroUsuarioMP_T1010(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.conCobroQR()
	e.tardio("mp:101")
	mismo := registro.Secreto("TEST-renovado")
	if _, err := e.svc.ConectarMP(e.ctx, e.cuentaMP, "TEST-usuario-999", pin); !errors.Is(err, dominio.ErrCuentaConPagoSinAnotar) {
		t.Errorf("otro usuario = %v; quiero ErrCuentaConPagoSinAnotar", err)
	}
	if _, err := e.svc.ConectarMP(e.ctx, e.cuentaMP, mismo, pin); err != nil {
		t.Errorf("mismo usuario = %v; quiero que se pueda", err)
	}
	e.sql(`UPDATE intento_cobro_cc SET tardio = 'DEVUELTO' WHERE tardio = 'PENDIENTE'`)
	if _, err := e.svc.ConectarMP(e.ctx, e.cuentaMP, "TEST-usuario-999", pin); err != nil {
		t.Errorf("resuelto, otro usuario = %v", err)
	}
}
