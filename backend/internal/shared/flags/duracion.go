package flags

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// VencimientoQRMinimo es el menor mp_qr_vencimiento que admite Mercado Pago.
const VencimientoQRMinimo = 30 * time.Second

var duracionISO = regexp.MustCompile(`^PT(\d{1,4}H)?(\d{1,4}M)?(\d{1,6}S)?$`)

// Duracion lee una duración ISO 8601 de horas, minutos y segundos ("PT10M").
func Duracion(s string) (time.Duration, error) {
	if !duracionISO.MatchString(s) || s == "PT" {
		return 0, fmt.Errorf("duración %q inválida", s)
	}
	return time.ParseDuration(strings.ToLower(strings.TrimPrefix(s, "PT")))
}
