// RF-86, RF-71, RF-21, RN-01, CP-62, @PC-4 HU-07 (T-PC4-07): antigüedad del fiado y saldo vencido en el servicio
// de clientes, con SQLite temporal y reloj falso (apertura = 2026-12-01 21:30 en Buenos Aires).
//
// Contrato que asumen estas pruebas (02-plan.md):
//
//	dominio.Cliente { PlazoDias *int; PlazoEfectivoDias int; Antiguedad dominio.Antiguedad }
//	dominio.DatosCliente { PlazoDias *int; CambiarPlazo bool }
//	func (s *Servicio) ConPlazoFiado(f func() int)  // nil = 30
//	func (s *Servicio) ListarDeudores(ctx, minDias int, orden string) ([]dominio.Deudor, error) // "" o "saldo" | "antiguedad"
//	dominio.Antiguedad { Tramo0a30Centavos, Tramo31a60Centavos, TramoMas60Centavos, VencidoCentavos; DiasDeudaMasVieja int }
package servicio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
)

const diaH = 24 * time.Hour

// movAntes inserta un movimiento del cliente con fecha apertura − dias (mismo horario BA que la apertura).
func (e *ccDigital) movAntes(cliente int64, tipo string, monto int64, dias int, venta *int64) int64 {
	e.t.Helper()
	var turno int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT id FROM caja_turno WHERE estado = 'ABIERTO'`).Scan(&turno); err != nil {
		e.t.Fatal(err)
	}
	f := db.Fecha(apertura.Add(-time.Duration(dias) * diaH))
	return e.exec(`INSERT INTO movimiento_cc (cliente_id, venta_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?)`, cliente, venta, turno, e.dueno, tipo, monto, f, f)
}

// juanCP62 arma el caso de CP-62: cargos 10.000 (70 d), 5.000 (40 d), 3.000 (5 d) y pago 12.000 (ayer).
func juanCP62(t *testing.T) *ccDigital {
	t.Helper()
	e := nuevoCCDigital(t)
	e.movAntes(e.cliente, "CARGO", 1_000_000, 70, nil)
	e.movAntes(e.cliente, "CARGO", 500_000, 40, nil)
	e.movAntes(e.cliente, "CARGO", 300_000, 5, nil)
	e.movAntes(e.cliente, "PAGO", -1_200_000, 1, nil)
	return e
}

func exigirTramos(t *testing.T, a dominio.Antiguedad, t30, t60, tMas, vencido int64, dias int) {
	t.Helper()
	g := [4]int64{int64(a.Tramo0a30Centavos), int64(a.Tramo31a60Centavos), int64(a.TramoMas60Centavos), int64(a.VencidoCentavos)}
	if g != [4]int64{t30, t60, tMas, vencido} || a.DiasDeudaMasVieja != dias {
		t.Errorf("antigüedad = %v días %d; quiero [%d %d %d %d] días %d", g, a.DiasDeudaMasVieja, t30, t60, tMas, vencido, dias)
	}
}

// 7.2, hueco 3: un llamador viejo de ActualizarCliente (DatosCliente sin plazo) no pierde el plazo propio.
func TestServicio_ActualizarSinPlazoNoLoToca(t *testing.T) {
	e := armarClientes(t, duenoConPIN, true)
	cli, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Juan Pérez", PlazoDias: ptr(45), CambiarPlazo: true})
	if err != nil {
		t.Fatal(err)
	}
	if cli.PlazoDias == nil || *cli.PlazoDias != 45 || cli.PlazoEfectivoDias != 45 {
		t.Fatalf("alta = plazo %v efectivo %d; quiero 45 y 45", cli.PlazoDias, cli.PlazoEfectivoDias)
	}
	sin, err := e.svc.ActualizarCliente(conCaja(t), cli.ID, dominio.DatosCliente{Nombre: "Juan A. Pérez"})
	if err != nil {
		t.Fatal(err)
	}
	if sin.PlazoDias == nil || *sin.PlazoDias != 45 {
		t.Errorf("tras actualizar sin CambiarPlazo, plazo = %v; quiero 45", sin.PlazoDias)
	}
	vuelve, err := e.svc.ActualizarCliente(conCaja(t), cli.ID, dominio.DatosCliente{Nombre: "Juan A. Pérez", CambiarPlazo: true})
	if err != nil {
		t.Fatal(err)
	}
	if vuelve.PlazoDias != nil || vuelve.PlazoEfectivoDias != 30 {
		t.Errorf("con CambiarPlazo y nil: plazo = %v efectivo %d; quiero nil y 30 (general)", vuelve.PlazoDias, vuelve.PlazoEfectivoDias)
	}
	_, err = e.svc.ActualizarCliente(conCaja(t), cli.ID, dominio.DatosCliente{Nombre: "Juan", PlazoDias: ptr(366), CambiarPlazo: true})
	var de *dominio.Error
	if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
		t.Errorf("plazo 366 = %v; quiero datos_invalidos", err)
	}
}

// RF-21, RF-86: con movimientos reales (cargos, pago, ajuste, SALDO_INICIAL positivo y otro cliente con
// SALDO_INICIAL a favor), Σ tramos = saldo_centavos del SQL.
func TestServicio_TramosSumanSaldoSQL(t *testing.T) {
	e := nuevoCCDigital(t)
	e.movAntes(e.cliente, "SALDO_INICIAL", 700_000, 90, nil)
	e.movAntes(e.cliente, "CARGO", 1_000_000, 45, nil)
	e.movAntes(e.cliente, "CARGO", 250_050, 12, nil)
	e.movAntes(e.cliente, "PAGO", -900_000, 20, nil)
	e.movAntes(e.cliente, "AJUSTE", -50_025, 3, nil)
	e.movAntes(e.cliente, "AJUSTE", 12_345, 1, nil)
	ana, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Ana a Favor"})
	if err != nil {
		t.Fatal(err)
	}
	e.movAntes(ana.ID, "SALDO_INICIAL", -400_000, 60, nil)
	e.movAntes(ana.ID, "CARGO", 100_000, 10, nil)

	juan, err := e.svc.ObtenerCliente(conCaja(t), e.cliente)
	if err != nil {
		t.Fatal(err)
	}
	var saldoSQL int64
	if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT SUM(monto_centavos) FROM movimiento_cc WHERE cliente_id = ?`, e.cliente).Scan(&saldoSQL); err != nil {
		t.Fatal(err)
	}
	a := juan.Antiguedad
	suma := int64(a.Tramo0a30Centavos + a.Tramo31a60Centavos + a.TramoMas60Centavos)
	if saldoSQL != 1_012_370 || int64(juan.SaldoCentavos) != saldoSQL || suma != saldoSQL {
		t.Errorf("saldo SQL %d, cliente %d, Σ tramos %d; quiero 1012370 los tres", saldoSQL, juan.SaldoCentavos, suma)
	}
	if a.VencidoCentavos <= 0 || a.VencidoCentavos > juan.SaldoCentavos {
		t.Errorf("vencido = %d; quiero entre 1 y el saldo", a.VencidoCentavos)
	}
	favor, err := e.svc.ObtenerCliente(conCaja(t), ana.ID)
	if err != nil {
		t.Fatal(err)
	}
	exigirTramos(t, favor.Antiguedad, 0, 0, 0, 0, 0)
	if favor.SaldoCentavos != -300_000 {
		t.Errorf("saldo a favor = %d; quiero -300000", favor.SaldoCentavos)
	}
}

// RF-86, RN-01: venta fiada vieja (70 d, 10.000) + venta fiada nueva (5 d, 5.000); devolución real de 3.000 de la
// nueva por RegistrarDevolucionEnTx: baja la nueva (2.000) y el viejo sigue vencido entero.
func TestServicio_DevolucionFiadoTramosExactos(t *testing.T) {
	e := nuevoCCDigital(t)
	e.cargoDeVenta(1_000_000, false, -70*diaH)
	nueva, _ := e.cargoDeVenta(500_000, false, -5*diaH)
	e.devolverFiado(nueva, 300_000)
	cli, err := e.svc.ObtenerCliente(conCaja(t), e.cliente)
	if err != nil {
		t.Fatal(err)
	}
	exigirTramos(t, cli.Antiguedad, 200_000, 0, 1_000_000, 1_000_000, 70)
	if cli.SaldoCentavos != 1_200_000 {
		t.Errorf("saldo = %d; quiero 1200000", cli.SaldoCentavos)
	}
}

// @PC-4 HU-07 «Lista de deudores con saldo vencido»: con orden=antiguedad Juan (CP-62, 40 d, saldo 6.000) va antes
// que Ana (deuda nueva de 20.000); sin orden, por saldo como hoy (Ana primero).
func TestServicio_DeudoresOrden(t *testing.T) {
	e := juanCP62(t)
	ana, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Ana Nueva"})
	if err != nil {
		t.Fatal(err)
	}
	e.movAntes(ana.ID, "CARGO", 2_000_000, 2, nil)

	porAntig, err := e.svc.ListarDeudores(conCaja(t), 0, "antiguedad")
	if err != nil {
		t.Fatal(err)
	}
	if len(porAntig) != 2 || porAntig[0].Cliente.ID != e.cliente || porAntig[1].Cliente.ID != ana.ID {
		t.Fatalf("orden=antiguedad = %+v; quiero [Juan, Ana]", porAntig)
	}
	exigirTramos(t, porAntig[0].Cliente.Antiguedad, 300_000, 300_000, 0, 300_000, 40)
	exigirTramos(t, porAntig[1].Cliente.Antiguedad, 2_000_000, 0, 0, 0, 2)
	for _, orden := range []string{"", "saldo"} {
		porSaldo, err := e.svc.ListarDeudores(conCaja(t), 0, orden)
		if err != nil {
			t.Fatal(err)
		}
		if len(porSaldo) != 2 || porSaldo[0].Cliente.ID != ana.ID || porSaldo[1].Cliente.ID != e.cliente {
			t.Errorf("orden=%q = %+v; quiero [Ana, Juan]", orden, porSaldo)
		}
	}
	if _, err := e.svc.ListarDeudores(conCaja(t), 0, "alfabetico"); err == nil {
		t.Error("orden inválido aceptado")
	}
	if _, err := e.svc.ListarDeudores(conCaja(t), -1, "saldo"); err == nil {
		t.Error("min_dias negativo aceptado")
	}
}

// Desempate de orden=antiguedad: mismos días, mayor saldo primero y luego id.
func TestServicio_DeudoresOrdenDesempate(t *testing.T) {
	e := nuevoCCDigital(t)
	b, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Bruno"})
	if err != nil {
		t.Fatal(err)
	}
	c, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Carla"})
	if err != nil {
		t.Fatal(err)
	}
	e.movAntes(e.cliente, "CARGO", 100_000, 10, nil)
	e.movAntes(b.ID, "CARGO", 300_000, 10, nil)
	e.movAntes(c.ID, "CARGO", 300_000, 10, nil)
	lista, err := e.svc.ListarDeudores(conCaja(t), 0, "antiguedad")
	if err != nil {
		t.Fatal(err)
	}
	if len(lista) != 3 || lista[0].Cliente.ID != b.ID || lista[1].Cliente.ID != c.ID || lista[2].Cliente.ID != e.cliente {
		t.Errorf("desempate = %+v; quiero [Bruno, Carla, Juan]", lista)
	}
}

// RF-71, RF-86: min_dias usa la deuda más vieja (40 d) aunque el último movimiento sea de ayer; nada se recorta
// antes de calcular y dias_deuda sigue siendo el del último movimiento.
func TestServicio_MinDiasSobreDeudaMasVieja(t *testing.T) {
	e := juanCP62(t)
	for _, c := range []struct {
		min  int
		want int
	}{{0, 1}, {30, 1}, {40, 1}, {41, 0}} {
		lista, err := e.svc.ListarDeudores(conCaja(t), c.min, "antiguedad")
		if err != nil {
			t.Fatal(err)
		}
		if len(lista) != c.want {
			t.Fatalf("min_dias %d: %d deudores; quiero %d", c.min, len(lista), c.want)
		}
		if c.want == 1 && lista[0].DiasDeuda != 1 {
			t.Errorf("DiasDeuda = %d; quiero 1 (último movimiento)", lista[0].DiasDeuda)
		}
	}
}

// 10.5: ConPlazoFiado se lee en cada llamada (cambio en caliente) y el plazo propio gana.
func TestServicio_PlazoGeneralEnCaliente(t *testing.T) {
	e := juanCP62(t)
	obtener := func() dominio.Cliente {
		t.Helper()
		c, err := e.svc.ObtenerCliente(conCaja(t), e.cliente)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	// Sin ConPlazoFiado: 30 (valor por defecto de 10.5).
	c := obtener()
	exigirTramos(t, c.Antiguedad, 300_000, 300_000, 0, 300_000, 40)
	if c.PlazoEfectivoDias != 30 || c.PlazoDias != nil {
		t.Errorf("plazo efectivo = %d, propio %v; quiero 30 y nil", c.PlazoEfectivoDias, c.PlazoDias)
	}
	general := 60
	e.svc.ConPlazoFiado(func() int { return general })
	c = obtener()
	exigirTramos(t, c.Antiguedad, 300_000, 300_000, 0, 0, 40)
	if c.PlazoEfectivoDias != 60 {
		t.Errorf("plazo efectivo = %d; quiero 60", c.PlazoEfectivoDias)
	}
	general = 10
	c = obtener()
	exigirTramos(t, c.Antiguedad, 300_000, 300_000, 0, 300_000, 40)
	// El plazo propio (45) gana sobre el general (10): 40 días no vence.
	c, err := e.svc.ActualizarCliente(conCaja(t), e.cliente, dominio.DatosCliente{Nombre: "Juan Pérez", PlazoDias: ptr(45), CambiarPlazo: true})
	if err != nil {
		t.Fatal(err)
	}
	exigirTramos(t, c.Antiguedad, 300_000, 300_000, 0, 0, 40)
	if c.PlazoEfectivoDias != 45 {
		t.Errorf("plazo efectivo = %d; quiero 45", c.PlazoEfectivoDias)
	}
	// ListarClientes, MovimientosCliente y ListarDeudores traen lo mismo.
	lista, err := e.svc.ListarClientes(conCaja(t), false, "Juan")
	if err != nil || len(lista) != 1 {
		t.Fatalf("ListarClientes = %v, %v", lista, err)
	}
	exigirTramos(t, lista[0].Antiguedad, 300_000, 300_000, 0, 0, 40)
	conMov, _, err := e.svc.MovimientosCliente(conCaja(t), e.cliente)
	if err != nil {
		t.Fatal(err)
	}
	exigirTramos(t, conMov.Antiguedad, 300_000, 300_000, 0, 0, 40)
}

// El cliente que devuelve CobrarCuentaCorriente trae la antigüedad de después del pago (leída en la tx):
// pagar 2.000 más baja la deuda de 40 d a 1.000.
func TestServicio_CobroCCAntiguedadEnTx(t *testing.T) {
	e := juanCP62(t)
	res, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, dominio.PedidoCobroCC{
		MontoCentavos: 200_000, EfectivoRecibidoCentavos: centPtr(200_000),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Cliente.SaldoCentavos != 400_000 {
		t.Fatalf("saldo tras el cobro = %d; quiero 400000", res.Cliente.SaldoCentavos)
	}
	exigirTramos(t, res.Cliente.Antiguedad, 300_000, 100_000, 0, 100_000, 40)
}
