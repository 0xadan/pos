package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/servidor"
)

const (
	mensajeSinFotoSugerida   = "No hay una foto sugerida para ese código."
	mensajeFotoSugeridaFallo = "No se pudo traer la foto sugerida. Probá de nuevo o subí una foto."
)

// fuentesEANSalida dice de qué fuente vino cada dato autocompletado ("" = sin dato).
type fuentesEANSalida struct {
	Nombre   string `json:"nombre"`
	Marca    string `json:"marca"`
	Cantidad string `json:"cantidad"`
}

// atribucionSalida es de dónde salió una foto (RF-12).
type atribucionSalida struct {
	Fuente   string `json:"fuente"`
	Licencia string `json:"licencia"`
	Enlace   string `json:"enlace"`
}

// fotoSugeridaSalida es la foto que ofrece una fuente. url es una ruta de
// este servidor (la miniatura la baja el backend): la pantalla nunca le pide
// la imagen a un tercero.
type fotoSugeridaSalida struct {
	URL string `json:"url"`
	atribucionSalida
}

// eanSalida es la respuesta de GET /api/catalogo/ean/{codigo} (RF-12).
// producto_id solo con existe_producto (si no, null); foto_sugerida es null
// si ninguna fuente trajo foto.
type eanSalida struct {
	Estado       string              `json:"estado"`
	Nombre       string              `json:"nombre"`
	Marca        string              `json:"marca"`
	Cantidad     string              `json:"cantidad"`
	Fuente       string              `json:"fuente"`
	Fuentes      fuentesEANSalida    `json:"fuentes"`
	FotoSugerida *fotoSugeridaSalida `json:"foto_sugerida"`
	DesdeCache   bool                `json:"desde_cache"`
	ProductoID   *int64              `json:"producto_id"`
}

func salidaAtribucion(a dominio.AtribucionFoto) atribucionSalida {
	return atribucionSalida{Fuente: a.Fuente, Licencia: a.Licencia, Enlace: a.Enlace}
}

// consultarEAN responde 200 con el estado para que el alta siga siempre; 400
// solo si lo pedido no es un código de barras.
func (m *manejador) consultarEAN(w http.ResponseWriter, r *http.Request) {
	codigo := r.PathValue("codigo")
	res, err := m.svc.ConsultarEAN(r.Context(), codigo)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := eanSalida{Estado: string(res.Estado), Nombre: res.Nombre, Marca: res.Marca,
		Cantidad: res.Cantidad, Fuente: res.Fuente, DesdeCache: res.DesdeCache,
		Fuentes: fuentesEANSalida{Nombre: res.FuenteNombre, Marca: res.FuenteMarca, Cantidad: res.FuenteCantidad}}
	if res.Foto != nil {
		out.FotoSugerida = &fotoSugeridaSalida{
			URL:              "/api/catalogo/ean/" + url.PathEscape(codigo) + "/foto-sugerida",
			atribucionSalida: salidaAtribucion(res.Foto.AtribucionFoto),
		}
	}
	if res.ProductoID != 0 {
		out.ProductoID = &res.ProductoID
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// fallaFotoSugerida traduce los errores de la foto sugerida al contrato.
func (m *manejador) fallaFotoSugerida(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, servicio.ErrSinFotoSugerida):
		servidor.ResponderError(w, http.StatusNotFound, "sin_foto_sugerida", mensajeSinFotoSugerida)
	case errors.Is(err, servicio.ErrFotoSugeridaNoDisponible):
		servidor.ResponderError(w, http.StatusBadGateway, "foto_sugerida_no_disponible", mensajeFotoSugeridaFallo)
	default:
		m.fallaFoto(w, r, err)
	}
}

// verFotoSugerida: GET /api/catalogo/ean/{codigo}/foto-sugerida. Devuelve la
// imagen que sugiere una fuente para ese código, bajada y revisada por el
// servidor (RF-12, ADR 0080). Solo el Dueño.
func (m *manejador) verFotoSugerida(w http.ResponseWriter, r *http.Request) {
	f, err := m.svc.FotoSugeridaEAN(r.Context(), r.PathValue("codigo"), r.URL.Query().Get("fuente"))
	if err != nil {
		m.fallaFotoSugerida(w, r, err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "image/"+f.Formato)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "private, max-age=3600")
	h.Set("Content-Length", strconv.Itoa(len(f.Bytes)))
	_, _ = w.Write(f.Bytes)
}

type usarFotoSugeridaEntrada struct {
	Codigo string `json:"codigo"`
	Fuente string `json:"fuente"` // vacía = la primera que tenga foto
}

type fotoSugeridaGuardadaSalida struct {
	fotoSalida
	Atribucion atribucionSalida `json:"atribucion"`
}

// usarFotoSugerida: POST /api/productos/{id}/foto/sugerida con {"codigo"}.
// El servidor baja la foto sugerida de ese código y la deja como foto del
// producto, con su atribución (RF-12, RF-56). Solo el Dueño.
func (m *manejador) usarFotoSugerida(w http.ResponseWriter, r *http.Request) {
	id, ok := idFoto(w, r)
	if !ok {
		return
	}
	var in usarFotoSugeridaEntrada
	cuerpo, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024))
	if err != nil || json.Unmarshal(cuerpo, &in) != nil || in.Codigo == "" {
		servidor.ResponderError(w, http.StatusBadRequest, dominio.CodigoDatosInvalidos, "Falta el código de barras.")
		return
	}
	g, a, err := m.svc.UsarFotoSugeridaEAN(r.Context(), id, in.Codigo, in.Fuente)
	if err != nil {
		m.fallaFotoSugerida(w, r, err)
		return
	}
	n := g.Nombre
	servidor.ResponderJSON(w, http.StatusOK, fotoSugeridaGuardadaSalida{
		fotoSalida: fotoSalida{FotoURL: *dominio.URLFoto(id, &n), Formato: g.Formato, Ancho: g.Ancho, Alto: g.Alto},
		Atribucion: salidaAtribucion(a),
	})
}

type opcionFotoSalida struct {
	Codigo string `json:"codigo"`
	fotoSugeridaSalida
}

// fotoSugeridaProductoSalida es la primera opción más la lista completa.
type fotoSugeridaProductoSalida struct {
	opcionFotoSalida
	Opciones []opcionFotoSalida `json:"opciones"`
}

func salidaOpciones(ops []servicio.OpcionFoto) []opcionFotoSalida {
	out := make([]opcionFotoSalida, 0, len(ops))
	for _, o := range ops {
		out = append(out, opcionFotoSalida{Codigo: o.Codigo, fotoSugeridaSalida: fotoSugeridaSalida{
			URL:              "/api/catalogo/ean/" + url.PathEscape(o.Codigo) + "/foto-sugerida?fuente=" + url.QueryEscape(o.Fuente),
			atribucionSalida: salidaAtribucion(o.AtribucionFoto)}})
	}
	return out
}

// buscarFotoSugerida: POST /api/productos/{id}/foto/sugerida/buscar. Busca en
// las fuentes la foto de un producto ya guardado (RF-12, T-NUE-28). Solo el Dueño.
func (m *manejador) buscarFotoSugerida(w http.ResponseWriter, r *http.Request) {
	id, ok := idFoto(w, r)
	if !ok {
		return
	}
	ops, err := m.svc.FotosSugeridasProducto(r.Context(), id)
	if err != nil {
		m.fallaFotoSugerida(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, fotoSugeridaProductoSalida{opcionFotoSalida: salidaOpciones(ops)[0], Opciones: salidaOpciones(ops)})
}
