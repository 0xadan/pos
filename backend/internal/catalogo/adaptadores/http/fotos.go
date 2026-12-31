package http

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/servidor"
)

const (
	mensajeIDFoto        = "El id no es válido."
	mensajeSinFoto       = "El producto no tiene foto."
	mensajeFotoCambio    = "La foto cambió mientras tanto. Volvé a abrir el producto."
	mensajeFotoNoGuardad = "No se pudo guardar la foto. Probá de nuevo."
)

type fotoSalida struct {
	FotoURL string `json:"foto_url"`
	Formato string `json:"formato"`
	Ancho   int    `json:"ancho"`
	Alto    int    `json:"alto"`
}

// RespuestaFoto arma el cuerpo de la subida (también lo usa quitar fondo).
func RespuestaFoto(productoID int64, g servicio.FotoGuardada) any {
	n := g.Nombre
	return fotoSalida{FotoURL: *dominio.URLFoto(productoID, &n), Formato: g.Formato, Ancho: g.Ancho, Alto: g.Alto}
}

func idFoto(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		servidor.ResponderError(w, http.StatusBadRequest, dominio.CodigoDatosInvalidos, mensajeIDFoto)
		return 0, false
	}
	return id, true
}

// fallaFoto traduce los errores del servicio de fotos al contrato.
func (m *manejador) fallaFoto(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, servicio.ErrSinFoto):
		servidor.ResponderError(w, http.StatusNotFound, "sin_foto", mensajeSinFoto)
	case errors.Is(err, servicio.ErrFotoCambio):
		servidor.ResponderError(w, http.StatusConflict, "foto_cambio", mensajeFotoCambio)
	case errors.Is(err, servicio.ErrFotoNoGuardada):
		m.logger.Error("catálogo: foto no guardada", "ruta", r.URL.Path, "error", err)
		servidor.ResponderError(w, http.StatusInternalServerError, "foto_no_guardada", mensajeFotoNoGuardad)
	default:
		if e, ok := errors.AsType[*dominio.Error](err); ok {
			switch e.Codigo {
			case dominio.CodigoFotoInvalida, dominio.CodigoFotoDimensiones:
				servidor.ResponderError(w, http.StatusBadRequest, e.Codigo, e.Mensaje)
				return
			case dominio.CodigoFotoMuyGrande:
				servidor.ResponderError(w, http.StatusRequestEntityTooLarge, e.Codigo, e.Mensaje)
				return
			}
		}
		m.responderFallo(w, r, err)
	}
}

func (m *manejador) subirFoto(w http.ResponseWriter, r *http.Request) {
	id, ok := idFoto(w, r)
	if !ok {
		return
	}
	cuerpo, ok := leerFoto(w, r)
	if !ok {
		return
	}
	g, err := m.svc.GuardarFoto(r.Context(), id, cuerpo)
	if err != nil {
		m.fallaFoto(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, RespuestaFoto(id, g))
}

func leerFoto(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	cuerpo, err := io.ReadAll(http.MaxBytesReader(w, r.Body, dominio.MaxBytesFoto))
	if err == nil {
		return cuerpo, true
	}
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		servidor.ResponderError(w, http.StatusRequestEntityTooLarge, dominio.CodigoFotoMuyGrande, dominio.MensajeFotoMuyGrande)
	} else {
		servidor.ResponderError(w, http.StatusBadRequest, dominio.CodigoFotoInvalida, dominio.MensajeFotoInvalida)
	}
	return nil, false
}

// subirFotoCelular: POST /api/celular/productos/{id}/foto?clave=&hora=&usuario= con la foto cruda (RF-56, RN-29). 201, o
// 200 si con esa clave ya se había guardado.
func (m *manejador) subirFotoCelular(w http.ResponseWriter, r *http.Request) {
	id, ok := idFoto(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	a := dominio.Anotacion{Clave: q.Get("clave"), ProductoID: id}
	var errHora, errUsuario error
	a.Hora, errHora = time.Parse(time.RFC3339, q.Get("hora"))
	if u := q.Get("usuario"); u != "" {
		a.UsuarioID, errUsuario = strconv.ParseInt(u, 10, 64)
	}
	if errHora != nil || errUsuario != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(plazoFotoCelular))
	cuerpo, ok := leerFoto(w, r)
	if !ok {
		return
	}
	nueva, err := m.svc.GuardarFotoCelular(r.Context(), a, cuerpo)
	if err != nil {
		m.fallaFoto(w, r, err)
		return
	}
	estado := http.StatusOK
	if nueva {
		estado = http.StatusCreated
	}
	servidor.ResponderJSON(w, estado, map[string]any{"guardada": true})
}

type volverFotoEntrada struct {
	Actual   string `json:"actual"`
	Anterior string `json:"anterior"`
}

// volverFoto: POST /api/productos/{id}/foto/volver con el ?v= de la foto que se
// ve y el de la anterior (RF-56, después de «Quitar fondo»). Solo el Dueño.
func (m *manejador) volverFoto(w http.ResponseWriter, r *http.Request) {
	id, ok := idFoto(w, r)
	if !ok {
		return
	}
	var in volverFotoEntrada
	if err := servidor.LeerJSON(w, r, &in); err != nil || in.Actual == "" || in.Anterior == "" {
		servidor.ResponderError(w, http.StatusBadRequest, dominio.CodigoDatosInvalidos, "Falta la foto anterior.")
		return
	}
	g, err := m.svc.VolverAFoto(r.Context(), id, in.Actual, in.Anterior)
	if err != nil {
		m.fallaFoto(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, RespuestaFoto(id, g))
}

func (m *manejador) verFoto(w http.ResponseWriter, r *http.Request) {
	id, ok := idFoto(w, r)
	if !ok {
		return
	}
	f, err := m.svc.LeerFoto(r.Context(), id)
	if err != nil {
		m.fallaFoto(w, r, err)
		return
	}
	etag := `"` + dominio.HashFoto(f.Nombre) + `"`
	h := w.Header()
	h.Set("Content-Type", "image/"+f.Formato)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-cache")
	h.Set("ETag", etag)
	for _, v := range strings.Split(r.Header.Get("If-None-Match"), ",") {
		if strings.TrimPrefix(strings.TrimSpace(v), "W/") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}
	h.Set("Content-Length", strconv.Itoa(len(f.Bytes)))
	_, _ = w.Write(f.Bytes)
}

func (m *manejador) quitarFoto(w http.ResponseWriter, r *http.Request) {
	id, ok := idFoto(w, r)
	if !ok {
		return
	}
	if err := m.svc.QuitarFoto(r.Context(), id); err != nil {
		m.fallaFoto(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
