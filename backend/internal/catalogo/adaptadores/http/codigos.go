package http

import (
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// codigoEntrada es el cuerpo de POST productos/{id}/codigos.
type codigoEntrada struct {
	Codigo             string `json:"codigo"`
	UnidadesPorPack    int64  `json:"unidades_por_pack"`
	PrecioPackCentavos *int64 `json:"precio_pack_centavos"`
}

var camposCodigo = map[string]bool{"codigo": false, "unidades_por_pack": false, "precio_pack_centavos": true}

// cambioCodigoEntrada es el cuerpo de PUT codigos/{codigo} (mover y pack).
type cambioCodigoEntrada struct {
	ProductoID         int64  `json:"producto_id"`
	UnidadesPorPack    int64  `json:"unidades_por_pack"`
	PrecioPackCentavos *int64 `json:"precio_pack_centavos"`
}

var camposCambioCodigo = map[string]bool{"producto_id": false, "unidades_por_pack": false, "precio_pack_centavos": true}

func pack(unidades int64, precio *int64) dominio.DatosCodigoBarra {
	return dominio.DatosCodigoBarra{UnidadesPorPack: unidades, PrecioPackCentavos: convertir[dinero.Centavos](precio)}
}

type codigoSalida struct {
	Codigo             string `json:"codigo"`
	ProductoID         int64  `json:"producto_id"`
	UnidadesPorPack    int64  `json:"unidades_por_pack"`
	PrecioPackCentavos *int64 `json:"precio_pack_centavos"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
}

func salidaCodigo(c dominio.CodigoBarra) codigoSalida {
	return codigoSalida{c.Codigo, c.ProductoID, c.UnidadesPorPack, plano(c.PrecioPackCentavos),
		fecha(c.CreatedAt), fecha(c.UpdatedAt)}
}

func (m *manejador) agregarCodigo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e codigoEntrada
	if !leerCompleto(w, r, &e, camposCodigo) {
		return
	}
	c, err := m.svc.AgregarCodigo(r.Context(), id, e.Codigo, pack(e.UnidadesPorPack, e.PrecioPackCentavos))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, salidaCodigo(c))
}

func (m *manejador) modificarCodigo(w http.ResponseWriter, r *http.Request) {
	var e cambioCodigoEntrada
	if !leerCompleto(w, r, &e, camposCambioCodigo) {
		return
	}
	c, err := m.svc.ModificarCodigo(r.Context(), r.PathValue("codigo"), e.ProductoID,
		pack(e.UnidadesPorPack, e.PrecioPackCentavos))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaCodigo(c))
}

func (m *manejador) quitarCodigo(w http.ResponseWriter, r *http.Request) {
	m.sinCuerpo(w, r, m.svc.QuitarCodigo(r.Context(), r.PathValue("codigo")))
}
