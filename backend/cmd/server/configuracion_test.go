// T-PC1-24, proceso: la configuración se guarda en POS_DIR_CONFIG, avisa por
// /ws {"tipo":"configuracion_cambiada","datos":{"seccion":…}}, aplica al
// instante impresion_*, comercio e impresora, y el resto al reiniciar.
// RF-27, RF-47, RF-59, RN-15, RN-21, RNF-10, CP-46, HU-04. Rutas: ver
// internal/shared/configuracion/http_test.go. Impresora y EAN falsos.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/shared/atajos"
	"pos/backend/internal/shared/registro"
)

type cajaConfig struct {
	clienteAPI
	e      ejecucion
	origin map[string]string
}

func arrancarConfig(t *testing.T, env map[string]string, tok registro.Secreto) cajaConfig {
	t.Helper()
	e := arrancar(t, env)
	return cajaConfig{
		clienteAPI: clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}, cookie: tok},
		e:          e,
		origin:     map[string]string{"Origin": "http://" + e.addr},
	}
}

type seccionProceso struct {
	Huella            string         `json:"huella"`
	PendienteReinicio bool           `json:"pendiente_reinicio"`
	Valores           map[string]any `json:"valores"`
}

func (c cajaConfig) seccion(nombre string) seccionProceso {
	c.t.Helper()
	s, b := c.pedir("GET", "/api/configuracion", nil, nil)
	if s != http.StatusOK {
		c.t.Fatalf("GET /api/configuracion = %d %s", s, b)
	}
	var m map[string]seccionProceso
	if err := json.Unmarshal(b, &m); err != nil {
		c.t.Fatal(err)
	}
	return m[nombre]
}

// guardar hace el PUT de lo vigente con los cambios.
func (c cajaConfig) guardar(nombre string, cambios map[string]any) (int, []byte) {
	c.t.Helper()
	sec := c.seccion(nombre)
	for k, v := range cambios {
		sec.Valores[k] = v
	}
	return c.pedir("PUT", "/api/configuracion/"+nombre,
		map[string]any{"huella": sec.Huella, "pin": pinBueno, "valores": sec.Valores}, c.origin)
}

func (c cajaConfig) debeGuardar(nombre string, cambios map[string]any) {
	c.t.Helper()
	if s, b := c.guardar(nombre, cambios); s != http.StatusOK {
		c.t.Fatalf("PUT %s = %d %s", nombre, s, b)
	}
}

func (c cajaConfig) quiereFeatures(quiero string) {
	c.t.Helper()
	if s, b := c.pedir("GET", "/api/caja/features", nil, nil); s != http.StatusOK || !mismoJSONProceso(b, quiero) {
		c.t.Errorf("GET /api/caja/features = %d %s; quiero %s", s, b, quiero)
	}
}

func envConfig(t *testing.T) (map[string]string, string, registro.Secreto) {
	t.Helper()
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	return env, dir, sembrarSesion(t, dir)
}

// RNF-10: lo guardado sigue al reiniciar; lo "al reiniciar" queda pendiente
// hasta entonces.
func TestRun_ConfiguracionPersisteYPendienteReinicio(t *testing.T) {
	env, _, tok := envConfig(t)
	c := arrancarConfig(t, env, tok)
	c.debeGuardar("flags", map[string]any{"fiado_enabled": false})
	c.debeGuardar("comercio", map[string]any{"nombre_fantasia": "El Molino"})
	c.debeGuardar("impresora", map[string]any{"columnas": 42})
	if !c.seccion("flags").PendienteReinicio {
		t.Error("flags: quiero pendiente_reinicio")
	}
	if c.seccion("comercio").PendienteReinicio || c.seccion("impresora").PendienteReinicio {
		t.Error("comercio e impresora se aplican al instante")
	}
	c.quiereFeatures(`{"fiado_enabled":true,"impresion_modo":"preguntar","impresion_default":"no_imprimir","mp_integracion_enabled":false,"terminales":["manual"]}`)
	apagar(t, c.e)

	c = arrancarConfig(t, env, tok)
	defer apagar(t, c.e)
	if f := c.seccion("flags"); f.PendienteReinicio || f.Valores["fiado_enabled"] != false {
		t.Errorf("flags tras reiniciar = %+v", f)
	}
	if got := c.seccion("comercio").Valores["nombre_fantasia"]; got != "El Molino" {
		t.Errorf("nombre_fantasia = %v", got)
	}
	if got := c.seccion("impresora").Valores["columnas"]; got != float64(42) {
		t.Errorf("columnas = %v", got)
	}
	c.quiereFeatures(`{"fiado_enabled":false,"impresion_modo":"preguntar","impresion_default":"no_imprimir","mp_integracion_enabled":false,"terminales":["manual"]}`)
}

// RF-47 HU-04 RF-39: impresion_modo y el encabezado rigen en el cobro
// siguiente, sin reiniciar.
func TestRun_ImpresionYComercioAlInstante_RF47(t *testing.T) {
	env, dir, tok := envConfig(t)
	c := arrancarConfig(t, env, tok)
	defer apagar(t, c.e)
	if s, b := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), c.origin); s != http.StatusCreated {
		t.Fatalf("apertura = %d %s", s, b)
	}
	sembrarNormalPorAPI(t, c.clienteAPI, "Gaseosa", 300_000, "7799002000018", 1, nil)

	c.debeGuardar("flags", map[string]any{"impresion_modo": "siempre"})
	c.debeGuardar("comercio", map[string]any{"nombre_fantasia": "ZZ NOMBRE NUEVO"})
	c.quiereFeatures(`{"fiado_enabled":true,"impresion_modo":"siempre","impresion_default":"no_imprimir","mp_integracion_enabled":false,"terminales":["manual"]}`)

	if s, b := c.pedir("POST", "/api/caja/ticket/escanear",
		map[string]any{"codigo": "7799002000018", "origen": "lector", "multiplicador": 1}, c.origin); s != http.StatusOK {
		t.Fatalf("escanear = %d %s", s, b)
	}
	s, b := c.pedir("POST", "/api/caja/ticket/cobrar", map[string]any{
		"pagos":    []map[string]any{{"medio": "EFECTIVO", "monto_centavos": 300_000, "efectivo_recibido_centavos": 300_000}},
		"imprimir": false,
	}, c.origin)
	var res struct {
		Imprimir bool `json:"imprimir"`
	}
	if err := json.Unmarshal(b, &res); s != http.StatusOK || err != nil || !res.Imprimir {
		t.Fatalf("cobrar = %d %s; quiero imprimir=true", s, b)
	}
	// El worker del outbox imprime solo: se mira el archivo con un tope.
	tic := time.NewTicker(50 * time.Millisecond)
	defer tic.Stop()
	tope := time.After(10 * time.Second)
	for {
		impreso, _ := os.ReadFile(filepath.Join(dir, "impresora-falsa.bin"))
		if bytes.Contains(impreso, []byte("ZZ NOMBRE NUEVO")) {
			return
		}
		select {
		case <-tic.C:
		case <-tope:
			t.Fatal("el ticket no salió con el encabezado nuevo")
		}
	}
}

// RNF-10: cada guardado con cambios avisa a las pantallas por /ws.
func TestRun_AvisoConfiguracionCambiada(t *testing.T) {
	env, _, tok := envConfig(t)
	c := arrancarConfig(t, env, tok)
	defer apagar(t, c.e)
	ws, _, err := abrirWS(t.Context(), c.addr, tok)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancelar()
	if _, hola, err := ws.Read(ctx); err != nil || !bytes.Contains(hola, []byte(`"tipo":"hola"`)) {
		t.Fatalf("hola = %s, %v", hola, err)
	}
	c.debeGuardar("atajos", nil) // sin cambios: no avisa
	c.debeGuardar("flags", map[string]any{"impresion_modo": "nunca"})
	_, msj, err := ws.Read(ctx)
	if err != nil || !mismoJSONProceso(msj, `{"tipo":"configuracion_cambiada","datos":{"seccion":"flags"}}`) {
		t.Errorf("aviso = %s, %v", msj, err)
	}
}

// RF-27 RN-15 CP-46: una tecla prohibida no se guarda; el cambio rige al
// reiniciar y "Restaurar" vuelve al mapa por defecto.
func TestRun_AtajosGuardarYRestaurar_CP46(t *testing.T) {
	env, _, tok := envConfig(t)
	teclado := func(c cajaConfig) string {
		t.Helper()
		s, b := c.pedir("GET", "/api/caja/teclado", nil, nil)
		var r tecladoProceso
		if err := json.Unmarshal(b, &r); s != http.StatusOK || err != nil {
			t.Fatalf("teclado = %d %s", s, b)
		}
		return r.tecla("retiro")
	}
	porDefecto := atajos.PorDefecto().Tecla("retiro")

	c := arrancarConfig(t, env, tok)
	teclas := c.seccion("atajos").Valores["teclas"].(map[string]any)
	teclas["retiro"] = "F12"
	if s, b := c.guardar("atajos", map[string]any{"teclas": teclas}); s != http.StatusBadRequest ||
		decodificarCodigoErrorProceso(t, b) != "datos_invalidos" || !bytes.Contains(b, []byte("retiro")) {
		t.Errorf("F12 = %d %s; quiero 400 datos_invalidos nombrando la acción", s, b)
	}
	teclas["retiro"] = "Alt+R"
	c.debeGuardar("atajos", map[string]any{"teclas": teclas})
	if !c.seccion("atajos").PendienteReinicio || teclado(c) != porDefecto {
		t.Error("el atajo tiene que regir recién al reiniciar")
	}
	apagar(t, c.e)

	c = arrancarConfig(t, env, tok)
	if got := teclado(c); got != "Alt+R" || c.seccion("atajos").PendienteReinicio {
		t.Errorf("tras reiniciar retiro = %q", got)
	}
	if s, b := c.pedir("POST", "/api/configuracion/atajos/restaurar",
		map[string]any{"huella": c.seccion("atajos").Huella, "pin": pinBueno}, c.origin); s != http.StatusOK {
		t.Fatalf("restaurar = %d %s", s, b)
	}
	apagar(t, c.e)

	c = arrancarConfig(t, env, tok)
	defer apagar(t, c.e)
	if got := teclado(c); got != porDefecto {
		t.Errorf("tras restaurar retiro = %q; quiero %q", got, porDefecto)
	}
}

// RF-59: las rutas de genéricos están montadas en el binario, con sesión.
func TestRun_GenericosMontados_RF59(t *testing.T) {
	env, _, tok := envConfig(t)
	c := arrancarConfig(t, env, tok)
	defer apagar(t, c.e)
	sinSesion := c.clienteAPI
	sinSesion.cookie = ""
	if s, b := sinSesion.pedir("GET", "/api/configuracion/genericos", nil, nil); s != http.StatusUnauthorized {
		t.Errorf("sin sesión = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/configuracion/genericos/06/baja", map[string]any{"pin": pinBueno}, c.origin); s != http.StatusNoContent {
		t.Fatalf("baja 06 = %d %s", s, b)
	}
	s, b := c.pedir("GET", "/api/configuracion/genericos", nil, nil)
	var l []map[string]any
	if err := json.Unmarshal(b, &l); s != http.StatusOK || err != nil || len(l) != 5 {
		t.Errorf("genéricos = %d %s", s, b)
	}
}
