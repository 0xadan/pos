// Package wsfe es el adaptador real de WSFEv1 (SOAP 1.1 por net/http).
//
// SolicitarCAE nunca reintenta ni sigue redirecciones y es incierto por defecto (RN-10, RNF-13).
// Token y Sign viajan solo en el pedido real: no se guardan, ni se loguean, ni salen en errores.
package wsfe

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/dinero"
)

const (
	nsFEV1       = "http://ar.gov.afip.dif.FEV1/"
	nsSOAP       = "http://schemas.xmlsoap.org/soap/envelope/"
	maxRespuesta = 2 << 20 // 2 MiB: lo que pase de ahí se trunca y no parsea
	tachado      = "***"
)

// PlazoSolicitarCAE es el timeout de FECAESolicitar (T-PC3-06, RN-13, ADR 0043). La llamada a ARCA comparte worker
// con la impresión: se acota por debajo de la espera del CAE del ticket (10 s). Al vencer, el comprobante queda
// incierto y se resuelve con FECompConsultar antes de cualquier reintento (RN-10, ADR 0038/0039). Las demás
// operaciones siguen con el timeout general.
const PlazoSolicitarCAE = 8 * time.Second

// Cliente habla con WSFEv1.
type Cliente struct {
	url        string
	timeout    time.Duration
	timeoutCAE time.Duration // solo FECAESolicitar; el menor entre este y timeout rige
	http       *http.Client  // uno solo por cliente: reusa conexiones; sin redirecciones
}

var _ dominio.WSFE = (*Cliente)(nil)

// NuevoCliente arma el cliente contra url.
func NuevoCliente(url string) *Cliente {
	return &Cliente{url: url, timeout: 30 * time.Second, timeoutCAE: PlazoSolicitarCAE,
		http: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// ConTimeout cambia el timeout de todas las operaciones.
func (c *Cliente) ConTimeout(d time.Duration) *Cliente { c.timeout = d; return c }

// ConTimeoutCAE cambia el timeout de FECAESolicitar (por defecto PlazoSolicitarCAE). Rige el menor entre este y el
// general.
func (c *Cliente) ConTimeoutCAE(d time.Duration) *Cliente { c.timeoutCAE = d; return c }

// plazo es el timeout de una operación: FECAESolicitar usa el acotado; las demás, el general.
func (c *Cliente) plazo(op string) time.Duration {
	if op == "FECAESolicitar" && c.timeoutCAE < c.timeout {
		return c.timeoutCAE
	}
	return c.timeout
}

// --- transporte ---

type resultadoHTTP struct {
	estado int
	cuerpo []byte
}

// enviar hace UNA request. sinEnviar=true solo si no se llegó a abrir conexión (no salió ni un byte).
func (c *Cliente) enviar(ctx context.Context, op, cuerpo string) (res resultadoHTTP, sinEnviar bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, c.plazo(op))
	defer cancel()
	conectado := false
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{GotConn: func(httptrace.GotConnInfo) { conectado = true }})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, strings.NewReader(cuerpo))
	if err != nil {
		return res, true, err
	}
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	req.Header.Set("SOAPAction", `"`+nsFEV1+op+`"`)
	resp, err := c.http.Do(req)
	if err != nil {
		return res, !conectado, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxRespuesta))
	if err != nil {
		return res, false, err
	}
	return resultadoHTTP{estado: resp.StatusCode, cuerpo: b}, false, nil
}

// --- XML ---

func esc(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func armar(op, auth, cuerpo string) string {
	return `<?xml version="1.0" encoding="utf-8"?><soap:Envelope xmlns:soap="` + nsSOAP + `"><soap:Body><` + op + ` xmlns="` + nsFEV1 + `">` +
		auth + cuerpo + `</` + op + `></soap:Body></soap:Envelope>`
}

func authXML(a dominio.AuthWSFE, tachar bool) string {
	tok, sign := string(a.Token), string(a.Sign)
	if tachar {
		tok, sign = tachado, tachado
	}
	return `<Auth><Token>` + esc(tok) + `</Token><Sign>` + esc(sign) + `</Sign><Cuit>` + esc(a.CUIT) + `</Cuit></Auth>`
}

// limpiar tacha Token y Sign (crudos y escapados) de cualquier texto que salga del adaptador.
func limpiar(a dominio.AuthWSFE, s string) string {
	for _, sec := range []string{string(a.Token), string(a.Sign)} {
		if sec == "" {
			continue
		}
		s = strings.ReplaceAll(s, sec, tachado)
		s = strings.ReplaceAll(s, esc(sec), tachado)
	}
	return s
}

type nodo struct {
	nombre string
	texto  string
	hijos  []*nodo
}

func (n *nodo) hijo(nombre string) *nodo {
	if n == nil {
		return nil
	}
	for _, h := range n.hijos {
		if h.nombre == nombre {
			return h
		}
	}
	return nil
}

func (n *nodo) txt(nombre string) string {
	if h := n.hijo(nombre); h != nil {
		return strings.TrimSpace(h.texto)
	}
	return ""
}

func parsear(b []byte) (*nodo, error) {
	d := xml.NewDecoder(bytes.NewReader(b))
	raiz := &nodo{}
	pila := []*nodo{raiz}
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch x := tok.(type) {
		case xml.StartElement:
			n := &nodo{nombre: x.Name.Local}
			p := pila[len(pila)-1]
			p.hijos = append(p.hijos, n)
			pila = append(pila, n)
		case xml.EndElement:
			pila = pila[:len(pila)-1]
		case xml.CharData:
			pila[len(pila)-1].texto += string(x)
		}
	}
	if len(pila) != 1 || len(raiz.hijos) != 1 {
		return nil, errors.New("xml incompleto")
	}
	return raiz.hijos[0], nil
}

var errRespuesta = errors.New("respuesta inválida")

// resultado devuelve <opResult> del cuerpo de un 200 sin Fault.
func resultado(b []byte, op string) (*nodo, error) {
	env, err := parsear(b)
	if err != nil || env.nombre != "Envelope" {
		return nil, errRespuesta
	}
	body := env.hijo("Body")
	if body == nil || len(body.hijos) != 1 || body.hijo("Fault") != nil {
		return nil, errRespuesta
	}
	r := body.hijo(op + "Response").hijo(op + "Result")
	if r == nil {
		return nil, errRespuesta
	}
	return r, nil
}

func observacionesDe(a dominio.AuthWSFE, n *nodo, contenedor, item string) []dominio.Observacion {
	var out []dominio.Observacion
	for _, o := range n.hijo(contenedor).hijosDe(item) {
		cod, err := strconv.Atoi(o.txt("Code"))
		if err != nil {
			cod = 0
		}
		out = append(out, dominio.Observacion{Codigo: cod, Mensaje: limpiar(a, o.txt("Msg"))})
	}
	return out
}

func (n *nodo) hijosDe(nombre string) []*nodo {
	var out []*nodo
	if n == nil {
		return nil
	}
	for _, h := range n.hijos {
		if h.nombre == nombre {
			out = append(out, h)
		}
	}
	return out
}

// codigosErrors devuelve los códigos de <Errors>; ok=false si algún código no es numérico.
func codigosErrors(a dominio.AuthWSFE, r *nodo) (obs []dominio.Observacion, hay bool) {
	e := r.hijo("Errors")
	if e == nil {
		return nil, false
	}
	obs = observacionesDe(a, r, "Errors", "Err")
	return obs, true
}

func codigos(obs []dominio.Observacion) []int {
	out := make([]int, len(obs))
	for i, o := range obs {
		out[i] = o.Codigo
	}
	return out
}

func todos(obs []dominio.Observacion, codigo int) bool {
	if len(obs) == 0 {
		return false
	}
	for _, o := range obs {
		if o.Codigo != codigo {
			return false
		}
	}
	return true
}

// errorTA mapea 600/601; nil si no corresponde.
func errorTA(obs []dominio.Observacion) error {
	switch {
	case todos(obs, 600):
		return dominio.ErrTARechazado
	case todos(obs, 601):
		return dominio.ErrCUITNoIncluida
	}
	return nil
}

// lectura hace una operación de solo lectura; toda falla es ErrWSFENoDisponible (nunca incierto).
func (c *Cliente) lectura(ctx context.Context, auth dominio.AuthWSFE, op, cuerpo string) (*nodo, []dominio.Observacion, error) {
	res, _, err := c.enviar(ctx, op, armar(op, authXML(auth, false), cuerpo))
	if err != nil || res.estado != http.StatusOK {
		return nil, nil, dominio.ErrWSFENoDisponible
	}
	r, err := resultado(res.cuerpo, op)
	if err != nil {
		return nil, nil, dominio.ErrWSFENoDisponible
	}
	obs, hay := codigosErrors(auth, r)
	if hay {
		if e := errorTA(obs); e != nil {
			return nil, obs, e
		}
		return nil, obs, nil
	}
	return r, nil, nil
}

func noDisponible(obs []dominio.Observacion) error {
	return fmt.Errorf("%w (código %v)", dominio.ErrWSFENoDisponible, codigos(obs))
}

// UltimoAutorizado devuelve el último número autorizado; con Errors nunca devuelve 0.
func (c *Cliente) UltimoAutorizado(ctx context.Context, auth dominio.AuthWSFE, ptoVta, cbteTipo int) (int64, error) {
	cuerpo := `<PtoVta>` + strconv.Itoa(ptoVta) + `</PtoVta><CbteTipo>` + strconv.Itoa(cbteTipo) + `</CbteTipo>`
	r, obs, err := c.lectura(ctx, auth, "FECompUltimoAutorizado", cuerpo)
	if err != nil {
		return 0, err
	}
	if r == nil {
		return 0, noDisponible(obs)
	}
	n, err := strconv.ParseInt(r.txt("CbteNro"), 10, 64)
	if err != nil || n < 0 || r.txt("PtoVta") != strconv.Itoa(ptoVta) || r.txt("CbteTipo") != strconv.Itoa(cbteTipo) {
		return 0, dominio.ErrWSFENoDisponible
	}
	return n, nil
}

// ConsultarComprobante consulta FECompConsultar; solo un 602 solo significa "no existe".
func (c *Cliente) ConsultarComprobante(ctx context.Context, auth dominio.AuthWSFE, ptoVta, cbteTipo int, nro int64) (dominio.ComprobanteARCA, bool, error) {
	var cero dominio.ComprobanteARCA
	cuerpo := `<FeCompConsReq><CbteTipo>` + strconv.Itoa(cbteTipo) + `</CbteTipo><CbteNro>` + strconv.FormatInt(nro, 10) +
		`</CbteNro><PtoVta>` + strconv.Itoa(ptoVta) + `</PtoVta></FeCompConsReq>`
	r, obs, err := c.lectura(ctx, auth, "FECompConsultar", cuerpo)
	if err != nil {
		return cero, false, err
	}
	if r == nil {
		if todos(obs, 602) {
			return cero, false, nil
		}
		return cero, false, noDisponible(obs)
	}
	g := r.hijo("ResultGet")
	if g == nil || len(g.hijos) == 0 {
		return cero, false, dominio.ErrWSFENoDisponible
	}
	pv, e1 := strconv.Atoi(g.txt("PtoVta"))
	tipo, e2 := strconv.Atoi(g.txt("CbteTipo"))
	desde, e3 := strconv.ParseInt(g.txt("CbteDesde"), 10, 64)
	hasta, e4 := strconv.ParseInt(g.txt("CbteHasta"), 10, 64)
	imp, e5 := dinero.ParsearPuntoExacto(g.txt("ImpTotal"))
	docTipo, e6 := strconv.Atoi(g.txt("DocTipo"))
	docNro, e7 := strconv.ParseInt(g.txt("DocNro"), 10, 64)
	if err := errors.Join(e1, e2, e3, e4, e5, e6, e7); err != nil ||
		pv != ptoVta || tipo != cbteTipo || desde != nro || hasta != nro {
		return cero, false, dominio.ErrWSFENoDisponible
	}
	return dominio.ComprobanteARCA{
		PtoVta: pv, CbteTipo: tipo, Nro: nro, Resultado: g.txt("Resultado"), CAE: g.txt("CodAutorizacion"),
		VenceCAE: g.txt("FchVto"), ImpTotalCentavos: imp, DocTipo: docTipo, DocNro: docNro, CbteFch: g.txt("CbteFch"),
		Observaciones: observacionesDe(auth, g, "Observaciones", "Obs"),
		Asociados:     asociadosDe(g),
	}, true, nil
}

// cbtesAsocXML arma <CbtesAsoc> (va después de CondicionIVAReceptorId, como en el WSDL); vacío si no hay asociado.
func cbtesAsocXML(a *dominio.CbteAsoc) string {
	if a == nil {
		return ""
	}
	x := `<CbtesAsoc><CbteAsoc><Tipo>` + strconv.Itoa(a.Tipo) + `</Tipo><PtoVta>` + strconv.Itoa(a.PtoVta) + `</PtoVta><Nro>` +
		strconv.FormatInt(a.Nro, 10) + `</Nro><Cuit>` + esc(a.Cuit) + `</Cuit>`
	if a.CbteFch != "" {
		x += `<CbteFch>` + esc(a.CbteFch) + `</CbteFch>`
	}
	return x + `</CbteAsoc></CbtesAsoc>`
}

// asociadosDe lee los CbteAsoc del ResultGet; los que no se pueden leer se omiten.
func asociadosDe(g *nodo) []dominio.CbteAsoc {
	var out []dominio.CbteAsoc
	for _, n := range g.hijo("CbtesAsoc").hijosDe("CbteAsoc") {
		tipo, e1 := strconv.Atoi(n.txt("Tipo"))
		pv, e2 := strconv.Atoi(n.txt("PtoVta"))
		nro, e3 := strconv.ParseInt(n.txt("Nro"), 10, 64)
		if errors.Join(e1, e2, e3) != nil {
			continue
		}
		out = append(out, dominio.CbteAsoc{Tipo: tipo, PtoVta: pv, Nro: nro, Cuit: n.txt("Cuit"), CbteFch: n.txt("CbteFch")})
	}
	return out
}

// CondicionesIVAReceptor lista las condiciones IVA del receptor para una clase de comprobante.
func (c *Cliente) CondicionesIVAReceptor(ctx context.Context, auth dominio.AuthWSFE, clase string) ([]dominio.CondicionIVA, error) {
	r, obs, err := c.lectura(ctx, auth, "FEParamGetCondicionIvaReceptor", `<ClaseCmp>`+esc(clase)+`</ClaseCmp>`)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, noDisponible(obs)
	}
	var out []dominio.CondicionIVA
	for _, n := range r.hijo("ResultGet").hijosDe("CondicionIvaReceptor") {
		id, err := strconv.Atoi(n.txt("Id"))
		if err != nil {
			return nil, dominio.ErrWSFENoDisponible
		}
		out = append(out, dominio.CondicionIVA{ID: id, Desc: n.txt("Desc"), Clase: n.txt("Cmp_Clase")})
	}
	return out, nil
}

// SolicitarCAE pide el CAE con una sola request. Todo lo que no sea aprobado válido
// o rechazo seguro es ErrResultadoIncierto; si no salió ningún byte, ErrWSFENoDisponible.
func (c *Cliente) SolicitarCAE(ctx context.Context, auth dominio.AuthWSFE, s dominio.SolicitudCAE) (dominio.RespuestaCAE, error) {
	var cero dominio.RespuestaCAE
	if err := s.Validar(); err != nil {
		return cero, err
	}
	imp := dinero.FormatearPunto(s.ImpTotalCentavos)
	cuerpo := `<FeCAEReq><FeCabReq><CantReg>1</CantReg><PtoVta>` + strconv.Itoa(s.PtoVta) + `</PtoVta><CbteTipo>` + strconv.Itoa(s.CbteTipo) +
		`</CbteTipo></FeCabReq><FeDetReq><FECAEDetRequest><Concepto>` + strconv.Itoa(s.Concepto) + `</Concepto><DocTipo>` + strconv.Itoa(s.DocTipo) +
		`</DocTipo><DocNro>` + strconv.FormatInt(s.DocNro, 10) + `</DocNro><CbteDesde>` + strconv.FormatInt(s.Nro, 10) +
		`</CbteDesde><CbteHasta>` + strconv.FormatInt(s.Nro, 10) + `</CbteHasta><CbteFch>` + dominio.FechaCbte(s.Fecha) +
		`</CbteFch><ImpTotal>` + imp + `</ImpTotal><ImpTotConc>0</ImpTotConc><ImpNeto>` + imp + `</ImpNeto><ImpOpEx>0</ImpOpEx>` +
		`<ImpTrib>0</ImpTrib><ImpIVA>0</ImpIVA><MonId>PES</MonId><MonCotiz>1</MonCotiz><CondicionIVAReceptorId>` +
		strconv.Itoa(s.CondicionIVAReceptorId) + `</CondicionIVAReceptorId>` + cbtesAsocXML(s.Asociado) + `</FECAEDetRequest></FeDetReq></FeCAEReq>`
	const op = "FECAESolicitar"
	pedido := armar(op, authXML(auth, true), cuerpo)
	res, sinEnviar, err := c.enviar(ctx, op, armar(op, authXML(auth, false), cuerpo))
	if err != nil {
		if sinEnviar {
			return cero, dominio.ErrWSFENoDisponible
		}
		// Salió el pedido y no hubo respuesta: se guarda lo enviado (sin Token ni Sign).
		return dominio.RespuestaCAE{RequestXML: pedido}, dominio.ErrResultadoIncierto
	}
	parcial := dominio.RespuestaCAE{RequestXML: pedido, ResponseXML: limpiar(auth, string(res.cuerpo))}
	if res.estado != http.StatusOK {
		return parcial, dominio.ErrResultadoIncierto
	}
	r, err := resultado(res.cuerpo, op)
	if err != nil {
		return parcial, dominio.ErrResultadoIncierto
	}
	if errs, hay := codigosErrors(auth, r); hay {
		if e := errorTA(errs); e != nil {
			return parcial, e
		}
		// Errors junto con un detalle (aunque sea aprobado) es contradictorio: incierto.
		if r.hijo("FeDetResp") == nil && dominio.EsRechazoSeguro(codigos(errs)) {
			return parcial, &dominio.RechazoARCA{Observaciones: errs}
		}
		return parcial, dominio.ErrResultadoIncierto
	}
	cab, det := r.hijo("FeCabResp"), r.hijo("FeDetResp").hijo("FECAEDetResponse")
	nro := strconv.FormatInt(s.Nro, 10)
	if cab == nil || det == nil || cab.txt("PtoVta") != strconv.Itoa(s.PtoVta) || cab.txt("CbteTipo") != strconv.Itoa(s.CbteTipo) ||
		det.txt("CbteDesde") != nro || det.txt("CbteHasta") != nro || cab.txt("Resultado") != det.txt("Resultado") {
		return parcial, dominio.ErrResultadoIncierto
	}
	obs := observacionesDe(auth, det, "Observaciones", "Obs")
	switch det.txt("Resultado") {
	case "A":
		cae, vto := det.txt("CAE"), det.txt("CAEFchVto")
		if !soloDigitos(cae, 14) || !soloDigitos(vto, 8) {
			return parcial, dominio.ErrResultadoIncierto
		}
		if _, err := time.Parse("20060102", vto); err != nil {
			return parcial, dominio.ErrResultadoIncierto
		}
		parcial.CAE, parcial.VenceCAE, parcial.Observaciones = cae, vto, obs
		return parcial, nil
	case "R":
		// La respuesta corresponde al pedido (ya validado arriba): R es siempre rechazo,
		// aunque los códigos no estén en la lista cerrada.
		return parcial, &dominio.RechazoARCA{Observaciones: obs}
	}
	return parcial, dominio.ErrResultadoIncierto
}

func soloDigitos(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// URLs de WSFEv1 por entorno (solo las usa el binario real, nunca las pruebas).
const (
	URLHomologacion = "https://wswhomo.afip.gov.ar/wsfev1/service.asmx"
	URLProduccion   = "https://servicios1.afip.gov.ar/wsfev1/service.asmx"
)
