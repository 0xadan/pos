// RF-12 y RF-56 (ADR 0135): la foto por código en los catálogos de los supermercados. Se prueba contra
// httptest con una tienda armada a mano y hosts de prueba: ninguna prueba sale a internet.
package supermercados_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/catalogo/adaptadores/supermercados"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/reloj"
)

const (
	ean        = "7790000000010"
	hostFoto   = "fotos.invalid"
	hostFicha  = "tienda.invalid"
	fotoLimpia = "https://fotos.invalid/arquivos/ids/1/foto.jpg"
)

// cuerpoBueno es un producto del catálogo con la foto del código pedido.
const cuerpoBueno = `[{"productName":"Leche entera","brand":"Marca","link":"https://tienda.invalid/leche/p","items":[
	{"ean":"7790000000010","images":[{"imageUrl":"https://fotos.invalid/arquivos/ids/1/foto.jpg"}]}]}]`

type catalogo struct {
	mu      sync.Mutex
	estado  int
	cuerpo  string
	pedidos []*http.Request
	srv     *httptest.Server
}

func nuevoCatalogo(t *testing.T, estado int, cuerpo string) *catalogo {
	t.Helper()
	c := &catalogo{estado: estado, cuerpo: cuerpo}
	c.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.pedidos = append(c.pedidos, r.Clone(context.Background()))
		http.SetCookie(w, &http.Cookie{Name: "sesion", Value: "x", Path: "/"})
		if c.estado >= 300 && c.estado < 400 {
			w.Header().Set("Location", "/otro")
		}
		w.WriteHeader(c.estado)
		_, _ = w.Write([]byte(c.cuerpo))
	}))
	t.Cleanup(c.srv.Close)
	return c
}

func (c *catalogo) llamadas() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.pedidos)
}

func (c *catalogo) tienda() supermercados.Tienda {
	return supermercados.Tienda{Fuente: dominio.FuenteCarrefour, BaseURL: c.srv.URL,
		HostImagen: hostFoto, HostsFichas: []string{hostFicha}}
}

func (c *catalogo) cliente(o supermercados.Opciones) *supermercados.Cliente {
	return supermercados.Nuevo(c.tienda(), o)
}

// RF-12 ADR 0135 (punto 1): solo viaja el código, con un User-Agent genérico y sin cookies, ni siquiera la que
// puso la respuesta anterior.
func TestConsultar_SoloViajaElCodigo(t *testing.T) {
	cat := nuevoCatalogo(t, http.StatusOK, cuerpoBueno)
	cl := cat.cliente(supermercados.Opciones{Version: "1.2.3"})
	for range 2 {
		if _, err := cl.Consultar(t.Context(), ean); err != nil {
			t.Fatal(err)
		}
	}
	if len(cat.pedidos) != 2 {
		t.Fatalf("pedidos = %d; quiero 2", len(cat.pedidos))
	}
	for i, r := range cat.pedidos {
		if r.Method != http.MethodGet || r.URL.Path != "/api/catalog_system/pub/products/search" {
			t.Errorf("pedido %d = %s %s", i, r.Method, r.URL.Path)
		}
		if r.URL.RawQuery != "fq=alternateIds_Ean:"+ean {
			t.Errorf("pedido %d: consulta = %q; quiero solo el código", i, r.URL.RawQuery)
		}
		if ua := r.Header.Get("User-Agent"); ua != "POS-Almacen/1.2.3" {
			t.Errorf("User-Agent = %q", ua)
		}
		if len(r.Cookies()) != 0 || r.Header.Get("Authorization") != "" || r.Header.Get("Referer") != "" || r.ContentLength != 0 {
			t.Errorf("pedido %d lleva de más: cabeceras %v, cuerpo %d bytes", i, r.Header, r.ContentLength)
		}
	}
	if cl.Fuente() != dominio.FuenteCarrefour {
		t.Errorf("Fuente = %q", cl.Fuente())
	}
}

// RF-12 RF-56 ADR 0135 (puntos 1 y 2): solo la presentación con ese código y solo una foto https del host de
// fotos, sin parámetros. La ficha, solo del host de fichas.
func TestConsultar_QueFotoToma(t *testing.T) {
	item := func(codigo string, urls ...string) string {
		var im []string
		for _, u := range urls {
			im = append(im, `{"imageUrl":"`+u+`"}`)
		}
		return `{"ean":"` + codigo + `","images":[` + strings.Join(im, ",") + `]}`
	}
	prod := func(enlace string, items ...string) string {
		return `{"productName":"Leche\nentera","brand":"Marca","link":"` + enlace + `","items":[` + strings.Join(items, ",") + `]}`
	}
	ficha := "https://tienda.invalid/leche/p"
	buena := dominio.ResultadoEAN{Codigo: ean, Nombre: "Leche entera", Marca: "Marca", FotoURL: fotoLimpia, FichaURL: ficha}
	sinFicha := buena
	sinFicha.FichaURL = ""

	casos := []struct {
		nombre string
		cuerpo string
		quiero *dominio.ResultadoEAN // nil = no encontrado
	}{
		{"sin parámetros ni fragmento", "[" + prod(ficha+"?utm=1#x", item(ean, fotoLimpia+"?v=638#a")) + "]", &buena},
		{"otra presentación primero se ignora", "[" + prod(ficha, item("7790000000027", "https://fotos.invalid/otra.jpg"), item(ean, fotoLimpia)) + "]", &buena},
		{"otro producto primero se ignora", "[" + prod(ficha, item("7790000000027", "https://fotos.invalid/otra.jpg")) + "," + prod(ficha, item(ean, fotoLimpia)) + "]", &buena},
		{"la primera foto permitida", "[" + prod(ficha, item(ean, "https://otro.invalid/a.jpg", "http://fotos.invalid/b.jpg", fotoLimpia)) + "]", &buena},
		{"ficha de otro host no viaja", "[" + prod("https://otro.invalid/p", item(ean, fotoLimpia)) + "]", &sinFicha},
		{"solo otra presentación", "[" + prod(ficha, item("7790000000027", fotoLimpia)) + "]", nil},
		{"presentación sin código", "[" + prod(ficha, item("", fotoLimpia)) + "]", nil},
		{"foto de otro host", "[" + prod(ficha, item(ean, "https://otro.invalid/a.jpg")) + "]", nil},
		{"subdominio parecido", "[" + prod(ficha, item(ean, "https://fotos.invalid.otro.invalid/a.jpg")) + "]", nil},
		{"foto por http", "[" + prod(ficha, item(ean, "http://fotos.invalid/a.jpg")) + "]", nil},
		{"foto con usuario", "[" + prod(ficha, item(ean, "https://u:p@fotos.invalid/a.jpg")) + "]", nil},
		{"foto con puerto", "[" + prod(ficha, item(ean, "https://fotos.invalid:8443/a.jpg")) + "]", nil},
		{"dirección demasiado larga", "[" + prod(ficha, item(ean, "https://fotos.invalid/"+strings.Repeat("a", dominio.MaxURLFotoEAN)+".jpg")) + "]", nil},
		{"presentación sin fotos", "[" + prod(ficha, item(ean)) + "]", nil},
		{"lista vacía", "[]", nil},
		{"null", "null", nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := nuevoCatalogo(t, http.StatusOK, c.cuerpo).cliente(supermercados.Opciones{}).Consultar(t.Context(), ean)
			if c.quiero == nil {
				if !errors.Is(err, dominio.ErrEANNoEncontrado) || got != (dominio.ResultadoEAN{}) {
					t.Fatalf("= %+v, %v; quiero ErrEANNoEncontrado", got, err)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(got, *c.quiero) {
				t.Errorf("= %+v, %v\nquiero %+v", got, err, *c.quiero)
			}
		})
	}
}

// RF-12 ADR 0135: los ceros de la izquierda no cambian el código.
func TestConsultar_CerosALaIzquierda(t *testing.T) {
	cuerpo := `[{"items":[{"ean":"12345678905","images":[{"imageUrl":"` + fotoLimpia + `"}]}]}]`
	got, err := nuevoCatalogo(t, http.StatusOK, cuerpo).cliente(supermercados.Opciones{}).Consultar(t.Context(), "0012345678905")
	if err != nil || got.FotoURL != fotoLimpia || got.Codigo != "0012345678905" {
		t.Errorf("= %+v, %v", got, err)
	}
}

// RF-12 ADR 0135 (punto 1): 206 vale como 200; todo lo demás es «sin conexión», con un solo intento y sin
// seguir redirecciones.
func TestConsultar_EstadosYRespuestas(t *testing.T) {
	relleno := func(largo int) string { return cuerpoBueno + strings.Repeat(" ", largo-len(cuerpoBueno)) }
	casos := []struct {
		nombre string
		estado int
		cuerpo string
		err    error
	}{
		{"200", 200, cuerpoBueno, nil},
		{"206", 206, cuerpoBueno, nil},
		{"justo 2 MiB", 200, relleno(2 << 20), nil},
		{"2 MiB y un byte", 200, relleno(2<<20 + 1), dominio.ErrEANSinConexion},
		{"201", 201, cuerpoBueno, dominio.ErrEANSinConexion},
		{"301", 301, cuerpoBueno, dominio.ErrEANSinConexion},
		{"302", 302, cuerpoBueno, dominio.ErrEANSinConexion},
		{"404", 404, "[]", dominio.ErrEANSinConexion},
		{"429", 429, "[]", dominio.ErrEANSinConexion},
		{"500", 500, cuerpoBueno, dominio.ErrEANSinConexion},
		{"JSON cortado", 200, `[{"items":`, dominio.ErrEANSinConexion},
		{"página de error", 200, "<html></html>", dominio.ErrEANSinConexion},
		{"un objeto en vez de la lista", 200, `{"message":"x"}`, dominio.ErrEANSinConexion},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			cat := nuevoCatalogo(t, c.estado, c.cuerpo)
			got, err := cat.cliente(supermercados.Opciones{}).Consultar(t.Context(), ean)
			if c.err == nil {
				if err != nil || got.FotoURL != fotoLimpia {
					t.Errorf("= %+v, %v; quiero la foto", got, err)
				}
			} else if !errors.Is(err, c.err) || got != (dominio.ResultadoEAN{}) {
				t.Errorf("= %+v, %v; quiero %v", got, err, c.err)
			}
			if n := cat.llamadas(); n != 1 {
				t.Errorf("pedidos = %d; quiero 1 (sin reintento ni redirección)", n)
			}
		})
	}
}

type transporte func(*http.Request) (*http.Response, error)

func (f transporte) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// RF-12 ADR 0135 (punto 1): un error de red es «sin conexión», con un solo intento.
func TestConsultar_ErrorDeRed(t *testing.T) {
	n := 0
	cl := supermercados.Nuevo(supermercados.Tienda{BaseURL: "https://tienda.invalid", HostImagen: hostFoto},
		supermercados.Opciones{Transporte: transporte(func(*http.Request) (*http.Response, error) {
			n++
			return nil, errors.New("sin red")
		})})
	if _, err := cl.Consultar(t.Context(), ean); !errors.Is(err, dominio.ErrEANSinConexion) || n != 1 {
		t.Errorf("err = %v, intentos = %d; quiero ErrEANSinConexion y 1", err, n)
	}
}

// RF-12 ADR 0135 (punto 1): cada pedido corta a los 3 s.
func TestConsultar_PlazoDeTresSegundos(t *testing.T) {
	if supermercados.TimeoutPorDefecto != 3*time.Second {
		t.Fatalf("TimeoutPorDefecto = %v; quiero 3 s", supermercados.TimeoutPorDefecto)
	}
	var queda time.Duration
	cl := supermercados.Nuevo(supermercados.Tienda{BaseURL: "https://tienda.invalid"},
		supermercados.Opciones{Transporte: transporte(func(r *http.Request) (*http.Response, error) {
			if fin, hay := r.Context().Deadline(); hay {
				queda = time.Until(fin)
			}
			return nil, errors.New("sin red")
		})})
	_, _ = cl.Consultar(t.Context(), ean)
	// El margen de abajo es solo para una máquina cargada.
	if queda <= 2*time.Second || queda > 3*time.Second {
		t.Errorf("plazo del pedido = %v; quiero 3 s", queda)
	}
}

// RF-12 ADR 0135: un código que no es EAN-8 o EAN-13 válido no sale a la red.
func TestConsultar_CodigoNoConsultable(t *testing.T) {
	cat := nuevoCatalogo(t, http.StatusOK, cuerpoBueno)
	cl := cat.cliente(supermercados.Opciones{})
	for _, c := range []string{"", "123", "7790000000011", "779000000001a", "12345678901234", ean + "&x=1"} {
		if _, err := cl.Consultar(t.Context(), c); !errors.Is(err, dominio.ErrEANNoEncontrado) {
			t.Errorf("Consultar(%q) = %v; quiero ErrEANNoEncontrado", c, err)
		}
	}
	if n := cat.llamadas(); n != 0 {
		t.Errorf("salieron %d pedidos; quiero 0", n)
	}
}

// RF-12 ADR 0135 (punto 1): 30 pedidos por minuto cada tienda; el 31.º no sale.
func TestConsultar_TopePorMinuto(t *testing.T) {
	cat := nuevoCatalogo(t, http.StatusOK, cuerpoBueno)
	r := reloj.NuevoFalso(time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC))
	cl := cat.cliente(supermercados.Opciones{Reloj: r})
	for i := range 30 {
		if _, err := cl.Consultar(t.Context(), ean); err != nil {
			t.Fatalf("pedido %d: %v", i+1, err)
		}
	}
	quiereCortado := func(cuando string) {
		t.Helper()
		if _, err := cl.Consultar(t.Context(), ean); !errors.Is(err, dominio.ErrEANSinConexion) {
			t.Errorf("%s: err = %v; quiero ErrEANSinConexion", cuando, err)
		}
		if n := cat.llamadas(); n != 30 {
			t.Errorf("%s: pedidos = %d; quiero 30", cuando, n)
		}
	}
	quiereCortado("31.º en el mismo instante")
	r.Avanzar(59 * time.Second)
	quiereCortado("a los 59 s")

	// El tope es de cada tienda: otro cliente tiene el suyo.
	if _, err := cat.cliente(supermercados.Opciones{Reloj: r}).Consultar(t.Context(), ean); err != nil {
		t.Errorf("otra tienda: %v", err)
	}
	r.Avanzar(time.Second)
	if _, err := cl.Consultar(t.Context(), ean); err != nil || cat.llamadas() != 32 {
		t.Errorf("al minuto: %v, pedidos = %d; quiero 32", err, cat.llamadas())
	}
}

// RF-12 ADR 0135 (puntos 1 y 2): dos tiendas, cada una con su fuente y su host de fotos, todo por https. Los
// nombres reales no se escriben en pruebas (cmd/server los comprueba armados por partes).
func TestTiendas_ListaCerrada(t *testing.T) {
	c, j := supermercados.Carrefour, supermercados.Jumbo
	if c.Fuente != dominio.FuenteCarrefour || j.Fuente != dominio.FuenteJumbo {
		t.Errorf("fuentes = %q, %q", c.Fuente, j.Fuente)
	}
	for _, x := range []supermercados.Tienda{c, j} {
		host, https := strings.CutPrefix(x.BaseURL, "https://")
		if !https || !reflect.DeepEqual(x.HostsFichas, []string{host}) || x.HostImagen == "" || x.HostImagen == host {
			t.Errorf("tienda mal armada: %+v", x)
		}
	}
	if got := supermercados.HostsImagenes(); !reflect.DeepEqual(got, []string{c.HostImagen, j.HostImagen}) || c.HostImagen == j.HostImagen {
		t.Errorf("HostsImagenes = %v", got)
	}
}
