package dominio

import (
	"fmt"
	"strconv"
	"strings"

	"pos/backend/internal/shared/dinero"
)

// FormatearPorcentaje escribe puntos básicos como porcentaje: «15 %», «12,5 %», «12,05 %».
func FormatearPorcentaje(pb dinero.PuntosBasicos) string {
	if pb%100 == 0 {
		return strconv.Itoa(int(pb)/100) + " %"
	}
	ent, dec := int(pb)/100, int(pb)%100
	txt := strconv.Itoa(ent) + "," + fmt.Sprintf("%02d", dec)
	return strings.TrimSuffix(txt, "0") + " %"
}
