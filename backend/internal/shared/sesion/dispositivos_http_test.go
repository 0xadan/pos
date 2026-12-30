// T-AND1-01 tanda 2: las rutas de Configuración › Dispositivos en la PC (RF-23, RN-21, CP-103, CP-104), detrás de la
// cadena real de la caja (sesion.Exigir y permisos.Aplicar).
//
// Contrato:
//
//	type EstadoAcceso struct{ Estado, Direccion string }
//	const AccesoListo = "listo"; AccesoSinConfigurar = "sin_configurar"; AccesoConProblema = "con_problema"
//	type Publicador interface{ Publicar(tipo string, datos any) error } // *tiemporeal.Difusor
//	func RutasDispositivos(c *Celulares, cod *Codigos, u *usuarios.Servicio (o una interfaz con RequierePIN),
//	    acceso func() EstadoAcceso, p Publicador, logger *slog.Logger) servidor.Registrador
package sesion_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/shared/permisos"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

type publicadorFalso struct {
	mu     sync.Mutex
	avisos []string // tipo + datos en JSON
}

func (p *publicadorFalso) Publicar(tipo string, datos any) error {
	b, err := json.Marshal(datos)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.avisos = append(p.avisos, tipo+" "+string(b))
	return err
}

func (p *publicadorFalso) vaciar() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	a := p.avisos
	p.avisos = nil
	return a
}

type apiDisp struct {
	*entornoCel
	h      http.Handler
	token  registro.Secreto
	pub    *publicadorFalso
	acceso sesion.EstadoAcceso
}

const origenPrueba = "https://pc.prueba.ts.net"

func nuevaAPIDisp(t *testing.T) *apiDisp {
	t.Helper()
	a := &apiDisp{entornoCel: nuevoEntornoCel(t), pub: &publicadorFalso{},
		acceso: sesion.EstadoAcceso{Estado: sesion.AccesoListo, Direccion: origenPrueba}}
	a.token = a.emparejar().Token
	mux := http.NewServeMux()
	sesion.RutasDispositivos(a.cel, a.cod, a.usu, func() sesion.EstadoAcceso { return a.acceso }, a.pub, nil)(mux)
	a.h = sesion.Exigir(a.svc, permisos.Aplicar(a.usu, mux), nil)
	return a
}

func (a *apiDisp) pedir(metodo, ruta string, cuerpo any) *httptest.ResponseRecorder {
	a.t.Helper()
	var b bytes.Buffer
	if cuerpo != nil {
		if err := json.NewEncoder(&b).Encode(cuerpo); err != nil {
			a.t.Fatal(err)
		}
	}
	r := httptest.NewRequestWithContext(a.t.Context(), metodo, ruta, &b)
	r.Header.Set("Content-Type", "application/json")
	r.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: string(a.token)})
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, r)
	return w
}

func (a *apiDisp) quiereError(que string, w *httptest.ResponseRecorder, estado int, codigo, mensaje string) {
	a.t.Helper()
	var e struct {
		Error struct{ Codigo, Mensaje string }
	}
	_ = json.Unmarshal(w.Body.Bytes(), &e)
	if w.Code != estado || e.Error.Codigo != codigo || (mensaje != "" && e.Error.Mensaje != mensaje) {
		a.t.Errorf("%s = %d %s; quiero %d %s %q", que, w.Code, w.Body, estado, codigo, mensaje)
	}
}

type codigoJSON struct {
	Codigo  string   `json:"codigo"`
	Enlace  string   `json:"enlace"`
	VenceEn string   `json:"vence_en"`
	QR      []string `json:"qr"`
}

func (a *apiDisp) codigo() codigoJSON {
	a.t.Helper()
	w := a.pedir("POST", "/api/dispositivos/codigo", map[string]string{"pin": string(pinBueno)})
	var c codigoJSON
	if w.Code != http.StatusCreated || json.Unmarshal(w.Body.Bytes(), &c) != nil {
		a.t.Fatalf("pedir código = %d %s", w.Code, w.Body)
	}
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		a.t.Errorf("Cache-Control = %q", got)
	}
	return c
}

// RF-23: 201 con el código, el enlace, el vencimiento y un QR cuadrado.
func TestDispositivos_PedirCodigo(t *testing.T) {
	a := nuevaAPIDisp(t)
	c := a.codigo()
	if !regexp.MustCompile(`^[0-9]{6}$`).MatchString(c.Codigo) {
		t.Fatalf("código = %q", c.Codigo)
	}
	if c.Enlace != origenPrueba+"/#vincular="+c.Codigo {
		t.Errorf("enlace = %q", c.Enlace)
	}
	if v, err := time.Parse(time.RFC3339, c.VenceEn); err != nil || !v.Equal(inicio.Add(10*time.Minute)) {
		t.Errorf("vence_en = %q (%v)", c.VenceEn, err)
	}
	if len(c.QR) < 21 {
		t.Fatalf("QR de %d renglones", len(c.QR))
	}
	for i, f := range c.QR {
		if len(f) != len(c.QR) || strings.Trim(f, "01") != "" {
			t.Fatalf("renglón %d del QR: %q (%d renglones)", i, f, len(c.QR))
		}
	}
	if !strings.Contains(strings.Join(c.QR, "\n"), "1111111") {
		t.Error("el QR no tiene las marcas de posición")
	}
	// El código que devuelve es el que sirve para vincular.
	if _, err := a.cel.Vincular(t.Context(), registro.Secreto(c.Codigo), "Celu"); err != nil {
		t.Errorf("vincular con ese código = %v", err)
	}
}

// RN-21: el PIN se pide siempre, aunque el Dueño ya esté verificado.
func TestDispositivos_CodigoPidePINSiempre(t *testing.T) {
	a := nuevaAPIDisp(t)
	if _, err := a.usu.CambiarOperador(t.Context(), a.caja, a.dueno, pinBueno); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		pin, codigo string
		estado      int
	}{{"", "pin_requerido", 409}, {"12", "pin_formato", 400}, {string(pinMalo), "pin_incorrecto", 403}} {
		a.quiereError("PIN «"+c.pin+"»", a.pedir("POST", "/api/dispositivos/codigo", map[string]string{"pin": c.pin}), c.estado, c.codigo, "")
		if _, hay := a.cod.VenceEn(); hay {
			t.Fatalf("con PIN «%s» quedó un código", c.pin)
		}
	}
	for range 5 {
		a.pedir("POST", "/api/dispositivos/codigo", map[string]string{"pin": string(pinMalo)})
	}
	a.quiereError("bloqueado", a.pedir("POST", "/api/dispositivos/codigo", map[string]string{"pin": string(pinBueno)}), 429, "pin_bloqueado", "")
}

// Sin acceso listo no se genera código, aun con el PIN correcto.
func TestDispositivos_SinAcceso(t *testing.T) {
	for _, c := range []struct{ estado, codigo, mensaje string }{
		{sesion.AccesoSinConfigurar, "acceso_sin_configurar", "Falta preparar en esta PC el acceso desde el celular."},
		{sesion.AccesoConProblema, "acceso_con_problema", "El acceso desde celulares no está andando. Miralo en Diagnóstico."},
	} {
		a := nuevaAPIDisp(t)
		a.acceso = sesion.EstadoAcceso{Estado: c.estado}
		a.quiereError(c.estado, a.pedir("POST", "/api/dispositivos/codigo", map[string]string{"pin": string(pinBueno)}), 409, c.codigo, c.mensaje)
		if _, hay := a.cod.VenceEn(); hay {
			t.Errorf("%s: quedó un código", c.estado)
		}
		w := a.pedir("GET", "/api/dispositivos", nil)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"estado":"`+c.estado+`"`) {
			t.Errorf("GET en %s = %d %s", c.estado, w.Code, w.Body)
		}
	}
}

type listaJSON struct {
	Acceso struct {
		Estado    string `json:"estado"`
		Direccion string `json:"direccion"`
	} `json:"acceso"`
	CodigoVenceEn *string `json:"codigo_vence_en"`
	Dispositivos  []struct {
		ID          int64   `json:"id"`
		Nombre      string  `json:"nombre"`
		VinculadoEn string  `json:"vinculado_en"`
		UltimoUso   *string `json:"ultimo_uso"`
	} `json:"dispositivos"`
}

func (a *apiDisp) lista() (listaJSON, string) {
	a.t.Helper()
	w := a.pedir("GET", "/api/dispositivos", nil)
	var l listaJSON
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &l) != nil {
		a.t.Fatalf("GET = %d %s", w.Code, w.Body)
	}
	return l, w.Body.String()
}

// RF-23 P9: la lista sin «Caja PC», sin el token ni el código.
func TestDispositivos_Lista(t *testing.T) {
	a := nuevaAPIDisp(t)
	l, cuerpo := a.lista()
	if l.Acceso.Estado != "listo" || l.Acceso.Direccion != origenPrueba || l.CodigoVenceEn != nil || !strings.Contains(cuerpo, `"dispositivos":[]`) {
		t.Errorf("vacía = %s", cuerpo)
	}
	v := a.vincular("Celu")
	c := a.codigo()
	l, cuerpo = a.lista()
	if len(l.Dispositivos) != 1 || l.Dispositivos[0].ID != v.Dispositivo.ID || l.Dispositivos[0].Nombre != "Celu" {
		t.Fatalf("lista = %s", cuerpo)
	}
	if en, err := time.Parse(time.RFC3339, l.Dispositivos[0].VinculadoEn); err != nil || !en.Equal(inicio) {
		t.Errorf("vinculado_en = %q", l.Dispositivos[0].VinculadoEn)
	}
	if l.CodigoVenceEn == nil {
		t.Error("falta codigo_vence_en con un código vigente")
	}
	for que, s := range map[string]string{"código": c.Codigo, "token": string(v.Token), "hash": sesion.HashToken(v.Token)} {
		if strings.Contains(cuerpo, s) {
			t.Errorf("la lista trae el %s", que)
		}
	}
	a.reloj.Avanzar(10 * time.Minute)
	if l, _ := a.lista(); l.CodigoVenceEn != nil {
		t.Errorf("a los 10:00 sigue codigo_vence_en = %s", *l.CodigoVenceEn)
	}
}

func TestDispositivos_Anular(t *testing.T) {
	a := nuevaAPIDisp(t)
	if w := a.pedir("POST", "/api/dispositivos/codigo/anular", nil); w.Code != 204 {
		t.Errorf("sin código = %d %s", w.Code, w.Body)
	}
	a.codigo()
	a.pub.vaciar()
	if w := a.pedir("POST", "/api/dispositivos/codigo/anular", nil); w.Code != 204 {
		t.Fatalf("anular = %d %s", w.Code, w.Body)
	}
	if _, hay := a.cod.VenceEn(); hay {
		t.Error("el código sigue")
	}
	if av := a.pub.vaciar(); len(av) != 1 || av[0] != "dispositivos_cambio {}" {
		t.Errorf("avisos = %v", av)
	}
}

// CP-104 RN-21: baja con PIN; «Caja PC» y lo que no está dan 404 con su texto.
func TestDispositivos_Baja(t *testing.T) {
	a := nuevaAPIDisp(t)
	v := a.vincular("Celu")
	ruta := func(id int64) string { return "/api/dispositivos/" + strconv.FormatInt(id, 10) + "/baja" }
	const activos = "SELECT count(*) FROM dispositivo WHERE activo = 1"
	antes := a.contar(activos)
	a.usu.OlvidarVerificacion(a.caja) // emparejar lo dejó verificado
	a.quiereError("sin PIN", a.pedir("POST", ruta(v.Dispositivo.ID), map[string]string{}), 409, "pin_requerido", "")
	a.quiereError("PIN malo", a.pedir("POST", ruta(v.Dispositivo.ID), map[string]string{"pin": string(pinMalo)}), 403, "pin_incorrecto", "")
	if a.contar(activos) != antes || len(a.auditorias("DISPOSITIVO_REVOCADO")) != 0 || len(a.pub.vaciar()) != 0 {
		t.Fatal("sin un PIN bueno igual hizo algo")
	}
	if w := a.pedir("POST", ruta(v.Dispositivo.ID), map[string]string{"pin": string(pinBueno)}); w.Code != 204 {
		t.Fatalf("baja = %d %s", w.Code, w.Body)
	}
	fs := a.auditorias("DISPOSITIVO_REVOCADO")
	if len(fs) != 1 || fs[0].entidadID.Int64 != v.Dispositivo.ID || fs[0].autorizadoPor.Int64 != a.dueno || fs[0].dispositivo != a.caja {
		t.Errorf("auditoría = %+v", fs)
	}
	if av := a.pub.vaciar(); len(av) != 1 || av[0] != "dispositivos_cambio {}" {
		t.Errorf("avisos = %v", av)
	}
	for nombre, id := range map[string]int64{"Caja PC": a.caja, "ya dado de baja": v.Dispositivo.ID, "inexistente": 9999} {
		a.quiereError(nombre, a.pedir("POST", ruta(id), map[string]string{"pin": string(pinBueno)}), 404, "no_existe", "Ese celular ya no está en la lista.")
	}
	if a.contar("SELECT count(*) FROM dispositivo WHERE id = ? AND activo = 1", a.caja) != 1 {
		t.Error("dio de baja «Caja PC»")
	}
}

// RN-21, ADR 0133: la baja no vuelve a pedir el PIN que el Dueño ya puso en la caja; pedir un código, sí.
func TestDispositivos_BajaConElDuenoVerificado(t *testing.T) {
	a := nuevaAPIDisp(t) // emparejar deja al Dueño verificado
	v := a.vincular("Celu")
	a.quiereError("código sin PIN", a.pedir("POST", "/api/dispositivos/codigo", map[string]string{}), 409, "pin_requerido", "")
	if w := a.pedir("POST", "/api/dispositivos/"+strconv.FormatInt(v.Dispositivo.ID, 10)+"/baja", map[string]string{}); w.Code != 204 {
		t.Fatalf("baja sin PIN = %d %s", w.Code, w.Body)
	}
	fs := a.auditorias("DISPOSITIVO_REVOCADO")
	if len(fs) != 1 || fs[0].autorizadoPor.Int64 != a.dueno {
		t.Errorf("auditoría = %+v", fs)
	}
}

// RN-21: operando un Cajero, nada de Dispositivos, ni con el PIN del Dueño.
func TestDispositivos_CajeroNo(t *testing.T) {
	a := nuevaAPIDisp(t)
	v := a.vincular("Celu")
	ana, err := a.usu.CrearUsuario(t.Context(), "CAJERO", "Ana", "4321", usuarios.Autorizacion{AutorizadoPor: a.dueno}, a.dueno, a.caja)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.usu.CambiarOperador(t.Context(), a.caja, ana.ID, "4321"); err != nil {
		t.Fatal(err)
	}
	cuerpo := map[string]string{"pin": string(pinBueno)}
	for _, p := range [][2]string{
		{"GET", "/api/dispositivos"}, {"POST", "/api/dispositivos/codigo"}, {"POST", "/api/dispositivos/codigo/anular"},
		{"POST", "/api/dispositivos/" + strconv.FormatInt(v.Dispositivo.ID, 10) + "/baja"},
	} {
		if w := a.pedir(p[0], p[1], cuerpo); w.Code != http.StatusForbidden {
			t.Errorf("%s %s = %d %s", p[0], p[1], w.Code, w.Body)
		}
	}
	if _, hay := a.cod.VenceEn(); hay || a.contar(contarPWA+" AND activo = 1") != 1 || len(a.pub.vaciar()) != 0 {
		t.Error("el Cajero hizo algo")
	}
}
