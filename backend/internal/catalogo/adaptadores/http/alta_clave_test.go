// RF-12 (F-043): el alta de un producto con clave de solicitud no se repite si se perdió la respuesta.
package http_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"pos/backend/internal/shared/operador"
)

func TestHTTP_AltaProducto_ClaveDeSolicitud(t *testing.T) {
	a := nuevaAPI(t, true)
	a.como(operador.RolDueno, true)
	cuerpo := a.yerba("5001")
	cuerpo["clave_solicitud"] = "alta-1"
	pid := id(t, a.pedir("POST", "/api/productos", cuerpo).quiere(t, 201).objeto(t))
	etiquetas := a.contar("SELECT count(*) FROM cola_etiqueta")

	// Repetido tal cual, también después de editar el producto: el mismo, sin escribir nada.
	a.exec("UPDATE producto SET nombre = 'Otro nombre' WHERE id = ?", pid)
	if otra := id(t, a.pedir("POST", "/api/productos", cuerpo).quiere(t, 201).objeto(t)); otra != pid {
		t.Errorf("repetida creó el producto %d; quiero %d", otra, pid)
	}
	if n := a.contar("SELECT count(*) FROM cola_etiqueta"); n != etiquetas {
		t.Errorf("etiquetas = %d; quiero %d", n, etiquetas)
	}

	// La misma clave con otros datos no crea ni cambia nada.
	distinto := a.yerba("5002")
	distinto["clave_solicitud"] = "alta-1"
	r := a.pedir("POST", "/api/productos", distinto)
	if r.codigo != http.StatusConflict || !strings.Contains(fmt.Sprint(r.objeto(t)), "clave_repetida") {
		t.Errorf("otros datos = %d %s; quiero 409 clave_repetida", r.codigo, r.cuerpo)
	}
	if n := a.contar("SELECT count(*) FROM producto WHERE referencia = '5002'"); n != 0 {
		t.Errorf("creó %d productos con la clave usada", n)
	}

	// Un alta que no entró no gasta la clave.
	malo := a.yerba("5003")
	malo["categoria_id"] = 999999
	malo["clave_solicitud"] = "alta-2"
	if r := a.pedir("POST", "/api/productos", malo); r.codigo < 400 {
		t.Fatalf("categoría inexistente = %d", r.codigo)
	}
	bueno := a.yerba("5003")
	bueno["clave_solicitud"] = "alta-2"
	a.pedir("POST", "/api/productos", bueno).quiere(t, 201)

	for _, clave := range []string{"", "con espacio", strings.Repeat("a", 101)} {
		c := a.yerba("5004")
		c["clave_solicitud"] = clave
		if r := a.pedir("POST", "/api/productos", c); r.codigo != http.StatusBadRequest {
			t.Errorf("clave %q = %d; quiero 400", clave, r.codigo)
		}
	}
	// Sin clave sigue andando.
	a.pedir("POST", "/api/productos", a.yerba("5004")).quiere(t, 201)
}

// RF-93: el grupo elegido es parte del pedido.
func TestHTTP_AltaProducto_ClaveConGrupo(t *testing.T) {
	a := nuevaAPI(t, true)
	a.como(operador.RolDueno, true)
	g := id(t, a.crearGrupo("Coca", nil))
	cuerpo := a.yerba("5101")
	cuerpo["clave_solicitud"] = "alta-g"
	cuerpo["grupo_precio_id"] = g
	pid := id(t, a.pedir("POST", "/api/productos", cuerpo).quiere(t, 201).objeto(t))
	if otra := id(t, a.pedir("POST", "/api/productos", cuerpo).quiere(t, 201).objeto(t)); otra != pid {
		t.Errorf("repetida creó el producto %d; quiero %d", otra, pid)
	}
	delete(cuerpo, "grupo_precio_id")
	if r := a.pedir("POST", "/api/productos", cuerpo); r.codigo != http.StatusConflict {
		t.Errorf("sin el grupo = %d; quiero 409", r.codigo)
	}
}
