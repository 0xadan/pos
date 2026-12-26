// RNF-05 (ADR 0092): «Cómo está todo» desde la pantalla, con la impresora falsa.
package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	hwdominio "pos/backend/internal/hardware/dominio"
)

func TestRun_DiagnosticoDesdeLaPantalla_RNF05(t *testing.T) {
	env, _, tok := envConfig(t)
	c := arrancarConfig(t, env, tok)
	papel := filepath.Join(env["POS_DIR_DATOS"], archivoImpresoraFalsa)

	s, b := c.pedir("GET", "/api/diagnostico", nil, nil)
	var r struct {
		Renglones []struct{ Que, Estado, Detalle string }
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || len(r.Renglones) != 11 {
		t.Fatalf("diagnóstico = %d %s", s, b)
	}
	var orden []string
	for _, f := range r.Renglones {
		orden = append(orden, f.Que)
		if f.Estado != "OK" && f.Estado != "FALLA" && f.Estado != "AVISO" {
			t.Errorf("estado desconocido: %+v", f)
		}
	}
	if orden[0] != "impresora" || orden[10] != "version" {
		t.Errorf("orden = %v", orden)
	}
	if _, err := os.Stat(papel); !os.IsNotExist(err) {
		t.Fatal("ver el diagnóstico no tiene que imprimir")
	}

	if s, b := c.pedir("POST", "/api/diagnostico/imprimir", nil, c.origin); s != http.StatusAccepted {
		t.Fatalf("imprimir = %d %s", s, b)
	}
	impreso, err := os.ReadFile(papel)
	if err != nil {
		t.Fatal(err)
	}
	pulso2, _ := hwdominio.PulsoCajon(2)
	if !bytes.Contains(impreso, []byte("Mercado Pago")) || bytes.Contains(impreso, pulso2) {
		t.Errorf("impreso = %q", impreso)
	}
	apagar(t, c.e)
}

// RF-80 (ADR 0092, 0114): los cobros pendientes se acumulan; el diagnóstico mira solo cómo salió la consulta de cada
// cuenta. Un cobro con la fecha ilegible delata si los lee.
func TestRun_DiagnosticoNoLeeLosCobrosRecibidos_RF80(t *testing.T) {
	env, _, tok := envConfig(t)
	c := arrancarConfig(t, env, tok)
	raw, err := sql.Open("sqlite", "file:"+filepath.Join(env["POS_DIR_DATOS"], "pos.db")+"?_pragma=busy_timeout(10000)")
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	const ahora = "2026-12-25T12:00:00.000Z"
	if _, err := raw.ExecContext(t.Context(), `INSERT INTO cuit_monotributo (cuit, razon_social, activo, punto_venta, created_at, updated_at)
		VALUES ('20123456786', 'A', 1, 1, ?, ?)`, ahora, ahora); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.ExecContext(t.Context(), `INSERT INTO cuenta_cobro (id, cuit, tipo, nombre, admite_transferencia, created_at, updated_at)
		VALUES (900, '20123456786', 'MANUAL', 'Banco', 1, ?, ?)`, ahora, ahora); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.ExecContext(t.Context(), `INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
		VALUES (900, '9001', 1000, '2026-99-99T12:00:00.000Z', 'TRANSFERENCIA_CVU', 'Recibido', ?)`, ahora); err != nil {
		t.Fatal(err)
	}
	if s, b := c.pedir("GET", "/api/cobros-recibidos", nil, nil); s == http.StatusOK {
		t.Fatalf("la lista tenía que leer el cobro ilegible: %s", b)
	}
	s, b := c.pedir("GET", "/api/diagnostico", nil, nil)
	if s != http.StatusOK || !bytes.Contains(b, []byte("Sin cuentas conectadas")) {
		t.Errorf("diagnóstico = %d %s", s, b)
	}
	apagar(t, c.e)
}
