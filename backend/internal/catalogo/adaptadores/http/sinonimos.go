package http

import (
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/servidor"
)

// Sinónimos de búsqueda (RF-87, T-PC5-11). Solo el Dueño (rutas vedadas al Cajero).

type sinonimoSalida struct {
	ID              int64   `json:"id"`
	Termino         string  `json:"termino"`
	Tipo            string  `json:"tipo"`
	Equivalente     *string `json:"equivalente"`
	CategoriaID     *int64  `json:"categoria_id"`
	CategoriaNombre *string `json:"categoria_nombre"`
	AmbosSentidos   bool    `json:"ambos_sentidos"`
	Activo          bool    `json:"activo"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

func salidaSinonimo(x dominio.Sinonimo) sinonimoSalida {
	s := sinonimoSalida{ID: x.ID, Termino: x.Termino, Tipo: string(x.Tipo), AmbosSentidos: x.AmbosSentidos,
		Activo: x.Activo, CreatedAt: fecha(x.CreatedAt), UpdatedAt: fecha(x.UpdatedAt)}
	if x.Tipo == dominio.SinonimoPalabra {
		s.Equivalente = &x.Equivalente
	} else {
		s.CategoriaID, s.CategoriaNombre = &x.CategoriaID, &x.CategoriaNombre
	}
	return s
}

type sinonimoEntrada struct {
	Termino       string  `json:"termino"`
	Tipo          string  `json:"tipo"`
	Equivalente   *string `json:"equivalente"`
	CategoriaID   *int64  `json:"categoria_id"`
	AmbosSentidos bool    `json:"ambos_sentidos"`
}

var camposSinonimo = map[string]bool{"termino": false, "tipo": false, "equivalente": true, "categoria_id": true, "ambos_sentidos": false}

func (m *manejador) listarSinonimos(w http.ResponseWriter, r *http.Request) {
	activos, ok := booleano(w, r, "solo_activos")
	if !ok {
		return
	}
	xs, err := m.svc.Sinonimos(r.Context(), activos)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]sinonimoSalida, 0, len(xs))
	for _, x := range xs {
		out = append(out, salidaSinonimo(x))
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejador) crearSinonimo(w http.ResponseWriter, r *http.Request) {
	var e sinonimoEntrada
	if !leerCompleto(w, r, &e, camposSinonimo) {
		return
	}
	d := dominio.DatosSinonimo{Termino: e.Termino, Tipo: dominio.TipoSinonimo(e.Tipo), AmbosSentidos: e.AmbosSentidos}
	if e.Equivalente != nil {
		d.Equivalente = *e.Equivalente
	}
	if e.CategoriaID != nil {
		d.CategoriaID = *e.CategoriaID
	}
	x, err := m.svc.CrearSinonimo(r.Context(), d)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, salidaSinonimo(x))
}

func (m *manejador) fijarSinonimo(activo bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDe(w, r)
		if !ok {
			return
		}
		x, err := m.svc.FijarSinonimoActivo(r.Context(), id, activo)
		if err != nil {
			m.responderFallo(w, r, err)
			return
		}
		servidor.ResponderJSON(w, http.StatusOK, salidaSinonimo(x))
	}
}

// quitarSinonimo: DELETE /api/sinonimos/{id} (baja lógica).
func (m *manejador) quitarSinonimo(w http.ResponseWriter, r *http.Request) {
	if id, ok := idDe(w, r); ok {
		m.sinCuerpo(w, r, m.svc.QuitarSinonimo(r.Context(), id))
	}
}
