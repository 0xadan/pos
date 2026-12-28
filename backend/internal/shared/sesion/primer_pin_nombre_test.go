package sesion_test

import (
	"strings"
	"testing"
)

// T-NUE-66, RF-26: sin PIN la pantalla lo sabe sin sondear; al crearlo puede poner el nombre del Dueño.
func TestPrimerPIN_NombreYConsulta(t *testing.T) {
	a := nuevaAPI(t, sinPIN)
	cuerpoIgual(t, a.pedir("GET", "/api/sesion", "", "").cuerpo, `{"emparejado":false,"falta_pin_dueno":true}`)
	if r := a.pedir("POST", "/api/dueno/pin", `{"pin":"4721","nombre":"`+strings.Repeat("a", 61)+`"}`, ""); r.codigo != 400 || !strings.Contains(r.cuerpo, "nombre_invalido") {
		t.Fatalf("nombre largo = %d %s", r.codigo, r.cuerpo)
	}
	if r := a.pedir("POST", "/api/dueno/pin", `{"pin":"4721","nombre":" José Pérez "}`, ""); r.codigo != 204 {
		t.Fatalf("crear = %d %s", r.codigo, r.cuerpo)
	}
	cuerpoIgual(t, a.pedir("GET", "/api/sesion", "", "").cuerpo, `{"emparejado":false}`)
	var nombre string
	if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT nombre FROM usuario WHERE rol = 'DUENO'").Scan(&nombre); err != nil || nombre != "José Pérez" {
		t.Errorf("nombre = %q, %v", nombre, err)
	}
}
