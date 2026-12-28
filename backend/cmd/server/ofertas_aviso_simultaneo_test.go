package main

import (
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// RF-84 T-NUE-111 (I22): muchos avisos de venta cruzada a la vez no traban las lecturas. El pool
// de lectura es de 4: si cada pedido retiene una conexión y pide otra, nadie termina.
func TestRun_AvisoCruzadaSimultaneo(t *testing.T) { // RF-84
	c := arrancarOfertas(t)
	coca := c.producto("Coca-Cola 2,25 L", "NORMAL", 290_000, 200_000, "7795200000028", 0)
	papas := c.producto("Papas Lays 145 g", "NORMAL", 300_000, 150_000, "7795200000035", 0)
	if s, b := c.post("/api/ofertas", ofertaBody("Papas con $500 menos", "CRUZADA",
		[]itemOf{{coca, 2000, "DISPARADOR"}, {papas, 1000, "COMPLEMENTO"}},
		map[string]any{"descuento_centavos": 50_000})); s != http.StatusCreated {
		t.Fatalf("POST /api/ofertas = %d %s", s, b)
	}
	c.escanear("7795200000028", 2)

	casos := []struct {
		nombre, metodo, ruta, cuerpo string
		estado                       int
	}{
		{"aviso", http.MethodGet, "/api/caja/ofertas/aviso", "", http.StatusOK},
		// Una oferta que no es la candidata: busca si ya se había mostrado.
		{"mostrado de otra oferta", http.MethodPost, "/api/caja/ofertas/aviso/mostrado", `{"oferta_id":9999}`, http.StatusConflict},
	}
	for _, k := range casos {
		t.Run(k.nombre, func(t *testing.T) {
			cli := &http.Client{Timeout: 5 * time.Second}
			for range 5 {
				var wg sync.WaitGroup
				for range 8 {
					wg.Go(func() {
						r, err := http.NewRequest(k.metodo, "http://"+c.addr+k.ruta, strings.NewReader(k.cuerpo))
						if err != nil {
							t.Error(err)
							return
						}
						r.Header.Set("Content-Type", "application/json")
						r.AddCookie(&http.Cookie{Name: "pos_sesion", Value: string(c.cookie)})
						res, err := cli.Do(r)
						if err != nil {
							t.Errorf("no terminó: %v", err)
							return
						}
						defer res.Body.Close()
						if res.StatusCode != k.estado {
							t.Errorf("estado = %d; quiero %d", res.StatusCode, k.estado)
						}
					})
				}
				wg.Wait()
				if t.Failed() {
					return
				}
			}
		})
	}
}
