// T-AND1-01 (CP-104): una baja que ocurre durante el alta del WebSocket del celular cierra con 1008.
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

// yaDadoDeBaja: el token deja de valer justo después de que la entrada lo identificó.
type yaDadoDeBaja struct{ sesionesCelular }

func (yaDadoDeBaja) Verificar(context.Context, registro.Secreto) (sesion.Dispositivo, error) {
	return sesion.Dispositivo{}, sesion.ErrSinSesion
}

func TestWS_CelularDadoDeBajaDuranteElAlta(t *testing.T) {
	const host = "pc.prueba.ts.net"
	dif := tiemporeal.NuevoDifusor()
	mux := http.NewServeMux()
	tiemporeal.Rutas(dif, yaDadoDeBaja{}, "v1", tiemporeal.Opciones{}, nil)(mux)
	srv := httptest.NewServer(servidor.ProtegerOrigenDe(host, "https://"+host,
		sesion.IdentificarCelular(sesionesCelular{}, sesion.NombreCookieCelular, mux, nil), nil))
	t.Cleanup(srv.Close)
	t.Cleanup(dif.Cerrar)

	ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancelar()
	h := http.Header{"Cookie": {sesion.NombreCookieCelular + "=token-celular"}, "Origin": {"https://" + host}}
	c, resp, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/ws", &websocket.DialOptions{Host: host, HTTPHeader: h})
	if err != nil {
		t.Fatalf("no conectó: %v (%d)", err, codigoHTTP(resp))
	}
	defer c.CloseNow()
	_, b, err := c.Read(ctx)
	if websocket.CloseStatus(err) != websocket.StatusPolicyViolation {
		t.Errorf("leyó %q, %v; quiero el cierre 1008", b, err)
	}
}
