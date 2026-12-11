// RF-07, RNF-04, RN-21 (T-PC2-02, tanda 3): API de conexión con Mercado Pago.
//
// Contrato (rutas bajo /api/cuentas-cobro/{id}, con sesión y origen propio):
//
//	POST mp           {"token","pin"}                        -> 200 {"cuenta","avisos":[]}
//	POST mp/verificar {}                 (sin PIN)           -> 200 {"cuenta","avisos":[]}
//	GET  mp/sucursales                   (sin PIN)           -> 200 {"sucursales":[{"id","nombre"}]}
//	GET  mp/cajas                        (sin PIN)           -> 200 {"cajas":[{"external_id","nombre","sucursal_id","modo"}]}
//	PUT  mp/caja      {"sucursal_id","external_pos_id","pin"} -> 200 {"cuenta","avisos":[]}
//	GET  mp/terminales                   (sin PIN)           -> 200 {"terminales":[{"id","sucursal_id","modo"}]}
//	PUT  mp/terminal  {"terminal_id","pin"}                  -> 200 {"cuenta"}
//	POST mp/quitar    {"pin"}                                -> 200 {"cuenta"}
//
// La cuenta suma mp_user_id, mp_store_id, mp_external_pos_id (string|null) y
// tiene_token (bool). "avisos" es siempre un arreglo, nunca null.
// Errores: 400 datos_invalidos/pin_formato, 403 pin_incorrecto, 404 no_existe,
// 409 pin_requerido/mp_token_rechazado/no_disponible.
package http_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"pos/backend/internal/pagos/adaptadores/falso"
	pagossqlite "pos/backend/internal/pagos/adaptadores/sqlite"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
)

const tokenMP = "TEST-centinela-http-71c2"

// mpCortable es el falso con la posibilidad de quedarse sin internet.
type mpCortable struct {
	*falso.CuentasMP
	cortado bool
}

func (m *mpCortable) VerificarToken(ctx context.Context, t registro.Secreto) (dominio.UsuarioMP, error) {
	if m.cortado {
		return dominio.UsuarioMP{}, dominio.ErrMPSinConexion
	}
	return m.CuentasMP.VerificarToken(ctx, t)
}

func (m *mpCortable) ListarTerminales(ctx context.Context, t registro.Secreto) ([]dominio.TerminalMP, error) {
	if m.cortado {
		return nil, dominio.ErrMPSinConexion
	}
	return m.CuentasMP.ListarTerminales(ctx, t)
}

type cuentaMPJSON struct {
	ID              int64   `json:"id"`
	Tipo            string  `json:"tipo"`
	Nombre          string  `json:"nombre"`
	MPUserID        *string `json:"mp_user_id"`
	MPStoreID       *string `json:"mp_store_id"`
	MPExternalPosID *string `json:"mp_external_pos_id"`
	TerminalID      *string `json:"terminal_id"`
	TieneToken      *bool   `json:"tiene_token"`
}

type resultadoMPJSON struct {
	Cuenta cuentaMPJSON `json:"cuenta"`
	Avisos []string     `json:"avisos"`
}

func decodificar[T any](t *testing.T, r respuesta) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(r.cuerpo, &v); err != nil {
		t.Fatalf("JSON inválido %s: %v", r.cuerpo, err)
	}
	return v
}

func nuevaAPIMP(t *testing.T) (a *apiPagos, mp *mpCortable, cuenta string) {
	t.Helper()
	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	mp = &mpCortable{CuentasMP: falso.NuevaCuentasMP()}
	a = nuevaAPIPagos(t, func(s *servicio.Servicio, r *pagossqlite.Repositorio) {
		r.ConCifrador(cif)
		s.ConMercadoPago(mp)
	})
	a.post("/api/cuits", fmt.Sprintf(`{"cuit":%q,"razon_social":"Almacén","pin":%q}`, cuitValido, pinPrueba)).quiere(t, http.StatusCreated)
	r := a.post("/api/cuentas-cobro", cuerpoCuenta("MANUAL", "MP Mostrador", "")).quiere(t, http.StatusCreated)
	return a, mp, fmt.Sprintf("/api/cuentas-cobro/%d", decodificar[resultadoMPJSON](t, r).Cuenta.ID)
}

func cuerpoCuenta(tipo, nombre, extra string) string {
	return fmt.Sprintf(`{"cuit":%q,"tipo":%q,"nombre":%q,"admite_transferencia":true,"admite_qr":true,"pin":%q%s}`,
		cuitValido, tipo, nombre, pinPrueba, extra)
}

func conectar(token, pin string) string { return fmt.Sprintf(`{"token":%q,"pin":%q}`, token, pin) }

func texto(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

// sinSecretos revisa que ni el token ni el PIN ni la columna cifrada salgan.
func sinSecretos(t *testing.T, a *apiPagos, cuerpos ...respuesta) {
	t.Helper()
	for _, r := range cuerpos {
		s := string(r.cuerpo)
		if strings.Contains(s, "centinela") || strings.Contains(s, "token_cifrado") || strings.Contains(s, pinPrueba) {
			t.Errorf("la respuesta expone un secreto: %s", s)
		}
	}
	if s := a.logBuf.String(); strings.Contains(s, "centinela") {
		t.Errorf("el token aparece en los logs: %s", s)
	}
}

// RF-07, RNF-04, RN-21: recorrido completo por las seis rutas.
func TestMP_Recorrido_RF07(t *testing.T) {
	a, _, cuenta := nuevaAPIMP(t)

	antes := a.get("/api/cuentas-cobro").quiere(t, http.StatusOK)
	for _, campo := range []string{`"mp_user_id":null`, `"mp_store_id":null`, `"mp_external_pos_id":null`, `"tiene_token":false`} {
		if !strings.Contains(string(antes.cuerpo), campo) {
			t.Errorf("listado sin %s: %s", campo, antes.cuerpo)
		}
	}

	con := a.post(cuenta+"/mp", conectar(tokenMP, pinPrueba)).quiere(t, http.StatusOK)
	res := decodificar[resultadoMPJSON](t, con)
	if res.Cuenta.Tipo != "MP" || texto(res.Cuenta.MPUserID) != "100001" || res.Cuenta.TieneToken == nil || !*res.Cuenta.TieneToken {
		t.Errorf("conectar = %s", con.cuerpo)
	}
	if !slices.Equal(res.Avisos, []string{"sin_caja"}) {
		t.Errorf("avisos = %v; quiero [sin_caja]", res.Avisos)
	}

	ver := a.post(cuenta+"/mp/verificar", `{}`).quiere(t, http.StatusOK)
	suc := a.get(cuenta+"/mp/sucursales").quiere(t, http.StatusOK)
	if !strings.Contains(string(suc.cuerpo), `{"id":"S1","nombre":"Almacén"}`) {
		t.Errorf("sucursales = %s", suc.cuerpo)
	}
	caj := a.get(cuenta+"/mp/cajas").quiere(t, http.StatusOK)
	if !strings.Contains(string(caj.cuerpo), `{"external_id":"CAJA1","nombre":"Caja 1","sucursal_id":"S1","modo":"pdv"}`) {
		t.Errorf("cajas = %s", caj.cuerpo)
	}

	ele := a.put(cuenta+"/mp/caja", fmt.Sprintf(`{"sucursal_id":"S1","external_pos_id":"CAJA1","pin":%q}`, pinPrueba)).quiere(t, http.StatusOK)
	res = decodificar[resultadoMPJSON](t, ele)
	if texto(res.Cuenta.MPStoreID) != "S1" || texto(res.Cuenta.MPExternalPosID) != "CAJA1" {
		t.Errorf("elegir caja = %s", ele.cuerpo)
	}
	if !strings.Contains(string(ele.cuerpo), `"avisos":[]`) {
		t.Errorf("sin avisos tiene que ser []: %s", ele.cuerpo)
	}

	qui := a.post(cuenta+"/mp/quitar", fmt.Sprintf(`{"pin":%q}`, pinPrueba)).quiere(t, http.StatusOK)
	res = decodificar[resultadoMPJSON](t, qui)
	if res.Cuenta.Tipo != "MANUAL" || res.Cuenta.TieneToken == nil || *res.Cuenta.TieneToken ||
		res.Cuenta.MPStoreID != nil || res.Cuenta.MPExternalPosID != nil || texto(res.Cuenta.MPUserID) != "100001" {
		t.Errorf("quitar = %s", qui.cuerpo)
	}

	sinSecretos(t, a, con, ver, suc, caj, ele, qui, a.get("/api/cuentas-cobro"))
}

type pedidoMP struct{ metodo, sufijo, cuerpo string }

func pedidosMP() []pedidoMP {
	return []pedidoMP{
		{"POST", "/mp", conectar(tokenMP, pinPrueba)},
		{"POST", "/mp/verificar", `{}`},
		{"GET", "/mp/sucursales", ""},
		{"GET", "/mp/cajas", ""},
		{"PUT", "/mp/caja", fmt.Sprintf(`{"sucursal_id":"S1","external_pos_id":"CAJA1","pin":%q}`, pinPrueba)},
		{"GET", "/mp/terminales", ""},
		{"PUT", "/mp/terminal", fmt.Sprintf(`{"terminal_id":"TERM-1","pin":%q}`, pinPrueba)},
		{"POST", "/mp/quitar", fmt.Sprintf(`{"pin":%q}`, pinPrueba)},
	}
}

// RNF-04: todas exigen sesión y las que escriben, origen propio.
func TestMP_SesionYOrigen_RNF04(t *testing.T) {
	a, _, cuenta := nuevaAPIMP(t)
	a.post(cuenta+"/mp", conectar(tokenMP, pinPrueba)).quiere(t, http.StatusOK)
	for _, p := range pedidosMP() {
		t.Run(p.metodo+" "+p.sufijo, func(t *testing.T) {
			a.hacer(p.metodo, cuenta+p.sufijo, p.cuerpo, true, nil).quiere(t, http.StatusUnauthorized)
			if p.metodo != "GET" {
				a.hacer(p.metodo, cuenta+p.sufijo, p.cuerpo, false, map[string]string{"Origin": "http://otro.example"}).
					quiere(t, http.StatusForbidden)
			}
		})
	}
}

// RF-07, RN-21: códigos y mensajes cortos; lo que falla no cambia la cuenta.
func TestMP_Errores_RN21(t *testing.T) {
	a, mp, cuenta := nuevaAPIMP(t)
	falla := func(metodo, ruta, cuerpo string, status int, codigo string) {
		t.Helper()
		r := a.hacer(metodo, ruta, cuerpo, false, nil).quiere(t, status)
		if got := r.codigoError(t); got != codigo {
			t.Errorf("%s %s: código = %q; quiero %q", metodo, ruta, got, codigo)
		}
		sinSecretos(t, a, r)
	}

	falla("POST", cuenta+"/mp", fmt.Sprintf(`{"token":%q}`, tokenMP), 409, "pin_requerido")
	falla("POST", cuenta+"/mp", conectar(tokenMP, "0000"), 403, "pin_incorrecto")
	falla("POST", cuenta+"/mp", conectar("TEST-rechazado-centinela", pinPrueba), 409, "mp_token_rechazado")
	falla("POST", cuenta+"/mp", conectar("TEST-sinconexion-centinela", pinPrueba), 409, "no_disponible")
	falla("POST", cuenta+"/mp", conectar("", pinPrueba), 400, "datos_invalidos")
	falla("POST", cuenta+"/mp", `{"token":"`+tokenMP+`",`, 400, "datos_invalidos")
	falla("POST", "/api/cuentas-cobro/999/mp", conectar(tokenMP, pinPrueba), 404, "no_existe")
	falla("POST", "/api/cuentas-cobro/abc/mp", conectar(tokenMP, pinPrueba), 400, "datos_invalidos")
	for _, p := range pedidosMP()[1:] {
		falla(p.metodo, cuenta+p.sufijo, p.cuerpo, 400, "datos_invalidos") // sin conectar
	}
	if n := a.contar("SELECT count(*) FROM cuenta_cobro WHERE tipo = 'MP' OR token_cifrado IS NOT NULL OR mp_user_id IS NOT NULL"); n != 0 {
		t.Fatalf("un pedido fallido conectó la cuenta")
	}

	a.post(cuenta+"/mp", conectar(tokenMP, pinPrueba)).quiere(t, http.StatusOK)
	falla("PUT", cuenta+"/mp/caja", `{"sucursal_id":"S1","external_pos_id":"CAJA1"}`, 409, "pin_requerido")
	falla("PUT", cuenta+"/mp/caja", fmt.Sprintf(`{"sucursal_id":"S1","external_pos_id":"CAJA2","pin":%q}`, pinPrueba), 400, "datos_invalidos")
	falla("POST", cuenta+"/mp/quitar", `{}`, 409, "pin_requerido")
	mp.cortado = true
	falla("POST", cuenta+"/mp/verificar", `{}`, 409, "no_disponible")
}

// RF-07: el alta y la edición comunes no pueden conectar una cuenta.
func TestMP_AltaYEdicionComunesNoFijanMP_RF07(t *testing.T) {
	a, _, cuenta := nuevaAPIMP(t)
	for _, extra := range []string{`,"mp_user_id":"1"`, `,"mp_store_id":"S1"`, `,"mp_external_pos_id":"CAJA1"`, `,"token":"` + tokenMP + `"`, `,"tiene_token":true`} {
		a.post("/api/cuentas-cobro", cuerpoCuenta("MANUAL", "Otra", extra)).quiere(t, http.StatusBadRequest)
		a.put(cuenta, cuerpoCuenta("MANUAL", "MP Mostrador", extra)).quiere(t, http.StatusBadRequest)
	}
	a.post("/api/cuentas-cobro", cuerpoCuenta("MP", "Otra", "")).quiere(t, http.StatusBadRequest)
	a.put(cuenta, cuerpoCuenta("MP", "MP Mostrador", "")).quiere(t, http.StatusBadRequest)
	if n := a.contar("SELECT count(*) FROM cuenta_cobro WHERE tipo <> 'MANUAL' OR mp_user_id IS NOT NULL"); n != 0 {
		t.Errorf("%d cuentas quedaron con datos de Mercado Pago", n)
	}
	sinSecretos(t, a)
}

// RF-07, RF-53, RN-21, RNF-04 @PC-2: GET /mp/terminales y PUT /mp/terminal con PIN,
// auditoría CONFIGURACION_CAMBIADA, sin exponer token y conservando terminal_id al editar.
func TestMP_TerminalesHTTP_RF07_RF53_RN21(t *testing.T) {
	a, mp, cuenta := nuevaAPIMP(t)

	// Cuenta sin conectar a MP rechaza ambos endpoints.
	a.get(cuenta+"/mp/terminales").quiere(t, http.StatusBadRequest)
	a.put(cuenta+"/mp/terminal", fmt.Sprintf(`{"terminal_id":"TERM-1","pin":%q}`, pinPrueba)).quiere(t, http.StatusBadRequest)

	a.post(cuenta+"/mp", conectar(tokenMP, pinPrueba)).quiere(t, http.StatusOK)

	termResp := a.get(cuenta+"/mp/terminales").quiere(t, http.StatusOK)
	if !strings.Contains(string(termResp.cuerpo), `{"id":"TERM-1","sucursal_id":"S1","modo":"PDV"}`) {
		t.Errorf("terminales = %s", termResp.cuerpo)
	}

	// Sin PIN o PIN incorrecto rechaza y no cambia terminal_id.
	if got := a.put(cuenta+"/mp/terminal", `{"terminal_id":"TERM-1"}`).quiere(t, http.StatusConflict).codigoError(t); got != "pin_requerido" {
		t.Errorf("sin PIN = %q; quiero pin_requerido", got)
	}
	if got := a.put(cuenta+"/mp/terminal", `{"terminal_id":"TERM-1","pin":"0000"}`).quiere(t, http.StatusForbidden).codigoError(t); got != "pin_incorrecto" {
		t.Errorf("PIN malo = %q; quiero pin_incorrecto", got)
	}

	guardada := a.put(cuenta+"/mp/terminal", fmt.Sprintf(`{"terminal_id":"TERM-1","pin":%q}`, pinPrueba)).quiere(t, http.StatusOK)
	res := decodificar[resultadoMPJSON](t, guardada)
	if texto(res.Cuenta.TerminalID) != "TERM-1" {
		t.Fatalf("terminal_id = %s; quiero TERM-1", texto(res.Cuenta.TerminalID))
	}
	if n := a.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA'
		AND autorizado_por IS NOT NULL AND detalle_json LIKE '%TERM-1%'`); n == 0 {
		t.Error("no auditó CONFIGURACION_CAMBIADA con PIN y terminal_id")
	}

	// Editar otros datos de la cuenta MP (sin enviar terminal_id) conserva TERM-1.
	edit := a.put(cuenta, fmt.Sprintf(`{"cuit":%q,"tipo":"MP","nombre":"MP Point Caja","admite_transferencia":true,"admite_qr":true,"admite_tarjeta":true,"pin":%q}`,
		cuitValido, pinPrueba)).quiere(t, http.StatusOK)
	resEdit := decodificar[resultadoMPJSON](t, edit)
	if texto(resEdit.Cuenta.TerminalID) != "TERM-1" {
		t.Errorf("la edición común borró terminal_id: %s", edit.cuerpo)
	}

	// Sin conexión al listar terminales responde 409 no_disponible.
	mp.cortado = true
	a.get(cuenta+"/mp/terminales").quiere(t, http.StatusConflict)
	mp.cortado = false

	sinSecretos(t, a, termResp, guardada, edit)
}
