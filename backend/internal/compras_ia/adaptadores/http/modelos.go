package http

import (
	"errors"
	"net/http"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/usuarios"
)

// Elección del modelo de la IA (T-NUE-156).

type modelosJSON struct {
	Texto  string `json:"modelo_texto"`
	Imagen string `json:"modelo_imagen"`
}

type vigentesJSON struct {
	modelosJSON
	Fabrica modelosJSON `json:"fabrica"`
}

func (m *manejador) responderModelos(w http.ResponseWriter) {
	v, f := m.svc.Modelos()
	servidor.ResponderJSON(w, http.StatusOK, vigentesJSON{
		modelosJSON: modelosJSON{v.Texto, v.Imagen}, Fabrica: modelosJSON{f.Texto, f.Imagen},
	})
}

func (m *manejador) modelos(w http.ResponseWriter, _ *http.Request) { m.responderModelos(w) }

type disponibleJSON struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}

type disponiblesJSON struct {
	Texto  []disponibleJSON `json:"texto"`
	Imagen []disponibleJSON `json:"imagen"`
}

func (m *manejador) modelosDisponibles(w http.ResponseWriter, r *http.Request) {
	lista, err := m.svc.ModelosDisponibles(r.Context())
	if err != nil {
		m.responderErrorModelos(w, err)
		return
	}
	out := disponiblesJSON{Texto: []disponibleJSON{}, Imagen: []disponibleJSON{}}
	for _, x := range lista {
		d := disponibleJSON{ID: x.ID, Nombre: x.Nombre}
		if x.Texto {
			out.Texto = append(out.Texto, d)
		}
		if x.Imagen {
			out.Imagen = append(out.Imagen, d)
		}
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

type pedidoModelos struct {
	Texto  *string          `json:"modelo_texto"`
	Imagen *string          `json:"modelo_imagen"`
	PIN    registro.Secreto `json:"pin"`
}

func (m *manejador) cambiarModelos(w http.ResponseWriter, r *http.Request) {
	var p pedidoModelos
	if err := servidor.LeerJSON(w, r, &p); err != nil || (p.Texto == nil && p.Imagen == nil) {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
		return
	}
	if _, err := m.svc.CambiarModelos(r.Context(), p.PIN, servicio.CambioModelos{Texto: p.Texto, Imagen: p.Imagen}); err != nil {
		m.responderErrorModelos(w, err)
		return
	}
	m.responderModelos(w)
}

// responderErrorModelos traduce los errores de listar y cambiar el modelo; el resto va a responderError.
func (m *manejador) responderErrorModelos(w http.ResponseWriter, err error) {
	if usuarios.ResponderBloqueado(w, err) {
		return
	}
	var em *servicio.ErrorModelo
	probando := errors.As(err, &em)
	imagen := probando && em.Imagen
	que := "de texto"
	if imagen {
		que = "de imágenes"
	}
	sinCambio := func(msj, alProbar string) string {
		if probando {
			return alProbar
		}
		return msj
	}
	switch {
	case errors.Is(err, dominio.ErrModeloInvalido):
		servidor.ResponderError(w, http.StatusBadRequest, "modelo_invalido", "Ese nombre de modelo no es válido.")
	case errors.Is(err, dominio.ErrModeloNoExiste):
		servidor.ResponderError(w, http.StatusUnprocessableEntity, "modelo_no_existe", "El modelo "+que+" no existe. No se cambió nada.")
	case errors.Is(err, dominio.ErrModeloNoSirve):
		servidor.ResponderError(w, http.StatusUnprocessableEntity, "modelo_no_sirve", "Ese modelo "+que+" no sirve para el sistema. No se cambió nada.")
	case errors.Is(err, dominio.ErrModeloSinCupo):
		servidor.ResponderError(w, http.StatusServiceUnavailable, "modelo_sin_cupo", "Google no acepta más pedidos por ahora. No se cambió nada; probá más tarde.")
	case errors.Is(err, dominio.ErrModeloOcupado):
		servidor.ResponderError(w, http.StatusConflict, "modelo_ocupado", "Ya se está probando un modelo. Esperá que termine.")
	case errors.Is(err, dominio.ErrIADesactivada):
		servidor.ResponderError(w, http.StatusConflict, "ia_desactivada", msjIADesactivada)
	case errors.Is(err, dominio.ErrSinClave):
		servidor.ResponderError(w, http.StatusConflict, "ia_sin_clave", msjIASinClave)
	case errors.Is(err, cifrado.ErrSecretoDanado):
		servidor.ResponderError(w, http.StatusConflict, "ia_sin_clave", msjIAClaveDanada)
	case errors.Is(err, dominio.ErrLLMClaveRechazada):
		servidor.ResponderError(w, http.StatusBadGateway, "ia_clave_rechazada", msjIAClaveRechazada)
	case errors.Is(err, dominio.ErrLLMNoDisponible):
		servidor.ResponderError(w, http.StatusServiceUnavailable, "ia_no_disponible",
			sinCambio(msjIANoDisponible, "Sin conexión con la IA no se puede probar el modelo. No se cambió nada."))
	case errors.Is(err, dominio.ErrLLMRespuestaInvalida):
		servidor.ResponderError(w, http.StatusBadGateway, "ia_respuesta_invalida",
			sinCambio(msjIARespInvalida, "No se pudo probar el modelo. No se cambió nada."))
	default:
		m.responderError(w, err)
	}
}
