// Package servidor arma el mux HTTP, el listener solo loopback y el http.Server.
package servidor

import (
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"time"

	"pos/backend/internal/shared/config"
)

// NuevoMux devuelve el mux con las rutas del servidor (GET /salud).
func NuevoMux(version string) *http.ServeMux {
	mux := http.NewServeMux()
	cuerpo, _ := json.Marshal(map[string]string{"estado": "ok", "version": version})
	mux.HandleFunc("GET /salud", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(cuerpo)
	})
	return mux
}

// Escuchar abre el listener TCP; rechaza toda dirección que no sea 127.0.0.1 (RNF-04).
func Escuchar(direccion string) (net.Listener, error) {
	if err := config.ValidarDireccion(direccion); err != nil {
		return nil, err
	}
	return net.Listen("tcp4", direccion)
}

// Nuevo devuelve el http.Server con timeouts y ErrorLog por slog.
func Nuevo(h http.Handler, logger *slog.Logger) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}
}
