package google

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

// Autorizacion implementa dominio.AutorizacionDrive (device flow, host oauth2).
type Autorizacion struct{ c *cliente }

func NuevaAutorizacion(cfg Config) *Autorizacion { return &Autorizacion{c: nuevoCliente(cfg)} }

func (a *Autorizacion) form(ctx context.Context, ruta string, f url.Values) (*respuesta, error) {
	return a.c.enviar(ctx, plazoPedido, http.MethodPost, a.c.oauth+ruta,
		map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, []byte(f.Encode()), "")
}

// errorOAuth lee el campo "error" del cuerpo ("" si no se puede).
func errorOAuth(r *respuesta) string {
	var e struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(r.cuerpo, &e)
	return e.Error
}

// traducir mapea un error de oauth2 (fuera del sondeo) a los errores tipados.
func traducirOAuth(r *respuesta) error {
	cod := errorOAuth(r)
	switch {
	case cod == "invalid_grant":
		return dominio.ErrReautorizar
	case r.estado == http.StatusTooManyRequests || cod == "rate_limit_exceeded":
		return dominio.ErrLimite{RetryAfter: retryAfter(r.h, time.Now())}
	case r.estado >= 500:
		return dominio.ErrServidor
	}
	return dominio.ErrRechazado
}

type respToken struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

func (a *Autorizacion) PedirCodigo(ctx context.Context, clientID string) (dominio.CodigoDispositivo, error) {
	r, err := a.form(ctx, "/device/code", url.Values{"client_id": {clientID}, "scope": {dominio.AlcanceDrive}})
	if err != nil {
		return dominio.CodigoDispositivo{}, err
	}
	if !r.exito() {
		return dominio.CodigoDispositivo{}, traducirOAuth(r)
	}
	var d struct {
		DeviceCode      string `json:"device_code"`
		UserCode        string `json:"user_code"`
		VerificationURL string `json:"verification_url"`
		ExpiresIn       int64  `json:"expires_in"`
		Interval        int64  `json:"interval"`
	}
	if json.Unmarshal(r.cuerpo, &d) != nil || d.DeviceCode == "" || d.UserCode == "" {
		return dominio.CodigoDispositivo{}, dominio.ErrRechazado
	}
	// La URL se le muestra al Duenio para que ingrese el codigo: solo https en Google.
	if !urlDeGoogle(d.VerificationURL) {
		return dominio.CodigoDispositivo{}, dominio.ErrRechazado
	}
	return dominio.CodigoDispositivo{
		DeviceCode: registro.Secreto(d.DeviceCode), CodigoUsuario: d.UserCode, URLVerificacion: d.VerificationURL,
		ExpiraEn: time.Duration(d.ExpiresIn) * time.Second, Intervalo: time.Duration(d.Interval) * time.Second,
	}, nil
}

// urlDeGoogle dice si u es https (puerto 443 o ninguno) y de un host google.com (o subdominio).
func urlDeGoogle(u string) bool {
	p, err := url.Parse(u)
	if err != nil || p.Scheme != "https" || p.User != nil || (p.Port() != "" && p.Port() != "443") {
		return false
	}
	h := strings.ToLower(p.Hostname())
	return h == "google.com" || strings.HasSuffix(h, ".google.com")
}

func (a *Autorizacion) Sondear(ctx context.Context, cli dominio.ClienteOAuth, deviceCode string) (dominio.TokensDrive, error) {
	r, err := a.form(ctx, "/token", url.Values{
		"client_id": {cli.ClientID}, "client_secret": {string(cli.ClientSecret)},
		"device_code": {deviceCode}, "grant_type": {"urn:ietf:params:oauth:grant-type:device_code"},
	})
	if err != nil {
		return dominio.TokensDrive{}, err
	}
	if !r.exito() {
		switch errorOAuth(r) {
		case "authorization_pending":
			return dominio.TokensDrive{}, dominio.ErrAutorizacionPendiente
		case "slow_down":
			return dominio.TokensDrive{}, dominio.ErrSondearMasLento
		case "access_denied":
			return dominio.TokensDrive{}, dominio.ErrAccesoDenegado
		}
		if r.estado == 428 {
			return dominio.TokensDrive{}, dominio.ErrAutorizacionPendiente
		}
		return dominio.TokensDrive{}, traducirOAuth(r)
	}
	var t respToken
	if json.Unmarshal(r.cuerpo, &t) != nil || t.AccessToken == "" || t.RefreshToken == "" {
		return dominio.TokensDrive{}, dominio.ErrRechazado
	}
	return dominio.TokensDrive{AccessToken: registro.Secreto(t.AccessToken), RefreshToken: registro.Secreto(t.RefreshToken),
		ExpiraEn: time.Duration(t.ExpiresIn) * time.Second}, nil
}

func (a *Autorizacion) Refrescar(ctx context.Context, cli dominio.ClienteOAuth, refreshToken string) (dominio.AccesoDrive, error) {
	r, err := a.form(ctx, "/token", url.Values{
		"client_id": {cli.ClientID}, "client_secret": {string(cli.ClientSecret)},
		"refresh_token": {refreshToken}, "grant_type": {"refresh_token"},
	})
	if err != nil {
		return dominio.AccesoDrive{}, err
	}
	if !r.exito() {
		return dominio.AccesoDrive{}, traducirOAuth(r)
	}
	var t respToken
	if json.Unmarshal(r.cuerpo, &t) != nil || t.AccessToken == "" {
		return dominio.AccesoDrive{}, dominio.ErrRechazado
	}
	return dominio.AccesoDrive{AccessToken: registro.Secreto(t.AccessToken), ExpiraEn: time.Duration(t.ExpiresIn) * time.Second}, nil
}

func (a *Autorizacion) Revocar(ctx context.Context, token string) error {
	r, err := a.form(ctx, "/revoke", url.Values{"token": {token}})
	if err != nil {
		return err
	}
	if !r.exito() {
		return traducirOAuth(r)
	}
	return nil
}

// CredencialesFn entrega el cliente OAuth y el refresh token vigentes (lectura
// perezosa de los secretos cifrados).
type CredencialesFn func(ctx context.Context) (dominio.ClienteOAuth, string, error)

// margenRenovar es cuanto antes de vencer se renueva el access token.
const margenRenovar = 60 * time.Second

// FuenteToken implementa dominio.FuenteToken con cache en memoria.
type FuenteToken struct {
	auth  dominio.AutorizacionDrive
	creds CredencialesFn
	reloj reloj.Reloj

	mu    sync.Mutex
	token registro.Secreto
	vence time.Time
}

func NuevaFuenteToken(auth dominio.AutorizacionDrive, creds CredencialesFn, r reloj.Reloj) *FuenteToken {
	return &FuenteToken{auth: auth, creds: creds, reloj: r}
}

func (f *FuenteToken) Token(ctx context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.token != "" && f.reloj.Ahora().Before(f.vence.Add(-margenRenovar)) {
		return string(f.token), nil
	}
	cli, refresh, err := f.creds(ctx)
	if err != nil {
		return "", err
	}
	acc, err := f.auth.Refrescar(ctx, cli, refresh)
	if err != nil {
		f.token = ""
		return "", err
	}
	f.token = acc.AccessToken
	f.vence = f.reloj.Ahora().Add(acc.ExpiraEn)
	return string(f.token), nil
}

func (f *FuenteToken) Invalidar() {
	f.mu.Lock()
	f.token = ""
	f.mu.Unlock()
}
