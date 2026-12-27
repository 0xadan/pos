// Package supermercados busca la foto de un producto por su código de barras
// en el catálogo público de los supermercados (RF-12, RF-56, ADR 0135). Son
// servicios sin compromiso de continuidad: cualquier respuesta que no se
// entienda es "sin conexión" y se sigue con las otras fuentes. Solo viaja el
// código. Un intento, sin reintento, sin cookies y sin redirecciones.
package supermercados

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"pos/backend/internal/catalogo/adaptadores/eancomun"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/reloj"
)

// Valores fijos (ADR 0135).
const (
	TimeoutPorDefecto = 3 * time.Second
	MaxRespuesta      = 2 << 20
	TopePorMinuto     = 30
)

// Tienda es un supermercado: su nombre de fuente, su catálogo y el host de sus fotos.
type Tienda struct {
	Fuente      string
	BaseURL     string
	HostImagen  string
	HostsFichas []string
}

// Tiendas consultadas (lista cerrada).
var (
	Carrefour = Tienda{Fuente: dominio.FuenteCarrefour, BaseURL: "https://www.carrefour.com.ar",
		HostImagen: "carrefourar.vteximg.com.br", HostsFichas: []string{"www.carrefour.com.ar"}}
	Jumbo = Tienda{Fuente: dominio.FuenteJumbo, BaseURL: "https://www.jumbo.com.ar",
		HostImagen: "jumboargentina.vteximg.com.br", HostsFichas: []string{"www.jumbo.com.ar"}}
)

// HostsImagenes son los hosts de las fotos, para la lista cerrada del descargador.
func HostsImagenes() []string { return []string{Carrefour.HostImagen, Jumbo.HostImagen} }

// Opciones del cliente. Transporte y Timeout son para las pruebas.
type Opciones struct {
	Version    string
	Reloj      reloj.Reloj
	Timeout    time.Duration
	Transporte http.RoundTripper
}

// Cliente consulta una tienda, de a un pedido por vez.
type Cliente struct {
	tienda Tienda
	ua     string
	http   *http.Client
	tope   *eancomun.Tope
	mu     sync.Mutex
}

// Nuevo arma el cliente de una tienda.
func Nuevo(t Tienda, o Opciones) *Cliente {
	if o.Timeout <= 0 {
		o.Timeout = TimeoutPorDefecto
	}
	return &Cliente{tienda: t, ua: eancomun.UserAgent(o.Version), tope: eancomun.NuevoTope(o.Reloj, TopePorMinuto),
		http: &http.Client{Timeout: o.Timeout, Transport: o.Transporte,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// Fuente es el nombre que queda en CACHE_EAN.
func (c *Cliente) Fuente() string { return c.tienda.Fuente }

type producto struct {
	Nombre string `json:"productName"`
	Marca  string `json:"brand"`
	Enlace string `json:"link"`
	Items  []struct {
		EAN      string `json:"ean"`
		Imagenes []struct {
			URL string `json:"imageUrl"`
		} `json:"images"`
	} `json:"items"`
}

// Consultar pide el producto del código. ErrEANNoEncontrado si la tienda no
// lo tiene (o lo tiene sin foto); ErrEANSinConexion para todo lo demás.
func (c *Cliente) Consultar(ctx context.Context, ean string) (dominio.ResultadoEAN, error) {
	if !dominio.EsEANConsultable(ean) {
		return dominio.ResultadoEAN{}, dominio.ErrEANNoEncontrado
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.tope.Reservar() {
		slog.WarnContext(ctx, "foto por código: tope por minuto", "ean", ean, "fuente", c.tienda.Fuente)
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.tienda.BaseURL+"/api/catalog_system/pub/products/search?fq=alternateIds_Ean:"+url.QueryEscape(ean), nil)
	if err != nil {
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	}
	req.Header.Set("User-Agent", c.ua)
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	}
	defer res.Body.Close()
	// El catálogo contesta 206 cuando la lista viene por partes.
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusPartialContent {
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	}
	cuerpo, err := io.ReadAll(io.LimitReader(res.Body, MaxRespuesta+1))
	if err != nil || len(cuerpo) > MaxRespuesta {
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	}
	var lista []producto
	if json.Unmarshal(cuerpo, &lista) != nil {
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	}
	for _, p := range lista {
		for _, it := range p.Items {
			// Solo la presentación con ese mismo código: el producto puede tener otras.
			if strings.TrimLeft(it.EAN, "0") != strings.TrimLeft(ean, "0") {
				continue
			}
			for _, im := range it.Imagenes {
				if foto := limpiarURL(im.URL, []string{c.tienda.HostImagen}); foto != "" {
					return dominio.ResultadoEAN{Codigo: ean, Nombre: eancomun.Limpiar(p.Nombre), Marca: eancomun.Limpiar(p.Marca),
						FotoURL: foto, FichaURL: limpiarURL(p.Enlace, c.tienda.HostsFichas)}, nil
				}
			}
		}
	}
	return dominio.ResultadoEAN{}, dominio.ErrEANNoEncontrado
}

// limpiarURL deja la dirección https sin parámetros si es de un host permitido; si no, "".
func limpiarURL(u string, hosts []string) string {
	p, err := url.Parse(u)
	if err != nil || p.Scheme != "https" || p.User != nil || p.Opaque != "" {
		return ""
	}
	for _, h := range hosts {
		if p.Host == h {
			p.RawQuery, p.Fragment = "", ""
			if s := p.String(); len(s) <= dominio.MaxURLFotoEAN {
				return s
			}
		}
	}
	return ""
}
