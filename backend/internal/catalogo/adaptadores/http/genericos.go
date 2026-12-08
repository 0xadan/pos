package http

import (
	"log/slog"
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

type genericoSalida struct {
	ID               int64                 `json:"id"`
	Codigo           string                `json:"codigo"`
	Nombre           string                `json:"nombre"`
	CategoriaID      int64                 `json:"categoria_id"`
	MargenEstimadoPB *dinero.PuntosBasicos `json:"margen_estimado_pb"`
}

func salidaGenerico(p dominio.Producto) genericoSalida {
	s := genericoSalida{ID: p.ID, Nombre: p.Nombre, CategoriaID: p.CategoriaID, MargenEstimadoPB: p.MargenEstimadoPB}
	if p.CodigoGenerico != nil {
		s.Codigo = *p.CodigoGenerico
	}
	return s
}

// datosGenerico es el cuerpo del alta y la modificación. Los punteros
// distinguen un dato que falta; el PIN puede faltar si no hay cambios.
type datosGenerico struct {
	Nombre           *string               `json:"nombre"`
	CategoriaID      *int64                `json:"categoria_id"`
	MargenEstimadoPB *dinero.PuntosBasicos `json:"margen_estimado_pb"`
	PIN              string                `json:"pin"`
}

func (d datosGenerico) completos() bool {
	return d.Nombre != nil && d.CategoriaID != nil && d.MargenEstimadoPB != nil
}

func (d datosGenerico) datos(codigo string) servicio.DatosGenerico {
	return servicio.DatosGenerico{Codigo: codigo, Nombre: *d.Nombre, CategoriaID: *d.CategoriaID, MargenEstimadoPB: *d.MargenEstimadoPB}
}

const msjCuerpoInvalido = "Los datos enviados no son válidos."

// RutasGenericos expone los genéricos 01–09 de Configuración (RF-59), bajo
// servidor.ProtegerOrigen y sesion.Exigir. nil logger = slog.Default().
func RutasGenericos(g *servicio.Genericos, logger *slog.Logger) func(*http.ServeMux) {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/configuracion/genericos", func(w http.ResponseWriter, r *http.Request) {
			l, err := g.Listar(r.Context())
			if err != nil {
				m.responderFallo(w, r, err)
				return
			}
			out := make([]genericoSalida, 0, len(l))
			for _, p := range l {
				out = append(out, salidaGenerico(p))
			}
			servidor.ResponderJSON(w, http.StatusOK, out)
		})
		mux.HandleFunc("POST /api/configuracion/genericos", func(w http.ResponseWriter, r *http.Request) {
			var c struct {
				Codigo string `json:"codigo"`
				datosGenerico
			}
			if err := servidor.LeerJSON(w, r, &c); err != nil || !c.completos() {
				invalido(w, msjCuerpoInvalido)
				return
			}
			p, err := g.Alta(r.Context(), c.datos(c.Codigo), registro.Secreto(c.PIN))
			if err != nil {
				m.responderFallo(w, r, err)
				return
			}
			servidor.ResponderJSON(w, http.StatusCreated, salidaGenerico(p))
		})
		mux.HandleFunc("PUT /api/configuracion/genericos/{codigo}", func(w http.ResponseWriter, r *http.Request) {
			var c datosGenerico
			if err := servidor.LeerJSON(w, r, &c); err != nil || !c.completos() {
				invalido(w, msjCuerpoInvalido)
				return
			}
			codigo := r.PathValue("codigo")
			p, err := g.Modificar(r.Context(), codigo, c.datos(codigo), registro.Secreto(c.PIN))
			if err != nil {
				m.responderFallo(w, r, err)
				return
			}
			servidor.ResponderJSON(w, http.StatusOK, salidaGenerico(p))
		})
		mux.HandleFunc("POST /api/configuracion/genericos/{codigo}/baja", func(w http.ResponseWriter, r *http.Request) {
			var c struct {
				PIN string `json:"pin"`
			}
			if err := servidor.LeerJSON(w, r, &c); err != nil {
				invalido(w, msjCuerpoInvalido)
				return
			}
			m.sinCuerpo(w, r, g.Baja(r.Context(), r.PathValue("codigo"), registro.Secreto(c.PIN)))
		})
	}
}
