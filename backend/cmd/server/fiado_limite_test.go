// RF-21 RF-71 RN-21: límite de deuda por defecto para los clientes nuevos (Configuración › Fiado).
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
)

const rutaLimiteDefecto = "/api/configuracion/fiado/limite"

func (c cajaOperador) put(ruta string, cuerpo any) (int, []byte) {
	c.t.Helper()
	return c.pedir("PUT", ruta, cuerpo, c.origin)
}

// verificarDueno deja al Dueño verificado en la pantalla (no se le vuelve a pedir el PIN).
func (c cajaOperador) verificarDueno() {
	c.t.Helper()
	_, b := c.pedir("GET", "/api/operador", nil, nil)
	var o struct {
		Operador struct {
			ID int64 `json:"usuario_id"`
		} `json:"operador"`
	}
	_ = json.Unmarshal(b, &o)
	if s, b := c.post("/api/operador", map[string]any{"usuario_id": o.Operador.ID, "pin": pinBueno}); s != http.StatusOK {
		c.t.Fatalf("verificar Dueño = %d %s", s, b)
	}
}

func (c cajaOperador) clienteNuevo(cuerpo map[string]any) (int, int64, []byte) {
	c.t.Helper()
	s, b := c.post("/api/clientes", cuerpo)
	var r struct {
		Cliente struct {
			Limite int64 `json:"limite_centavos"`
		} `json:"cliente"`
	}
	_ = json.Unmarshal(b, &r)
	return s, r.Cliente.Limite, b
}

func TestLimiteFiadoPorDefecto(t *testing.T) {
	c := arrancarOperador(t)
	leer := func() string {
		s, b := c.pedir("GET", rutaLimiteDefecto, nil, nil)
		if s != http.StatusOK {
			t.Fatalf("GET = %d %s", s, b)
		}
		var r struct {
			Limite *int64 `json:"limite_centavos"`
		}
		_ = json.Unmarshal(b, &r)
		if r.Limite == nil {
			return "null"
		}
		n, _ := json.Marshal(*r.Limite)
		return string(n)
	}
	if got := leer(); got != "null" {
		t.Fatalf("sin configurar = %s; quiero null", got)
	}
	_, _, antes := c.clienteNuevo(map[string]any{"nombre": "Antes"})

	if s, b := c.put(rutaLimiteDefecto, map[string]any{"limite_centavos": 15_000_000}); s != 409 || codigoDe(b) != "pin_requerido" {
		t.Fatalf("sin PIN = %d %s", s, b)
	}
	if s, b := c.put(rutaLimiteDefecto, map[string]any{"limite_centavos": 15_000_000, "pin": "0000"}); s != 403 {
		t.Fatalf("PIN malo = %d %s", s, b)
	}
	for _, malo := range []any{0, -1, 10_000_000_001, 1.5} {
		if s, b := c.put(rutaLimiteDefecto, map[string]any{"limite_centavos": malo, "pin": pinBueno}); s != 400 {
			t.Errorf("límite %v = %d %s; quiero 400", malo, s, b)
		}
	}
	if s, b := c.put(rutaLimiteDefecto, map[string]any{"pin": pinBueno}); s != 400 {
		t.Errorf("sin el campo = %d %s; quiero 400 (null es quitarlo, a propósito)", s, b)
	}
	if s, b := c.put(rutaLimiteDefecto, map[string]any{"limite_centavos": 15_000_000, "pin": pinBueno}); s != 204 {
		t.Fatalf("fijar = %d %s", s, b)
	}
	if got := leer(); got != "15000000" {
		t.Fatalf("leer = %s", got)
	}

	// Cliente nuevo sin límite propio: copia el de defecto; con uno explícito (también 0 = sin límite), el suyo.
	if s, l, b := c.clienteNuevo(map[string]any{"nombre": "Copia"}); s != 201 || l != 15_000_000 {
		t.Fatalf("sin límite = %d %d %s", s, l, b)
	}
	if s, l, b := c.clienteNuevo(map[string]any{"nombre": "Nulo", "limite_centavos": nil}); s != 201 || l != 15_000_000 {
		t.Fatalf("null = %d %d %s", s, l, b)
	}
	if s, l, b := c.clienteNuevo(map[string]any{"nombre": "Sin tope", "limite_centavos": 0}); s != 201 || l != 0 {
		t.Fatalf("cero = %d %d %s", s, l, b)
	}
	var ya struct {
		Cliente struct {
			ID int64 `json:"id"`
		} `json:"cliente"`
	}
	_ = json.Unmarshal(antes, &ya)
	if _, b := c.pedir("GET", "/api/clientes/1", nil, nil); ya.Cliente.ID != 1 || !contiene(b, `"limite_centavos":0`) {
		t.Errorf("el cliente que ya existía cambió: %s", b)
	}

	// Cajero: el de defecto no pide PIN; salirse de él (también «sin límite»), sí.
	c.cajeroEnCaja()
	if s, l, b := c.clienteNuevo(map[string]any{"nombre": "Cajero defecto"}); s != 201 || l != 15_000_000 {
		t.Fatalf("cajero sin límite = %d %d %s", s, l, b)
	}
	if s, _, b := c.clienteNuevo(map[string]any{"nombre": "Cajero igual", "limite_centavos": 15_000_000}); s != 201 {
		t.Fatalf("cajero con el de defecto = %d %s", s, b)
	}
	for _, l := range []int64{0, 20_000_000} {
		if s, _, b := c.clienteNuevo(map[string]any{"nombre": "Otro", "limite_centavos": l}); s != 409 || codigoDe(b) != "pin_requerido" {
			t.Errorf("cajero con %d = %d %s; quiero pin_requerido", l, s, b)
		}
	}
	if s, b := c.put(rutaLimiteDefecto, map[string]any{"limite_centavos": nil}); s != 409 || codigoDe(b) != "pin_requerido" {
		t.Fatalf("cajero quita sin PIN = %d %s", s, b)
	}
	if s, b := c.put(rutaLimiteDefecto, map[string]any{"limite_centavos": nil, "pin": pinBueno}); s != 204 {
		t.Fatalf("quitar = %d %s", s, b)
	}
	if got := leer(); got != "null" {
		t.Fatalf("quitado = %s", got)
	}
	if s, l, b := c.clienteNuevo(map[string]any{"nombre": "Sin defecto"}); s != 201 || l != 0 {
		t.Fatalf("sin defecto = %d %d %s", s, l, b)
	}

	base := abrirBase(t, c.dir)
	var n int
	if err := base.Lector().QueryRowContext(t.Context(), `SELECT count(*) FROM log_auditoria
		WHERE accion = 'CONFIGURACION_CAMBIADA' AND entidad = 'limite_fiado_defecto' AND autorizado_por IS NOT NULL`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("auditorías = %d; quiero 2 (fijar y quitar)", n)
	}
}

func contiene(b []byte, texto string) bool { return bytes.Contains(b, []byte(texto)) }
