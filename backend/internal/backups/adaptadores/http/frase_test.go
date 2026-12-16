// RNF-04 RN-21 (T-PC6-14, ADR 0063): rutas de la frase del Dueño. Códigos y mensajes exactos del contrato, y la
// frase no sale por ninguna respuesta ni por el log.
package http_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"pos/backend/internal/shared/permisos"
)

const fraseAPI = "CENTINELA ñandú ágil"

func pedidoFrase(pin, frase, confirmacion string) map[string]any {
	return map[string]any{"pin": pin, "frase": frase, "confirmacion": confirmacion}
}

func TestAPI_Frase(t *testing.T) {
	a := nuevaAPI(t)
	const ruta = "/api/backups/frase"
	if b := strings.TrimSpace(string(a.esperar(http.StatusOK, "GET", ruta, nil))); b != `{"cargada":false,"cargada_en":null}` {
		t.Errorf("GET sin frase = %s", b)
	}

	casos := []struct {
		nombre          string
		cuerpo          any
		status          int
		codigo, mensaje string
	}{
		{"vacía", pedidoFrase(pinBueno, "", ""), 400, "frase_vacia", "Escribí la frase."},
		{"distintas", pedidoFrase(pinBueno, fraseAPI, "otra"), 400, "frases_distintas", "Las dos frases no coinciden."},
		{"inválida", pedidoFrase(pinBueno, fraseAPI+" ", fraseAPI+" "), 400, "frase_invalida",
			"La frase no puede empezar ni terminar con espacios, llevar saltos de línea o tabulaciones, ni pasar los 200 caracteres."},
		{"sin PIN", pedidoFrase("", fraseAPI, fraseAPI), 400, "pin_formato", ""},
		{"PIN malo", pedidoFrase("0000", fraseAPI, fraseAPI), 403, "pin_incorrecto", ""},
		{"campo desconocido", map[string]any{"pin": pinBueno, "frase": fraseAPI, "confirmacion": fraseAPI, "x": 1}, 400, "datos_invalidos", "Revisá los datos."},
	}
	for _, c := range casos {
		s, b := a.pedir("POST", ruta, c.cuerpo, opciones{})
		var e struct {
			Error struct{ Codigo, Mensaje string } `json:"error"`
		}
		_ = json.Unmarshal(b, &e)
		if s != c.status || e.Error.Codigo != c.codigo || c.mensaje != "" && e.Error.Mensaje != c.mensaje {
			t.Errorf("%s = %d %s; quiero %d %s %q", c.nombre, s, b, c.status, c.codigo, c.mensaje)
		}
	}
	if b := string(a.esperar(http.StatusOK, "GET", ruta, nil)); !strings.Contains(b, `"cargada":false`) {
		t.Errorf("un rechazo dejó la frase cargada: %s", b)
	}

	a.esperar(http.StatusNoContent, "POST", ruta, pedidoFrase(pinBueno, fraseAPI, fraseAPI))
	if b := strings.TrimSpace(string(a.esperar(http.StatusOK, "GET", ruta, nil))); b != `{"cargada":true,"cargada_en":"2026-12-12T23:00:00.000Z"}` {
		t.Errorf("GET con frase = %s", b)
	}
	for _, m := range []string{"GET", "POST"} {
		if s, _ := a.pedir(m, ruta, pedidoFrase(pinBueno, fraseAPI, fraseAPI), opciones{sinCookie: true}); s != http.StatusUnauthorized {
			t.Errorf("%s sin sesión = %d; quiero 401", m, s)
		}
		if !permisos.Vedadas[m+" "+ruta] {
			t.Errorf("%s %s no está vedada al Cajero", m, ruta)
		}
	}
	for donde, texto := range map[string]string{"una respuesta": a.cuerpos.String(), "el log": a.logs.String()} {
		if strings.Contains(texto, "CENTINELA") {
			t.Errorf("la frase aparece en %s", donde)
		}
	}
}
