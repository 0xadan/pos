package flags

import (
	"log/slog"
	"net/http"

	"pos/backend/internal/shared/servidor"
)

type featuresSalida struct {
	FiadoEnabled         bool     `json:"fiado_enabled"`
	ImpresionModo        string   `json:"impresion_modo"`
	ImpresionDefault     string   `json:"impresion_default"`
	MPIntegracionEnabled bool     `json:"mp_integracion_enabled"`
	Terminales           []string `json:"terminales"`
	ControlarLotes       bool     `json:"controlar_lotes"` // pedir lote y cupón en la tarjeta a mano (ADR 0132)
}

// Rutas expone GET /api/caja/features (solo lectura, bajo ProtegerOrigen y
// sesion.Exigir) con los flags vigentes en cada pedido. nil logger =
// slog.Default().
func Rutas(v *Vigente, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/caja/features", func(w http.ResponseWriter, r *http.Request) {
			logger.Debug("flags: features pedidos", "ruta", r.URL.Path)
			f := v.Actual()
			servidor.ResponderJSON(w, http.StatusOK, featuresSalida{
				FiadoEnabled:         f.FiadoEnabled,
				ImpresionModo:        f.ImpresionModo,
				ImpresionDefault:     f.ImpresionDefault,
				MPIntegracionEnabled: f.MPIntegracionEnabled,
				Terminales:           f.Terminales,
				ControlarLotes:       f.ControlarLotes,
			})
		})
	}
}
