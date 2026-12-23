package auditoria

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/servidor"
)

const (
	msjSinSesion  = "Esta pantalla no está emparejada. Pedile al Dueño que la empareje."
	msjSinPermiso = "Esto lo puede hacer solo el Dueño."
	msjInterno    = "Algo falló. Probá de nuevo."
)

type entradaJSON struct {
	ID          int64           `json:"id"`
	FechaHora   string          `json:"fecha_hora"`
	Accion      string          `json:"accion"`
	Usuario     Persona         `json:"usuario"`
	Autorizante *Persona        `json:"autorizante"`
	Dispositivo Persona         `json:"dispositivo"`
	Entidad     string          `json:"entidad"`
	EntidadID   *int64          `json:"entidad_id"`
	Detalle     json.RawMessage `json:"detalle"`
	Resumen     string          `json:"resumen,omitempty"`
}

type paginaJSON struct {
	Entradas         []entradaJSON `json:"entradas"`
	SiguienteAntesDe *int64        `json:"siguiente_antes_de"`
	Total            int           `json:"total"`
}

// Rutas registra GET /api/auditoria y GET /api/auditoria/filtros (solo Dueño).
func Rutas(s *Servicio, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	soloDueno := func(w http.ResponseWriter, r *http.Request) bool {
		op, ok := operador.De(r.Context())
		if !ok {
			servidor.ResponderError(w, http.StatusUnauthorized, "sin_sesion", msjSinSesion)
			return false
		}
		if op.Rol != "DUENO" {
			servidor.ResponderError(w, http.StatusForbidden, "sin_permiso", msjSinPermiso)
			return false
		}
		return true
	}
	interno := func(w http.ResponseWriter, err error) {
		logger.Error("auditoría: consulta falló", "error", err)
		servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", msjInterno)
	}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/auditoria", func(w http.ResponseWriter, r *http.Request) {
			if !soloDueno(w, r) {
				return
			}
			f, err := LeerFiltro(r.URL.Query(), s.Catalogo())
			if err != nil {
				if errors.Is(err, ErrFiltroInvalido) {
					servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", err.Error())
					return
				}
				interno(w, err)
				return
			}
			p, err := s.Consultar(r.Context(), f)
			if err != nil {
				interno(w, err)
				return
			}
			total, err := s.Contar(r.Context(), f)
			if err != nil {
				interno(w, err)
				return
			}
			if err := s.Resumir(r.Context(), p.Entradas); err != nil {
				interno(w, err)
				return
			}
			out := paginaJSON{Entradas: make([]entradaJSON, 0, len(p.Entradas)), SiguienteAntesDe: p.SiguienteAntesDe, Total: total}
			for _, e := range p.Entradas {
				out.Entradas = append(out.Entradas, entradaJSON{
					ID: e.ID, FechaHora: e.FechaHora.In(zonaAR).Format(time.RFC3339), Accion: e.Accion,
					Usuario: e.Usuario, Autorizante: e.Autorizante, Dispositivo: e.Dispositivo,
					Entidad: e.Entidad, EntidadID: e.EntidadID, Detalle: e.Detalle, Resumen: e.Resumen,
				})
			}
			servidor.ResponderJSON(w, http.StatusOK, out)
		})
		mux.HandleFunc("GET /api/auditoria.csv", func(w http.ResponseWriter, r *http.Request) {
			if !soloDueno(w, r) {
				return
			}
			q := r.URL.Query()
			q.Del("antes_de")
			q.Set("limite", strconv.Itoa(limiteMaximo))
			f, err := LeerFiltro(q, s.Catalogo())
			if err != nil {
				if errors.Is(err, ErrFiltroInvalido) {
					servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", err.Error())
					return
				}
				interno(w, err)
				return
			}
			b, err := s.planilla(r.Context(), f)
			if err != nil {
				interno(w, err)
				return
			}
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			w.Header().Set("Content-Disposition", `attachment; filename="auditoria-`+q.Get("desde")+`-a-`+q.Get("hasta")+`.csv"`)
			if _, err := w.Write(b); err != nil {
				logger.Warn("auditoría: no se pudo enviar el CSV", "error", err)
			}
		})
		mux.HandleFunc("GET /api/auditoria/filtros", func(w http.ResponseWriter, r *http.Request) {
			if !soloDueno(w, r) {
				return
			}
			f, err := s.Filtros(r.Context())
			if err != nil {
				interno(w, err)
				return
			}
			servidor.ResponderJSON(w, http.StatusOK, f)
		})
	}
}
