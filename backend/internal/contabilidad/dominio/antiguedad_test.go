// RF-86, RF-21, RN-01, CP-62, @PC-4 HU-07: antigüedad del fiado y saldo vencido (T-PC4-07).
//
// Contrato que asumen estas pruebas (plan 02-plan.md):
//
//	type Antiguedad struct {
//		Tramo0a30Centavos, Tramo31a60Centavos, TramoMas60Centavos, VencidoCentavos dinero.Centavos
//		DiasDeudaMasVieja  int
//		DeudaMasViejaDesde *time.Time // nil sin deuda
//	}
//	func CalcularAntiguedad(movs []MovimientoCC, plazoDias int, ahora time.Time) Antiguedad
package dominio_test

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
)

// ahoraAnt: 2026-12-15 12:00 en Buenos Aires.
var ahoraAnt = time.Date(2026, 12, 15, 15, 0, 0, 0, time.UTC)

func haceDias(d int) time.Time { return ahoraAnt.AddDate(0, 0, -d) }

func mov(id int64, tipo dominio.TipoMovimientoCC, monto int64, fecha time.Time) dominio.MovimientoCC {
	return dominio.MovimientoCC{ID: id, ClienteID: 1, Tipo: tipo, MontoCentavos: dinero.Centavos(monto), FechaHora: fecha}
}

func movVenta(id int64, tipo dominio.TipoMovimientoCC, monto int64, fecha time.Time, venta int64) dominio.MovimientoCC {
	m := mov(id, tipo, monto, fecha)
	m.VentaID = &venta
	return m
}

type tramos struct{ t30, t60, tMas, vencido int64 }

func (a tramos) quiero(t *testing.T, got dominio.Antiguedad) {
	t.Helper()
	g := tramos{int64(got.Tramo0a30Centavos), int64(got.Tramo31a60Centavos), int64(got.TramoMas60Centavos), int64(got.VencidoCentavos)}
	if g != a {
		t.Errorf("tramos = %+v; quiero %+v", g, a)
	}
}

// RF-86, CP-62, @PC-4 HU-07: plazo 30; cargos 10.000 (70 d), 5.000 (40 d), 3.000 (5 d) y pago 12.000
// dejan 3.000 (31-60) + 3.000 (0-30) + 0 (+60); vencido 3.000 y la deuda más vieja tiene 40 días.
func TestCalcularAntiguedad_CP62(t *testing.T) {
	movs := []dominio.MovimientoCC{
		mov(1, dominio.MovCargo, 1_000_000, haceDias(70)),
		mov(2, dominio.MovCargo, 500_000, haceDias(40)),
		mov(3, dominio.MovCargo, 300_000, haceDias(5)),
		mov(4, dominio.MovPago, -1_200_000, haceDias(1)),
	}
	got := dominio.CalcularAntiguedad(movs, 30, ahoraAnt)
	tramos{t30: 300_000, t60: 300_000, tMas: 0, vencido: 300_000}.quiero(t, got)
	if got.DiasDeudaMasVieja != 40 {
		t.Errorf("DiasDeudaMasVieja = %d; quiero 40", got.DiasDeudaMasVieja)
	}
	if got.DeudaMasViejaDesde == nil || !got.DeudaMasViejaDesde.Equal(haceDias(40)) {
		t.Errorf("DeudaMasViejaDesde = %v; quiero %v", got.DeudaMasViejaDesde, haceDias(40))
	}
	// T-NUE-88: lo que queda del cargo de hace 40 días venció 31 días después de hacerse.
	if want := "2026-12-06"; got.VencidoDesde != want {
		t.Errorf("VencidoDesde = %q; quiero %q", got.VencidoDesde, want)
	}
	if al := dominio.CalcularAntiguedad(movs, 60, ahoraAnt); al.VencidoDesde != "" {
		t.Errorf("VencidoDesde sin vencido = %q", al.VencidoDesde)
	}
}

// CP-62: 30 días exactos no vence y 31 sí; cambio de tramo en 30/31 y 60/61; plazo propio 60 → vencido 0.
func TestCalcularAntiguedad_BordePlazo(t *testing.T) {
	casos := []struct {
		nombre string
		dias   int
		plazo  int
		want   tramos
	}{
		{"30 días: tramo 0-30 y no vence", 30, 30, tramos{t30: 100_000}},
		{"31 días: tramo 31-60 y vence", 31, 30, tramos{t60: 100_000, vencido: 100_000}},
		{"60 días: sigue en 31-60", 60, 30, tramos{t60: 100_000, vencido: 100_000}},
		{"61 días: tramo +60", 61, 30, tramos{tMas: 100_000, vencido: 100_000}},
		{"hoy: 0 días", 0, 30, tramos{t30: 100_000}},
		{"plazo propio 60 con 60 días: no vence", 60, 60, tramos{t60: 100_000}},
		{"plazo propio 60 con 61 días: vence", 61, 60, tramos{tMas: 100_000, vencido: 100_000}},
		{"plazo 1 con 1 día: no vence", 1, 1, tramos{t30: 100_000}},
		{"plazo 1 con 2 días: vence", 2, 1, tramos{t30: 100_000, vencido: 100_000}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := dominio.CalcularAntiguedad([]dominio.MovimientoCC{mov(1, dominio.MovCargo, 100_000, haceDias(c.dias))}, c.plazo, ahoraAnt)
			c.want.quiero(t, got)
			if got.DiasDeudaMasVieja != c.dias {
				t.Errorf("DiasDeudaMasVieja = %d; quiero %d", got.DiasDeudaMasVieja, c.dias)
			}
		})
	}
	// CP-62 con plazo propio 60: los remanentes (40 y 5 días) no están vencidos.
	movs := []dominio.MovimientoCC{
		mov(1, dominio.MovCargo, 1_000_000, haceDias(70)),
		mov(2, dominio.MovCargo, 500_000, haceDias(40)),
		mov(3, dominio.MovCargo, 300_000, haceDias(5)),
		mov(4, dominio.MovPago, -1_200_000, haceDias(1)),
	}
	tramos{t30: 300_000, t60: 300_000}.quiero(t, dominio.CalcularAntiguedad(movs, 60, ahoraAnt))
}

// RF-86, RNF-15: los días son de calendario de Buenos Aires, no de 24 h ni de UTC.
func TestCalcularAntiguedad_DiaCalendarioBA(t *testing.T) {
	casos := []struct {
		nombre string
		cargo  time.Time
		ahora  time.Time
		dias   int
	}{
		{"23:30 BA y hoy 00:10 BA: 1 día (mismo día UTC)", time.Date(2026, 12, 14, 2, 30, 0, 0, time.UTC), time.Date(2026, 12, 14, 3, 10, 0, 0, time.UTC), 1},
		{"21:30 BA y 23:59 BA del mismo día: 0 días", time.Date(2026, 12, 14, 0, 30, 0, 0, time.UTC), time.Date(2026, 12, 14, 2, 59, 0, 0, time.UTC), 0},
		{"más de 24 h pero mismo día BA: 0 días", time.Date(2026, 12, 14, 3, 0, 0, 0, time.UTC), time.Date(2026, 12, 15, 2, 0, 0, 0, time.UTC), 0},
		{"fecha futura: 0 días", time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC), ahoraAnt, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := dominio.CalcularAntiguedad([]dominio.MovimientoCC{mov(1, dominio.MovCargo, 100_000, c.cargo)}, 30, c.ahora)
			if got.DiasDeudaMasVieja != c.dias {
				t.Errorf("DiasDeudaMasVieja = %d; quiero %d", got.DiasDeudaMasVieja, c.dias)
			}
			if got.Tramo0a30Centavos != 100_000 || got.VencidoCentavos != 0 {
				t.Errorf("antigüedad = %+v; quiero todo en 0-30 y sin vencido", got)
			}
		})
	}
}

// CP-62, RF-86: con saldo 0 o a favor no hay tramos, ni vencido, ni deuda más vieja.
func TestCalcularAntiguedad_SinDeuda(t *testing.T) {
	casos := map[string][]dominio.MovimientoCC{
		"sin movimientos": nil,
		"saldo 0": {
			mov(1, dominio.MovCargo, 500_000, haceDias(70)),
			mov(2, dominio.MovPago, -500_000, haceDias(2)),
		},
		"saldo a favor": {
			mov(1, dominio.MovCargo, 500_000, haceDias(70)),
			mov(2, dominio.MovPago, -700_000, haceDias(2)),
		},
	}
	for nombre, movs := range casos {
		t.Run(nombre, func(t *testing.T) {
			got := dominio.CalcularAntiguedad(movs, 30, ahoraAnt)
			tramos{}.quiero(t, got)
			if got.DiasDeudaMasVieja != 0 || got.DeudaMasViejaDesde != nil {
				t.Errorf("antigüedad = %+v; quiero días 0 y desde nil", got)
			}
		})
	}
}

// RN-01: se clasifica por signo del importe, no por tipo.
func TestCalcularAntiguedad_PorSigno(t *testing.T) {
	t.Run("SALDO_INICIAL de hace 90 días cae en +60", func(t *testing.T) {
		got := dominio.CalcularAntiguedad([]dominio.MovimientoCC{mov(1, dominio.MovSaldoInicial, 100_000, haceDias(90))}, 30, ahoraAnt)
		tramos{tMas: 100_000, vencido: 100_000}.quiero(t, got)
		if got.DiasDeudaMasVieja != 90 {
			t.Errorf("DiasDeudaMasVieja = %d; quiero 90", got.DiasDeudaMasVieja)
		}
	})
	t.Run("SALDO_INICIAL negativo (a favor) es crédito", func(t *testing.T) {
		movs := []dominio.MovimientoCC{
			mov(1, dominio.MovSaldoInicial, -100_000, haceDias(90)),
			mov(2, dominio.MovCargo, 300_000, haceDias(10)),
		}
		got := dominio.CalcularAntiguedad(movs, 30, ahoraAnt)
		tramos{t30: 200_000}.quiero(t, got)
		if got.DiasDeudaMasVieja != 10 {
			t.Errorf("DiasDeudaMasVieja = %d; quiero 10", got.DiasDeudaMasVieja)
		}
	})
	t.Run("SALDO_INICIAL negativo mayor al cargo: todo en 0", func(t *testing.T) {
		movs := []dominio.MovimientoCC{
			mov(1, dominio.MovSaldoInicial, -500_000, haceDias(90)),
			mov(2, dominio.MovCargo, 300_000, haceDias(10)),
		}
		tramos{}.quiero(t, dominio.CalcularAntiguedad(movs, 30, ahoraAnt))
	})
	t.Run("AJUSTE positivo es cargo con su propia fecha (límite conocido)", func(t *testing.T) {
		movs := []dominio.MovimientoCC{
			mov(1, dominio.MovCargo, 200_000, haceDias(50)),
			mov(2, dominio.MovPago, -200_000, haceDias(20)),
			mov(3, dominio.MovAjuste, 100_000, haceDias(5)),
		}
		got := dominio.CalcularAntiguedad(movs, 30, ahoraAnt)
		tramos{t30: 100_000}.quiero(t, got)
		if got.DiasDeudaMasVieja != 5 {
			t.Errorf("DiasDeudaMasVieja = %d; quiero 5", got.DiasDeudaMasVieja)
		}
	})
}

// RN-01, RF-86: el AJUSTE negativo con venta_id baja primero el cargo de esa venta; el excedente sigue FIFO.
func TestCalcularAntiguedad_AjusteDevolucion(t *testing.T) {
	viejo := movVenta(1, dominio.MovCargo, 100_000, haceDias(70), 10)
	nuevo := movVenta(2, dominio.MovCargo, 50_000, haceDias(5), 20)
	t.Run("baja su cargo nuevo y no el viejo", func(t *testing.T) {
		got := dominio.CalcularAntiguedad([]dominio.MovimientoCC{viejo, nuevo, movVenta(3, dominio.MovAjuste, -30_000, haceDias(2), 20)}, 30, ahoraAnt)
		tramos{t30: 20_000, tMas: 100_000, vencido: 100_000}.quiero(t, got)
		if got.DiasDeudaMasVieja != 70 {
			t.Errorf("DiasDeudaMasVieja = %d; quiero 70", got.DiasDeudaMasVieja)
		}
	})
	t.Run("excedente sigue FIFO", func(t *testing.T) {
		got := dominio.CalcularAntiguedad([]dominio.MovimientoCC{viejo, nuevo, movVenta(3, dominio.MovAjuste, -70_000, haceDias(2), 20)}, 30, ahoraAnt)
		tramos{tMas: 80_000, vencido: 80_000}.quiero(t, got)
	})
	t.Run("ajuste negativo sin venta va FIFO", func(t *testing.T) {
		got := dominio.CalcularAntiguedad([]dominio.MovimientoCC{viejo, nuevo, mov(3, dominio.MovAjuste, -30_000, haceDias(2))}, 30, ahoraAnt)
		tramos{t30: 50_000, tMas: 70_000, vencido: 70_000}.quiero(t, got)
	})
	t.Run("venta_id de otro cliente o sin cargo propio va FIFO", func(t *testing.T) {
		got := dominio.CalcularAntiguedad([]dominio.MovimientoCC{viejo, nuevo, movVenta(3, dominio.MovAjuste, -30_000, haceDias(2), 99)}, 30, ahoraAnt)
		tramos{t30: 50_000, tMas: 70_000, vencido: 70_000}.quiero(t, got)
	})
}

// RN-01: mismo fecha_hora se ordena por id y el orden de entrada no importa.
func TestCalcularAntiguedad_EmpateYOrden(t *testing.T) {
	ordenado := []dominio.MovimientoCC{
		mov(1, dominio.MovCargo, 400_000, haceDias(45)),
		mov(2, dominio.MovCargo, 100_000, haceDias(45)),
		mov(3, dominio.MovCargo, 200_000, haceDias(10)),
		mov(4, dominio.MovPago, -450_000, haceDias(3)),
	}
	want := dominio.CalcularAntiguedad(ordenado, 30, ahoraAnt)
	// 450.000 descuentan 400.000 del id 1 y 50.000 del id 2: quedan 50.000 (45 d) y 200.000 (10 d).
	tramos{t30: 200_000, t60: 50_000, vencido: 50_000}.quiero(t, want)
	invertido := slices.Clone(ordenado)
	slices.Reverse(invertido)
	mezclado := []dominio.MovimientoCC{ordenado[2], ordenado[3], ordenado[1], ordenado[0]}
	for nombre, movs := range map[string][]dominio.MovimientoCC{"invertido": invertido, "mezclado": mezclado} {
		got := dominio.CalcularAntiguedad(movs, 30, ahoraAnt)
		if got.Tramo0a30Centavos != want.Tramo0a30Centavos || got.Tramo31a60Centavos != want.Tramo31a60Centavos ||
			got.TramoMas60Centavos != want.TramoMas60Centavos || got.VencidoCentavos != want.VencidoCentavos ||
			got.DiasDeudaMasVieja != want.DiasDeudaMasVieja {
			t.Errorf("%s: %+v; quiero %+v", nombre, got, want)
		}
	}
}

// RF-21, RF-86: con saldo > 0 los tramos suman exacto el saldo (enteros, sin redondeo).
func TestCalcularAntiguedad_TramosSumanSaldo(t *testing.T) {
	rng := rand.New(rand.NewPCG(62, 86))
	tipos := []dominio.TipoMovimientoCC{dominio.MovCargo, dominio.MovPago, dominio.MovAjuste, dominio.MovSaldoInicial}
	for caso := range 500 {
		var movs []dominio.MovimientoCC
		var saldo int64
		for i := range 1 + rng.IntN(10) {
			tipo := tipos[rng.IntN(len(tipos))]
			monto := int64(1+rng.IntN(500_000)) * int64(1+rng.IntN(3))
			if tipo == dominio.MovPago || (tipo != dominio.MovCargo && rng.IntN(3) == 0) {
				monto = -monto / 2
				if monto == 0 {
					monto = -1
				}
			}
			m := mov(int64(i+1), tipo, monto, haceDias(rng.IntN(130)))
			if tipo == dominio.MovAjuste && rng.IntN(2) == 0 {
				v := int64(1 + rng.IntN(3))
				m.VentaID = &v
			}
			if tipo == dominio.MovCargo && rng.IntN(2) == 0 {
				v := int64(1 + rng.IntN(3))
				m.VentaID = &v
			}
			saldo += monto
			movs = append(movs, m)
		}
		plazo := 1 + rng.IntN(365)
		got := dominio.CalcularAntiguedad(movs, plazo, ahoraAnt)
		suma := int64(got.Tramo0a30Centavos + got.Tramo31a60Centavos + got.TramoMas60Centavos)
		if got.Tramo0a30Centavos < 0 || got.Tramo31a60Centavos < 0 || got.TramoMas60Centavos < 0 || got.VencidoCentavos < 0 {
			t.Fatalf("caso %d: importes negativos %+v", caso, got)
		}
		if saldo > 0 {
			if suma != saldo {
				t.Fatalf("caso %d: Σ tramos = %d; saldo = %d (%+v)", caso, suma, saldo, movs)
			}
			if int64(got.VencidoCentavos) > saldo {
				t.Fatalf("caso %d: vencido %d > saldo %d", caso, got.VencidoCentavos, saldo)
			}
		} else if suma != 0 || got.VencidoCentavos != 0 || got.DeudaMasViejaDesde != nil {
			t.Fatalf("caso %d: saldo %d pero antigüedad %+v", caso, saldo, got)
		}
	}
}
