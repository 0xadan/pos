// FIX-20270101-clave-oferta (F-045, RF-14, RNF-08): el alta de una oferta con clave de solicitud no se repite si se
// perdió la respuesta. Vale para todos los tipos: comparten la ruta.
package main

import (
	"maps"
	"net/http"
	"strings"
	"testing"
)

func TestOfertaAlta_ClaveDeSolicitud(t *testing.T) {
	c := arrancarOfertas(t)
	cat := c.categoriaNueva("Lácteos")
	leche := c.alta(cat, "Leche", "NORMAL", 185_000, 120_000, "7795200000103", 0)
	pan := c.producto("Pan", "NORMAL", 102_000, 80_000, "7795200000110", 0)
	cola := c.producto("Cola", "NORMAL", 100_000, 60_000, "7795200000127", 0)
	lima := c.producto("Lima", "NORMAL", 100_000, 60_000, "7795200000134", 0)
	s, b := c.post("/api/grupos-precio", map[string]any{"nombre": "Gaseosas", "producto_id": cola})
	if s != http.StatusCreated {
		t.Fatalf("grupo = %d %s", s, b)
	}
	grupo := idDe(t, b, "")
	una := []itemOf{{leche, 1000, "ITEM"}}

	casos := []struct {
		nombre string
		cuerpo map[string]any
		cambio map[string]any // lo que hace que sea otro pedido
	}{
		{"precio", ofertaBody("Leche", "PRECIO", una, map[string]any{"precio_centavos": 170_000}), map[string]any{"precio_centavos": 171_000}},
		{"cantidad", ofertaBody("2 leches", "CANTIDAD", una, map[string]any{"precio_centavos": 340_000, "cantidad_minima": 2}), map[string]any{"cantidad_minima": 3}},
		{"combo", ofertaBody("Leche y pan", "COMBO", []itemOf{{leche, 1000, "ITEM"}, {pan, 1000, "ITEM"}}, map[string]any{"precio_centavos": 270_000}),
			map[string]any{"items": []map[string]any{{"producto_id": leche, "cantidad_milesimas": 1000, "rol": "ITEM"}, {"producto_id": cola, "cantidad_milesimas": 1000, "rol": "ITEM"}}}},
		{"cruzada", ofertaBody("Leche con pan", "CRUZADA", []itemOf{{leche, 1000, "DISPARADOR"}, {pan, 1000, "COMPLEMENTO"}}, map[string]any{"descuento_centavos": 10_000}),
			map[string]any{"descuento_centavos": 11_000}},
		{"grupo", ofertaBody("Gaseosas", "PRECIO", nil, map[string]any{"precio_centavos": 90_000, "grupo_precio_id": grupo}),
			map[string]any{"grupo_precio_id": 0, "items": []map[string]any{{"producto_id": lima, "cantidad_milesimas": 1000, "rol": "ITEM"}}}},
		{"escalera", escalera("Escalera", leche, escalones(2, 175_000, 3, 165_000), nil), map[string]any{"escalones": escalones(2, 175_000, 3, 164_000)}},
		{"categoría", cuerpoCat("10 % en lácteos", cat, 1000, nil), map[string]any{"descuento_pb": 900}},
		{"monto", cuerpoMonto("5 % desde $30.000", 3_000_000, 500, nil), map[string]any{"monto_minimo_centavos": 2_900_000}},
		{"borrador", ofertaBody("Para después", "PRECIO", una, map[string]any{"precio_centavos": 170_000, "estado": "BORRADOR"}), map[string]any{"estado": "ACTIVA"}},
	}
	for _, x := range casos {
		t.Run(x.nombre, func(t *testing.T) {
			cuerpo := conClave(x.cuerpo, "of-"+x.nombre[:3]+"-"+x.cuerpo["tipo"].(string))
			s, b := c.post("/api/ofertas", cuerpo)
			if s != http.StatusCreated {
				t.Fatalf("alta = %d %s", s, b)
			}
			id, antes := idDe(t, b, "oferta"), c.cantidadOfertas()
			// Repetida, la misma; también si se terminó en el medio.
			for _, paso := range []string{"", "finalizar"} {
				if paso != "" {
					if s, b := c.post(rutaDeOferta(id)+"/"+paso, nil); s != http.StatusOK {
						t.Fatalf("%s = %d %s", paso, s, b)
					}
				}
				if s, b = c.post("/api/ofertas", cuerpo); s != http.StatusCreated || idDe(t, b, "oferta") != id {
					t.Errorf("repetida %s = %d %s; quiero 201 con la oferta %d", paso, s, b, id)
				}
			}
			for campo, valor := range map[string]any{"cambio": nil, "titulo": "Otro título", "margen_minimo_pb": 1, "dias_semana": []int{1}, "vigencia_hasta": "2099-01-01T02:59:59.999Z"} {
				otro := maps.Clone(cuerpo)
				if campo == "cambio" {
					maps.Copy(otro, x.cambio)
				} else {
					otro[campo] = valor
				}
				s, b = c.post("/api/ofertas", otro)
				quiereError(t, campo, s, b, http.StatusConflict, "clave_repetida", txtClaveRep)
			}
			if n := c.cantidadOfertas(); n != antes {
				t.Errorf("ofertas = %d; quiero %d", n, antes)
			}
		})
	}
}

// RN-25, RN-21: la repetida no pide el PIN otra vez ni audita de nuevo; y un alta rechazada no gasta la clave.
func TestOfertaAlta_ClaveYBajoPiso(t *testing.T) {
	c := arrancarOfertas(t)
	cuerpo := conClave(ofertaBody("Leche", "PRECIO", []itemOf{{c.leche(), 1000, "ITEM"}}, map[string]any{"precio_centavos": 125_000}), "piso-1")
	s, b := c.post("/api/ofertas", cuerpo)
	if s != http.StatusConflict || codigoDe(b) != "bajo_piso" {
		t.Fatalf("bajo el piso = %d %s", s, b)
	}
	forzado := maps.Clone(cuerpo)
	forzado["forzar_bajo_piso"], forzado["pin"] = true, pinBueno
	if s, b = c.post("/api/ofertas", forzado); s != http.StatusCreated {
		t.Fatalf("forzada = %d %s", s, b)
	}
	id := idDe(t, b, "oferta")
	for nombre, x := range map[string]map[string]any{"con PIN": forzado, "sin PIN": cuerpo} {
		if s, b = c.post("/api/ofertas", x); s != http.StatusCreated || idDe(t, b, "oferta") != id {
			t.Errorf("repetida %s = %d %s; quiero la oferta %d", nombre, s, b, id)
		}
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM log_auditoria WHERE accion = 'OFERTA_BAJO_PISO'"); n != 1 {
		t.Errorf("auditorías = %d; quiero 1", n)
	}
	if n := c.cantidadOfertas(); n != 1 {
		t.Errorf("ofertas = %d; quiero 1", n)
	}
}

func TestOfertaAlta_ClaveInvalidaYSinClave(t *testing.T) {
	c := arrancarOfertas(t)
	cuerpo := ofertaBody("Leche", "PRECIO", []itemOf{{c.leche(), 1000, "ITEM"}}, map[string]any{"precio_centavos": 170_000})
	for _, clave := range []string{"", "con espacio", strings.Repeat("a", 101)} {
		s, b := c.post("/api/ofertas", conClave(cuerpo, clave))
		quiereError(t, "clave "+clave, s, b, http.StatusBadRequest, "datos_invalidos", "La clave de la solicitud no es válida.")
	}
	delete(cuerpo, "clave_solicitud")
	for range 2 { // sin clave, como siempre: cada pedido es otra oferta
		if s, b := c.post("/api/ofertas", cuerpo); s != http.StatusCreated {
			t.Fatalf("sin clave = %d %s", s, b)
		}
	}
	if n := c.cantidadOfertas(); n != 2 {
		t.Errorf("ofertas = %d; quiero 2", n)
	}
}

func rutaDeOferta(id int64) string { return "/api/ofertas/" + itoa(id) }
