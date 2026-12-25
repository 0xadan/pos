// RF-11 RF-75 RN-02 RN-21 (auditoría 2026-12-25, D10): «Hoy» avisa si a un CUIT le falta el tope o lo facturado afuera.
package main

import (
	"net/http"
	"testing"
	"time"
)

func TestAvisosTopeSinCargar(t *testing.T) {
	const (
		cuit      = "20123456786"
		sinTope   = `"TOPE_SIN_CARGAR"`
		sinAfuera = `"FACTURADO_AFUERA_SIN_CARGAR"`
	)
	c := arrancarOperador(t)
	avisos := func() []byte {
		t.Helper()
		s, b := c.pedir("GET", "/api/salud/avisos", nil, nil)
		if s != http.StatusOK {
			t.Fatalf("avisos = %d %s", s, b)
		}
		return b
	}
	debe := func(quiero int, metodo, ruta string, cuerpo map[string]any) {
		t.Helper()
		if s, b := c.pedir(metodo, ruta, cuerpo, c.origin); s != quiero {
			t.Fatalf("%s %s = %d %s; quiero %d", metodo, ruta, s, b, quiero)
		}
	}
	if b := avisos(); contiene(b, sinTope) || contiene(b, sinAfuera) {
		t.Fatalf("sin CUIT no hay nada que avisar: %s", b)
	}

	debe(http.StatusCreated, "POST", "/api/cuits", map[string]any{"cuit": cuit, "razon_social": "Almacén", "pin": pinBueno})
	b := avisos()
	if !contiene(b, sinTope) || !contiene(b, `A Almacén le falta el tope anual.`) {
		t.Errorf("falta el aviso del tope: %s", b)
	}
	if !contiene(b, sinAfuera) || !contiene(b, `Falta cargar lo que Almacén facturó afuera en los últimos 12 meses.`) || !contiene(b, `"cuit":"`+cuit+`"`) {
		t.Errorf("falta el aviso de lo facturado afuera: %s", b)
	}

	// Con el tope de su categoría cargado se apaga el primero.
	debe(http.StatusOK, "PUT", "/api/fiscal/cuits/"+cuit, map[string]any{"domicilio": "Calle Falsa 123", "inicio_actividades": "2020-01-01",
		"iibb": "901-000001-0", "punto_venta": 1, "categoria": "C", "pin": pinBueno})
	debe(http.StatusCreated, "POST", "/api/fiscal/topes", map[string]any{"categoria": "C", "tope_anual_centavos": 1_000_000_000, "vigencia_desde": "2020-01-01", "pin": pinBueno})
	if b := avisos(); contiene(b, sinTope) || !contiene(b, sinAfuera) {
		t.Errorf("con el tope cargado queda solo el otro: %s", b)
	}

	// Cargar un mes apaga el segundo; borrarlo lo vuelve a prender.
	mes := "/api/fiscal/cuits/" + cuit + "/facturado-externo/" + time.Now().AddDate(0, -2, 0).Format("2006-01")
	debe(http.StatusOK, "PUT", mes, map[string]any{"monto_centavos": 100, "pin": pinBueno})
	if b := avisos(); contiene(b, sinAfuera) {
		t.Errorf("con un mes cargado no avisa: %s", b)
	}
	debe(http.StatusOK, "POST", mes+"/borrar", map[string]any{"pin": pinBueno})
	if b := avisos(); !contiene(b, sinAfuera) {
		t.Errorf("sin ningún mes vuelve a avisar: %s", b)
	}

	// «No facturé nada afuera» lo apaga y queda guardado.
	debe(http.StatusOK, "POST", "/api/fiscal/cuits/"+cuit+"/facturado-externo/nada", map[string]any{"pin": pinBueno})
	if b := avisos(); contiene(b, sinAfuera) {
		t.Errorf("marcado que no facturó afuera no avisa: %s", b)
	}
}
