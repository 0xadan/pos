// Cableado de movimientos y cierres de caja en el servidor (T-PC1-18 tanda 2):
// propuesta 0009 (R, Alt+I e Y abren el cajón), 11.1 y propuesta 0010
// (ticket interno, Cierre X y Z, reimpresión con F6), RN-21 (auditoría),
// RF-20, RN-13 y ADR 0018 (ventana corta tras un reinicio), RNF-03 (sin
// internet). Pruebas de proceso con run real, POS_IMPRESORA=falso
// (<POS_DIR_DATOS>/impresora-falsa.bin) y config/impresora.json por defecto
// (48 columnas, pin 2). Nunca la impresora real.
//
// Contrato: main.go llama svcContabilidad.ConOutbox(cola) y pasa
// hwcont.NuevaFuente(svcContabilidad) como FuenteCaja en hwservicio.Dependencias;
// rutas y payloads en contabilidad/adaptadores/http/caja_test.go y
// contabilidad/servicio/caja_ayudas_test.go.
//
// El worker del outbox corre con el reloj real (tick de 1 s): estas pruebas
// esperan el efecto en el archivo de la impresora falsa con un sondeo acotado
// (esperarQue), no con time.Sleep.
package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	hwdominio "pos/backend/internal/hardware/dominio"
	"pos/backend/internal/shared/db"
)

var corteESCPOS = []byte{0x1d, 0x56, 0x42, 0x00} // GS V 66 0

// esperarQue sondea cond cada 20 ms hasta 10 s.
func esperarQue(t *testing.T, que string, cond func() bool) {
	t.Helper()
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	limite := time.After(10 * time.Second)
	for !cond() {
		select {
		case <-tick.C:
		case <-limite:
			t.Fatalf("no pasó en 10 s: %s", que)
		}
	}
}

func leerImpresora(ruta string) []byte {
	b, _ := os.ReadFile(ruta)
	return b
}

func pulsoPorDefecto(t *testing.T) []byte {
	t.Helper()
	p, err := hwdominio.PulsoCajon(hwdominio.ConfigImpresoraPorDefecto().CajonPin)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

type procesoCaja struct {
	t      *testing.T
	e      ejecucion
	c      clienteAPI
	origin map[string]string
	ruta   string // impresora-falsa.bin
}

func arrancarCaja(t *testing.T, env map[string]string, dir string) *procesoCaja {
	t.Helper()
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	c.cookie = sembrarSesion(t, dir)
	return &procesoCaja{t: t, e: e, c: c, origin: map[string]string{"Origin": "http://" + e.addr},
		ruta: filepath.Join(dir, "impresora-falsa.bin")}
}

func (p *procesoCaja) post(ruta string, cuerpo any, quiero int) []byte {
	p.t.Helper()
	s, b := p.c.pedir("POST", ruta, cuerpo, p.origin)
	if s != quiero {
		p.t.Fatalf("POST %s = %d %s; quiero %d", ruta, s, b, quiero)
	}
	return b
}

// propuesta 0009 11.1 RN-21 RF-20 @PC-1 HU-18 HU-20: R deja el pulso y el
// ticket interno; Y lo mismo con el proveedor dado de alta por la API de
// catálogo; X imprime sin pulso; Z agrega el cierre sin pulso; F6 la
// reimpresión. Todo queda auditado.
func TestCajaCierre_PuntaAPunta(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	p := arrancarCaja(t, env, dir)
	pulso := pulsoPorDefecto(t)

	p.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), http.StatusCreated)

	// R $5.000 (CP-15): pulso y después el ticket interno.
	p.post("/api/caja/movimientos", map[string]any{"clave_solicitud": "mov-1", "tipo": "RETIRO", "monto_centavos": 500_000, "concepto": "Depósito en el banco"}, http.StatusCreated)
	esperarQue(t, "el retiro llegue a la impresora falsa", func() bool {
		b := leerImpresora(p.ruta)
		return bytes.Contains(b, []byte("RETIRO DE CAJA")) && bytes.HasSuffix(b, corteESCPOS)
	})
	b := leerImpresora(p.ruta)
	if !bytes.HasPrefix(b, pulso) || bytes.Count(b, pulso) != 1 {
		t.Fatalf("después de R: quiero el pulso primero y una sola vez:\n%q", b)
	}
	if !bytes.Contains(b, []byte("Dep\xa2sito en el banco")) { // PC858: ó = 0xA2
		t.Errorf("el ticket interno no tiene el concepto en PC858:\n%q", b)
	}

	// Alt+I HU-18 y Y HU-20 con alta rápida de "Distribuidora Sur".
	p.post("/api/caja/movimientos", map[string]any{"clave_solicitud": "mov-2", "tipo": "INGRESO", "monto_centavos": 1_000_000, "concepto": "Cambio del banco"}, http.StatusCreated)
	var prov struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(p.post("/api/proveedores", map[string]any{"nombre": "Distribuidora Sur",
		"cuit": nil, "telefono": nil, "contacto": nil, "dias_visita": nil, "notas": nil}, http.StatusCreated), &prov); err != nil || prov.ID <= 0 {
		t.Fatalf("alta de proveedor: %v %+v", err, prov)
	}
	p.post("/api/caja/movimientos", map[string]any{"clave_solicitud": "mov-3", "tipo": "PAGO_PROVEEDOR", "monto_centavos": 4_000_000, "proveedor_id": prov.ID}, http.StatusCreated)
	esperarQue(t, "ingreso y pago impresos", func() bool {
		b := leerImpresora(p.ruta)
		return bytes.Contains(b, []byte("PAGO A PROVEEDOR")) && bytes.Contains(b, []byte("Distribuidora Sur")) &&
			bytes.Contains(b, []byte("INGRESO A CAJA")) && bytes.Count(b, corteESCPOS) == 3
	})
	if n := bytes.Count(leerImpresora(p.ruta), pulso); n != 3 {
		t.Fatalf("pulsos = %d; quiero 3 (R, Alt+I, Y)", n)
	}

	// X con Enter: imprime sin pulso y sin esperado.
	x := p.post("/api/caja/turno/cierre-x", map[string]any{"imprimir": true}, http.StatusOK)
	if strings.Contains(string(x), "esperado") {
		t.Fatalf("el X revela el esperado: %s", x)
	}
	esperarQue(t, "Cierre X impreso", func() bool { return bytes.Contains(leerImpresora(p.ruta), []byte("CIERRE X")) })

	// F2 / Z: 20.000 + 10.000 − 5.000 − 40.000 = −15.000; contado 0 → sobrante 15.000.
	var previa struct {
		Esperado int64 `json:"esperado_efectivo_centavos"`
	}
	if err := json.Unmarshal(p.post("/api/caja/turno/cierre-z/previa", map[string]any{"contado_efectivo_centavos": 0}, http.StatusOK), &previa); err != nil {
		t.Fatal(err)
	}
	if previa.Esperado != -1_500_000 {
		t.Fatalf("esperado = %d; quiero -1500000", previa.Esperado)
	}
	var z struct {
		TurnoID int64 `json:"turno_id"`
	}
	if err := json.Unmarshal(p.post("/api/caja/turno/cierre-z", map[string]any{
		"contado_efectivo_centavos": 0, "esperado_visto_centavos": previa.Esperado}, http.StatusOK), &z); err != nil {
		t.Fatal(err)
	}
	marcaZ := []byte(fmt.Sprintf("CIERRE Z N\xa7 %d", z.TurnoID)) // PC858: º = 0xA7
	esperarQue(t, "Cierre Z impreso", func() bool { return bytes.Contains(leerImpresora(p.ruta), marcaZ) })

	// F6 sin turno abierto: reimpresión.
	s, l := p.c.pedir("GET", "/api/caja/cierres?limite=10", nil, nil)
	if s != http.StatusOK || !strings.Contains(string(l), fmt.Sprintf(`"turno_id":%d`, z.TurnoID)) {
		t.Fatalf("GET cierres = %d %s", s, l)
	}
	p.post(fmt.Sprintf("/api/caja/cierres/%d/reimprimir", z.TurnoID), map[string]any{}, http.StatusAccepted)
	esperarQue(t, "reimpresión del Z", func() bool {
		b := leerImpresora(p.ruta)
		return bytes.Contains(b, []byte("REIMPRESI\xe0N")) && bytes.Count(b, marcaZ) == 2
	})
	if n := bytes.Count(leerImpresora(p.ruta), pulso); n != 3 {
		t.Fatalf("pulsos al final = %d; quiero 3 (X, Z y F6 no abren el cajón)", n)
	}
	apagar(t, p.e)

	base := abrirBase(t, dir)
	for accion, n := range map[string]int{"RETIRO_CAJA": 1, "INGRESO_CAJA": 1, "PAGO_PROVEEDOR": 1, "CIERRE_X": 1, "CIERRE_Z": 1, "CIERRE_REIMPRESO": 1} {
		if got := filasAuditoria(t, base, accion); got != n {
			t.Errorf("%s = %d; quiero %d", accion, got, n)
		}
	}
	var errores int
	if err := base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM outbox WHERE estado = 'ERROR'").Scan(&errores); err != nil {
		t.Fatal(err)
	}
	if errores != 0 {
		t.Errorf("eventos en ERROR = %d; quiero 0", errores)
	}
}

// eventosCajaResueltos cuenta, con una conexión de solo lectura aparte (el
// servidor sigue corriendo), los eventos de caja ya PROCESADO.
func eventosCajaResueltos(t *testing.T, dir string) int {
	t.Helper()
	c, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "pos.db")+"?mode=ro&_pragma=busy_timeout(1000)")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var n int
	if err := c.QueryRowContext(t.Context(), `SELECT count(*) FROM outbox
		WHERE evento IN ('CajonAperturaPedida', 'CajaImpresionPedida') AND estado = 'PROCESADO'`).Scan(&n); err != nil {
		return -1
	}
	return n
}

// insertarMovimientoPendiente simula un corte después del commit de un retiro:
// la fila y sus dos eventos quedan PENDIENTE con vence_en relativo a la hora real.
func insertarMovimientoPendiente(t *testing.T, dir string, vence time.Duration) {
	t.Helper()
	base := abrirBase(t, dir)
	var turno, dueno int64
	if err := base.Lector().QueryRowContext(t.Context(), "SELECT id, usuario_id FROM caja_turno WHERE estado = 'ABIERTO'").Scan(&turno, &dueno); err != nil {
		t.Fatal(err)
	}
	ahora := time.Now().UTC().Truncate(time.Millisecond)
	f := db.Fecha(ahora)
	r, err := base.Escritor().ExecContext(t.Context(), `INSERT INTO movimiento_caja
		(turno_id, usuario_id, tipo, monto_centavos, concepto, fecha_hora, created_at) VALUES (?, ?, 'RETIRO', 500000, 'Depósito en el banco', ?, ?)`,
		turno, dueno, f, f)
	if err != nil {
		t.Fatal(err)
	}
	mov, _ := r.LastInsertId()
	cajon, _ := json.Marshal(map[string]any{"movimiento_id": mov, "dispositivo_id": 1, "vence_en": ahora.Add(min(vence, 60*time.Second))})
	ticket, _ := json.Marshal(map[string]any{"tipo": "MOVIMIENTO", "movimiento_id": mov, "movimiento_tipo": "RETIRO",
		"turno_id": turno, "reimpresion": false, "dispositivo_id": 1, "vence_en": ahora.Add(vence)})
	for _, ev := range []struct {
		tipo    string
		payload []byte
	}{{"CajonAperturaPedida", cajon}, {"CajaImpresionPedida", ticket}} {
		if _, err := base.Escritor().ExecContext(t.Context(), `INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at)
			VALUES (?, ?, 'PENDIENTE', 0, ?, ?)`, ev.tipo, string(ev.payload), f, f); err != nil {
			t.Fatal(err)
		}
	}
	if err := base.Cerrar(); err != nil {
		t.Fatal(err)
	}
}

// Outbox ADR 0018 RN-13: un retiro confirmado con el proceso detenido antes
// de imprimir se imprime una vez al rearrancar dentro de la ventana; fuera de
// la ventana se descarta (Warn, PROCESADO) sin mandar nada.
func TestCajaCierre_ReinicioConOutboxPendiente(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	p := arrancarCaja(t, env, dir)
	p.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), http.StatusCreated)
	apagar(t, p.e)
	pulso := pulsoPorDefecto(t)

	t.Run("dentro de la ventana: se imprime una vez", func(t *testing.T) {
		insertarMovimientoPendiente(t, dir, 120*time.Second)
		p := arrancarCaja(t, env, dir)
		esperarQue(t, "el retiro pendiente se imprima", func() bool {
			b := leerImpresora(p.ruta)
			return bytes.Contains(b, []byte("RETIRO DE CAJA")) && bytes.HasSuffix(b, corteESCPOS)
		})
		apagar(t, p.e)
		b := leerImpresora(p.ruta)
		if bytes.Count(b, []byte("RETIRO DE CAJA")) != 1 || bytes.Count(b, pulso) != 1 || !bytes.HasPrefix(b, pulso) {
			t.Fatalf("impresora = %q; quiero un pulso y un ticket interno", b)
		}
	})

	t.Run("fuera de la ventana: se descarta sin imprimir", func(t *testing.T) {
		antes := leerImpresora(p.ruta)
		resueltos := eventosCajaResueltos(t, dir)
		insertarMovimientoPendiente(t, dir, -time.Second)
		p := arrancarCaja(t, env, dir)
		esperarQue(t, "los dos eventos vencidos queden PROCESADO", func() bool { return eventosCajaResueltos(t, dir) == resueltos+2 })
		apagar(t, p.e)
		warn := false
		for _, l := range strings.Split(p.e.stderr.String(), "\n") {
			// El Warn del manejador (con evento_id), no el de "pendientes sin manejador".
			if strings.Contains(l, `"level":"WARN"`) && strings.Contains(l, "CajaImpresionPedida") && strings.Contains(l, `"evento_id"`) {
				warn = true
			}
		}
		if !warn {
			t.Errorf("falta el Warn del descarte del ticket interno vencido:\n%s", p.e.stderr.String())
		}
		if b := leerImpresora(p.ruta); !bytes.Equal(b, antes) {
			t.Fatalf("la impresora recibió %d bytes de un evento vencido", len(b)-len(antes))
		}
		base := abrirBase(t, dir)
		var pendientes, errores int
		if err := base.Lector().QueryRowContext(t.Context(), `SELECT
			count(*) FILTER (WHERE estado IN ('PENDIENTE', 'EN_PROCESO')), count(*) FILTER (WHERE estado = 'ERROR')
			FROM outbox WHERE evento IN ('CajonAperturaPedida', 'CajaImpresionPedida')`).Scan(&pendientes, &errores); err != nil {
			t.Fatal(err)
		}
		if pendientes != 0 || errores != 0 {
			t.Fatalf("eventos pendientes = %d, en ERROR = %d; quiero 0 y 0", pendientes, errores)
		}
	})
}

// RNF-03 (offline primero): movimientos, X, F2, Z y F6 no salen a la red. El
// código de esos caminos no importa paquetes de red de cliente (el servidor
// HTTP vive en adaptadores/http, que no se revisa) y el flujo de
// TestCajaCierre_PuntaAPunta anda sin configurar ningún servicio externo.
func TestCajaCierre_SinInternet(t *testing.T) {
	dirs := []string{
		"../../internal/contabilidad/dominio",
		"../../internal/contabilidad/servicio",
		"../../internal/contabilidad/adaptadores/sqlite",
		"../../internal/hardware/dominio",
		"../../internal/hardware/servicio",
		"../../internal/hardware/adaptadores/contabilidad",
	}
	prohibidos := map[string]bool{"net": true, "net/http": true, "net/url": true, "net/rpc": true, "net/smtp": true, "crypto/tls": true}
	var revisados int
	for _, d := range dirs {
		entradas, err := os.ReadDir(d)
		if err != nil {
			t.Errorf("falta %s: %v", d, err)
			continue
		}
		for _, en := range entradas {
			n := en.Name()
			if en.IsDir() || filepath.Ext(n) != ".go" || strings.HasSuffix(n, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(d, n), nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			revisados++
			for _, i := range f.Imports {
				if p := strings.Trim(i.Path.Value, `"`); prohibidos[p] {
					t.Errorf("%s/%s importa %s (el camino de caja tiene que andar sin red)", d, n, p)
				}
			}
		}
	}
	if _, err := os.Stat("../../internal/hardware/adaptadores/contabilidad/fuente.go"); err != nil {
		t.Errorf("falta la fuente de caja: %v", err)
	}
	if revisados < 10 {
		t.Errorf("revisé %d archivos; la prueba no está mirando el código", revisados)
	}
}
