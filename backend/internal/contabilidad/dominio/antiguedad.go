package dominio

import (
	"sort"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Antiguedad reparte el saldo de un cliente en tramos de días y calcula lo vencido (RF-86, CP-62).
type Antiguedad struct {
	Tramo0a30Centavos  dinero.Centavos
	Tramo31a60Centavos dinero.Centavos
	TramoMas60Centavos dinero.Centavos
	VencidoCentavos    dinero.Centavos
	DiasDeudaMasVieja  int
	DeudaMasViejaDesde *time.Time
	VencidoDesde       string // AAAA-MM-DD de Buenos Aires: primer día en que hubo algo vencido; "" sin vencido
}

type cargoPendiente struct {
	fecha     time.Time
	ventaID   *int64
	pendiente dinero.Centavos
	inicial   bool // la deuda inicial o una corrección que la subió
}

// CalcularAntiguedad calcula los tramos y el vencido del saldo según los movimientos (en cualquier orden).
// Clasifica por signo (RN-01). Un AJUSTE negativo con venta baja primero el cargo de esa venta, y la corrección que
// baja la deuda inicial, primero la deuda inicial (ADR 0120); el resto de los créditos se descuenta de los cargos más viejos primero. Con saldo <= 0 todo da cero. Un cargo está vencido
// cuando sus días de calendario de Buenos Aires superan plazoDias.
func CalcularAntiguedad(movs []MovimientoCC, plazoDias int, ahora time.Time) Antiguedad {
	ordenados := make([]MovimientoCC, len(movs))
	copy(ordenados, movs)
	sort.SliceStable(ordenados, func(i, j int) bool {
		if !ordenados[i].FechaHora.Equal(ordenados[j].FechaHora) {
			return ordenados[i].FechaHora.Before(ordenados[j].FechaHora)
		}
		return ordenados[i].ID < ordenados[j].ID
	})

	var saldo dinero.Centavos
	var cargos []*cargoPendiente
	for _, m := range ordenados {
		saldo += m.MontoCentavos
		if m.MontoCentavos > 0 {
			cargos = append(cargos, &cargoPendiente{fecha: m.FechaHora, ventaID: m.VentaID, pendiente: m.MontoCentavos, inicial: m.EsDeudaInicial()})
		}
	}
	if saldo <= 0 {
		return Antiguedad{}
	}

	var pozo dinero.Centavos
	for _, m := range ordenados {
		if m.MontoCentavos >= 0 {
			continue
		}
		resto := -m.MontoCentavos
		if m.Tipo == MovAjuste && (m.VentaID != nil || m.Correccion != nil) {
			for _, c := range cargos {
				if resto == 0 {
					break
				}
				propio := c.inicial
				if m.VentaID != nil {
					propio = c.ventaID != nil && *c.ventaID == *m.VentaID
				}
				if !propio {
					continue
				}
				bajar := min(resto, c.pendiente)
				c.pendiente -= bajar
				resto -= bajar
			}
		}
		pozo += resto
	}
	for _, c := range cargos {
		if pozo == 0 {
			break
		}
		bajar := min(pozo, c.pendiente)
		c.pendiente -= bajar
		pozo -= bajar
	}

	var a Antiguedad
	for _, c := range cargos {
		if c.pendiente <= 0 {
			continue
		}
		dias := CalcularDiasDeudaBA(c.fecha, ahora)
		switch {
		case dias <= 30:
			a.Tramo0a30Centavos += c.pendiente
		case dias <= 60:
			a.Tramo31a60Centavos += c.pendiente
		default:
			a.TramoMas60Centavos += c.pendiente
		}
		if dias > plazoDias {
			a.VencidoCentavos += c.pendiente
			if d := c.fecha.In(locBuenosAires).AddDate(0, 0, plazoDias+1).Format(time.DateOnly); a.VencidoDesde == "" || d < a.VencidoDesde {
				a.VencidoDesde = d
			}
		}
		if a.DeudaMasViejaDesde == nil || c.fecha.Before(*a.DeudaMasViejaDesde) {
			f := c.fecha
			a.DeudaMasViejaDesde = &f
			a.DiasDeudaMasVieja = dias
		}
	}
	return a
}
