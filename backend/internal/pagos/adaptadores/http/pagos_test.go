// RF-07, RF-46, RF-53, RN-21, RNF-08 @PC-1: API CRUD de CUITs de monotributo y
// cuentas de cobro en modo Manual con verificación de PIN del Dueño, auditoría
// CONFIGURACION_CAMBIADA y sin exponer token_cifrado ni PIN. Plan T-PC1-23, Tanda 2.
//
// Contrato que asumen estas pruebas (backend/internal/pagos/*):
//
//	pagos/servicio:
//		func Acciones() []string // incluye auditoria.AccionConfiguracionCambiada
//		type VerificadorPIN interface { VerificarDueno(ctx context.Context, accion string, operadorID, dispositivoID int64, pin registro.Secreto) (int64, error) }
//		func Nuevo(b *db.Base, repo Repositorio, pin VerificadorPIN, r reloj.Reloj, aud *auditoria.Servicio) *Servicio
//	pagos/adaptadores/sqlite:
//		func NuevoRepositorio(b *db.Base) *Repositorio
//	pagos/adaptadores/usuarios:
//		func Nuevo(svc *sharedusuarios.Servicio) *Adaptador
//	pagos/adaptadores/http:
//		func Rutas(svc *servicio.Servicio, logger *slog.Logger) servidor.Registrador
//
//	Rutas JSON bajo sesion.Exigir + servidor.ProtegerOrigen:
//		GET  /api/cuits (?incluir_bajas=1)           -> 200 {"cuits":[...]}
//		POST /api/cuits                              -> 201 {"cuit":{...}} (PIN)
//		PUT  /api/cuits/{cuit}                       -> 200 {"cuit":{...}} (PIN)
//		POST /api/cuits/{cuit}/baja                  -> 200 {"cuit":{...}} (PIN)
//		POST /api/cuits/{cuit}/reactivar             -> 200 {"cuit":{...}} (PIN)
//		GET  /api/cuentas-cobro (?incluir_bajas=1&medio=TRANSFERENCIA|QR|TARJETA) -> 200 {"cuentas":[...]}
//		POST /api/cuentas-cobro                      -> 201 {"cuenta":{...}} (PIN)
//		PUT  /api/cuentas-cobro/{id}                 -> 200 {"cuenta":{...}} (PIN)
//		POST /api/cuentas-cobro/{id}/baja            -> 200 {"cuenta":{...}} (PIN)
//		POST /api/cuentas-cobro/{id}/reactivar       -> 200 {"cuenta":{...}} (PIN)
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
	"path/filepath"
	"strings"
	"testing"
	"time"

	pagoshttp "pos/backend/internal/pagos/adaptadores/http"
	pagossqlite "pos/backend/internal/pagos/adaptadores/sqlite"
	pagosusuarios "pos/backend/internal/pagos/adaptadores/usuarios"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

const (
	hostPropio = "example.com"
	tokenCaja  = "token-de-caja-pc"
	pinPrueba  = "7391"
	cuitValido = "20123456786"
)

var (
	fechaRef = time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC)
	cajaPC   = sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}
)

type verificadorSesion struct{}

func (verificadorSesion) Verificar(_ context.Context, tok registro.Secreto) (sesion.Dispositivo, error) {
	if tok == tokenCaja {
		return cajaPC, nil
	}
	return sesion.Dispositivo{}, sesion.ErrSinSesion
}

type apiPagos struct {
	t      *testing.T
	h      http.Handler
	base   *db.Base
	dueno  int64
	logBuf bytes.Buffer
}

func nuevaAPIPagos(t *testing.T, opciones ...func(*servicio.Servicio, *pagossqlite.Repositorio)) *apiPagos {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	a := &apiPagos{t: t, base: b}
	logger, err := registro.Nuevo(&a.logBuf, "json", slog.LevelDebug)
	if err != nil {
		t.Fatal(err)
	}
	r := reloj.NuevoFalso(fechaRef)
	acciones := append(servicio.Acciones(), usuarios.Acciones()...)
	aud := auditoria.NuevoServicio(r, b, acciones...)
	hash := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1})
	usu := usuarios.NuevoServicio(b, r, hash, aud)
	u, _, err := usu.AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	a.dueno = u.ID
	if err := usu.FijarPINDueno(t.Context(), registro.Secreto(pinPrueba), cajaPC.ID); err != nil {
		t.Fatal(err)
	}

	repo := pagossqlite.NuevoRepositorio(b)
	svc := servicio.Nuevo(b, repo, pagosusuarios.Nuevo(usu), r, aud)
	for _, o := range opciones {
		o(svc, repo)
	}
	mux := servidor.NuevoMux("v-prueba", pagoshttp.Rutas(svc, logger))
	a.h = servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificadorSesion{}, mux, nil), nil)
	return a
}

type respuesta struct {
	codigo int
	cuerpo []byte
}

func (a *apiPagos) hacer(metodo, ruta, cuerpo string, sinCookie bool, cabeceras map[string]string) respuesta {
	a.t.Helper()
	var bodyReader *bytes.Reader
	if cuerpo != "" {
		bodyReader = bytes.NewReader([]byte(cuerpo))
	} else {
		bodyReader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(metodo, ruta, bodyReader)
	if cuerpo != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if !sinCookie {
		req.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: tokenCaja})
	}
	if metodo != "GET" {
		req.Header.Set("Origin", "http://"+hostPropio)
	}
	for k, v := range cabeceras {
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
			a.t.Errorf("%s %s: Content-Type = %q; quiero application/json", metodo, ruta, w.Header().Get("Content-Type"))
		}
	}
	return respuesta{codigo: w.Code, cuerpo: w.Body.Bytes()}
}

func (a *apiPagos) get(ruta string) respuesta {
	return a.hacer("GET", ruta, "", false, nil)
}

func (a *apiPagos) post(ruta, cuerpo string) respuesta {
	return a.hacer("POST", ruta, cuerpo, false, nil)
}

func (a *apiPagos) put(ruta, cuerpo string) respuesta {
	return a.hacer("PUT", ruta, cuerpo, false, nil)
}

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
		Error struct {
			Codigo  string `json:"codigo"`
			Mensaje string `json:"mensaje"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r.cuerpo, &e); err != nil {
		t.Fatalf("JSON error inválido %s: %v", r.cuerpo, err)
	}
	if e.Error.Mensaje == "" {
		t.Errorf("error sin mensaje: %s", r.cuerpo)
	}
	return e.Error.Codigo
}

func (a *apiPagos) contar(q string, args ...any) int {
	a.t.Helper()
	var n int
	if err := a.base.Lector().QueryRowContext(a.t.Context(), q, args...).Scan(&n); err != nil {
		a.t.Fatalf("%s: %v", q, err)
	}
	return n
}

// RF-07, RF-46, RF-53, RN-21, RNF-08 @PC-1
func TestPagos_TerminalManualYFalsaYCrudPIN(t *testing.T) {
	a := nuevaAPIPagos(t)

	// 1. Seguridad: 401 sin sesión, 403 Origin/Host, 405 método.
	a.hacer("GET", "/api/cuits", "", true, nil).quiere(t, http.StatusUnauthorized)
	a.hacer("POST", "/api/cuits", `{"cuit":"20123456786","razon_social":"X","pin":"7391"}`, false, map[string]string{"Origin": "http://evil.example"}).quiere(t, http.StatusForbidden)
	a.hacer("GET", "/api/cuentas-cobro", "", false, map[string]string{"Host": "evil.example"}).quiere(t, http.StatusForbidden)
	a.hacer("DELETE", "/api/cuentas-cobro/1", "", false, nil).quiere(t, http.StatusMethodNotAllowed)

	// 2. Alta de CUIT exige PIN y audita CONFIGURACION_CAMBIADA.
	if cod := a.post("/api/cuits", `{"cuit":"20-12345678-6","razon_social":"Almacén Don José"}`).quiere(t, http.StatusConflict).codigoError(t); cod != "pin_requerido" {
		t.Fatalf("sin PIN codigo = %s; quiero pin_requerido", cod)
	}
	if cod := a.post("/api/cuits", `{"cuit":"20-12345678-6","razon_social":"Almacén Don José","pin":"9999"}`).quiere(t, http.StatusForbidden).codigoError(t); cod != "pin_incorrecto" {
		t.Fatalf("PIN malo codigo = %s; quiero pin_incorrecto", cod)
	}
	if n := a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PIN_RECHAZADO'"); n != 1 {
		t.Errorf("PIN_RECHAZADO = %d; quiero 1", n)
	}
	if n := a.contar("SELECT count(*) FROM cuit_monotributo"); n != 0 {
		t.Fatalf("cuit_monotributo = %d; quiero 0 tras rechazos", n)
	}

	rCuit := a.post("/api/cuits", fmt.Sprintf(`{"cuit":"20-12345678-6","razon_social":"Almacén Don José","pin":%q}`, pinPrueba)).quiere(t, http.StatusCreated)
	var respCuit struct {
		Cuit struct {
			CUIT        string `json:"cuit"`
			RazonSocial string `json:"razon_social"`
			Activo      bool   `json:"activo"`
		} `json:"cuit"`
	}
	if err := json.Unmarshal(rCuit.cuerpo, &respCuit); err != nil {
		t.Fatal(err)
	}
	if respCuit.Cuit.CUIT != cuitValido || respCuit.Cuit.RazonSocial != "Almacén Don José" || !respCuit.Cuit.Activo {
		t.Fatalf("cuit creado = %+v", respCuit.Cuit)
	}
	if n := a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA' AND autorizado_por = ?", a.dueno); n != 1 {
		t.Errorf("CONFIGURACION_CAMBIADA tras alta CUIT = %d; quiero 1", n)
	}

	// PUT CUIT también exige PIN y audita.
	a.put("/api/cuits/"+cuitValido, `{"razon_social":"Sin PIN"}`).quiere(t, http.StatusConflict)
	a.put("/api/cuits/"+cuitValido, fmt.Sprintf(`{"razon_social":"Almacén La Esquina","pin":%q}`, pinPrueba)).quiere(t, http.StatusOK)

	// 3. Alta de cuentas de cobro Manual (Transferencia+QR y Tarjeta), nunca expone token_cifrado ni PIN.
	altaMP := fmt.Sprintf(`{"cuit":%q,"tipo":"MANUAL","nombre":"MP Mostrador","alias":"almacen.mp","cvu":"0000003100012345678901","admite_transferencia":true,"admite_qr":true,"admite_tarjeta":false,"pin":%q}`, cuitValido, pinPrueba)
	rMP := a.post("/api/cuentas-cobro", altaMP).quiere(t, http.StatusCreated)
	if strings.Contains(string(rMP.cuerpo), "token_cifrado") || strings.Contains(string(rMP.cuerpo), pinPrueba) {
		t.Fatalf("respuesta expone token_cifrado o PIN: %s", rMP.cuerpo)
	}

	altaPosnet := fmt.Sprintf(`{"cuit":%q,"tipo":"MANUAL","nombre":"Posnet Caja","terminal_id":"TERM-01","admite_transferencia":false,"admite_qr":false,"admite_tarjeta":true,"pin":%q}`, cuitValido, pinPrueba)
	rPosnet := a.post("/api/cuentas-cobro", altaPosnet).quiere(t, http.StatusCreated)
	var respPosnet struct {
		Cuenta struct {
			ID int64 `json:"id"`
		} `json:"cuenta"`
	}
	if err := json.Unmarshal(rPosnet.cuerpo, &respPosnet); err != nil {
		t.Fatal(err)
	}

	// Filtro por ?medio=...
	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"/api/cuentas-cobro?medio=TRANSFERENCIA", []string{"MP Mostrador"}},
		{"/api/cuentas-cobro?medio=QR", []string{"MP Mostrador"}},
		{"/api/cuentas-cobro?medio=TARJETA", []string{"Posnet Caja"}},
	} {
		r := a.get(tc.query).quiere(t, http.StatusOK)
		if strings.Contains(string(r.cuerpo), "token_cifrado") {
			t.Fatalf("%s expone token_cifrado: %s", tc.query, r.cuerpo)
		}
		var out struct {
			Cuentas []struct {
				Nombre string `json:"nombre"`
			} `json:"cuentas"`
		}
		if err := json.Unmarshal(r.cuerpo, &out); err != nil {
			t.Fatal(err)
		}
		if len(out.Cuentas) != len(tc.want) || out.Cuentas[0].Nombre != tc.want[0] {
			t.Errorf("%s = %+v; quiero %v", tc.query, out.Cuentas, tc.want)
		}
	}

	// Baja del CUIT bloqueada si tiene cuentas activas.
	if cod := a.post("/api/cuits/"+cuitValido+"/baja", fmt.Sprintf(`{"pin":%q}`, pinPrueba)).quiere(t, http.StatusConflict).codigoError(t); cod != "cuit_con_cuentas" {
		t.Errorf("baja CUIT con cuentas = %s; quiero cuit_con_cuentas", cod)
	}

	// Baja y reactivación de cuenta + ?incluir_bajas=1 + deleted_at + no duplicar baja/reactivación ni auditoría.
	a.post(fmt.Sprintf("/api/cuentas-cobro/%d/baja", respPosnet.Cuenta.ID), fmt.Sprintf(`{"pin":%q}`, pinPrueba)).quiere(t, http.StatusOK)
	if n := a.contar("SELECT count(*) FROM cuenta_cobro WHERE id = ? AND activo = 0 AND deleted_at IS NOT NULL", respPosnet.Cuenta.ID); n != 1 {
		t.Errorf("cuenta tras baja debe tener activo=0 y deleted_at no nulo")
	}
	audAntes := a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA'")
	if cod := a.post(fmt.Sprintf("/api/cuentas-cobro/%d/baja", respPosnet.Cuenta.ID), fmt.Sprintf(`{"pin":%q}`, pinPrueba)).quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
		t.Errorf("segunda baja cuenta = %s; quiero datos_invalidos", cod)
	}
	if n := a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA'"); n != audAntes {
		t.Errorf("segunda baja duplicó auditoría: %d vs %d", n, audAntes)
	}
	rActivas := a.get("/api/cuentas-cobro").quiere(t, http.StatusOK)
	if strings.Contains(string(rActivas.cuerpo), "Posnet Caja") {
		t.Errorf("cuenta dada de baja no debería salir sin incluir_bajas=1: %s", rActivas.cuerpo)
	}
	rConBajas := a.get("/api/cuentas-cobro?incluir_bajas=1").quiere(t, http.StatusOK)
	if !strings.Contains(string(rConBajas.cuerpo), "Posnet Caja") {
		t.Errorf("incluir_bajas=1 debería mostrar Posnet Caja: %s", rConBajas.cuerpo)
	}
	a.post(fmt.Sprintf("/api/cuentas-cobro/%d/reactivar", respPosnet.Cuenta.ID), fmt.Sprintf(`{"pin":%q}`, pinPrueba)).quiere(t, http.StatusOK)
	if n := a.contar("SELECT count(*) FROM cuenta_cobro WHERE id = ? AND activo = 1 AND deleted_at IS NULL", respPosnet.Cuenta.ID); n != 1 {
		t.Errorf("cuenta tras reactivar debe tener activo=1 y deleted_at IS NULL")
	}
	audAntes = a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA'")
	if cod := a.post(fmt.Sprintf("/api/cuentas-cobro/%d/reactivar", respPosnet.Cuenta.ID), fmt.Sprintf(`{"pin":%q}`, pinPrueba)).quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
		t.Errorf("segunda reactivación cuenta = %s; quiero datos_invalidos", cod)
	}
	if n := a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA'"); n != audAntes {
		t.Errorf("segunda reactivación duplicó auditoría: %d vs %d", n, audAntes)
	}

	// Nunca se escribió el PIN en los logs.
	if strings.Contains(a.logBuf.String(), pinPrueba) {
		t.Errorf("el PIN apareció en logs: %s", a.logBuf.String())
	}
}

// cuentaDePrueba da de alta dos CUITs y una cuenta del primero.
func cuentaDePrueba(a *apiPagos) (ruta string, cuerpo func(cuit, nombre, pin string) string) {
	a.t.Helper()
	for _, c := range []string{cuitValido, "27123456780"} {
		a.post("/api/cuits", fmt.Sprintf(`{"cuit":%q,"razon_social":"X","pin":%q}`, c, pinPrueba)).quiere(a.t, http.StatusCreated)
	}
	cuerpo = func(cuit, nombre, pin string) string {
		return fmt.Sprintf(`{"cuit":%q,"tipo":"MANUAL","nombre":%q,"alias":"mi.alias","admite_qr":true,"pin":%q}`, cuit, nombre, pin)
	}
	r := a.post("/api/cuentas-cobro", cuerpo(cuitValido, "Mostrador", pinPrueba)).quiere(a.t, http.StatusCreated)
	var resp struct {
		Cuenta struct {
			ID int64 `json:"id"`
		} `json:"cuenta"`
	}
	if err := json.Unmarshal(r.cuerpo, &resp); err != nil {
		a.t.Fatal(err)
	}
	return fmt.Sprintf("/api/cuentas-cobro/%d", resp.Cuenta.ID), cuerpo
}

// RN-21: guardar una cuenta sin cambios no pide PIN ni audita.
func TestPagos_ModificarCuentaSinCambios_RN21(t *testing.T) {
	a := nuevaAPIPagos(t)
	ruta, cuerpo := cuentaDePrueba(a)
	const q = "SELECT count(*) FROM log_auditoria"
	antes := a.contar(q)
	a.put(ruta, cuerpo(cuitValido, " Mostrador ", "")).quiere(t, http.StatusOK)
	if n := a.contar(q); n != antes {
		t.Errorf("auditoría: %d filas nuevas", n-antes)
	}
}

// RN-16: con pagos, el CUIT de la cuenta no cambia; el resto sí.
func TestPagos_CuitConPagosNoCambia_RN16(t *testing.T) {
	a := nuevaAPIPagos(t)
	ruta, cuerpo := cuentaDePrueba(a)
	conn := a.base.Escritor() // una sola conexión: el PRAGMA le queda
	for _, q := range []string{
		"PRAGMA foreign_keys = OFF",
		`INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, vuelto_centavos, estado, created_at)
			VALUES (1, 1, 1, 'QR', 100, 0, 'APROBADO', '2026-12-07T15:00:00.000Z')`,
		"PRAGMA foreign_keys = ON",
	} {
		if _, err := conn.ExecContext(t.Context(), q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	r := a.put(ruta, cuerpo("27123456780", "Mostrador", pinPrueba)).quiere(t, http.StatusBadRequest)
	if cod := r.codigoError(t); cod != "datos_invalidos" {
		t.Errorf("código = %s", cod)
	}
	if n := a.contar("SELECT count(*) FROM cuenta_cobro WHERE cuit = ?", cuitValido); n != 1 {
		t.Error("el CUIT cambió")
	}
	a.put(ruta, cuerpo(cuitValido, "Otro nombre", pinPrueba)).quiere(t, http.StatusOK)
}
