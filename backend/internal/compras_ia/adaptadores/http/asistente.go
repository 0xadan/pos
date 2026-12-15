package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/servidor"
)

// Rutas del asistente IA de consultas (RF-82, RN-24, ADR 0058). Todas son del
// Dueño verificado: el Cajero no entra (shared/permisos.Vedadas) y el Dueño sin
// verificar recibe 403 del servicio, sin que se llame al proveedor.

// Mensajes de la API del asistente.
const (
	msjDuenoSinVerificar    = "Entrá como Dueño con tu PIN para usar el asistente."
	msjAsistenteDesactivado = "El asistente está desactivado. Activalo en Configuración."
	msjAsistenteOcupado     = "El asistente está respondiendo otra consulta. Esperá un momento."
	msjConsultaInvalida     = "Escribí la consulta (hasta 1000 letras)."
	msjConsultaConDocumento = "No escribas números de documento ni teléfonos en la consulta."
	msjSinConversacion      = "No encontré esa conversación."
	msjSinConsultaEnCurso   = "No hay ninguna consulta en curso."
)

type manejadorAsistente struct {
	svc    *servicio.Asistente
	logger *slog.Logger
}

// RutasAsistente devuelve el registrador de las rutas del asistente (nil logger = slog.Default()).
func RutasAsistente(svc *servicio.Asistente, logger *slog.Logger) func(*http.ServeMux) {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejadorAsistente{svc: svc, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/asistente/estado", m.estado)
		mux.HandleFunc("POST /api/asistente/mensajes", m.mensajes)
		mux.HandleFunc("POST /api/asistente/cancelar", m.cancelar)
		mux.HandleFunc("GET /api/asistente/conversaciones", m.conversaciones)
		mux.HandleFunc("GET /api/asistente/conversaciones/{id}", m.conversacion)
	}
}

type herramientaEstadoJSON struct {
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
}

type estadoAsistenteJSON struct {
	Disponible    bool                    `json:"disponible"`
	Motivo        *string                 `json:"motivo"`
	Modelo        string                  `json:"modelo"`
	CupoDiario    int                     `json:"cupo_diario"`
	UsadosHoy     int                     `json:"usados_hoy"`
	MaxPasos      int                     `json:"max_pasos"`
	PlazoSegundos int                     `json:"plazo_segundos"`
	Ocupado       bool                    `json:"ocupado"`
	Herramientas  []herramientaEstadoJSON `json:"herramientas"`
}

func (m *manejadorAsistente) estado(w http.ResponseWriter, r *http.Request) {
	est, err := m.svc.Estado(r.Context())
	if err != nil {
		m.responderError(w, err)
		return
	}
	out := estadoAsistenteJSON{
		Disponible: est.Disponible, Modelo: est.Modelo, CupoDiario: est.CupoDiario, UsadosHoy: est.UsadosHoy,
		MaxPasos: est.MaxPasos, PlazoSegundos: est.PlazoSegundos, Ocupado: est.Ocupado,
		Herramientas: make([]herramientaEstadoJSON, 0, len(est.Herramientas)),
	}
	if est.Motivo != "" {
		out.Motivo = &est.Motivo
	}
	for _, h := range est.Herramientas {
		out.Herramientas = append(out.Herramientas, herramientaEstadoJSON{Nombre: h.Nombre, Descripcion: h.Descripcion})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

type pedidoMensajeJSON struct {
	ConversacionID *int64 `json:"conversacion_id"`
	Texto          string `json:"texto"`
}

type pedidoOut struct {
	ID        int64  `json:"id"`
	Texto     string `json:"texto"`
	CreatedAt string `json:"created_at"`
}

type respuestaOut struct {
	ID        int64  `json:"id"`
	Texto     string `json:"texto"`
	Estado    string `json:"estado"`
	CreatedAt string `json:"created_at"`
}

type pasoOut struct {
	ID          int64           `json:"id"`
	Numero      int             `json:"numero"`
	Herramienta string          `json:"herramienta"`
	Argumentos  json.RawMessage `json:"argumentos"`
	Estado      string          `json:"estado"`
	Resultado   json.RawMessage `json:"resultado"`
	Filas       int             `json:"filas"`
	Recortado   bool            `json:"recortado"`
	CreatedAt   string          `json:"created_at"`
}

type cupoOut struct {
	Usados int `json:"usados"`
	Total  int `json:"total"`
}

type respuestaMensajeJSON struct {
	ConversacionID int64        `json:"conversacion_id"`
	Pedido         pedidoOut    `json:"pedido"`
	Respuesta      respuestaOut `json:"respuesta"`
	Pasos          []pasoOut    `json:"pasos"`
	Cupo           cupoOut      `json:"cupo"`
}

// crudoOJSON devuelve el JSON guardado o null si (por error) no es válido.
func crudoOJSON(s string) json.RawMessage {
	if json.Valid([]byte(s)) {
		return json.RawMessage(s)
	}
	return json.RawMessage("null")
}

func pasosOut(ps []dominio.PasoAsistente) []pasoOut {
	out := make([]pasoOut, 0, len(ps))
	for _, p := range ps {
		out = append(out, pasoOut{
			ID: p.ID, Numero: p.Numero, Herramienta: p.Herramienta, Argumentos: crudoOJSON(p.ArgumentosJSON),
			Estado: string(p.Estado), Resultado: crudoOJSON(p.ResultadoJSON), Filas: p.Filas, Recortado: p.Recortado,
			CreatedAt: db.Fecha(p.CreadoEn),
		})
	}
	return out
}

func (m *manejadorAsistente) mensajes(w http.ResponseWriter, r *http.Request) {
	var p pedidoMensajeJSON
	if err := servidor.LeerJSON(w, r, &p); err != nil {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjConsultaInvalida)
		return
	}
	res, err := m.svc.Consultar(r.Context(), servicio.PedidoConsulta{ConversacionID: p.ConversacionID, Texto: p.Texto})
	if err != nil {
		m.responderError(w, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaMensajeJSON{
		ConversacionID: res.ConversacionID,
		Pedido:         pedidoOut{ID: res.Pedido.ID, Texto: res.Pedido.Texto, CreatedAt: db.Fecha(res.Pedido.CreadoEn)},
		Respuesta: respuestaOut{ID: res.Respuesta.ID, Texto: res.Respuesta.Texto, Estado: string(res.Respuesta.Estado),
			CreatedAt: db.Fecha(res.Respuesta.CreadoEn)},
		Pasos: pasosOut(res.Pasos),
		Cupo:  cupoOut{Usados: res.Usados, Total: res.Total},
	})
}

func (m *manejadorAsistente) cancelar(w http.ResponseWriter, r *http.Request) {
	if err := m.svc.Cancelar(r.Context()); err != nil {
		m.responderError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type resumenJSON struct {
	ID              int64   `json:"id"`
	CreatedAt       string  `json:"created_at"`
	PrimeraPregunta string  `json:"primera_pregunta"`
	Mensajes        int     `json:"mensajes"`
	UltimoEstado    *string `json:"ultimo_estado"`
}

type listaConversacionesJSON struct {
	Conversaciones   []resumenJSON `json:"conversaciones"`
	SiguienteAntesDe *int64        `json:"siguiente_antes_de_id"`
}

func (m *manejadorAsistente) conversaciones(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	antes, limite := int64(0), 20
	if s := q.Get("antes_de_id"); s != "" {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil || n < 0 {
			servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
			return
		}
		antes = n
	}
	if s := q.Get("limite"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil {
			servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
			return
		}
		limite = n
	}
	lista, sig, err := m.svc.Conversaciones(r.Context(), antes, limite)
	if err != nil {
		m.responderError(w, err)
		return
	}
	out := listaConversacionesJSON{Conversaciones: make([]resumenJSON, 0, len(lista)), SiguienteAntesDe: sig}
	for _, c := range lista {
		fila := resumenJSON{ID: c.ID, CreatedAt: db.Fecha(c.CreadoEn), PrimeraPregunta: c.PrimeraPregunta, Mensajes: c.Mensajes}
		if c.UltimoEstado != "" {
			e := string(c.UltimoEstado)
			fila.UltimoEstado = &e
		}
		out.Conversaciones = append(out.Conversaciones, fila)
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

type mensajeDetalleJSON struct {
	ID        int64     `json:"id"`
	Rol       string    `json:"rol"`
	Texto     string    `json:"texto"`
	Estado    *string   `json:"estado"`
	CreatedAt string    `json:"created_at"`
	Pasos     []pasoOut `json:"pasos"`
}

type conversacionJSON struct {
	ID        int64                `json:"id"`
	CreatedAt string               `json:"created_at"`
	Mensajes  []mensajeDetalleJSON `json:"mensajes"`
}

func (m *manejadorAsistente) conversacion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		id = 0 // el servicio contesta 403 si no hay Dueño verificado y, si no, que no existe
	}
	c, err := m.svc.Conversacion(r.Context(), id)
	if err != nil {
		m.responderError(w, err)
		return
	}
	out := conversacionJSON{ID: c.ID, CreatedAt: db.Fecha(c.CreadoEn), Mensajes: make([]mensajeDetalleJSON, 0, len(c.Mensajes))}
	for _, msg := range c.Mensajes {
		fila := mensajeDetalleJSON{ID: msg.ID, Rol: string(msg.Rol), Texto: msg.Texto, CreatedAt: db.Fecha(msg.CreadoEn), Pasos: pasosOut(msg.Pasos)}
		if msg.Estado != "" {
			e := string(msg.Estado)
			fila.Estado = &e
		}
		out.Mensajes = append(out.Mensajes, fila)
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// responderError traduce los errores del servicio. Lo inesperado va al registro
// (los errores nunca llevan la clave ni el texto del pedido) y sale como 500.
func (m *manejadorAsistente) responderError(w http.ResponseWriter, err error) {
	var ce *servicio.CupoAgotadoError
	switch {
	case errors.Is(err, dominio.ErrDuenoSinVerificar):
		servidor.ResponderError(w, http.StatusForbidden, "dueno_sin_verificar", msjDuenoSinVerificar)
	case errors.Is(err, dominio.ErrTextoConDocumento):
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjConsultaConDocumento)
	case errors.Is(err, dominio.ErrTextoPedido):
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjConsultaInvalida)
	case errors.Is(err, dominio.ErrPedidoListaInvalido):
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
	case errors.Is(err, dominio.ErrConversacionNoExiste):
		servidor.ResponderError(w, http.StatusNotFound, "conversacion_no_existe", msjSinConversacion)
	case errors.Is(err, dominio.ErrAsistenteDesactivado):
		servidor.ResponderError(w, http.StatusConflict, "asistente_desactivado", msjAsistenteDesactivado)
	case errors.Is(err, dominio.ErrIADesactivada):
		servidor.ResponderError(w, http.StatusConflict, "ia_desactivada", msjIADesactivada)
	case errors.Is(err, dominio.ErrSinClave):
		servidor.ResponderError(w, http.StatusConflict, "ia_sin_clave", msjIASinClave)
	case errors.Is(err, cifrado.ErrSecretoDanado):
		servidor.ResponderError(w, http.StatusConflict, "ia_sin_clave", msjIAClaveDanada)
	case errors.Is(err, dominio.ErrAsistenteOcupado):
		servidor.ResponderError(w, http.StatusConflict, "asistente_ocupado", msjAsistenteOcupado)
	case errors.Is(err, dominio.ErrSinConsultaEnCurso):
		servidor.ResponderError(w, http.StatusConflict, "sin_consulta_en_curso", msjSinConsultaEnCurso)
	case errors.As(err, &ce):
		servidor.ResponderError(w, http.StatusTooManyRequests, "cupo_agotado",
			"Llegaste al tope de "+strconv.Itoa(ce.Total)+" consultas de hoy. Mañana se renueva.")
	default:
		m.logger.Error("asistente: error interno", "error", err)
		servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", msjErrorInterno)
	}
}
