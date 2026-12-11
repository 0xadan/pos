// RF-10 RN-01 RF-86 RF-77 RN-21 CP-47 @PC-3 HU-08 (T-PC3-04, tanda 2): Alt+W con Transferencia, QR o Tarjeta en modo Manual,
// imputación FIFO en la misma transacción y evento CobroCCFacturacionPedida. SQLite temporal, outbox real vía espía, reloj falso.
// Importes en centavos ($5.000 = 500.000). La emisión a ARCA no interviene (el manejador fiscal se prueba en fiscal/servicio).
//
// Contrato fijado (stub en contabilidad/dominio/clientes.go):
//
//	PedidoCobroCC{Medio, CuentaCobroID, MarcaTarjeta, Cuotas, Lote, Cupon}  (Medio vacío = EFECTIVO)
//	Pago digital: aprobado_manual = 1, sin vuelto, sin recargo; auditoría COBRO_DIGITAL_MANUAL sin PIN.
//	Evento "CobroCCFacturacionPedida" {pago_id}: solo si es digital y lo facturable > 0.
//	imputacion_cc (migración 0020): una fila por (abono, cargo); facturable = abono digital sobre CARGO con facturado = 0.
package servicio_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
)

const (
	cuitContA = "20123456786"
	cuitContB = "27123456780"
)

type ccDigital struct {
	*entornoCaja
	cliente int64
	cuenta  int64 // cuenta Manual del CUIT B (admite transferencia, QR y tarjeta)
	cargos  []int64
}

// nuevoCCDigital arma un cliente con los cargos dados (en orden de fecha) y una cuenta Manual del CUIT B.
func nuevoCCDigital(t *testing.T, cargos ...int64) *ccDigital {
	t.Helper()
	base := armarClientes(t, duenoConPIN, true)
	e := &ccDigital{entornoCaja: nuevaCajaDe(t, base)}
	// T-PC3-12: el cobro digital exige el cableado del receptor; por defecto, un tope alto ($10.000.000) que no estorba.
	cablearReceptorCC(e.svc, 1_000_000_000)
	e.abrir(2_000_000)
	cli, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Juan Pérez", LimiteCentavos: 10_000_000})
	if err != nil {
		t.Fatal(err)
	}
	e.cliente = cli.ID
	f := db.Fecha(apertura)
	e.exec(`INSERT INTO cuit_monotributo (cuit, razon_social, activo, created_at, updated_at) VALUES (?, 'Almacén B', 1, ?, ?)`, cuitContB, f, f)
	e.cuenta = e.exec(`INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_transferencia, admite_qr, admite_tarjeta, created_at, updated_at)
		VALUES (?, 'MANUAL', 'Caja B', 1, 1, 1, ?, ?)`, cuitContB, f, f)
	for i, monto := range cargos {
		e.cargos = append(e.cargos, e.cargo(monto, false, time.Duration(i+1)*time.Minute))
	}
	return e
}

// cargo inserta un CARGO del cliente (como lo deja un fiado) con la fecha del turno + d.
func (e *ccDigital) cargo(monto int64, facturado bool, d time.Duration) int64 {
	e.t.Helper()
	f := db.Fecha(apertura.Add(d))
	fact := 0
	if facturado {
		fact = 1
	}
	var turno int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT id FROM caja_turno WHERE estado = 'ABIERTO'`).Scan(&turno); err != nil {
		e.t.Fatal(err)
	}
	return e.exec(`INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		VALUES (?, ?, ?, 'CARGO', ?, ?, ?, ?)`, e.cliente, turno, e.dueno, monto, fact, f, f)
}

func (e *ccDigital) qr(monto int64) dominio.PedidoCobroCC {
	return dominio.PedidoCobroCC{MontoCentavos: dineroDe(monto), Medio: "QR", CuentaCobroID: ptr(e.cuenta)}
}

type imput struct {
	Abono, Cargo, Monto int64
	Facturable          bool
}

func (e *ccDigital) imputaciones() []imput {
	e.t.Helper()
	filas, err := e.base.Lector().QueryContext(e.t.Context(),
		`SELECT abono_movimiento_id, cargo_movimiento_id, monto_centavos, facturable FROM imputacion_cc ORDER BY id`)
	if err != nil {
		e.t.Fatalf("leer imputacion_cc: %v", err)
	}
	defer filas.Close()
	var out []imput
	for filas.Next() {
		var i imput
		if err := filas.Scan(&i.Abono, &i.Cargo, &i.Monto, &i.Facturable); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, i)
	}
	return out
}

func (e *ccDigital) facturado(mov int64) bool {
	e.t.Helper()
	return e.contar(`SELECT count(*) FROM movimiento_cc WHERE id = ? AND facturado = 1`, mov) == 1
}

func (e *ccDigital) eventos() []int64 {
	e.t.Helper()
	filas, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT payload_json FROM outbox WHERE evento = 'CobroCCFacturacionPedida' ORDER BY id`)
	if err != nil {
		e.t.Fatal(err)
	}
	defer filas.Close()
	var ids []int64
	for filas.Next() {
		var s string
		var p struct {
			PagoID int64 `json:"pago_id"`
		}
		if err := filas.Scan(&s); err != nil {
			e.t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(s), &p); err != nil {
			e.t.Fatal(err)
		}
		ids = append(ids, p.PagoID)
	}
	return ids
}

func exigirImputaciones(t *testing.T, got, quiero []imput) {
	t.Helper()
	if len(got) != len(quiero) {
		t.Fatalf("imputaciones = %+v\nquiero         %+v", got, quiero)
	}
	for i := range quiero {
		if got[i] != quiero[i] {
			t.Fatalf("imputaciones = %+v\nquiero         %+v", got, quiero)
		}
	}
}

// CP-47: cargos $3.000 + $5.000 sin facturar, Alt+W con QR Manual $5.000: pago aprobado_manual sin vuelto, imputaciones
// facturables 300.000 y 200.000, 1er cargo facturado y 2º no, un evento con el pago, auditoría COBRO_DIGITAL_MANUAL.
func TestCobroCC_CP47(t *testing.T) {
	e := nuevoCCDigital(t, 300_000, 500_000)
	res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qr(500_000))
	if err != nil {
		t.Fatalf("CobrarCuentaCorriente QR Manual: %v", err)
	}
	p := res.Pago
	if p.Medio != "QR" || p.MontoCentavos != 500_000 || p.VueltoCentavos != 0 || !p.AprobadoManual || p.CuentaCobroID == nil ||
		*p.CuentaCobroID != e.cuenta || p.MovimientoCCID == nil || p.VentaID != nil || p.Estado != "APROBADO" {
		t.Errorf("pago = %+v; quiero QR 500000 manual, de la cuenta B, sin vuelto ni venta", p)
	}
	if res.Movimiento.MontoCentavos != -500_000 || res.SaldoActualCentavos != 300_000 {
		t.Errorf("movimiento %+v saldo %d; quiero −500000 y saldo 300000", res.Movimiento, res.SaldoActualCentavos)
	}
	exigirImputaciones(t, e.imputaciones(), []imput{
		{res.Movimiento.ID, e.cargos[0], 300_000, true},
		{res.Movimiento.ID, e.cargos[1], 200_000, true},
	})
	if !e.facturado(e.cargos[0]) || e.facturado(e.cargos[1]) {
		t.Errorf("facturado = (%v, %v); quiero (true, false)", e.facturado(e.cargos[0]), e.facturado(e.cargos[1]))
	}
	if ev := e.eventos(); len(ev) != 1 || ev[0] != p.ID {
		t.Errorf("CobroCCFacturacionPedida = %v; quiero [%d]", ev, p.ID)
	}
	if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_DIGITAL_MANUAL'`); n != 1 {
		t.Errorf("COBRO_DIGITAL_MANUAL = %d; quiero 1", n)
	}
}

// RN-01: Alt+W en efectivo imputa (RF-86) pero no factura: sin evento y sin auditoría de cobro digital.
func TestCobroCC_Efectivo_NoFactura(t *testing.T) {
	e := nuevoCCDigital(t, 300_000, 500_000)
	res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, dominio.PedidoCobroCC{MontoCentavos: 500_000})
	if err != nil {
		t.Fatalf("CobrarCuentaCorriente efectivo: %v", err)
	}
	exigirImputaciones(t, e.imputaciones(), []imput{
		{res.Movimiento.ID, e.cargos[0], 300_000, false},
		{res.Movimiento.ID, e.cargos[1], 200_000, false},
	})
	if len(e.eventos()) != 0 || e.facturado(e.cargos[0]) {
		t.Errorf("eventos = %v, cargo 1 facturado = %v; quiero ninguno", e.eventos(), e.facturado(e.cargos[0]))
	}
	if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_DIGITAL_MANUAL'`); n != 0 {
		t.Errorf("COBRO_DIGITAL_MANUAL = %d; quiero 0", n)
	}
}

// RF-77 / dec. 1: la tarjeta Manual exige marca, cuotas, lote y cupón; sin recargo (el monto es 500.000 aun en 3 cuotas);
// el mismo (cuenta, lote, cupón) se rechaza y no deja nada escrito.
func TestCobroCC_TarjetaManual(t *testing.T) {
	e := nuevoCCDigital(t, 800_000)
	incompleto := dominio.PedidoCobroCC{MontoCentavos: 500_000, Medio: "TARJETA", CuentaCobroID: ptr(e.cuenta), MarcaTarjeta: ptr("VISA")}
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, incompleto); err == nil {
		t.Fatal("tarjeta sin cuotas, lote ni cupón: quiero error")
	}
	if n := e.contar(`SELECT count(*) FROM pago WHERE movimiento_cc_id IS NOT NULL`); n != 0 {
		t.Fatalf("pagos tras el rechazo = %d; quiero 0", n)
	}
	completo := incompleto
	completo.Cuotas, completo.Lote, completo.Cupon = ptr(3), ptr("0012"), ptr("000345")
	res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, completo)
	if err != nil {
		t.Fatalf("tarjeta completa: %v", err)
	}
	if res.Pago.Medio != "TARJETA" || res.Pago.MontoCentavos != 500_000 || !res.Pago.AprobadoManual ||
		res.Pago.Cuotas == nil || *res.Pago.Cuotas != 3 || res.Pago.Lote == nil || *res.Pago.Lote != "0012" {
		t.Errorf("pago = %+v; quiero TARJETA 500000 sin recargo, 3 cuotas, lote 0012", res.Pago)
	}
	antesMov := e.contar(`SELECT count(*) FROM movimiento_cc`)
	antesImp := len(e.imputaciones())
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, completo); err == nil {
		t.Fatal("mismo lote y cupón en la misma cuenta: quiero error (UNIQUE de pago)")
	}
	if n := e.contar(`SELECT count(*) FROM movimiento_cc`); n != antesMov || len(e.imputaciones()) != antesImp || len(e.eventos()) != 1 {
		t.Errorf("el rechazo dejó rastros: movimientos %d→%d, imputaciones %d→%d, eventos %d",
			antesMov, n, antesImp, len(e.imputaciones()), len(e.eventos()))
	}
}

// Cuenta obligatoria y válida para el medio: sin cuenta, o cuenta que no admite el medio, rechaza sin escribir nada.
func TestCobroCC_CuentaInvalida(t *testing.T) {
	e := nuevoCCDigital(t, 800_000)
	f := db.Fecha(apertura)
	soloTransf := e.exec(`INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_transferencia, created_at, updated_at)
		VALUES (?, 'MANUAL', 'Solo transferencia', 1, ?, ?)`, cuitContB, f, f)
	casos := map[string]dominio.PedidoCobroCC{
		"QR sin cuenta":                    {MontoCentavos: 500_000, Medio: "QR"},
		"QR en cuenta que no lo admite":    {MontoCentavos: 500_000, Medio: "QR", CuentaCobroID: ptr(soloTransf)},
		"cuenta inexistente":               {MontoCentavos: 500_000, Medio: "QR", CuentaCobroID: ptr(int64(9999))},
		"medio desconocido":                {MontoCentavos: 500_000, Medio: "CHEQUE", CuentaCobroID: ptr(e.cuenta)},
		"efectivo con cuenta (no aplica)":  {MontoCentavos: 500_000, Medio: "EFECTIVO", CuentaCobroID: ptr(e.cuenta)},
		"abono mayor que la deuda en QR":   {MontoCentavos: 800_001, Medio: "QR", CuentaCobroID: ptr(e.cuenta)},
		"transferencia mayor que la deuda": {MontoCentavos: 900_000, Medio: "TRANSFERENCIA", CuentaCobroID: ptr(e.cuenta)},
	}
	for nombre, p := range casos {
		t.Run(nombre, func(t *testing.T) {
			if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, p); err == nil {
				t.Fatal("quiero error")
			}
			if n := e.contar(`SELECT count(*) FROM pago WHERE movimiento_cc_id IS NOT NULL`); n != 0 {
				t.Errorf("pagos = %d; quiero 0", n)
			}
		})
	}
	var de *dominio.Error
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, dominio.PedidoCobroCC{MontoCentavos: 900_000, Medio: "QR", CuentaCobroID: ptr(e.cuenta)}); !errors.As(err, &de) || !errors.Is(err, dominio.ErrAbonoSuperaDeuda) {
		t.Errorf("QR mayor que la deuda = %v; quiero ErrAbonoSuperaDeuda", err)
	}
}

// Legado sin factura retroactiva: un abono anterior a 0020 (sin imputaciones; $1.000 en efectivo sobre el cargo de $3.000)
// se imputa antes del abono nuevo, con facturable = 0. Después, QR $5.000: $2.000 al 1er cargo (queda sin facturar: sus cobros
// facturados suman $2.000 de $3.000) y $3.000 al 2º; se factura $5.000 y ningún cargo pasa a facturado.
func TestCobroCC_AbonosViejosRegularizados(t *testing.T) {
	e := nuevoCCDigital(t, 300_000, 500_000)
	turno := e.contar(`SELECT id FROM caja_turno WHERE estado = 'ABIERTO'`)
	viejo := e.exec(`INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		VALUES (?, ?, ?, 'PAGO', -100000, 0, ?, ?)`, e.cliente, turno, e.dueno, db.Fecha(apertura.Add(10*time.Minute)), db.Fecha(apertura.Add(10*time.Minute)))
	e.reloj.Avanzar(20 * time.Minute)
	res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qr(500_000))
	if err != nil {
		t.Fatalf("CobrarCuentaCorriente: %v", err)
	}
	exigirImputaciones(t, e.imputaciones(), []imput{
		{viejo, e.cargos[0], 100_000, false},
		{res.Movimiento.ID, e.cargos[0], 200_000, true},
		{res.Movimiento.ID, e.cargos[1], 300_000, true},
	})
	if e.facturado(e.cargos[0]) || e.facturado(e.cargos[1]) {
		t.Errorf("cargos facturados = (%v, %v); quiero ninguno", e.facturado(e.cargos[0]), e.facturado(e.cargos[1]))
	}
	if ev := e.eventos(); len(ev) != 1 || ev[0] != res.Pago.ID {
		t.Errorf("eventos = %v; quiero [%d]", ev, res.Pago.ID)
	}
}

// Dec. 4: un cargo que nació facturado (fiado con C) no se factura de nuevo: imputación facturable = 0 y sin evento.
func TestCobroCC_CargoConCNoSeRefactura(t *testing.T) {
	e := nuevoCCDigital(t)
	ya := e.cargo(800_000, true, time.Minute)
	res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qr(500_000))
	if err != nil {
		t.Fatalf("CobrarCuentaCorriente: %v", err)
	}
	exigirImputaciones(t, e.imputaciones(), []imput{{res.Movimiento.ID, ya, 500_000, false}})
	if len(e.eventos()) != 0 {
		t.Errorf("eventos = %v; quiero 0 (nada facturable)", e.eventos())
	}
}

// RN-01 / decisión del Dueño delegado: lo imputado a SALDO_INICIAL no se factura (solo cargos).
func TestCobroCC_SaldoInicialNoSeFactura(t *testing.T) {
	base := armarClientes(t, duenoConPIN, true)
	e := &ccDigital{entornoCaja: nuevaCajaDe(t, base)}
	cablearReceptorCC(e.svc, 1_000_000_000)
	e.abrir(2_000_000)
	cli, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Ana Gómez", LimiteCentavos: 10_000_000, SaldoInicialCentavos: 200_000})
	if err != nil {
		t.Fatal(err)
	}
	e.cliente = cli.ID
	f := db.Fecha(apertura)
	e.exec(`INSERT INTO cuit_monotributo (cuit, razon_social, activo, created_at, updated_at) VALUES (?, 'Almacén B', 1, ?, ?)`, cuitContB, f, f)
	e.cuenta = e.exec(`INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_qr, created_at, updated_at) VALUES (?, 'MANUAL', 'Caja B', 1, ?, ?)`, cuitContB, f, f)
	cargo := e.cargo(300_000, false, time.Minute)
	res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.qr(300_000))
	if err != nil {
		t.Fatalf("CobrarCuentaCorriente: %v", err)
	}
	im := e.imputaciones()
	if len(im) != 2 || im[0].Monto != 200_000 || im[0].Facturable || im[1].Cargo != cargo || im[1].Monto != 100_000 || !im[1].Facturable {
		t.Fatalf("imputaciones = %+v; quiero 200000 al saldo inicial (no facturable) y 100000 al cargo (facturable)", im)
	}
	if ev := e.eventos(); len(ev) != 1 || ev[0] != res.Pago.ID {
		t.Errorf("eventos = %v; quiero [%d]", ev, res.Pago.ID)
	}
}
