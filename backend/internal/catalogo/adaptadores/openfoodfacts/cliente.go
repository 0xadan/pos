// Package openfoodfacts es el adaptador real del puerto servicio.ConsultorEAN
// (RF-12) sobre la API v2 de Open Food Facts. Solo viaja el EAN: sin datos
// del comercio, sin contacto en el User-Agent, sin cookies. Un intento, sin
// reintento; cualquier falla es "sin conexión" y el alta sigue a mano.
package openfoodfacts

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/reloj"
)

// Valores fijos del plan (T-PC1-20, "Puerto ConsultorEAN").
const (
	BaseURLPorDefecto = "https://world.openfoodfacts.org"
	TimeoutPorDefecto = 3 * time.Second
	MaxRespuesta      = 256 * 1024
	TopePorMinuto     = 15
	fuente            = "openfoodfacts"
	campos            = "code,product_name,product_name_es,brands,quantity"
	MaxRunasCampo     = 100 // tope por campo: la fila de CACHE_EAN (≤16 KiB) siempre entra
)

// Opciones del cliente. BaseURL vacía = BaseURLPorDefecto; Timeout cero =
// TimeoutPorDefecto. Version va en el User-Agent (POS-Almacen/<version>).
type Opciones struct {
	BaseURL string
	Version string
	Reloj   reloj.Reloj
	Timeout time.Duration
}

// Cliente consulta Open Food Facts de a una consulta por vez y con un tope
// de TopePorMinuto (si se pasa, sin conexión).
type Cliente struct {
	base    string
	ua      string
	reloj   reloj.Reloj
	timeout time.Duration
	http    *http.Client

	mu       sync.Mutex // una consulta a la vez; protege enviados
	enviados []time.Time
}

// Nuevo arma el cliente.
func Nuevo(o Opciones) *Cliente {
	if o.BaseURL == "" {
		o.BaseURL = BaseURLPorDefecto
	}
	if o.Timeout <= 0 {
		o.Timeout = TimeoutPorDefecto
	}
	if o.Reloj == nil {
		o.Reloj = reloj.Sistema{}
	}
	return &Cliente{
		base:    strings.TrimRight(o.BaseURL, "/"),
		ua:      "POS-Almacen/" + o.Version,
		reloj:   o.Reloj,
		timeout: o.Timeout,
		http:    &http.Client{Timeout: o.Timeout, CheckRedirect: soloHTTPSMismoHost},
	}
}

// Fuente es el nombre que queda en CACHE_EAN.
func (*Cliente) Fuente() string { return fuente }

type respuesta struct {
	Status  *int `json:"status"`
	Product *struct {
		Nombre   string `json:"product_name"`
		NombreES string `json:"product_name_es"`
		Marca    string `json:"brands"`
		Cantidad string `json:"quantity"`
	} `json:"product"`
}

// Consultar pide el producto del EAN. Devuelve dominio.ErrEANNoEncontrado
// (404, status 0, sin producto o sin nombre) o dominio.ErrEANSinConexion
// (red, tiempo, 429, 503, otros códigos, respuesta rota o tope por minuto).
func (c *Cliente) Consultar(ctx context.Context, ean string) (dominio.ResultadoEAN, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.reservar() {
		slog.WarnContext(ctx, "consulta EAN: tope por minuto", "ean", ean)
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	}
	r, err := c.pedir(ctx, ean)
	slog.DebugContext(ctx, "consulta EAN", "ean", ean, "resultado", resultado(err))
	return r, err
}

// reservar anota el envío si no se pasó el tope del último minuto.
func (c *Cliente) reservar() bool {
	ahora := c.reloj.Ahora()
	vigentes := c.enviados[:0]
	for _, t := range c.enviados {
		if ahora.Sub(t) < time.Minute {
			vigentes = append(vigentes, t)
		}
	}
	c.enviados = vigentes
	if len(c.enviados) >= TopePorMinuto {
		return false
	}
	c.enviados = append(c.enviados, ahora)
	return true
}

func (c *Cliente) pedir(ctx context.Context, ean string) (dominio.ResultadoEAN, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	u := c.base + "/api/v2/product/" + url.PathEscape(ean) + ".json?fields=" + campos
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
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
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return dominio.ResultadoEAN{}, dominio.ErrEANNoEncontrado
	default:
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	}
	cuerpo, err := io.ReadAll(io.LimitReader(res.Body, MaxRespuesta))
	if err != nil {
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	}
	var r respuesta
	if err := json.Unmarshal(cuerpo, &r); err != nil {
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	}
	if r.Status == nil || *r.Status == 0 || r.Product == nil ||
		(strings.TrimSpace(r.Product.Nombre) == "" && strings.TrimSpace(r.Product.NombreES) == "") {
		return dominio.ResultadoEAN{}, dominio.ErrEANNoEncontrado
	}
	nombre, nombreES := limpiar(r.Product.Nombre), limpiar(r.Product.NombreES)
	if nombre == "" && nombreES == "" {
		return dominio.ResultadoEAN{}, dominio.ErrEANNoEncontrado
	}
	return dominio.ResultadoEAN{
		Codigo:   ean,
		Nombre:   nombre,
		NombreES: nombreES,
		Marca:    limpiar(r.Product.Marca),
		Cantidad: limpiar(r.Product.Cantidad),
	}, nil
}

// soloHTTPSMismoHost corta toda redirección que no sea https al host del
// pedido original: el 3xx llega como respuesta y queda "sin conexión".
func soloHTTPSMismoHost(req *http.Request, via []*http.Request) error {
	if len(via) == 0 || len(via) >= 3 || req.URL.Scheme != "https" || req.URL.Host != via[0].URL.Host {
		return http.ErrUseLastResponse
	}
	return nil
}

// limpiar saca UTF-8 inválido (y el U+FFFD con que lo reemplaza
// encoding/json), cambia los espacios de control y U+2028/U+2029 por un
// espacio, descarta los demás controles C0, DEL y C1 y los caracteres de
// formato Unicode (Cf: bidi, ancho cero, BOM), y recorta a MaxRunasCampo runas.
func limpiar(s string) string {
	s = strings.ToValidUTF8(s, "")
	var b strings.Builder
	n := 0
	for _, r := range s {
		if n >= MaxRunasCampo {
			break
		}
		switch {
		case r == '\t' || r == '\n' || r == '\v' || r == '\f' || r == '\r' || r == 0x85 || r == 0x2028 || r == 0x2029:
			r = ' '
		case r < 0x20 || (r >= 0x7f && r <= 0x9f) || r == utf8.RuneError || unicode.Is(unicode.Cf, r):
			continue
		}
		b.WriteRune(r)
		n++
	}
	return strings.TrimSpace(b.String())
}

func resultado(err error) string {
	switch {
	case err == nil:
		return "encontrado"
	case errors.Is(err, dominio.ErrEANNoEncontrado):
		return "no_encontrado"
	default:
		return "sin_conexion"
	}
}
