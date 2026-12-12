// RF-09, RN-21, RNF-04 @PC-3 (T-PC3-01, tanda 2): API /api/fiscal/cuits con sesión y
// origen propio, PIN del Dueño y sin exponer certificado, clave, token ni sign.
//
// Contrato fijado (JSON; fechas UTC con db.Fecha; errores {"error":{"codigo","mensaje"}}):
//
//	fiscalhttp.Rutas(svc *servicio.Servicio, logger *slog.Logger) servidor.Registrador
//	GET  /api/fiscal/cuits                       -> 200 {"entorno":"falso","cuits":[{"cuit","razon_social","activo",
//	       "domicilio","inicio_actividades","iibb","punto_venta":int|null,"categoria",
//	       "certificado":{"estado","vence":string|null,"dias_restantes","huella"}}]}   (solo CUITs activos)
//	PUT  /api/fiscal/cuits/{cuit}                {domicilio,inicio_actividades,iibb,punto_venta,categoria,pin} -> 200 {"cuit":{...}}
//	POST /api/fiscal/cuits/{cuit}/certificado    {cert_pem,clave_pem,pin} -> 200 {"cuit":{...}}  (límite 64 KiB)
//	POST /api/fiscal/cuits/{cuit}/wsaa/probar    {} (sin PIN ni auditoría) -> 200 {"vence","entorno"}
//	Errores: 400 datos_invalidos/pin_formato, 403 pin_incorrecto, 404 no_existe, 409 pin_requerido/cuit_de_baja/
//	hora_desfasada/ta_ya_emitido/arca_no_disponible/certificado_rechazado.
package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	fiscalhttp "pos/backend/internal/fiscal/adaptadores/http"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

const (
	hostPropio = "example.com"
	tokenCaja  = "token-de-caja-pc"
)

var cajaPC = sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}

type verificadorSesion struct{}

func (verificadorSesion) Verificar(_ context.Context, tok registro.Secreto) (sesion.Dispositivo, error) {
	if tok == tokenCaja {
		return cajaPC, nil
	}
	return sesion.Dispositivo{}, sesion.ErrSinSesion
}

type api struct {
	*fiscaltest.Entorno
	h http.Handler
}

type respuesta struct {
	codigo int
	cuerpo []byte
	cab    http.Header
}

func nuevaAPI(t *testing.T) *api {
	t.Helper()
	e := fiscaltest.Nuevo(t)
	logger := slog.Default() // las capturas de slog de fiscaltest recogen todo
	mux := servidor.NuevoMux("v-prueba", fiscalhttp.Rutas(e.Svc, logger))
	return &api{Entorno: e, h: servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificadorSesion{}, mux, nil), nil)}
}

func (a *api) hacer(metodo, ruta, cuerpo string, sinCookie bool, cab map[string]string) respuesta {
	a.T.Helper()
	req := httptest.NewRequest(metodo, ruta, bytes.NewReader([]byte(cuerpo)))
	if cuerpo != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if !sinCookie {
		req.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: tokenCaja})
	}
	if metodo != "GET" {
		req.Header.Set("Origin", "http://"+hostPropio)
	}
	for k, v := range cab {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, req)
	if w.Body.Len() > 0 && w.Code != http.StatusMethodNotAllowed {
		if mt, _, _ := mime.ParseMediaType(w.Header().Get("Content-Type")); mt != "application/json" {
			a.T.Errorf("%s %s: Content-Type = %q; quiero application/json", metodo, ruta, w.Header().Get("Content-Type"))
		}
	}
	return respuesta{codigo: w.Code, cuerpo: w.Body.Bytes(), cab: w.Header()}
}

func (a *api) get(ruta string) respuesta  { return a.hacer("GET", ruta, "", false, nil) }
func (a *api) post(r, c string) respuesta { return a.hacer("POST", r, c, false, nil) }
func (a *api) put(r, c string) respuesta  { return a.hacer("PUT", r, c, false, nil) }

func (r respuesta) quiere(t *testing.T, status int) respuesta {
	t.Helper()
	if r.codigo != status {
		t.Fatalf("status = %d; quiero %d. Cuerpo: %s", r.codigo, status, r.cuerpo)
	}
	return r
}

func (r respuesta) codigoError(t *testing.T) string {
	t.Helper()
	var e struct {
		Error struct{ Codigo, Mensaje string } `json:"error"`
	}
	if err := json.Unmarshal(r.cuerpo, &e); err != nil {
		t.Fatalf("JSON de error inválido %s: %v", r.cuerpo, err)
	}
	if e.Error.Mensaje == "" {
		t.Errorf("error sin mensaje: %s", r.cuerpo)
	}
	return e.Error.Codigo
}

type cuitJSON struct {
	CUIT              string `json:"cuit"`
	Activo            bool   `json:"activo"`
	Domicilio         string `json:"domicilio"`
	InicioActividades string `json:"inicio_actividades"`
	IIBB              string `json:"iibb"`
	PuntoVenta        *int   `json:"punto_venta"`
	Categoria         string `json:"categoria"`
	Certificado       struct {
		Estado        string  `json:"estado"`
		Vence         *string `json:"vence"`
		DiasRestantes int     `json:"dias_restantes"`
		Huella        string  `json:"huella"`
	} `json:"certificado"`
}

func listar(t *testing.T, a *api) (string, []cuitJSON) {
	t.Helper()
	var l struct {
		Entorno string     `json:"entorno"`
		Cuits   []cuitJSON `json:"cuits"`
	}
	if err := json.Unmarshal(a.get("/api/fiscal/cuits").quiere(t, http.StatusOK).cuerpo, &l); err != nil {
		t.Fatal(err)
	}
	return l.Entorno, l.Cuits
}

func cuerpoDatos(pin string) string {
	return fmt.Sprintf(`{"domicilio":"Av. Siempre Viva 742","inicio_actividades":"2020-03-01","iibb":"901-123456-7","punto_venta":3,"categoria":"C","pin":%q}`, pin)
}

func cuerpoCert(cert, clave []byte, pin string) string {
	b, _ := json.Marshal(map[string]string{"cert_pem": string(cert), "clave_pem": string(clave), "pin": pin})
	return string(b)
}

const ruta = "/api/fiscal/cuits/" + fiscaltest.CuitA

// RF-09, RN-21: recorrido completo con PIN, alerta de vencimiento y prueba de conexión.
func TestAPIFiscalRecorrido_RF09_RN21(t *testing.T) {
	a := nuevaAPI(t)
	a.Sembrar(fiscaltest.CuitA, true)
	pin := string(fiscaltest.PIN)

	// Seguridad: sesión, origen y método.
	a.hacer("GET", "/api/fiscal/cuits", "", true, nil).quiere(t, http.StatusUnauthorized)
	a.hacer("PUT", ruta, cuerpoDatos(pin), false, map[string]string{"Origin": "http://evil.example"}).quiere(t, http.StatusForbidden)
	a.hacer("DELETE", ruta, "", false, nil).quiere(t, http.StatusMethodNotAllowed)

	entorno, lista := listar(t, a)
	if entorno != "falso" || len(lista) != 1 || lista[0].Certificado.Estado != "SIN_CERTIFICADO" || lista[0].Certificado.Vence != nil {
		t.Fatalf("lista inicial = %q %+v; quiero entorno falso y un CUIT SIN_CERTIFICADO", entorno, lista)
	}

	// Datos fiscales: PIN y validación.
	if c := a.put(ruta, cuerpoDatos("")).quiere(t, http.StatusConflict).codigoError(t); c != "pin_requerido" {
		t.Errorf("sin PIN = %s; quiero pin_requerido", c)
	}
	if c := a.put(ruta, cuerpoDatos("0000")).quiere(t, http.StatusForbidden).codigoError(t); c != "pin_incorrecto" {
		t.Errorf("PIN malo = %s; quiero pin_incorrecto", c)
	}
	if c := a.put(ruta, strings.Replace(cuerpoDatos(pin), `"C"`, `"Z"`, 1)).quiere(t, http.StatusBadRequest).codigoError(t); c != "datos_invalidos" {
		t.Errorf("categoría Z = %s; quiero datos_invalidos", c)
	}
	if c := a.put(ruta, strings.Replace(cuerpoDatos(pin), `"punto_venta":3`, `"punto_venta":100000`, 1)).quiere(t, http.StatusBadRequest).codigoError(t); c != "datos_invalidos" {
		t.Errorf("punto de venta 100000 = %s; quiero datos_invalidos", c)
	}
	a.put("/api/fiscal/cuits/30711111116", cuerpoDatos(pin)).quiere(t, http.StatusNotFound)
	a.put(ruta, cuerpoDatos(pin)).quiere(t, http.StatusOK)
	if _, l := listar(t, a); l[0].Domicilio != "Av. Siempre Viva 742" || l[0].PuntoVenta == nil || *l[0].PuntoVenta != 3 || l[0].Categoria != "C" || l[0].IIBB != "901-123456-7" {
		t.Errorf("datos guardados = %+v", l[0])
	}

	// Certificado: errores 400 claros y sin guardar.
	par := fiscaltest.Par(t, fiscaltest.CuitA, 29)
	conFrase := pemConFrase()
	otroCuit := fiscaltest.Par(t, fiscaltest.CuitB, 29)
	vencido := fiscaltest.Par(t, fiscaltest.CuitA, -1)
	for nombre, c := range map[string]string{
		"clave con frase":          cuerpoCert(par.CertPEM, conFrase, pin),
		"par que no coincide":      cuerpoCert(par.CertPEM, fiscaltest.Par(t, fiscaltest.CuitA, 29).ClavePEM, pin),
		"certificado de otro CUIT": cuerpoCert(otroCuit.CertPEM, otroCuit.ClavePEM, pin),
		"certificado vencido":      cuerpoCert(vencido.CertPEM, vencido.ClavePEM, pin),
		"no es PEM":                cuerpoCert([]byte("hola"), par.ClavePEM, pin),
	} {
		if cod := a.post(ruta+"/certificado", c).quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
			t.Errorf("%s: código %s; quiero datos_invalidos", nombre, cod)
		}
	}
	if n := a.Contar(`SELECT count(*) FROM cuit_monotributo WHERE cert_cifrado IS NOT NULL`); n != 0 {
		t.Fatalf("los rechazos guardaron %d certificados", n)
	}
	if c := a.post(ruta+"/certificado", cuerpoCert(par.CertPEM, par.ClavePEM, "")).quiere(t, http.StatusConflict).codigoError(t); c != "pin_requerido" {
		t.Errorf("certificado sin PIN = %s; quiero pin_requerido", c)
	}
	if c := a.post(ruta+"/certificado", cuerpoCert(par.CertPEM, par.ClavePEM, "0000")).quiere(t, http.StatusForbidden).codigoError(t); c != "pin_incorrecto" {
		t.Errorf("certificado con PIN malo = %s; quiero pin_incorrecto", c)
	}
	a.post(ruta+"/certificado", cuerpoCert(par.CertPEM, par.ClavePEM, pin)).quiere(t, http.StatusOK)

	_, l := listar(t, a)
	c := l[0].Certificado
	if c.Estado != "POR_VENCER" || c.DiasRestantes != 29 || c.Huella != par.Huella || c.Vence == nil || *c.Vence != db.Fecha(par.NotAfter) {
		t.Errorf("certificado = %+v; quiero POR_VENCER, 29 días, huella y vence %s", c, db.Fecha(par.NotAfter))
	}

	// Probar conexión: sin PIN, sin auditoría, devuelve vence y entorno.
	antes := a.Contar(`SELECT count(*) FROM log_auditoria`)
	r := a.post(ruta+"/wsaa/probar", "").quiere(t, http.StatusOK)
	var p map[string]string
	if err := json.Unmarshal(r.cuerpo, &p); err != nil {
		t.Fatal(err)
	}
	if p["entorno"] != "falso" || p["vence"] != "2026-12-12T03:00:00.000Z" || len(p) != 2 {
		t.Errorf("probar = %v; quiero {vence: 2026-12-12T03:00:00.000Z, entorno: falso}", p)
	}
	if a.WSAA.Llamadas() != 1 || a.Contar(`SELECT count(*) FROM log_auditoria`) != antes {
		t.Errorf("llamadas %d, auditoría %d -> %d; quiero 1 llamada y sin auditoría", a.WSAA.Llamadas(), antes, a.Contar(`SELECT count(*) FROM log_auditoria`))
	}

	// Los errores de WSAA llegan en palabras del usuario.
	a.WSAA.HoraDesfasada = true
	a.Reloj.Avanzar(13 * 60 * 60 * 1e9) // vence el TA guardado: pide otro
	rh := a.post(ruta+"/wsaa/probar", "").quiere(t, http.StatusConflict)
	if rh.codigoError(t) != "hora_desfasada" || !strings.Contains(string(rh.cuerpo), "NTP") {
		t.Errorf("hora desfasada = %s", rh.cuerpo)
	}
	a.post("/api/fiscal/cuits/30711111116/wsaa/probar", "").quiere(t, http.StatusNotFound)
}

// RF-09: un CUIT dado de baja no recibe certificado ni prueba conexión.
func TestAPICuitDeBajaRechazado_RF09(t *testing.T) {
	a := nuevaAPI(t)
	par := fiscaltest.Par(t, fiscaltest.CuitA, 200)
	a.Sembrar(fiscaltest.CuitA, true)
	a.GuardarPar(fiscaltest.CuitA, par)
	a.SQL(`UPDATE cuit_monotributo SET activo = 0, deleted_at = ? WHERE cuit = ?`, "2026-12-11T15:00:00.000Z", fiscaltest.CuitA)

	if c := a.post(ruta+"/wsaa/probar", "").quiere(t, http.StatusConflict).codigoError(t); c != "cuit_de_baja" {
		t.Errorf("probar = %s; quiero cuit_de_baja", c)
	}
	if c := a.post(ruta+"/certificado", cuerpoCert(par.CertPEM, par.ClavePEM, string(fiscaltest.PIN))).quiere(t, http.StatusConflict).codigoError(t); c != "cuit_de_baja" {
		t.Errorf("certificado = %s; quiero cuit_de_baja", c)
	}
	if a.WSAA.Llamadas() != 0 {
		t.Errorf("llamadas = %d; quiero 0", a.WSAA.Llamadas())
	}
	if _, l := listar(t, a); len(l) != 0 {
		t.Errorf("la lista incluye un CUIT dado de baja: %+v", l)
	}
}

func pemConFrase() []byte {
	return []byte("-----BEGIN RSA PRIV" + "ATE KEY-----\nProc-Type: 4,ENCRYPTED\nDEK-Info: AES-256-CBC,00112233445566778899AABBCCDDEEFF\n\n" +
		"SECRETO-CON-FRASE-aGVsbG8gd29ybGQgdGhpcyBpcyBub3QgYSByZWFsIGtleQ==\n-----END RSA PRIVATE KEY-----\n")
}

// RNF-04: ninguna respuesta ni log lleva PEM, token, sign, clave ni PIN; el cuerpo se limita a 64 KiB.
func TestAPIFiscalSinSecretos_RNF04(t *testing.T) {
	a := nuevaAPI(t)
	a.Sembrar(fiscaltest.CuitA, true)
	pin := string(fiscaltest.PIN)
	par := fiscaltest.Par(t, fiscaltest.CuitA, 200)
	lineaClave := strings.Split(string(par.ClavePEM), "\n")[1]
	lineaCert := strings.Split(string(par.CertPEM), "\n")[1]

	var cuerpos []respuesta
	cuerpos = append(cuerpos, a.post(ruta+"/certificado", cuerpoCert(par.CertPEM, pemConFrase(), pin)).quiere(t, http.StatusBadRequest))
	cuerpos = append(cuerpos, a.post(ruta+"/certificado", cuerpoCert(par.CertPEM, par.ClavePEM, pin)).quiere(t, http.StatusOK))
	cuerpos = append(cuerpos, a.get("/api/fiscal/cuits").quiere(t, http.StatusOK))
	cuerpos = append(cuerpos, a.put(ruta, cuerpoDatos(pin)).quiere(t, http.StatusOK))
	cuerpos = append(cuerpos, a.post(ruta+"/wsaa/probar", "").quiere(t, http.StatusOK))
	a.WSAA.Err = dominio.ErrWSAANoDisponible
	a.Reloj.Avanzar(13 * 60 * 60 * 1e9)
	cuerpos = append(cuerpos, a.post(ruta+"/wsaa/probar", "").quiere(t, http.StatusConflict))

	prohibidos := []string{"BEGIN", "PRIVATE KEY", lineaClave, lineaCert, "SECRETO-CON-FRASE", "falso-token", "falso-sign",
		"clave_pem", "cert_pem", "cert_cifrado", "clave_privada_cifrada", "ta_cifrado", `"token"`, `"sign"`}
	for i, r := range cuerpos {
		for _, p := range prohibidos {
			if strings.Contains(string(r.cuerpo), p) {
				t.Errorf("la respuesta %d expone %q: %.200s", i, p, r.cuerpo)
			}
		}
		if registro.PINEnSalida(string(r.cuerpo), pin) {
			t.Errorf("la respuesta %d expone el PIN", i)
		}
	}
	logs := a.Logs.String()
	for _, p := range append(prohibidos[:7:7], "falso-token") {
		if strings.Contains(logs, p) {
			t.Errorf("los logs llevan %q", p)
		}
	}
	if registro.PINEnSalida(logs, pin) {
		t.Error("los logs llevan el PIN")
	}

	// 64 KiB: un cuerpo más grande se rechaza con 400 y no queda en el log.
	grande := cuerpoCert(par.CertPEM, []byte(strings.Repeat("A", 70<<10)), pin)
	if c := a.post(ruta+"/certificado", grande).quiere(t, http.StatusBadRequest).codigoError(t); c != "datos_invalidos" {
		t.Errorf("cuerpo grande = %s; quiero datos_invalidos", c)
	}
	if strings.Contains(a.Logs.String(), "AAAAAAAAAAAAAAAAAAAA") {
		t.Error("el log lleva el contenido del cuerpo rechazado")
	}
}

// RF-09 (menor de T-PC3-01): un certificado guardado que ya venció da 409 certificado_vencido
// (no 400: el pedido está bien, falta cargar un certificado) y no llama a ARCA.
func TestProbarConexion_CertVencido409_RF09(t *testing.T) {
	a := nuevaAPI(t)
	a.ConCertificado(fiscaltest.CuitA)
	a.Reloj.Avanzar(201 * 24 * time.Hour)
	if c := a.post(ruta+"/wsaa/probar", "").quiere(t, http.StatusConflict).codigoError(t); c != "certificado_vencido" {
		t.Errorf("probar = %s; quiero certificado_vencido", c)
	}
	if a.WSAA.Llamadas() != 0 {
		t.Errorf("llamadas = %d; quiero 0", a.WSAA.Llamadas())
	}
}
