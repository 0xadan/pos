// Cableado de clientes, cuenta corriente, features y efectivo esperado RN-22
// en el servidor real (plan T-PC1-15): GET /api/caja/features, /api/clientes*,
// /api/caja/turno/efectivo-esperado, POST /api/caja/ticket/cliente bajo
// ProtegerOrigen y sesion.Exigir; flujo HU-07 parcial + CP-29 + RN-22 +
// persistencia tras reinicio y fiado_enabled=false. Pruebas de proceso con run.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func escribirFlagFiado(t *testing.T, dirConfig string, fiado bool) {
	t.Helper()
	ruta := filepath.Join(dirConfig, "features.json")
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["fiado_enabled"]; !ok {
		t.Fatal("config/features.json sin fiado_enabled")
	}
	if fiado {
		m["fiado_enabled"] = json.RawMessage("true")
	} else {
		m["fiado_enabled"] = json.RawMessage("false")
	}
	b, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// RF-21, RF-05, RF-44, RF-71, RN-21, RN-22, CP-29, @PC-1 HU-07, RNF-03,
// RNF-04, RNF-12, RNF-14, RNF-15: flujo completo contra run real (features,
// apertura $20.000, alta Juan Pérez $15.000, W en ticket vacío, F3, Alt+W
// $10.000 con vuelto $10.000, efectivo esperado $30.000, reinicio del servidor).
func TestRun_ClientesCC_HU07_RN22_Y_Reinicio(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)

	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	origin := map[string]string{"Origin": "http://" + e.addr}

	// GET /api/caja/features exige sesión y responde fiado_enabled=true junto a los modos de impresión por defecto (RF-47).
	if s, b := c.pedir("GET", "/api/caja/features", nil, nil); s != http.StatusUnauthorized || !mismoJSONProceso(b, cuerpoSinSesion) {
		t.Fatalf("GET /api/caja/features sin sesión = %d %s; quiero 401 sin_sesion", s, b)
	}
	c.cookie = sembrarSesion(t, dir)
	if s, _ := c.pedir("GET", "/api/caja/features", nil, map[string]string{"Origin": "http://evil.example"}); s != http.StatusForbidden {
		t.Fatalf("GET /api/caja/features Origin ajeno = %d; quiero 403", s)
	}
	if s, b := c.pedir("GET", "/api/caja/features", nil, nil); s != http.StatusOK || !mismoJSONProceso(b, `{"fiado_enabled":true,"impresion_modo":"preguntar","impresion_default":"no_imprimir","mp_integracion_enabled":false,"terminales":["manual"]}`) {
		t.Fatalf("GET /api/caja/features = %d %s; quiero 200 {\"fiado_enabled\":true,\"impresion_modo\":\"preguntar\",\"impresion_default\":\"no_imprimir\",\"mp_integracion_enabled\":false,\"terminales\":[\"manual\"]}", s, b)
	}

	// Sembrar producto y abrir turno con $20.000.
	sembrarNormalPorAPI(t, c, "Coca-Cola 2.25L", 150_000, "7790895000997", 1, nil)
	if s, b := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), origin); s != http.StatusCreated {
		t.Fatalf("apertura = %d %s", s, b)
	}
	if s, b := c.pedir("GET", "/api/caja/turno", nil, nil); s != http.StatusOK || strings.Contains(string(b), "esperado_efectivo_centavos") {
		t.Errorf("GET /api/caja/turno = %d %s; no debe filtrar esperado_efectivo_centavos", s, b)
	}

	// Crear Juan Pérez ($15.000, límite $20.000, teléfono AR) y otro cliente sin teléfono.
	s, b := c.pedir("POST", "/api/clientes", map[string]any{
		"nombre":                 "Juan Pérez",
		"telefono":               "11 5555-1234",
		"doc_nro":                "30111222",
		"limite_centavos":        2_000_000,
		"saldo_inicial_centavos": 1_500_000,
	}, origin)
	if s != http.StatusCreated {
		t.Fatalf("POST /api/clientes Juan = %d %s", s, b)
	}
	var juanResp struct {
		Cliente struct {
			ID            int64 `json:"id"`
			SaldoCentavos int64 `json:"saldo_centavos"`
		} `json:"cliente"`
	}
	if err := json.Unmarshal(b, &juanResp); err != nil || juanResp.Cliente.SaldoCentavos != 1_500_000 {
		t.Fatalf("Juan creado = %s (%v)", b, err)
	}
	juanID := juanResp.Cliente.ID

	if s, b := c.pedir("POST", "/api/clientes", map[string]any{
		"nombre":                 "Carlos SinTel",
		"limite_centavos":        0,
		"saldo_inicial_centavos": 500_000,
	}, origin); s != http.StatusCreated {
		t.Fatalf("POST /api/clientes Carlos = %d %s", s, b)
	}

	// W en ticket vacío -> asigna Juan, luego escanear producto y pausar con F3.
	if s, b := c.pedir("POST", "/api/caja/ticket/cliente", map[string]any{"cliente_id": juanID}, origin); s != http.StatusOK || !strings.Contains(string(b), `"Juan Pérez"`) {
		t.Fatalf("POST /api/caja/ticket/cliente = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
		"codigo": "7790895000997", "origen": "lector", "multiplicador": 1,
	}, origin); s != http.StatusOK {
		t.Fatalf("escanear = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/espera", nil, origin); s != http.StatusOK {
		t.Fatalf("espera = %d %s", s, b)
	}

	// Alt+W de $10.000 con $20.000 recibidos -> vuelto $10.000, saldo $5.000, esperado $30.000.
	s, b = c.pedir("POST", fmt.Sprintf("/api/clientes/%d/pagos", juanID), map[string]any{
		"clave_solicitud": "k-hu07", "monto_centavos": 1_000_000,
		"efectivo_recibido_centavos": 2_000_000,
		"nota":                       "HU-07 parcial",
	}, origin)
	if s != http.StatusCreated {
		t.Fatalf("POST pago CC = %d %s", s, b)
	}
	var pagoResp struct {
		SaldoActualCentavos int64 `json:"saldo_actual_centavos"`
		Pago                struct {
			VueltoCentavos int64 `json:"vuelto_centavos"`
		} `json:"pago"`
	}
	if err := json.Unmarshal(b, &pagoResp); err != nil || pagoResp.SaldoActualCentavos != 500_000 || pagoResp.Pago.VueltoCentavos != 1_000_000 {
		t.Fatalf("respuesta pago CC = %s (%v)", b, err)
	}

	s, b = c.pedir("GET", "/api/caja/turno/efectivo-esperado", nil, nil)
	if s != http.StatusOK {
		t.Fatalf("GET efectivo-esperado = %d %s", s, b)
	}
	var esp struct {
		FondoFijoCentavos        int64 `json:"fondo_fijo_centavos"`
		CobrosCCEfectivoCentavos int64 `json:"cobros_cc_efectivo_centavos"`
		EsperadoEfectivoCentavos int64 `json:"esperado_efectivo_centavos"`
	}
	if err := json.Unmarshal(b, &esp); err != nil || esp.FondoFijoCentavos != 2_000_000 ||
		esp.CobrosCCEfectivoCentavos != 1_000_000 || esp.EsperadoEfectivoCentavos != 3_000_000 {
		t.Fatalf("efectivo esperado = %s (%v); quiero esperado=3000000", b, err)
	}

	// Reinicio real del servidor sobre la misma carpeta temporal.
	apagar(t, e)
	e = arrancar(t, env)
	c.addr = e.addr

	s, b = c.pedir("GET", "/api/caja/turno/efectivo-esperado", nil, nil)
	if s != http.StatusOK || !strings.Contains(string(b), `"esperado_efectivo_centavos":3000000`) {
		t.Errorf("efectivo-esperado tras reinicio = %d %s", s, b)
	}
	s, b = c.pedir("GET", fmt.Sprintf("/api/clientes/%d/movimientos", juanID), nil, nil)
	if s != http.StatusOK || !strings.Contains(string(b), `"saldo_centavos":500000`) ||
		!strings.Contains(string(b), `"SALDO_INICIAL"`) || !strings.Contains(string(b), `"PAGO"`) {
		t.Errorf("movimientos tras reinicio = %d %s", s, b)
	}
	s, b = c.pedir("GET", "/api/caja/espera", nil, nil)
	if s != http.StatusOK || !strings.Contains(string(b), `"Juan Pérez"`) || !strings.Contains(string(b), `"saldo_centavos":500000`) {
		t.Errorf("espera tras reinicio debe hidratar saldo $5.000 = %d %s", s, b)
	}
	apagar(t, e)

	// Sin auditorías inesperadas (RN-21: solo PIN_DUENO_CONFIGURADO + TURNO_ABIERTO).
	base := abrirBase(t, dir)
	var nAud int
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT count(*) FROM log_auditoria WHERE accion NOT IN ('PIN_DUENO_CONFIGURADO', 'TURNO_ABIERTO')").Scan(&nAud); err != nil {
		t.Fatal(err)
	}
	if nAud != 0 {
		t.Errorf("log_auditoria tiene %d filas inesperadas", nAud)
	}
}

// 10.5, RNF-10, RF-21: con fiado_enabled = false en features.json,
// GET /api/caja/features responde false y las operaciones de fiado/CC dan 409 no_disponible.
func TestRun_FiadoDeshabilitadoPorConfig(t *testing.T) {
	env, dir := envBase(t)
	escribirFlagFiado(t, env["POS_DIR_CONFIG"], false)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	defer apagar(t, e)

	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	c.cookie = sembrarSesion(t, dir)
	origin := map[string]string{"Origin": "http://" + e.addr}

	if s, b := c.pedir("GET", "/api/caja/features", nil, nil); s != http.StatusOK || !mismoJSONProceso(b, `{"fiado_enabled":false,"impresion_modo":"preguntar","impresion_default":"no_imprimir","mp_integracion_enabled":false,"terminales":["manual"]}`) {
		t.Fatalf("GET /api/caja/features = %d %s; quiero 200 {\"fiado_enabled\":false,\"impresion_modo\":\"preguntar\",\"impresion_default\":\"no_imprimir\",\"mp_integracion_enabled\":false,\"terminales\":[\"manual\"]}", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), origin); s != http.StatusCreated {
		t.Fatalf("apertura = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/clientes", map[string]any{"nombre": "Juan"}, origin); s != http.StatusConflict || !strings.Contains(string(b), `"no_disponible"`) {
		t.Errorf("POST /api/clientes con fiado_enabled=false = %d %s; quiero 409 no_disponible", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/cliente", map[string]any{"cliente_id": 1}, origin); s != http.StatusConflict || !strings.Contains(string(b), `"no_disponible"`) {
		t.Errorf("POST /api/caja/ticket/cliente con fiado_enabled=false = %d %s; quiero 409 no_disponible", s, b)
	}
}

// escribirPlazoFiado fija (o quita, con 0) fiado_plazo_dias en el features.json de la carpeta de configuración.
func escribirPlazoFiado(t *testing.T, dirConfig string, dias int) {
	t.Helper()
	ruta := filepath.Join(dirConfig, "features.json")
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if dias == 0 {
		delete(m, "fiado_plazo_dias")
	} else {
		m["fiado_plazo_dias"] = json.RawMessage(fmt.Sprint(dias))
	}
	if b, err = json.Marshal(m); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// RF-86, 10.5 (T-PC4-07): el servidor real conecta ConPlazoFiado con los flags vigentes. Con 45 en features.json el
// cliente (ficha y lista de deudores) trae plazo_efectivo_dias 45; con la clave ausente, 30 (por defecto).
func TestServer_DeudoresPlazoDeFeatures(t *testing.T) {
	for _, c := range []struct {
		nombre string
		dias   int
		want   int
	}{{"45 en features.json", 45, 45}, {"clave ausente: 30 por defecto", 0, 30}} {
		t.Run(c.nombre, func(t *testing.T) {
			env, dir := envBase(t)
			escribirPlazoFiado(t, env["POS_DIR_CONFIG"], c.dias)
			fijarPINPrevio(t, env)
			e := arrancar(t, env)
			defer apagar(t, e)
			cli := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
			cli.cookie = sembrarSesion(t, dir)
			origin := map[string]string{"Origin": "http://" + e.addr}

			s, b := cli.pedir("POST", "/api/clientes", map[string]any{"nombre": "Juan Pérez", "limite_centavos": 2_000_000, "saldo_inicial_centavos": 1_500_000}, origin)
			if s != http.StatusCreated {
				t.Fatalf("POST /api/clientes = %d %s", s, b)
			}
			var alta struct {
				Cliente struct {
					ID                int64 `json:"id"`
					PlazoEfectivoDias int   `json:"plazo_efectivo_dias"`
				} `json:"cliente"`
			}
			if err := json.Unmarshal(b, &alta); err != nil || alta.Cliente.PlazoEfectivoDias != c.want {
				t.Fatalf("alta = %s (%v); quiero plazo_efectivo_dias %d", b, err, c.want)
			}
			s, b = cli.pedir("GET", "/api/clientes/deudores?orden=antiguedad", nil, nil)
			if s != http.StatusOK {
				t.Fatalf("GET deudores = %d %s", s, b)
			}
			var deud struct {
				Deudores []struct {
					Cliente struct {
						ID                int64 `json:"id"`
						PlazoEfectivoDias int   `json:"plazo_efectivo_dias"`
						Antiguedad        struct {
							Tramo0a30 int64 `json:"tramo_0_30_centavos"`
							Vencido   int64 `json:"vencido_centavos"`
						} `json:"antiguedad"`
					} `json:"cliente"`
				} `json:"deudores"`
			}
			if err := json.Unmarshal(b, &deud); err != nil || len(deud.Deudores) != 1 || deud.Deudores[0].Cliente.ID != alta.Cliente.ID ||
				deud.Deudores[0].Cliente.PlazoEfectivoDias != c.want || deud.Deudores[0].Cliente.Antiguedad.Tramo0a30 != 1_500_000 ||
				deud.Deudores[0].Cliente.Antiguedad.Vencido != 0 {
				t.Errorf("deudores = %s (%v); quiero Juan con plazo %d, 15.000 en 0-30 y sin vencido", b, err, c.want)
			}
		})
	}
}
