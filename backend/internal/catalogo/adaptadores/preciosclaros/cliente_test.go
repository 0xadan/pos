// RF-12 y CP-13 (T-DIS-22, propuesta 0062, ADR 0080): adaptador de Precios Claros, probado con httptest (nunca
// el servicio real). La API no está documentada: todo lo que no se entiende es "sin conexión" y el alta sigue.
// En el pedido solo viajan el EAN, las coordenadas fijas y el User-Agent genérico.
package preciosclaros_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/catalogo/adaptadores/preciosclaros"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/reloj"
)

var _ servicio.ConsultorEAN = (*preciosclaros.Cliente)(nil)

const ean = "7790000000010"

var inicio = time.Date(2026, 12, 18, 15, 0, 0, 0, time.UTC)

// respuestaProducto tiene la forma relevada el 2026-12-18: producto más los precios por sucursal (que se ignoran).
const respuestaProducto = `{"status":200,"totalPagina":2,"total":2,"maxLimitPermitido":100,"maxCantSucursalesPermitido":50,` +
	`"producto":{"nombre":"Leche Entera Clásica Sachet","marca":"MARCA EJEMPLO","presentacion":"1.0 lt","id":"7790000000010"},` +
	`"sucursales":[{"banderaDescripcion":"Súper Uno","preciosProducto":{"precioLista":1500.5},"lat":"-34.60","lng":"-58.38"},` +
	`{"banderaDescripcion":"Súper Dos","preciosProducto":{"precioLista":1620},"direccion":"Av. Siempre Viva 123"}]}`

type servidor struct {
	*httptest.Server
	mu      sync.Mutex
	pedidos []*http.Request
}

func nuevoServidor(t *testing.T, h http.HandlerFunc) *servidor {
	t.Helper()
	s := &servidor{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.pedidos = append(s.pedidos, r.Clone(context.Background()))
		s.mu.Unlock()
		h(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *servidor) vistos() []*http.Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*http.Request(nil), s.pedidos...)
}

func responder(estado int, cuerpo string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(estado)
		_, _ = w.Write([]byte(cuerpo))
	}
}

func cliente(base string, r reloj.Reloj) *preciosclaros.Cliente {
	return preciosclaros.Nuevo(preciosclaros.Opciones{BaseURL: base, Version: "1.2.3", Reloj: r})
}

// RF-12: valores fijos. Las coordenadas son constantes del centro de la Ciudad de Buenos Aires, no del local.
func TestPreciosClaros_Constantes(t *testing.T) {
	if preciosclaros.TimeoutPorDefecto != 3*time.Second || preciosclaros.TopePorMinuto != 15 || preciosclaros.MaxRespuesta != 1<<20 {
		t.Errorf("topes = %v, %d por minuto, %d bytes; quiero 3 s, 15 y 1 MiB",
			preciosclaros.TimeoutPorDefecto, preciosclaros.TopePorMinuto, preciosclaros.MaxRespuesta)
	}
	if preciosclaros.Latitud != "-34.6037" || preciosclaros.Longitud != "-58.3816" {
		t.Errorf("coordenadas = %s, %s; quiero las fijas del Obelisco", preciosclaros.Latitud, preciosclaros.Longitud)
	}
	if !strings.HasPrefix(preciosclaros.BaseURLPorDefecto, "https://") || !strings.HasSuffix(preciosclaros.BaseURLPorDefecto, ".cloudfront.net") {
		t.Errorf("BaseURLPorDefecto = %q; quiero el host https de Precios Claros", preciosclaros.BaseURLPorDefecto)
	}
	if got := cliente("http://127.0.0.1:1", nil).Fuente(); got != "preciosclaros" {
		t.Errorf("Fuente() = %q; quiero preciosclaros", got)
	}
}

// RF-12 CP-13: encontrado → nombre, marca y presentación. Solo viajan el EAN, las coordenadas fijas y el
// User-Agent genérico.
func TestPreciosClaros_Encontrado_CP13(t *testing.T) {
	srv := nuevoServidor(t, responder(200, respuestaProducto))
	got, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), ean)
	if err != nil {
		t.Fatalf("Consultar: %v", err)
	}
	quiero := dominio.ResultadoEAN{Codigo: ean, Nombre: "Leche Entera Clásica Sachet", Marca: "MARCA EJEMPLO", Cantidad: "1.0 lt"}
	if got != quiero {
		t.Errorf("Consultar = %+v; quiero %+v (sin foto: Precios Claros no trae)", got, quiero)
	}
	if dominio.NombreDesdeEAN(got) != "Leche Entera Clásica Sachet 1.0 lt" {
		t.Errorf("nombre armado = %q", dominio.NombreDesdeEAN(got))
	}
	r := srv.vistos()[0]
	if r.Method != http.MethodGet || r.ContentLength > 0 || r.URL.Path != "/prod/producto" {
		t.Errorf("pedido %s %s con %d bytes; quiero GET /prod/producto sin cuerpo", r.Method, r.URL.Path, r.ContentLength)
	}
	q := r.URL.Query()
	if len(q) != 3 || q.Get("id_producto") != ean || q.Get("lat") != "-34.6037" || q.Get("lng") != "-58.3816" {
		t.Errorf("query %q; quiero solo id_producto, lat y lng fijas", r.URL.RawQuery)
	}
	if ua := r.Header.Get("User-Agent"); ua != "POS-Almacen/1.2.3" {
		t.Errorf("User-Agent %q; quiero POS-Almacen/1.2.3 (sin contacto)", ua)
	}
	for nombre := range r.Header {
		switch nombre {
		case "User-Agent", "Accept", "Accept-Encoding":
		default:
			t.Errorf("cabecera inesperada %s = %q: solo viaja el EAN", nombre, r.Header.Get(nombre))
		}
	}
}

// RF-12: 404, sin producto o sin nombre → no encontrado (no es una falla).
func TestPreciosClaros_NoEncontrado(t *testing.T) {
	casos := map[string]struct {
		estado int
		cuerpo string
	}{
		"404":                       {404, `{"status":404,"errorDescription":"No se encontraron resultados"}`},
		"200 con error adentro":     {200, `{"status":404,"errorDescription":"No se encontraron resultados"}`},
		"200 sin producto":          {200, `{"status":200,"sucursales":[]}`},
		"producto nulo":             {200, `{"status":200,"producto":null}`},
		"producto vacío":            {200, `{"status":200,"producto":{}}`},
		"producto sin nombre":       {200, `{"status":200,"producto":{"nombre":"  ","marca":"X","presentacion":"1 un"}}`},
		"producto que no es objeto": {200, `{"status":200,"producto":"7790000000010"}`},
		"nombre que no es un texto": {200, `{"status":200,"producto":{"nombre":123,"marca":"X"}}`},
		"objeto vacío":              {200, `{}`},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			srv := nuevoServidor(t, responder(c.estado, c.cuerpo))
			_, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), ean)
			if !errors.Is(err, dominio.ErrEANNoEncontrado) {
				t.Errorf("err = %v; quiero ErrEANNoEncontrado", err)
			}
		})
	}
}

// RF-12: campos con otro tipo o con basura se toman vacíos o se limpian; el resto sirve.
func TestPreciosClaros_ParserTolerante(t *testing.T) {
	cuerpo := `{"producto":{"nombre":"Fideos\u0000 tirabuzón\u200b","marca":["a"],"presentacion":500,"otro":{"x":[1]}},"sucursales":"ninguna"}`
	srv := nuevoServidor(t, responder(200, cuerpo))
	got, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), ean)
	if err != nil {
		t.Fatalf("Consultar: %v", err)
	}
	if quiero := (dominio.ResultadoEAN{Codigo: ean, Nombre: "Fideos tirabuzón"}); got != quiero {
		t.Errorf("Consultar = %+v; quiero %+v", got, quiero)
	}
	largo := `{"producto":{"nombre":"` + strings.Repeat("ñ", 5000) + `"}}`
	srv = nuevoServidor(t, responder(200, largo))
	got, err = cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), ean)
	if err != nil || len([]rune(got.Nombre)) != 100 {
		t.Errorf("nombre de %d runas, %v; quiero 100", len([]rune(got.Nombre)), err)
	}
}

// RF-12, offline primero: errores, respuesta rara, respuesta gigante, redirección, red caída o lenta → sin
// conexión, con un solo intento.
func TestPreciosClaros_SinConexion(t *testing.T) {
	gigante := `{"sucursales":"` + strings.Repeat("a", preciosclaros.MaxRespuesta) + `","producto":{"nombre":"Leche Entera"}}`
	casos := map[string]struct {
		estado int
		cuerpo string
	}{
		"429":               {429, `{}`},
		"403 (bloqueo)":     {403, `<html>Request blocked</html>`},
		"500":               {500, `error`},
		"503":               {503, ``},
		"200 con HTML":      {200, `<html>mantenimiento</html>`},
		"200 con JSON roto": {200, `{"producto":{"nombre":"Lec`},
		"200 con una lista": {200, `[1,2,3]`},
		"200 vacío":         {200, ``},
		"respuesta gigante": {200, gigante},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			srv := nuevoServidor(t, responder(c.estado, c.cuerpo))
			_, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), ean)
			if !errors.Is(err, dominio.ErrEANSinConexion) {
				t.Errorf("err = %v; quiero ErrEANSinConexion", err)
			}
			if n := len(srv.vistos()); n != 1 {
				t.Errorf("salieron %d pedidos; quiero 1 (sin reintento)", n)
			}
		})
	}
	t.Run("justo debajo del tope entra", func(t *testing.T) {
		cuerpo := `{"sucursales":"` + strings.Repeat("a", preciosclaros.MaxRespuesta-200) + `","producto":{"nombre":"Leche Entera"}}`
		srv := nuevoServidor(t, responder(200, cuerpo))
		if got, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), ean); err != nil || got.Nombre != "Leche Entera" {
			t.Errorf("Consultar = %+v, %v", got, err)
		}
	})
	t.Run("redirección: no se sigue ninguna", func(t *testing.T) {
		otro := nuevoServidor(t, responder(200, respuestaProducto))
		for _, destino := range []string{otro.URL + "/prod/producto", "/otra"} {
			srv := nuevoServidor(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/otra" {
					responder(200, respuestaProducto)(w, r)
					return
				}
				http.Redirect(w, r, destino, http.StatusFound)
			})
			_, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), ean)
			if !errors.Is(err, dominio.ErrEANSinConexion) || len(srv.vistos()) != 1 || len(otro.vistos()) != 0 {
				t.Errorf("redirección a %s: err = %v, pedidos %d y %d", destino, err, len(srv.vistos()), len(otro.vistos()))
			}
		}
	})
	t.Run("red caída", func(t *testing.T) {
		srv := httptest.NewServer(http.NotFoundHandler())
		base := srv.URL
		srv.Close()
		if _, err := cliente(base, reloj.NuevoFalso(inicio)).Consultar(t.Context(), ean); !errors.Is(err, dominio.ErrEANSinConexion) {
			t.Errorf("err = %v; quiero ErrEANSinConexion", err)
		}
	})
	t.Run("servidor colgado hasta el plazo", func(t *testing.T) {
		liberar := make(chan struct{})
		srv := nuevoServidor(t, func(_ http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-liberar:
			}
		})
		defer close(liberar)
		c := preciosclaros.Nuevo(preciosclaros.Opciones{BaseURL: srv.URL, Version: "1.2.3", Reloj: reloj.NuevoFalso(inicio), Timeout: 50 * time.Millisecond})
		if _, err := c.Consultar(context.Background(), ean); !errors.Is(err, dominio.ErrEANSinConexion) {
			t.Errorf("err = %v; quiero ErrEANSinConexion", err)
		}
	})
}

// RF-12: lo que no es un EAN-8/13 con dígito verificador no sale a la red.
func TestPreciosClaros_EANInvalidoNoSale(t *testing.T) {
	srv := nuevoServidor(t, responder(200, respuestaProducto))
	c := cliente(srv.URL, reloj.NuevoFalso(inicio))
	for _, codigo := range []string{"", "123", "7790000000011", "779000000001a", "7790000000010&lat=1", "77900000000100"} {
		if _, err := c.Consultar(t.Context(), codigo); !errors.Is(err, dominio.ErrEANNoEncontrado) {
			t.Errorf("Consultar(%q): err = %v; quiero ErrEANNoEncontrado", codigo, err)
		}
	}
	if n := len(srv.vistos()); n != 0 {
		t.Errorf("salieron %d pedidos con códigos inválidos; quiero 0", n)
	}
}

// RF-12: sin límite publicado, mismo tope conservador de 15 por minuto; el 16.º no sale.
func TestPreciosClaros_TopePorMinuto(t *testing.T) {
	srv := nuevoServidor(t, responder(200, respuestaProducto))
	r := reloj.NuevoFalso(inicio)
	c := cliente(srv.URL, r)
	for i := range preciosclaros.TopePorMinuto {
		if _, err := c.Consultar(t.Context(), ean); err != nil {
			t.Fatalf("pedido %d: %v", i+1, err)
		}
	}
	if _, err := c.Consultar(t.Context(), ean); !errors.Is(err, dominio.ErrEANSinConexion) {
		t.Errorf("pedido 16: err = %v; quiero ErrEANSinConexion", err)
	}
	if n := len(srv.vistos()); n != preciosclaros.TopePorMinuto {
		t.Errorf("salieron %d pedidos; quiero %d", n, preciosclaros.TopePorMinuto)
	}
	r.Avanzar(61 * time.Second)
	if _, err := c.Consultar(t.Context(), ean); err != nil {
		t.Errorf("pasado el minuto: %v", err)
	}
}
