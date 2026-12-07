package http

import (
	"net/http"

	"pos/backend/internal/shared/servidor"
)

// eanSalida es la respuesta de GET /api/catalogo/ean/{codigo} (RF-12).
// producto_id solo con existe_producto (si no, null).
type eanSalida struct {
	Estado     string `json:"estado"`
	Nombre     string `json:"nombre"`
	Marca      string `json:"marca"`
	Cantidad   string `json:"cantidad"`
	Fuente     string `json:"fuente"`
	DesdeCache bool   `json:"desde_cache"`
	ProductoID *int64 `json:"producto_id"`
}

// consultarEAN responde 200 con el estado para que el alta siga siempre; 400
// solo si lo pedido no es un código de barras.
func (m *manejador) consultarEAN(w http.ResponseWriter, r *http.Request) {
	res, err := m.svc.ConsultarEAN(r.Context(), r.PathValue("codigo"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := eanSalida{Estado: string(res.Estado), Nombre: res.Nombre, Marca: res.Marca,
		Cantidad: res.Cantidad, Fuente: res.Fuente, DesdeCache: res.DesdeCache}
	if res.ProductoID != 0 {
		out.ProductoID = &res.ProductoID
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}
