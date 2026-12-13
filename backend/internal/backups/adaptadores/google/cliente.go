// Package google: adaptador real de Drive con net/http, sin SDK (RF-25).
//
// Reglas: sin redirecciones, User-Agent POS-Almacen/<version>, 10 s por pedido
// y 2 min por trozo, el access token solo en Authorization, el client_secret
// solo al sondear o refrescar y la URL de sesion solo del host de la API.
// Nunca se loguea nada: los errores no llevan URLs ni cuerpos (la URL de sesion
// es una credencial).
package google

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/backups/dominio"
)

const (
	plazoPedido  = 10 * time.Second
	plazoTrozo   = 2 * time.Minute
	maxRespuesta = 1 << 20

	oauthPorDefecto = "https://oauth2.googleapis.com"
	apiPorDefecto   = "https://www.googleapis.com"
)

// Config: hosts base configurables (en pruebas, httptest).
type Config struct {
	OAuthURL string       // por defecto https://oauth2.googleapis.com
	APIURL   string       // por defecto https://www.googleapis.com
	Version  string       // User-Agent: POS-Almacen/<Version>
	HTTP     *http.Client // nil: cliente propio, sin redirecciones
}

// cliente es lo comun a los dos adaptadores.
type cliente struct {
	http  *http.Client
	oauth string
	api   string
	ua    string
}

func nuevoCliente(cfg Config) *cliente {
	c := &cliente{oauth: strings.TrimRight(cfg.OAuthURL, "/"), api: strings.TrimRight(cfg.APIURL, "/")}
	if c.oauth == "" {
		c.oauth = oauthPorDefecto
	}
	if c.api == "" {
		c.api = apiPorDefecto
	}
	v := cfg.Version
	if v == "" {
		v = "dev"
	}
	c.ua = "POS-Almacen/" + v
	var base http.Client
	if cfg.HTTP != nil {
		base = *cfg.HTTP // copia: no tocamos el cliente del llamador
	}
	base.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	c.http = &base
	return c
}

// respuesta es el resultado ya leido de un pedido.
type respuesta struct {
	estado int
	h      http.Header
	cuerpo []byte
}

// enviar hace un pedido con plazo propio. token vacio = sin Authorization.
// Falla de red o plazo vencido = ErrSinRed (sin envolver el error original,
// que trae la URL); si el contexto del llamador se cancelo, devuelve ese error.
func (c *cliente) enviar(ctx context.Context, plazo time.Duration, metodo, destino string,
	cab map[string]string, cuerpo []byte, token string) (*respuesta, error) {
	ctx2, cancelar := context.WithTimeout(ctx, plazo)
	defer cancelar()
	var rd io.Reader
	if cuerpo != nil {
		rd = bytes.NewReader(cuerpo)
	}
	req, err := http.NewRequestWithContext(ctx2, metodo, destino, rd)
	if err != nil {
		return nil, dominio.ErrRechazado
	}
	req.Header.Set("User-Agent", c.ua)
	for k, v := range cab {
		req.Header.Set(k, v)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		return nil, dominio.ErrSinRed
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxRespuesta))
	if err != nil {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		return nil, dominio.ErrSinRed
	}
	return &respuesta{estado: resp.StatusCode, h: resp.Header, cuerpo: b}, nil
}

func (r *respuesta) exito() bool { return r.estado >= 200 && r.estado < 300 }

// retryAfter lee el encabezado Retry-After (segundos o fecha); 0 si no viene.
func retryAfter(h http.Header, ahora time.Time) time.Duration {
	v := strings.TrimSpace(h.Get("Retry-After"))
	if v == "" {
		return 0
	}
	if s, err := strconv.Atoi(v); err == nil && s > 0 {
		return time.Duration(s) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil && t.After(ahora) {
		return t.Sub(ahora)
	}
	return 0
}

// motivosDrive junta los "reason" del cuerpo de error de la API de Drive.
func motivosDrive(cuerpo []byte) []string {
	var e struct {
		Error struct {
			Errors []struct {
				Reason string `json:"reason"`
			} `json:"errors"`
		} `json:"error"`
	}
	if json.Unmarshal(cuerpo, &e) != nil {
		return nil
	}
	var out []string
	for _, x := range e.Error.Errors {
		out = append(out, x.Reason)
	}
	return out
}

func tieneMotivo(ms []string, buscados ...string) bool {
	for _, m := range ms {
		for _, b := range buscados {
			if m == b {
				return true
			}
		}
	}
	return false
}

// errorDrive traduce una respuesta no exitosa de la API de Drive.
func errorDrive(r *respuesta, ahora time.Time) error {
	switch {
	case r.estado == http.StatusTooManyRequests:
		return dominio.ErrLimite{RetryAfter: retryAfter(r.h, ahora)}
	case r.estado == http.StatusForbidden:
		ms := motivosDrive(r.cuerpo)
		switch {
		case tieneMotivo(ms, "rateLimitExceeded", "userRateLimitExceeded"):
			return dominio.ErrLimite{RetryAfter: retryAfter(r.h, ahora)}
		case tieneMotivo(ms, "storageQuotaExceeded"):
			return dominio.ErrDriveLleno
		}
		return dominio.ErrRechazado
	case r.estado >= 500:
		return dominio.ErrServidor
	case r.estado == http.StatusUnauthorized:
		return dominio.ErrNoAutorizado
	case r.estado == http.StatusNotFound:
		return dominio.ErrNoExiste
	case r.estado == http.StatusConflict:
		return dominio.ErrYaExiste
	}
	return dominio.ErrRechazado
}

// mismoHost dice si la URL de sesion pertenece al host (y esquema) de la API.
func (c *cliente) mismoHost(sesion string) bool {
	u, err := url.Parse(sesion)
	if err != nil || u.Host == "" {
		return false
	}
	a, err := url.Parse(c.api)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Host, a.Host) && u.Scheme == a.Scheme
}
