// T-AND1-01 tanda 1: /ws por la entrada de celulares. Compara Origin con el
// origen del contexto, vuelve a verificar la cookie del celular y registra la
// conexión como PWA (H5; RNF-04).
package tiemporeal_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/tiemporeal"
)

type sesionesCelular struct{}

func (sesionesCelular) Verificar(context.Context, registro.Secreto) (sesion.Dispositivo, error) {
	return sesion.Dispositivo{ID: 9, Nombre: "Celu", Tipo: "PWA"}, nil
}
func (sesionesCelular) MarcarUso(context.Context, int64) error { return nil }

func TestWS_EntradaCelular(t *testing.T) {
	const host = "pc.prueba.ts.net"
	const origen = "https://" + host
	dif := tiemporeal.NuevoDifusor()
	mux := http.NewServeMux()
	tiemporeal.Rutas(dif, sesionesCelular{}, "v1", tiemporeal.Opciones{}, nil)(mux)
	srv := httptest.NewServer(servidor.ProtegerOrigenDe(host, origen,
		sesion.IdentificarCelular(sesionesCelular{}, sesion.NombreCookieCelular, mux, nil), nil))
	t.Cleanup(srv.Close)
	t.Cleanup(dif.Cerrar)

	ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancelar()
	conectar := func(o string) (*websocket.Conn, *http.Response, error) {
		h := http.Header{"Cookie": {sesion.NombreCookieCelular + "=token-celular"}, "Origin": {o}}
		return websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/ws", &websocket.DialOptions{Host: host, HTTPHeader: h})
	}

	if _, resp, err := conectar("http://" + host); err == nil || codigoHTTP(resp) != 403 {
		t.Errorf("Origin http: %v, %d; quiero 403", err, codigoHTTP(resp))
	}
	c, resp, err := conectar(origen)
	if err != nil {
		t.Fatalf("no conectó: %v (%d)", err, codigoHTTP(resp))
	}
	defer c.CloseNow()
	m, err := leer(t, c)
	if err != nil || m["tipo"] != "hola" {
		t.Fatalf("primer mensaje = %v, %v", m, err)
	}
	if err := dif.Publicar("ticket_visor", map[string]int{"total_centavos": 100}); err != nil {
		t.Fatal(err)
	}
	dif.CerrarDispositivo(9)
	if m, err := leer(t, c); err == nil {
		t.Errorf("el celular recibió %v", m)
	}
}
