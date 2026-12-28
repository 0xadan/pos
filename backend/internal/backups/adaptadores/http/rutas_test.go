// RF-25 RN-21 RNF-04 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (T-PC4-03 a, tanda C).
// API del backup en Drive (contrato en rutas.go): códigos 202/204/400/403/404/409, listado,
// ProtegerOrigen y sesion.Exigir, y que ningún secreto sale por la API, el log ni la auditoría.
// Servicio real sobre SQLite en t.TempDir() con el Drive falso y el reloj falso.
package http_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/backups/adaptadores/falso"
	bhttp "pos/backend/internal/backups/adaptadores/http"
	bsqlite "pos/backend/internal/backups/adaptadores/sqlite"
	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/backups/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

const (
	hostAPI        = "example.com"
	tokenAPI       = "token-de-caja-pc"
	pinBueno       = "7391"
	clienteID      = "centinela-cliente.apps.googleusercontent.com"
	clienteSecreto = "CENTINELA-SECRETO-CLIENTE"
)

var inicio = time.Date(2026, 12, 12, 23, 0, 0, 0, time.UTC)

type verificadorAPI struct{}

func (verificadorAPI) Verificar(_ context.Context, tok registro.Secreto) (sesion.Dispositivo, error) {
	if tok == tokenAPI {
		return sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}, nil
	}
	return sesion.Dispositivo{}, sesion.ErrSinSesion
}

// autorizadorFalso: PIN correcto → Dueño; formato inválido (≠ 4 dígitos) → ErrFormatoPIN; otro → ErrPINIncorrecto.
type autorizadorFalso struct{ dueno int64 }

func (a autorizadorFalso) RequierePIN(_ context.Context, s usuarios.Solicitud) (usuarios.Autorizacion, error) {
	switch {
	case len(s.PIN) != 4:
		return usuarios.Autorizacion{}, usuarios.ErrFormatoPIN
	case s.PIN != pinBueno:
		return usuarios.Autorizacion{}, usuarios.ErrPINIncorrecto
	}
	return usuarios.Autorizacion{AutorizadoPor: a.dueno}, nil
}

type api struct {
	t       *testing.T
	h       http.Handler
	svc     *servicio.Servicio
	drv     *falso.Drive
	base    *db.Base
	reloj   *reloj.Falso
	dir     string
	logs    bytes.Buffer
	cuerpos bytes.Buffer // todo lo que respondió la API
	dueno   int64
	rol     string // operador del pedido; "" = sin operador
}

func nuevaAPI(t *testing.T) *api {
	t.Helper()
	dir := t.TempDir()
	datos, backups := filepath.Join(dir, "datos"), filepath.Join(dir, "backups")
	for _, d := range []string{datos, backups} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	a := &api{t: t, dir: backups, drv: falso.NuevoDrive(datos), reloj: reloj.NuevoFalso(inicio)}
	b, err := db.Abrir(t.Context(), filepath.Join(datos, "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	a.base = b
	aud := auditoria.NuevoServicio(a.reloj, b, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...)
	u, _, err := usuarios.NuevoServicio(b, a.reloj, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	a.dueno = u.ID
	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	logger, err := registro.Nuevo(&a.logs, "json", slog.LevelDebug)
	if err != nil {
		t.Fatal(err)
	}
	a.svc = servicio.Nuevo(servicio.Deps{
		Base: b, Reloj: a.reloj, Auditoria: aud, Autorizador: autorizadorFalso{dueno: u.ID},
		Repo: bsqlite.NuevoRepositorio(), Secretos: bsqlite.NuevoSecretos(cif), Frase: bsqlite.NuevoFrase(cif),
		Auth: a.drv, Archivos: a.drv, DirBackups: backups, DuenoID: u.ID, Logger: logger,
		AzarPermil: func() int { return 500 },
	})
	mux := servidor.NuevoMux("v-prueba", bhttp.Rutas(a.svc, logger))
	conOperador := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.rol != "" {
			r = r.WithContext(operador.Con(r.Context(), operador.Operador{UsuarioID: a.dueno, Rol: a.rol, DispositivoID: 1}))
		}
		mux.ServeHTTP(w, r)
	})
	a.h = servidor.ProtegerOrigen(hostAPI, sesion.Exigir(verificadorAPI{}, conOperador, logger), logger)
	return a
}

type opciones struct {
	sinCookie bool
	origen    string
}

func (a *api) pedir(metodo, ruta string, cuerpo any, op opciones) (int, []byte) {
	a.t.Helper()
	var b []byte
	if cuerpo != nil {
		var err error
		if b, err = json.Marshal(cuerpo); err != nil {
			a.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(metodo, ruta, bytes.NewReader(b))
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if !op.sinCookie {
		req.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: tokenAPI})
	}
	if op.origen == "" {
		op.origen = "http://" + hostAPI
	}
	req.Header.Set("Origin", op.origen)
	req.Host = hostAPI
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, req)
	a.cuerpos.Write(w.Body.Bytes())
	return w.Code, w.Body.Bytes()
}

func (a *api) esperar(status int, metodo, ruta string, cuerpo any) []byte {
	a.t.Helper()
	s, b := a.pedir(metodo, ruta, cuerpo, opciones{})
	if s != status {
		a.t.Fatalf("%s %s = %d %s; quiero %d", metodo, ruta, s, b, status)
	}
	return b
}

func (a *api) codigoError(metodo, ruta string, cuerpo any, status int, codigo string) {
	a.t.Helper()
	s, b := a.pedir(metodo, ruta, cuerpo, opciones{})
	var e struct {
		Error struct{ Codigo string } `json:"error"`
	}
	_ = json.Unmarshal(b, &e)
	if s != status || e.Error.Codigo != codigo {
		a.t.Errorf("%s %s = %d %s; quiero %d %q", metodo, ruta, s, b, status, codigo)
	}
}

type estadoAPI struct {
	Estado       string `json:"estado"`
	TieneCliente bool   `json:"tiene_cliente"`
	Conexion     *struct {
		Codigo string `json:"codigo_usuario"`
		URL    string `json:"url_verificacion"`
		Vence  string `json:"vence_en"`
	} `json:"conexion"`
}

func (a *api) estado() estadoAPI {
	a.t.Helper()
	var e estadoAPI
	if err := json.Unmarshal(a.esperar(http.StatusOK, "GET", "/api/backups/drive", nil), &e); err != nil {
		a.t.Fatal(err)
	}
	return e
}

func (a *api) conCaja() context.Context {
	return sesion.ConDispositivo(a.t.Context(), sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"})
}

// registrar anota un backup del turno (paquete falso de 1 KiB) como lo haría el gancho del Z.
func (a *api) registrar(turno int64) int64 {
	a.t.Helper()
	f := db.Fecha(a.reloj.Ahora())
	var caja int64
	if err := a.base.Lector().QueryRowContext(a.t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&caja); err != nil {
		a.t.Fatal(err)
	}
	if _, err := a.base.Escritor().ExecContext(a.t.Context(), `INSERT INTO caja_turno (id, usuario_id, dispositivo_id, estado, fondo_fijo_centavos,
		esperado_efectivo_centavos, contado_efectivo_centavos, diferencia_centavos, apertura, cierre, created_at)
		VALUES (?, ?, ?, 'CERRADO', 2000000, 2000000, 2000000, 0, ?, ?, ?)`, turno, a.dueno, caja, f, f, f); err != nil {
		a.t.Fatal(err)
	}
	ruta := filepath.Join(a.dir, dominio.NombreRemoto(turno, a.reloj.Ahora()))
	if err := os.WriteFile(ruta, bytes.Repeat([]byte{byte(turno)}, 1024), 0o600); err != nil {
		a.t.Fatal(err)
	}
	if err := a.svc.RegistrarBackup(a.conCaja(), turno, ruta, nil, false); err != nil {
		a.t.Fatalf("RegistrarBackup = %v", err)
	}
	var id int64
	if err := a.base.Lector().QueryRowContext(a.t.Context(), "SELECT id FROM backup WHERE turno_id = ?", turno).Scan(&id); err != nil {
		a.t.Fatal(err)
	}
	return id
}

func (a *api) conectar() {
	a.t.Helper()
	a.esperar(http.StatusAccepted, "POST", "/api/backups/drive/conectar",
		map[string]any{"pin": pinBueno, "client_id": clienteID, "client_secret": clienteSecreto})
	for i, quiero := range []bool{false, true} {
		if ok, err := a.svc.Sondear(a.conCaja()); err != nil || ok != quiero {
			a.t.Fatalf("Sondear #%d = %v, %v; quiero (%v, nil)", i+1, ok, err, quiero)
		}
	}
}

// RF-25 RN-21: estado, conectar (202), cancelar (204), desconectar (204), listar y reintentar.
func TestAPI_Estado_Conectar_Cancelar_Desconectar_Listar_Reintentar(t *testing.T) {
	a := nuevaAPI(t)

	if e := a.estado(); e.Estado != "DESCONECTADA" || e.TieneCliente || e.Conexion != nil {
		t.Fatalf("estado inicial = %+v; quiero DESCONECTADA sin cliente ni conexión", e)
	}

	t.Run("conectar: errores", func(t *testing.T) {
		a.codigoError("POST", "/api/backups/drive/conectar", map[string]any{"pin": pinBueno}, http.StatusBadRequest, "datos_invalidos")
		a.codigoError("POST", "/api/backups/drive/conectar", map[string]any{"pin": "12", "client_id": clienteID, "client_secret": clienteSecreto}, http.StatusBadRequest, "pin_formato")
		a.codigoError("POST", "/api/backups/drive/conectar", map[string]any{"pin": "0000", "client_id": clienteID, "client_secret": clienteSecreto}, http.StatusForbidden, "pin_incorrecto")
		a.codigoError("POST", "/api/backups/drive/conectar", "no es un objeto", http.StatusBadRequest, "datos_invalidos")
		if n := a.drv.Llamadas(falso.OpTodas); n != 0 {
			t.Errorf("los pedidos rechazados llamaron %d veces a Google", n)
		}
	})

	t.Run("conectar, ver el código y cancelar", func(t *testing.T) {
		b := a.esperar(http.StatusAccepted, "POST", "/api/backups/drive/conectar",
			map[string]any{"pin": pinBueno, "client_id": clienteID, "client_secret": clienteSecreto})
		var c struct{ Codigo, URL, Vence string }
		var raw map[string]string
		if err := json.Unmarshal(b, &raw); err != nil {
			t.Fatal(err)
		}
		c.Codigo, c.URL, c.Vence = raw["codigo_usuario"], raw["url_verificacion"], raw["vence_en"]
		if c.Codigo != falso.CodigoUsuario || c.URL != falso.URLVerificacion {
			t.Errorf("202 = %s; quiero el código %s y la URL %s", b, falso.CodigoUsuario, falso.URLVerificacion)
		}
		if _, err := time.Parse(time.RFC3339, c.Vence); err != nil {
			t.Errorf("vence_en = %q; quiero RFC 3339: %v", c.Vence, err)
		}
		if e := a.estado(); e.Conexion == nil || e.Conexion.Codigo != falso.CodigoUsuario || e.Estado != "DESCONECTADA" {
			t.Errorf("estado en curso = %+v", e)
		}
		a.esperar(http.StatusNoContent, "POST", "/api/backups/drive/conectar/cancelar", nil)
		if e := a.estado(); e.Conexion != nil {
			t.Errorf("estado tras cancelar = %+v; quiero sin conexión", e)
		}
	})

	t.Run("conectada y listado", func(t *testing.T) {
		a.conectar()
		if e := a.estado(); e.Estado != "CONECTADA" || !e.TieneCliente || e.Conexion != nil {
			t.Fatalf("estado = %+v; quiero CONECTADA con cliente y sin conexión en curso", e)
		}
		id := a.registrar(7)
		var l struct {
			Backups []struct {
				ID      int64  `json:"id"`
				TurnoID int64  `json:"turno_id"`
				Estado  string `json:"estado"`
				Archivo string `json:"archivo"`
				Tamano  int64  `json:"tamano_bytes"`
				Subida  *struct {
					Estado      string `json:"estado"`
					UltimoError string `json:"ultimo_error"`
					Intentos    int    `json:"intentos"`
				} `json:"subida"`
			} `json:"backups"`
		}
		if err := json.Unmarshal(a.esperar(http.StatusOK, "GET", "/api/backups?limite=10", nil), &l); err != nil {
			t.Fatal(err)
		}
		if len(l.Backups) != 1 || l.Backups[0].ID != id || l.Backups[0].TurnoID != 7 || l.Backups[0].Estado != "CREADO" ||
			l.Backups[0].Tamano != 1024 || l.Backups[0].Subida == nil || l.Backups[0].Subida.Estado != "PENDIENTE" {
			t.Fatalf("GET /api/backups = %+v; quiero el backup del turno 7 CREADO con subida PENDIENTE", l)
		}
		a.codigoError("GET", "/api/backups?limite=abc", nil, http.StatusBadRequest, "datos_invalidos")

		// Reintentar: solo desde ERROR.
		a.codigoError("POST", fmt.Sprintf("/api/backups/%d/reintentar", id), nil, http.StatusConflict, "no_reintentable")
		a.drv.FallarProxima(falso.OpIniciarSubida, dominio.ErrDriveLleno)
		if _, err := a.svc.ProcesarSiguiente(a.conCaja()); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(a.esperar(http.StatusOK, "GET", "/api/backups?limite=10", nil), &l); err != nil {
			t.Fatal(err)
		}
		if s := l.Backups[0].Subida; s == nil || s.Estado != "ERROR" || s.UltimoError != "drive_lleno" {
			t.Fatalf("subida = %+v; quiero ERROR drive_lleno", s)
		}
		a.esperar(http.StatusNoContent, "POST", fmt.Sprintf("/api/backups/%d/reintentar", id), nil)
		a.codigoError("POST", "/api/backups/999/reintentar", nil, http.StatusNotFound, "no_existe")
		a.codigoError("POST", "/api/backups/abc/reintentar", nil, http.StatusBadRequest, "datos_invalidos")
	})

	t.Run("desconectar", func(t *testing.T) {
		a.codigoError("POST", "/api/backups/drive/desconectar", map[string]any{"pin": "0000"}, http.StatusForbidden, "pin_incorrecto")
		a.codigoError("POST", "/api/backups/drive/desconectar", map[string]any{"pin": "1"}, http.StatusBadRequest, "pin_formato")
		a.esperar(http.StatusNoContent, "POST", "/api/backups/drive/desconectar", map[string]any{"pin": pinBueno})
		if e := a.estado(); e.Estado != "DESCONECTADA" {
			t.Errorf("estado tras desconectar = %+v", e)
		}
	})

	t.Run("sin sesión 401 y origen ajeno 403 en cada ruta", func(t *testing.T) {
		rutas := []struct{ metodo, ruta string }{
			{"GET", "/api/backups/drive"}, {"POST", "/api/backups/drive/conectar"}, {"POST", "/api/backups/drive/conectar/cancelar"},
			{"POST", "/api/backups/drive/desconectar"}, {"GET", "/api/backups?limite=10"}, {"POST", "/api/backups/1/reintentar"},
		}
		antes := a.drv.Llamadas(falso.OpTodas)
		for _, r := range rutas {
			if s, b := a.pedir(r.metodo, r.ruta, map[string]any{"pin": pinBueno}, opciones{sinCookie: true}); s != http.StatusUnauthorized {
				t.Errorf("%s %s sin cookie = %d %s; quiero 401", r.metodo, r.ruta, s, b)
			}
			if s, b := a.pedir(r.metodo, r.ruta, map[string]any{"pin": pinBueno}, opciones{origen: "http://evil.example"}); s != http.StatusForbidden {
				t.Errorf("%s %s con origen ajeno = %d %s; quiero 403", r.metodo, r.ruta, s, b)
			}
		}
		if a.drv.Llamadas(falso.OpTodas) != antes {
			t.Error("un pedido rechazado llegó a Google")
		}
	})
}

// RNF-04: ni la API, ni el log, ni la auditoría llevan client_secret, refresh_token,
// access_token, device_code, URL de sesión ni client_id (aun cuando Drive devuelve un
// error con esos datos adentro).
func TestSecretos_NuncaEnLogsNiAPI(t *testing.T) {
	sembrados := func(a *api) []string {
		return []string{clienteSecreto, clienteID, falso.RefreshToken, falso.AccessToken, falso.DeviceCodePrefijo, falso.URLSesion, "upload_id="}
	}
	fugas := func(a *api, texto string) []string {
		var out []string
		for _, s := range sembrados(a) {
			if strings.Contains(texto, s) {
				out = append(out, s)
			}
		}
		return out
	}

	t.Run("el detector detecta un secreto sembrado", func(t *testing.T) {
		a := nuevaAPI(t)
		a.logs.WriteString(`{"msg":"x","detalle":"` + falso.RefreshToken + `"}`)
		if len(fugas(a, a.logs.String())) == 0 {
			t.Fatal("el detector no encontró un secreto sembrado en el log")
		}
		if len(fugas(a, "nada que ver")) != 0 {
			t.Fatal("el detector acusa un texto limpio")
		}
	})

	a := nuevaAPI(t)
	a.conectar()
	id := a.registrar(7)
	// Drive responde con errores que traen los secretos en el texto: el servicio no los
	// puede copiar al log ni a la base.
	veneno := fmt.Errorf("%w: access_token=%s refresh_token=%s sesion=%s", dominio.ErrServidor, falso.AccessToken, falso.RefreshToken, falso.URLSesion)
	a.drv.FallarProxima(falso.OpGenerarID, veneno)
	_, _ = a.svc.ProcesarSiguiente(a.conCaja())
	a.reloj.Avanzar(time.Hour)
	a.drv.FallarProxima(falso.OpIniciarSubida, fmt.Errorf("%w: %s", dominio.ErrRechazado, falso.URLSesion))
	_, _ = a.svc.ProcesarSiguiente(a.conCaja())
	a.esperar(http.StatusNoContent, "POST", fmt.Sprintf("/api/backups/%d/reintentar", id), nil)
	a.reloj.Avanzar(time.Hour)
	_, _ = a.svc.ProcesarSiguiente(a.conCaja())
	a.esperar(http.StatusOK, "GET", "/api/backups/drive", nil)
	a.esperar(http.StatusOK, "GET", "/api/backups?limite=10", nil)
	a.codigoError("POST", "/api/backups/drive/desconectar", map[string]any{"pin": "0000"}, http.StatusForbidden, "pin_incorrecto")
	a.esperar(http.StatusNoContent, "POST", "/api/backups/drive/desconectar", map[string]any{"pin": pinBueno})

	var aud sql.NullString
	if err := a.base.Lector().QueryRowContext(t.Context(),
		"SELECT group_concat(accion || entidad || detalle_json, '|') FROM log_auditoria").Scan(&aud); err != nil {
		t.Fatal(err)
	}
	for nombre, texto := range map[string]string{"cuerpos de la API": a.cuerpos.String(), "registro (slog)": a.logs.String(), "log_auditoria": aud.String} {
		if f := fugas(a, texto); len(f) > 0 {
			t.Errorf("%s contiene %q", nombre, f)
		}
	}
	if a.logs.Len() == 0 {
		t.Error("el flujo no escribió nada en el log: la prueba no ve lo que debería (¿se registra el motivo de cada falla?)")
	}
	if a.cuerpos.Len() == 0 {
		t.Error("la API no respondió nada")
	}
}
