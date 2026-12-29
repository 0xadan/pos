package servidor

import (
	"context"
	"io"
	"log/slog"
	"net/http"
)

// encabezadoFunnel lo pone `tailscale serve` en lo que entra desde internet (Funnel).
const encabezadoFunnel = "Tailscale-Funnel-Request"

type claveOrigen struct{}

// OrigenDe devuelve el origen de la entrada de celulares, si el pedido pasó por ProtegerOrigenDe. En la caja no hay.
func OrigenDe(ctx context.Context) (string, bool) {
	o, ok := ctx.Value(claveOrigen{}).(string)
	return o, ok
}

// ProtegerOrigenDe es ProtegerOrigen para la entrada de celulares: Host y Origin exactos contra los del acceso por
// Tailscale, rechazo de todo lo que venga por Funnel (cualquier ruta) y el origen en el contexto. Los encabezados
// Tailscale-User-* no autorizan nada.
func ProtegerOrigenDe(host, origen string, h http.Handler, logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origenes, conOrigen := r.Header["Origin"]
		_, funnel := r.Header[encabezadoFunnel]
		ok := !funnel && r.Host == host &&
			(!conOrigen || (len(origenes) == 1 && origenes[0] == origen)) &&
			!deOtraPagina(r)
		if ok {
			h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claveOrigen{}, origen)))
			return
		}
		logger.Debug("pedido de celular rechazado", "metodo", r.Method, "ruta", recortar(r.URL.Path),
			"host", recortar(r.Host), "funnel", funnel)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, cuerpoOrigenRechazado)
	})
}
