// Cobro en efectivo y fiado end-to-end en el binario (plan T-PC1-16):
// cableado real en cmd/server, redondeo_precio_multiplo_centavos sin redondear
// cobros (CP-43), efectivo/fiado/mixto/sobre límite con PIN (CP-04, CP-29,
// CP-31, CP-34), cancelación F11 (HU-17), outbox VentaConfirmada persistido al
// reiniciar y validación de modos de impresión RF-47 desde features.json.
// RF-06, RF-26, RF-32, RF-40, RF-47, RF-67, RF-71, RN-14, RN-17, RN-18, RN-21,
// RN-22, CP-04, CP-29, CP-31, CP-34, CP-43, HU-04, HU-07, HU-17, HU-18 @PC-1,
// Sección 5, 7.2, 7.4, 10.5, RNF-04, RNF-08, RNF-12.
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"pos/backend/internal/shared/registro"
	"strings"
	"testing"
	"time"
)

func escribirFeaturesCobro(t *testing.T, dirConfig string, cambios map[string]any) {
	t.Helper()
	destino := filepath.Join(dirConfig, "features.json")
	raw, err := os.ReadFile(destino)
	if os.IsNotExist(err) {
		raw, err = os.ReadFile(filepath.Join("..", "..", "..", "config", "features.json"))
	}
	if err != nil {
		t.Fatalf("leer features.json: %v", err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("parsear features.json: %v", err)
	}
	for k, v := range cambios {
		cfg[k] = v
	}
	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dirConfig, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destino, out, 0o600); err != nil {
		t.Fatal(err)
	}
}

func decodificarCodigoErrorProceso(t *testing.T, b []byte) string {
	t.Helper()
	var env struct {
		Error struct {
			Codigo string `json:"codigo"`
		} `json:"error"`
	}
	if err := json.Unmarshal(b, &env); err != nil {
		t.Fatalf("error JSON %s: %v", b, err)
	}
	return env.Error.Codigo
}

// RF-06, RF-26, RF-40, RF-67, RF-71, RN-21, RN-22, CP-04, CP-29, CP-31, CP-34,
// CP-43, HU-04, HU-07, HU-17, HU-18 @PC-1, RNF-04, RNF-08: flujo completo del
// servidor con cobro en efectivo, mixto, fiado sobre límite con PIN, F11 y
// persistencia del outbox VentaConfirmada tras reinicio del proceso.
func TestRun_CobroEfectivoFiadoMixto_Y_OutboxReinicio(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	// Configura múltiplo de redondeo de precios ($50 = 5.000 centavos) para probar CP-43:
	// los cobros NO se redondean al múltiplo.
	escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{
		"redondeo_precio_multiplo_centavos": 5000,
	})

	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}

	// Sin sesión ni Origin/Host propios, ambos endpoints rechazan.
	for _, ruta := range []string{"/api/caja/ticket/cobrar", "/api/caja/ticket/cancelar"} {
		if s, b := c.pedir("POST", ruta, map[string]any{}, nil); s != http.StatusUnauthorized || !mismoJSONProceso(b, cuerpoSinSesion) {
			t.Fatalf("%s sin sesión = %d %s; quiero 401 sin_sesion", ruta, s, b)
		}
	}

	c.cookie = sembrarSesion(t, dir)
	origin := map[string]string{"Origin": "http://" + e.addr}

	if s, _ := c.pedir("POST", "/api/caja/ticket/cobrar", map[string]any{}, map[string]string{"Host": "localhost", "Origin": "http://" + e.addr}); s != http.StatusForbidden {
		t.Fatalf("/cobrar Host ajeno = %d; quiero 403", s)
	}

	if s, b := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), origin); s != http.StatusCreated {
		t.Fatalf("apertura turno = %d %s", s, b)
	}

	// Sembrar productos: $1.130 (CP-43), $4.950 (CP-04) y $6.000 (CP-34).
	sembrarNormalPorAPI(t, c, "Aceite CP43", 113_000, "7799001000011", 1, nil)
	sembrarNormalPorAPI(t, c, "Jamón CP04", 495_000, "7799001000028", 1, nil)
	sembrarNormalPorAPI(t, c, "Queso CP34", 600_000, "7799001000035", 1, nil)

	// Crear cliente María con límite $20.000 y saldo inicial $15.000 (disponible $5.000).
	sCli, bCli := c.pedir("POST", "/api/clientes", map[string]any{
		"nombre":                 "María",
		"limite_centavos":        2_000_000,
		"saldo_inicial_centavos": 1_500_000,
	}, origin)
	if sCli != http.StatusCreated {
		t.Fatalf("crear cliente = %d %s", sCli, bCli)
	}
	var cliCreado struct {
		Cliente struct {
			ID int64 `json:"id"`
		} `json:"cliente"`
	}
	if err := json.Unmarshal(bCli, &cliCreado); err != nil {
		t.Fatal(err)
	}

	// 1) CP-43: efectivo $1.130 exacto sin redondeo (total_final_centavos = 113000, vuelto = 0).
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
		"codigo": "7799001000011", "origen": "lector", "multiplicador": 1,
	}, origin); s != http.StatusOK {
		t.Fatalf("escanear CP43 = %d %s", s, b)
	}
	sCob1, bCob1 := c.pedir("POST", "/api/caja/ticket/cobrar", map[string]any{
		"pagos": []map[string]any{
			{"medio": "EFECTIVO", "monto_centavos": 113_000, "efectivo_recibido_centavos": 113_000},
		},
	}, origin)
	if sCob1 != http.StatusOK {
		t.Fatalf("cobrar CP43 = %d %s", sCob1, bCob1)
	}
	var res1 struct {
		Venta struct {
			TotalFinalCentavos int64  `json:"total_final_centavos"`
			Estado             string `json:"estado"`
		} `json:"venta"`
		VueltoCentavos int64 `json:"vuelto_centavos"`
	}
	if err := json.Unmarshal(bCob1, &res1); err != nil {
		t.Fatal(err)
	}
	if res1.Venta.TotalFinalCentavos != 113_000 || res1.VueltoCentavos != 0 || res1.Venta.Estado != "Confirmada" {
		t.Fatalf("CP-43 = %+v; esperaba 113000 sin redondeo", res1)
	}

	// 2) Mixto efectivo + fiado dentro del límite (CP-04/CP-29/RF-71):
	//    total $4.950 = $2.000 efectivo (recibido $5.000 -> vuelto $3.000) + $2.950 fiado (nuevo saldo $17.950 <= $20.000).
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
		"codigo": "7799001000028", "origen": "lector", "multiplicador": 1,
	}, origin); s != http.StatusOK {
		t.Fatalf("escanear CP04 = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/cliente", map[string]any{"cliente_id": cliCreado.Cliente.ID}, origin); s != http.StatusOK {
		t.Fatalf("asignar cliente = %d %s", s, b)
	}
	sCob2, bCob2 := c.pedir("POST", "/api/caja/ticket/cobrar", map[string]any{
		"pagos": []map[string]any{
			{"medio": "EFECTIVO", "monto_centavos": 200_000, "efectivo_recibido_centavos": 500_000},
			{"medio": "FIADO", "monto_centavos": 295_000},
		},
	}, origin)
	if sCob2 != http.StatusOK {
		t.Fatalf("cobrar mixto = %d %s", sCob2, bCob2)
	}
	var res2 struct {
		Pagos []struct {
			AutorizadoPor *int64 `json:"autorizado_por"`
		} `json:"pagos"`
		VueltoCentavos int64 `json:"vuelto_centavos"`
	}
	if err := json.Unmarshal(bCob2, &res2); err != nil {
		t.Fatal(err)
	}
	if len(res2.Pagos) != 2 || res2.VueltoCentavos != 300_000 ||
		res2.Pagos[0].AutorizadoPor != nil || res2.Pagos[1].AutorizadoPor != nil {
		t.Fatalf("mixto = %+v", res2)
	}

	// 3) CP-34: fiado $6.000 sobre disponible $2.050 -> exige PIN, rechaza PIN malo, confirma con PIN bueno.
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
		"codigo": "7799001000035", "origen": "lector", "multiplicador": 1,
	}, origin); s != http.StatusOK {
		t.Fatalf("escanear CP34 = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/cliente", map[string]any{"cliente_id": cliCreado.Cliente.ID}, origin); s != http.StatusOK {
		t.Fatalf("asignar cliente CP34 = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/cobrar", map[string]any{
		"pagos": []map[string]any{{"medio": "FIADO", "monto_centavos": 600_000}},
	}, origin); s != http.StatusConflict || decodificarCodigoErrorProceso(t, b) != "pin_requerido" {
		t.Fatalf("CP34 sin PIN = %d %s; quiero 409 pin_requerido", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/cobrar", map[string]any{
		"pagos": []map[string]any{{"medio": "FIADO", "monto_centavos": 600_000}},
		"pin":   pinMalo,
	}, origin); s != http.StatusForbidden || decodificarCodigoErrorProceso(t, b) != "pin_incorrecto" {
		t.Fatalf("CP34 PIN malo = %d %s; quiero 403 pin_incorrecto", s, b)
	}
	sCob3, bCob3 := c.pedir("POST", "/api/caja/ticket/cobrar", map[string]any{
		"pagos": []map[string]any{{"medio": "FIADO", "monto_centavos": 600_000}},
		"pin":   pinBueno,
	}, origin)
	if sCob3 != http.StatusOK {
		t.Fatalf("CP34 PIN bueno = %d %s", sCob3, bCob3)
	}

	// 4) HU-17: cancelar F11 con motivo.
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
		"codigo": "7799001000028", "origen": "lector", "multiplicador": 1,
	}, origin); s != http.StatusOK {
		t.Fatalf("escanear F11 = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/cancelar", map[string]any{
		"motivo": "Cliente desistió",
	}, origin); s != http.StatusOK {
		t.Fatalf("cancelar F11 = %d %s", s, b)
	}

	apagar(t, e)

	// Reinicio del proceso (RNF-08): las ventas confirmadas, el cliente y los 3 eventos
	// VentaConfirmada del outbox persisten intactos tras reiniciar el servidor.
	e2 := arrancar(t, env)
	c2 := clienteAPI{t: t, addr: e2.addr, client: &http.Client{Timeout: 5 * time.Second}, cookie: c.cookie}
	if s, b := c2.pedir("GET", "/api/caja/ticket", nil, nil); s != http.StatusOK || !mismoJSONProceso(b, `{"venta":null}`) {
		t.Fatalf("GET /api/caja/ticket tras reinicio = %d %s", s, b)
	}
	apagar(t, e2)

	// Comprobación directa en SQLite de outbox, pago, movimiento_cc (RN-22), auditoría (RN-21) y secretos (RNF-04).
	base := abrirBase(t, dir)
	defer func() { _ = base.Cerrar() }()

	contar := func(q string, args ...any) int {
		var n int
		if err := base.Lector().QueryRowContext(t.Context(), q, args...).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return n
	}

	if n := contar("SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'"); n != 3 {
		t.Fatalf("eventos VentaConfirmada en outbox = %d; quiero 3", n)
	}
	if n := contar("SELECT count(*) FROM pago"); n != 4 {
		t.Fatalf("filas en pago = %d; quiero 4", n)
	}
	var efNeto int64
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT COALESCE(SUM(monto_centavos), 0) FROM pago WHERE medio = 'EFECTIVO' AND estado = 'APROBADO'").
		Scan(&efNeto); err != nil {
		t.Fatal(err)
	}
	if efNeto != 313_000 { // $1.130 + $2.000
		t.Fatalf("efectivo neto RN-22 = %d; quiero 313000", efNeto)
	}
	var saldoCC int64
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT COALESCE(SUM(monto_centavos), 0) FROM movimiento_cc WHERE cliente_id = ?", cliCreado.Cliente.ID).
		Scan(&saldoCC); err != nil {
		t.Fatal(err)
	}
	if saldoCC != 2_395_000 { // 1.500.000 + 295.000 + 600.000
		t.Fatalf("saldo CC = %d; quiero 2395000", saldoCC)
	}

	if n := contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PIN_RECHAZADO'"); n != 1 {
		t.Fatalf("PIN_RECHAZADO = %d; quiero 1", n)
	}
	if n := contar("SELECT count(*) FROM log_auditoria WHERE accion = 'FIADO_SOBRE_LIMITE' AND autorizado_por IS NOT NULL"); n != 1 {
		t.Fatalf("FIADO_SOBRE_LIMITE = %d; quiero 1", n)
	}
	if n := contar("SELECT count(*) FROM log_auditoria WHERE accion = 'TICKET_CANCELADO' AND autorizado_por IS NULL"); n != 1 {
		t.Fatalf("TICKET_CANCELADO = %d; quiero 1", n)
	}

	for _, s := range []string{e.stderr.String(), e2.stderr.String()} {
		for _, secreto := range []string{pinBueno, pinMalo} {
			if registro.PINEnSalida(s, secreto) {
				t.Fatalf("PIN %q filtrado en stderr del servidor", secreto)
			}
		}
	}
}

// RF-47, Sec. 10.5 @PC-1: features.json gobierna GET /api/caja/features, la decisión
// de impresión de /api/caja/ticket/cobrar y rechaza enum inválido al arrancar.
func TestRun_ImpresionModosConfig(t *testing.T) {
	t.Run("impresion_modo=siempre fuerza imprimir=true en respuesta y outbox", func(t *testing.T) {
		env, dir := envMigrada(t)
		fijarPINPrevio(t, env)
		escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{
			"impresion_modo":    "siempre",
			"impresion_default": "no_imprimir",
		})
		e := arrancar(t, env)
		c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}, cookie: sembrarSesion(t, dir)}
		origin := map[string]string{"Origin": "http://" + e.addr}

		sFeat, bFeat := c.pedir("GET", "/api/caja/features", nil, nil)
		if sFeat != http.StatusOK || !mismoJSONProceso(bFeat, `{"fiado_enabled":true,"impresion_modo":"siempre","impresion_default":"no_imprimir","mp_integracion_enabled":false,"terminales":["manual"],"controlar_lotes":false}`) {
			t.Fatalf("GET /api/caja/features = %d %s", sFeat, bFeat)
		}

		if s, b := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), origin); s != http.StatusCreated {
			t.Fatalf("apertura = %d %s", s, b)
		}
		sembrarNormalPorAPI(t, c, "Gaseosa", 300_000, "7799002000018", 1, nil)
		if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
			"codigo": "7799002000018", "origen": "lector", "multiplicador": 1,
		}, origin); s != http.StatusOK {
			t.Fatalf("escanear = %d %s", s, b)
		}
		sCob, bCob := c.pedir("POST", "/api/caja/ticket/cobrar", map[string]any{
			"pagos":    []map[string]any{{"medio": "EFECTIVO", "monto_centavos": 300_000, "efectivo_recibido_centavos": 300_000}},
			"imprimir": false,
		}, origin)
		if sCob != http.StatusOK {
			t.Fatalf("cobrar = %d %s", sCob, bCob)
		}
		var res struct {
			Imprimir bool `json:"imprimir"`
		}
		if err := json.Unmarshal(bCob, &res); err != nil || !res.Imprimir {
			t.Fatalf("respuesta cobrar = %s (%v); quiero imprimir=true", bCob, err)
		}
		apagar(t, e)

		base := abrirBase(t, dir)
		defer func() { _ = base.Cerrar() }()
		var payload []byte
		if err := base.Lector().QueryRowContext(t.Context(),
			"SELECT payload_json FROM outbox WHERE evento = 'VentaConfirmada' ORDER BY id DESC LIMIT 1").
			Scan(&payload); err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(payload, []byte(`"imprimir":true`)) {
			t.Fatalf("payload outbox = %s; quiero imprimir=true", payload)
		}
	})

	t.Run("enum inválido en features.json falla al arrancar", func(t *testing.T) {
		env, _ := envMigrada(t)
		escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{
			"impresion_modo": "automatico",
		})
		stderr := esperarError(t, env)
		if strings.TrimSpace(stderr) == "" {
			t.Fatal("esperaba mensaje de error al arrancar con impresion_modo inválido")
		}
	})
}
