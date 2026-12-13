package google_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/backups/adaptadores/google"
	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/shared/reloj"
)

// Pruebas de la tanda B de T-PC4-03 (httptest; nunca Google real).
// RF-25 RN-07 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive"

const (
	tokAcceso  = "ya29.TOKEN-DE-ACCESO-SECRETO"
	tokRefresh = "1//REFRESH-SECRETO"
	cliID      = "123-abc.apps.googleusercontent.com"
	cliSecreto = "GOCSPX-CLIENT-SECRETO"
)

// pedido es lo que vio un servidor falso, ya leido.
type pedido struct {
	Metodo, Ruta, URL, UA, Auth string
	Cabeceras                   http.Header
	Cuerpo                      string
	Form                        url.Values
}

// registro captura todos los pedidos de un servidor.
type registro struct {
	mu sync.Mutex
	ps []pedido
}

func (r *registro) todos() []pedido {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]pedido(nil), r.ps...)
}

func (r *registro) cuantos() int { return len(r.todos()) }

// servidor levanta un httptest que registra cada pedido y delega en h.
func servidor(t *testing.T, h func(w http.ResponseWriter, p pedido)) (*httptest.Server, *registro) {
	t.Helper()
	reg := &registro{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		p := pedido{
			Metodo: r.Method, Ruta: r.URL.Path, URL: r.URL.String(), UA: r.UserAgent(),
			Auth: r.Header.Get("Authorization"), Cabeceras: r.Header.Clone(), Cuerpo: string(b),
		}
		if strings.Contains(r.Header.Get("Content-Type"), "x-www-form-urlencoded") {
			p.Form, _ = url.ParseQuery(string(b))
		}
		reg.mu.Lock()
		reg.ps = append(reg.ps, p)
		reg.mu.Unlock()
		h(w, p)
	}))
	t.Cleanup(srv.Close)
	return srv, reg
}

func json(w http.ResponseWriter, estado int, cuerpo string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(estado)
	_, _ = io.WriteString(w, cuerpo)
}

func cfg(oauth, api string) google.Config {
	return google.Config{OAuthURL: oauth, APIURL: api, Version: "9.9.9"}
}

// fuenteFija entrega siempre el mismo token y cuenta las invalidaciones.
type fuenteFija struct {
	mu          sync.Mutex
	tok         string
	invalidadas int
}

func (f *fuenteFija) Token(context.Context) (string, error) { return f.tok, nil }
func (f *fuenteFija) Invalidar() {
	f.mu.Lock()
	f.invalidadas++
	f.mu.Unlock()
}

// archivos arma el adaptador de archivos contra api con un token fijo.
func archivos(api string) *google.Archivos {
	return google.NuevoArchivos(cfg("http://127.0.0.1:1", api), &fuenteFija{tok: tokAcceso})
}

func esError(t *testing.T, err, objetivo error) {
	t.Helper()
	if !errors.Is(err, objetivo) {
		t.Fatalf("error = %v; se esperaba %v", err, objetivo)
	}
}

// Reloj en la fecha de los ejemplos del documento (turno 7).
func relojPrueba() *reloj.Falso {
	return reloj.NuevoFalso(time.Date(2026, 12, 12, 15, 0, 0, 0, time.UTC))
}

var _ = time.Second
var _ dominio.ClienteOAuth

// flujoCompleto recorre todos los metodos contra servidores que responden bien.
func flujoCompleto(t *testing.T, oauth, api *httptest.Server) {
	t.Helper()
	ctx := context.Background()
	cli := dominio.ClienteOAuth{ClientID: cliID, ClientSecret: cliSecreto}
	au := google.NuevaAutorizacion(cfg(oauth.URL, api.URL))
	if _, err := au.PedirCodigo(ctx, cliID); err != nil {
		t.Fatalf("PedirCodigo: %v", err)
	}
	if _, err := au.Sondear(ctx, cli, "DEVICE-CODE-SECRETO"); err != nil {
		t.Fatalf("Sondear: %v", err)
	}
	if _, err := au.Refrescar(ctx, cli, tokRefresh); err != nil {
		t.Fatalf("Refrescar: %v", err)
	}
	if err := au.Revocar(ctx, tokRefresh); err != nil {
		t.Fatalf("Revocar: %v", err)
	}
	ar := google.NuevoArchivos(cfg(oauth.URL, api.URL), &fuenteFija{tok: tokAcceso})
	id, err := ar.GenerarID(ctx)
	if err != nil {
		t.Fatalf("GenerarID: %v", err)
	}
	if err := ar.CrearCarpeta(ctx, id, "POS Backups"); err != nil {
		t.Fatalf("CrearCarpeta: %v", err)
	}
	ses, err := ar.IniciarSubida(ctx, dominio.MetaSubida{ID: id, Nombre: "pos-backup-20261212-turno7.posbkp",
		CarpetaID: "CARPETA1", Total: 10, AppProperties: map[string]string{"turno": "7", "sha256": "ab"}})
	if err != nil {
		t.Fatalf("IniciarSubida: %v", err)
	}
	if _, err := ar.SubirTrozo(ctx, ses, 0, []byte("0123456789"), 10); err != nil {
		t.Fatalf("SubirTrozo: %v", err)
	}
	if _, err := ar.Obtener(ctx, id); err != nil {
		t.Fatalf("Obtener: %v", err)
	}
}

// servidoresFelices responde bien a todo el flujo; la sesion de subida vive en el mismo host de la API.
func servidoresFelices(t *testing.T) (oauth, api *httptest.Server, ro, ra *registro) {
	oauth, ro = servidor(t, func(w http.ResponseWriter, p pedido) {
		switch p.Ruta {
		case "/device/code":
			json(w, 200, `{"device_code":"DEVICE-CODE-SECRETO","user_code":"ABCD-EFGH","verification_url":"https://www.google.com/device","expires_in":1800,"interval":5}`)
		case "/token":
			if p.Form.Get("grant_type") == "refresh_token" {
				json(w, 200, `{"access_token":"`+tokAcceso+`","expires_in":3599,"token_type":"Bearer"}`)
				return
			}
			json(w, 200, `{"access_token":"`+tokAcceso+`","refresh_token":"`+tokRefresh+`","expires_in":3599,"token_type":"Bearer"}`)
		default:
			w.WriteHeader(200)
		}
	})
	var base string
	api, ra = servidor(t, func(w http.ResponseWriter, p pedido) {
		switch {
		case strings.HasSuffix(p.Ruta, "/generateIds"):
			json(w, 200, `{"ids":["ID-GENERADO-1"]}`)
		case p.Ruta == "/upload/drive/v3/files":
			w.Header().Set("Location", base+"/upload/sesion/S1")
			w.WriteHeader(200)
		case strings.HasPrefix(p.Ruta, "/upload/sesion/"):
			json(w, 200, `{"id":"ID-GENERADO-1","name":"x","size":"10"}`)
		case p.Metodo == http.MethodGet:
			json(w, 200, `{"id":"ID-GENERADO-1","name":"x","size":"10","sha256Checksum":"ab"}`)
		default:
			json(w, 200, `{"id":"ID-GENERADO-1"}`)
		}
	})
	base = api.URL
	return
}

// RF-25 RNF-04 @PC-4 HU-06 "Backup del Cierre Z en Drive" (token solo en Authorization)
func TestCliente_TokenSoloEnAuthorization(t *testing.T) {
	oauth, api, ro, ra := servidoresFelices(t)
	flujoCompleto(t, oauth, api)

	vistos := map[string]int{}
	for _, p := range append(ro.todos(), ra.todos()...) {
		vistos[p.Ruta]++
		if p.UA != "POS-Almacen/9.9.9" {
			t.Errorf("%s: User-Agent = %q", p.Ruta, p.UA)
		}
		for _, secreto := range []string{tokAcceso, tokRefresh, cliSecreto, "DEVICE-CODE-SECRETO"} {
			if strings.Contains(p.UA, secreto) || strings.Contains(p.URL, secreto) {
				t.Errorf("%s: un secreto viaja en la URL o el User-Agent", p.Ruta)
			}
		}
		// El access token no va en ningun cuerpo.
		if strings.Contains(p.Cuerpo, tokAcceso) {
			t.Errorf("%s: el access token viaja en el cuerpo", p.Ruta)
		}
		// El client_secret solo en /token (sondeo y refresco).
		if strings.Contains(p.Cuerpo, cliSecreto) && p.Ruta != "/token" {
			t.Errorf("%s: client_secret fuera de /token", p.Ruta)
		}
		// El refresh token solo al refrescar y revocar.
		if strings.Contains(p.Cuerpo, tokRefresh) && p.Ruta != "/token" && p.Ruta != "/revoke" {
			t.Errorf("%s: refresh token fuera de /token y /revoke", p.Ruta)
		}
		// El device_code solo al sondear.
		if strings.Contains(p.Cuerpo, "DEVICE-CODE-SECRETO") && p.Form.Get("grant_type") == "refresh_token" {
			t.Errorf("device_code en el refresco")
		}
	}
	// Todo pedido a Drive lleva el token en Authorization.
	for _, p := range ra.todos() {
		if p.Auth != "Bearer "+tokAcceso {
			t.Errorf("%s %s: Authorization = %q", p.Metodo, p.Ruta, p.Auth)
		}
	}
	// Los pedidos de OAuth no llevan Authorization.
	for _, p := range ro.todos() {
		if p.Auth != "" {
			t.Errorf("%s: OAuth no debe llevar Authorization", p.Ruta)
		}
	}
	// client_secret: lo lleva el sondeo y el refresco, y solo ellos.
	conSecreto := 0
	for _, p := range ro.todos() {
		if strings.Contains(p.Cuerpo, cliSecreto) {
			conSecreto++
		}
	}
	if conSecreto != 2 {
		t.Errorf("client_secret en %d pedidos; se esperaban 2 (sondeo y refresco)", conSecreto)
	}
	if vistos["/device/code"] != 1 || vistos["/revoke"] != 1 {
		t.Errorf("pedidos OAuth inesperados: %v", vistos)
	}
}

// RF-25 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (sin internet)
func TestCliente_SinRed_ErrSinRed(t *testing.T) {
	cerrado := httptest.NewServer(http.NotFoundHandler())
	url := cerrado.URL
	cerrado.Close()
	ctx := context.Background()
	au := google.NuevaAutorizacion(cfg(url, url))
	ar := archivos(url)
	cli := dominio.ClienteOAuth{ClientID: cliID, ClientSecret: cliSecreto}

	_, e1 := au.PedirCodigo(ctx, cliID)
	_, e2 := au.Sondear(ctx, cli, "dc")
	_, e3 := au.Refrescar(ctx, cli, tokRefresh)
	e4 := au.Revocar(ctx, tokRefresh)
	_, e5 := ar.GenerarID(ctx)
	e6 := ar.CrearCarpeta(ctx, "id", "POS Backups")
	_, e7 := ar.Obtener(ctx, "id")
	_, e8 := ar.IniciarSubida(ctx, dominio.MetaSubida{ID: "id", Nombre: "n", Total: 1})
	_, e9 := ar.SubirTrozo(ctx, url+"/upload/sesion/S1", 0, []byte("x"), 1)
	_, e10 := ar.ConsultarSubida(ctx, url+"/upload/sesion/S1", 1)
	for i, e := range []error{e1, e2, e3, e4, e5, e6, e7, e8, e9, e10} {
		if !errors.Is(e, dominio.ErrSinRed) {
			t.Errorf("metodo %d: error = %v; se esperaba ErrSinRed", i+1, e)
		}
	}
}

func errorsAs(err error, objetivo any) bool { return errors.As(err, objetivo) }
