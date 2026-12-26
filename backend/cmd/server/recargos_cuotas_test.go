package main

import (
	"net/http"
	"strings"
	"testing"
)

// RF-53, RN-21: la tabla de recargos se guarda con el PIN del Dueño, rige al instante, queda auditada y la
// caja la lee sin PIN.
func TestConfiguracion_SeccionRecargosCuotas_RF53(t *testing.T) {
	env, dir, tok := envConfig(t)
	c := arrancarBalanza(t, env, dir, tok)

	sec := c.seccion("recargos_cuotas")
	tabla := map[string]any{"cuotas": []any{
		map[string]any{"cuotas": 1, "recargo_pb": 0}, map[string]any{"cuotas": 3, "recargo_pb": 1200},
	}}
	if s, b := c.pedir("PUT", "/api/configuracion/recargos_cuotas", map[string]any{"huella": sec.Huella, "valores": tabla}, c.origin); s != http.StatusBadRequest {
		t.Errorf("sin PIN = %d %s", s, b)
	}
	c.debeGuardar("recargos_cuotas", tabla)
	s, b := c.pedir("GET", "/api/caja/recargos-cuotas", nil, nil)
	if s != http.StatusOK || !strings.Contains(string(b), `{"cuotas":3,"recargo_pb":1200}`) {
		t.Fatalf("recargos = %d %s", s, b)
	}
	apagar(t, c.e)

	n := 0
	for _, a := range auditoriasConfig(t, abrirBase(t, dir)) {
		if a.detalle["seccion"] == "recargos_cuotas" && a.autorizado != 0 {
			n++
		}
	}
	if n != 1 {
		t.Errorf("auditorías = %d; quiero 1", n)
	}

	// Al volver a arrancar rige lo guardado.
	c = arrancarBalanza(t, env, dir, tok)
	if s, b := c.pedir("GET", "/api/caja/recargos-cuotas", nil, nil); s != http.StatusOK || !strings.Contains(string(b), `"configurado":true`) {
		t.Errorf("tras reiniciar = %d %s", s, b)
	}
}

// RF-53: la forma de recargos_cuotas.json.
func TestDecodificarRecargosCuotas_RF53(t *testing.T) {
	ok, err := decodificarRecargosCuotas([]byte(`{"cuotas":[{"cuotas":6,"recargo_pb":2500},{"cuotas":1,"recargo_pb":0}]}`))
	if err != nil || len(ok) != 2 || ok[0].Cuotas != 1 {
		t.Fatalf("tabla = %+v, %v", ok, err)
	}
	for _, malo := range []string{`{}`, `{"cuotas":[{"cuotas":1,"recargo_pb":1.5}]}`, `{"cuotas":[],"otro":1}`, `{"cuotas":[]} {}`} {
		if _, err := decodificarRecargosCuotas([]byte(malo)); err == nil {
			t.Errorf("%s: quiero error", malo)
		}
	}
}
