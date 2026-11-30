package servidor

import (
	"io"
	"log/slog"
	"net/http"
)

// cuerpoOrigenRechazado es el error JSON de un pedido con Host u Origin ajenos.
const cuerpoOrigenRechazado = `{"error":{"codigo":"origen_no_permitido","mensaje":"Pedido rechazado."}}`

// maxValorLog acota lo que se registra de Host y Origin (vienen del cliente).
const maxValorLog = 100

// ProtegerOrigen rechaza con 403 los pedidos cuyo Host no es exactamente addr
// o cuyo Origin (si viene) no es exactamente "http://"+addr (ADR 0003). addr
// es la dirección real del listener. El rechazo deja un Debug sin encabezados.
func ProtegerOrigen(addr string, h http.Handler, logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	origenPropio := "http://" + addr
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origenes, conOrigen := r.Header["Origin"]
		ok := r.Host == addr &&
			(!conOrigen || (len(origenes) == 1 && origenes[0] == origenPropio))
		if ok {
			h.ServeHTTP(w, r)
			return
		}
		var origen string
		if conOrigen && len(origenes) > 0 {
			origen = origenes[0]
		}
		logger.Debug("pedido rechazado por Host u Origin",
			"metodo", r.Method,
			"ruta", recortar(r.URL.Path),
			"host", recortar(r.Host),
			"origin", recortar(origen))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, cuerpoOrigenRechazado)
	})
}

// recortar limita un valor del cliente antes de registrarlo.
func recortar(s string) string {
	if len(s) > maxValorLog {
		return s[:maxValorLog] + "…"
	}
	return s
}
