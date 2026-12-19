// Package preciosclaros es el adaptador del puerto servicio.ConsultorEAN
// (RF-12, ADR 0080) sobre la API del sitio Precios Claros, que no está
// documentada y puede cambiar o cerrarse sin aviso: cualquier respuesta que no
// se entienda es "sin conexión" y el alta sigue. Solo viaja el EAN, con unas
// coordenadas fijas y genéricas (nunca las del local) que el servicio exige.
// Un intento, sin reintento, sin redirecciones, sin cookies.
package preciosclaros

import (
	"bytes"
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

	"pos/backend/internal/catalogo/adaptadores/eancomun"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/reloj"
)

// Valores fijos (ADR 0080).
const (
	BaseURLPorDefecto = "https://d3e6htiiul5ek9.cloudfront.net"
	TimeoutPorDefecto = 3 * time.Second
	// MaxRespuesta es más alto que el de Open Food Facts porque la respuesta
	// trae los precios por sucursal (que se ignoran).
	MaxRespuesta  = 1 << 20
	TopePorMinuto = 15
	// Coordenadas fijas del centro de la Ciudad de Buenos Aires (el Obelisco).
	// No son las del local ni se configuran con datos del comercio.
	Latitud  = "-34.6037"
	Longitud = "-58.3816"
	fuente   = dominio.FuentePreciosClaros
)

// Opciones del cliente. BaseURL vacía = BaseURLPorDefecto; Timeout cero =
// TimeoutPorDefecto. Transporte es para las pruebas con httptest.
type Opciones struct {
	BaseURL    string
	Version    string
	Reloj      reloj.Reloj
	Timeout    time.Duration
	Transporte http.RoundTripper
}

// Cliente consulta Precios Claros de a una consulta por vez y con un tope de
// TopePorMinuto (si se pasa, sin conexión).
type Cliente struct {
	base    string
	ua      string
	timeout time.Duration
	http    *http.Client
	tope    *eancomun.Tope

	mu sync.Mutex // una consulta a la vez
}

// Nuevo arma el cliente.
func Nuevo(o Opciones) *Cliente {
	if o.BaseURL == "" {
		o.BaseURL = BaseURLPorDefecto
	}
	if o.Timeout <= 0 {
		o.Timeout = TimeoutPorDefecto
	}
	return &Cliente{
		base:    strings.TrimRight(o.BaseURL, "/"),
		ua:      eancomun.UserAgent(o.Version),
		timeout: o.Timeout,
		tope:    eancomun.NuevoTope(o.Reloj, TopePorMinuto),
		http: &http.Client{Timeout: o.Timeout, Transport: o.Transporte,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}
}

// Fuente es el nombre que queda en CACHE_EAN.
func (*Cliente) Fuente() string { return fuente }

// Consultar pide el producto del EAN. Devuelve dominio.ErrEANNoEncontrado
// (404, sin producto o sin nombre) o dominio.ErrEANSinConexion (todo lo
// demás). Un código que no es EAN-8/13 válido no sale a la red.
func (c *Cliente) Consultar(ctx context.Context, ean string) (dominio.ResultadoEAN, error) {
	if !dominio.EsEANConsultable(ean) {
		return dominio.ResultadoEAN{}, dominio.ErrEANNoEncontrado
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.tope.Reservar() {
		slog.WarnContext(ctx, "consulta EAN: tope por minuto", "ean", ean, "fuente", fuente)
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	}
	r, err := c.pedir(ctx, ean)
	res := "encontrado"
	switch {
	case errors.Is(err, dominio.ErrEANNoEncontrado):
		res = "no_encontrado"
	case err != nil:
		res = "sin_conexion"
	}
	slog.DebugContext(ctx, "consulta EAN", "ean", ean, "fuente", fuente, "resultado", res)
	return r, err
}

func (c *Cliente) pedir(ctx context.Context, ean string) (dominio.ResultadoEAN, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	q := url.Values{"id_producto": {ean}, "lat": {Latitud}, "lng": {Longitud}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/prod/producto?"+q.Encode(), nil)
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
	cuerpo, err := io.ReadAll(io.LimitReader(res.Body, MaxRespuesta+1))
	if err != nil || len(cuerpo) > MaxRespuesta {
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	}
	var sobre map[string]json.RawMessage
	if err := json.Unmarshal(cuerpo, &sobre); err != nil {
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	}
	var p map[string]json.RawMessage
	crudo := bytes.TrimSpace(sobre["producto"])
	if len(crudo) == 0 || json.Unmarshal(crudo, &p) != nil || len(p) == 0 {
		return dominio.ResultadoEAN{}, dominio.ErrEANNoEncontrado
	}
	r := dominio.ResultadoEAN{
		Codigo:   ean,
		Nombre:   eancomun.Limpiar(texto(p["nombre"])),
		Marca:    eancomun.Limpiar(texto(p["marca"])),
		Cantidad: eancomun.Limpiar(texto(p["presentacion"])),
	}
	if r.Nombre == "" {
		return dominio.ResultadoEAN{}, dominio.ErrEANNoEncontrado
	}
	return r, nil
}

// texto lee un valor JSON de texto; cualquier otro tipo es "".
func texto(crudo json.RawMessage) string {
	var s string
	if len(crudo) == 0 || json.Unmarshal(crudo, &s) != nil {
		return ""
	}
	return s
}
