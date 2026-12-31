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

// Conteo de stock (T-AND3-05, RF-97): solo desde el celular, el Dueño y los cajeros. Aplicar pide el PIN del Dueño.

type renglonConteoSalida struct {
	ProductoID int64  `json:"producto_id"`
	Nombre     string `json:"nombre"`
	Pesable    bool   `json:"pesable"`
	Contado    int64  `json:"contado_milesimas"`
	Sistema    int64  `json:"sistema_milesimas"`
	Estado     string `json:"estado"` // BIEN | CONTAR_DE_NUEVO | NO_CONTROLA
}

type conteoSalida struct {
	ID         int64  `json:"id"`
	Empezo     string `json:"empezo"`
	EmpezadoEn string `json:"empezado_en"`
	// Hasta es el último renglón que se ve: se manda al aplicar.
	Hasta     int64                 `json:"hasta"`
	Renglones []renglonConteoSalida `json:"renglones"`
}

type vistaConteoSalida struct {
	StockPrendido  bool          `json:"stock_prendido"`
	UltimoAplicado *string       `json:"ultimo_aplicado_en"`
	Conteo         *conteoSalida `json:"conteo"`
}

// RutasConteo son las del conteo de stock; las registra solo la entrada de los celulares.
func RutasConteo(c *servicio.Conteos, logger *slog.Logger) func(*http.ServeMux) {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejadorConteo{manejador: &manejador{logger: logger}, c: c}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/celular/conteo", m.ver)
		mux.HandleFunc("GET /api/celular/conteo/productos/{id}", m.producto)
		mux.HandleFunc("POST /api/celular/conteo/renglones", m.anotar)
		mux.HandleFunc("POST /api/celular/conteo/{id}/aplicar", m.aplicar)
		mux.HandleFunc("POST /api/celular/conteo/{id}/descartar", m.descartar)
	}
}

type manejadorConteo struct {
	*manejador
	c *servicio.Conteos
}

func (m *manejadorConteo) ver(w http.ResponseWriter, r *http.Request) {
	v, err := m.c.Ver(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := vistaConteoSalida{StockPrendido: v.StockPrendido}
	if !v.UltimoAplicado.IsZero() {
		out.UltimoAplicado = fechaNula(&v.UltimoAplicado)
	}
	if v.Conteo != nil {
		c := &conteoSalida{ID: v.Conteo.ID, Empezo: v.Conteo.Empezo, EmpezadoEn: fecha(v.Conteo.EmpezadoEn), Hasta: v.Hasta,
			Renglones: make([]renglonConteoSalida, 0, len(v.Renglones))}
		for _, x := range v.Renglones {
			c.Renglones = append(c.Renglones, renglonConteoSalida{ProductoID: x.ProductoID, Nombre: x.Nombre, Pesable: x.Pesable,
				Contado: int64(x.Contado), Sistema: int64(x.Sistema), Estado: string(x.Estado)})
		}
		out.Conteo = c
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejadorConteo) producto(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	p, err := m.c.Producto(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	var contado *int64
	if p.Contado != nil {
		n := int64(*p.Contado)
		contado = &n
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"producto_id": p.ProductoID, "nombre": p.Nombre, "pesable": p.Pesable,
		"sistema_milesimas": int64(p.Sistema), "contado_milesimas": contado, "contar_de_nuevo": p.DeNuevo})
}

func (m *manejadorConteo) anotar(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Clave      string `json:"clave_solicitud"`
		ConteoID   int64  `json:"conteo_id"`
		ProductoID int64  `json:"producto_id"`
		Modo       string `json:"modo"`
		Cantidad   int64  `json:"cantidad_milesimas"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.ProductoID <= 0 || e.ConteoID < 0 {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	if err := m.c.Anotar(r.Context(), servicio.PedidoConteo{Clave: e.Clave, ConteoID: e.ConteoID, ProductoID: e.ProductoID,
		Modo: dominio.ModoConteo(e.Modo), Cantidad: dinero.Milesimas(e.Cantidad)}); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	m.ver(w, r)
}

func (m *manejadorConteo) aplicar(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		Hasta int64  `json:"hasta"`
		PIN   string `json:"pin"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	n, err := m.c.Aplicar(r.Context(), id, e.Hasta, registro.Secreto(e.PIN))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"ajustes": n})
}

func (m *manejadorConteo) descartar(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		Hasta int64 `json:"hasta"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	if err := m.c.Descartar(r.Context(), id, e.Hasta); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
