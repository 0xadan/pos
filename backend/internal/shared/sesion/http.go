package sesion

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"path"
	"strconv"
	"strings"

	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/usuarios"
)

// NombreCookie es la cookie que lleva el token de sesión.
const NombreCookie = "pos_sesion"

// maxEdadCookie son 400 días (el tope de Chromium); GET /api/sesion la renueva.
const maxEdadCookie = 400 * 24 * 60 * 60

// Rutas públicas de la sesión (exactas: método y ruta).
const (
	rutaSesion    = "/api/sesion"
	rutaEmparejar = "/api/sesion/emparejar"
	rutaPINDueno  = "/api/dueno/pin" // el primer PIN: sin él no se puede emparejar (ADR 0087)
)

// Mensajes al usuario.
const (
	msjSinSesion      = "Esta pantalla no está emparejada. Pedile al Dueño que la empareje."
	msjFaltaDueno     = "Primero configurá el PIN del Dueño."
	msjDatosInvalidos = "Los datos enviados no son válidos."
	msjErrorInterno   = "Algo falló. Probá de nuevo."
)

// Desconectador corta los WebSocket de un dispositivo (lo cumple *tiemporeal.Difusor).
type Desconectador interface {
	CerrarDispositivo(id int64)
}

// Verificador valida un token (lo cumple *Servicio).
type Verificador interface {
	Verificar(ctx context.Context, token registro.Secreto) (Dispositivo, error)
}

// Exigir deja pasar a /api/* y /ws solo con una cookie de sesión válida y
// pone el dispositivo en el contexto (ConDispositivo). Son públicas GET
// /api/sesion, POST /api/sesion/emparejar, /salud y los archivos de la
// interfaz, más POST /api/dueno/pin, que solo crea el primer PIN. Sin sesión: 401 sin_sesion. Nunca registra la cookie.
func Exigir(v Verificador, h http.Handler, logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !protegida(r) {
			h.ServeHTTP(w, r)
			return
		}
		d, err := verificarCookie(r, v)
		switch {
		case err == nil:
			h.ServeHTTP(w, r.WithContext(ConDispositivo(r.Context(), d)))
		case errors.Is(err, ErrSinSesion):
			logger.Debug("pedido sin sesión", "metodo", r.Method, "ruta", recortar(r.URL.Path))
			servidor.ResponderError(w, http.StatusUnauthorized, "sin_sesion", msjSinSesion)
		default:
			logger.Error("sesión: no se pudo verificar", "error", err)
			servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", msjErrorInterno)
		}
	})
}

// protegida dice si el pedido exige sesión. Mira la ruta tal cual y
// también limpia (path.Clean), así "//api/x" o "/assets/../api/x" no se
// cuelan; las excepciones públicas se comparan exactas, sin limpiar.
func protegida(r *http.Request) bool {
	p := r.URL.Path
	if (r.Method == http.MethodGet && p == rutaSesion) || (r.Method == http.MethodPost && (p == rutaEmparejar || p == rutaPINDueno)) {
		return false
	}
	return bajoProtegido(p) || bajoProtegido(path.Clean("/"+p))
}

func bajoProtegido(p string) bool {
	return p == "/api" || strings.HasPrefix(p, "/api/") || p == "/ws" || strings.HasPrefix(p, "/ws/")
}

// verificarCookie lee pos_sesion y la verifica. ErrSinSesion si falta, no vale o es de un celular: su token sirve solo
// por la entrada de celulares.
func verificarCookie(r *http.Request, v Verificador) (Dispositivo, error) {
	c, err := r.Cookie(NombreCookie)
	if err != nil || c.Value == "" {
		return Dispositivo{}, ErrSinSesion
	}
	d, err := v.Verificar(r.Context(), registro.Secreto(c.Value))
	if err == nil && d.Tipo == TipoPWA {
		return Dispositivo{}, ErrSinSesion
	}
	return d, err
}

// ponerCookie manda la cookie de sesión: HttpOnly, SameSite=Strict, 400
// días, sin Secure (HTTP en loopback; la PWA con HTTPS lo suma en AND-1).
func ponerCookie(w http.ResponseWriter, tok registro.Secreto) {
	http.SetCookie(w, &http.Cookie{
		Name:     NombreCookie,
		Value:    string(tok),
		Path:     "/",
		MaxAge:   maxEdadCookie,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
}

type manejador struct {
	svc    *Servicio
	desc   Desconectador
	logger *slog.Logger
}

// Rutas registra GET /api/sesion y POST /api/sesion/emparejar (nil logger = slog.Default()).
func Rutas(s *Servicio, d Desconectador, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{svc: s, desc: d, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET "+rutaSesion, m.estado)
		mux.HandleFunc("POST "+rutaEmparejar, m.emparejar)
		mux.HandleFunc("POST "+rutaPINDueno, m.crearPINDueno)
	}
}

type dispositivoJSON struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
	Tipo   string `json:"tipo"`
}

type estadoJSON struct {
	Emparejado  bool             `json:"emparejado"`
	Dispositivo *dispositivoJSON `json:"dispositivo,omitempty"`
	// Solo sin emparejar: el nombre de fantasía del local, para saber a qué caja se está entrando.
	NombreLocal string `json:"nombre_local,omitempty"`
	// Solo sin emparejar y solo si es true: hay que crear el primer PIN del Dueño.
	FaltaPINDueno bool `json:"falta_pin_dueno,omitempty"`
}

func aJSON(d Dispositivo) *dispositivoJSON {
	return &dispositivoJSON{ID: d.ID, Nombre: d.Nombre, Tipo: d.Tipo}
}

// estado responde si la pantalla está emparejada y, si lo está, renueva la
// cookie con el mismo token (para que no venza en una caja en uso).
func (m *manejador) estado(w http.ResponseWriter, r *http.Request) {
	d, err := verificarCookie(r, m.svc)
	switch {
	case errors.Is(err, ErrSinSesion):
		out := estadoJSON{Emparejado: false}
		if m.svc.nombreLocal != nil {
			out.NombreLocal = m.svc.nombreLocal()
		}
		falta, errPIN := m.svc.FaltaPINDueno(r.Context())
		if errPIN != nil {
			m.logger.Error("sesión: no se pudo leer al Dueño", "error", errPIN)
			servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", msjErrorInterno)
			return
		}
		out.FaltaPINDueno = falta
		servidor.ResponderJSON(w, http.StatusOK, out)
	case err != nil:
		m.logger.Error("sesión: no se pudo verificar", "error", err)
		servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", msjErrorInterno)
	default:
		c, _ := r.Cookie(NombreCookie)
		ponerCookie(w, registro.Secreto(c.Value))
		servidor.ResponderJSON(w, http.StatusOK, estadoJSON{Emparejado: true, Dispositivo: aJSON(d)})
	}
}

type pedidoEmparejar struct {
	PIN registro.Secreto `json:"pin"`
}

type pedidoPrimerPIN struct {
	PIN    registro.Secreto `json:"pin"`
	Nombre string           `json:"nombre"` // opcional: el nombre del Dueño
}

// emparejar pide el PIN del Dueño, guarda el token nuevo, corta los
// WebSocket del token anterior y manda la cookie. El token no va en el cuerpo.
func (m *manejador) emparejar(w http.ResponseWriter, r *http.Request) {
	var p pedidoEmparejar
	// El error de decodificación no se registra: puede citar el PIN.
	if err := servidor.LeerJSON(w, r, &p); err != nil {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
		return
	}
	em, err := m.svc.Emparejar(r.Context(), p.PIN)
	if err != nil {
		if errors.Is(err, usuarios.ErrPINIncorrecto) && !errors.As(err, new(usuarios.ErrPINBloqueado)) {
			m.pinIncorrecto(w, r)
			return
		}
		m.responderError(w, err)
		return
	}
	if m.desc != nil {
		m.desc.CerrarDispositivo(em.Dispositivo.ID)
	}
	m.logger.Info("dispositivo emparejado", "dispositivo_id", em.Dispositivo.ID, "reemparejado", em.Reemparejado)
	ponerCookie(w, em.Token)
	servidor.ResponderJSON(w, http.StatusOK, estadoJSON{Emparejado: true, Dispositivo: aJSON(em.Dispositivo)})
}

// pinIncorrecto es el 403 de emparejar, con cuántos intentos quedan antes de la espera.
func (m *manejador) pinIncorrecto(w http.ResponseWriter, r *http.Request) {
	quedan, err := m.svc.usu.IntentosRestantesDueno(r.Context())
	if err != nil {
		m.responderError(w, err)
		return
	}
	usuarios.ResponderPINIncorrecto(w, quedan)
}

// responderError traduce los errores de Emparejar (mismos códigos que la IA).
func (m *manejador) responderError(w http.ResponseWriter, err error) {
	var bloq usuarios.ErrPINBloqueado
	switch {
	case errors.As(err, &bloq):
		seg := bloq.Segundos(m.svc.reloj.Ahora())
		w.Header().Set("Retry-After", strconv.Itoa(seg))
		servidor.ResponderError(w, http.StatusTooManyRequests, "pin_bloqueado",
			"Demasiados intentos. Probá de nuevo en "+strconv.Itoa(max(1, (seg+59)/60))+" min.")
	case errors.Is(err, usuarios.ErrFormatoPIN):
		servidor.ResponderError(w, http.StatusBadRequest, "pin_formato", usuarios.ErrFormatoPIN.Error())
	case errors.Is(err, usuarios.ErrPINIncorrecto):
		servidor.ResponderError(w, http.StatusForbidden, "pin_incorrecto", usuarios.ErrPINIncorrecto.Error())
	case errors.Is(err, usuarios.ErrSinDueno), errors.Is(err, usuarios.ErrPINSinConfigurar):
		servidor.ResponderError(w, http.StatusConflict, "falta_dueno", msjFaltaDueno)
	default:
		m.logger.Error("sesión: no se pudo emparejar", "error", err)
		servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", msjErrorInterno)
	}
}

// maxValorLog acota la ruta que se registra (viene del cliente).
const maxValorLog = 100

func recortar(s string) string {
	if len(s) > maxValorLog {
		return s[:maxValorLog] + "…"
	}
	return s
}

// crearPINDueno guarda el primer PIN del Dueño desde la pantalla (lo mismo que `pos-server dueno-pin`). Con un PIN ya
// configurado responde 409 siempre, sin mirar lo que llegó: no sirve para cambiarlo ni para probar PINs.
func (m *manejador) crearPINDueno(w http.ResponseWriter, r *http.Request) {
	var p pedidoPrimerPIN
	if err := servidor.LeerJSON(w, r, &p); err != nil {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
		return
	}
	switch err := m.svc.CrearPINDueno(r.Context(), p.PIN, p.Nombre); {
	case errors.Is(err, usuarios.ErrNombreInvalido):
		servidor.ResponderError(w, http.StatusBadRequest, "nombre_invalido", "El nombre tiene hasta 60 letras.")
	case errors.Is(err, usuarios.ErrPINYaConfigurado):
		servidor.ResponderError(w, http.StatusConflict, "pin_ya_configurado",
			"El PIN del Dueño ya está creado. Para cambiarlo, andá a Configuración.")
	case err != nil:
		m.responderError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
