package http

import (
	"errors"
	"io"
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/servidor"
)

// API de «Se acabó» (T-NUE-136, RF-18, RF-30, CP-87). La usan el Cajero y el Dueño, sin PIN.

// anotadoSalida es quién anotó el producto y cuándo.
type anotadoSalida struct {
	AnotadoEn     string `json:"anotado_en"`
	UsuarioID     int64  `json:"usuario_id"`
	UsuarioNombre string `json:"usuario_nombre"`
	// Nivel: ACABADO («Se acabó») o POCO («Queda poco»).
	Nivel string `json:"nivel"`
}

type faltanteSalida struct {
	ProductoID     int64  `json:"producto_id"`
	ProductoNombre string `json:"producto_nombre"`
	anotadoSalida
}

func salidaAnotado(f dominio.Faltante) anotadoSalida {
	return anotadoSalida{AnotadoEn: fecha(f.AnotadoEn), UsuarioID: f.UsuarioID, UsuarioNombre: f.UsuarioNombre, Nivel: string(f.Nivel)}
}

// listarFaltantes: GET /api/faltantes, los anotados vigentes (la búsqueda los pide aparte, RNF-01).
func (m *manejador) listarFaltantes(w http.ResponseWriter, r *http.Request) {
	fs, err := m.svc.Faltantes(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]faltanteSalida, 0, len(fs))
	for _, f := range fs {
		out = append(out, faltanteSalida{f.ProductoID, f.ProductoNombre, salidaAnotado(f)})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// anotarFaltante: POST /api/productos/{id}/faltante con {nivel} opcional (sin él, «Se acabó»); 201 si es nueva y 200 si ya estaba anotado.
func (m *manejador) anotarFaltante(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	e := struct {
		Nivel string `json:"nivel"`
	}{Nivel: string(dominio.NivelAcabado)}
	if err := servidor.LeerJSON(w, r, &e); err != nil && !errors.Is(err, io.EOF) {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	f, nueva, err := m.svc.AnotarFaltante(r.Context(), id, dominio.NivelFaltante(e.Nivel))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusOK
	if nueva {
		estado = http.StatusCreated
	}
	servidor.ResponderJSON(w, estado, faltanteSalida{f.ProductoID, f.ProductoNombre, salidaAnotado(f)})
}

// quitarFaltante: DELETE /api/productos/{id}/faltante; repetirlo también da 204.
func (m *manejador) quitarFaltante(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	if err := m.svc.QuitarFaltante(r.Context(), id); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
