// RF-21 RF-86 RN-01 CP-81 @PC-4 HU-07 (T-NUE-122, ADR 0120): corrección de la deuda inicial.
package dominio_test

import (
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
)

func movCorreccion(id, anterior, nueva int64, fecha time.Time) dominio.MovimientoCC {
	m := mov(id, dominio.MovAjuste, nueva-anterior, fecha)
	m.Correccion = &dominio.CambioDeudaInicial{AnteriorCentavos: dinero.Centavos(anterior), NuevaCentavos: dinero.Centavos(nueva)}
	return m
}

func TestCalcularAntiguedad_CorreccionDeudaInicial(t *testing.T) {
	for _, c := range []struct {
		nombre string
		movs   []dominio.MovimientoCC
		quiero tramos
		dias   int
	}{
		{"baja la inicial y no la compra más vieja", []dominio.MovimientoCC{
			mov(1, dominio.MovCargo, 300_000, haceDias(70)),
			mov(2, dominio.MovSaldoInicial, 5_000_000, haceDias(40)),
			movCorreccion(3, 5_000_000, 500_000, haceDias(1)),
		}, tramos{t60: 500_000, tMas: 300_000, vencido: 800_000}, 70},
		{"lo que agrega cuenta desde la corrección", []dominio.MovimientoCC{
			mov(1, dominio.MovSaldoInicial, 500_000, haceDias(70)),
			movCorreccion(2, 500_000, 800_000, haceDias(2)),
		}, tramos{t30: 300_000, tMas: 500_000, vencido: 500_000}, 70},
		{"la que baja también descuenta lo que otra subió", []dominio.MovimientoCC{
			mov(1, dominio.MovCargo, 300_000, haceDias(40)),
			movCorreccion(2, 0, 800_000, haceDias(20)),
			movCorreccion(3, 800_000, 200_000, haceDias(1)),
		}, tramos{t30: 200_000, t60: 300_000, vencido: 300_000}, 40},
		{"lo ya pagado de más sigue FIFO en la compra", []dominio.MovimientoCC{
			mov(1, dominio.MovSaldoInicial, 5_000_000, haceDias(70)),
			mov(2, dominio.MovCargo, 800_000, haceDias(10)),
			mov(3, dominio.MovPago, -1_000_000, haceDias(5)),
			movCorreccion(4, 5_000_000, 500_000, haceDias(1)),
		}, tramos{t30: 300_000}, 10},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			got := dominio.CalcularAntiguedad(c.movs, 30, ahoraAnt)
			c.quiero.quiero(t, got)
			if got.DiasDeudaMasVieja != c.dias {
				t.Errorf("días = %d; quiero %d", got.DiasDeudaMasVieja, c.dias)
			}
		})
	}
}

// Los tramos siempre suman el saldo, con correcciones, compras y pagos en cualquier orden.
func TestCalcularAntiguedad_CorreccionesTramosSumanSaldo(t *testing.T) {
	r := rand.New(rand.NewPCG(122, 1))
	for range 300 {
		var movs []dominio.MovimientoCC
		var saldo, vigente int64
		for i := range int64(12) {
			fecha := haceDias(90 - int(i)*7)
			var m dominio.MovimientoCC
			switch r.IntN(3) {
			case 0:
				m = mov(i+1, dominio.MovCargo, 1+r.Int64N(500_000), fecha)
			case 1:
				m = mov(i+1, dominio.MovPago, -1-r.Int64N(500_000), fecha)
			default:
				nueva := r.Int64N(500_000)
				if nueva == vigente {
					nueva++
				}
				m = movCorreccion(i+1, vigente, nueva, fecha)
				vigente = nueva
			}
			saldo += int64(m.MontoCentavos)
			movs = append(movs, m)
		}
		a := dominio.CalcularAntiguedad(movs, 30, ahoraAnt)
		if got := int64(a.Tramo0a30Centavos + a.Tramo31a60Centavos + a.TramoMas60Centavos); got != max(saldo, 0) {
			t.Fatalf("tramos = %d; quiero el saldo %d", got, saldo)
		}
	}
}

func TestValidarCorreccionDeuda(t *testing.T) {
	bien := dominio.PedidoCorreccionDeuda{CambioDeudaInicial: dominio.CambioDeudaInicial{AnteriorCentavos: 5_000_000},
		Motivo: "  Error  ", ClaveSolicitud: "k"}
	p, err := dominio.ValidarCorreccionDeuda(bien)
	if err != nil || p.Motivo != "Error" {
		t.Fatalf("válido a $0 = %+v, %v", p, err)
	}
	for nombre, cambia := range map[string]func(*dominio.PedidoCorreccionDeuda){
		"mismo monto":    func(p *dominio.PedidoCorreccionDeuda) { p.NuevaCentavos = p.AnteriorCentavos },
		"nueva negativa": func(p *dominio.PedidoCorreccionDeuda) { p.NuevaCentavos = -1 },
		"nueva enorme":   func(p *dominio.PedidoCorreccionDeuda) { p.NuevaCentavos = dinero.MaxImporteCentavos + 1 },
		"sin motivo":     func(p *dominio.PedidoCorreccionDeuda) { p.Motivo = "   " },
		"motivo largo":   func(p *dominio.PedidoCorreccionDeuda) { p.Motivo = strings.Repeat("ñ", 121) },
		"sin clave":      func(p *dominio.PedidoCorreccionDeuda) { p.ClaveSolicitud = "" },
		"clave larga":    func(p *dominio.PedidoCorreccionDeuda) { p.ClaveSolicitud = strings.Repeat("x", 101) },
	} {
		p := bien
		cambia(&p)
		if _, err := dominio.ValidarCorreccionDeuda(p); err == nil {
			t.Errorf("%s: quiero datos_invalidos", nombre)
		}
	}
}
