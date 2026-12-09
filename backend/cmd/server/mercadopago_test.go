// RF-07, RNF-04, RNF-07, T-PC2-02: el binario cablea POS_MP y el cifrado del
// token. Siempre con el Mercado Pago falso (entorno() fija POS_MP=falso).
package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestRun_MercadoPagoConectarYReiniciar_RF07_RNF04(t *testing.T) {
	if got := entorno(nil)("POS_MP"); got != "falso" {
		t.Fatalf("entorno(nil)(POS_MP) = %q; quiero falso", got)
	}
	const token = "TEST-centinela-proceso-9f3a"
	env, dir, sesionCaja := envConfig(t)
	c := arrancarConfig(t, env, sesionCaja)

	s, b := c.pedir("POST", "/api/cuits", map[string]any{"cuit": "20123456786", "razon_social": "Almacén", "pin": pinBueno}, c.origin)
	if s != http.StatusCreated {
		t.Fatalf("POST cuit = %d %s", s, b)
	}
	s, b = c.pedir("POST", "/api/cuentas-cobro", map[string]any{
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
	ruta := "/api/cuentas-cobro/" + strconv.FormatInt(alta.Cuenta.ID, 10) + "/mp"

	s, b = c.pedir("POST", ruta, map[string]any{"token": token, "pin": pinBueno}, c.origin)
	if s != http.StatusOK || !strings.Contains(string(b), `"tiene_token":true`) {
		t.Fatalf("conectar = %d %s; quiero 200 con tiene_token", s, b)
	}
	if strings.Contains(string(b), token) {
		t.Error("la respuesta trae el token")
	}
	apagar(t, c.e)
	logs := c.e.stderr.String()

	// Tras reiniciar, el token se descifra con la clave de datos.
	c = arrancarConfig(t, env, sesionCaja)
	s, b = c.pedir("POST", ruta+"/verificar", map[string]any{}, c.origin)
	if s != http.StatusOK {
		t.Errorf("verificar tras reiniciar = %d %s", s, b)
	}
	apagar(t, c.e)

	if strings.Contains(logs+c.e.stderr.String(), token) {
		t.Error("el token aparece en los logs")
	}
	if err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		contenido, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if bytes.Contains(contenido, []byte(token)) {
			t.Errorf("el token está en claro en %s", p)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
