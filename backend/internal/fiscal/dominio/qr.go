package dominio

import (
	"encoding/base64"
	"errors"
	"strconv"
	"time"

	"pos/backend/internal/shared/dinero"
)

// URLBaseQR es la URL de verificación de ARCA; el parámetro p lleva el JSON en base64 (11.1, ADR 0043).
const URLBaseQR = "https://www.afip.gob.ar/fe/qr/?p="

// ErrQRIncompleto: sin CAE, vencimiento, número o fecha no hay QR (nunca uno a medias).
var ErrQRIncompleto = errors.New("fiscal: el comprobante no tiene los datos para el QR")

func zonaBuenosAires() *time.Location {
	loc, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		return time.FixedZone("America/Argentina/Buenos_Aires", -3*60*60)
	}
	return loc
}

// URLQR arma (con importe mayor a 0) la URL del QR de ARCA (JSON v1) del comprobante autorizado. Puro y sin float: el importe sale de
// centavos con punto. cuit, nroCmp y codAut van como números (enmienda 6).
func URLQR(c Comprobante) (string, error) {
	if c.CAE == "" || c.CAEVto == "" || c.Numero <= 0 || c.FechaCbte.IsZero() || c.MontoCentavos <= 0 {
		return "", ErrQRIncompleto
	}
	cae, err := strconv.ParseInt(c.CAE, 10, 64)
	if err != nil || cae <= 0 {
		return "", ErrQRIncompleto
	}
	cuit, err := strconv.ParseInt(c.CUIT, 10, 64)
	if err != nil {
		return "", ErrQRIncompleto
	}
	j := `{"ver":1,"fecha":"` + c.FechaCbte.In(zonaBuenosAires()).Format("2006-01-02") +
		`","cuit":` + strconv.FormatInt(cuit, 10) +
		`,"ptoVta":` + strconv.Itoa(c.PuntoVenta) +
		`,"tipoCmp":` + strconv.Itoa(c.TipoCbte) +
		`,"nroCmp":` + strconv.FormatInt(c.Numero, 10) +
		`,"importe":` + dinero.FormatearPunto(c.MontoCentavos) +
		`,"moneda":"PES","ctz":1` +
		`,"tipoDocRec":` + strconv.Itoa(c.DocTipo) +
		`,"nroDocRec":` + strconv.FormatInt(c.DocNro, 10) +
		`,"tipoCodAut":"E","codAut":` + strconv.FormatInt(cae, 10) + `}`
	return URLBaseQR + base64.StdEncoding.EncodeToString([]byte(j)), nil
}
