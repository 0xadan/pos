// RF-09, RNF-15, RNF-04 @PC-3 (T-PC3-01, tanda 2): cliente SOAP loginCms de WSAA
// contra un servidor httptest (nunca ARCA, ni homologación ni producción).
//
// Contrato fijado:
//
//	wsaa.NuevoCliente(url string) *Cliente; (*Cliente).ConTimeout(d) *Cliente
//	(*Cliente).LoginCms(ctx, dominio.Credencial{CertPEM, ClavePEM}, servicio, traXML) (dominio.TA, error)
//	  POST text/xml con <loginCms><in0>base64(CMS del TRA)</in0></loginCms>.
//	  Respuesta buena: loginTicketResponse dentro de loginCmsReturn (escapado) -> TA con token, sign,
//	  generationTime y expirationTime (zona -03:00 pasada a UTC).
//	  Faults (HTTP 500): faultcode con generationTime/expirationTime -> ErrHoraDesfasada;
//	  alreadyAuthenticated -> ErrTAYaEmitido; cms.* -> ErrCertificadoRechazado.
//	  Timeout, caída, 5xx sin fault o XML malformado -> error sin TA (timeout y caída: ErrWSAANoDisponible).
//	  Nunca reintenta (una sola request por llamada).
package wsaa_test

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"pos/backend/internal/fiscal/adaptadores/wsaa"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/registro"
)

const (
	tokenWS = "TOKEN-WSAA-centinela-7f3a"
	signWS  = "SIGN-WSAA-centinela-91cd"
)

func respuestaOK(token, sign string) string {
	interno := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><loginTicketResponse version="1.0"><header>` +
		`<source>CN=wsaahomo</source><destination>SERIALNUMBER=CUIT 20123456786</destination><uniqueId>1</uniqueId>` +
		`<generationTime>2026-12-11T12:00:00.000-03:00</generationTime><expirationTime>2026-12-12T00:00:00.000-03:00</expirationTime></header>` +
		`<credentials><token>` + token + `</token><sign>` + sign + `</sign></credentials></loginTicketResponse>`
	var esc bytes.Buffer
	_ = xml.EscapeText(&esc, []byte(interno))
	return `<?xml version="1.0" encoding="UTF-8"?><soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body>` +
		`<loginCmsResponse xmlns="http://wsaa.view.sua.dvadac.desein.afip.gov"><loginCmsReturn>` + esc.String() +
		`</loginCmsReturn></loginCmsResponse></soapenv:Body></soapenv:Envelope>`
}

func fault(codigo, texto string) string {
	return `<?xml version="1.0" encoding="UTF-8"?><soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body>` +
		`<soapenv:Fault><faultcode xmlns:ns1="http://wsaa.view.sua.dvadac.desein.afip.gov">` + codigo + `</faultcode>` +
		`<faultstring>` + texto + `</faultstring></soapenv:Fault></soapenv:Body></soapenv:Envelope>`
}

type servidorWS struct {
	*httptest.Server
	pedidos atomic.Int32
	cuerpo  atomic.Value // string del último pedido
	metodo  atomic.Value
}

func nuevoServidor(t *testing.T, h func(w http.ResponseWriter, r *http.Request)) *servidorWS {
	t.Helper()
	s := &servidorWS{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.pedidos.Add(1)
		b, _ := io.ReadAll(r.Body)
		s.cuerpo.Store(string(b))
		s.metodo.Store(r.Method)
		h(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

func texto(status int, cuerpo string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, cuerpo)
	}
}

func capturarLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	l, err := registro.Nuevo(&buf, "json", slog.LevelDebug)
	if err != nil {
		t.Fatal(err)
	}
	anterior := slog.Default()
	slog.SetDefault(l)
	t.Cleanup(func() { slog.SetDefault(anterior) })
	return &buf
}

// RF-09, RNF-15, RNF-04
func TestClienteWSAA_RF09_RNF15_RNF04(t *testing.T) {
	par := fiscaltest.Par(t, fiscaltest.CuitA, 200)
	cred := dominio.Credencial{CertPEM: par.CertPEM, ClavePEM: registro.Secreto(par.ClavePEM)}
	tra, err := dominio.ArmarTRA("wsfe", fiscaltest.Ahora)
	if err != nil {
		t.Fatal(err)
	}
	llamar := func(s *servidorWS) (dominio.TA, error) {
		c := wsaa.NuevoCliente(s.URL).ConTimeout(3 * time.Second)
		return c.LoginCms(t.Context(), cred, "wsfe", tra)
	}

	t.Run("respuesta buena: TA con token, sign y vencimiento en UTC", func(t *testing.T) {
		logs := capturarLogs(t)
		s := nuevoServidor(t, texto(200, respuestaOK(tokenWS, signWS)))
		ta, err := llamar(s)
		if err != nil {
			t.Fatal(err)
		}
		if string(ta.Token) != tokenWS || string(ta.Sign) != signWS {
			t.Errorf("token/sign no coinciden con la respuesta")
		}
		if !ta.Generado.Equal(time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)) || !ta.Vence.Equal(time.Date(2026, 12, 12, 3, 0, 0, 0, time.UTC)) {
			t.Errorf("generado %v, vence %v; quiero 15:00Z y 03:00Z del día siguiente", ta.Generado, ta.Vence)
		}
		if s.metodo.Load() != "POST" || s.pedidos.Load() != 1 {
			t.Errorf("método %v, pedidos %d; quiero un POST", s.metodo.Load(), s.pedidos.Load())
		}
		// El pedido lleva el CMS en <in0> y el CMS contiene el TRA firmado.
		cuerpo := s.cuerpo.Load().(string)
		if !strings.Contains(cuerpo, "loginCms") {
			t.Fatalf("el pedido no es un loginCms: %.200s", cuerpo)
		}
		var env struct {
			In0 string `xml:"Body>loginCms>in0"`
		}
		if err := xml.Unmarshal([]byte(cuerpo), &env); err != nil || env.In0 == "" {
			t.Fatalf("sin <in0> en el pedido (%v): %.200s", err, cuerpo)
		}
		der, err := base64.StdEncoding.DecodeString(strings.TrimSpace(env.In0))
		if err != nil || !bytes.Contains(der, []byte(tra)) {
			t.Errorf("in0 no es el CMS (base64) con el TRA adentro: %v", err)
		}
		if bytes.Contains([]byte(cuerpo), par.ClavePEM) || strings.Contains(cuerpo, "PRIVATE KEY") {
			t.Error("el pedido lleva la clave privada")
		}
		for _, secreto := range []string{tokenWS, signWS, "PRIVATE KEY", env.In0} {
			if strings.Contains(logs.String(), secreto) {
				t.Errorf("los logs llevan un secreto o el CMS: %.30q", secreto)
			}
		}
	})

	faults := []struct {
		nombre, codigo, texto string
		quiero                error
	}{
		{"hora desfasada (generationTime)", "ns1:xml.generationTime.invalid", "El tiempo de generacion es posterior al actual", dominio.ErrHoraDesfasada},
		{"hora desfasada (expirationTime)", "ns1:xml.expirationTime.invalid", "El tiempo de expiracion ya paso", dominio.ErrHoraDesfasada},
		{"alreadyAuthenticated", "ns1:coe.alreadyAuthenticated", "El CEE ya posee un TA valido para el acceso al WSN solicitado", dominio.ErrTAYaEmitido},
		{"certificado rechazado (cms.cert.untrusted)", "ns1:cms.cert.untrusted", "Certificado no emitido por AC de confianza", dominio.ErrCertificadoRechazado},
		{"firma inválida (cms.sign.invalid)", "ns1:cms.sign.invalid", "Firma invalida o algoritmo no soportado", dominio.ErrCertificadoRechazado},
	}
	for _, c := range faults {
		t.Run(c.nombre, func(t *testing.T) {
			s := nuevoServidor(t, texto(500, fault(c.codigo, c.texto)))
			ta, err := llamar(s)
			if !errors.Is(err, c.quiero) {
				t.Fatalf("error = %v; quiero %v", err, c.quiero)
			}
			if ta.Token != "" || s.pedidos.Load() != 1 {
				t.Errorf("token %q, pedidos %d; quiero sin TA y una sola request (sin reintentos)", string(ta.Token), s.pedidos.Load())
			}
		})
	}

	t.Run("timeout: no disponible, sin reintentar", func(t *testing.T) {
		liberar := make(chan struct{})
		s := nuevoServidor(t, func(http.ResponseWriter, *http.Request) { <-liberar })
		t.Cleanup(func() { close(liberar) })
		c := wsaa.NuevoCliente(s.URL).ConTimeout(100 * time.Millisecond)
		_, err := c.LoginCms(t.Context(), cred, "wsfe", tra)
		if !errors.Is(err, dominio.ErrWSAANoDisponible) {
			t.Errorf("error = %v; quiero ErrWSAANoDisponible", err)
		}
		if s.pedidos.Load() != 1 {
			t.Errorf("pedidos = %d; quiero 1", s.pedidos.Load())
		}
	})

	t.Run("servidor caído: no disponible", func(t *testing.T) {
		s := nuevoServidor(t, texto(200, ""))
		url := s.URL
		s.Close()
		_, err := wsaa.NuevoCliente(url).ConTimeout(time.Second).LoginCms(t.Context(), cred, "wsfe", tra)
		if !errors.Is(err, dominio.ErrWSAANoDisponible) {
			t.Errorf("error = %v; quiero ErrWSAANoDisponible", err)
		}
	})

	t.Run("XML malformado: error sin TA", func(t *testing.T) {
		for nombre, cuerpo := range map[string]string{
			"basura":              "esto no es xml <<<",
			"sin credenciales":    respuestaOK("", ""),
			"respuesta de 5xx":    "<html>Bad Gateway</html>",
			"ticket sin vigencia": strings.ReplaceAll(respuestaOK(tokenWS, signWS), "expirationTime", "otraCosa"),
		} {
			status := 200
			if nombre == "respuesta de 5xx" {
				status = 502
			}
			s := nuevoServidor(t, texto(status, cuerpo))
			ta, err := llamar(s)
			if err == nil || ta.Token != "" {
				t.Errorf("%s: error %v, token %q; quiero error y sin TA", nombre, err, string(ta.Token))
			}
			if errors.Is(err, dominio.ErrTAYaEmitido) || errors.Is(err, dominio.ErrHoraDesfasada) {
				t.Errorf("%s: no tiene que confundirse con un fault de WSAA: %v", nombre, err)
			}
			if err != nil && strings.Contains(err.Error(), tokenWS) {
				t.Errorf("%s: el error lleva el token", nombre)
			}
		}
	})
}

// RF-09: coe.notAuthorized y una clave dañada tienen mensaje propio.
func TestClienteWSAAErroresPropios_RF09(t *testing.T) {
	par := fiscaltest.Par(t, fiscaltest.CuitA, 200)
	tra, _ := dominio.ArmarTRA("wsfe", fiscaltest.Ahora)
	t.Run("no autorizado", func(t *testing.T) {
		s := nuevoServidor(t, texto(500, fault("ns1:coe.notAuthorized", "Computador no autorizado a acceder al servicio")))
		_, err := wsaa.NuevoCliente(s.URL).LoginCms(t.Context(), dominio.Credencial{CertPEM: par.CertPEM, ClavePEM: registro.Secreto(par.ClavePEM)}, "wsfe", tra)
		if !errors.Is(err, dominio.ErrCertificadoNoAutorizado) {
			t.Fatalf("error = %v; quiero ErrCertificadoNoAutorizado", err)
		}
	})
	t.Run("clave dañada", func(t *testing.T) {
		s := nuevoServidor(t, texto(200, ""))
		_, err := wsaa.NuevoCliente(s.URL).LoginCms(t.Context(), dominio.Credencial{CertPEM: par.CertPEM, ClavePEM: registro.Secreto("basura")}, "wsfe", tra)
		if !errors.Is(err, dominio.ErrCertificadoDanado) || s.pedidos.Load() != 0 {
			t.Fatalf("error = %v, pedidos %d; quiero ErrCertificadoDanado sin pedido", err, s.pedidos.Load())
		}
	})
}
