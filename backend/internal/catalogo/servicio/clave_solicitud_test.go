// RNF-08 (auditoría 2026-12-26, B-105, ARQ-06): la carga de una lista valida la clave como el resto.
package servicio_test

import (
	"strings"
	"testing"

	"pos/backend/internal/catalogo/servicio"
)

func TestGuardarListaProveedor_ClaveLargaOConEspacios(t *testing.T) {
	e := nuevoEntorno(t, true)
	for _, clave := range []string{strings.Repeat("a", 101), "con espacio"} {
		_, _, err := e.svc.GuardarListaProveedor(conCaja(t), servicio.PedidoLista{ClaveSolicitud: clave})
		if err == nil || !strings.Contains(err.Error(), "La clave de la solicitud no es válida.") {
			t.Errorf("clave %q: err = %v", clave, err)
		}
	}
}
