// Package http expone las pruebas de la impresora y del cajón desde la pantalla (RF-39):
// GET /api/impresora/estado, POST /api/impresora/prueba y POST /api/impresora/cajon. GET /api/impresora/avisos es de la
// caja: cómo quedaron sus impresos al volver la conexión (RF-47).
package http

import (
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"syscall"
	"time"

	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

type manejador struct {
	panel  *servicio.Panel
	logger *slog.Logger
}

// Rutas registra los endpoints de la impresora.
func Rutas(panel *servicio.Panel, logger *slog.Logger) func(*http.ServeMux) {
	m := &manejador{panel: panel, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/impresora/estado", m.estado)
		mux.HandleFunc("GET /api/impresora/avisos", m.avisos)
		mux.HandleFunc("POST /api/impresora/prueba", m.prueba)
		mux.HandleFunc("POST /api/impresora/cajon", m.cajon)
	}
}

func (m *manejador) estado(w http.ResponseWriter, _ *http.Request) {
	servidor.ResponderJSON(w, http.StatusOK, map[string]bool{"encontrada": m.panel.Encontrada()})
}

type avisoJSON struct {
	Estado        string `json:"estado"`
	Objeto        string `json:"objeto"`
	NumeroTicket  int64  `json:"numero_ticket"`
	DispositivoID int64  `json:"dispositivo_id"`
	Mensaje       string `json:"mensaje"`
	HaceSegundos  int64  `json:"hace_segundos"`
}

// avisos responde con los mismos datos que el mensaje "impresora" del WebSocket, solo los de la caja que pregunta.
func (m *manejador) avisos(w http.ResponseWriter, r *http.Request) {
	disp, ok := sesion.DispositivoDe(r.Context())
	if !ok {
		servidor.ResponderError(w, http.StatusUnauthorized, "sin_sesion", "Esta pantalla no está emparejada. Pedile al Dueño que la empareje.")
		return
	}
	salida := []avisoJSON{}
	for _, a := range m.panel.Avisos(disp.ID) {
		salida = append(salida, avisoJSON{Estado: a.Estado, Objeto: a.Objeto, NumeroTicket: a.NumeroTicket,
			DispositivoID: a.DispositivoID, Mensaje: a.Mensaje, HaceSegundos: int64(a.Hace / time.Second)})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string][]avisoJSON{"avisos": salida})
}

func (m *manejador) prueba(w http.ResponseWriter, r *http.Request) {
	if err := m.panel.ImprimirPrueba(r.Context()); err != nil {
		m.fallo(w, r, err, "La impresora recibió solo una parte. Revisá el papel y probá de nuevo.")
		return
	}
	servidor.ResponderJSON(w, http.StatusAccepted, map[string]bool{"enviado": true})
}

func (m *manejador) cajon(w http.ResponseWriter, r *http.Request) {
	var e struct {
		PIN      registro.Secreto `json:"pin"`
		CajonPin *int             `json:"cajon_pin"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", "Hay un dato que no es válido.")
		return
	}
	if err := m.panel.AbrirCajon(r.Context(), e.PIN, e.CajonPin); err != nil {
		m.fallo(w, r, err, "No se sabe si el cajón se abrió. Fijate antes de probar de nuevo.")
		return
	}
	servidor.ResponderJSON(w, http.StatusAccepted, map[string]bool{"enviado": true})
}

// fallo traduce el error; incierto es el mensaje cuando no se sabe si la impresora recibió todo.
func (m *manejador) fallo(w http.ResponseWriter, r *http.Request, err error, incierto string) {
	if usuarios.ResponderBloqueado(w, err) {
		return
	}
	responder := func(estado int, codigo, mensaje string) {
		servidor.ResponderError(w, estado, codigo, mensaje)
	}
	switch {
	case errors.Is(err, servicio.ErrPinCajon):
		responder(http.StatusBadRequest, "datos_invalidos", "Elegí la conexión 1 o 2 del cajón.")
	case errors.Is(err, usuarios.ErrPINRequerido):
		responder(http.StatusConflict, "pin_requerido", usuarios.ErrPINRequerido.Error())
	case errors.Is(err, usuarios.ErrFormatoPIN):
		responder(http.StatusBadRequest, "pin_formato", usuarios.ErrFormatoPIN.Error())
	case errors.Is(err, usuarios.ErrPINIncorrecto):
		responder(http.StatusForbidden, "pin_incorrecto", usuarios.ErrPINIncorrecto.Error())
	case errors.Is(err, usuarios.ErrPINSinConfigurar), errors.Is(err, usuarios.ErrSinDueno):
		responder(http.StatusConflict, "falta_dueno", "Primero configurá el PIN del Dueño.")
	case errors.Is(err, servicio.ErrPanelOcupado):
		responder(http.StatusConflict, "impresora_ocupada", "La impresora está ocupada. Esperá un momento y probá de nuevo.")
	default:
		m.logger.Warn("impresora: falló un pedido de la pantalla", "ruta", r.URL.Path, "error", err)
		switch {
		case errors.Is(err, servicio.ErrCajonSinRegistrar) && errors.Is(err, servicio.ErrIncierto):
			responder(http.StatusInternalServerError, "sin_auditar",
				"No se sabe si el cajón se abrió y no quedó registrado. Fijate y avisá al técnico.")
		case errors.Is(err, servicio.ErrCajonSinRegistrar):
			responder(http.StatusInternalServerError, "sin_auditar", "El cajón se abrió pero no quedó registrado. Avisá al técnico.")
		case errors.Is(err, servicio.ErrIncierto):
			responder(http.StatusBadGateway, "impresora_incierto", incierto)
		case errors.Is(err, fs.ErrPermission):
			responder(http.StatusServiceUnavailable, "impresora_sin_respuesta", "No hay permiso para usar la impresora. Avisá al técnico.")
		case errors.Is(err, syscall.EBUSY):
			responder(http.StatusServiceUnavailable, "impresora_sin_respuesta", "La impresora está ocupada. Cerrá los otros programas y probá de nuevo.")
		case errors.Is(err, servicio.ErrNoEnviado):
			responder(http.StatusServiceUnavailable, "impresora_sin_respuesta",
				"La impresora no respondió. Revisá que esté prendida, conectada y con papel, y probá de nuevo.")
		default:
			responder(http.StatusInternalServerError, "error_interno", "Algo falló. Probá de nuevo.")
		}
	}
}
