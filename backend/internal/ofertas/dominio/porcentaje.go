package dominio

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// FormatearPorcentaje escribe puntos básicos como porcentaje: «15 %», «12,5 %»,
// «12,05 %», «-12,5 %». Único formateador de porcentajes del módulo (PC-5 H5).
func FormatearPorcentaje(pb dinero.PuntosBasicos) string {
	signo := ""
	n := int64(pb)
	if n < 0 {
		signo, n = "-", -n
	}
	ent, dec := n/100, n%100
	if dec == 0 {
		return signo + strconv.FormatInt(ent, 10) + " %"
	}
	return signo + strconv.FormatInt(ent, 10) + "," + strings.TrimRight(fmt.Sprintf("%02d", dec), "0") + " %"
}

// ultimoDiaVigencia es el instante que decide el último día de una oferta:
// hasta es inclusiva (ADR 0054 #7), así que un hasta a las 00:00 locales
// termina el día anterior. Una sola semántica para cartel y publicación (PC-5 H5).
func ultimoDiaVigencia(hasta time.Time, loc *time.Location) time.Time {
	return hasta.Add(-time.Millisecond).In(loc)
}

// textoPesable escribe un ítem pesable (gramos) como «250 g de X» o «1,5 kg de X».
func textoPesable(it ItemOferta) string {
	g := int64(it.CantidadMilesimas)
	if g < 1000 {
		return strconv.FormatInt(g, 10) + " g de " + it.Nombre
	}
	return decimal(g) + " kg de " + it.Nombre
}
