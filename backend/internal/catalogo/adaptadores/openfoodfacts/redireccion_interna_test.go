// RF-12 (T-DIS-22, ADR 0080): CheckRedirect del cliente Open Food Facts con pedidos armados a mano. El pedido
// universal redirige a la base que tiene el producto: solo se sigue por https a uno de los cuatro hosts de la
// lista cerrada, hasta dos saltos, y sin Referer.
package openfoodfacts

import (
	"errors"
	"net/http"
	"net/url"
	"testing"
)

func TestRedireccionPermitida(t *testing.T) {
	pedido := func(u string) *http.Request {
		t.Helper()
		pu, err := url.Parse(u)
		if err != nil {
			t.Fatal(err)
		}
		return &http.Request{URL: pu, Header: http.Header{"Referer": {"https://origen.example/api/v3/product/1"}}}
	}
	// La lista cerrada, armada por partes: ninguna prueba nombra los hosts reales (cmd/server/sin_ean_real_test.go).
	var lista []string
	for _, base := range []string{"food", "beauty", "products", "petfood"} {
		lista = append(lista, "world.open"+base+"facts"+".org")
	}
	if got := HostsAPI(); len(got) != 4 || got[0] != lista[0] || got[1] != lista[1] || got[2] != lista[2] || got[3] != lista[3] {
		t.Fatalf("HostsAPI() = %v; quiero exactamente %v", got, lista)
	}
	orig := pedido("https://" + lista[0] + "/api/v3/product/1")
	casos := []struct {
		nombre string
		req    string
		via    int
		sigue  bool
	}{
		{"mismo host https", "https://" + lista[0] + "/otro", 1, true},
		{"perfumería", "https://" + lista[1] + "/api/v3/product/1", 1, true},
		{"limpieza y otros", "https://" + lista[2] + "/api/v3/product/1", 1, true},
		{"mascotas, segundo salto", "https://" + lista[3] + "/api/v3/product/1", 2, true},
		{"host ajeno https", "https://malo.example/api/v3/product/1", 1, false},
		{"subdominio que no está en la lista", "https://static." + lista[0][len("world."):] + "/x", 1, false},
		{"host parecido", "https://" + lista[0] + ".malo.example/x", 1, false},
		{"host de la lista con puerto", "https://" + lista[1] + ":8443/x", 1, false},
		{"host de la lista con usuario", "https://alguien@" + lista[1] + "/x", 1, false},
		{"host de la lista por http", "http://" + lista[1] + "/x", 1, false},
		{"sin via", "https://" + lista[0] + "/otro", 0, false},
		{"tercer salto", "https://" + lista[0] + "/otro", 3, false},
		{"pasado el límite", "https://" + lista[0] + "/otro", 5, false},
	}
	permitida := redireccionPermitida(hostsAPI)
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			via := make([]*http.Request, c.via)
			for i := range via {
				via[i] = orig
			}
			req := pedido(c.req)
			err := permitida(req, via)
			if c.sigue && err != nil {
				t.Fatalf("err = %v; quiero que siga", err)
			}
			if !c.sigue && !errors.Is(err, http.ErrUseLastResponse) {
				t.Fatalf("err = %v; quiero http.ErrUseLastResponse", err)
			}
			if c.sigue && req.Header.Get("Referer") != "" {
				t.Errorf("la redirección lleva Referer %q: al otro host solo le llega el EAN", req.Header.Get("Referer"))
			}
		})
	}
}

// RF-12: la lista cerrada de hosts de fotos y la validación de la dirección de una foto.
func TestURLFotoValida(t *testing.T) {
	var lista []string
	for _, base := range []string{"food", "beauty", "products", "petfood"} {
		lista = append(lista, "images.open"+base+"facts"+".org")
	}
	if got := HostsImagenes(); len(got) != 4 || got[0] != lista[0] || got[1] != lista[1] || got[2] != lista[2] || got[3] != lista[3] {
		t.Fatalf("HostsImagenes() = %v; quiero exactamente %v", got, lista)
	}
	largo := "https://" + lista[0] + "/images/products/"
	for len(largo) < 520 {
		largo += "a"
	}
	casos := []struct {
		nombre, u string
		vale      bool
	}{
		{"frente jpg", "https://" + lista[0] + "/images/products/779/000/000/0010/front_es.3.400.jpg", true},
		{"perfumería png", "https://" + lista[1] + "/images/products/1/front.PNG", true},
		{"http", "http://" + lista[0] + "/images/products/1/front.jpg", false},
		{"host ajeno", "https://malo.example/images/products/1/front.jpg", false},
		{"host de la API", "https://world." + lista[0][len("images."):] + "/images/1.jpg", false},
		{"con puerto", "https://" + lista[0] + ":444/1.jpg", false},
		{"con usuario", "https://u:p@" + lista[0] + "/1.jpg", false},
		{"con consulta", "https://" + lista[0] + "/1.jpg?x=1", false},
		{"con fragmento", "https://" + lista[0] + "/1.jpg#x", false},
		{"no es imagen", "https://" + lista[0] + "/1.svg", false},
		{"webp (sin decodificador)", "https://" + lista[0] + "/1.webp", false},
		{"muy larga", largo + ".jpg", false},
		{"vacía", "", false},
		{"archivo local", "file:///etc/passwd.jpg", false},
	}
	for _, c := range casos {
		if got := URLFotoValida(c.u, hostsImagenes); got != c.vale {
			t.Errorf("%s: URLFotoValida = %v; quiero %v", c.nombre, got, c.vale)
		}
	}
}
