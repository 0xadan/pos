// RF-12 y CP-13 (T-DIS-22, propuesta 0062, ADR 0080; ADR 0049): cableado de las fuentes de códigos de barras.
// Con POS_EAN real salen, en orden, Open Food Facts y Precios Claros, y el transporte solo-loopback de TestMain
// corta toda salida (el alta sigue «sin conexión»); con falso o apagado no se intenta ningún host. La llave
// fuentes_codigos se edita con PIN y rige al instante.
// RF-12 y RF-56 (ADR 0135): con POS_EAN real se suman Carrefour y Jumbo, solo para la foto; son las únicas salidas
// nuevas, y con falso o apagado no existen.
package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"testing"

	catalogodom "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/flags"
)

const eanPrueba = "7790000000010"

// Hosts reales armados por partes: ninguna prueba los nombra enteros (sin_ean_real_test.go).
var (
	hostOFF      = "world.open" + "food" + "facts" + ".org"
	hostFotosOFF = "images.open" + "food" + "facts" + ".org"
	hostPC       = "d3e6htiiul5ek9" + ".cloudfront" + ".net"
	// ADR 0135: catálogo y fotos de los supermercados.
	hostCarrefour      = "www.carre" + "four" + ".com.ar"
	hostJumbo          = "www.jum" + "bo" + ".com.ar"
	hostFotosCarrefour = "carre" + "fourar.vtex" + "img.com.br"
	hostFotosJumbo     = "jum" + "boargentina.vtex" + "img.com.br"
)

// RF-12 ADR 0049
func TestServidor_FuentesCodigos_SoloLoopback(t *testing.T) {
	t.Run("las fuentes reales, en orden, intentan sus hosts y el transporte las corta", func(t *testing.T) {
		vistos := registrarSalidas(t)
		fuentes, fotos := fuentesEANDe(config.EANOpenFoodFacts)
		if len(fuentes) != 2 || fuentes[0].Fuente() != catalogodom.FuenteOpenFoodFacts || fuentes[1].Fuente() != catalogodom.FuentePreciosClaros {
			t.Fatalf("fuentes = %v; quiero Open Food Facts y después Precios Claros", fuentes)
		}
		for _, f := range fuentes {
			if _, err := f.Consultar(t.Context(), eanPrueba); !errors.Is(err, catalogodom.ErrEANSinConexion) {
				t.Errorf("%s: err = %v; quiero ErrEANSinConexion (el transporte solo-loopback corta la salida)", f.Fuente(), err)
			}
		}
		if fotos == nil {
			t.Fatal("las fuentes reales tienen que traer el descargador de la foto sugerida")
		}
		if _, err := fotos.Descargar(t.Context(), "https://"+hostFotosOFF+"/images/products/779/front_es.3.400.jpg"); err == nil {
			t.Error("la descarga de la foto salió de loopback")
		}
		if got := vistos.vistos(); !reflect.DeepEqual(got, []string{hostOFF, hostPC, hostFotosOFF}) {
			t.Errorf("hosts a los que intentó salir = %v; quiero %v", got, []string{hostOFF, hostPC, hostFotosOFF})
		}
		// Una dirección fuera de la lista cerrada ni siquiera llega al transporte.
		antes := len(vistos.vistos())
		for _, u := range []string{"https://" + hostOFF + "/a.jpg", "https://" + hostPC + "/a.jpg", "https://malo.example/a.jpg", "http://" + hostFotosOFF + "/a.jpg"} {
			if _, err := fotos.Descargar(t.Context(), u); err == nil {
				t.Errorf("Descargar(%s) sin error", u)
			}
		}
		if n := len(vistos.vistos()); n != antes {
			t.Errorf("una dirección no permitida llegó al transporte (%v)", vistos.vistos()[antes:])
		}
	})

	t.Run("los supermercados salen solo a sus dos catálogos y a sus dos hosts de fotos, y el transporte los corta", func(t *testing.T) {
		vistos := registrarSalidas(t)
		deFoto := fuentesFotoDe(config.EANOpenFoodFacts)
		if len(deFoto) != 2 || deFoto[0].Fuente() != catalogodom.FuenteCarrefour || deFoto[1].Fuente() != catalogodom.FuenteJumbo {
			t.Fatalf("fuentes de foto = %v; quiero Carrefour y después Jumbo", deFoto)
		}
		for _, f := range deFoto {
			if _, err := f.Consultar(t.Context(), eanPrueba); !errors.Is(err, catalogodom.ErrEANSinConexion) {
				t.Errorf("%s: err = %v; quiero ErrEANSinConexion (el transporte solo-loopback corta la salida)", f.Fuente(), err)
			}
		}
		_, fotos := fuentesEANDe(config.EANOpenFoodFacts)
		for _, h := range []string{hostFotosCarrefour, hostFotosJumbo} {
			if _, err := fotos.Descargar(t.Context(), "https://"+h+"/arquivos/ids/1/foto.jpg"); err == nil {
				t.Errorf("la descarga de la foto de %s salió de loopback", h)
			}
		}
		quiero := []string{hostCarrefour, hostJumbo, hostFotosCarrefour, hostFotosJumbo}
		if got := vistos.vistos(); !reflect.DeepEqual(got, quiero) {
			t.Errorf("hosts a los que intentó salir = %v; quiero %v", got, quiero)
		}
		// Del catálogo de un supermercado no se baja ninguna foto, y sus fotos solo van por https.
		for _, u := range []string{"https://" + hostCarrefour + "/a.jpg", "https://" + hostJumbo + "/a.jpg", "http://" + hostFotosCarrefour + "/a.jpg"} {
			if _, err := fotos.Descargar(t.Context(), u); err == nil {
				t.Errorf("Descargar(%s) sin error", u)
			}
		}
		if got := vistos.vistos(); len(got) != len(quiero) {
			t.Errorf("una dirección no permitida llegó al transporte (%v)", got[len(quiero):])
		}
	})

	t.Run("falso y apagado no salen a ningún host", func(t *testing.T) {
		vistos := registrarSalidas(t)
		fuentes, fotos := fuentesEANDe(config.EANFalso)
		if len(fuentes) != 1 || fuentes[0].Fuente() != "falso" || fotos == nil {
			t.Fatalf("falso: fuentes = %v, fotos = %v", fuentes, fotos)
		}
		if r, err := fuentes[0].Consultar(t.Context(), eanPrueba); err != nil || r.FotoURL == "" {
			t.Errorf("falso: Consultar = %+v, %v; quiero el producto fijo con foto", r, err)
		} else if _, err := fotos.Descargar(t.Context(), r.FotoURL); err != nil {
			t.Errorf("falso: Descargar = %v", err)
		}
		fuentes, fotos = fuentesEANDe(config.EANApagado)
		if len(fuentes) != 1 || fotos != nil {
			t.Fatalf("apagado: fuentes = %v, fotos = %v; quiero una fuente apagada y sin fotos", fuentes, fotos)
		}
		if _, err := fuentes[0].Consultar(t.Context(), eanPrueba); !errors.Is(err, catalogodom.ErrEANSinConexion) {
			t.Errorf("apagado: err = %v; quiero ErrEANSinConexion", err)
		}
		// ADR 0135: con el falso o apagado no hay fuentes de foto de internet.
		for _, modo := range []string{config.EANFalso, config.EANApagado} {
			if deFoto := fuentesFotoDe(modo); len(deFoto) != 0 {
				t.Errorf("%s: fuentes de foto = %v; quiero ninguna", modo, deFoto)
			}
		}
		if got := vistos.vistos(); len(got) != 0 {
			t.Errorf("hosts a los que intentó salir = %v; quiero ninguno", got)
		}
	})

	t.Run("con las fuentes reales y sin internet el alta sigue", func(t *testing.T) {
		vistos := registrarSalidas(t)
		env, dir := envMigrada(t)
		env["POS_EAN"] = config.EANOpenFoodFacts
		e := arrancar(t, env)
		defer apagar(t, e)
		c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 15 * 1e9}, cookie: sembrarSesion(t, dir)}
		s, b := c.pedir("GET", "/api/catalogo/ean/"+eanPrueba, nil, nil)
		var r struct {
			Estado       string `json:"estado"`
			Nombre       string `json:"nombre"`
			FotoSugerida any    `json:"foto_sugerida"`
		}
		if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Estado != "sin_conexion" || r.Nombre != "" || r.FotoSugerida != nil {
			t.Fatalf("GET /api/catalogo/ean = %d %s; quiero 200 sin_conexion con los campos vacíos", s, b)
		}
		// La cadena va en orden; los supermercados se consultan a la vez que ella (ADR 0135, punto 3), una vez cada
		// uno. Cualquier otro host es una salida que nadie decidió.
		externos, supermercados := []string{}, []string{}
		for _, h := range vistos.vistos() {
			switch {
			case h == hostOFF || h == hostPC:
				externos = append(externos, h)
			case h == hostCarrefour || h == hostJumbo:
				supermercados = append(supermercados, h)
			case h != "127.0.0.1" && h != e.addr:
				t.Errorf("salida inesperada a %s", h)
			}
		}
		if !reflect.DeepEqual(externos, []string{hostOFF, hostPC}) {
			t.Errorf("fuentes intentadas = %v; quiero %v, en ese orden", externos, []string{hostOFF, hostPC})
		}
		slices.Sort(supermercados)
		if !reflect.DeepEqual(supermercados, []string{hostCarrefour, hostJumbo}) {
			t.Errorf("supermercados intentados = %v; quiero una vez %s y una vez %s", supermercados, hostCarrefour, hostJumbo)
		}
	})
}

// RF-12: cada fuente real tiene su llave; el falso no depende de ninguna.
func TestFuenteEANPrendida(t *testing.T) {
	f := flags.Features{FuentesCodigos: flags.FuentesCodigos{OpenFoodFacts: true, PreciosClaros: false}}
	for fuente, quiero := range map[string]bool{catalogodom.FuenteOpenFoodFacts: true, catalogodom.FuentePreciosClaros: false, "falso": true} {
		if got := fuenteEANPrendida(f, fuente); got != quiero {
			t.Errorf("fuenteEANPrendida(%s) = %v; quiero %v", fuente, got, quiero)
		}
	}
	f.FuentesCodigos = flags.FuentesCodigos{PreciosClaros: true}
	if fuenteEANPrendida(f, catalogodom.FuenteOpenFoodFacts) || !fuenteEANPrendida(f, catalogodom.FuentePreciosClaros) {
		t.Error("las llaves están cruzadas")
	}
}

// RF-12, RN-21: fuentes_codigos se cambia desde Configuración con PIN y rige al instante (sin reiniciar).
func TestServidor_FuentesCodigos_LlaveConPIN(t *testing.T) {
	c := arrancarStock(t)
	defer apagar(t, c.e)
	sec := c.seccionFlags()
	if got, ok := sec.Valores["fuentes_codigos"].(map[string]any); !ok || got["openfoodfacts"] != true || got["preciosclaros"] != true {
		t.Fatalf("fuentes_codigos = %#v; quiero las dos prendidas por defecto", sec.Valores["fuentes_codigos"])
	}
	sec.Valores["fuentes_codigos"] = map[string]any{"openfoodfacts": true, "preciosclaros": false}
	if s, b := c.pedir("PUT", "/api/configuracion/flags", map[string]any{"huella": sec.Huella, "valores": sec.Valores}, c.origin); s == http.StatusOK {
		t.Fatalf("PUT sin PIN = %d %s; quiero que pida el PIN", s, b)
	}
	s, b := c.pedir("PUT", "/api/configuracion/flags", map[string]any{"huella": sec.Huella, "pin": pinBueno, "valores": sec.Valores}, c.origin)
	if s != http.StatusOK {
		t.Fatalf("PUT fuentes_codigos = %d %s", s, b)
	}
	despues := c.seccionFlags()
	if got, _ := despues.Valores["fuentes_codigos"].(map[string]any); got["openfoodfacts"] != true || got["preciosclaros"] != false {
		t.Errorf("después de guardar fuentes_codigos = %#v", despues.Valores["fuentes_codigos"])
	}
	if despues.PendienteReinicio {
		t.Error("fuentes_codigos tiene que aplicarse al instante, sin reiniciar (RNF-10)")
	}
}
