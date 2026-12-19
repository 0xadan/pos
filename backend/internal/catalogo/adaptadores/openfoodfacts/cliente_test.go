// RF-12: adaptador real del puerto ConsultorEAN contra Open Food Facts,
// probado con httptest (nunca el servicio real). Plan T-PC1-20, "Diseño >
// Puerto ConsultorEAN" y 01b-api-ean.md (fixture con la forma documentada;
// los EAN del fixture se corrigieron para que tengan dígito verificador).
package openfoodfacts_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/catalogo/adaptadores/openfoodfacts"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/reloj"
)

// El adaptador cumple el puerto del servicio.
var _ servicio.ConsultorEAN = (*openfoodfacts.Cliente)(nil)

const (
	eanGalletitas  = "7790000000010" // testdata/producto-encontrado.json
	eanInexistente = "7790000000997" // testdata/producto-no-encontrado.json
	camposPedidos  = "code,product_type,product_name,product_name_es,brands,quantity,image_front_url,selected_images"
)

var inicio = time.Date(2026, 12, 6, 15, 0, 0, 0, time.UTC)

func fixture(t *testing.T, nombre string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", nombre))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// servidorOFF es un Open Food Facts de mentira que registra cada pedido.
type servidorOFF struct {
	*httptest.Server
	mu      sync.Mutex
	pedidos []*http.Request
}

func nuevoServidor(t *testing.T, h http.HandlerFunc) *servidorOFF {
	t.Helper()
	s := &servidorOFF{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.pedidos = append(s.pedidos, r.Clone(context.Background()))
		s.mu.Unlock()
		h(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *servidorOFF) cantidad() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.pedidos)
}

func (s *servidorOFF) ultimo(t *testing.T) *http.Request {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.pedidos) == 0 {
		t.Fatal("el servidor no recibió pedidos")
	}
	return s.pedidos[len(s.pedidos)-1]
}

func responder(status int, cuerpo []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(cuerpo)
	}
}

func cliente(base string, r reloj.Reloj) *openfoodfacts.Cliente {
	return openfoodfacts.Nuevo(openfoodfacts.Opciones{BaseURL: base, Version: "1.2.3", Reloj: r})
}

// RF-12: valores fijos del plan (3 s, 256 KiB, 15 por minuto, host world).
func TestClienteOFF_Constantes(t *testing.T) {
	// Armada por partes: ninguna prueba nombra el host real (cmd/server/sin_ean_real_test.go).
	if want := "https://world." + "openfoodfacts" + ".org"; openfoodfacts.BaseURLPorDefecto != want {
		t.Errorf("BaseURLPorDefecto = %q; quiero %q", openfoodfacts.BaseURLPorDefecto, want)
	}
	if openfoodfacts.TimeoutPorDefecto != 3*time.Second {
		t.Errorf("TimeoutPorDefecto = %v; quiero 3s", openfoodfacts.TimeoutPorDefecto)
	}
	if openfoodfacts.MaxRespuesta != 256*1024 {
		t.Errorf("MaxRespuesta = %d; quiero 256 KiB", openfoodfacts.MaxRespuesta)
	}
	if openfoodfacts.TopePorMinuto != 15 {
		t.Errorf("TopePorMinuto = %d; quiero 15", openfoodfacts.TopePorMinuto)
	}
	if got := cliente("http://127.0.0.1:1", reloj.NuevoFalso(inicio)).Fuente(); got != "openfoodfacts" {
		t.Errorf("Fuente() = %q; quiero openfoodfacts", got)
	}
}

// RF-12 CP-13: el fixture de 01b → encontrado con nombre, nombre en
// español, marca y cantidad. Solo viaja el EAN: ruta v3, fields mínimos,
// GET sin cuerpo, User-Agent genérico sin contacto ni datos del comercio.
func TestClienteOFF_Encontrado_CP13(t *testing.T) {
	srv := nuevoServidor(t, responder(200, fixture(t, "producto-encontrado.json")))
	got, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), eanGalletitas)
	if err != nil {
		t.Fatalf("Consultar: %v", err)
	}
	quiero := dominio.ResultadoEAN{
		Codigo:   eanGalletitas,
		Nombre:   "Galletitas de agua",
		NombreES: "Galletitas de agua",
		Marca:    "Marca Ejemplo",
		Cantidad: "300 g",
	}
	if got != quiero {
		t.Errorf("Consultar = %+v; quiero %+v", got, quiero)
	}

	r := srv.ultimo(t)
	if r.Method != http.MethodGet {
		t.Errorf("método %s; quiero GET", r.Method)
	}
	// T-DIS-22 (ADR 0080): pedido universal de la v3; en la dirección solo viaja el EAN.
	if r.URL.Path != "/api/v3/product/"+eanGalletitas {
		t.Errorf("ruta %q; quiero /api/v3/product/%s", r.URL.Path, eanGalletitas)
	}
	q := r.URL.Query()
	if len(q) != 2 || q.Get("fields") != camposPedidos || q.Get("product_type") != "all" {
		t.Errorf("query %q; quiero solo product_type=all y fields=%s", r.URL.RawQuery, camposPedidos)
	}
	if ua := r.Header.Get("User-Agent"); ua != "POS-Almacen/1.2.3" {
		t.Errorf("User-Agent %q; quiero POS-Almacen/1.2.3 (sin contacto)", ua)
	}
	for _, h := range []string{"Cookie", "Authorization", "Referer", "From"} {
		if v := r.Header.Get(h); v != "" {
			t.Errorf("cabecera %s = %q; solo viaja el EAN", h, v)
		}
	}
	if r.ContentLength > 0 {
		t.Errorf("el GET lleva cuerpo de %d bytes", r.ContentLength)
	}
}

// RF-12: prefiere los campos tal cual vienen; el nombre lo arma el dominio.
func TestClienteOFF_CamposDistintos(t *testing.T) {
	cuerpo := `{"code":"7791234567898","product":{"product_name":"Water crackers","product_name_es":"",` +
		`"brands":"Otra Marca, Grupo","quantity":"200 g"},"status":1,"status_verbose":"product found"}`
	srv := nuevoServidor(t, responder(200, []byte(cuerpo)))
	got, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), "7791234567898")
	if err != nil {
		t.Fatalf("Consultar: %v", err)
	}
	quiero := dominio.ResultadoEAN{Codigo: "7791234567898", Nombre: "Water crackers", Marca: "Otra Marca, Grupo", Cantidad: "200 g"}
	if got != quiero {
		t.Errorf("Consultar = %+v; quiero %+v", got, quiero)
	}
}

// RF-12: 404, status 0, sin producto o sin nombre → no encontrado (alta
// manual; no es una falla).
func TestClienteOFF_NoEncontrado(t *testing.T) {
	casos := []struct {
		nombre string
		status int
		cuerpo string
	}{
		{"404 con status 0 (fixture)", 404, string(fixture(t, "producto-no-encontrado.json"))},
		{"404 sin cuerpo", 404, ""},
		{"200 con status 0", 200, `{"code":"7790000000997","status":0,"status_verbose":"product not found"}`},
		{"200 status 1 sin product", 200, `{"code":"7790000000997","status":1}`},
		{"200 status 1 con product vacío", 200, `{"code":"7790000000997","product":{},"status":1}`},
		{"200 status 1 sin nombre", 200, `{"code":"7790000000997","product":{"product_name":"","product_name_es":"  ","brands":"X"},"status":1}`},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			srv := nuevoServidor(t, responder(c.status, []byte(c.cuerpo)))
			_, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), eanInexistente)
			if !errors.Is(err, dominio.ErrEANNoEncontrado) {
				t.Errorf("err = %v; quiero ErrEANNoEncontrado", err)
			}
		})
	}
}

// RF-12, offline primero: 429, 503, otros errores, respuesta rota y red
// caída → sin conexión (un solo intento, sin reintento).
func TestClienteOFF_SinConexion(t *testing.T) {
	casos := []struct {
		nombre string
		status int
		cuerpo string
	}{
		{"429 (límite de OFF)", 429, `{"error":"too many requests"}`},
		{"503 (límite global)", 503, ""},
		{"500", 500, "error"},
		{"200 con JSON roto", 200, `{"code":"7790000000010","product":`},
		{"200 con HTML", 200, "<html>mantenimiento</html>"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			srv := nuevoServidor(t, responder(c.status, []byte(c.cuerpo)))
			_, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), eanGalletitas)
			if !errors.Is(err, dominio.ErrEANSinConexion) {
				t.Errorf("err = %v; quiero ErrEANSinConexion", err)
			}
			if n := srv.cantidad(); n != 1 {
				t.Errorf("el servidor recibió %d pedidos; quiero 1 (sin reintento)", n)
			}
		})
	}

	t.Run("red caída", func(t *testing.T) {
		srv := httptest.NewServer(http.NotFoundHandler())
		base := srv.URL
		srv.Close()
		_, err := cliente(base, reloj.NuevoFalso(inicio)).Consultar(t.Context(), eanGalletitas)
		if !errors.Is(err, dominio.ErrEANSinConexion) {
			t.Errorf("err = %v; quiero ErrEANSinConexion", err)
		}
	})

	t.Run("servidor colgado hasta el deadline", func(t *testing.T) {
		liberar := make(chan struct{})
		srv := nuevoServidor(t, func(_ http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-liberar:
			}
		})
		defer close(liberar)
		c := openfoodfacts.Nuevo(openfoodfacts.Opciones{
			BaseURL: srv.URL, Version: "1.2.3", Reloj: reloj.NuevoFalso(inicio), Timeout: 50 * time.Millisecond,
		})
		_, err := c.Consultar(context.Background(), eanGalletitas)
		if !errors.Is(err, dominio.ErrEANSinConexion) {
			t.Errorf("err = %v; quiero ErrEANSinConexion", err)
		}
	})

	t.Run("contexto del pedido cancelado", func(t *testing.T) {
		srv := nuevoServidor(t, responder(200, fixture(t, "producto-encontrado.json")))
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		_, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(ctx, eanGalletitas)
		if !errors.Is(err, dominio.ErrEANSinConexion) {
			t.Errorf("err = %v; quiero ErrEANSinConexion", err)
		}
	})
}

// RF-12: la respuesta se lee con io.LimitReader de 256 KiB. Una respuesta
// más grande queda cortada (JSON incompleto → sin conexión, no se cachea);
// una grande pero dentro del tope se lee entera.
func TestClienteOFF_CuerpoCortado(t *testing.T) {
	armar := func(relleno int) []byte {
		return []byte(`{"code":"7790000000010","product":{"product_name":"Galletitas","quantity":"` +
			strings.Repeat("a", relleno) + `"},"status":1}`)
	}
	t.Run("más de 256 KiB", func(t *testing.T) {
		srv := nuevoServidor(t, responder(200, armar(300*1024)))
		_, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), eanGalletitas)
		if !errors.Is(err, dominio.ErrEANSinConexion) {
			t.Errorf("err = %v; quiero ErrEANSinConexion (cuerpo cortado)", err)
		}
	})
	t.Run("200 KiB entra", func(t *testing.T) {
		srv := nuevoServidor(t, responder(200, armar(200*1024)))
		got, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), eanGalletitas)
		if err != nil {
			t.Fatalf("Consultar: %v", err)
		}
		if got.Nombre != "Galletitas" || len(got.Cantidad) != 100 { // recortada a 100 runas (revisión 3)
			t.Errorf("Consultar = nombre %q, cantidad de %d bytes", got.Nombre, len(got.Cantidad))
		}
	})
}

// RF-12, límite de OFF (15 lecturas de producto por minuto): el 16.º pedido
// del minuto no sale (sin conexión) y, pasado el minuto, se puede de nuevo.
// Reloj falso: sin esperas reales.
func TestClienteOFF_TopePorMinuto(t *testing.T) {
	srv := nuevoServidor(t, responder(200, fixture(t, "producto-encontrado.json")))
	r := reloj.NuevoFalso(inicio)
	c := cliente(srv.URL, r)
	for i := range 15 {
		if _, err := c.Consultar(t.Context(), eanGalletitas); err != nil {
			t.Fatalf("pedido %d: %v", i+1, err)
		}
		r.Avanzar(time.Second)
	}
	if _, err := c.Consultar(t.Context(), eanGalletitas); !errors.Is(err, dominio.ErrEANSinConexion) {
		t.Errorf("pedido 16 en el mismo minuto: err = %v; quiero ErrEANSinConexion", err)
	}
	if n := srv.cantidad(); n != 15 {
		t.Errorf("el servidor recibió %d pedidos; quiero 15 (el 16.º no sale)", n)
	}
	r.Avanzar(61 * time.Second)
	if _, err := c.Consultar(t.Context(), eanGalletitas); err != nil {
		t.Errorf("pasado el minuto: %v", err)
	}
	if n := srv.cantidad(); n != 16 {
		t.Errorf("el servidor recibió %d pedidos; quiero 16", n)
	}
}
