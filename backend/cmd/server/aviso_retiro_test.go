package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/permisos"
)

const rutaAvisoRetiro = "/api/caja/turno/aviso-retiro"

// RF-20, RN-22, HU-18 @PC-4, CP-96 (T-NUE-130, propuesta 0135): el servidor completo avisa solo al
// Dueño verificado, sin cifras, y el monto elegido no le llega al Cajero por ninguna ruta ni al Dueño sin PIN por la
// auditoría.
func TestServidor_AvisoRetiro(t *testing.T) {
	const clave, monto, montoTexto = "efectivo_aviso_retiro_centavos", 23_456_700, "23456700"
	c := arrancarStock(t) // turno abierto
	defer apagar(t, c.e)
	quiere := func(paso, cuerpo string) {
		t.Helper()
		if s, b := c.get(rutaAvisoRetiro); s != http.StatusOK || strings.TrimSpace(string(b)) != cuerpo {
			t.Errorf("%s: aviso = %d %s; quiero %s", paso, s, b, cuerpo)
		}
	}
	envios := 0
	mover := func(tipo string, centavos int64) {
		t.Helper()
		envios++
		if s, b := c.post("/api/caja/movimientos", map[string]any{"tipo": tipo, "monto_centavos": centavos, "concepto": "Prueba",
			"clave_solicitud": fmt.Sprintf("0135aaaa-0000-4000-8000-%012d", envios)}); s != http.StatusCreated {
			t.Fatalf("%s = %d %s", tipo, s, b)
		}
	}
	mover("INGRESO", monto) // más el fondo fijo: alcanza de sobra

	// Al prender la PC opera el Dueño sin su PIN: ni ve la llave ni la puede cambiar.
	sec := c.seccionFlags()
	if _, hay := sec.Valores[clave]; hay {
		t.Error("al Dueño sin PIN le llegó la llave")
	}
	guardar := func(valor int64) (int, []byte) {
		sec := c.seccionFlags()
		sec.Valores[clave] = valor
		return c.pedir("PUT", "/api/configuracion/flags", map[string]any{"huella": sec.Huella, "pin": pinBueno, "valores": sec.Valores}, c.origin)
	}
	if s, b := guardar(monto); s != http.StatusForbidden || codigoDe(b) != "dueno_sin_verificar" {
		t.Errorf("Dueño sin PIN la cambia = %d %s", s, b)
	}

	c.verificarDueno()
	quiere("viene apagado", `{"avisar":false}`)
	if s, b := guardar(monto); s != http.StatusOK {
		t.Fatalf("el Dueño verificado fija el monto = %d %s", s, b)
	}
	quiere("al llegar al monto", `{"avisar":true}`)
	mover("RETIRO", monto)
	quiere("después del retiro", `{"avisar":false}`)
	mover("INGRESO", monto)
	// El cambio queda en la auditoría (RN-21); el ingreso de la prueba, por el mismo monto, se deja afuera con el filtro.
	hoy := time.Now().In(time.FixedZone("ART", -3*60*60))
	auditoria := func(paso string, conMonto bool) {
		t.Helper()
		periodo := "?accion=CONFIGURACION_CAMBIADA&desde=" + hoy.AddDate(0, 0, -1).Format(time.DateOnly) + "&hasta=" + hoy.AddDate(0, 0, 1).Format(time.DateOnly)
		for _, ruta := range []string{"/api/auditoria", "/api/auditoria.csv"} {
			s, b := c.get(ruta + periodo)
			if s != http.StatusOK || !strings.Contains(string(b), clave) || strings.Contains(string(b), montoTexto) != conMonto {
				t.Errorf("%s: %s = %d %s; con el monto: quiero %v", paso, ruta, s, b, conMonto)
			}
		}
	}
	auditoria("Dueño verificado", true)

	if s, b := c.post("/api/operador/salir", map[string]any{}); s != http.StatusOK {
		t.Fatalf("salir = %d %s", s, b)
	}
	quiere("Dueño sin PIN", `{"avisar":false}`)
	auditoria("Dueño sin PIN", false)

	_, b := c.get("/api/operador")
	var o struct {
		Operador struct {
			ID int64 `json:"usuario_id"`
		} `json:"operador"`
	}
	if err := json.Unmarshal(b, &o); err != nil {
		t.Fatal(err)
	}
	dueno := o.Operador.ID
	c.cajeroEnCaja()
	if s, b := c.get(rutaAvisoRetiro); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
		t.Errorf("Cajero: aviso = %d %s; quiero 403 sin_permiso", s, b)
	}
	if s, b := guardar(monto); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
		t.Errorf("Cajero la cambia = %d %s", s, b)
	}
	vistas := 0
	for patron := range permisos.Permitidas {
		ruta, esGet := strings.CutPrefix(patron, "GET ")
		if !esGet || strings.Contains(ruta, "{") || ruta == "/ws" || ruta == "/assets/" {
			continue
		}
		vistas++
		if s, b := c.get(ruta); strings.Contains(string(b), montoTexto) || (ruta == "/api/configuracion" && (s != http.StatusOK || strings.Contains(string(b), clave))) {
			// El ingreso y el retiro de la prueba no salen en ninguna de estas rutas: un acierto es el monto del aviso.
			t.Errorf("GET %s = %d: le llega el aviso de retiro al Cajero", ruta, s)
		}
	}
	if vistas < 20 {
		t.Errorf("solo se miraron %d rutas", vistas)
	}

	// Un Cajero guarda otra llave con el PIN del Dueño: el monto queda.
	c.global(true)
	if s, b := c.post("/api/operador", map[string]any{"usuario_id": dueno, "pin": pinBueno}); s != http.StatusOK {
		t.Fatalf("vuelve el Dueño = %d %s", s, b)
	}
	if got := c.seccionFlags().Valores[clave]; got != float64(monto) {
		t.Errorf("el monto quedó en %v; quiero %d", got, monto)
	}
	quiere("vuelve el Dueño con su PIN", `{"avisar":true}`)
}
