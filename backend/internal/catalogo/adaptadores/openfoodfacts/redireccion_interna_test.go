// RF-12: CheckRedirect del cliente Open Food Facts con pedidos armados a mano (revisión T-PC1-20, 14).
package openfoodfacts

import (
	"errors"
	"net/http"
	"net/url"
	"testing"
)

func TestSoloHTTPSMismoHost(t *testing.T) {
	pedido := func(u string) *http.Request {
		t.Helper()
		pu, err := url.Parse(u)
		if err != nil {
			t.Fatal(err)
		}
		return &http.Request{URL: pu}
	}
	orig := pedido("https://off.example/api/v2/product/1")
	casos := []struct {
		nombre string
		req    string
		via    int
		sigue  bool
	}{
		{"mismo host https", "https://off.example/otro", 1, true},
		{"mismo host https, segunda", "https://off.example/otro", 2, true},
		{"otro host https", "https://malo.example/otro", 1, false},
		{"mismo host con otro puerto", "https://off.example:8443/otro", 1, false},
		{"mismo host http", "http://off.example/otro", 1, false},
		{"sin via", "https://off.example/otro", 0, false},
		{"límite de redirecciones", "https://off.example/otro", 3, false},
		{"pasado el límite", "https://off.example/otro", 5, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			via := make([]*http.Request, c.via)
			for i := range via {
				via[i] = orig
			}
			err := soloHTTPSMismoHost(pedido(c.req), via)
			if c.sigue && err != nil {
				t.Fatalf("err = %v; quiero que siga", err)
			}
			if !c.sigue && !errors.Is(err, http.ErrUseLastResponse) {
				t.Fatalf("err = %v; quiero http.ErrUseLastResponse", err)
			}
		})
	}
}
