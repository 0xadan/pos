// Package openfoodfacts es el adaptador real del puerto servicio.ConsultorEAN
// (RF-12, ADR 0080) sobre la API v3 de Open Food Facts con el pedido
// universal (product_type=all): un solo pedido que el servicio redirige a la
// base que tenga el producto (alimentos, perfumería, limpieza y otros, o
// mascotas). Solo viaja el EAN: sin datos del comercio, sin contacto en el
// User-Agent, sin cookies ni Referer. Un intento, sin reintento; cualquier
// falla es "sin conexión" y el alta sigue con la otra fuente o a mano.
package openfoodfacts

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"pos/backend/internal/catalogo/adaptadores/eancomun"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/reloj"
)

// Valores fijos (plan T-PC1-20 y ADR 0080).
const (
	BaseURLPorDefecto = "https://world.openfoodfacts.org"
	TimeoutPorDefecto = 3 * time.Second
	MaxRespuesta      = 256 * 1024
	TopePorMinuto     = 15
	// MaxSaltos es cuántas redirecciones se siguen como mucho.
	MaxSaltos     = 2
	fuente        = dominio.FuenteOpenFoodFacts
	campos        = "code,product_type,product_name,product_name_es,brands,quantity,image_front_url,selected_images"
	MaxRunasCampo = eancomun.MaxRunasCampo
)

// Lista cerrada de hosts (ADR 0080). hostsAPI son las cuatro bases de la
// familia: el pedido sale a la primera y solo se sigue una redirección https
// a una de ellas. hostsImagenes son los que sirven las fotos.
var (
	hostsAPI = []string{
		"world.openfoodfacts.org",
		"world.openbeautyfacts.org",
		"world.openproductsfacts.org",
		"world.openpetfoodfacts.org",
	}
	hostsImagenes = []string{
		"images.openfoodfacts.org",
		"images.openbeautyfacts.org",
		"images.openproductsfacts.org",
		"images.openpetfoodfacts.org",
	}
	// hostFichaPorTipo es la base de la ficha según product_type.
	hostFichaPorTipo = map[string]string{
		"food":    "world.openfoodfacts.org",
		"beauty":  "world.openbeautyfacts.org",
		"product": "world.openproductsfacts.org",
		"petfood": "world.openpetfoodfacts.org",
	}
)

// HostsAPI devuelve la lista cerrada de hosts de la API (copia).
func HostsAPI() []string { return slices.Clone(hostsAPI) }

// HostsImagenes devuelve la lista cerrada de hosts de las fotos (copia).
func HostsImagenes() []string { return slices.Clone(hostsImagenes) }

// Opciones del cliente. BaseURL vacía = BaseURLPorDefecto; Timeout cero =
// TimeoutPorDefecto. Version va en el User-Agent (POS-Almacen/<version>).
// Transporte, HostsRedireccion y HostsImagenes son para las pruebas con
// httptest: vacíos valen el transporte por defecto y las listas cerradas.
type Opciones struct {
	BaseURL          string
	Version          string
	Reloj            reloj.Reloj
	Timeout          time.Duration
	Transporte       http.RoundTripper
	HostsRedireccion []string
	HostsImagenes    []string
}

// Cliente consulta Open Food Facts de a una consulta por vez y con un tope
// de TopePorMinuto pedidos (cada salto cuenta; si se pasa, sin conexión).
type Cliente struct {
	base     string
	ua       string
	timeout  time.Duration
	http     *http.Client
	tope     *eancomun.Tope
	imagenes []string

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
	if len(o.HostsRedireccion) == 0 {
		o.HostsRedireccion = hostsAPI
	}
	if len(o.HostsImagenes) == 0 {
		o.HostsImagenes = hostsImagenes
	}
	c := &Cliente{
		base:     strings.TrimRight(o.BaseURL, "/"),
		ua:       eancomun.UserAgent(o.Version),
		timeout:  o.Timeout,
		tope:     eancomun.NuevoTope(o.Reloj, TopePorMinuto),
		imagenes: slices.Clone(o.HostsImagenes),
	}
	permitida := redireccionPermitida(slices.Clone(o.HostsRedireccion))
	c.http = &http.Client{Timeout: o.Timeout, Transport: o.Transporte,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if err := permitida(req, via); err != nil {
				return err
			}
			if !c.tope.Reservar() {
				return http.ErrUseLastResponse
			}
			return nil
		}}
	return c
}

// Fuente es el nombre que queda en CACHE_EAN.
func (*Cliente) Fuente() string { return fuente }

// Consultar pide el producto del EAN. Devuelve dominio.ErrEANNoEncontrado
// (404, sin producto, o sin nombre ni foto) o dominio.ErrEANSinConexion (red,
// tiempo, 429, 503, otros códigos, redirección no permitida, respuesta rota o
// tope por minuto). Un código que no es EAN-8/13 válido no sale a la red.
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
	slog.DebugContext(ctx, "consulta EAN", "ean", ean, "fuente", fuente, "resultado", resultado(err))
	return r, err
}

func (c *Cliente) pedir(ctx context.Context, ean string) (dominio.ResultadoEAN, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	u := c.base + "/api/v3/product/" + url.PathEscape(ean) + "?product_type=all&fields=" + campos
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
	// Parser tolerante (ADR 0080): la v3 envuelve en "product"; ausente o
	// vacío = no encontrado; un campo con otro tipo se toma como vacío.
	var sobre struct {
		Product json.RawMessage `json:"product"`
	}
	if err := json.Unmarshal(cuerpo, &sobre); err != nil {
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	}
	var p map[string]json.RawMessage
	if len(sobre.Product) == 0 || json.Unmarshal(sobre.Product, &p) != nil || len(p) == 0 {
		return dominio.ResultadoEAN{}, dominio.ErrEANNoEncontrado
	}
	r := dominio.ResultadoEAN{
		Codigo:   ean,
		Nombre:   eancomun.Limpiar(texto(p["product_name"])),
		NombreES: eancomun.Limpiar(texto(p["product_name_es"])),
		Marca:    eancomun.Limpiar(texto(p["brands"])),
		Cantidad: eancomun.Limpiar(texto(p["quantity"])),
	}
	for _, f := range []string{fotoElegidaES(p["selected_images"]), texto(p["image_front_url"])} {
		if URLFotoValida(f, c.imagenes) {
			r.FotoURL = f
			break
		}
	}
	if r.Nombre == "" && r.NombreES == "" && r.FotoURL == "" {
		return dominio.ResultadoEAN{}, dominio.ErrEANNoEncontrado
	}
	if r.FotoURL != "" {
		r.FichaURL = ficha(texto(p["product_type"]), res.Request.URL.Host, ean)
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

// fotoElegidaES es selected_images.front.display.es, si está.
func fotoElegidaES(crudo json.RawMessage) string {
	var sel struct {
		Front struct {
			Display map[string]json.RawMessage `json:"display"`
		} `json:"front"`
	}
	if len(crudo) == 0 || json.Unmarshal(crudo, &sel) != nil {
		return ""
	}
	return texto(sel.Front.Display["es"])
}

// ficha es el enlace a la ficha pública del producto, para la atribución:
// según product_type o, si no vino, según la base que respondió.
func ficha(tipo, hostRespuesta, ean string) string {
	host, ok := hostFichaPorTipo[tipo]
	if !ok {
		host = hostsAPI[0]
		if slices.Contains(hostsAPI, hostRespuesta) {
			host = hostRespuesta
		}
	}
	return "https://" + host + "/product/" + url.PathEscape(ean)
}

// URLFotoValida dice si u es una dirección https de una foto en uno de los
// hosts dados: sin usuario, sin consulta ni fragmento, terminada en .jpg,
// .jpeg o .png y de hasta dominio.MaxURLFotoEAN bytes.
func URLFotoValida(u string, hosts []string) bool {
	if u == "" || len(u) > dominio.MaxURLFotoEAN {
		return false
	}
	p, err := url.Parse(u)
	if err != nil || p.Scheme != "https" || p.User != nil || p.RawQuery != "" || p.Fragment != "" || p.Opaque != "" {
		return false
	}
	if !slices.Contains(hosts, p.Host) {
		return false
	}
	ruta := strings.ToLower(p.Path)
	return strings.HasSuffix(ruta, ".jpg") || strings.HasSuffix(ruta, ".jpeg") || strings.HasSuffix(ruta, ".png")
}

// redireccionPermitida arma el CheckRedirect: solo se sigue una redirección
// https a un host de la lista (sin puerto), hasta MaxSaltos saltos. Lo demás
// corta: el 3xx llega como respuesta y queda "sin conexión". Además saca el
// Referer que agrega net/http: al otro host solo le llega el EAN.
func redireccionPermitida(hosts []string) func(*http.Request, []*http.Request) error {
	return func(req *http.Request, via []*http.Request) error {
		if len(via) == 0 || len(via) > MaxSaltos || req.URL.Scheme != "https" || req.URL.User != nil ||
			!slices.Contains(hosts, req.URL.Host) {
			return http.ErrUseLastResponse
		}
		req.Header.Del("Referer")
		return nil
	}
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
