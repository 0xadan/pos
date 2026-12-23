package http

import (
	"net/http"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/servidor"
)

// Modelos de cartel del sistema (RF-16, ADR 0082): eliminarlos, volver a ponerlos y elegir el que se usa siempre.
// Solo el Dueño (shared/permisos). Todas las rutas devuelven cómo quedó la lista entera.

type modeloFijoSalida struct {
	Clave           string `json:"clave"`
	Activo          bool   `json:"activo"`
	SePuedeEliminar bool   `json:"se_puede_eliminar"`
}

func (m *manejador) responderModelosFijos(w http.ResponseWriter, r *http.Request, e servicio.EstadoModelosFijos, err error) {
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	ms := make([]modeloFijoSalida, 0, len(e.Modelos))
	for _, x := range e.Modelos {
		ms = append(ms, modeloFijoSalida{x.Clave, x.Activo, x.SePuedeEliminar})
	}
	var pred *string
	if e.Predeterminado != "" {
		pred = &e.Predeterminado
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"modelos": ms, "predeterminado": pred})
}

func (m *manejador) modelosFijos(w http.ResponseWriter, r *http.Request) {
	e, err := m.svc.ModelosFijos(r.Context())
	m.responderModelosFijos(w, r, e, err)
}

func (m *manejador) eliminarModeloFijo(w http.ResponseWriter, r *http.Request) {
	e, err := m.svc.EliminarModeloFijo(r.Context(), r.PathValue("clave"))
	m.responderModelosFijos(w, r, e, err)
}

func (m *manejador) restaurarModeloFijo(w http.ResponseWriter, r *http.Request) {
	e, err := m.svc.RestaurarModeloFijo(r.Context(), r.PathValue("clave"))
	m.responderModelosFijos(w, r, e, err)
}

func (m *manejador) predeterminarModeloCartel(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Clave *string `json:"clave"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.fallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
		return
	}
	clave := ""
	if e.Clave != nil {
		clave = *e.Clave
	}
	s, err := m.svc.PredeterminarModeloCartel(r.Context(), clave)
	m.responderModelosFijos(w, r, s, err)
}
