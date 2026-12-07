// RF-12 y CP-13: GET /api/catalogo/ean/{codigo} con el consultor falso.
// Responde 200 con el estado (encontrado | no_encontrado | sin_conexion |
// no_consultable | existe_producto) para que el alta siga siempre; 400 solo si
// lo pedido no es un código de barras. Plan T-PC1-20, "Diseño > API" y "Plan
// de pruebas" tanda A.
package http_test

import (
	"fmt"
	"net/http"
	"testing"

	"pos/backend/internal/catalogo/adaptadores/falso"
)

const rutaEAN = "/api/catalogo/ean/"

// apiEAN arma la API con el consultor falso en modo normal.
func apiEAN(t *testing.T) (*api, *falso.ConsultorEAN) {
	t.Helper()
	a := nuevaAPI(t, true)
	f := falso.NuevoConsultorEAN(falso.ModoNormal)
	a.svc.FijarConsultorEAN(f)
	return a, f
}

// texto lee un campo de texto; ausente o null cuenta como "".
func texto(t *testing.T, m map[string]any, campo string) string {
	t.Helper()
	switch v := m[campo].(type) {
	case nil:
		return ""
	case string:
		return v
	default:
		t.Fatalf("campo %s = %#v; quiero texto", campo, v)
		return ""
	}
}

func desdeCache(t *testing.T, m map[string]any) bool {
	t.Helper()
	v, ok := m["desde_cache"].(bool)
	if !ok {
		t.Fatalf("desde_cache = %#v; quiero booleano", m["desde_cache"])
	}
	return v
}

// RF-12 CP-13 @PC-1: EAN del falso → nombre y marca para autocompletar; la
// segunda vez sale de la caché.
func TestHTTP_EAN_CP13(t *testing.T) {
	a, f := apiEAN(t)

	m := a.pedir("GET", rutaEAN+falso.EANEncontrado, nil).quiere(t, http.StatusOK).objeto(t)
	for campo, quiero := range map[string]string{
		"estado": "encontrado", "nombre": "Galletitas de agua 300 g", "marca": "Marca Ejemplo",
		"cantidad": "300 g", "fuente": "falso",
	} {
		if got := texto(t, m, campo); got != quiero {
			t.Errorf("%s = %q; quiero %q", campo, got, quiero)
		}
	}
	if desdeCache(t, m) {
		t.Error("desde_cache = true en la primera consulta")
	}
	if v, ok := m["producto_id"]; !ok || v != nil {
		t.Errorf("producto_id = %#v (presente %v); quiero null", v, ok)
	}

	m = a.pedir("GET", rutaEAN+falso.EANEncontrado, nil).quiere(t, http.StatusOK).objeto(t)
	if texto(t, m, "estado") != "encontrado" || !desdeCache(t, m) {
		t.Errorf("segunda consulta = %v; quiero encontrado desde la caché", m)
	}
	if n := f.Llamadas(); n != 1 {
		t.Errorf("el puerto recibió %d llamadas; quiero 1", n)
	}
}

// RF-12: todos los estados responden 200 (el alta sigue con campos vacíos).
func TestHTTP_EAN_Estados(t *testing.T) {
	a, f := apiEAN(t)
	y := id(t, a.pedir("POST", "/api/productos", a.yerba("4001")).quiere(t, http.StatusCreated).objeto(t))
	const eanYerba = "7791234567898"
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", y), codigo(eanYerba, 1, nil)).quiere(t, http.StatusCreated)

	casos := []struct {
		codigo, estado string
	}{
		{falso.EANNoEncontrado, "no_encontrado"},
		{falso.EANSinConexion, "sin_conexion"},
		{"1234", "no_consultable"},
		{"101", "no_consultable"},
		{"7790000000017", "no_consultable"},
	}
	for _, c := range casos {
		t.Run(c.estado+" "+c.codigo, func(t *testing.T) {
			m := a.pedir("GET", rutaEAN+c.codigo, nil).quiere(t, http.StatusOK).objeto(t)
			if got := texto(t, m, "estado"); got != c.estado {
				t.Errorf("estado = %q; quiero %q", got, c.estado)
			}
			if texto(t, m, "nombre") != "" || texto(t, m, "marca") != "" {
				t.Errorf("%s trae datos: %v", c.estado, m)
			}
		})
	}

	m := a.pedir("GET", rutaEAN+eanYerba, nil).quiere(t, http.StatusOK).objeto(t)
	if texto(t, m, "estado") != "existe_producto" || num(t, m, "producto_id") != y {
		t.Errorf("código cargado = %v; quiero existe_producto con producto_id %d", m, y)
	}
	if n := f.Llamadas(); n != 2 {
		t.Errorf("el puerto recibió %d llamadas; quiero 2 (no_encontrado y sin_conexion)", n)
	}
}

// RF-12: lo que no es un código de barras (letras, más de 20 dígitos) → 400
// datos_invalidos sin consultar. Solo GET.
func TestHTTP_EAN_Invalido(t *testing.T) {
	a, f := apiEAN(t)
	for _, c := range []string{"abc", "7790000000O10", "123456789012345678901", "%20"} {
		t.Run(c, func(t *testing.T) {
			a.pedir("GET", rutaEAN+c, nil).quiereError(t, http.StatusBadRequest, "datos_invalidos")
		})
	}
	if r := a.pedir("POST", rutaEAN+falso.EANEncontrado, nil); r.codigo != http.StatusMethodNotAllowed {
		t.Errorf("POST = %d; quiero 405", r.codigo)
	}
	if n := f.Llamadas(); n != 0 {
		t.Errorf("el puerto recibió %d llamadas; quiero 0", n)
	}
}
