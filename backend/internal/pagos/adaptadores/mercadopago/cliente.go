// Package mercadopago es el adaptador real del puerto CuentasMP (RF-07). El
// token viaja solo en Authorization; los errores no llevan token ni respuesta.
package mercadopago

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/registro"
)

const (
	// URLProduccion es la API de Mercado Pago.
	URLProduccion = "https://api.mercadopago.com"
	// TiempoMaximo es la espera por pedido.
	TiempoMaximo = 5 * time.Second

	porPagina    = 30 // máximo que admite GET /v2/pos
	maxPaginas   = 20
	maxRespuesta = 1 << 20
)

// Cliente consulta la cuenta de Mercado Pago de un token.
type Cliente struct {
	urlBase string
	http    *http.Client
}

var _ dominio.CuentasMP = (*Cliente)(nil)

// Nuevo arma el cliente; tiempoMaximo 0 usa TiempoMaximo.
func Nuevo(urlBase string, tiempoMaximo time.Duration) *Cliente {
	if tiempoMaximo == 0 {
		tiempoMaximo = TiempoMaximo
	}
	return &Cliente{
		urlBase: strings.TrimRight(urlBase, "/"),
		http: &http.Client{
			Timeout: tiempoMaximo,
			// Nunca reenviar el token a donde indique una redirección.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// texto admite un identificador como número o texto, sin perder dígitos.
type texto string

func (t *texto) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		return json.Unmarshal(b, (*string)(t))
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*t = texto(n)
	return nil
}

func (c *Cliente) pedir(ctx context.Context, ruta string, token registro.Secreto, destino any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.urlBase+ruta, nil)
	if err != nil {
		return dominio.ErrMPSinConexion
	}
	req.Header.Set("Authorization", "Bearer "+string(token))
	resp, err := c.http.Do(req)
	if err != nil {
		slog.WarnContext(ctx, "mercado pago: sin respuesta")
		return dominio.ErrMPSinConexion
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		slog.WarnContext(ctx, "mercado pago: pedido fallido", "estado", resp.StatusCode)
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return dominio.ErrMPTokenRechazado
		}
		return dominio.ErrMPSinConexion
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxRespuesta)).Decode(destino); err != nil {
		slog.WarnContext(ctx, "mercado pago: respuesta ilegible")
		return dominio.ErrMPSinConexion
	}
	return nil
}

// VerificarToken lee el usuario dueño del token (GET /users/me).
func (c *Cliente) VerificarToken(ctx context.Context, token registro.Secreto) (dominio.UsuarioMP, error) {
	var r struct {
		ID             texto `json:"id"`
		Identification struct {
			Type   string `json:"type"`
			Number texto  `json:"number"`
		} `json:"identification"`
	}
	if err := c.pedir(ctx, "/users/me", token, &r); err != nil {
		return dominio.UsuarioMP{}, err
	}
	if r.ID == "" {
		return dominio.UsuarioMP{}, dominio.ErrMPSinConexion
	}
	u := dominio.UsuarioMP{ID: string(r.ID)}
	if r.Identification.Type == "CUIT" {
		u.CUIT = string(r.Identification.Number)
	}
	return u, nil
}

type paginado struct {
	Total int `json:"total"`
}

// paginar recorre las páginas; pagina devuelve cuántos elementos leyó y el total.
func paginar(ruta string, pagina func(ruta string) (int, int, error)) error {
	leidos := 0
	for range maxPaginas {
		q := url.Values{"limit": {strconv.Itoa(porPagina)}, "offset": {strconv.Itoa(leidos)}}
		n, total, err := pagina(ruta + "?" + q.Encode())
		if err != nil {
			return err
		}
		leidos += n
		if n == 0 || leidos >= total {
			return nil
		}
	}
	return dominio.ErrMPSinConexion // nunca una lista cortada
}

// ListarSucursales devuelve todas las sucursales del usuario.
func (c *Cliente) ListarSucursales(ctx context.Context, token registro.Secreto, usuarioID string) ([]dominio.SucursalMP, error) {
	out := []dominio.SucursalMP{}
	err := paginar("/users/"+url.PathEscape(usuarioID)+"/stores/search", func(ruta string) (int, int, error) {
		var r struct {
			Paging  paginado `json:"paging"`
			Results *[]struct {
				ID   texto  `json:"id"`
				Name string `json:"name"`
			} `json:"results"`
		}
		if err := c.pedir(ctx, ruta, token, &r); err != nil {
			return 0, 0, err
		}
		if r.Results == nil {
			return 0, 0, dominio.ErrMPSinConexion
		}
		for _, s := range *r.Results {
			out = append(out, dominio.SucursalMP{ID: string(s.ID), Nombre: s.Name})
		}
		return len(*r.Results), r.Paging.Total, nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ListarCajas devuelve todas las cajas (GET /v2/pos).
func (c *Cliente) ListarCajas(ctx context.Context, token registro.Secreto) ([]dominio.CajaMP, error) {
	out := []dominio.CajaMP{}
	err := paginar("/v2/pos", func(ruta string) (int, int, error) {
		var r struct {
			Paging paginado `json:"paging"`
			Data   *[]struct {
				ExternalID string `json:"external_id"`
				Name       string `json:"name"`
				StoreID    texto  `json:"store_id"`
				UserID     texto  `json:"user_id"`
				Config     struct {
					QR struct {
						OperatingMode string `json:"operating_mode"`
					} `json:"qr"`
				} `json:"config"`
			} `json:"data"`
		}
		if err := c.pedir(ctx, ruta, token, &r); err != nil {
			return 0, 0, err
		}
		if r.Data == nil {
			return 0, 0, dominio.ErrMPSinConexion
		}
		for _, p := range *r.Data {
			out = append(out, dominio.CajaMP{ExternalID: p.ExternalID, Nombre: p.Name,
				SucursalID: string(p.StoreID), UsuarioID: string(p.UserID), Modo: p.Config.QR.OperatingMode})
		}
		return len(*r.Data), r.Paging.Total, nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ListarTerminales devuelve todas las terminales Point (GET /terminals/v1/list).
func (c *Cliente) ListarTerminales(ctx context.Context, token registro.Secreto) ([]dominio.TerminalMP, error) {
	out := []dominio.TerminalMP{}
	err := paginar("/terminals/v1/list", func(ruta string) (int, int, error) {
		var r struct {
			Paging paginado `json:"paging"`
			Data   struct {
				Terminals *[]struct {
					ID            string `json:"id"`
					StoreID       texto  `json:"store_id"`
					OperatingMode string `json:"operating_mode"`
				} `json:"terminals"`
			} `json:"data"`
		}
		if err := c.pedir(ctx, ruta, token, &r); err != nil {
			return 0, 0, err
		}
		if r.Data.Terminals == nil {
			return 0, 0, dominio.ErrMPSinConexion
		}
		for _, t := range *r.Data.Terminals {
			out = append(out, dominio.TerminalMP{
				ID:         t.ID,
				SucursalID: string(t.StoreID),
				Modo:       t.OperatingMode,
			})
		}
		return len(*r.Data.Terminals), r.Paging.Total, nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
