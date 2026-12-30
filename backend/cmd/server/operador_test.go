// T-PC4-02 tanda 2: operador, usuarios y permisos del Cajero contra el servidor
// real (RF-32, RF-26 PC-4, RN-21, HU-03 @PC-4, CP-20).
package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

type cajaOperador struct {
	clienteAPI
	origin map[string]string
	dir    string
}

func arrancarOperador(t *testing.T) cajaOperador {
	t.Helper()
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	return operadorEn(t, env, dir)
}

// operadorEn arranca el servidor con esa base (ya con el PIN del Dueño) y una pantalla emparejada.
func operadorEn(t *testing.T, env map[string]string, dir string) cajaOperador {
	t.Helper()
	c, _ := operadorConEjecucion(t, env, dir)
	return c
}

// operadorConEjecucion es operadorEn con el manejo del proceso, para las pruebas que esperan que se apague.
func operadorConEjecucion(t *testing.T, env map[string]string, dir string) (cajaOperador, ejecucion) {
	t.Helper()
	e := arrancar(t, env)
	return cajaOperador{
		clienteAPI: clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 10 * time.Second}, cookie: sembrarSesion(t, dir)},
		origin:     map[string]string{"Origin": "http://" + e.addr},
		dir:        dir,
	}, e
}

func (c cajaOperador) post(ruta string, cuerpo any) (int, []byte) {
	c.t.Helper()
	return c.pedir("POST", ruta, cuerpo, c.origin)
}

// cajeroEnCaja crea a «Ana» (PIN 4321) y la deja operando; devuelve su id.
func (c cajaOperador) cajeroEnCaja() int64 {
	c.t.Helper()
	s, b := c.post("/api/usuarios", map[string]string{"nombre": "Ana", "pin_cajero": "4321", "pin": pinBueno})
	if s != http.StatusCreated {
		c.t.Fatalf("alta = %d %s", s, b)
	}
	var r struct {
		Usuario struct {
			ID int64 `json:"id"`
		} `json:"usuario"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		c.t.Fatal(err)
	}
	if s, b := c.post("/api/operador", map[string]any{"usuario_id": r.Usuario.ID, "pin": "4321"}); s != http.StatusOK {
		c.t.Fatalf("cambiar operador = %d %s", s, b)
	}
	return r.Usuario.ID
}

func codigoDe(b []byte) string {
	var e struct {
		Error struct {
			Codigo string `json:"codigo"`
		} `json:"error"`
	}
	_ = json.Unmarshal(b, &e)
	return e.Error.Codigo
}

// HU-03: por defecto opera el Dueño sin verificar; con su PIN queda verificado y «salir» lo baja.
func TestOperador_PorDefectoYVerificarDueno(t *testing.T) {
	c := arrancarOperador(t)
	s, b := c.pedir("GET", "/api/operador", nil, nil)
	if s != http.StatusOK || !strings.Contains(string(b), `"dueno_verificado":false`) || !strings.Contains(string(b), `"rol":"DUENO"`) {
		t.Fatalf("GET /api/operador = %d %s", s, b)
	}
	var o struct {
		Operador struct {
			ID int64 `json:"usuario_id"`
		} `json:"operador"`
	}
	_ = json.Unmarshal(b, &o)
	if s, b := c.post("/api/operador", map[string]any{"usuario_id": o.Operador.ID, "pin": pinBueno}); s != 200 || !strings.Contains(string(b), `"dueno_verificado":true`) {
		t.Fatalf("verificar = %d %s", s, b)
	}
	// Verificado: dar de alta sin PIN.
	if s, b := c.post("/api/usuarios", map[string]string{"nombre": "Beto", "pin_cajero": "1234"}); s != http.StatusCreated {
		t.Fatalf("alta sin PIN con Dueño verificado = %d %s", s, b)
	}
	// RF-26 (ADR 0107): el PIN de Beto no se repite.
	if s, b := c.post("/api/usuarios", map[string]string{"nombre": "Dora", "pin_cajero": "1234"}); s != http.StatusConflict || codigoDe(b) != "pin_repetido" {
		t.Fatalf("PIN repetido = %d %s", s, b)
	}
	if s, b := c.post("/api/operador/salir", nil); s != 200 || !strings.Contains(string(b), `"dueno_verificado":false`) {
		t.Fatalf("salir = %d %s", s, b)
	}
	if s, b := c.post("/api/usuarios", map[string]string{"nombre": "Cata", "pin_cajero": "1234"}); s != http.StatusConflict || codigoDe(b) != "pin_requerido" {
		t.Fatalf("alta sin PIN tras salir = %d %s", s, b)
	}
}

// RF-26 PC-4: el Cajero recibe 403 en las rutas vedadas y no ve costos; el Dueño sí.
func TestOperador_CajeroSinCostosNiRutasVedadas(t *testing.T) {
	c := arrancarOperador(t)
	_, b := c.pedir("GET", "/api/categorias", nil, nil)
	var cats []struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &cats); err != nil || len(cats) == 0 {
		t.Fatalf("categorias = %s", b)
	}
	prod := map[string]any{
		"referencia": nil, "nombre": "Yerba", "marca": nil, "categoria_id": cats[0].ID, "proveedor_id": nil,
		"tipo": "NORMAL", "codigo_generico": nil, "plu": nil, "costo_centavos": 150_000,
		"precio_venta_centavos": 300_000, "precio_kg_centavos": nil, "margen_estimado_pb": nil,
	}
	if s, b := c.post("/api/productos", prod); s != http.StatusCreated {
		t.Fatalf("alta de producto = %d %s", s, b)
	}
	if _, b := c.pedir("GET", "/api/productos", nil, nil); !strings.Contains(string(b), "costo_centavos") {
		t.Fatalf("el Dueño tendría que ver el costo: %s", b)
	}
	c.cajeroEnCaja()

	s, b := c.pedir("GET", "/api/productos", nil, nil)
	if s != http.StatusOK || strings.Contains(string(b), "costo_centavos") || !strings.Contains(string(b), "Yerba") {
		t.Errorf("GET /api/productos como Cajero = %d %s", s, b)
	}
	if s, b := c.post("/api/productos", prod); s != http.StatusForbidden || codigoDe(b) != "sin_permiso_costos" {
		t.Errorf("POST /api/productos con costo = %d %s", s, b)
	}
	for _, ruta := range []string{"/api/cuits", "/api/compras", "/api/fiscal/topes", "/api/proveedores/1", "/api/productos/1/historial"} {
		if s, b := c.pedir("GET", ruta, nil, nil); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
			t.Errorf("GET %s como Cajero = %d %s", ruta, s, b)
		}
	}
	if s, b := c.pedir("GET", "/api/proveedores", nil, nil); s != http.StatusOK {
		t.Errorf("GET /api/proveedores como Cajero = %d %s", s, b)
	}
	if s, b := c.post("/api/catalogo/aumento", map[string]any{}); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
		t.Errorf("aumento como Cajero = %d %s", s, b)
	}
}

// Sup. 13: con un Cajero operando, dar de alta pide el PIN del Dueño; sin él, 409.
func TestOperador_AltaDesdeCajeroPideDuenoYBloqueo(t *testing.T) {
	c := arrancarOperador(t)
	c.cajeroEnCaja()
	cuerpo := map[string]string{"nombre": "Beto", "pin_cajero": "1234"}
	if s, b := c.post("/api/usuarios", cuerpo); s != http.StatusConflict || codigoDe(b) != "pin_requerido" {
		t.Fatalf("sin PIN = %d %s", s, b)
	}
	// 5 PIN malos del Dueño bloquean al Cajero (supuesto 11): 429 con Retry-After.
	cuerpo["pin"] = pinMalo
	for i := 0; i < 5; i++ {
		c.post("/api/usuarios", cuerpo)
	}
	cuerpo["pin"] = pinBueno
	s, b := c.post("/api/usuarios", cuerpo)
	if s != http.StatusTooManyRequests || codigoDe(b) != "pin_bloqueado" {
		t.Fatalf("bloqueado = %d %s", s, b)
	}
}

// Emparejar sigue pidiendo PIN y suma el 429 tras el bloqueo (supuesto 4).
func TestOperador_EmparejarBloqueo429(t *testing.T) {
	env, _ := envMigrada(t)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 10 * time.Second}}
	origin := map[string]string{"Origin": "http://" + e.addr}
	for i := 0; i < 5; i++ {
		if s, _ := c.pedir("POST", "/api/sesion/emparejar", map[string]string{"pin": pinMalo}, origin); s != http.StatusForbidden {
			t.Fatalf("PIN malo = %d", s)
		}
	}
	if s, b := c.pedir("POST", "/api/sesion/emparejar", map[string]string{"pin": pinBueno}, origin); s != http.StatusTooManyRequests || codigoDe(b) != "pin_bloqueado" {
		t.Fatalf("bloqueado = %d %s", s, b)
	}
}

// RF-32, RF-62 (T-NUE-98): las sugerencias de la IA piden Dueño verificado, y las bajas y el último ingreso son solo
// del Dueño.
func TestOperador_SugerenciasYBajasSoloDueno(t *testing.T) {
	c := arrancarOperador(t)
	rutas := []string{"/api/ia/categorizacion/sugerir", "/api/ia/categorizacion/sugerir-filas"}
	for _, r := range rutas {
		if s, b := c.post(r, map[string]any{}); s != http.StatusForbidden || codigoDe(b) != "dueno_sin_verificar" {
			t.Fatalf("%s sin verificar = %d %s", r, s, b)
		}
	}
	c.cajeroEnCaja()
	for _, r := range rutas {
		if s, b := c.post(r, map[string]any{}); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
			t.Fatalf("%s del cajero = %d %s", r, s, b)
		}
	}
	s, b := c.pedir("GET", "/api/usuarios?incluir_bajas=1", nil, nil)
	if s != http.StatusOK || strings.Contains(string(b), `"ultimo_ingreso":"`) {
		t.Fatalf("usuarios del cajero = %d %s", s, b)
	}
}
