package http

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/servidor"
)

// Mensajes de quitar fondo (plan T-PC5-04, contrato de la API).
const (
	msjIdInvalido    = "El id no es válido."
	msjNoExiste      = "Eso no existe."
	msjSinFoto       = "Primero cargá una foto."
	msjFotoCambio    = "La foto cambió mientras se quitaba el fondo. Probá de nuevo."
	msjQuitandoFondo = "Ya se está quitando el fondo de esta foto."
	msjYaSinFondo    = "Esta foto ya no tiene fondo."
	msjTopeFondo     = "Llegaste al tope de fondos quitados de hoy. Probá mañana."
)

type fotoGuardadaJSON struct {
	FotoURL string `json:"foto_url"`
	Formato string `json:"formato"`
	Ancho   int    `json:"ancho"`
	Alto    int    `json:"alto"`
}

// quitarFondo: POST /api/productos/{id}/foto/quitar-fondo (RF-56).
func (m *manejador) quitarFondo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjIdInvalido)
		return
	}
	g, err := m.svc.QuitarFondo(r.Context(), id)
	if err != nil {
		m.responderErrorFondo(w, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, fotoGuardadaJSON{
		FotoURL: fotoURL(id, g.Nombre), Formato: g.Formato, Ancho: g.Ancho, Alto: g.Alto,
	})
}

// fotoURL arma la URL con la versión (el hash del nombre p<id>-<hash>.<ext>).
func fotoURL(id int64, nombre string) string {
	v := nombre
	if i := strings.IndexByte(v, '-'); i >= 0 {
		v = v[i+1:]
	}
	if i := strings.IndexByte(v, '.'); i >= 0 {
		v = v[:i]
	}
	return fmt.Sprintf("/api/productos/%d/foto?v=%s", id, v)
}

func (m *manejador) responderErrorFondo(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, dominio.ErrProductoNoExiste):
		servidor.ResponderError(w, http.StatusNotFound, "no_existe", msjNoExiste)
	case errors.Is(err, dominio.ErrSinFoto):
		servidor.ResponderError(w, http.StatusConflict, "sin_foto", msjSinFoto)
	case errors.Is(err, dominio.ErrFotoCambio):
		servidor.ResponderError(w, http.StatusConflict, "foto_cambio", msjFotoCambio)
	case errors.Is(err, dominio.ErrQuitandoFondo):
		servidor.ResponderError(w, http.StatusConflict, "quitando_fondo", msjQuitandoFondo)
	case errors.Is(err, dominio.ErrTopeQuitarFondo):
		servidor.ResponderError(w, http.StatusTooManyRequests, "tope_quitar_fondo", msjTopeFondo)
	case errors.Is(err, dominio.ErrYaSinFondo):
		servidor.ResponderError(w, http.StatusConflict, "ya_sin_fondo", msjYaSinFondo)
	default:
		m.responderErrorSugerir(w, err)
	}
}
