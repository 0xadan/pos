// RNF-05 (ADR 0092): «Cómo está todo» desde la pantalla, con la impresora falsa.
package main

import (
	"bytes"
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
