package dominio

import (
	"strings"
	"time"
)

// Días de la semana en que rige una oferta (RF-14, T-NUE-32): bit 0 = lunes … bit 6 = domingo; 0 = todos.

const todosLosDias = 0x7f

var nombresDias = [7]string{"lunes", "martes", "miércoles", "jueves", "viernes", "sábados", "domingos"}

// MascaraDias arma la máscara con los días ISO (1 = lunes … 7 = domingo); vacío o los siete = todos.
func MascaraDias(dias []int) (uint8, error) {
	var m uint8
	for _, d := range dias {
		if d < 1 || d > 7 {
			return 0, datosInvalidos("Los días van del 1 (lunes) al 7 (domingo).")
		}
		m |= 1 << (d - 1)
	}
	if m == todosLosDias {
		m = 0
	}
	return m, nil
}

// ListaDias es la máscara como días ISO; vacía = todos los días.
func ListaDias(m uint8) []int {
	out := []int{}
	for i := range 7 {
		if m&(1<<i) != 0 {
			out = append(out, i+1)
		}
	}
	return out
}

// RigeEn dice si la oferta rige el día local de t (no mira la vigencia).
func (o Oferta) RigeEn(t time.Time, zona *time.Location) bool {
	if o.DiasSemana == 0 {
		return true
	}
	return o.DiasSemana&(1<<((int(t.In(zona).Weekday())+6)%7)) != 0
}

// textoDias es «lunes y sábados»; "" = todos los días.
func textoDias(m uint8) string {
	var ds []string
	for i, n := range nombresDias {
		if m&(1<<i) != 0 {
			ds = append(ds, n)
		}
	}
	if len(ds) == 0 {
		return ""
	}
	return strings.TrimSpace(unir(ds))
}
