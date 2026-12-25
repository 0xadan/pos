// RF-21 RN-22 RN-01 RN-21 RF-77 RNF-13 CP-29 CP-47 (T-PC6-15, ADR 0062): clave por envío del cobro de cuenta (Alt+W).
// El mismo envío, en serie o a la vez, deja un solo PAGO, un movimiento, una auditoría y un evento de facturación.
package servicio_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

const claveA, claveB = "5f0c7b7e-0a3c-4d0e-9d5e-1f6f0f9b1a01", "5f0c7b7e-0a3c-4d0e-9d5e-1f6f0f9b1a02"

func conClave(p dominio.PedidoCobroCC, clave string) dominio.PedidoCobroCC {
	p.ClaveSolicitud = &clave
	return p
}

type huellaCC struct{ Pagos, Movs, Imputaciones, Auditorias, Eventos int }

func (e *ccDigital) huella() huellaCC {
	e.t.Helper()
	return huellaCC{
		Pagos:        e.contar(`SELECT count(*) FROM pago WHERE movimiento_cc_id IS NOT NULL`),
		Movs:         e.contar(`SELECT count(*) FROM movimiento_cc WHERE tipo = 'PAGO'`),
		Imputaciones: e.contar(`SELECT count(*) FROM imputacion_cc`),
		Auditorias:   e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_DIGITAL_MANUAL'`),
		Eventos:      e.contar(`SELECT count(*) FROM outbox`),
	}
}

func (e *ccDigital) quiereHuella(que string, quiero huellaCC) {
	e.t.Helper()
	if got := e.huella(); got != quiero {
		e.t.Errorf("%s: %+v; quiero %+v", que, got, quiero)
	}
}

func (e *ccDigital) cobrar(p dominio.PedidoCobroCC) dominio.ResultadoCobroCC {
	e.t.Helper()
	res, err := e.svc.CobrarCuentaCorriente(conCaja(e.t), e.cliente, p)
	if err != nil {
		e.t.Fatalf("CobrarCuentaCorriente: %v", err)
	}
	return res
}

func (e *ccDigital) efectivo(monto, recibido int64) dominio.PedidoCobroCC {
	return dominio.PedidoCobroCC{MontoCentavos: dineroDe(monto), EfectivoRecibidoCentavos: centPtr(recibido)}
}

func (e *ccDigital) tarjeta(monto int64) dominio.PedidoCobroCC {
	return dominio.PedidoCobroCC{MontoCentavos: dineroDe(monto), Medio: "TARJETA", CuentaCobroID: ptr(e.cuenta),
		MarcaTarjeta: ptr("VISA"), Cuotas: ptr(3), Lote: ptr("0012"), Cupon: ptr("000345")}
}

// esElPrimero exige el resultado del primer cobro, marcado como repetido.
func esElPrimero(t *testing.T, got, primero dominio.ResultadoCobroCC) {
	t.Helper()
	if primero.Repetido {
		t.Error("el primer cobro salió como repetido")
	}
	if !got.Repetido {
		t.Error("el reintento no salió como repetido")
	}
	if got.FacturableCentavos != primero.FacturableCentavos {
		t.Errorf("facturable = %d; quiero %d", got.FacturableCentavos, primero.FacturableCentavos)
	}
	if !reflect.DeepEqual(got.Pago, primero.Pago) {
		t.Errorf("pago = %+v\nquiero %+v", got.Pago, primero.Pago)
	}
	if !reflect.DeepEqual(got.Movimiento, primero.Movimiento) {
		t.Errorf("movimiento = %+v\nquiero %+v", got.Movimiento, primero.Movimiento)
	}
	if got.SaldoAnteriorCentavos != primero.SaldoAnteriorCentavos || got.SaldoActualCentavos != primero.SaldoActualCentavos ||
		got.EfectivoRecibidoCentavos != primero.EfectivoRecibidoCentavos {
		t.Errorf("saldos y recibido = %d, %d, %d; quiero %d, %d, %d", got.SaldoAnteriorCentavos, got.SaldoActualCentavos,
			got.EfectivoRecibidoCentavos, primero.SaldoAnteriorCentavos, primero.SaldoActualCentavos, primero.EfectivoRecibidoCentavos)
	}
}

// Reproduce el pago doble: cargo de $8.000 y el mismo cobro de $3.000 enviado dos veces.
func TestCobroCC_MismoEnvioUnSoloPago(t *testing.T) {
	casos := map[string]struct {
		pedido   func(*ccDigital) dominio.PedidoCobroCC
		quiero   huellaCC
		esperado int64 // efectivo esperado (RN-22): fondo $20.000 + lo cobrado en efectivo
		recibido int64
	}{
		"efectivo con vuelto": {func(e *ccDigital) dominio.PedidoCobroCC {
			p := e.efectivo(300_000, 500_000)
			p.Nota = ptr("  a cuenta  ")
			return p
		}, huellaCC{1, 1, 1, 0, 1}, 2_300_000, 500_000}, // el evento es el pulso del cajón (RF-39)
		"QR":                       {func(e *ccDigital) dominio.PedidoCobroCC { return e.qr(300_000) }, huellaCC{1, 1, 1, 1, 1}, 2_000_000, 300_000},
		"tarjeta":                  {func(e *ccDigital) dominio.PedidoCobroCC { return e.tarjeta(300_000) }, huellaCC{1, 1, 1, 1, 1}, 2_000_000, 300_000},
		"QR con receptor ignorado": {func(e *ccDigital) dominio.PedidoCobroCC { return e.qrCon(300_000, dni(dniJuan)) }, huellaCC{1, 1, 1, 1, 1}, 2_000_000, 300_000},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoCCDigital(t, 800_000)
			p := conClave(c.pedido(e), claveA)
			primero := e.cobrar(p)
			e.avanzar()
			segundo := e.cobrar(p)
			e.quiereHuella("dos envíos iguales", c.quiero)
			esElPrimero(t, segundo, primero)
			if segundo.SaldoAnteriorCentavos != 800_000 || segundo.SaldoActualCentavos != 500_000 || int64(segundo.EfectivoRecibidoCentavos) != c.recibido {
				t.Errorf("saldos = %d → %d, recibido %d; quiero 800000 → 500000 y %d", segundo.SaldoAnteriorCentavos,
					segundo.SaldoActualCentavos, segundo.EfectivoRecibidoCentavos, c.recibido)
			}
			facturable := int64(300_000)  // el cargo no estaba facturado (RN-01)
			if c.quiero.Auditorias == 0 { // en efectivo no se factura
				facturable = 0
			}
			if int64(segundo.FacturableCentavos) != facturable {
				t.Errorf("facturable = %d; quiero %d", segundo.FacturableCentavos, facturable)
			}
			esp, err := e.svc.EfectivoEsperadoTurnoAbierto(conCaja(t))
			if err != nil {
				t.Fatal(err)
			}
			if int64(esp.EsperadoEfectivoCentavos) != c.esperado {
				t.Errorf("efectivo esperado = %d; quiero %d", esp.EsperadoEfectivoCentavos, c.esperado)
			}
		})
	}
}

// El mismo envío a la vez: uno solo cobra y los demás reciben ese cobro.
func TestCobroCC_MismoEnvioALaVez(t *testing.T) {
	e := nuevoCCDigital(t, 800_000)
	p := conClave(e.qr(300_000), claveA)
	const n = 8
	res, errs := make([]dominio.ResultadoCobroCC, n), make([]error, n)
	ctx := conCaja(t)
	largada := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			<-largada
			res[i], errs[i] = e.svc.CobrarCuentaCorriente(ctx, e.cliente, p)
		})
	}
	close(largada)
	wg.Wait()
	nuevos := 0
	for i := range n {
		if errs[i] != nil {
			t.Errorf("envío %d: %v", i, errs[i])
		}
		if !res[i].Repetido {
			nuevos++
		}
		if res[i].Pago.ID != res[0].Pago.ID {
			t.Errorf("envío %d: pago %d; quiero %d", i, res[i].Pago.ID, res[0].Pago.ID)
		}
	}
	if nuevos != 1 {
		t.Errorf("cobros nuevos = %d; quiero 1", nuevos)
	}
	e.quiereHuella("ocho envíos a la vez", huellaCC{1, 1, 1, 1, 1})
}

// La misma clave con otros datos se rechaza y no escribe nada.
func TestCobroCC_ClaveConOtrosDatos(t *testing.T) {
	type cambio func(*ccDigital, *dominio.PedidoCobroCC)
	qr := func(e *ccDigital) dominio.PedidoCobroCC { return e.qr(300_000) }
	ef := func(e *ccDigital) dominio.PedidoCobroCC { return e.efectivo(300_000, 500_000) }
	tj := func(e *ccDigital) dominio.PedidoCobroCC { return e.tarjeta(300_000) }
	casos := map[string]struct {
		base   func(*ccDigital) dominio.PedidoCobroCC
		cambio cambio
	}{
		"monto":         {qr, func(_ *ccDigital, p *dominio.PedidoCobroCC) { p.MontoCentavos = 300_001 }},
		"medio digital": {qr, func(_ *ccDigital, p *dominio.PedidoCobroCC) { p.Medio = "TRANSFERENCIA" }},
		"QR a efectivo": {qr, func(_ *ccDigital, p *dominio.PedidoCobroCC) { p.Medio, p.CuentaCobroID = "", nil }},
		"cuenta": {qr, func(e *ccDigital, p *dominio.PedidoCobroCC) {
			p.CuentaCobroID = ptr(e.exec(`INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_transferencia, admite_qr, admite_tarjeta, created_at, updated_at)
				SELECT cuit, tipo, 'Otra', 1, 1, 1, created_at, updated_at FROM cuenta_cobro WHERE id = ?`, e.cuenta))
		}},
		"recibido":         {ef, func(_ *ccDigital, p *dominio.PedidoCobroCC) { p.EfectivoRecibidoCentavos = centPtr(400_000) }},
		"recibido ausente": {ef, func(_ *ccDigital, p *dominio.PedidoCobroCC) { p.EfectivoRecibidoCentavos = nil }},
		"nota":             {ef, func(_ *ccDigital, p *dominio.PedidoCobroCC) { p.Nota = ptr("otra") }},
		"marca":            {tj, func(_ *ccDigital, p *dominio.PedidoCobroCC) { p.MarcaTarjeta = ptr("MASTER") }},
		"cuotas":           {tj, func(_ *ccDigital, p *dominio.PedidoCobroCC) { p.Cuotas = ptr(1) }},
		"lote":             {tj, func(_ *ccDigital, p *dominio.PedidoCobroCC) { p.Lote = ptr("0013") }},
		"cupón":            {tj, func(_ *ccDigital, p *dominio.PedidoCobroCC) { p.Cupon = ptr("000346") }},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoCCDigital(t, 800_000)
			p := conClave(c.base(e), claveA)
			e.cobrar(p)
			antes := e.huella()
			c.cambio(e, &p)
			if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, p); !errors.Is(err, dominio.ErrClaveCobroRepetida) {
				t.Errorf("error = %v; quiero clave_repetida", err)
			}
			e.quiereHuella("con otros datos", antes)
		})
	}
	t.Run("cliente", func(t *testing.T) {
		e := nuevoCCDigital(t, 800_000)
		p := conClave(e.efectivo(300_000, 300_000), claveA)
		e.cobrar(p)
		antes := e.huella()
		otro, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Ana", SaldoInicialCentavos: 800_000})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), otro.ID, p); !errors.Is(err, dominio.ErrClaveCobroRepetida) {
			t.Errorf("error = %v; quiero clave_repetida", err)
		}
		e.quiereHuella("otro cliente", antes)
	})
	// Desde el tope el receptor se guarda: cambiarlo no puede perderse en silencio (RN-09).
	t.Run("receptor guardado", func(t *testing.T) {
		e := nuevoCCDigital(t, 800_000)
		cablearReceptorCC(e.svc, 300_000)
		primero := e.cobrar(conClave(e.qrCon(300_000, dni("30123456")), claveA))
		esElPrimero(t, e.cobrar(conClave(e.qrCon(300_000, dni("30123456")), claveA)), primero)
		for _, r := range []*dominio.ReceptorCC{nil, dni("30123457")} {
			if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, conClave(e.qrCon(300_000, r), claveA)); !errors.Is(err, dominio.ErrClaveCobroRepetida) {
				t.Errorf("receptor %v: error = %v; quiero clave_repetida", r, err)
			}
		}
		e.quiereHuella("otro receptor", huellaCC{1, 1, 1, 1, 1})
	})
}

// RN-09, ADR 0041: sin tope el receptor se guarda siempre que hay comprobante; agregarlo en un reintento es otro dato.
// Si no hay comprobante (el cargo ya estaba facturado) se ignora, igual que en el primer envío.
func TestCobroCC_ReceptorAgregadoSinTope(t *testing.T) {
	for nombre, c := range map[string]struct {
		facturado bool
		quiero    error
	}{"con comprobante": {false, dominio.ErrClaveCobroRepetida}, "sin comprobante": {true, nil}} {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoCCDigital(t)
			e.cargo(800_000, c.facturado, time.Minute)
			cablearReceptorCC(e.svc, 0)
			e.cobrar(conClave(e.qr(300_000), claveA))
			antes := e.huella()
			_, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, conClave(e.qrCon(300_000, dni(dniJuan)), claveA))
			if !errors.Is(err, c.quiero) {
				t.Errorf("error = %v; quiero %v", err, c.quiero)
			}
			e.quiereHuella("receptor agregado", antes)
		})
	}
}

// Dos cobros iguales a propósito valen los dos: con claves distintas o sin clave (como hasta ahora).
func TestCobroCC_DosCobrosIgualesAProposito(t *testing.T) {
	for nombre, claves := range map[string][2]*string{"claves distintas": {ptr(claveA), ptr(claveB)}, "sin clave": {}} {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoCCDigital(t, 800_000)
			p := e.qr(300_000)
			p.ClaveSolicitud = claves[0]
			uno := e.cobrar(p)
			p.ClaveSolicitud = claves[1]
			dos := e.cobrar(p)
			if uno.Repetido || dos.Repetido || uno.Pago.ID == dos.Pago.ID || dos.SaldoActualCentavos != 200_000 {
				t.Errorf("pagos %d y %d, repetidos %v y %v, saldo %d; quiero dos cobros y saldo 200000", uno.Pago.ID, dos.Pago.ID,
					uno.Repetido, dos.Repetido, dos.SaldoActualCentavos)
			}
			e.quiereHuella("dos cobros", huellaCC{2, 2, 2, 2, 2})
		})
	}
}

// El reintento responde igual aunque el primer cobro haya cambiado lo que hoy se valida antes de cobrar.
func TestCobroCC_ReintentoTrasCambios(t *testing.T) {
	casos := map[string]struct {
		monto  int64
		cambio func(*ccDigital)
	}{
		"saldo en cero": {800_000, func(*ccDigital) {}},
		"turno cerrado": {300_000, func(e *ccDigital) {
			var turno int64
			if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT id FROM caja_turno WHERE estado = 'ABIERTO'`).Scan(&turno); err != nil {
				e.t.Fatal(err)
			}
			e.cerrar(turno)
		}},
		"cliente de baja": {800_000, func(e *ccDigital) {
			if err := e.svc.DarDeBajaCliente(conCaja(e.t), e.cliente); err != nil {
				e.t.Fatal(err)
			}
		}},
		"cuenta desactivada": {300_000, func(e *ccDigital) {
			e.exec(`UPDATE cuenta_cobro SET activo = 0, deleted_at = created_at WHERE id = ?`, e.cuenta)
		}},
		"otro cobro después": {300_000, func(e *ccDigital) { e.cobrar(conClave(e.qr(100_000), claveB)) }},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoCCDigital(t, 800_000)
			p := conClave(e.qr(c.monto), claveA)
			primero := e.cobrar(p)
			c.cambio(e)
			antes := e.huella()
			esElPrimero(t, e.cobrar(p), primero)
			e.quiereHuella("reintento", antes)
		})
	}
}

// Un cobro rechazado no gasta la clave: se corrige y se reenvía con la misma.
func TestCobroCC_RechazoNoGastaLaClave(t *testing.T) {
	e := nuevoCCDigital(t, 800_000)
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, conClave(e.qr(900_000), claveA)); !errors.Is(err, dominio.ErrAbonoSuperaDeuda) {
		t.Fatalf("error = %v; quiero abono_supera_deuda", err)
	}
	if res := e.cobrar(conClave(e.qr(300_000), claveA)); res.Repetido {
		t.Error("el cobro corregido salió como repetido")
	}
	e.quiereHuella("corregido", huellaCC{1, 1, 1, 1, 1})
}

func TestCobroCC_ClaveInvalida(t *testing.T) {
	e := nuevoCCDigital(t, 800_000)
	for _, clave := range []string{"", "   ", strings.Repeat("x", 101)} {
		_, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, conClave(e.qr(300_000), clave))
		if de, ok := errors.AsType[*dominio.Error](err); !ok || de.Codigo != dominio.CodigoDatosInvalidos {
			t.Errorf("clave de %d caracteres: %v; quiero datos_invalidos", len(clave), err)
		}
	}
	e.quiereHuella("clave inválida", huellaCC{})
	e.cobrar(conClave(e.qr(300_000), strings.Repeat("x", 100)))
}

type pinFijo struct{ dueno int64 }

func (p pinFijo) RequierePIN(_ context.Context, s usuarios.Solicitud) (usuarios.Autorizacion, error) {
	if string(s.PIN) != "1234" {
		return usuarios.Autorizacion{}, usuarios.ErrPINIncorrecto
	}
	return usuarios.Autorizacion{AutorizadoPor: p.dueno}, nil
}

// RF-77 RN-21: el Cajero repite el envío con el PIN del Dueño: un cobro y una auditoría con quién autorizó.
func TestCobroCC_CajeroRepiteConPIN(t *testing.T) {
	e := nuevoCCDigital(t, 800_000)
	e.svc.ConPIN(pinFijo{e.dueno})
	cajero := e.cajero("Caro")
	ctx := operador.Con(conCaja(t), operador.Operador{UsuarioID: cajero, Rol: "CAJERO", DispositivoID: e.caja})
	p := conClave(e.qr(300_000), claveA)
	p.PIN = registro.Secreto("1234")
	primero, err := e.svc.CobrarCuentaCorriente(ctx, e.cliente, p)
	if err != nil {
		t.Fatal(err)
	}
	segundo, err := e.svc.CobrarCuentaCorriente(ctx, e.cliente, p)
	if err != nil {
		t.Fatal(err)
	}
	esElPrimero(t, segundo, primero)
	if a := segundo.Pago.AutorizadoPor; a == nil || *a != e.dueno {
		t.Errorf("autorizado por = %v; quiero %d", a, e.dueno)
	}
	e.quiereHuella("cajero", huellaCC{1, 1, 1, 1, 1})
	p.PIN = ""
	if _, err := e.svc.CobrarCuentaCorriente(ctx, e.cliente, p); err == nil {
		t.Error("el reintento sin PIN del Cajero: quiero pin_requerido")
	}
}

// Con el fiado apagado después del cobro, el reintento responde el primer cobro y la deuda se sigue cobrando.
func TestCobroCC_ReintentoConFiadoApagado(t *testing.T) {
	e := nuevoCCDigital(t, 800_000)
	p := conClave(e.efectivo(300_000, 300_000), claveA)
	primero := e.cobrar(p)
	var err error
	e.svc, err = servicio.NuevoConFlags(e.base, sqlite.NuevoRepositorio(e.base), e.ventas, e.reloj,
		auditoria.NuevoServicio(e.reloj, e.base, servicio.Acciones()...), porDefecto, false)
	if err != nil {
		t.Fatal(err)
	}
	e.svc.ConOutbox(e.pub)
	esElPrimero(t, e.cobrar(p), primero)
	// Una deuda que ya existe se sigue cobrando con el fiado apagado.
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, conClave(p, claveB)); err != nil {
		t.Errorf("cobro nuevo con el fiado apagado = %v", err)
	}
	e.quiereHuella("fiado apagado", huellaCC{2, 2, 2, 0, 2})
}
