// RF-80, RN-21, RNF-04, RNF-10 @PC-2 (T-PC2-09, tanda 2): sección
// cobros_recibidos en /api/configuracion (30..60 s, PIN, aplica al instante)
// y ciclo de vida del poller periódico en cmd/server con POS_MP=falso.
package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
)

// RF-80, RN-21, RNF-10: PUT /api/configuracion/cobros_recibidos valida
// intervalo_s en [30, 60] con PIN del Dueño, aplica al instante y persiste.
func TestRun_ConfigCobrosRecibidos_AlInstante_RF80_RN21(t *testing.T) {
	env, _, sesionCaja := envConfig(t)
	c := arrancarConfig(t, env, sesionCaja)

	sec := c.seccion("cobros_recibidos")
	if sec.Valores["intervalo_s"] != float64(30) || sec.PendienteReinicio {
		t.Fatalf("cobros_recibidos inicial = %+v; quiero intervalo_s=30 pendiente_reinicio=false", sec)
	}

	// Bordes inválidos: 29 y 61 -> 400.
	for _, malo := range []int{29, 61} {
		s, b := c.guardar("cobros_recibidos", map[string]any{"intervalo_s": malo})
		if s != http.StatusBadRequest {
			t.Errorf("intervalo_s=%d: status = %d %s; quiero 400", malo, s, b)
		}
	}

	// PIN incorrecto -> 403.
	sec = c.seccion("cobros_recibidos")
	s, b := c.pedir("PUT", "/api/configuracion/cobros_recibidos", map[string]any{
		"huella":  sec.Huella,
		"pin":     "0000",
		"valores": map[string]any{"intervalo_s": 45},
	}, c.origin)
	if s != http.StatusForbidden {
		t.Errorf("PIN incorrecto: status = %d %s; quiero 403", s, b)
	}

	// Guardado válido a 45 s: aplica al instante (pendiente_reinicio=false).
	c.debeGuardar("cobros_recibidos", map[string]any{"intervalo_s": 45})
	sec = c.seccion("cobros_recibidos")
	if sec.PendienteReinicio {
		t.Errorf("cobros_recibidos debe aplicar al instante (pendiente_reinicio=false): %+v", sec)
	}
	if sec.Valores["intervalo_s"] != float64(45) {
		t.Errorf("intervalo_s = %v; quiero 45", sec.Valores["intervalo_s"])
	}
	apagar(t, c.e)

	// Persiste al reiniciar.
	c = arrancarConfig(t, env, sesionCaja)
	defer apagar(t, c.e)
	if got := c.seccion("cobros_recibidos").Valores["intervalo_s"]; got != float64(45) {
		t.Errorf("tras reiniciar intervalo_s = %v; quiero 45", got)
	}
}

// RF-80, RNF-04: al marcar ver_cobros=true en una cuenta MP conectada, el poller
// del binario despierta y registra los cobros recibidos del adaptador falso.
func TestRun_PollerCobrosRecibidos_DespiertaYLista(t *testing.T) {
	const token = "TEST-recibidos-proceso-09"
	env, _, sesionCaja := envConfig(t)
	c := arrancarConfig(t, env, sesionCaja)
	defer apagar(t, c.e)

	if s, b := c.pedir("POST", "/api/cuits", map[string]any{
		"cuit": "20123456786", "razon_social": "Almacén", "pin": pinBueno,
	}, c.origin); s != http.StatusCreated {
		t.Fatalf("POST cuit = %d %s", s, b)
	}
	s, b := c.pedir("POST", "/api/cuentas-cobro", map[string]any{
		"cuit": "20123456786", "tipo": "MANUAL", "nombre": "MP Mostrador", "admite_transferencia": true, "pin": pinBueno,
	}, c.origin)
	var alta struct {
		Cuenta struct {
			ID int64 `json:"id"`
		} `json:"cuenta"`
	}
	if s != http.StatusCreated || json.Unmarshal(b, &alta) != nil {
		t.Fatalf("POST cuenta = %d %s", s, b)
	}
	baseCuenta := "/api/cuentas-cobro/" + strconv.FormatInt(alta.Cuenta.ID, 10)
	if s, b := c.pedir("POST", baseCuenta+"/mp", map[string]any{"token": token, "pin": pinBueno}, c.origin); s != http.StatusOK {
		t.Fatalf("conectar MP = %d %s", s, b)
	}
	if s, b := c.pedir("PUT", baseCuenta+"/cobros", map[string]any{
		"ver_cobros": true, "sonido_cobros": true, "pin": pinBueno,
	}, c.origin); s != http.StatusOK {
		t.Fatalf("activar ver_cobros = %d %s", s, b)
	}

	esperarQue(t, "el poller de cobros recibidos registra los ingresos del adaptador falso", func() bool {
		s, b := c.pedir("GET", "/api/cobros-recibidos", nil, nil)
		var res struct {
			Cobros []struct {
				OperacionID string `json:"operacion_id"`
			} `json:"cobros"`
		}
		return s == http.StatusOK && json.Unmarshal(b, &res) == nil && len(res.Cobros) >= 3
	})
}

// RF-80 RNF-10 (T-NUE-101): guardar solo el intervalo no vuelve el margen de aviso a sus valores por defecto.
func TestConLoAnterior_ConservaElMargen(t *testing.T) {
	got := string(conLoAnterior([]byte(`{"intervalo_s":30,"monto_cercano_pb":0,"monto_cercano_centavos":7}`), []byte(`{"intervalo_s":45}`)))
	if want := `{"intervalo_s":45,"monto_cercano_centavos":7,"monto_cercano_pb":0}`; got != want {
		t.Errorf("conLoAnterior = %s; quiero %s", got, want)
	}
	if got := string(conLoAnterior([]byte(`{}`), []byte(`x`))); got != "x" {
		t.Errorf("JSON raro = %s; quiero el nuevo tal cual", got)
	}
}
