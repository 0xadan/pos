package dominio

import (
	"encoding/xml"
	"errors"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/shared/registro"
)

// TA es el ticket de acceso de WSAA.
type TA struct {
	Token    registro.Secreto
	Sign     registro.Secreto
	Generado time.Time
	Vence    time.Time
}

// Sirve indica si el TA se puede usar: quedan más de margen hasta Vence.
func (t TA) Sirve(ahora time.Time, margen time.Duration) bool {
	return ahora.Before(t.Vence.Add(-margen))
}

// ArmarTRA arma el XML del pedido de ticket (loginTicketRequest) en hora de
// Buenos Aires, con ±10 minutos de tolerancia (RNF-15).
func ArmarTRA(servicio string, ahora time.Time) (string, error) {
	servicio = strings.TrimSpace(servicio)
	if servicio == "" {
		return "", errors.New("falta el servicio del pedido de acceso")
	}
	var esc strings.Builder
	if err := xml.EscapeText(&esc, []byte(servicio)); err != nil {
		return "", err
	}
	z := zonaBA()
	desde := ahora.Add(-10 * time.Minute).In(z).Format(time.RFC3339)
	hasta := ahora.Add(10 * time.Minute).In(z).Format(time.RFC3339)
	return `<?xml version="1.0" encoding="UTF-8"?>` +
		`<loginTicketRequest version="1.0"><header>` +
		`<uniqueId>` + strconv.FormatInt(ahora.Unix(), 10) + `</uniqueId>` +
		`<generationTime>` + desde + `</generationTime>` +
		`<expirationTime>` + hasta + `</expirationTime>` +
		`</header><service>` + esc.String() + `</service></loginTicketRequest>`, nil
}
