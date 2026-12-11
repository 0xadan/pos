// CP-23, RN-11, RN-10, RN-19, RNF-04, RNF-13 @PC-3 (T-PC3-02, tanda 2): adaptador real de WSFEv1
// contra un servidor httptest (nunca ARCA, ni homologación ni producción).
//
// Contrato fijado (el stub de cliente.go lo cumple sin lógica; lo implementa dev-backend):
//
//	wsfe.NuevoCliente(url) *Cliente; (*Cliente).ConTimeout(d) *Cliente (todas las operaciones)
//	dominio.WSFE: UltimoAutorizado, SolicitarCAE, ConsultarComprobante, CondicionesIVAReceptor.
//	RespuestaCAE.VenceCAE, ComprobanteARCA.VenceCAE/CbteFch: texto yyyymmdd tal como lo manda ARCA.
//	SolicitarCAE: valida antes de salir (0 requests); una sola request, sin reintentos ni redirecciones.
//	  Todo lo que no sea aprobado válido o rechazo seguro -> dominio.ErrResultadoIncierto.
//	  Sin ningún byte enviado -> dominio.ErrWSFENoDisponible. Lecturas: fallas -> ErrWSFENoDisponible.
//	Errors 600 -> ErrTARechazado; 601 -> ErrCUITNoIncluida (en cualquier operación).
//	Un rechazo seguro es *dominio.RechazoARCA (errors.As).
package wsfe_test

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"pos/backend/internal/fiscal/adaptadores/wsfe"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/registro"
)

const (
	nsFEV1   = "http://ar.gov.afip.dif.FEV1/"
	tokenWF  = "TOKEN-WSFE-centinela-1a2b"
	signWF   = "SIGN-WSFE-centinela-3c4d"
	cuitWF   = "20123456786"
	caeBueno = "63288001286615"
)

var auth = dominio.AuthWSFE{Token: tokenWF, Sign: signWF, CUIT: cuitWF}

var hoy = time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)

// Factura C de $1.500,00 a un DNI, número 8, condición IVA por defecto (5).
func solicitud() dominio.SolicitudCAE {
	return dominio.NuevaFacturaC(1, 8, hoy, 96, 30111222, 150000, 0)
}

type servidor struct {
	*httptest.Server
	pedidos atomic.Int32
	cuerpo  atomic.Value
	accion  atomic.Value
	ctype   atomic.Value
	metodo  atomic.Value
}

func nuevoServidor(t *testing.T, h http.HandlerFunc) *servidor {
	t.Helper()
	s := &servidor{}
	s.cuerpo.Store("")
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.pedidos.Add(1)
		b, _ := io.ReadAll(r.Body)
		s.cuerpo.Store(string(b))
		s.accion.Store(r.Header.Get("SOAPAction"))
		s.ctype.Store(r.Header.Get("Content-Type"))
		s.metodo.Store(r.Method)
		h(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *servidor) body() string { return s.cuerpo.Load().(string) }

func cliente(s *servidor) *wsfe.Cliente { return wsfe.NuevoCliente(s.URL).ConTimeout(2 * time.Second) }

func texto(status int, cuerpo string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, cuerpo)
	}
}

func sobre(cuerpo string) string {
	return `<?xml version="1.0" encoding="utf-8"?><soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">` +
		`<soap:Header><FEHeaderInfo xmlns="` + nsFEV1 + `"><Environment>homologacion</Environment></FEHeaderInfo></soap:Header>` +
		`<soap:Body>` + cuerpo + `</soap:Body></soap:Envelope>`
}

func fault(texto string) string {
	return `<?xml version="1.0" encoding="utf-8"?><soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body>` +
		`<soap:Fault><faultcode>soap:Server</faultcode><faultstring>` + texto + `</faultstring></soap:Fault></soap:Body></soap:Envelope>`
}

func errores(codigo int, msg string) string {
	return fmt.Sprintf(`<Errors><Err><Code>%d</Code><Msg>%s</Msg></Err></Errors>`, codigo, msg)
}

func observaciones(codigo int, msg string) string {
	return fmt.Sprintf(`<Observaciones><Obs><Code>%d</Code><Msg>%s</Msg></Obs></Observaciones>`, codigo, msg)
}

// caeResp arma una respuesta de FECAESolicitar; cada campo se pisa para armar los casos.
type caeResp struct {
	PtoVta, Tipo, Desde, Hasta, Res, ResCab, CAE, Vto, Obs, Errores string
}

func okResp() caeResp {
	return caeResp{PtoVta: "1", Tipo: "11", Desde: "8", Hasta: "8", Res: "A", CAE: caeBueno, Vto: "20261221"}
}

func (r caeResp) xml() string {
	resCab := r.Res
	if r.ResCab != "" {
		resCab = r.ResCab
	}
	det := ""
	if r.Errores == "" || r.Desde != "" {
		det = `<FeDetResp><FECAEDetResponse><Concepto>1</Concepto><DocTipo>96</DocTipo><DocNro>30111222</DocNro>` +
			`<CbteDesde>` + r.Desde + `</CbteDesde><CbteHasta>` + r.Hasta + `</CbteHasta><CbteFch>20261211</CbteFch>` +
			`<Resultado>` + r.Res + `</Resultado><CAE>` + r.CAE + `</CAE><CAEFchVto>` + r.Vto + `</CAEFchVto>` + r.Obs +
			`</FECAEDetResponse></FeDetResp>`
	}
	return sobre(`<FECAESolicitarResponse xmlns="` + nsFEV1 + `"><FECAESolicitarResult>` +
		`<FeCabResp><Cuit>` + cuitWF + `</Cuit><PtoVta>` + r.PtoVta + `</PtoVta><CbteTipo>` + r.Tipo + `</CbteTipo>` +
		`<FchProceso>20261211114927</FchProceso><CantReg>1</CantReg><Resultado>` + resCab + `</Resultado><Reproceso>N</Reproceso></FeCabResp>` +
		det + r.Errores + `</FECAESolicitarResult></FECAESolicitarResponse>`)
}

// soloErrores: respuesta con Errors a nivel resultado y sin FeDetResp.
func soloErrores(codigo int, msg string) string {
	return sobre(`<FECAESolicitarResponse xmlns="` + nsFEV1 + `"><FECAESolicitarResult>` + errores(codigo, msg) +
		`</FECAESolicitarResult></FECAESolicitarResponse>`)
}

// hijos devuelve "Nombre=texto" de los hijos directos del primer elemento <padre>.
func hijos(t *testing.T, doc, padre string) []string {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(doc))
	var pila, out []string
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatalf("el pedido no es XML bien formado (%v): %.300s", err, doc)
		}
		switch x := tok.(type) {
		case xml.StartElement:
			if n := len(pila); n > 0 && pila[n-1] == padre {
				out = append(out, x.Name.Local+"=")
			}
			pila = append(pila, x.Name.Local)
		case xml.EndElement:
			pila = pila[:len(pila)-1]
		case xml.CharData:
			if n := len(pila); n >= 2 && pila[n-2] == padre && len(out) > 0 {
				out[len(out)-1] += string(x)
			}
		}
	}
}

// elementos devuelve el espacio de nombres de cada elemento con ese nombre local.
func elementos(t *testing.T, doc, local string) []string {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(doc))
	var out []string
	for {
		tok, err := d.Token()
		if err != nil {
			return out
		}
		if x, ok := tok.(xml.StartElement); ok && x.Name.Local == local {
			out = append(out, x.Name.Space)
		}
	}
}

func igual(t *testing.T, que string, tengo, quiero []string) {
	t.Helper()
	if strings.Join(tengo, "|") != strings.Join(quiero, "|") {
		t.Errorf("%s:\n tengo  %v\n quiero %v", que, tengo, quiero)
	}
}

func esIncierto(err error) bool { return errors.Is(err, dominio.ErrResultadoIncierto) }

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

// CP-23, RN-11 @PC-3: el XML de FECAESolicitar sigue el orden del manual y lleva CondicionIVAReceptorId.
func TestFECAESolicitar_XML_CP23(t *testing.T) {
	s := nuevoServidor(t, texto(200, okResp().xml()))
	if _, err := cliente(s).SolicitarCAE(t.Context(), auth, solicitud()); err != nil {
		t.Fatalf("error: %v", err)
	}
	if s.pedidos.Load() != 1 {
		t.Fatalf("pedidos = %d; quiero 1", s.pedidos.Load())
	}
	if s.metodo.Load() != "POST" || s.accion.Load() != `"http://ar.gov.afip.dif.FEV1/FECAESolicitar"` ||
		!strings.HasPrefix(fmt.Sprint(s.ctype.Load()), "text/xml") {
		t.Errorf("método %v, SOAPAction %v, Content-Type %v", s.metodo.Load(), s.accion.Load(), s.ctype.Load())
	}
	doc := s.body()
	igual(t, "Auth", hijos(t, doc, "Auth"), []string{"Token=" + tokenWF, "Sign=" + signWF, "Cuit=" + cuitWF})
	igual(t, "FeCabReq", hijos(t, doc, "FeCabReq"), []string{"CantReg=1", "PtoVta=1", "CbteTipo=11"})
	igual(t, "FECAEDetRequest", hijos(t, doc, "FECAEDetRequest"), []string{
		"Concepto=1", "DocTipo=96", "DocNro=30111222", "CbteDesde=8", "CbteHasta=8", "CbteFch=20261211",
		"ImpTotal=1500.00", "ImpTotConc=0", "ImpNeto=1500.00", "ImpOpEx=0", "ImpTrib=0", "ImpIVA=0",
		"MonId=PES", "MonCotiz=1", "CondicionIVAReceptorId=5",
	})
	for _, n := range []string{"Iva", "CbtesAsoc", "FchServDesde"} {
		if len(elementos(t, doc, n)) != 0 {
			t.Errorf("Factura C de productos no lleva <%s>", n)
		}
	}
	for _, n := range []string{"FECAESolicitar", "FeCAEReq", "FECAEDetRequest", "CondicionIVAReceptorId"} {
		e := elementos(t, doc, n)
		if len(e) != 1 || e[0] != nsFEV1 {
			t.Errorf("<%s> en el namespace %v; quiero %s", n, e, nsFEV1)
		}
	}
}

// CP-23 @PC-3: sin condición IVA el pedido ni sale.
func TestFECAESolicitar_SinCondicion_NoSale_CP23(t *testing.T) {
	s := nuevoServidor(t, texto(200, okResp().xml()))
	sol := solicitud()
	sol.CondicionIVAReceptorId = 0
	_, err := cliente(s).SolicitarCAE(t.Context(), auth, sol)
	if !errors.Is(err, dominio.ErrFaltaCondicionIVA) {
		t.Errorf("error = %v; quiero ErrFaltaCondicionIVA", err)
	}
	if s.pedidos.Load() != 0 {
		t.Errorf("pedidos = %d; quiero 0 (CP-23: un pedido sin condición no sale)", s.pedidos.Load())
	}
}

// CP-23, RN-11, RN-19 @PC-3: aprobado, rechazos seguros y errores de TA.
func TestFECAESolicitar_Respuestas(t *testing.T) {
	conObs := okResp()
	conObs.Obs = observaciones(10237, "El importe supera al del comprobante asociado")
	r10016 := okResp()
	r10016.Res, r10016.CAE, r10016.Vto = "R", "", ""
	r10016.Obs = observaciones(10016, "CbteDesde 8 no coincide con el próximo a autorizar")
	r99999 := r10016
	r99999.Obs = observaciones(99999, "Código que no está en la lista cerrada")
	rFecha := r10016
	rFecha.Obs = observaciones(10016, "CbteFch anterior a la del último comprobante autorizado")

	t.Run("aprobado con CAE y vencimiento", func(t *testing.T) {
		s := nuevoServidor(t, texto(200, okResp().xml()))
		r, err := cliente(s).SolicitarCAE(t.Context(), auth, solicitud())
		if err != nil || r.CAE != caeBueno || r.VenceCAE != "20261221" {
			t.Errorf("CAE %q vence %q err %v; quiero %s / 20261221", r.CAE, r.VenceCAE, err, caeBueno)
		}
		if r.RequestXML == "" || r.ResponseXML == "" {
			t.Error("faltan RequestXML/ResponseXML para guardar")
		}
	})
	t.Run("aprobado con observación 10237 sigue aprobado", func(t *testing.T) {
		s := nuevoServidor(t, texto(200, conObs.xml()))
		r, err := cliente(s).SolicitarCAE(t.Context(), auth, solicitud())
		if err != nil || r.CAE != caeBueno || len(r.Observaciones) != 1 || r.Observaciones[0].Codigo != 10237 {
			t.Errorf("CAE %q obs %v err %v; quiero aprobado con la 10237", r.CAE, r.Observaciones, err)
		}
	})
	rechazos := []struct {
		nombre, cuerpo string
		codigo         int
	}{
		{"R por 10016 (número no es el próximo)", r10016.xml(), 10016},
		{"R por fecha anterior a la última (RN-19: comprobante viejo, no se emitió)", rFecha.xml(), 10016},
		{"R con código fuera de la lista cerrada es rechazo si la respuesta corresponde al pedido", r99999.xml(), 99999},
		{"Errors 10245 (falta condición IVA) es rechazo", soloErrores(10245, "Falta CondicionIVAReceptorId"), 10245},
	}
	for _, c := range rechazos {
		t.Run(c.nombre, func(t *testing.T) {
			s := nuevoServidor(t, texto(200, c.cuerpo))
			sol := solicitud()
			if strings.Contains(c.nombre, "RN-19") {
				sol.Fecha = hoy.AddDate(0, 0, -6) // más de 5 días corridos (RN-19)
			}
			r, err := cliente(s).SolicitarCAE(t.Context(), auth, sol)
			var rech *dominio.RechazoARCA
			if !errors.As(err, &rech) || !rech.Tiene(c.codigo) {
				t.Fatalf("error = %v; quiero *RechazoARCA con el %d", err, c.codigo)
			}
			if esIncierto(err) || r.CAE != "" {
				t.Errorf("un rechazo seguro no es incierto ni trae CAE (err %v, CAE %q)", err, r.CAE)
			}
			if strings.Contains(c.nombre, "RN-19") && len(elementos(t, s.body(), "CbteFch")) == 1 &&
				!strings.Contains(s.body(), "20261205") {
				t.Errorf("CbteFch debería informar la fecha de la solicitud (20261205): %.400s", s.body())
			}
		})
	}
	t.Run("Errors 600 es ErrTARechazado", func(t *testing.T) {
		s := nuevoServidor(t, texto(200, soloErrores(600, "ValidacionDeToken: No validaron las fechas")))
		if _, err := cliente(s).SolicitarCAE(t.Context(), auth, solicitud()); !errors.Is(err, dominio.ErrTARechazado) {
			t.Errorf("error = %v; quiero ErrTARechazado", err)
		}
	})
	t.Run("Errors 601 es ErrCUITNoIncluida", func(t *testing.T) {
		s := nuevoServidor(t, texto(200, soloErrores(601, "CUIT representada no incluida en Token")))
		if _, err := cliente(s).SolicitarCAE(t.Context(), auth, solicitud()); !errors.Is(err, dominio.ErrCUITNoIncluida) {
			t.Errorf("error = %v; quiero ErrCUITNoIncluida", err)
		}
	})
}

// RN-10, RNF-13 @PC-3: todo lo dudoso en SolicitarCAE es incierto (nunca reintenta, nunca sigue redirecciones).
func TestFECAESolicitar_Incierto_RN10(t *testing.T) {
	destino := nuevoServidor(t, texto(200, okResp().xml()))
	casos := []struct {
		nombre string
		h      func() http.HandlerFunc
	}{
		{"timeout tras enviar", func() http.HandlerFunc { return func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() } }},
		{"corte a mitad del cuerpo", func() http.HandlerFunc {
			return func(w http.ResponseWriter, _ *http.Request) {
				c, b, err := w.(http.Hijacker).Hijack()
				if err != nil {
					return
				}
				_, _ = b.WriteString("HTTP/1.1 200 OK\r\nContent-Type: text/xml\r\nContent-Length: 5000\r\n\r\n<soap:Envelope><soap:Body><FECAESol")
				_ = b.Flush()
				_ = c.Close()
			}
		}},
		{"HTTP 500 vacío", func() http.HandlerFunc { return texto(500, "") }},
		{"HTTP 503", func() http.HandlerFunc { return texto(503, "<html>mantenimiento</html>") }},
		{"HTTP 400", func() http.HandlerFunc { return texto(400, "mal pedido") }},
		{"HTTP 302 a otro host (no se sigue)", func() http.HandlerFunc {
			return func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, destino.URL, http.StatusFound) }
		}},
		{"fault SOAP con HTTP 500", func() http.HandlerFunc { return texto(500, fault("Server was unable to process request")) }},
		{"fault SOAP con HTTP 200", func() http.HandlerFunc { return texto(200, fault("otra cosa")) }},
		{"respuesta ilegible", func() http.HandlerFunc { return texto(200, "<html>no soy soap</html>") }},
		{"cuerpo vacío", func() http.HandlerFunc { return texto(200, "") }},
		{"Errors 500 (aplicación)", func() http.HandlerFunc { return texto(200, soloErrores(500, "Error interno de aplicación")) }},
		{"Errors 502 (base)", func() http.HandlerFunc { return texto(200, soloErrores(502, "Error de base")) }},
		{"Errors con código desconocido", func() http.HandlerFunc { return texto(200, soloErrores(10999, "algo nuevo")) }},
		{"Errors mezclado: 10016 más 500", func() http.HandlerFunc {
			return texto(200, sobre(`<FECAESolicitarResponse xmlns="`+nsFEV1+`"><FECAESolicitarResult><Errors>`+
				`<Err><Code>10016</Code><Msg>a</Msg></Err><Err><Code>500</Code><Msg>b</Msg></Err></Errors></FECAESolicitarResult></FECAESolicitarResponse>`))
		}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			antes := destino.pedidos.Load()
			s := nuevoServidor(t, c.h())
			cl := wsfe.NuevoCliente(s.URL).ConTimeout(300 * time.Millisecond)
			r, err := cl.SolicitarCAE(t.Context(), auth, solicitud())
			if !esIncierto(err) {
				t.Fatalf("error = %v; quiero ErrResultadoIncierto", err)
			}
			var rech *dominio.RechazoARCA
			if errors.As(err, &rech) || r.CAE != "" {
				t.Errorf("incierto no puede ser rechazo ni traer CAE (CAE %q)", r.CAE)
			}
			if s.pedidos.Load() != 1 {
				t.Errorf("pedidos = %d; quiero 1 (sin reintentos)", s.pedidos.Load())
			}
			if destino.pedidos.Load() != antes {
				t.Error("se siguió una redirección y se reenvió el pedido a otro host")
			}
		})
	}
}

// RN-10, RNF-13 @PC-3: una respuesta que no cuadra con lo pedido no se acepta.
func TestFECAESolicitar_NoCorresponde_Incierto(t *testing.T) {
	mut := func(f func(*caeResp)) string { r := okResp(); f(&r); return r.xml() }
	casos := []struct{ nombre, cuerpo string }{
		{"otro punto de venta", mut(func(r *caeResp) { r.PtoVta = "2" })},
		{"otro tipo de comprobante", mut(func(r *caeResp) { r.Tipo = "13" })},
		{"CbteDesde distinto", mut(func(r *caeResp) { r.Desde = "9" })},
		{"CbteHasta distinto", mut(func(r *caeResp) { r.Hasta = "9" })},
		{"CAE de 13 dígitos", mut(func(r *caeResp) { r.CAE = "6328800128661" })},
		{"CAE con letras", mut(func(r *caeResp) { r.CAE = "6328800128661X" })},
		{"CAEFchVto imposible (mes 13)", mut(func(r *caeResp) { r.Vto = "20261345" })},
		{"resultado de cabecera distinto del detalle", mut(func(r *caeResp) { r.ResCab = "R" })},
		{"Errors de la lista pero con detalle aprobado y CAE", mut(func(r *caeResp) { r.Errores = errores(10245, "x") })},
		{"CAEFchVto ilegible", mut(func(r *caeResp) { r.Vto = "21-12-2026" })},
		{"aprobado sin CAE", mut(func(r *caeResp) { r.CAE = "" })},
		{"rechazo de otro número", mut(func(r *caeResp) { r.Res, r.CAE, r.Vto, r.Desde, r.Hasta = "R", "", "", "9", "9" })},
		{"resultado desconocido", mut(func(r *caeResp) { r.Res = "P" })},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := nuevoServidor(t, texto(200, c.cuerpo))
			r, err := cliente(s).SolicitarCAE(t.Context(), auth, solicitud())
			if !esIncierto(err) || r.CAE != "" {
				t.Errorf("error = %v, CAE %q; quiero ErrResultadoIncierto sin CAE", err, r.CAE)
			}
		})
	}
}

// RN-10 @PC-3: sin ninguna conexión no salió nada, así que es seguro (no incierto).
func TestFECAESolicitar_SinConexion(t *testing.T) {
	s := nuevoServidor(t, texto(200, ""))
	url := s.URL
	s.Close()
	cl := wsfe.NuevoCliente(url).ConTimeout(time.Second)
	_, err := cl.SolicitarCAE(t.Context(), auth, solicitud())
	if !errors.Is(err, dominio.ErrWSFENoDisponible) || esIncierto(err) {
		t.Errorf("error = %v; quiero ErrWSFENoDisponible (y no incierto)", err)
	}
	if _, err := cl.UltimoAutorizado(t.Context(), auth, 1, 11); !errors.Is(err, dominio.ErrWSFENoDisponible) {
		t.Errorf("UltimoAutorizado: error = %v; quiero ErrWSFENoDisponible", err)
	}
}

func ultimoResp(nro string, extra string) string { return ultimoRespDe("1", "11", nro, extra) }

func ultimoRespDe(pv, tipo, nro, extra string) string {
	return sobre(`<FECompUltimoAutorizadoResponse xmlns="` + nsFEV1 + `"><FECompUltimoAutorizadoResult>` +
		`<PtoVta>` + pv + `</PtoVta><CbteTipo>` + tipo + `</CbteTipo><CbteNro>` + nro + `</CbteNro>` + extra +
		`</FECompUltimoAutorizadoResult></FECompUltimoAutorizadoResponse>`)
}

// CU-02, RN-10 @PC-3: último número autorizado; con Errors nunca devuelve 0.
func TestFECompUltimoAutorizado(t *testing.T) {
	casos := []struct {
		nombre string
		status int
		cuerpo string
		quiero int64
		error  error // nil = sin error; sentinela = ese; otro = cualquiera
		alguno bool
	}{
		{"hay comprobantes", 200, ultimoResp("7", ""), 7, nil, false},
		{"CbteNro=0 sin Errors es 0", 200, ultimoResp("0", ""), 0, nil, false},
		{"Errors 602 es error, no 0", 200, ultimoResp("0", errores(602, "Sin datos")), 0, nil, true},
		{"Errors 10016 es error, no 0", 200, ultimoResp("5", errores(10016, "x")), 0, nil, true},
		{"Errors 600", 200, ultimoResp("0", errores(600, "token")), 0, dominio.ErrTARechazado, true},
		{"Errors 601", 200, ultimoResp("0", errores(601, "cuit")), 0, dominio.ErrCUITNoIncluida, true},
		{"HTTP 500", 500, "", 0, dominio.ErrWSFENoDisponible, true},
		{"fault", 500, fault("boom"), 0, dominio.ErrWSFENoDisponible, true},
		{"ilegible", 200, "<html/>", 0, dominio.ErrWSFENoDisponible, true},
		{"otro punto de venta en la respuesta", 200, ultimoRespDe("2", "11", "7", ""), 0, dominio.ErrWSFENoDisponible, true},
		{"otro tipo de comprobante en la respuesta", 200, ultimoRespDe("1", "13", "7", ""), 0, dominio.ErrWSFENoDisponible, true},
		{"CbteNro no numérico", 200, ultimoResp("abc", ""), 0, dominio.ErrWSFENoDisponible, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := nuevoServidor(t, texto(c.status, c.cuerpo))
			n, err := cliente(s).UltimoAutorizado(t.Context(), auth, 1, 11)
			if c.alguno {
				if err == nil {
					t.Fatalf("sin error (devolvió %d); quiero un error", n)
				}
				if c.error != nil && !errors.Is(err, c.error) {
					t.Errorf("error = %v; quiero %v", err, c.error)
				}
				if esIncierto(err) {
					t.Errorf("las lecturas nunca devuelven incierto: %v", err)
				}
			} else if err != nil || n != c.quiero {
				t.Errorf("n=%d err=%v; quiero %d sin error", n, err, c.quiero)
			}
			if s.accion.Load() != `"http://ar.gov.afip.dif.FEV1/FECompUltimoAutorizado"` {
				t.Errorf("SOAPAction %v", s.accion.Load())
			}
			igual(t, "FECompUltimoAutorizado", hijos(t, s.body(), "FECompUltimoAutorizado"), []string{
				"Auth=", "PtoVta=1", "CbteTipo=11"})
		})
	}
}

func consultaResp(nro, pv, extra string) string {
	return sobre(`<FECompConsultarResponse xmlns="` + nsFEV1 + `"><FECompConsultarResult><ResultGet>` +
		`<Concepto>1</Concepto><DocTipo>96</DocTipo><DocNro>30111222</DocNro><CbteDesde>` + nro + `</CbteDesde><CbteHasta>` + nro + `</CbteHasta>` +
		`<CbteFch>20261211</CbteFch><ImpTotal>1500.00</ImpTotal><ImpNeto>1500.00</ImpNeto><MonId>PES</MonId><MonCotiz>1</MonCotiz>` +
		`<Resultado>A</Resultado><CodAutorizacion>` + caeBueno + `</CodAutorizacion><EmisionTipo>CAE</EmisionTipo><FchVto>20261221</FchVto>` +
		`<FchProceso>20261211114927</FchProceso><PtoVta>` + pv + `</PtoVta><CbteTipo>11</CbteTipo>` + extra +
		`</ResultGet></FECompConsultarResult></FECompConsultarResponse>`)
}

// CU-02, RN-10 @PC-3: consultar un comprobante; solo el 602 solo significa "no existe".
func TestFECompConsultar(t *testing.T) {
	sinDatos := sobre(`<FECompConsultarResponse xmlns="` + nsFEV1 + `"><FECompConsultarResult>` + errores(602, "No existen datos en nuestros registros") +
		`</FECompConsultarResult></FECompConsultarResponse>`)
	mezcla := sobre(`<FECompConsultarResponse xmlns="` + nsFEV1 + `"><FECompConsultarResult><Errors><Err><Code>602</Code><Msg>a</Msg></Err>` +
		`<Err><Code>500</Code><Msg>b</Msg></Err></Errors></FECompConsultarResult></FECompConsultarResponse>`)
	vacio := sobre(`<FECompConsultarResponse xmlns="` + nsFEV1 + `"><FECompConsultarResult><ResultGet/></FECompConsultarResult></FECompConsultarResponse>`)
	solo500 := sobre(`<FECompConsultarResponse xmlns="` + nsFEV1 + `"><FECompConsultarResult>` + errores(500, "interno") + `</FECompConsultarResult></FECompConsultarResponse>`)

	t.Run("existe: CAE, vencimiento, importe, documento y fecha", func(t *testing.T) {
		s := nuevoServidor(t, texto(200, consultaResp("8", "1", "")))
		c, ok, err := cliente(s).ConsultarComprobante(t.Context(), auth, 1, 11, 8)
		if err != nil || !ok {
			t.Fatalf("ok=%v err=%v", ok, err)
		}
		quiero := dominio.ComprobanteARCA{PtoVta: 1, CbteTipo: 11, Nro: 8, Resultado: "A", CAE: caeBueno, VenceCAE: "20261221",
			ImpTotalCentavos: 150000, DocTipo: 96, DocNro: 30111222, CbteFch: "20261211"}
		if fmt.Sprint(c) != fmt.Sprint(quiero) {
			t.Errorf("comprobante:\n tengo  %+v\n quiero %+v", c, quiero)
		}
		if s.accion.Load() != `"http://ar.gov.afip.dif.FEV1/FECompConsultar"` {
			t.Errorf("SOAPAction %v", s.accion.Load())
		}
		igual(t, "FeCompConsReq", hijos(t, s.body(), "FeCompConsReq"), []string{"CbteTipo=11", "CbteNro=8", "PtoVta=1"})
	})
	t.Run("solo 602: no existe, sin error", func(t *testing.T) {
		s := nuevoServidor(t, texto(200, sinDatos))
		c, ok, err := cliente(s).ConsultarComprobante(t.Context(), auth, 1, 11, 8)
		if err != nil || ok || c.CAE != "" {
			t.Errorf("ok=%v err=%v CAE=%q; quiero ok=false sin error", ok, err, c.CAE)
		}
	})
	errs := []struct{ nombre, cuerpo string }{
		{"602 más otro código", mezcla},
		{"ResultGet vacío", vacio},
		{"Errors 500", solo500},
		{"número distinto del pedido", consultaResp("9", "1", "")},
		{"punto de venta distinto del pedido", consultaResp("8", "2", "")},
		{"CbteDesde distinto del pedido", strings.Replace(consultaResp("8", "1", ""), "<CbteDesde>8<", "<CbteDesde>9<", 1)},
		{"CbteHasta distinto del pedido", strings.Replace(consultaResp("8", "1", ""), "<CbteHasta>8<", "<CbteHasta>9<", 1)},
		{"ilegible", "<html/>"},
	}
	for _, c := range errs {
		t.Run(c.nombre+": error", func(t *testing.T) {
			s := nuevoServidor(t, texto(200, c.cuerpo))
			cb, ok, err := cliente(s).ConsultarComprobante(t.Context(), auth, 1, 11, 8)
			if err == nil || ok || cb.CAE != "" || esIncierto(err) {
				t.Errorf("ok=%v err=%v CAE=%q; quiero error (no incierto) y nada que usar", ok, err, cb.CAE)
			}
		})
	}
	t.Run("Errors 600 es ErrTARechazado", func(t *testing.T) {
		s := nuevoServidor(t, texto(200, sobre(`<FECompConsultarResponse xmlns="`+nsFEV1+`"><FECompConsultarResult>`+errores(600, "t")+`</FECompConsultarResult></FECompConsultarResponse>`)))
		if _, _, err := cliente(s).ConsultarComprobante(t.Context(), auth, 1, 11, 8); !errors.Is(err, dominio.ErrTARechazado) {
			t.Errorf("error = %v; quiero ErrTARechazado", err)
		}
	})
}

// RN-11 @PC-3: lista de condiciones IVA del receptor para la clase C.
func TestFEParamGetCondicionIvaReceptor(t *testing.T) {
	lista := sobre(`<FEParamGetCondicionIvaReceptorResponse xmlns="` + nsFEV1 + `"><FEParamGetCondicionIvaReceptorResult><ResultGet>` +
		`<CondicionIvaReceptor><Id>1</Id><Desc>IVA Responsable Inscripto</Desc><Cmp_Clase>C</Cmp_Clase></CondicionIvaReceptor>` +
		`<CondicionIvaReceptor><Id>5</Id><Desc>Consumidor Final</Desc><Cmp_Clase>C</Cmp_Clase></CondicionIvaReceptor>` +
		`<CondicionIvaReceptor><Id>6</Id><Desc>Responsable Monotributo</Desc><Cmp_Clase>C</Cmp_Clase></CondicionIvaReceptor>` +
		`</ResultGet></FEParamGetCondicionIvaReceptorResult></FEParamGetCondicionIvaReceptorResponse>`)
	s := nuevoServidor(t, texto(200, lista))
	got, err := cliente(s).CondicionesIVAReceptor(t.Context(), auth, "C")
	if err != nil {
		t.Fatal(err)
	}
	quiero := []dominio.CondicionIVA{{ID: 1, Desc: "IVA Responsable Inscripto", Clase: "C"}, {ID: 5, Desc: "Consumidor Final", Clase: "C"}, {ID: 6, Desc: "Responsable Monotributo", Clase: "C"}}
	if fmt.Sprint(got) != fmt.Sprint(quiero) {
		t.Errorf("lista:\n tengo  %v\n quiero %v", got, quiero)
	}
	if s.accion.Load() != `"http://ar.gov.afip.dif.FEV1/FEParamGetCondicionIvaReceptor"` {
		t.Errorf("SOAPAction %v", s.accion.Load())
	}
	igual(t, "FEParamGetCondicionIvaReceptor", hijos(t, s.body(), "FEParamGetCondicionIvaReceptor"), []string{"Auth=", "ClaseCmp=C"})

	e := nuevoServidor(t, texto(200, sobre(`<FEParamGetCondicionIvaReceptorResponse xmlns="`+nsFEV1+`"><FEParamGetCondicionIvaReceptorResult>`+errores(10244, "ClaseCmp inválida")+`</FEParamGetCondicionIvaReceptorResult></FEParamGetCondicionIvaReceptorResponse>`)))
	if got, err := cliente(e).CondicionesIVAReceptor(t.Context(), auth, "Z"); err == nil || len(got) != 0 {
		t.Errorf("con Errors: lista %v err %v; quiero error y sin lista", got, err)
	}
}

// RNF-04 @PC-3: ni Token ni Sign aparecen en lo que el adaptador devuelve, en errores ni en logs.
func TestWSFE_SinTokenNiSign_RNF04(t *testing.T) {
	secretos := []string{tokenWF, signWF}
	limpio := func(t *testing.T, donde, v string) {
		t.Helper()
		for _, sc := range secretos {
			if strings.Contains(v, sc) {
				t.Errorf("%s lleva %q: %.200s", donde, sc, v)
			}
		}
	}
	eco := "Token " + tokenWF + " y Sign " + signWF + " no validan"

	t.Run("RequestXML y ResponseXML de un aprobado", func(t *testing.T) {
		logs := capturarLogs(t)
		r := okResp()
		r.Obs = observaciones(10236, eco)
		s := nuevoServidor(t, texto(200, r.xml()))
		resp, err := cliente(s).SolicitarCAE(t.Context(), auth, solicitud())
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(resp.RequestXML, "FECAESolicitar") || !strings.Contains(resp.ResponseXML, "FECAESolicitarResponse") {
			t.Fatalf("faltan los XML a guardar: %.100q / %.100q", resp.RequestXML, resp.ResponseXML)
		}
		limpio(t, "RequestXML", resp.RequestXML)
		limpio(t, "ResponseXML", resp.ResponseXML)
		for _, o := range resp.Observaciones {
			limpio(t, "Observación", o.Mensaje)
		}
		limpio(t, "logs", logs.String())
		if !strings.Contains(s.body(), tokenWF) {
			t.Error("el pedido real al servidor tiene que llevar el token (solo se tacha lo que se devuelve)")
		}
	})
	t.Run("fault que repite el token", func(t *testing.T) {
		logs := capturarLogs(t)
		s := nuevoServidor(t, texto(500, fault(eco)))
		_, err := cliente(s).SolicitarCAE(t.Context(), auth, solicitud())
		if !esIncierto(err) {
			t.Fatalf("error = %v; quiero incierto", err)
		}
		limpio(t, "Error()", fmt.Sprintf("%v | %+v | %s", err, err, errors.Unwrap(err)))
		limpio(t, "logs", logs.String())
	})
	t.Run("rechazo cuyo mensaje repite el token", func(t *testing.T) {
		r := okResp()
		r.Res, r.CAE, r.Vto = "R", "", ""
		r.Obs = observaciones(10016, eco)
		s := nuevoServidor(t, texto(200, r.xml()))
		_, err := cliente(s).SolicitarCAE(t.Context(), auth, solicitud())
		var rech *dominio.RechazoARCA
		if !errors.As(err, &rech) {
			t.Fatalf("error = %v; quiero rechazo", err)
		}
		limpio(t, "Error()", err.Error())
		for _, o := range rech.Observaciones {
			limpio(t, "Observación", o.Mensaje)
		}
	})
	t.Run("lectura con fault que repite el token", func(t *testing.T) {
		logs := capturarLogs(t)
		s := nuevoServidor(t, texto(500, fault(eco)))
		_, err := cliente(s).UltimoAutorizado(t.Context(), auth, 1, 11)
		if err == nil {
			t.Fatal("quiero un error")
		}
		limpio(t, "Error()", err.Error())
		limpio(t, "logs", logs.String())
		_, _, err = cliente(s).ConsultarComprobante(t.Context(), auth, 1, 11, 8)
		if err == nil {
			t.Fatal("quiero un error")
		}
		limpio(t, "Error() consultar", err.Error())
	})
}

// RN-10, RNF-04 @PC-3 (deuda T-PC3-02, T-PC3-03 tanda T2): SolicitarCAE devuelve RequestXML y ResponseXML
// también con rechazo o incierto (el emisor los guarda para auditar), siempre sin Token ni Sign.
func TestCliente_XMLEnRechazoEIncierto_RN10(t *testing.T) {
	r10016 := okResp()
	r10016.Res, r10016.CAE, r10016.Vto = "R", "", ""
	r10016.Obs = observaciones(10016, "CbteDesde 8 no coincide con el próximo a autorizar")
	casos := []struct {
		nombre       string
		h            http.HandlerFunc
		rechazo      bool
		hayRespuesta bool
	}{
		{"rechazo seguro 10016", texto(200, r10016.xml()), true, true},
		{"rechazo por Errors 10245", texto(200, soloErrores(10245, "Falta CondicionIVAReceptorId")), true, true},
		{"incierto por HTTP 500", texto(500, "<html>caído</html>"), false, true},
		{"incierto por fault SOAP", texto(200, fault("Server was unable to process request")), false, true},
		{"incierto por timeout (no hubo respuesta)", func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }, false, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := nuevoServidor(t, c.h)
			cl := wsfe.NuevoCliente(s.URL).ConTimeout(300 * time.Millisecond)
			r, err := cl.SolicitarCAE(t.Context(), auth, solicitud())
			var rech *dominio.RechazoARCA
			if c.rechazo != errors.As(err, &rech) || (!c.rechazo && !esIncierto(err)) {
				t.Fatalf("error = %v; quiero rechazo=%v o incierto", err, c.rechazo)
			}
			if !strings.Contains(r.RequestXML, "FECAESolicitar") || !strings.Contains(r.RequestXML, "<CbteDesde>8</CbteDesde>") {
				t.Errorf("RequestXML = %.200q; quiero el pedido enviado", r.RequestXML)
			}
			if c.hayRespuesta && r.ResponseXML == "" {
				t.Error("falta ResponseXML con respuesta recibida")
			}
			if !c.hayRespuesta && r.ResponseXML != "" {
				t.Errorf("ResponseXML = %.100q; sin respuesta tiene que quedar vacío", r.ResponseXML)
			}
			for _, x := range []string{r.RequestXML, r.ResponseXML} {
				if strings.Contains(x, tokenWF) || strings.Contains(x, signWF) {
					t.Fatalf("el XML guardado trae Token o Sign: %.200q", x)
				}
			}
			if r.CAE != "" {
				t.Errorf("sin aprobación no hay CAE (%q)", r.CAE)
			}
		})
	}
	t.Run("sin conexión (no salió ni un byte) no hay XML que guardar", func(t *testing.T) {
		s := nuevoServidor(t, texto(200, ""))
		url := s.URL
		s.Close()
		r, err := wsfe.NuevoCliente(url).ConTimeout(time.Second).SolicitarCAE(t.Context(), auth, solicitud())
		if !errors.Is(err, dominio.ErrWSFENoDisponible) || r.ResponseXML != "" {
			t.Errorf("error %v, ResponseXML %.50q; quiero ErrWSFENoDisponible sin respuesta", err, r.ResponseXML)
		}
	})
}

// RN-10 @PC-3 (deuda T-PC3-02): un solo http.Client por cliente; las llamadas seguidas reusan la conexión
// en vez de abrir un cliente y un pool nuevos en cada pedido.
func TestCliente_ReusaHTTPClient(t *testing.T) {
	var nuevas atomic.Int32
	s := &servidor{}
	s.cuerpo.Store("")
	s.Server = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.pedidos.Add(1)
		texto(200, okResp().xml())(w, r)
	}))
	s.Config.ConnState = func(_ net.Conn, e http.ConnState) {
		if e == http.StateNew {
			nuevas.Add(1)
		}
	}
	s.Start() // ConnState se asigna antes de iniciar: sin carrera
	t.Cleanup(s.Close)
	cl := cliente(s)
	for i := 0; i < 5; i++ {
		if _, err := cl.SolicitarCAE(t.Context(), auth, solicitud()); err != nil {
			t.Fatal(err)
		}
	}
	if n := nuevas.Load(); n != 1 {
		t.Errorf("conexiones abiertas = %d; quiero 1 para 5 pedidos con el mismo cliente", n)
	}
	if got := s.pedidos.Load(); got != 5 {
		t.Errorf("pedidos = %d; quiero 5", got)
	}
}
