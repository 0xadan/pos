package http

import (
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/servidor"
)

type categoriaNuevaJSON struct {
	RubroID int64  `json:"rubro_id"`
	Nombre  string `json:"nombre"`
}

type itemCategorizacionJSON struct {
	ProductoID        int64               `json:"producto_id"`
	CategoriaIDActual int64               `json:"categoria_id_actual"`
	MarcaActual       *string             `json:"marca_actual"` // null = sin marca
	CategoriaID       *int64              `json:"categoria_id"`
	CategoriaNueva    *categoriaNuevaJSON `json:"categoria_nueva"`
	Marca             *string             `json:"marca"` // null = no cambia
}

type pedidoAplicarJSON struct {
	Items []itemCategorizacionJSON `json:"items"`
}

type categoriaCreadaJSON struct {
	ID      int64  `json:"id"`
	RubroID int64  `json:"rubro_id"`
	Nombre  string `json:"nombre"`
}

type rechazoJSON struct {
	ProductoID int64  `json:"producto_id"`
	Motivo     string `json:"motivo"`
	Mensaje    string `json:"mensaje"`
}

type resultadoAplicarJSON struct {
	Aplicados         []int64               `json:"aplicados"`
	CategoriasCreadas []categoriaCreadaJSON `json:"categorias_creadas"`
	Rechazados        []rechazoJSON         `json:"rechazados"`
}

// aplicarCategorizacion aplica lo confirmado de las sugerencias de la IA
// (RF-62, HU-05): de 1 a 100 ítems, sin productos repetidos.
func (m *manejador) aplicarCategorizacion(w http.ResponseWriter, r *http.Request) {
	var p pedidoAplicarJSON
	if err := servidor.LeerJSON(w, r, &p); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	items := make([]dominio.CambioCategorizacion, 0, len(p.Items))
	for _, it := range p.Items {
		c := dominio.CambioCategorizacion{
			ProductoID: it.ProductoID, CategoriaIDActual: it.CategoriaIDActual,
			CategoriaID: it.CategoriaID, Marca: it.Marca,
		}
		if it.MarcaActual != nil {
			c.MarcaActual = *it.MarcaActual
		}
		if it.CategoriaNueva != nil {
			c.CategoriaNueva = &dominio.CategoriaNueva{RubroID: it.CategoriaNueva.RubroID, Nombre: it.CategoriaNueva.Nombre}
		}
		items = append(items, c)
	}
	res, err := m.svc.AplicarCategorizacion(r.Context(), items)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := resultadoAplicarJSON{
		Aplicados:         append([]int64{}, res.Aplicados...),
		CategoriasCreadas: make([]categoriaCreadaJSON, 0, len(res.CategoriasCreadas)),
		Rechazados:        make([]rechazoJSON, 0, len(res.Rechazados)),
	}
	for _, c := range res.CategoriasCreadas {
		out.CategoriasCreadas = append(out.CategoriasCreadas, categoriaCreadaJSON{ID: c.ID, RubroID: c.RubroID, Nombre: c.Nombre})
	}
	for _, x := range res.Rechazados {
		out.Rechazados = append(out.Rechazados, rechazoJSON{ProductoID: x.ProductoID, Motivo: x.Motivo, Mensaje: x.Mensaje})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}
