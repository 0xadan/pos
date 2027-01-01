// Package http expone la API del backup en Drive (RF-25).
//
// Contrato (JSON, bajo servidor.ProtegerOrigen y sesion.Exigir; nunca devuelve secretos):
//
//	GET  /api/backups/drive               200 {"estado","tiene_cliente","espacio_usado_bytes":null|n,"conexion":null|{"codigo_usuario","url_verificacion","vence_en"}}
//	POST /api/backups/drive/conectar      {pin, client_id?, client_secret?} 202 {"codigo_usuario","url_verificacion","vence_en"}
//	POST /api/backups/drive/conectar/cancelar  204 (operando un Cajero: {pin}, como conectar; y en el GET de arriba
//	                                          "conexion" trae solo "vence_en", con el código y la dirección vacíos)
//	POST /api/backups/drive/desconectar   {pin} 204
//	POST /api/backups                     {pin} 202 {"id","sube_a_drive"} (copia a mano)
//	GET  /api/backups?limite=10           200 {"backups":[{"id","origen","turno_id","estado","archivo","en_disco","tamano_bytes","creado_en","cajero_nombre":null|"…","subida":null|{"estado","ultimo_error","intentos","proximo_intento","subido_en","progreso_pb"}}]}
//	POST /api/backups/{id}/reintentar     204
//	GET  /api/backups/frase               200 {"cargada","cargada_en":null|"…Z"}
//	POST /api/backups/frase               {pin, frase, confirmacion} 204 (carga o cambia)
//	POST /api/backups/prueba-restauracion {pin} 204 (el Duenio dice que ya probo restaurar; apaga el aviso 30 dias)
//
//	Errores {"error":{"codigo","mensaje"}}: 400 datos_invalidos | pin_formato,
//	frase_vacia | frases_distintas | frase_invalida, 403 pin_incorrecto, 404 no_existe, 409 no_reintentable.
package http

import (
	"errors"
	"fmt"
	"log/slog"
	stdhttp "net/http"
	"strconv"
	"time"

	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/backups/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

type manejador struct {
	s      *servicio.Servicio
	logger *slog.Logger
}

// Rutas registra los endpoints (nil logger = slog.Default()).
func Rutas(s *servicio.Servicio, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{s: s, logger: logger}
	return func(mux *stdhttp.ServeMux) {
		mux.HandleFunc("GET /api/backups/drive", m.estado)
		mux.HandleFunc("POST /api/backups/drive/conectar", m.conectar)
		mux.HandleFunc("POST /api/backups/drive/conectar/cancelar", m.cancelar)
		mux.HandleFunc("POST /api/backups/drive/desconectar", m.desconectar)
		mux.HandleFunc("GET /api/backups", m.listar)
		mux.HandleFunc("POST /api/backups", m.copiarAhora)
		mux.HandleFunc("POST /api/backups/{id}/reintentar", m.reintentar)
		mux.HandleFunc("GET /api/backups/frase", m.estadoFrase)
		mux.HandleFunc("POST /api/backups/frase", m.cargarFrase)
		mux.HandleFunc("POST /api/backups/prueba-restauracion", m.pruebaRestauracion)
	}
}

type conexionJSON struct {
	Codigo string `json:"codigo_usuario"`
	URL    string `json:"url_verificacion"`
	Vence  string `json:"vence_en"`
}

func aJSON(c servicio.ConexionEnCurso) conexionJSON {
	return conexionJSON{Codigo: c.CodigoUsuario, URL: c.URLVerificacion, Vence: db.Fecha(c.VenceEn)}
}

func (m *manejador) estado(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	e, err := m.s.Estado(r.Context())
	if err != nil {
		m.fallo(w, err)
		return
	}
	out := struct {
		Estado       string        `json:"estado"`
		TieneCliente bool          `json:"tiene_cliente"`
		Conexion     *conexionJSON `json:"conexion"`
		Espacio      *int64        `json:"espacio_usado_bytes"`
	}{Estado: e.Estado, TieneCliente: e.TieneCliente, Espacio: e.EspacioUsado}
	if e.Conexion != nil {
		c := aJSON(*e.Conexion)
		if operaCajero(r) { // F-036: se sabe que hay una en curso, sin el código ni la dirección
			c.Codigo, c.URL = "", ""
		}
		out.Conexion = &c
	}
	servidor.ResponderJSON(w, stdhttp.StatusOK, out)
}

func (m *manejador) conectar(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	var in struct {
		PIN          string `json:"pin"`
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
	}
	if err := servidor.LeerJSON(w, r, &in); err != nil {
		datosInvalidos(w)
		return
	}
	var cli *dominio.ClienteOAuth
	if in.ClientID != "" || in.ClientSecret != "" {
		cli = &dominio.ClienteOAuth{ClientID: in.ClientID, ClientSecret: registro.Secreto(in.ClientSecret)}
	}
	c, err := m.s.Conectar(r.Context(), registro.Secreto(in.PIN), cli)
	if err != nil {
		m.fallo(w, err)
		return
	}
	servidor.ResponderJSON(w, stdhttp.StatusAccepted, aJSON(c))
}

func operaCajero(r *stdhttp.Request) bool {
	op, ok := operador.De(r.Context())
	return ok && op.Rol == operador.RolCajero
}

// cancelar descarta la conexión en curso. Con un Cajero operando pide {pin}, como conectar (F-036).
func (m *manejador) cancelar(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if operaCajero(r) {
		var in struct {
			PIN string `json:"pin"`
		}
		if r.ContentLength != 0 {
			if err := servidor.LeerJSON(w, r, &in); err != nil {
				datosInvalidos(w)
				return
			}
		}
		if err := m.s.CancelarConPIN(r.Context(), registro.Secreto(in.PIN)); err != nil {
			m.fallo(w, err)
			return
		}
	} else {
		m.s.Cancelar()
	}
	w.WriteHeader(stdhttp.StatusNoContent)
}

func (m *manejador) desconectar(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	var in struct {
		PIN string `json:"pin"`
	}
	if err := servidor.LeerJSON(w, r, &in); err != nil {
		datosInvalidos(w)
		return
	}
	if err := m.s.Desconectar(r.Context(), registro.Secreto(in.PIN)); err != nil {
		m.fallo(w, err)
		return
	}
	w.WriteHeader(stdhttp.StatusNoContent)
}

type subidaJSON struct {
	Estado         string  `json:"estado"`
	UltimoError    string  `json:"ultimo_error"`
	Intentos       int     `json:"intentos"`
	ProximoIntento *string `json:"proximo_intento"`
	SubidoEn       *string `json:"subido_en"`
	ProgresoPB     *int    `json:"progreso_pb"` // null si no está subiendo en este momento
}

type backupJSON struct {
	ID      int64       `json:"id"`
	TurnoID *int64      `json:"turno_id"` // null en una copia a mano
	Origen  string      `json:"origen"`
	Estado  string      `json:"estado"`
	Archivo string      `json:"archivo"`
	EnDisco bool        `json:"en_disco"` // false: el archivo ya no está en la PC (o la copia no se hizo)
	Tamano  int64       `json:"tamano_bytes"`
	Error   string      `json:"error"`
	Creado  string      `json:"creado_en"`
	Subida  *subidaJSON `json:"subida"`
	Cajero  *string     `json:"cajero_nombre"`
}

func fecha(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := db.Fecha(*t)
	return &s
}

func (m *manejador) listar(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	limite := 0
	if v := r.URL.Query().Get("limite"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			datosInvalidos(w)
			return
		}
		limite = n
	}
	lista, err := m.s.Listar(r.Context(), limite)
	if err != nil {
		m.fallo(w, err)
		return
	}
	out := make([]backupJSON, 0, len(lista))
	for _, b := range lista {
		j := backupJSON{ID: b.ID, Origen: b.Origen, Estado: b.Estado, Archivo: b.Archivo, EnDisco: m.s.EnDisco(b),
			Tamano: b.TamanoBytes, Error: b.Error, Creado: db.Fecha(b.CreadoEn)}
		if !b.SinTurno() {
			j.TurnoID = &b.TurnoID
		}
		if b.CajeroNombre != "" {
			j.Cajero = &b.CajeroNombre
		}
		if b.Subida != nil {
			j.Subida = &subidaJSON{Estado: string(b.Subida.Estado), UltimoError: b.Subida.UltimoError,
				Intentos: b.Subida.Intentos, ProximoIntento: fecha(b.Subida.ProximoIntento), SubidoEn: fecha(b.Subida.SubidoEn)}
			if pb, ok := m.s.Progreso(b.ID); ok {
				j.Subida.ProgresoPB = &pb
			}
		}
		out = append(out, j)
	}
	servidor.ResponderJSON(w, stdhttp.StatusOK, map[string]any{"backups": out})
}

func (m *manejador) reintentar(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		datosInvalidos(w)
		return
	}
	if err := m.s.Reintentar(r.Context(), id); err != nil {
		m.fallo(w, err)
		return
	}
	w.WriteHeader(stdhttp.StatusNoContent)
}

func (m *manejador) estadoFrase(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	e, err := m.s.EstadoFrase(r.Context())
	if err != nil {
		m.fallo(w, err)
		return
	}
	servidor.ResponderJSON(w, stdhttp.StatusOK, struct {
		Cargada   bool    `json:"cargada"`
		CargadaEn *string `json:"cargada_en"`
	}{e.Cargada, fecha(e.CargadaEn)})
}

func (m *manejador) cargarFrase(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	var in struct {
		PIN          string `json:"pin"`
		Frase        string `json:"frase"`
		Confirmacion string `json:"confirmacion"`
	}
	if err := servidor.LeerJSON(w, r, &in); err != nil {
		datosInvalidos(w)
		return
	}
	if err := m.s.CargarFrase(r.Context(), registro.Secreto(in.PIN), registro.Secreto(in.Frase), registro.Secreto(in.Confirmacion)); err != nil {
		m.fallo(w, err)
		return
	}
	w.WriteHeader(stdhttp.StatusNoContent)
}

func (m *manejador) pruebaRestauracion(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	var in struct {
		PIN string `json:"pin"`
	}
	if err := servidor.LeerJSON(w, r, &in); err != nil {
		datosInvalidos(w)
		return
	}
	if err := m.s.AnotarRestauracionProbada(r.Context(), registro.Secreto(in.PIN)); err != nil {
		m.fallo(w, err)
		return
	}
	w.WriteHeader(stdhttp.StatusNoContent)
}

func datosInvalidos(w stdhttp.ResponseWriter) {
	servidor.ResponderError(w, stdhttp.StatusBadRequest, "datos_invalidos", "Revisá los datos.")
}

// fallo traduce un error del servicio. Los mensajes son cortos y nunca llevan
// el texto de un error de Google (puede traer secretos).
func (m *manejador) fallo(w stdhttp.ResponseWriter, err error) {
	if usuarios.ResponderBloqueado(w, err) {
		return
	}
	var lim dominio.ErrLimite
	if e, ok := usuarios.TraducirErrorPIN(err); ok {
		servidor.ResponderError(w, e.Estado, e.Codigo, e.Mensaje)
		return
	}
	switch {
	case errors.Is(err, servicio.ErrFaltaFrase):
		servidor.ResponderError(w, stdhttp.StatusConflict, "falta_frase",
			"Primero cargá la contraseña de las copias en Configuración, Copias de seguridad.")
	case errors.Is(err, servicio.ErrCopiaEnCurso):
		servidor.ResponderError(w, stdhttp.StatusConflict, "copia_en_curso", "Ya se está haciendo una copia. Esperá un momento.")
	case errors.Is(err, servicio.ErrCopiaFallida):
		m.logger.Error("backups: no se pudo hacer la copia a mano", "error", err)
		servidor.ResponderError(w, stdhttp.StatusInternalServerError, "copia_fallida",
			"No se pudo hacer la copia. Fijate que haya lugar en el disco y probá de nuevo.")
	case errors.Is(err, dominio.ErrFraseVacia):
		servidor.ResponderError(w, stdhttp.StatusBadRequest, "frase_vacia", "Escribí la frase.")
	case errors.Is(err, dominio.ErrFrasesDistintas):
		servidor.ResponderError(w, stdhttp.StatusBadRequest, "frases_distintas", "Las dos frases no coinciden.")
	case errors.Is(err, dominio.ErrFraseInvalida):
		servidor.ResponderError(w, stdhttp.StatusBadRequest, "frase_invalida",
			"La frase no puede empezar ni terminar con espacios, llevar saltos de línea o tabulaciones, ni pasar los 200 caracteres.")
	case errors.Is(err, servicio.ErrSinCliente):
		servidor.ResponderError(w, stdhttp.StatusBadRequest, "datos_invalidos", "Pegá el client_id y el client_secret de Google.")
	case errors.Is(err, servicio.ErrNoExiste):
		servidor.ResponderError(w, stdhttp.StatusNotFound, "no_existe", "Ese backup no existe.")
	case errors.Is(err, servicio.ErrNoReintentable):
		servidor.ResponderError(w, stdhttp.StatusConflict, "no_reintentable", "Ese backup no se puede reintentar.")
	case errors.Is(err, servicio.ErrSinDispositivo), errors.Is(err, sesion.ErrSinSesion):
		servidor.ResponderError(w, stdhttp.StatusUnauthorized, "sin_sesion", "Hay que iniciar sesión.")
	case errors.Is(err, dominio.ErrSinRed):
		servidor.ResponderError(w, stdhttp.StatusServiceUnavailable, "sin_internet", "No hay internet. Probá de nuevo.")
	case errors.As(err, &lim):
		servidor.ResponderError(w, stdhttp.StatusTooManyRequests, "limite", "Google pide esperar un rato. Probá más tarde.")
	case errors.Is(err, dominio.ErrRechazado), errors.Is(err, dominio.ErrNoAutorizado):
		servidor.ResponderError(w, stdhttp.StatusBadRequest, "cliente_rechazado", "Google no aceptó esos datos. Revisalos.")
	case errors.Is(err, dominio.ErrServidor):
		servidor.ResponderError(w, stdhttp.StatusBadGateway, "google_no_responde", "Google no responde. Probá más tarde.")
	default:
		m.logger.Error("backups: error interno en la API", "motivo", motivo(err))
		servidor.ResponderError(w, stdhttp.StatusInternalServerError, "error_interno", "Algo falló. Probá de nuevo.")
	}
}

// motivo es un codigo corto del error para el log: nunca su texto (puede traer
// tokens, la URL de una sesion de subida o datos del pedido).
func motivo(err error) string {
	if r := dominio.Clasificar(err); r.Codigo != "" {
		return r.Codigo
	}
	return fmt.Sprintf("%T", err)
}

func (m *manejador) copiarAhora(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	var in struct {
		PIN string `json:"pin"`
	}
	if err := servidor.LeerJSON(w, r, &in); err != nil {
		datosInvalidos(w)
		return
	}
	id, sube, err := m.s.CopiarAhora(r.Context(), registro.Secreto(in.PIN))
	if err != nil {
		m.fallo(w, err)
		return
	}
	servidor.ResponderJSON(w, stdhttp.StatusAccepted, map[string]any{"id": id, "sube_a_drive": sube})
}
