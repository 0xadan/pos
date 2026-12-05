package flags

import (
	"log/slog"
	"net/http"

	"pos/backend/internal/shared/servidor"
)

type featuresSalida struct {
	FiadoEnabled bool `json:"fiado_enabled"`
}

// Rutas expone GET /api/caja/features (solo lectura, bajo ProtegerOrigen y
// sesion.Exigir). nil logger = slog.Default().
func Rutas(f Features, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	salida := featuresSalida{FiadoEnabled: f.FiadoEnabled}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/caja/features", func(w http.ResponseWriter, r *http.Request) {
			logger.Debug("flags: features pedidos", "ruta", r.URL.Path)
			servidor.ResponderJSON(w, http.StatusOK, salida)
		})
	}
}
