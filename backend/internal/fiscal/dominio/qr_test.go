// T-PC3-06 (RF-55, RN-13, 11.1 "QR de ARCA", CP-23): URL del QR de la
// factura. https://www.arca.gob.ar/fe/qr/?p= + base64 estándar del JSON de
// ARCA v1, armado en orden fijo y sin float. cuit, nroCmp y codAut son
// NÚMEROS en el JSON (enmienda 6); importe con punto y dos decimales.
//
// Contrato que asumen estas pruebas (package dominio):
//
//	const URLBaseQR = "https://www.arca.gob.ar/fe/qr/?p="
//	func URLQR(c Comprobante) (string, error)  // error si faltan CAE, número o fecha
//	var ErrQRIncompleto error
package dominio

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"
)

func comprobanteQR() Comprobante {
	return Comprobante{
		ID: 7, CUIT: "20123456786", PuntoVenta: 2, TipoCbte: 11, Numero: 123,
		FechaCbte: time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC),
		DocTipo:   99, DocNro: 0, CondicionIVAReceptor: 5,
		MontoCentavos: 495000, CAE: "70123456789012", CAEVto: "2026-12-15",
		Estado: FacturadaCAE,
	}
}

func jsonDeQR(t *testing.T, url string) string {
	t.Helper()
	if !strings.HasPrefix(url, URLBaseQR) {
		t.Fatalf("la URL %q no empieza con %q", url, URLBaseQR)
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(url, URLBaseQR))
	if err != nil {
		t.Fatalf("el parámetro p no es base64 estándar: %v", err)
	}
	return string(b)
}

// RF-55 11.1 CP-23: tabla de receptores e importes. Ticket Nº 123 del
// documento (total $4.950,00, consumidor final).
func TestURLQR(t *testing.T) {
	casos := []struct {
		nombre string
		mod    func(c *Comprobante)
		want   string
	}{
		{"consumidor final 99/0", func(c *Comprobante) {},
			`{"ver":1,"fecha":"2026-12-05","cuit":20123456786,"ptoVta":2,"tipoCmp":11,"nroCmp":123,"importe":4950.00,"moneda":"PES","ctz":1,"tipoDocRec":99,"nroDocRec":0,"tipoCodAut":"E","codAut":70123456789012}`},
		{"DNI 96", func(c *Comprobante) { c.DocTipo, c.DocNro = 96, 30123456 },
			`{"ver":1,"fecha":"2026-12-05","cuit":20123456786,"ptoVta":2,"tipoCmp":11,"nroCmp":123,"importe":4950.00,"moneda":"PES","ctz":1,"tipoDocRec":96,"nroDocRec":30123456,"tipoCodAut":"E","codAut":70123456789012}`},
		{"CUIT 80", func(c *Comprobante) { c.DocTipo, c.DocNro, c.CondicionIVAReceptor = 80, 30712345678, 1 },
			`{"ver":1,"fecha":"2026-12-05","cuit":20123456786,"ptoVta":2,"tipoCmp":11,"nroCmp":123,"importe":4950.00,"moneda":"PES","ctz":1,"tipoDocRec":80,"nroDocRec":30712345678,"tipoCodAut":"E","codAut":70123456789012}`},
		{"importe con centavos", func(c *Comprobante) { c.MontoCentavos = 123456 },
			`{"ver":1,"fecha":"2026-12-05","cuit":20123456786,"ptoVta":2,"tipoCmp":11,"nroCmp":123,"importe":1234.56,"moneda":"PES","ctz":1,"tipoDocRec":99,"nroDocRec":0,"tipoCodAut":"E","codAut":70123456789012}`},
		{"importe menor que un peso", func(c *Comprobante) { c.MontoCentavos = 5 },
			`{"ver":1,"fecha":"2026-12-05","cuit":20123456786,"ptoVta":2,"tipoCmp":11,"nroCmp":123,"importe":0.05,"moneda":"PES","ctz":1,"tipoDocRec":99,"nroDocRec":0,"tipoCodAut":"E","codAut":70123456789012}`},
		{"importe de seis cifras exacto", func(c *Comprobante) { c.MontoCentavos = 99999999 },
			`{"ver":1,"fecha":"2026-12-05","cuit":20123456786,"ptoVta":2,"tipoCmp":11,"nroCmp":123,"importe":999999.99,"moneda":"PES","ctz":1,"tipoDocRec":99,"nroDocRec":0,"tipoCodAut":"E","codAut":70123456789012}`},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			cb := comprobanteQR()
			c.mod(&cb)
			url, err := URLQR(cb)
			if err != nil {
				t.Fatalf("URLQR: %v", err)
			}
			if got := jsonDeQR(t, url); got != c.want {
				t.Errorf("JSON del QR:\n got %s\nwant %s", got, c.want)
			}
		})
	}
}

// RF-55 11.1: sin CAE, sin número o sin fecha no hay QR (nunca uno a medias).
func TestURLQR_Incompleto(t *testing.T) {
	casos := map[string]func(c *Comprobante){
		"sin CAE":          func(c *Comprobante) { c.CAE = "" },
		"sin vto CAE":      func(c *Comprobante) { c.CAEVto = "" },
		"sin número":       func(c *Comprobante) { c.Numero = 0 },
		"sin fecha":        func(c *Comprobante) { c.FechaCbte = time.Time{} },
		"CAE no número":    func(c *Comprobante) { c.CAE = "ABC123" },
		"CAE cero":         func(c *Comprobante) { c.CAE = "0" },
		"importe cero":     func(c *Comprobante) { c.MontoCentavos = 0 },
		"importe negativo": func(c *Comprobante) { c.MontoCentavos = -100 },
	}
	for nombre, mod := range casos {
		t.Run(nombre, func(t *testing.T) {
			cb := comprobanteQR()
			mod(&cb)
			url, err := URLQR(cb)
			if err == nil {
				t.Fatalf("aceptó un comprobante incompleto: %s", url)
			}
			if !errors.Is(err, ErrQRIncompleto) {
				t.Errorf("error = %v; quiero ErrQRIncompleto", err)
			}
			if url != "" {
				t.Errorf("devolvió URL %q junto con el error", url)
			}
		})
	}
}

// 11.1 / RN-04: la fecha del QR es la de Buenos Aires aunque el instante sea
// UTC (mediodía UTC = mismo día en Buenos Aires, ADR 0038).
func TestURLQR_FechaBuenosAires(t *testing.T) {
	cb := comprobanteQR()
	cb.FechaCbte = time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	url, err := URLQR(cb)
	if err != nil {
		t.Fatal(err)
	}
	if got := jsonDeQR(t, url); !strings.Contains(got, `"fecha":"2026-12-31"`) {
		t.Errorf("fecha del QR: %s", got)
	}
}

// 11.1 (revisión F4 ronda 1, pruebas 2): el día del QR es el de Buenos Aires aunque el instante UTC caiga en otro:
// 01:30 UTC del 31/12 es 22:30 del 30/12 en Buenos Aires.
func TestURLQR_FechaBuenosAiresCruzaDeDia(t *testing.T) {
	cb := comprobanteQR()
	cb.FechaCbte = time.Date(2026, 12, 31, 1, 30, 0, 0, time.UTC)
	url, err := URLQR(cb)
	if err != nil {
		t.Fatal(err)
	}
	if got := jsonDeQR(t, url); !strings.Contains(got, `"fecha":"2026-12-30"`) {
		t.Errorf("fecha del QR: %s; quiero 2026-12-30", got)
	}
}
