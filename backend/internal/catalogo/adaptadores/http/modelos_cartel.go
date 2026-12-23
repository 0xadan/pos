package http

import (
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/servidor"
)

// Rutas de modelos de cartel de oferta del Dueño (T-DIS-14, RF-16, ADR 0078). Todas son solo del Dueño:
// shared/permisos responde 403 al Cajero antes de leer el cuerpo. Sin PIN ni auditoría, como los carteles.

type modeloCartelSalida struct {
	ID                int64    `json:"id"`
	Nombre            string   `json:"nombre"`
	AltoPx            int      `json:"alto_px"`
	Activo            bool     `json:"activo"`
	Marcas            []string `json:"marcas"`
	TieneCodigoBarras bool     `json:"tiene_codigo_barras"`
}

type modeloCartelConSVG struct {
	modeloCartelSalida
	SVG string `json:"svg"`
}

func salidaModeloCartel(m dominio.ModeloCartel) modeloCartelSalida {
	return modeloCartelSalida{m.ID, m.Nombre, m.AltoPx, m.Activo, listaNoNula(m.Marcas), m.TieneCodigoBarras}
}

func (m *manejador) listarModelosCartel(w http.ResponseWriter, r *http.Request) {
	ls, err := m.svc.ModelosCartel(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]modeloCartelSalida, 0, len(ls))
	for _, x := range ls {
		out = append(out, salidaModeloCartel(x))
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"modelos": out})
}

func (m *manejador) verModeloCartel(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	x, err := m.svc.ModeloCartel(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, modeloCartelConSVG{salidaModeloCartel(x), x.SVG})
}

func (m *manejador) validarModeloCartel(w http.ResponseWriter, r *http.Request) {
	var e svgEntrada
	if !leerJSONHasta(w, r, &e, maxCuerpoModelo, dominio.ErrModeloMuyGrande) {
		return
	}
	if e.SVG == nil {
		invalido(w, mensajeDatosInvalidos)
		return
	}
	a, err := m.svc.ValidarModeloCartel([]byte(*e.SVG))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"alto_px": a.AltoPx, "marcas": listaNoNula(a.Marcas), "tiene_codigo_barras": a.TieneCodigoBarras, "avisos": listaNoNula(a.Avisos),
	})
}

func (m *manejador) subirModeloCartel(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Nombre *string `json:"nombre"`
		SVG    *string `json:"svg"`
	}
	if !leerJSONHasta(w, r, &e, maxCuerpoModelo, dominio.ErrModeloMuyGrande) {
		return
	}
	if e.Nombre == nil || e.SVG == nil {
		invalido(w, mensajeDatosInvalidos)
		return
	}
	mod, avisos, err := m.svc.SubirModeloCartel(r.Context(), *e.Nombre, []byte(*e.SVG))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, map[string]any{"modelo": salidaModeloCartel(mod), "avisos": listaNoNula(avisos)})
}

func (m *manejador) bajaModeloCartel(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	x, err := m.svc.BajaModeloCartel(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaModeloCartel(x))
}

type pruebaCartelEntrada struct {
	SVG *string `json:"svg,omitempty"`
	PNG string  `json:"png"`
}

func (m *manejador) pruebaModeloCartel(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e pruebaCartelEntrada
	if !leerJSONHasta(w, r, &e, maxCuerpoPrueba, dominio.ErrImagenMuyGrande) {
		return
	}
	png, err := pngDe(e.PNG)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	res, err := m.svc.ImprimirPruebaCartel(r.Context(), id, png)
	m.responderPrueba(w, r, res, err)
}

// pruebaCartelFijo imprime una prueba de un modelo del sistema: la pantalla lo dibuja y manda la imagen (ADR 0082).
func (m *manejador) pruebaCartelFijo(w http.ResponseWriter, r *http.Request) {
	var e struct {
		PNG string `json:"png"`
	}
	if !leerJSONHasta(w, r, &e, maxCuerpoPrueba, dominio.ErrImagenMuyGrande) {
		return
	}
	png, err := pngDe(e.PNG)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	res, err := m.svc.ImprimirPruebaCartelFijo(r.Context(), png)
	m.responderPrueba(w, r, res, err)
}

func (m *manejador) pruebaCartelSVG(w http.ResponseWriter, r *http.Request) {
	var e pruebaCartelEntrada
	if !leerJSONHasta(w, r, &e, maxCuerpoPruebaSVG, dominio.ErrImagenMuyGrande) {
		return
	}
	if e.SVG == nil {
		invalido(w, mensajeDatosInvalidos)
		return
	}
	png, err := pngDe(e.PNG)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	res, err := m.svc.ImprimirPruebaCartelSVG(r.Context(), []byte(*e.SVG), png)
	m.responderPrueba(w, r, res, err)
}
