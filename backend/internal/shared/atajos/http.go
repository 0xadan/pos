package atajos

import (
	"log/slog"
	"net/http"

	"pos/backend/internal/shared/servidor"
)

type atajoSalida struct {
	Accion      string `json:"accion"`
	Tecla       string `json:"tecla"`
	Modo        Modo   `json:"modo"`
	Descripcion string `json:"descripcion"`
	Etapa       string `json:"etapa"`
	Tema        Tema   `json:"tema"`
	Corto       string `json:"corto"`
}

// respuestaTeclado es el cuerpo de GET /api/caja/teclado.
type respuestaTeclado struct {
	LectorUmbralMs int           `json:"lector_umbral_ms"`
	Atajos         []atajoSalida `json:"atajos"`
	Temas          []Tema        `json:"temas"` // columnas de la ayuda H, en orden (T-DIS-04)
	Fijas          []string      `json:"fijas"`
	Eliminadas     []string      `json:"eliminadas"`
	Reservadas     []string      `json:"reservadas"`
	Bloqueadas     []string      `json:"bloqueadas"`
}

// Rutas devuelve el registrador de GET /api/caja/teclado (solo lectura; se
// monta bajo servidor.ProtegerOrigen y sesion.Exigir). El mapa y el umbral del
// lector se leen en cada pedido. nil logger = slog.Default().
func Rutas(vigente func() (m Mapa, umbralMs int), logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/caja/teclado", func(w http.ResponseWriter, r *http.Request) {
			logger.Debug("teclado: mapa pedido", "ruta", r.URL.Path)
			m, umbralMs := vigente()
			resp := respuestaTeclado{
				LectorUmbralMs: umbralMs,
				Atajos:         make([]atajoSalida, 0, len(m.atajos)),
				Temas:          Temas(),
				Fijas:          Fijas(),
				Eliminadas:     Eliminadas(),
				Reservadas:     Reservadas(),
				Bloqueadas:     Bloqueadas(),
			}
			for _, a := range m.atajos {
				resp.Atajos = append(resp.Atajos, atajoSalida(a))
			}
			servidor.ResponderJSON(w, http.StatusOK, resp)
		})
	}
}
