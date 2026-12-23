package http_test

import (
	"net/http"
	"strings"
	"testing"
)

// RF-20: el conteo billete por billete tiene que sumar lo declarado, se guarda con el Z y vuelve al consultar.
func TestHTTP_CierreZConConteo(t *testing.T) {
	a := nuevaAPICaja(t)
	a.abrir(3_000_000)
	const detalle = `[{"valor_centavos":1000000,"cantidad":2},{"monedas_centavos":30000}]`
	z := func(contado, det string) respuesta {
		return a.post("/api/caja/turno/cierre-z",
			`{"contado_efectivo_centavos":`+contado+`,"esperado_visto_centavos":3000000,"detalle":`+det+`}`)
	}
	for _, r := range []respuesta{
		z("2000000", detalle),
		z("2030000", `[{"valor_centavos":1000000}]`),
		a.post("/api/caja/turno/cierre-z/previa", `{"contado_efectivo_centavos":1,"detalle":`+detalle+`}`),
	} {
		if r.codigo != http.StatusBadRequest || !strings.Contains(string(r.cuerpo), `"datos_invalidos"`) {
			t.Errorf("conteo malo = %d %s", r.codigo, r.cuerpo)
		}
	}
	if a.contar("SELECT count(*) FROM caja_turno WHERE estado = 'ABIERTO'") != 1 {
		t.Fatal("cerró con un conteo que no suma")
	}
	a.post("/api/caja/turno/cierre-z/previa", `{"contado_efectivo_centavos":2030000,"detalle":`+detalle+`}`).quiere(t, http.StatusOK)
	if r := z("2030000", detalle).quiere(t, http.StatusOK); !strings.Contains(string(r.cuerpo), `"detalle":`+detalle) {
		t.Errorf("cierre-z = %s", r.cuerpo)
	}
	if r := a.get("/api/caja/cierres").quiere(t, http.StatusOK); !strings.Contains(string(r.cuerpo), `"detalle":`+detalle) {
		t.Errorf("cierres = %s", r.cuerpo)
	}
	for _, q := range []string{`UPDATE arqueo_detalle SET detalle_json = '[]'`, `DELETE FROM arqueo_detalle`} {
		if _, err := a.base.Escritor().ExecContext(t.Context(), q); err == nil {
			t.Errorf("la base dejó %s", q)
		}
	}

	// Sin detalle sigue como antes: null.
	a.abrir(3_000_000)
	a.reloj.Avanzar(1_000_000_000)
	if r := a.post("/api/caja/turno/cierre-z", `{"contado_efectivo_centavos":3000000,"esperado_visto_centavos":3000000}`).
		quiere(t, http.StatusOK); !strings.Contains(string(r.cuerpo), `"detalle":null`) {
		t.Errorf("sin detalle = %s", r.cuerpo)
	}
	if n := a.contar("SELECT count(*) FROM arqueo_detalle"); n != 1 {
		t.Errorf("filas de conteo = %d", n)
	}
}
