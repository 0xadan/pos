package google_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"pos/backend/internal/backups/adaptadores/google"
	"pos/backend/internal/backups/dominio"
)

// RF-25 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (autorizacion de dispositivo)
func TestOAuth_PedirCodigoYSondear(t *testing.T) {
	ctx := context.Background()
	cli := dominio.ClienteOAuth{ClientID: cliID, ClientSecret: cliSecreto}

	t.Run("pide el codigo con scope drive.file unicamente", func(t *testing.T) {
		srv, reg := servidor(t, func(w http.ResponseWriter, p pedido) {
			json(w, 200, `{"device_code":"DC","user_code":"ABCD-EFGH","verification_url":"https://www.google.com/device","expires_in":1800,"interval":5}`)
		})
		c, err := google.NuevaAutorizacion(cfg(srv.URL, srv.URL)).PedirCodigo(ctx, cliID)
		if err != nil {
			t.Fatal(err)
		}
		want := dominio.CodigoDispositivo{DeviceCode: "DC", CodigoUsuario: "ABCD-EFGH",
			URLVerificacion: "https://www.google.com/device", ExpiraEn: 1800 * time.Second, Intervalo: 5 * time.Second}
		if c != want {
			t.Fatalf("codigo = %+v", c)
		}
		p := reg.todos()[0]
		if p.Metodo != http.MethodPost || p.Ruta != "/device/code" {
			t.Fatalf("pedido = %s %s", p.Metodo, p.Ruta)
		}
		if p.Form.Get("client_id") != cliID || p.Form.Get("scope") != "https://www.googleapis.com/auth/drive.file" {
			t.Fatalf("form = %v", p.Form)
		}
		if p.Form.Get("client_secret") != "" {
			t.Fatal("device/code no lleva client_secret")
		}
	})

	t.Run("limite al pedir el codigo", func(t *testing.T) {
		srv, _ := servidor(t, func(w http.ResponseWriter, p pedido) {
			json(w, 403, `{"error":"rate_limit_exceeded"}`)
		})
		_, err := google.NuevaAutorizacion(cfg(srv.URL, srv.URL)).PedirCodigo(ctx, cliID)
		var lim dominio.ErrLimite
		if !errorsAs(err, &lim) {
			t.Fatalf("error = %v; se esperaba ErrLimite", err)
		}
	})

	casos := []struct {
		nombre string
		estado int
		cuerpo string
		err    error
	}{
		{"pendiente (428)", 428, `{"error":"authorization_pending"}`, dominio.ErrAutorizacionPendiente},
		{"slow_down (403)", 403, `{"error":"slow_down"}`, dominio.ErrSondearMasLento},
		{"access_denied (403)", 403, `{"error":"access_denied"}`, dominio.ErrAccesoDenegado},
		{"invalid_grant", 400, `{"error":"invalid_grant"}`, dominio.ErrReautorizar},
		{"invalid_client (401)", 401, `{"error":"invalid_client"}`, dominio.ErrRechazado},
		{"servidor 503", 503, `{"error":"backend_error"}`, dominio.ErrServidor},
	}
	for _, c := range casos {
		t.Run("sondeo "+c.nombre, func(t *testing.T) {
			srv, _ := servidor(t, func(w http.ResponseWriter, p pedido) { json(w, c.estado, c.cuerpo) })
			_, err := google.NuevaAutorizacion(cfg(srv.URL, srv.URL)).Sondear(ctx, cli, "DC")
			esError(t, err, c.err)
		})
	}

	t.Run("sondeo con exito", func(t *testing.T) {
		srv, reg := servidor(t, func(w http.ResponseWriter, p pedido) {
			json(w, 200, `{"access_token":"AT","refresh_token":"RT","expires_in":3599,"scope":"https://www.googleapis.com/auth/drive.file","token_type":"Bearer"}`)
		})
		tk, err := google.NuevaAutorizacion(cfg(srv.URL, srv.URL)).Sondear(ctx, cli, "DC")
		if err != nil {
			t.Fatal(err)
		}
		if tk != (dominio.TokensDrive{AccessToken: "AT", RefreshToken: "RT", ExpiraEn: 3599 * time.Second}) {
			t.Fatalf("tokens = %+v", tk)
		}
		f := reg.todos()[0].Form
		if f.Get("client_id") != cliID || f.Get("client_secret") != cliSecreto || f.Get("device_code") != "DC" ||
			f.Get("grant_type") != "urn:ietf:params:oauth:grant-type:device_code" {
			t.Fatalf("form = %v", f)
		}
	})
}

// RF-25 @PC-4 HU-06 "Backup del Cierre Z en Drive" (invalid_grant: hay que reconectar)
func TestOAuth_Refrescar_InvalidGrant(t *testing.T) {
	ctx := context.Background()
	srv, reg := servidor(t, func(w http.ResponseWriter, p pedido) {
		json(w, 400, `{"error":"invalid_grant","error_description":"Token has been expired or revoked."}`)
	})
	au := google.NuevaAutorizacion(cfg(srv.URL, srv.URL))
	_, err := au.Refrescar(ctx, dominio.ClienteOAuth{ClientID: cliID, ClientSecret: cliSecreto}, tokRefresh)
	esError(t, err, dominio.ErrReautorizar)
	f := reg.todos()[0].Form
	if f.Get("grant_type") != "refresh_token" || f.Get("refresh_token") != tokRefresh ||
		f.Get("client_id") != cliID || f.Get("client_secret") != cliSecreto {
		t.Fatalf("form = %v", f)
	}

	// La fuente de tokens propaga ErrReautorizar sin reintentar.
	fuente := google.NuevaFuenteToken(au, credenciales(), relojPrueba())
	_, err = fuente.Token(ctx)
	esError(t, err, dominio.ErrReautorizar)
}

func credenciales() google.CredencialesFn {
	return func(context.Context) (dominio.ClienteOAuth, string, error) {
		return dominio.ClienteOAuth{ClientID: cliID, ClientSecret: cliSecreto}, tokRefresh, nil
	}
}

// RF-25 @PC-4 HU-06 "Backup del Cierre Z en Drive" (token en memoria, renueva 60 s antes)
func TestOAuth_RefrescarAntesDeVencer(t *testing.T) {
	ctx := context.Background()
	n := 0
	srv, reg := servidor(t, func(w http.ResponseWriter, p pedido) {
		n++
		json(w, 200, `{"access_token":"AT-`+string(rune('0'+n))+`","expires_in":3600,"token_type":"Bearer"}`)
	})
	r := relojPrueba()
	fuente := google.NuevaFuenteToken(google.NuevaAutorizacion(cfg(srv.URL, srv.URL)), credenciales(), r)

	t1, err := fuente.Token(ctx)
	if err != nil || t1 != "AT-1" {
		t.Fatalf("primer token = %q, %v", t1, err)
	}
	r.Avanzar(3539 * time.Second) // faltan 61 s: sigue vigente
	if t2, _ := fuente.Token(ctx); t2 != "AT-1" || reg.cuantos() != 1 {
		t.Fatalf("a 61 s de vencer no se debia refrescar (token %q, pedidos %d)", t2, reg.cuantos())
	}
	r.Avanzar(2 * time.Second) // faltan 59 s: se renueva
	if t3, _ := fuente.Token(ctx); t3 != "AT-2" || reg.cuantos() != 2 {
		t.Fatalf("a 59 s de vencer se debia refrescar (token %q, pedidos %d)", t3, reg.cuantos())
	}
}

// RF-25 @PC-4 HU-06 "Backup del Cierre Z en Drive" (401: refresca una sola vez)
func TestOAuth_401RefrescaUnaSolaVez(t *testing.T) {
	ctx := context.Background()
	n := 0
	oauth, ro := servidor(t, func(w http.ResponseWriter, p pedido) {
		n++
		json(w, 200, `{"access_token":"AT-`+string(rune('0'+n))+`","expires_in":3600}`)
	})

	t.Run("el segundo token sirve", func(t *testing.T) {
		n = 0
		api, ra := servidor(t, func(w http.ResponseWriter, p pedido) {
			if p.Auth == "Bearer AT-1" {
				json(w, 401, `{"error":{"code":401,"message":"Invalid Credentials"}}`)
				return
			}
			json(w, 200, `{"ids":["ID1"]}`)
		})
		fuente := google.NuevaFuenteToken(google.NuevaAutorizacion(cfg(oauth.URL, api.URL)), credenciales(), relojPrueba())
		id, err := google.NuevoArchivos(cfg(oauth.URL, api.URL), fuente).GenerarID(ctx)
		if err != nil || id != "ID1" {
			t.Fatalf("GenerarID = %q, %v", id, err)
		}
		if ra.cuantos() != 2 || ro.cuantos() != 2 {
			t.Fatalf("pedidos a Drive %d y refrescos %d; se esperaban 2 y 2", ra.cuantos(), ro.cuantos())
		}
	})

	t.Run("si sigue el 401 no insiste", func(t *testing.T) {
		n = 0
		antes := ro.cuantos()
		api, ra := servidor(t, func(w http.ResponseWriter, p pedido) { json(w, 401, `{"error":{"code":401}}`) })
		fuente := google.NuevaFuenteToken(google.NuevaAutorizacion(cfg(oauth.URL, api.URL)), credenciales(), relojPrueba())
		_, err := google.NuevoArchivos(cfg(oauth.URL, api.URL), fuente).GenerarID(ctx)
		esError(t, err, dominio.ErrNoAutorizado)
		if ra.cuantos() != 2 || ro.cuantos()-antes != 2 {
			t.Fatalf("pedidos a Drive %d y refrescos %d; se esperaban 2 y 2", ra.cuantos(), ro.cuantos()-antes)
		}
	})

	t.Run("invalida la fuente una vez", func(t *testing.T) {
		api, _ := servidor(t, func(w http.ResponseWriter, p pedido) { json(w, 401, `{}`) })
		f := &fuenteFija{tok: "T"}
		_, err := google.NuevoArchivos(cfg(oauth.URL, api.URL), f).GenerarID(ctx)
		esError(t, err, dominio.ErrNoAutorizado)
		if f.invalidadas != 1 {
			t.Fatalf("invalidaciones = %d; se esperaba 1", f.invalidadas)
		}
	})
}

// RF-25 (revision T-PC4-03, hallazgo 9): la URL que se le muestra al Duenio
// tiene que ser https de google.com.
func TestOAuth_PedirCodigo_URLDeVerificacionInvalida(t *testing.T) {
	for _, url := range []string{"http://www.google.com/device", "https://google.com.evil.example/device", "https://evil.example/device", "javascript:alert(1)", "https://www.google.com:8443/device", ""} {
		srv, _ := servidor(t, func(w http.ResponseWriter, p pedido) {
			json(w, 200, `{"device_code":"DC","user_code":"ABCD-EFGH","verification_url":"`+url+`","expires_in":1800,"interval":5}`)
		})
		_, err := google.NuevaAutorizacion(cfg(srv.URL, srv.URL)).PedirCodigo(context.Background(), cliID)
		if !errors.Is(err, dominio.ErrRechazado) {
			t.Errorf("verification_url %q: error = %v; quiero ErrRechazado", url, err)
		}
	}
}
