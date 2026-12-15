// RF-75 (T-PC4-04): config/salud.json. Un archivo inválido en POS_DIR_CONFIG corta el arranque
// (como cobros_recibidos.json); uno válido deja montada la ruta de avisos.
package main

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestArranque_SaludJSONInvalido(t *testing.T) {
	casos := map[string]string{
		"fuera de rango":    `{"disco_libre_min_pb": 9999}`,
		"campo desconocido": `{"disco_libre_min_pb": 1000, "otro": 1}`,
		"no es JSON":        `{`,
	}
	for nombre, contenido := range casos {
		t.Run(nombre, func(t *testing.T) {
			env, _ := envBase(t)
			if err := os.WriteFile(filepath.Join(env["POS_DIR_CONFIG"], "salud.json"), []byte(contenido), 0o600); err != nil {
				t.Fatal(err)
			}
			esperarError(t, env)
		})
	}
}

// El archivo ausente usa el defecto (1000): arranca y la ruta existe (sin sesión responde 401, no 404).
func TestArranque_SaludSinArchivoMontaLaRuta(t *testing.T) {
	env, _ := envBase(t)
	e := arrancar(t, env)
	defer apagar(t, e)
	resp, err := http.Get("http://" + e.addr + "/api/salud/avisos")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("GET /api/salud/avisos sin sesión = %d; quiero 401 (ruta montada)", resp.StatusCode)
	}
}
