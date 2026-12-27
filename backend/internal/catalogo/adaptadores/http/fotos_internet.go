package http

import (
	"net/http"
	"strconv"

	"pos/backend/internal/shared/servidor"
)

// Fotos de internet para los productos sin foto (RF-12, RF-56, ADR 0135). Solo el Dueño.

type busquedaFotosSalida struct {
	Buscando    bool `json:"buscando"`
	Revisados   int  `json:"revisados"`
	Total       int  `json:"total"`
	SinConexion bool `json:"sin_conexion"`
	PorRevisar  int  `json:"por_revisar"`
	SinBuscar   int  `json:"sin_buscar"`
}

func (m *manejador) responderBusquedaFotos(w http.ResponseWriter, r *http.Request) {
	e, err := m.svc.EstadoBusquedaFotos(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, busquedaFotosSalida(e))
}

// empezarBusquedaFotos: POST /api/fotos-internet/buscar.
func (m *manejador) empezarBusquedaFotos(w http.ResponseWriter, r *http.Request) {
	if err := m.svc.EmpezarBusquedaFotos(r.Context()); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	m.responderBusquedaFotos(w, r)
}

// detenerBusquedaFotos: POST /api/fotos-internet/detener.
func (m *manejador) detenerBusquedaFotos(w http.ResponseWriter, r *http.Request) {
	m.svc.DetenerBusquedaFotos()
	m.responderBusquedaFotos(w, r)
}

type fotoPorRevisarSalida struct {
	ProductoID int64              `json:"producto_id"`
	Nombre     string             `json:"nombre"`
	Opciones   []opcionFotoSalida `json:"opciones"`
}

// fotosPorRevisar: GET /api/fotos-internet/por-revisar?limite=N.
func (m *manejador) fotosPorRevisar(w http.ResponseWriter, r *http.Request) {
	limite, _ := strconv.Atoi(r.URL.Query().Get("limite"))
	filas, err := m.svc.FotosPorRevisar(r.Context(), limite)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]fotoPorRevisarSalida, 0, len(filas))
	for _, f := range filas {
		out = append(out, fotoPorRevisarSalida{ProductoID: f.ProductoID, Nombre: f.Nombre, Opciones: salidaOpciones(f.Opciones)})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// descartarFotosSugeridas: POST /api/productos/{id}/foto/sugerida/descartar.
func (m *manejador) descartarFotosSugeridas(w http.ResponseWriter, r *http.Request) {
	id, ok := idFoto(w, r)
	if !ok {
		return
	}
	if err := m.svc.DescartarFotosSugeridas(r.Context(), id); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
