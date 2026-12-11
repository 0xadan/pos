package dominio

import "time"

// EstadoCert es el estado de vigencia de un certificado.
type EstadoCert string

// Estados del certificado.
const (
	SinCertificado EstadoCert = "SIN_CERTIFICADO"
	Vigente        EstadoCert = "VIGENTE"
	PorVencer      EstadoCert = "POR_VENCER"
	Vencido        EstadoCert = "VENCIDO"
)

// DiasAlertaCertificado es el umbral de alerta: 30 días o menos (RF-09).
const DiasAlertaCertificado = 30

// zonaBA devuelve America/Argentina/Buenos_Aires; si la base de zonas no
// está, usa -03:00 fijo (Argentina no tiene horario de verano).
func zonaBA() *time.Location {
	if z, err := time.LoadLocation("America/Argentina/Buenos_Aires"); err == nil {
		return z
	}
	return time.FixedZone("-03", -3*60*60)
}

// EstadoCertificado informa el estado y los días calendario restantes
// (Buenos Aires). vence cero = sin certificado.
func EstadoCertificado(vence, ahora time.Time) (EstadoCert, int) {
	if vence.IsZero() {
		return SinCertificado, 0
	}
	z := zonaBA()
	v, a := vence.In(z), ahora.In(z)
	dv := time.Date(v.Year(), v.Month(), v.Day(), 0, 0, 0, 0, time.UTC)
	da := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	dias := int(dv.Sub(da) / (24 * time.Hour))
	switch {
	case !vence.After(ahora):
		return Vencido, dias
	case dias <= DiasAlertaCertificado:
		return PorVencer, dias
	default:
		return Vigente, dias
	}
}
