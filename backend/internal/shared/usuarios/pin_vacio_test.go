// RN-21 (auditoría 2026-12-26, B-105, decisión del Dueño del 2026-12-27): un solo criterio en todos los módulos.
// PIN vacío = pin_requerido (409) sin auditar; mal formado = pin_formato y auditado.
package usuarios_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pos/backend/internal/shared/usuarios"
)

func TestRequierePIN_VacioYMalFormado(t *testing.T) {
	casos := []struct {
		nombre, pin, codigo string
		siempre             bool
		estado, auditados   int
	}{
		{"vacío", "", "pin_requerido", false, http.StatusConflict, 0},
		{"solo espacios", "   ", "pin_requerido", false, http.StatusConflict, 0},
		{"corto", "12", "pin_formato", false, http.StatusBadRequest, 1},
		{"con letras", "12ab", "pin_formato", false, http.StatusBadRequest, 1},
		// Emparejar y cambiar el PIN del Dueño (SiemprePIN) no cambian.
		{"vacío con SiemprePIN", "", "pin_formato", true, http.StatusBadRequest, 1},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t)
			id := e.duenoConPIN()
			antes := len(e.auditoria())
			sol := solicitud(id, e.caja, c.pin)
			sol.SiemprePIN = c.siempre
			_, err := e.svc.RequierePIN(t.Context(), sol)
			if got, ok := usuarios.TraducirErrorPIN(err); !ok || got.Codigo != c.codigo || got.Estado != c.estado || got.Mensaje != err.Error() {
				t.Errorf("TraducirErrorPIN(%v) = %+v, %v; quiero %s %d", err, got, ok, c.codigo, c.estado)
			}
			w := httptest.NewRecorder()
			if !e.svc.ResponderErrorPIN(w, err) || w.Code != c.estado || !strings.Contains(w.Body.String(), `"`+c.codigo+`"`) {
				t.Errorf("ResponderErrorPIN = %d %s", w.Code, w.Body)
			}
			if n := len(e.auditoria()) - antes; n != c.auditados {
				t.Errorf("renglones de auditoría: %d; quiero %d", n, c.auditados)
			}
			if errors.Is(err, usuarios.ErrPINIncorrecto) {
				t.Error("no es un PIN incorrecto")
			}
		})
	}
}
