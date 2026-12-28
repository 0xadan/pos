package http

import (
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

type rubroSalida struct {
	ID        int64   `json:"id"`
	Nombre    string  `json:"nombre"`
	Activo    bool    `json:"activo"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
	DeletedAt *string `json:"deleted_at"`
}

func salidaRubro(r dominio.Rubro) rubroSalida {
	return rubroSalida{r.ID, r.Nombre, r.Activo, fecha(r.CreatedAt), fecha(r.UpdatedAt), fechaNula(r.DeletedAt)}
}

type rubroEntrada struct {
	Nombre string `json:"nombre"`
}

var camposRubro = map[string]bool{"nombre": false}

func (m *manejador) listarRubros(w http.ResponseWriter, r *http.Request) {
	bajas, ok := booleano(w, r, "incluir_bajas")
	if !ok {
		return
	}
	rs, err := m.svc.Rubros(r.Context(), bajas)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]rubroSalida, 0, len(rs))
	for _, x := range rs {
		out = append(out, salidaRubro(x))
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejador) verRubro(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	x, err := m.svc.Rubro(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaRubro(x))
}

func (m *manejador) crearRubro(w http.ResponseWriter, r *http.Request) {
	var e rubroEntrada
	if !leerCompleto(w, r, &e, camposRubro) {
		return
	}
	x, err := m.svc.CrearRubro(r.Context(), e.Nombre)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, salidaRubro(x))
}

func (m *manejador) modificarRubro(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e rubroEntrada
	if !leerCompleto(w, r, &e, camposRubro) {
		return
	}
	x, err := m.svc.ModificarRubro(r.Context(), id, e.Nombre)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaRubro(x))
}

func (m *manejador) bajaRubro(w http.ResponseWriter, r *http.Request) {
	if id, ok := idDe(w, r); ok {
		m.sinCuerpo(w, r, m.svc.BajaRubro(r.Context(), id))
	}
}

func (m *manejador) reactivarRubro(w http.ResponseWriter, r *http.Request) {
	if id, ok := idDe(w, r); ok {
		m.sinCuerpo(w, r, m.svc.ReactivarRubro(r.Context(), id))
	}
}

type categoriaSalida struct {
	ID               int64   `json:"id"`
	RubroID          int64   `json:"rubro_id"`
	Nombre           string  `json:"nombre"`
	MargenObjetivoPB int64   `json:"margen_objetivo_pb"`
	ControlaStock    bool    `json:"controla_stock"`
	Activo           bool    `json:"activo"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
	DeletedAt        *string `json:"deleted_at"`
	// Productos activos de la categoría; solo en la lista (T-NUE-30).
	Productos *int `json:"productos,omitempty"`
}

func salidaCategoria(c dominio.Categoria) categoriaSalida {
	return categoriaSalida{c.ID, c.RubroID, c.Nombre, int64(c.MargenObjetivoPB), c.ControlaStock, c.Activo,
		fecha(c.CreatedAt), fecha(c.UpdatedAt), fechaNula(c.DeletedAt), nil}
}

type categoriaEntrada struct {
	RubroID          int64  `json:"rubro_id"`
	Nombre           string `json:"nombre"`
	MargenObjetivoPB int64  `json:"margen_objetivo_pb"`
	ControlaStock    *bool  `json:"controla_stock"`
}

func (e categoriaEntrada) datos() dominio.DatosCategoria {
	return dominio.DatosCategoria{RubroID: e.RubroID, Nombre: e.Nombre, MargenObjetivoPB: dinero.PuntosBasicos(e.MargenObjetivoPB),
		ControlaStock: e.ControlaStock}
}

var camposCategoria = map[string]bool{"rubro_id": false, "nombre": false, "margen_objetivo_pb": false}

func (m *manejador) listarCategorias(w http.ResponseWriter, r *http.Request) {
	rubro, ok := enteroParam(w, r, "rubro_id")
	if !ok {
		return
	}
	bajas, ok := booleano(w, r, "incluir_bajas")
	if !ok {
		return
	}
	cs, err := m.svc.Categorias(r.Context(), rubro, bajas)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	cuantos, err := m.svc.ProductosPorCategoria(r.Context(), cs)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]categoriaSalida, 0, len(cs))
	for _, c := range cs {
		x := salidaCategoria(c)
		n := cuantos[c.ID]
		x.Productos = &n
		out = append(out, x)
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejador) verCategoria(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	c, err := m.svc.Categoria(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaCategoria(c))
}

func (m *manejador) crearCategoria(w http.ResponseWriter, r *http.Request) {
	var e categoriaEntrada
	if !leerCompleto(w, r, &e, camposCategoria, "controla_stock") {
		return
	}
	c, err := m.svc.CrearCategoria(r.Context(), e.datos())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, salidaCategoria(c))
}

func (m *manejador) modificarCategoria(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e categoriaEntrada
	if !leerCompleto(w, r, &e, camposCategoria, "controla_stock") {
		return
	}
	c, err := m.svc.ModificarCategoria(r.Context(), id, e.datos())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaCategoria(c))
}

func (m *manejador) bajaCategoria(w http.ResponseWriter, r *http.Request) {
	if id, ok := idDe(w, r); ok {
		m.sinCuerpo(w, r, m.svc.BajaCategoria(r.Context(), id))
	}
}

func (m *manejador) reactivarCategoria(w http.ResponseWriter, r *http.Request) {
	if id, ok := idDe(w, r); ok {
		m.sinCuerpo(w, r, m.svc.ReactivarCategoria(r.Context(), id))
	}
}
