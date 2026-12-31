package http

import (
	"net/http"
	"strconv"
	"strings"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/servidor"
)

type fotoExtraSalida struct {
	ProductoID int64   `json:"producto_id"`
	Nombre     string  `json:"nombre"`
	FotoURL    *string `json:"foto_url"`
}

func aFotos(fs []servicio.FotoExtra) []fotoExtraSalida {
	out := make([]fotoExtraSalida, 0, len(fs))
	for _, f := range fs {
		out = append(out, fotoExtraSalida{ProductoID: f.ProductoID, Nombre: f.Nombre, FotoURL: f.FotoURL})
	}
	return out
}

// idsDeQuery lee "1,2,3"; vacío = ninguno.
func idsDeQuery(s string) ([]int64, bool) {
	if s == "" {
		return nil, true
	}
	var out []int64
	for _, parte := range strings.SplitN(s, ",", servicio.MaxFotosExtra+1) {
		id, err := strconv.ParseInt(parte, 10, 64)
		if err != nil || id <= 0 {
			return nil, false
		}
		out = append(out, id)
	}
	return out, true
}

func (m *manejador) publicacionVarias(w http.ResponseWriter, r *http.Request) {
	var e struct {
		OfertaIDs   []int64 `json:"oferta_ids"`
		ProductoIDs []int64 `json:"producto_ids"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.fallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
		return
	}
	p, err := m.svc.PublicacionVarias(r.Context(), e.OfertaIDs, e.ProductoIDs)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	ofertas := make([]publicacionSalida, 0, len(p.Ofertas))
	for _, o := range p.Ofertas {
		ofertas = append(ofertas, aPublicacion(o))
	}
	servidor.ResponderJSON(w, http.StatusOK, struct {
		Titulo    string              `json:"titulo"`
		Texto     string              `json:"texto"`
		Ofertas   []publicacionSalida `json:"ofertas"`
		Fotos     []fotoExtraSalida   `json:"fotos"`
		Comercio  string              `json:"comercio"`
		Direccion string              `json:"direccion"`
	}{p.Titulo, p.Texto, ofertas, aFotos(p.Fotos), p.Comercio, p.Direccion})
}

type disenoJSON struct {
	ID          int64   `json:"id"`
	Nombre      string  `json:"nombre"`
	Plantilla   string  `json:"plantilla"`
	Colores     string  `json:"colores"`
	Formato     string  `json:"formato"`
	Texto       string  `json:"texto"`
	ProductoIDs []int64 `json:"producto_ids"`
	CreatedAt   string  `json:"created_at"`
}

func aDiseno(d servicio.Diseno) disenoJSON {
	return disenoJSON{ID: d.ID, Nombre: d.Nombre, Plantilla: d.Plantilla, Colores: d.Colores, Formato: d.Formato,
		Texto: d.Texto, ProductoIDs: d.ProductoIDs, CreatedAt: db.Fecha(d.CreatedAt)}
}

func (m *manejador) listarDisenos(w http.ResponseWriter, r *http.Request) {
	ds, err := m.svc.Disenos(r.Context())
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	out := make([]disenoJSON, 0, len(ds))
	for _, d := range ds {
		out = append(out, aDiseno(d))
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"disenos": out})
}

func (m *manejador) crearDiseno(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Nombre      string  `json:"nombre"`
		Plantilla   string  `json:"plantilla"`
		Colores     string  `json:"colores"`
		Formato     string  `json:"formato"`
		Texto       string  `json:"texto"`
		ProductoIDs []int64 `json:"producto_ids"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.fallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
		return
	}
	d, err := m.svc.CrearDiseno(r.Context(), servicio.Diseno{Nombre: e.Nombre, Plantilla: e.Plantilla, Colores: e.Colores,
		Formato: e.Formato, Texto: e.Texto, ProductoIDs: e.ProductoIDs})
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, aDiseno(d))
}

func (m *manejador) bajaDiseno(w http.ResponseWriter, r *http.Request) {
	id, ok := m.id(w, r)
	if !ok {
		return
	}
	if err := m.svc.BajaDiseno(r.Context(), id); err != nil {
		m.fallo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
