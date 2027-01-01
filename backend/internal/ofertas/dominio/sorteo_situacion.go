package dominio

import "time"

// EstadoSorteo es lo único que se guarda del sorteo; lo que se muestra (SituacionSorteo) se calcula (RN-32).
type EstadoSorteo string

// Estados guardados.
const (
	SorteoBorrador   EstadoSorteo = "BORRADOR"
	SorteoActivo     EstadoSorteo = "ACTIVO"
	SorteoSuspendido EstadoSorteo = "SUSPENDIDO"
)

// SituacionSorteo es lo que se muestra.
type SituacionSorteo string

// Situaciones.
const (
	SorteoEnBorrador       SituacionSorteo = "BORRADOR"
	SorteoProgramado       SituacionSorteo = "PROGRAMADO"
	SorteoEnMarcha         SituacionSorteo = "EN_MARCHA"
	SorteoListoParaSortear SituacionSorteo = "LISTO_PARA_SORTEAR"
	SorteoEnSuspenso       SituacionSorteo = "SUSPENDIDO"
	SorteoSorteado         SituacionSorteo = "SORTEADO"
	SorteoRetirado         SituacionSorteo = "RETIRADO"
)

// GanadorSorteo es el resultado vigente.
type GanadorSorteo struct {
	RetiraHasta       string
	Anulado, Retirado bool
}

// SituacionDelSorteo calcula lo que se muestra; los días son los de Buenos Aires.
func SituacionDelSorteo(estado EstadoSorteo, desde, hasta string, g *GanadorSorteo, ahora time.Time) SituacionSorteo {
	hoy := DiaAR(ahora)
	switch {
	case estado == SorteoBorrador:
		return SorteoEnBorrador
	case estado == SorteoSuspendido:
		return SorteoEnSuspenso
	case g != nil && g.Retirado:
		return SorteoRetirado
	case g != nil:
		return SorteoSorteado
	case hoy < desde:
		return SorteoProgramado
	case hoy <= hasta:
		return SorteoEnMarcha
	}
	return SorteoListoParaSortear
}

// RetiraHasta es el último día para retirar: el plazo corre desde la fecha del sorteo o, si se eligió después, desde
// el día de la elección (CP-142).
func RetiraHasta(fechaSorteo string, elegido time.Time, plazoDias int) string {
	desde := max(fechaSorteo, DiaAR(elegido))
	d, ok := LeerDia(desde)
	if !ok {
		return ""
	}
	return d.AddDate(0, 0, plazoDias).Format(formatoDia)
}

// PuedeElegirOtro: sin retiro, y con el número anulado o el plazo vencido (desde el día siguiente).
func PuedeElegirOtro(g GanadorSorteo, ahora time.Time) bool {
	return !g.Retirado && (g.Anulado || DiaAR(ahora) > g.RetiraHasta)
}
