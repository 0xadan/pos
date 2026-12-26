// RF-71 RN-21: la guía de primer uso y el primer PIN del Dueño desde la pantalla.
package main

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPrimerUso(t *testing.T) {
	c := arrancarOperador(t)
	estado := func() string {
		t.Helper()
		s, b := c.pedir("GET", "/api/primer-uso", nil, nil)
		if s != http.StatusOK {
			t.Fatalf("GET = %d %s", s, b)
		}
		return string(b)
	}
	if got := estado(); got != `{"terminado":false,"starpos":null,"saltados":[]}`+"\n" {
		t.Fatalf("base nueva = %q", got)
	}
	if s, b := c.post("/api/primer-uso/terminado", map[string]any{}); s != http.StatusNoContent {
		t.Fatalf("terminar = %d %s", s, b)
	}
	if s, b := c.post("/api/primer-uso/terminado", nil); s != http.StatusNoContent {
		t.Fatalf("terminar de nuevo = %d %s", s, b)
	}
	if got := estado(); got != `{"terminado":true,"starpos":null,"saltados":[]}`+"\n" {
		t.Fatalf("terminado = %q", got)
	}
}

// M172: el instalador copia config/comercio.json, que ya trae los datos del local: la guía se muestra igual.
func TestPrimerUso_ConDatosDelLocal(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	datos, err := os.ReadFile(filepath.Join("..", "..", "..", "config", "comercio.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(env["POS_DIR_CONFIG"], "comercio.json"), datos, 0o600); err != nil {
		t.Fatal(err)
	}
	c := operadorEn(t, env, dir)
	if _, b := c.pedir("GET", "/api/primer-uso", nil, nil); !contiene(b, `"terminado":false`) {
		t.Fatalf("recién instalado, con datos del local = %s", b)
	}
	if s, b := c.post("/api/primer-uso/terminado", nil); s != http.StatusNoContent {
		t.Fatalf("terminar = %d %s", s, b)
	}
	if _, b := c.pedir("GET", "/api/primer-uso", nil, nil); !contiene(b, `"terminado":true`) {
		t.Fatalf("terminada = %s", b)
	}
}

func TestPrimerUso_ConVentas(t *testing.T) {
	c := arrancarOperador(t)
	if s, b := c.post("/api/caja/turno/apertura", map[string]any{"fondo_fijo_centavos": 0}); s != 201 {
		t.Fatalf("apertura = %d %s", s, b)
	}
	sembrarNormalPorAPI(t, c.clienteAPI, "Yerba", 100_000, "7799001000011", 1, nil)
	c.post("/api/caja/ticket/escanear", map[string]any{"codigo": "7799001000011", "origen": "lector", "multiplicador": 1})
	if s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "EFECTIVO", "monto_centavos": 100_000, "efectivo_recibido_centavos": 100_000}}}); s != 200 {
		t.Fatalf("cobrar = %d %s", s, b)
	}
	if _, b := c.pedir("GET", "/api/primer-uso", nil, nil); !contiene(b, `"terminado":true`) {
		t.Fatalf("con una venta = %s", b)
	}
}

// El primer PIN se crea sin sesión (no se puede emparejar sin PIN) y una sola vez.
func TestCrearPINDuenoDesdeLaPantalla(t *testing.T) {
	env, dir := envBase(t)
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 10 * time.Second}}
	origin := map[string]string{"Origin": "http://" + e.addr}
	crear := func(pin string, cabeceras map[string]string) (int, []byte) {
		t.Helper()
		return c.pedir("POST", "/api/dueno/pin", map[string]any{"pin": pin}, cabeceras)
	}
	if s, b := c.pedir("POST", "/api/sesion/emparejar", map[string]any{"pin": pinBueno}, origin); s != 409 || codigoDe(b) != "falta_dueno" {
		t.Fatalf("emparejar sin PIN = %d %s", s, b)
	}
	if s, b := crear(pinBueno, map[string]string{"Origin": "http://otro.example"}); s != http.StatusForbidden {
		t.Fatalf("de otro origen = %d %s", s, b)
	}
	if s, b := crear("12", origin); s != http.StatusBadRequest || codigoDe(b) != "pin_formato" {
		t.Fatalf("PIN corto = %d %s", s, b)
	}
	if s, b := crear(pinBueno, origin); s != http.StatusNoContent {
		t.Fatalf("crear = %d %s", s, b)
	}
	for _, pin := range []string{pinBueno, "9999", "12", ""} {
		if s, b := crear(pin, origin); s != http.StatusConflict || codigoDe(b) != "pin_ya_configurado" {
			t.Fatalf("crear otra vez (%q) = %d %s", pin, s, b)
		}
	}
	if s, b := c.pedir("POST", "/api/sesion/emparejar", map[string]any{"pin": pinBueno}, origin); s != http.StatusOK {
		t.Fatalf("emparejar con el PIN nuevo = %d %s", s, b)
	}
	if n := filasAuditoria(t, abrirBase(t, dir), "PIN_DUENO_CONFIGURADO"); n != 1 {
		t.Errorf("auditorías = %d; quiero 1", n)
	}
}

// T-NUE-67: un paso saltado se avisa en «Hoy» (/api/salud/avisos) mientras siga sin hacer.
func TestPrimerUso_PasoSaltadoSeAvisa(t *testing.T) {
	c := arrancarOperador(t)
	if s, b := c.post("/api/primer-uso/terminado", map[string]any{"saltados": []string{"productos"}}); s != http.StatusNoContent {
		t.Fatalf("terminar = %d %s", s, b)
	}
	_, b := c.pedir("GET", "/api/salud/avisos", nil, nil)
	if !contiene(b, `"PRIMER_USO_PENDIENTE"`) || !contiene(b, `"paso":"productos"`) {
		t.Fatalf("avisos = %s", b)
	}
	sembrarNormalPorAPI(t, c.clienteAPI, "Yerba", 100_000, "7799001000011", 1, nil)
	if _, b = c.pedir("GET", "/api/salud/avisos", nil, nil); contiene(b, `"PRIMER_USO_PENDIENTE"`) {
		t.Fatalf("con un producto cargado sigue el aviso: %s", b)
	}
}

// RF-49 (M175): el aviso del primer uso cuenta también lo que entró con aviso (precio libre en StarPOS, precio en $0).
func TestPrimerUso_StarPOSParaRevisar(t *testing.T) {
	c := arrancarOperador(t)
	csv := []byte("referencia;nombre;precio;tipo\n75;Alimento Gato;250.0;PRECIO-LIBRE\n5001;Yerba;0.0;NORMAL\n5001;Repetida;10.0;NORMAL\n5002;Fideo;500.0;NORMAL\n")
	s, b := c.pedirMultipart("/api/catalogo/importar/starpos", "ini.csv", csv, "", nil)
	if s != http.StatusOK || !contiene(b, `"producto_id":`) {
		t.Fatalf("importar = %d %s", s, b)
	}
	if _, b := c.pedir("GET", "/api/primer-uso", nil, nil); !contiene(b, `"starpos":{"importados":3,"para_revisar":3}`) {
		t.Fatalf("primer uso = %s", b)
	}
}
