// Package http expone la IA por la API JSON (plan T-PC1-07, "API"). La clave
// nunca vuelve en una respuesta ni va al registro (RNF-04). Las rutas se
// montan bajo servidor.ProtegerOrigen (ADR 0003).
package http

import (
	"errors"
	"log/slog"
	"net/http"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/usuarios"
)

// Mensajes de error de la API (plan T-PC1-07, tabla de códigos).
const (
	msjClaveInvalida  = "La clave no es válida."
	msjFaltaDueno     = "Primero configurá el PIN del Dueño."
	msjDatosInvalidos = "Los datos enviados no son válidos."
	msjErrorInterno   = "Algo falló. Probá de nuevo."
)

type manejador struct {
	svc    *servicio.Servicio
	logger *slog.Logger
}

// Rutas devuelve el registrador de las rutas de la IA (nil logger = slog.Default()).
func Rutas(svc *servicio.Servicio, logger *slog.Logger) func(*http.ServeMux) {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{svc: svc, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/ia/estado", m.estado)
		mux.HandleFunc("GET /api/ia/modelos", m.modelos)
		mux.HandleFunc("GET /api/ia/modelos/disponibles", m.modelosDisponibles)
		mux.HandleFunc("PUT /api/ia/modelos", m.cambiarModelos)
		mux.HandleFunc("PUT /api/ia/clave", m.guardarClave)
		mux.HandleFunc("POST /api/ia/clave/borrar", m.borrarClave)
		mux.HandleFunc("POST /api/ia/categorizacion/sugerir", m.sugerir)
		mux.HandleFunc("POST /api/ia/categorizacion/sugerir-filas", m.sugerirFilas)
		mux.HandleFunc("POST /api/productos/{id}/foto/quitar-fondo", m.quitarFondo)
		mux.HandleFunc("POST /api/compras/boleta/leer", m.leerBoleta)
		mux.HandleFunc("POST /api/compras/boleta/confirmar", m.confirmarBoleta)
		mux.HandleFunc("GET /api/compras/boleta/lecturas/{id}", m.lecturaBoleta)
		mux.HandleFunc("GET /api/compras/boleta/estado", m.estadoBoletas)
		mux.HandleFunc("POST /api/compras/listas/leer", m.leerLista)
		mux.HandleFunc("POST /api/compras/listas/confirmar", m.confirmarLista)
	}
}

type estadoJSON struct {
	Habilitada bool   `json:"habilitada"`
	Clave      string `json:"clave"`
	// ClaveCargadaEn: cuándo se guardó la clave; nunca la clave ni una parte.
	ClaveCargadaEn *string `json:"clave_cargada_en"`
	Modelo         string  `json:"modelo"`
	Lote           int     `json:"lote"`
	Uso            struct {
		Boletas usoJSON `json:"boletas"`
		Listas  usoJSON `json:"listas"`
		Fondos  usoJSON `json:"fondos"`
	} `json:"uso"`
}

type usoJSON struct {
	Usadas int `json:"usadas"`
	Tope   int `json:"tope"`
}

func (m *manejador) estado(w http.ResponseWriter, r *http.Request) {
	est, err := m.svc.Estado(r.Context())
	if err != nil {
		m.responderError(w, err)
		return
	}
	out := estadoJSON{Habilitada: est.Habilitada, Clave: est.Clave, Modelo: est.Modelo, Lote: est.Lote}
	if est.CargadaEn != nil {
		f := db.Fecha(*est.CargadaEn)
		out.ClaveCargadaEn = &f
	}
	out.Uso.Boletas, out.Uso.Listas, out.Uso.Fondos = usoJSON(est.Uso.Boletas), usoJSON(est.Uso.Listas), usoJSON(est.Uso.Fondos)
	servidor.ResponderJSON(w, http.StatusOK, out)
}

type pedidoClave struct {
	Clave registro.Secreto `json:"clave"`
	PIN   registro.Secreto `json:"pin"`
}

func (m *manejador) guardarClave(w http.ResponseWriter, r *http.Request) {
	var p pedidoClave
	// El error de decodificación no se registra: puede citar un campo con la clave.
	if err := servidor.LeerJSON(w, r, &p); err != nil {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
		return
	}
	if err := m.svc.GuardarClave(r.Context(), p.PIN, p.Clave, servicio.OrigenAPI); err != nil {
		m.responderError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type pedidoBorrar struct {
	PIN registro.Secreto `json:"pin"`
}

func (m *manejador) borrarClave(w http.ResponseWriter, r *http.Request) {
	var p pedidoBorrar
	if err := servidor.LeerJSON(w, r, &p); err != nil {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
		return
	}
	if err := m.svc.BorrarClave(r.Context(), p.PIN, servicio.OrigenAPI); err != nil {
		m.responderError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// responderError traduce los errores del servicio. Lo inesperado va al
// registro (los errores nunca llevan la clave) y sale como 500.
func (m *manejador) responderError(w http.ResponseWriter, err error) {
	if usuarios.ResponderBloqueado(w, err) {
		return
	}
	switch {
	case errors.Is(err, dominio.ErrClaveInvalida):
		servidor.ResponderError(w, http.StatusBadRequest, "clave_invalida", msjClaveInvalida)
	case errors.Is(err, usuarios.ErrPINRequerido):
		servidor.ResponderError(w, http.StatusConflict, "pin_requerido", usuarios.ErrPINRequerido.Error())
	case errors.Is(err, usuarios.ErrFormatoPIN):
		servidor.ResponderError(w, http.StatusBadRequest, "pin_formato", usuarios.ErrFormatoPIN.Error())
	case errors.Is(err, usuarios.ErrPINIncorrecto):
		servidor.ResponderError(w, http.StatusForbidden, "pin_incorrecto", usuarios.ErrPINIncorrecto.Error())
	case errors.Is(err, usuarios.ErrSinDueno), errors.Is(err, usuarios.ErrPINSinConfigurar):
		servidor.ResponderError(w, http.StatusConflict, "falta_dueno", msjFaltaDueno)
	default:
		m.logger.Error("ia: error interno", "error", err)
		servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", msjErrorInterno)
	}
}
