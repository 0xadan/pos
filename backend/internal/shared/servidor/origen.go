package servidor

import (
	"io"
	"log/slog"
	"net/http"
	"path"
	"strings"
)

// cuerpoOrigenRechazado es el error JSON de un pedido con Host u Origin ajenos.
const cuerpoOrigenRechazado = `{"error":{"codigo":"origen_no_permitido","mensaje":"Pedido rechazado."}}`

// maxValorLog acota lo que se registra de Host y Origin (vienen del cliente).
const maxValorLog = 100

// ProtegerOrigen rechaza con 403 los pedidos cuyo Host no es exactamente addr
// o cuyo Origin (si viene) no es exactamente "http://"+addr (ADR 0003). addr
// es la dirección real del listener. El rechazo deja un Debug sin encabezados.
//
// Además, en la API y el WebSocket rechaza lo que el navegador marca como venido de otra página (deOtraPagina):
// un pedido sin Origin ya no pasa solo por no traerlo (auditoría 2026-12-26, B-040).
func ProtegerOrigen(addr string, h http.Handler, logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	origenPropio := "http://" + addr
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origenes, conOrigen := r.Header["Origin"]
		ok := r.Host == addr &&
			(!conOrigen || (len(origenes) == 1 && origenes[0] == origenPropio)) &&
			!deOtraPagina(r)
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

// deOtraPagina dice si un pedido a la API o al WebSocket viene de una página que no es la del POS, según
// Sec-Fetch-Site, que el navegador pone solo y una página no puede cambiar. Para el navegador, otro puerto de 127.0.0.1
// es «el mismo sitio»: SameSite no lo frena y la cookie viaja. Valen same-origin (la propia página) y none (la barra
// de direcciones o la aplicación). Sin el encabezado no hay navegador de por medio y se sigue como antes. Las páginas
// y los archivos no se miran: no hacen nada con la sesión.
func deOtraPagina(r *http.Request) bool {
	sitio, hay := r.Header["Sec-Fetch-Site"]
	if !hay || (len(sitio) == 1 && (sitio[0] == "same-origin" || sitio[0] == "none")) {
		return false
	}
	return esAPI(r.URL.Path) || esAPI(path.Clean("/"+r.URL.Path))
}

func esAPI(p string) bool {
	return p == "/api" || strings.HasPrefix(p, "/api/") || p == "/ws" || strings.HasPrefix(p, "/ws/")
}

// recortar limita un valor del cliente antes de registrarlo.
func recortar(s string) string {
	if len(s) > maxValorLog {
		return s[:maxValorLog] + "…"
	}
	return s
}
