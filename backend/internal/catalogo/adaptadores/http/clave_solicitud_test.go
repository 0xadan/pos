// RNF-08 (auditoría 2026-12-26, B-105, ARQ-06): catálogo valida la clave de la solicitud como el resto: de 1 a 100
// caracteres visibles.
package http_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"pos/backend/internal/shared/operador"
)

func TestHTTP_ClaveDeSolicitud_LargoYCaracteres(t *testing.T) {
	a := nuevaAPI(t, true)
	a.conGlobal(true)
	a.como(operador.RolDueno, true)
	sur := a.altaProveedor("Sur", nil)
	cuerpo := a.yerba("7790387000013")
	cuerpo["controla_stock"] = true
	pid := id(t, a.pedir("POST", "/api/productos", cuerpo).quiere(t, 201).objeto(t))
	for _, clave := range []string{strings.Repeat("a", 101), "con espacio", "clavé"} {
		for _, p := range []struct {
			ruta   string
			cuerpo map[string]any
		}{
			{"/api/pagos-pendientes", pagoCuerpo(clave, sur, "Flete", 100, "2026-12-05")},
			{"/api/compras", compra(clave, sur, nil, lineaUnidad(pid, 1000, 100))},
			{fmt.Sprintf("/api/productos/%d/stock/ajuste", pid), ajuste(clave, 0, 1000, "Conteo")},
		} {
			r := a.pedir("POST", p.ruta, p.cuerpo)
			if r.codigo != http.StatusBadRequest || !strings.Contains(fmt.Sprint(r.objeto(t)), "La clave de la solicitud no es válida.") {
				t.Errorf("%s con clave %q = %d %s", p.ruta, clave, r.codigo, r.cuerpo)
			}
		}
	}
}
