package sesion_test

import (
	"encoding/json"
	"testing"
)

// T-NUE-65, RF-26: la pantalla sin emparejar muestra el nombre del local y, ante un PIN errado, cuántos
// intentos quedan.
func TestEmparejar_NombreLocalEIntentos(t *testing.T) {
	a := nuevaAPI(t, conPIN)
	a.svc.ConNombreLocal(func() string { return "Almacén Don José" })
	r := a.pedir("GET", "/api/sesion", "", "")
	cuerpoIgual(t, r.cuerpo, `{"emparejado":false,"nombre_local":"Almacén Don José"}`)
	for _, quedan := range []int{4, 3} {
		r = a.pedir("POST", "/api/sesion/emparejar", `{"pin":"0000"}`, "")
		var c struct {
			Error struct {
				Codigo  string `json:"codigo"`
				Quedan  int    `json:"intentos_restantes"`
				Mensaje string `json:"mensaje"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(r.cuerpo), &c); err != nil || r.codigo != 403 || c.Error.Codigo != "pin_incorrecto" ||
			c.Error.Quedan != quedan || c.Error.Mensaje == "" {
			t.Fatalf("PIN errado = %d %s; quiero quedan %d", r.codigo, r.cuerpo, quedan)
		}
	}
}
