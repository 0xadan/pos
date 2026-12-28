package wsaa

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/registro"
)

// URLs de WSAA por entorno (solo las usa el binario real, nunca las pruebas).
const (
	URLHomologacion = "https://wsaahomo.afip.gov.ar/ws/services/LoginCms"
	URLProduccion   = "https://wsaa.afip.gov.ar/ws/services/LoginCms"
)

const maxRespuesta = 1 << 20

var errRespuesta = &dominio.Error{Codigo: "arca_respuesta_invalida", Mensaje: "ARCA respondió algo que no se entiende. Probá de nuevo más tarde."}

// Cliente habla SOAP loginCms por net/http.
type Cliente struct {
	url     string
	timeout time.Duration
}

var _ dominio.WSAA = (*Cliente)(nil)

// NuevoCliente arma el cliente contra url, con timeout de 15 s.
func NuevoCliente(url string) *Cliente { return &Cliente{url: url, timeout: 15 * time.Second} }

// ConTimeout cambia el timeout (las pruebas lo acortan).
func (c *Cliente) ConTimeout(d time.Duration) *Cliente {
	c.timeout = d
	return c
}

type sobre struct {
	Fault *struct {
		Codigo string `xml:"faultcode"`
		Texto  string `xml:"faultstring"`
	} `xml:"Body>Fault"`
	Retorno string `xml:"Body>loginCmsResponse>loginCmsReturn"`
}

type respuestaTicket struct {
	Generado string `xml:"header>generationTime"`
	Vence    string `xml:"header>expirationTime"`
	Token    string `xml:"credentials>token"`
	Sign     string `xml:"credentials>sign"`
}

// LoginCms firma el TRA, lo envía y devuelve el TA. Mapea los faults a
// dominio.ErrHoraDesfasada, ErrTAYaEmitido, ErrCertificadoRechazado y
// ErrWSAANoDisponible (red, timeout). Hace una sola request, sin reintentos.
func (c *Cliente) LoginCms(ctx context.Context, cred dominio.Credencial, servicio, traXML string) (dominio.TA, error) {
	cms, err := FirmarCMS([]byte(traXML), cred.CertPEM, cred.ClavePEM)
	if err != nil {
		slog.Warn("wsaa: no se pudo firmar con el certificado guardado", "servicio", servicio)
		return dominio.TA{}, dominio.ErrCertificadoDanado
	}
	cuerpo := `<?xml version="1.0" encoding="UTF-8"?>` +
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:wsaa="http://wsaa.view.sua.dvadac.desein.afip.gov">` +
		`<soapenv:Header/><soapenv:Body><wsaa:loginCms><wsaa:in0>` + base64.StdEncoding.EncodeToString(cms) +
		`</wsaa:in0></wsaa:loginCms></soapenv:Body></soapenv:Envelope>`

	ctx, cancelar := context.WithTimeout(ctx, c.timeout)
	defer cancelar()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, strings.NewReader(cuerpo))
	if err != nil {
		return dominio.TA{}, errors.New("wsaa: pedido inválido")
	}
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	req.Header.Set("SOAPAction", `""`)
	// Sin seguir redirecciones: un 307 o un 308 reenviaría el pedido firmado con el certificado a otra dirección (B-039).
	cliente := &http.Client{Timeout: c.timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := cliente.Do(req)
	if err != nil {
		slog.Warn("wsaa: sin respuesta de ARCA", "servicio", servicio)
		return dominio.TA{}, dominio.ErrWSAANoDisponible
	}
	defer resp.Body.Close()
	crudo, err := io.ReadAll(io.LimitReader(resp.Body, maxRespuesta))
	if err != nil {
		return dominio.TA{}, dominio.ErrWSAANoDisponible
	}

	var env sobre
	errXML := xml.Unmarshal(crudo, &env)
	if errXML == nil && env.Fault != nil {
		return dominio.TA{}, mapearFault(env.Fault.Codigo, servicio)
	}
	if resp.StatusCode >= 500 {
		return dominio.TA{}, dominio.ErrWSAANoDisponible
	}
	if errXML != nil || resp.StatusCode != http.StatusOK {
		return dominio.TA{}, errRespuesta
	}
	return leerTicket(env.Retorno)
}

func mapearFault(codigo, servicio string) error {
	c := strings.ToLower(codigo)
	slog.Warn("wsaa: ARCA devolvió un fault", "servicio", servicio, "codigo", strings.TrimSpace(codigo))
	switch {
	case strings.Contains(c, "generationtime"), strings.Contains(c, "expirationtime"):
		return dominio.ErrHoraDesfasada
	case strings.Contains(c, "alreadyauthenticated"):
		return dominio.ErrTAYaEmitido
	case strings.Contains(c, "notauthorized"):
		return dominio.ErrCertificadoNoAutorizado
	case strings.Contains(c, "cms."):
		return dominio.ErrCertificadoRechazado
	}
	return errRespuesta
}

func leerTicket(interno string) (dominio.TA, error) {
	var r respuestaTicket
	dec := xml.NewDecoder(bytes.NewReader([]byte(interno)))
	if err := dec.Decode(&r); err != nil {
		return dominio.TA{}, errRespuesta
	}
	generado, err1 := time.Parse(time.RFC3339, strings.TrimSpace(r.Generado))
	vence, err2 := time.Parse(time.RFC3339, strings.TrimSpace(r.Vence))
	token, sign := strings.TrimSpace(r.Token), strings.TrimSpace(r.Sign)
	if err1 != nil || err2 != nil || token == "" || sign == "" || !vence.After(generado) {
		return dominio.TA{}, fmt.Errorf("%w", errRespuesta)
	}
	return dominio.TA{Token: registro.Secreto(token), Sign: registro.Secreto(sign),
		Generado: generado.UTC(), Vence: vence.UTC()}, nil
}
