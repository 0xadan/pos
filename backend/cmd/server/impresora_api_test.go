// RF-39 RN-21: «Imprimir prueba», «Abrir cajón» y estado de la impresora desde
// la pantalla, con la impresora falsa.
package main

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	hwdominio "pos/backend/internal/hardware/dominio"
)

func TestRun_ImpresoraDesdeLaPantalla_RF39(t *testing.T) {
	env, dir, tok := envConfig(t)
	c := arrancarConfig(t, env, tok)
	archivo := filepath.Join(env["POS_DIR_DATOS"], archivoImpresoraFalsa)
	if env["POS_DIR_DATOS"] == "" {
		t.Fatal("falta POS_DIR_DATOS")
	}
	leer := func() []byte {
		b, err := os.ReadFile(archivo)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return b
	}

	if s, b := c.pedir("GET", "/api/impresora/estado", nil, nil); s != http.StatusOK || !strings.Contains(string(b), `"encontrada":true`) {
		t.Fatalf("estado = %d %s", s, b)
	}
	// L9: cómo quedó la impresora para esta caja; sin fallas, una lista vacía (nunca null).
	if s, b := c.pedir("GET", "/api/impresora/avisos", nil, nil); s != http.StatusOK || strings.TrimSpace(string(b)) != `{"avisos":[]}` {
		t.Fatalf("avisos = %d %s", s, b)
	}
	if len(leer()) != 0 {
		t.Fatal("mirar el estado no tiene que escribir en la impresora")
	}

	pulso2, _ := hwdominio.PulsoCajon(2)
	pulso5, _ := hwdominio.PulsoCajon(5)
	if s, b := c.pedir("POST", "/api/impresora/prueba", nil, c.origin); s != http.StatusAccepted {
		t.Fatalf("prueba = %d %s", s, b)
	}
	papel := leer()
	if len(papel) == 0 || bytes.Contains(papel, pulso2) || bytes.Contains(papel, pulso5) {
		t.Fatalf("la prueba de papel no puede estar vacía ni mandar el pulso: %q", papel)
	}

	for _, caso := range []struct {
		cuerpo map[string]any
		estado int
		codigo string
	}{
		{map[string]any{}, 409, "pin_requerido"},
		{map[string]any{"pin": pinMalo}, 403, "pin_incorrecto"},
		{map[string]any{"pin": pinBueno, "cajon_pin": 3}, 400, "datos_invalidos"},
		{map[string]any{"pin": pinBueno, "cajon_pin": 0}, 400, "datos_invalidos"},
	} {
		s, b := c.pedir("POST", "/api/impresora/cajon", caso.cuerpo, c.origin)
		if s != caso.estado || !strings.Contains(string(b), caso.codigo) {
			t.Errorf("cajón %v = %d %s; quiero %d %s", caso.cuerpo, s, b, caso.estado, caso.codigo)
		}
	}
	if !bytes.Equal(leer(), papel) {
		t.Fatal("un pedido rechazado no puede llegar a la impresora")
	}

	if s, b := c.pedir("POST", "/api/impresora/cajon", map[string]any{"pin": pinBueno, "cajon_pin": 5}, c.origin); s != http.StatusAccepted {
		t.Fatalf("cajón = %d %s", s, b)
	}
	if got := leer()[len(papel):]; !bytes.Equal(got, pulso5) {
		t.Fatalf("enviado = %q; quiero el pulso del pin 5", got)
	}
	// El cajon_pin de la prueba no se guarda.
	if got := c.seccion("impresora").Valores["cajon_pin"]; got != float64(2) {
		t.Errorf("cajon_pin guardado = %v; quiero 2", got)
	}
	apagar(t, c.e)

	b := abrirBase(t, dir)
	var detalle string
	var autorizado int64
	if err := b.Lector().QueryRowContext(t.Context(), `SELECT detalle_json, coalesce(autorizado_por, 0) FROM log_auditoria
		WHERE accion = 'CAJON_ABIERTO'`).Scan(&detalle, &autorizado); err != nil {
		t.Fatal(err)
	}
	if autorizado == 0 || !strings.Contains(detalle, `"conexion":5`) || !strings.Contains(detalle, `"envio":"ok"`) {
		t.Errorf("auditoría = %s (autorizó %d)", detalle, autorizado)
	}
}
