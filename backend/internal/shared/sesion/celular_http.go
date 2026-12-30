package sesion

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/usuarios"
)

// Rutas del celular (/api/celular/*, RF-23). Van detrás de IdentificarCelular y de permisos.AplicarCelular, que ya
// exigió el celular vinculado en todas menos vincular.

// EncabezadoLlave lleva la llave del Dueño que devolvió su PIN.
const EncabezadoLlave = "X-Pos-Llave"

// OperadoresCelular es quién opera un celular (lo cumple *usuarios.Servicio).
type OperadoresCelular interface {
	ListarActivos(ctx context.Context) ([]usuarios.Usuario, error)
	EntrarCelular(ctx context.Context, dispositivoID, usuarioID int64, pin registro.Secreto) (operador.Operador, registro.Secreto, error)
	SesionCelular(ctx context.Context, dispositivoID int64, llave registro.Secreto) (operador.Operador, error)
	SalirCelular(ctx context.Context, dispositivoID int64) error
	PersonaDe(ctx context.Context, usuarioID int64) (string, bool, error)
	HaceCompras(ctx context.Context, usuarioID int64) (bool, error)
	ResponderErrorPINCelular(ctx context.Context, w http.ResponseWriter, err error, usuarioID int64) bool
}

const (
	msjNombreCelular  = "Escribí un nombre de hasta 40 letras."
	msjCodigoInvalido = "Ese código no sirve o ya venció. Pedí otro en la PC."
	msjNombreRepetido = "Ya hay un celular con ese nombre. Poné otro."
	msjYaVinculado    = "Este celular ya está vinculado."
	msjNoVinculado    = "Este celular no está vinculado. Pedile un código al Dueño."
)

type celular struct {
	cel    *Celulares
	ops    OperadoresCelular
	pub    Publicador
	logger *slog.Logger
}

// RutasCelular registra las rutas del celular (nil logger = slog.Default()).
func RutasCelular(c *Celulares, u OperadoresCelular, p Publicador, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &celular{cel: c, ops: u, pub: p, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("POST /api/celular/vincular", m.vincular)
		mux.HandleFunc("GET /api/celular/sesion", m.sesion)
		mux.HandleFunc("GET /api/celular/personas", m.personas)
		mux.HandleFunc("POST /api/celular/operador", m.entrar)
		mux.HandleFunc("POST /api/celular/operador/salir", m.salir)
	}
}

// ponerCookieCelular manda la cookie del celular: HttpOnly, SameSite=Strict, 400 días y, salvo en el desarrollo sobre
// http en 127.0.0.1, Secure con el prefijo __Host-.
func ponerCookieCelular(w http.ResponseWriter, origen string, tok registro.Secreto) {
	nombre := NombreCookieDe(origen)
	http.SetCookie(w, &http.Cookie{
		Name:     nombre,
		Value:    string(tok),
		Path:     "/",
		MaxAge:   maxEdadCookie,
		HttpOnly: true,
		Secure:   nombre == NombreCookieCelular,
		SameSite: http.SameSiteStrictMode,
	})
}

// dispositivo es el celular del pedido; si no hay, responde 401.
func (m *celular) dispositivo(w http.ResponseWriter, r *http.Request) (Dispositivo, bool) {
	d, ok := DispositivoDe(r.Context())
	if !ok || d.Tipo != TipoPWA {
		servidor.ResponderError(w, http.StatusUnauthorized, "celular_no_vinculado", msjNoVinculado)
		return Dispositivo{}, false
	}
	return d, true
}

type pedidoVincular struct {
	Codigo registro.Secreto `json:"codigo"`
	Nombre string           `json:"nombre"`
}

func (m *celular) vincular(w http.ResponseWriter, r *http.Request) {
	origen, ok := servidor.OrigenDe(r.Context())
	if !ok { // no pasó por ProtegerOrigenDe: error de armado
		m.interno(w, "vincular", errors.New("pedido sin origen de celular"))
		return
	}
	if d, hay := DispositivoDe(r.Context()); hay && d.Tipo == TipoPWA {
		servidor.ResponderError(w, http.StatusConflict, "ya_vinculado", msjYaVinculado)
		return
	}
	var p pedidoVincular
	// El error de decodificación no se registra: puede citar el código.
	if err := servidor.LeerJSON(w, r, &p); err != nil {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
		return
	}
	_, habia := m.cel.codigos.VenceEn()
	v, err := m.cel.Vincular(r.Context(), p.Codigo, p.Nombre)
	switch {
	case errors.Is(err, ErrCodigoInvalido):
		servidor.ResponderError(w, http.StatusForbidden, "codigo_invalido", msjCodigoInvalido)
		if _, hay := m.cel.codigos.VenceEn(); habia && !hay { // se anuló o venció: la PC deja de mostrarlo
			avisarDispositivos(m.pub, m.logger)
		}
	case errors.Is(err, ErrNombreInvalido):
		servidor.ResponderError(w, http.StatusBadRequest, "nombre_invalido", msjNombreCelular)
	case errors.Is(err, ErrNombreRepetido):
		servidor.ResponderError(w, http.StatusConflict, "nombre_repetido", msjNombreRepetido)
	case err != nil:
		m.interno(w, "vincular", err)
	default:
		m.logger.Info("celular vinculado", "dispositivo_id", v.Dispositivo.ID)
		ponerCookieCelular(w, origen, v.Token)
		w.Header().Set("Cache-Control", "no-store")
		servidor.ResponderJSON(w, http.StatusCreated, map[string]string{"nombre": v.Dispositivo.Nombre})
		avisarDispositivos(m.pub, m.logger)
	}
}

type personaJSON struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
	Rol    string `json:"rol"`
}

type operadorCelularJSON struct {
	UsuarioID   int64  `json:"usuario_id"`
	Nombre      string `json:"nombre"`
	Rol         string `json:"rol"`
	VistaSimple bool   `json:"vista_simple"`
	Compras     bool   `json:"compras"` // RF-94: puede recibir una compra encargada
}

func (m *celular) operadorJSON(ctx context.Context, op operador.Operador) (*operadorCelularJSON, error) {
	nombre, simple, err := m.ops.PersonaDe(ctx, op.UsuarioID)
	if err != nil {
		return nil, err
	}
	compras, err := m.ops.HaceCompras(ctx, op.UsuarioID)
	if err != nil {
		return nil, err
	}
	return &operadorCelularJSON{UsuarioID: op.UsuarioID, Nombre: nombre, Rol: op.Rol, VistaSimple: simple, Compras: compras}, nil
}

// sesion dice qué celular es y quién lo opera, y renueva la cookie. No reinicia los 15 minutos del Dueño.
func (m *celular) sesion(w http.ResponseWriter, r *http.Request) {
	d, ok := m.dispositivo(w, r)
	if !ok {
		return
	}
	var out struct {
		Nombre   string               `json:"nombre"`
		Operador *operadorCelularJSON `json:"operador"`
	}
	out.Nombre = d.Nombre
	op, err := m.ops.SesionCelular(r.Context(), d.ID, registro.Secreto(r.Header.Get(EncabezadoLlave)))
	switch {
	case errors.Is(err, operador.ErrSinOperador):
	case err != nil:
		m.interno(w, "leer el operador", err)
		return
	default:
		if out.Operador, err = m.operadorJSON(r.Context(), op); err != nil {
			m.interno(w, "leer el operador", err)
			return
		}
	}
	origen, hayOrigen := servidor.OrigenDe(r.Context())
	if c, err := r.Cookie(NombreCookieDe(origen)); hayOrigen && err == nil {
		ponerCookieCelular(w, origen, registro.Secreto(c.Value))
	}
	w.Header().Set("Cache-Control", "no-store")
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *celular) personas(w http.ResponseWriter, r *http.Request) {
	us, err := m.ops.ListarActivos(r.Context())
	if err != nil {
		m.interno(w, "listar las personas", err)
		return
	}
	out := make([]personaJSON, 0, len(us))
	for _, u := range us {
		out = append(out, personaJSON{ID: u.ID, Nombre: u.Nombre, Rol: u.Rol})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"personas": out})
}

type pedidoEntrar struct {
	UsuarioID int64            `json:"usuario_id"`
	PIN       registro.Secreto `json:"pin"`
}

func (m *celular) entrar(w http.ResponseWriter, r *http.Request) {
	d, ok := m.dispositivo(w, r)
	if !ok {
		return
	}
	var p pedidoEntrar
	if err := servidor.LeerJSON(w, r, &p); err != nil {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
		return
	}
	op, llave, err := m.ops.EntrarCelular(r.Context(), d.ID, p.UsuarioID, p.PIN)
	if err != nil {
		// Con el pedido cortado no hay a quién responder ni falla que registrar.
		if r.Context().Err() == nil && !m.ops.ResponderErrorPINCelular(r.Context(), w, err, p.UsuarioID) {
			m.interno(w, "entrar", err)
		}
		return
	}
	j, err := m.operadorJSON(r.Context(), op)
	if err != nil {
		m.interno(w, "leer el operador", err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	servidor.ResponderJSON(w, http.StatusOK, struct {
		Operador *operadorCelularJSON `json:"operador"`
		Llave    string               `json:"llave,omitempty"`
	}{j, string(llave)})
}

func (m *celular) salir(w http.ResponseWriter, r *http.Request) {
	d, ok := m.dispositivo(w, r)
	if !ok {
		return
	}
	if err := m.ops.SalirCelular(r.Context(), d.ID); err != nil {
		m.interno(w, "salir", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (m *celular) interno(w http.ResponseWriter, que string, err error) {
	m.logger.Error("celular: "+que, "error", err)
	servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", msjErrorInterno)
}
