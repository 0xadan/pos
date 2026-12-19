// RF-12 y CP-13 (T-DIS-22, propuesta 0062, ADR 0080): el pedido universal de Open Food Facts (v3,
// product_type=all) redirige a la base que tiene el producto; la foto del frente viaja como sugerencia y se baja
// solo de la lista cerrada de hosts de imágenes. Todo con httptest: nunca el servicio real.
package openfoodfacts_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/catalogo/adaptadores/openfoodfacts"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/reloj"
)

// El descargador cumple el puerto del servicio.
var _ servicio.DescargadorFotoEAN = (*openfoodfacts.Descargador)(nil)

const hostFotosPrueba = "fotos.example"

// servidorTLS es una base de mentira por https que registra cada pedido.
type servidorTLS struct {
	*httptest.Server
	mu      sync.Mutex
	pedidos []*http.Request
}

func nuevoTLS(t *testing.T, h http.HandlerFunc) *servidorTLS {
	t.Helper()
	s := &servidorTLS{}
	s.Server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.pedidos = append(s.pedidos, r.Clone(context.Background()))
		s.mu.Unlock()
		h(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *servidorTLS) host() string {
	u, _ := url.Parse(s.URL)
	return u.Host
}

func (s *servidorTLS) vistos() []*http.Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*http.Request(nil), s.pedidos...)
}

// redirigirA manda el pedido al mismo camino de otra base.
func redirigirA(destino func() string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, destino()+r.URL.RequestURI(), http.StatusFound)
	}
}

// clienteTLS arma el cliente contra origen, con permitidos como lista cerrada de redirección.
func clienteTLS(origen *servidorTLS, r reloj.Reloj, permitidos ...*servidorTLS) *openfoodfacts.Cliente {
	hosts := []string{origen.host()}
	for _, p := range permitidos {
		hosts = append(hosts, p.host())
	}
	return openfoodfacts.Nuevo(openfoodfacts.Opciones{BaseURL: origen.URL, Version: "1.2.3", Reloj: r,
		Transporte: origen.Client().Transport, HostsRedireccion: hosts, HostsImagenes: []string{hostFotosPrueba}})
}

// soloElEAN revisa que en un pedido saliente no viaje nada más que el EAN y el User-Agent genérico.
func soloElEAN(t *testing.T, r *http.Request, ean string) {
	t.Helper()
	if r.Method != http.MethodGet || r.ContentLength > 0 {
		t.Errorf("pedido %s con cuerpo de %d bytes; quiero GET sin cuerpo", r.Method, r.ContentLength)
	}
	if r.URL.Path != "/api/v3/product/"+ean {
		t.Errorf("ruta %q; quiero /api/v3/product/%s", r.URL.Path, ean)
	}
	q := r.URL.Query()
	if len(q) != 2 || q.Get("product_type") != "all" || q.Get("fields") != camposPedidos {
		t.Errorf("query %q; quiero solo product_type=all y fields", r.URL.RawQuery)
	}
	if ua := r.Header.Get("User-Agent"); ua != "POS-Almacen/1.2.3" {
		t.Errorf("User-Agent %q; quiero POS-Almacen/1.2.3", ua)
	}
	for _, h := range []string{"Cookie", "Authorization", "Referer", "From", "Origin", "X-Forwarded-For"} {
		if v := r.Header.Get(h); v != "" {
			t.Errorf("cabecera %s = %q; solo viaja el EAN", h, v)
		}
	}
	for nombre := range r.Header {
		switch nombre {
		case "User-Agent", "Accept", "Accept-Encoding":
		default:
			t.Errorf("cabecera inesperada %s = %q", nombre, r.Header.Get(nombre))
		}
	}
}

const productoBelleza = `{"code":"7790000000010","status":"success","result":{"id":"product_found"},"product":{` +
	`"product_type":"beauty","product_name":"Shampoo suave","product_name_es":"Shampoo suave","brands":"Marca Ejemplo",` +
	`"quantity":"400 ml","image_front_url":"https://fotos.example/images/products/779/front_en.3.400.jpg",` +
	`"selected_images":{"front":{"display":{"es":"https://fotos.example/images/products/779/front_es.5.400.jpg",` +
	`"en":"https://fotos.example/images/products/779/front_en.3.400.jpg"},"small":{"es":"https://fotos.example/x.200.jpg"}}}}}`

// RF-12 CP-13: 302 hacia otra base de la lista → se sigue y el producto llega con su foto y su ficha. En los
// dos pedidos solo viaja el EAN (sin Referer hacia la segunda base).
func TestClienteOFF_Universal_RedireccionEntreBases_CP13(t *testing.T) {
	belleza := nuevoTLS(t, responder(200, []byte(productoBelleza)))
	mundo := nuevoTLS(t, redirigirA(func() string { return belleza.URL }))
	got, err := clienteTLS(mundo, reloj.NuevoFalso(inicio), belleza).Consultar(t.Context(), eanGalletitas)
	if err != nil {
		t.Fatalf("Consultar: %v", err)
	}
	quiero := dominio.ResultadoEAN{
		Codigo: eanGalletitas, Nombre: "Shampoo suave", NombreES: "Shampoo suave", Marca: "Marca Ejemplo", Cantidad: "400 ml",
		// La foto elegida en español gana a image_front_url.
		FotoURL: "https://fotos.example/images/products/779/front_es.5.400.jpg",
		// La ficha sale de product_type (armada por partes: ninguna prueba nombra el host real).
		FichaURL: "https://world.open" + "beauty" + "facts" + ".org/product/" + eanGalletitas,
	}
	if got != quiero {
		t.Errorf("Consultar = %+v; quiero %+v", got, quiero)
	}
	if len(mundo.vistos()) != 1 || len(belleza.vistos()) != 1 {
		t.Fatalf("pedidos: origen %d, destino %d; quiero 1 y 1", len(mundo.vistos()), len(belleza.vistos()))
	}
	soloElEAN(t, mundo.vistos()[0], eanGalletitas)
	soloElEAN(t, belleza.vistos()[0], eanGalletitas)
}

// RF-12: una redirección a un host fuera de la lista, por http, o un tercer salto no se siguen: sin conexión y
// el destino no recibe nada.
func TestClienteOFF_Universal_RedireccionRechazada(t *testing.T) {
	t.Run("host ajeno por https", func(t *testing.T) {
		ajeno := nuevoTLS(t, responder(200, []byte(productoBelleza)))
		mundo := nuevoTLS(t, redirigirA(func() string { return ajeno.URL }))
		_, err := clienteTLS(mundo, reloj.NuevoFalso(inicio)).Consultar(t.Context(), eanGalletitas)
		if !errors.Is(err, dominio.ErrEANSinConexion) {
			t.Errorf("err = %v; quiero ErrEANSinConexion", err)
		}
		if n := len(ajeno.vistos()); n != 0 {
			t.Errorf("el host ajeno recibió %d pedidos; quiero 0", n)
		}
	})
	t.Run("host permitido pero por http", func(t *testing.T) {
		plano := nuevoServidor(t, responder(200, []byte(productoBelleza)))
		u, _ := url.Parse(plano.URL)
		mundo := nuevoTLS(t, redirigirA(func() string { return plano.URL }))
		c := openfoodfacts.Nuevo(openfoodfacts.Opciones{BaseURL: mundo.URL, Version: "1.2.3", Reloj: reloj.NuevoFalso(inicio),
			Transporte: mundo.Client().Transport, HostsRedireccion: []string{mundo.host(), u.Host}})
		if _, err := c.Consultar(t.Context(), eanGalletitas); !errors.Is(err, dominio.ErrEANSinConexion) {
			t.Errorf("err = %v; quiero ErrEANSinConexion", err)
		}
		if n := plano.cantidad(); n != 0 {
			t.Errorf("el destino http recibió %d pedidos; quiero 0", n)
		}
	})
	t.Run("ida y vuelta sin fin: corta al tercer salto", func(t *testing.T) {
		var a, b *servidorTLS
		a = nuevoTLS(t, redirigirA(func() string { return b.URL }))
		b = nuevoTLS(t, redirigirA(func() string { return a.URL }))
		_, err := clienteTLS(a, reloj.NuevoFalso(inicio), b).Consultar(t.Context(), eanGalletitas)
		if !errors.Is(err, dominio.ErrEANSinConexion) {
			t.Errorf("err = %v; quiero ErrEANSinConexion", err)
		}
		if n := len(a.vistos()) + len(b.vistos()); n != 1+openfoodfacts.MaxSaltos {
			t.Errorf("salieron %d pedidos; quiero %d (el original y %d saltos)", n, 1+openfoodfacts.MaxSaltos, openfoodfacts.MaxSaltos)
		}
	})
}

// RF-12: cada salto cuenta para el tope de 15 pedidos por minuto.
func TestClienteOFF_Universal_ElSaltoCuentaEnElTope(t *testing.T) {
	belleza := nuevoTLS(t, responder(200, []byte(productoBelleza)))
	mundo := nuevoTLS(t, redirigirA(func() string { return belleza.URL }))
	c := clienteTLS(mundo, reloj.NuevoFalso(inicio), belleza)
	for i := range 7 {
		if _, err := c.Consultar(t.Context(), eanGalletitas); err != nil {
			t.Fatalf("consulta %d: %v", i+1, err)
		}
	}
	// Van 14 pedidos: el 15.º sale, pero su salto ya no.
	if _, err := c.Consultar(t.Context(), eanGalletitas); !errors.Is(err, dominio.ErrEANSinConexion) {
		t.Errorf("consulta 8: err = %v; quiero ErrEANSinConexion", err)
	}
	if n := len(mundo.vistos()) + len(belleza.vistos()); n != openfoodfacts.TopePorMinuto {
		t.Errorf("salieron %d pedidos; quiero %d", n, openfoodfacts.TopePorMinuto)
	}
	if _, err := c.Consultar(t.Context(), eanGalletitas); !errors.Is(err, dominio.ErrEANSinConexion) {
		t.Errorf("consulta 9: err = %v; quiero ErrEANSinConexion", err)
	}
	if n := len(mundo.vistos()) + len(belleza.vistos()); n != openfoodfacts.TopePorMinuto {
		t.Errorf("pasado el tope salieron %d pedidos; quiero %d", n, openfoodfacts.TopePorMinuto)
	}
}

// RF-12: la foto solo se ofrece si su dirección es https de la lista cerrada; la ficha sale de product_type.
func TestClienteOFF_Universal_Foto(t *testing.T) {
	casos := []struct {
		nombre, producto string
		foto             string
		noEncontrado     bool
	}{
		{"solo image_front_url", `{"product_name":"Yerba","image_front_url":"https://fotos.example/a/front_es.4.400.jpg"}`,
			"https://fotos.example/a/front_es.4.400.jpg", false},
		{"elegida en español en un host ajeno: cae a image_front_url",
			`{"product_name":"Yerba","image_front_url":"https://fotos.example/a.jpg","selected_images":{"front":{"display":{"es":"https://malo.example/b.jpg"}}}}`,
			"https://fotos.example/a.jpg", false},
		{"foto en un host ajeno: sin foto", `{"product_name":"Yerba","image_front_url":"https://malo.example/a.jpg"}`, "", false},
		{"foto por http: sin foto", `{"product_name":"Yerba","image_front_url":"http://fotos.example/a.jpg"}`, "", false},
		{"foto que no es un texto: sin foto", `{"product_name":"Yerba","image_front_url":{"x":1},"selected_images":"no"}`, "", false},
		{"sin nombre pero con foto: encontrado", `{"product_name":"","image_front_url":"https://fotos.example/a.jpg"}`,
			"https://fotos.example/a.jpg", false},
		{"sin nombre y con foto ajena: no encontrado", `{"brands":"X","image_front_url":"https://malo.example/a.jpg"}`, "", true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			srv := nuevoTLS(t, responder(200, []byte(`{"code":"`+eanGalletitas+`","status":"success","product":`+c.producto+`}`)))
			got, err := clienteTLS(srv, reloj.NuevoFalso(inicio)).Consultar(t.Context(), eanGalletitas)
			if c.noEncontrado {
				if !errors.Is(err, dominio.ErrEANNoEncontrado) {
					t.Fatalf("err = %v; quiero ErrEANNoEncontrado", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Consultar: %v", err)
			}
			if got.FotoURL != c.foto {
				t.Errorf("FotoURL = %q; quiero %q", got.FotoURL, c.foto)
			}
			// Sin product_type y con una base de prueba: la ficha es la de alimentos; sin foto no hay ficha.
			ficha := ""
			if c.foto != "" {
				ficha = openfoodfacts.BaseURLPorDefecto + "/product/" + eanGalletitas
			}
			if got.FichaURL != ficha {
				t.Errorf("FichaURL = %q; quiero %q", got.FichaURL, ficha)
			}
		})
	}
}

// RF-12: el parser es tolerante. La forma de la v3 se tomó de la documentación (ADR 0080): un campo con otro
// tipo se toma como vacío y un "product" ausente, nulo o que no es un objeto es "no encontrado".
func TestClienteOFF_Universal_ParserTolerante(t *testing.T) {
	t.Run("campos con otro tipo", func(t *testing.T) {
		cuerpo := `{"code":"x","status":"success_with_warnings","warnings":[{"x":1}],"result":{"id":"product_found"},` +
			`"product":{"product_name":"Arroz largo fino","product_name_es":null,"brands":["Una","Dos"],"quantity":500,"otro":{"a":[1,2]}}}`
		srv := nuevoServidor(t, responder(200, []byte(cuerpo)))
		got, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), eanGalletitas)
		if err != nil {
			t.Fatalf("Consultar: %v", err)
		}
		if quiero := (dominio.ResultadoEAN{Codigo: eanGalletitas, Nombre: "Arroz largo fino"}); got != quiero {
			t.Errorf("Consultar = %+v; quiero %+v", got, quiero)
		}
	})
	for nombre, cuerpo := range map[string]string{
		"v3 no encontrado":     `{"code":"x","status":"failure","result":{"id":"product_not_found"},"errors":[{"message":{"id":"product_not_found"}}]}`,
		"product nulo":         `{"status":"success","product":null}`,
		"product es un texto":  `{"status":"success","product":"7790000000010"}`,
		"product es una lista": `{"status":"success","product":[1,2]}`,
		"objeto vacío":         `{}`,
	} {
		t.Run(nombre, func(t *testing.T) {
			srv := nuevoServidor(t, responder(200, []byte(cuerpo)))
			_, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), eanGalletitas)
			if !errors.Is(err, dominio.ErrEANNoEncontrado) {
				t.Errorf("err = %v; quiero ErrEANNoEncontrado", err)
			}
		})
	}
	for nombre, cuerpo := range map[string]string{"una lista": `[1,2,3]`, "un número": `42`, "vacío": ``} {
		t.Run("respuesta rara: "+nombre, func(t *testing.T) {
			srv := nuevoServidor(t, responder(200, []byte(cuerpo)))
			_, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), eanGalletitas)
			if !errors.Is(err, dominio.ErrEANSinConexion) {
				t.Errorf("err = %v; quiero ErrEANSinConexion", err)
			}
		})
	}
}

// RF-12: lo que no es un EAN-8/13 con dígito verificador no sale a la red.
func TestClienteOFF_EANInvalidoNoSale(t *testing.T) {
	srv := nuevoServidor(t, responder(200, fixture(t, "producto-encontrado.json")))
	c := cliente(srv.URL, reloj.NuevoFalso(inicio))
	for _, codigo := range []string{"", "123", "7790000000011", "779000000001a", "77900000000100", "../../etc/passwd", "7790000000010?x=1", "012345678905"} {
		if _, err := c.Consultar(t.Context(), codigo); !errors.Is(err, dominio.ErrEANNoEncontrado) {
			t.Errorf("Consultar(%q): err = %v; quiero ErrEANNoEncontrado", codigo, err)
		}
	}
	if n := srv.cantidad(); n != 0 {
		t.Errorf("salieron %d pedidos con códigos inválidos; quiero 0", n)
	}
}

// bytesFoto no hace falta que sea una imagen: el descargador solo mira host, tipo y tamaño (la imagen la valida el servicio).
var bytesFoto = []byte("\xff\xd8\xff\xe0 foto de prueba")

func descargador(srv *servidorTLS, hosts ...string) *openfoodfacts.Descargador {
	if len(hosts) == 0 {
		hosts = []string{srv.host()}
	}
	return openfoodfacts.NuevoDescargador(openfoodfacts.Opciones{Version: "1.2.3", Reloj: reloj.NuevoFalso(inicio),
		Transporte: srv.Client().Transport, HostsImagenes: hosts})
}

func responderFoto(tipo string, cuerpo []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", tipo)
		_, _ = w.Write(cuerpo)
	}
}

// RF-12: la foto se baja solo de un host de la lista, por https, y en el pedido no viaja nada del comercio.
func TestDescargador_Baja(t *testing.T) {
	if openfoodfacts.MaxBytesFotoEAN != 2<<20 || openfoodfacts.TimeoutFoto != 5*time.Second {
		t.Errorf("topes = %d bytes y %v; quiero 2 MiB y 5 s", openfoodfacts.MaxBytesFotoEAN, openfoodfacts.TimeoutFoto)
	}
	for _, tipo := range []string{"image/jpeg", "image/png", "image/jpeg; charset=binary"} {
		srv := nuevoTLS(t, responderFoto(tipo, bytesFoto))
		got, err := descargador(srv).Descargar(t.Context(), srv.URL+"/images/products/779/front_es.5.400.jpg")
		if err != nil || string(got) != string(bytesFoto) {
			t.Fatalf("%s: Descargar = %d bytes, %v", tipo, len(got), err)
		}
		r := srv.vistos()[0]
		if r.Method != http.MethodGet || r.URL.Path != "/images/products/779/front_es.5.400.jpg" || r.URL.RawQuery != "" {
			t.Errorf("pedido %s %s", r.Method, r.URL)
		}
		if ua := r.Header.Get("User-Agent"); ua != "POS-Almacen/1.2.3" {
			t.Errorf("User-Agent %q", ua)
		}
		for nombre := range r.Header {
			switch nombre {
			case "User-Agent", "Accept", "Accept-Encoding":
			default:
				t.Errorf("cabecera inesperada %s = %q", nombre, r.Header.Get(nombre))
			}
		}
	}
}

// RF-12: host ajeno, http, redirección, tipo que no es imagen, tamaño excedido y respuesta rara no bajan nada.
func TestDescargador_Rechazos(t *testing.T) {
	t.Run("host fuera de la lista: no sale", func(t *testing.T) {
		srv := nuevoTLS(t, responderFoto("image/jpeg", bytesFoto))
		_, err := descargador(srv, "fotos.example").Descargar(t.Context(), srv.URL+"/a.jpg")
		if !errors.Is(err, openfoodfacts.ErrFotoURL) || len(srv.vistos()) != 0 {
			t.Errorf("err = %v, pedidos = %d; quiero ErrFotoURL sin pedidos", err, len(srv.vistos()))
		}
	})
	t.Run("direcciones que no son https de la lista", func(t *testing.T) {
		srv := nuevoTLS(t, responderFoto("image/jpeg", bytesFoto))
		d := descargador(srv)
		for _, u := range []string{
			strings.Replace(srv.URL, "https://", "http://", 1) + "/a.jpg",
			"https://usuario@" + srv.host() + "/a.jpg",
			srv.URL + "/a.jpg?x=1",
			srv.URL + "/a.html",
			"file:///etc/passwd",
			"",
		} {
			if _, err := d.Descargar(t.Context(), u); !errors.Is(err, openfoodfacts.ErrFotoURL) {
				t.Errorf("Descargar(%q): err = %v; quiero ErrFotoURL", u, err)
			}
		}
		if n := len(srv.vistos()); n != 0 {
			t.Errorf("salieron %d pedidos; quiero 0", n)
		}
	})
	t.Run("redirección: no se sigue, ni a otro host ni al mismo", func(t *testing.T) {
		otro := nuevoTLS(t, responderFoto("image/jpeg", bytesFoto))
		for _, destino := range []string{otro.URL + "/a.jpg", "/otra.jpg"} {
			srv := nuevoTLS(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/otra.jpg" {
					responderFoto("image/jpeg", bytesFoto)(w, r)
					return
				}
				http.Redirect(w, r, destino, http.StatusFound)
			})
			_, err := descargador(srv, srv.host(), otro.host()).Descargar(t.Context(), srv.URL+"/a.jpg")
			if !errors.Is(err, openfoodfacts.ErrFotoEstado) {
				t.Errorf("redirección a %s: err = %v; quiero ErrFotoEstado", destino, err)
			}
			if len(srv.vistos()) != 1 || len(otro.vistos()) != 0 {
				t.Errorf("redirección a %s: se siguió (origen %d, otro %d pedidos)", destino, len(srv.vistos()), len(otro.vistos()))
			}
		}
	})
	for _, tipo := range []string{"text/html", "application/json", "image/svg+xml", "image/webp", "image/gif", ""} {
		t.Run("tipo "+tipo, func(t *testing.T) {
			srv := nuevoTLS(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header()["Content-Type"] = []string{tipo}
				_, _ = w.Write(bytesFoto)
			})
			if _, err := descargador(srv).Descargar(t.Context(), srv.URL+"/a.jpg"); !errors.Is(err, openfoodfacts.ErrFotoTipo) {
				t.Errorf("err = %v; quiero ErrFotoTipo", err)
			}
		})
	}
	t.Run("pesa más del tope, con Content-Length", func(t *testing.T) {
		srv := nuevoTLS(t, responderFoto("image/jpeg", make([]byte, openfoodfacts.MaxBytesFotoEAN+1)))
		if _, err := descargador(srv).Descargar(t.Context(), srv.URL+"/a.jpg"); !errors.Is(err, openfoodfacts.ErrFotoGrande) {
			t.Errorf("err = %v; quiero ErrFotoGrande", err)
		}
	})
	t.Run("pesa más del tope, sin Content-Length", func(t *testing.T) {
		srv := nuevoTLS(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "image/jpeg")
			trozo := make([]byte, 64*1024)
			for range openfoodfacts.MaxBytesFotoEAN/len(trozo) + 2 {
				if _, err := w.Write(trozo); err != nil {
					return
				}
				w.(http.Flusher).Flush()
			}
		})
		if _, err := descargador(srv).Descargar(t.Context(), srv.URL+"/a.jpg"); !errors.Is(err, openfoodfacts.ErrFotoGrande) {
			t.Errorf("err = %v; quiero ErrFotoGrande", err)
		}
	})
	t.Run("justo en el tope entra", func(t *testing.T) {
		srv := nuevoTLS(t, responderFoto("image/png", make([]byte, openfoodfacts.MaxBytesFotoEAN)))
		if b, err := descargador(srv).Descargar(t.Context(), srv.URL+"/a.png"); err != nil || len(b) != openfoodfacts.MaxBytesFotoEAN {
			t.Errorf("Descargar = %d bytes, %v", len(b), err)
		}
	})
	t.Run("404 y 500", func(t *testing.T) {
		for _, estado := range []int{404, 500, 429} {
			srv := nuevoTLS(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "image/jpeg")
				w.WriteHeader(estado)
			})
			if _, err := descargador(srv).Descargar(t.Context(), srv.URL+"/a.jpg"); !errors.Is(err, openfoodfacts.ErrFotoEstado) {
				t.Errorf("%d: err = %v; quiero ErrFotoEstado", estado, err)
			}
		}
	})
	t.Run("servidor colgado: corta por tiempo", func(t *testing.T) {
		liberar := make(chan struct{})
		srv := nuevoTLS(t, func(_ http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-liberar:
			}
		})
		defer close(liberar)
		d := openfoodfacts.NuevoDescargador(openfoodfacts.Opciones{Version: "1.2.3", Reloj: reloj.NuevoFalso(inicio),
			Transporte: srv.Client().Transport, HostsImagenes: []string{srv.host()}, Timeout: 50 * time.Millisecond})
		if _, err := d.Descargar(context.Background(), srv.URL+"/a.jpg"); !errors.Is(err, openfoodfacts.ErrFotoRed) {
			t.Errorf("err = %v; quiero ErrFotoRed", err)
		}
	})
	t.Run("tope por minuto", func(t *testing.T) {
		srv := nuevoTLS(t, responderFoto("image/jpeg", bytesFoto))
		d := descargador(srv)
		for i := range openfoodfacts.TopeFotosPorMin {
			if _, err := d.Descargar(t.Context(), srv.URL+"/a.jpg"); err != nil {
				t.Fatalf("descarga %d: %v", i+1, err)
			}
		}
		if _, err := d.Descargar(t.Context(), srv.URL+"/a.jpg"); !errors.Is(err, openfoodfacts.ErrFotoTope) {
			t.Errorf("err = %v; quiero ErrFotoTope", err)
		}
		if n := len(srv.vistos()); n != openfoodfacts.TopeFotosPorMin {
			t.Errorf("salieron %d pedidos; quiero %d", n, openfoodfacts.TopeFotosPorMin)
		}
	})
}
