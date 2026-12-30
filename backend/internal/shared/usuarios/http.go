package usuarios

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

// Mensajes al usuario de las rutas de operador y usuarios.
const (
	msjDatosInvalidos = "Los datos enviados no son válidos."
	msjErrorInterno   = "Algo falló. Probá de nuevo."
	msjPINRequerido   = "Ingresá el PIN del Dueño."
	msjFaltaDueno     = "Primero configurá el PIN del Dueño."
	msjPINCajero      = "El PIN del cajero tiene que tener de 4 a 8 números."
	msjSinSesion      = "Esta pantalla no está emparejada. Pedile al Dueño que la empareje."
	msjPINDuenoEsAca  = "El PIN del Dueño se cambia en Configuración."
	msjPINEncargado   = "El PIN del encargado tiene que tener de 4 a 8 números."
	msjSoloCajero     = "Estos permisos son solo de los cajeros."
)

type manejador struct {
	svc    *Servicio
	logger *slog.Logger
}

// Rutas registra GET y POST /api/operador, POST /api/operador/salir,
// GET y POST /api/usuarios, POST /api/usuarios/{id}/baja y /pin (RF-32, RF-26
// PC-4). El operador y el dispositivo salen del contexto (lo pone permisos);
// sin ellos, 401.
func Rutas(s *Servicio, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{svc: s, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/operador", m.verOperador)
		mux.HandleFunc("POST /api/operador", m.cambiarOperador)
		mux.HandleFunc("POST /api/operador/salir", m.salir)
		mux.HandleFunc("GET /api/usuarios", m.listar)
		mux.HandleFunc("POST /api/usuarios", m.crear)
		mux.HandleFunc("POST /api/usuarios/{id}/baja", m.baja)
		mux.HandleFunc("POST /api/usuarios/{id}/pin", m.cambiarPIN)
		mux.HandleFunc("POST /api/usuarios/{id}/desbloquear", m.desbloquear)
		mux.HandleFunc("POST /api/usuarios/{id}/reactivar", m.reactivar)
		mux.HandleFunc("GET /api/usuarios/{id}/permisos", m.verPermisos)
		mux.HandleFunc("PUT /api/usuarios/{id}/permisos", m.fijarPermisos)
		mux.HandleFunc("PUT /api/usuarios/{id}/vista-simple", m.fijarVistaSimple)
	}
}

type operadorJSON struct {
	UsuarioID       int64  `json:"usuario_id"`
	Nombre          string `json:"nombre"`
	Rol             string `json:"rol"`
	DuenoVerificado bool   `json:"dueno_verificado"`
}

type usuarioJSON struct {
	ID             int64   `json:"id"`
	Nombre         string  `json:"nombre"`
	Rol            string  `json:"rol"`
	BloqueadoHasta *string `json:"bloqueado_hasta"`
	Activo         bool    `json:"activo"`
	UltimoIngreso  *string `json:"ultimo_ingreso"`
	VistaSimple    bool    `json:"vista_simple"`
}

func aUsuarioJSON(u Usuario) usuarioJSON {
	j := usuarioJSON{ID: u.ID, Nombre: u.Nombre, Rol: u.Rol, Activo: u.Activo, VistaSimple: u.VistaSimple}
	if u.UltimoIngreso != nil {
		f := db.Fecha(*u.UltimoIngreso)
		j.UltimoIngreso = &f
	}
	if u.BloqueadoHasta != nil {
		f := db.Fecha(*u.BloqueadoHasta)
		j.BloqueadoHasta = &f
	}
	return j
}

func (m *manejador) operadorActual(w http.ResponseWriter, r *http.Request) (operador.Operador, bool) {
	op, ok := operador.De(r.Context())
	if !ok {
		servidor.ResponderError(w, http.StatusUnauthorized, "sin_sesion", msjSinSesion)
	}
	return op, ok
}

func (m *manejador) responderOperador(w http.ResponseWriter, ctx context.Context, op operador.Operador) {
	nombre, err := m.svc.NombreDe(ctx, op.UsuarioID)
	if err != nil {
		m.interno(w, "buscar el nombre del operador", err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]operadorJSON{"operador": {
		UsuarioID: op.UsuarioID, Nombre: nombre, Rol: op.Rol, DuenoVerificado: op.DuenoVerificado,
	}})
}

func (m *manejador) interno(w http.ResponseWriter, que string, err error) {
	m.logger.Error("usuarios: "+que, "error", err)
	servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", msjErrorInterno)
}

func (m *manejador) datosInvalidos(w http.ResponseWriter) {
	servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
}

// minutos redondea hacia arriba, con mínimo 1.
func minutos(seg int) int {
	n := (seg + 59) / 60
	if n < 1 {
		n = 1
	}
	return n
}

// responderPIN traduce los errores de PIN comunes. Devuelve false si no es de PIN.
func (m *manejador) responderPIN(w http.ResponseWriter, err error) bool {
	return m.svc.ResponderErrorPIN(w, err)
}

// ResponderPINIncorrecto es el 403 de un PIN errado con cuántos intentos quedan antes de la espera.
func ResponderPINIncorrecto(w http.ResponseWriter, quedan int) {
	servidor.ResponderJSON(w, http.StatusForbidden, map[string]any{"error": map[string]any{
		"codigo": "pin_incorrecto", "mensaje": ErrPINIncorrecto.Error(), "intentos_restantes": quedan,
	}})
}

// ResponderErrorPINDe es ResponderErrorPIN sumando, en un PIN incorrecto, los intentos que le quedan a usuarioID (contra
// quien cuenta el fallo). Si no se pueden leer, responde sin ese dato.
func (s *Servicio) ResponderErrorPINDe(ctx context.Context, w http.ResponseWriter, err error, usuarioID int64) bool {
	if errors.Is(err, ErrPINIncorrecto) && !errors.As(err, new(ErrPINBloqueado)) {
		if quedan, errQ := s.intentosRestantes(ctx, usuarioID); errQ == nil {
			ResponderPINIncorrecto(w, quedan)
			return true
		}
	}
	return s.ResponderErrorPIN(w, err)
}

// ResponderErrorPINCelular es ResponderErrorPINDe para un PIN puesto en un celular: los intentos son los de su cuenta.
func (s *Servicio) ResponderErrorPINCelular(ctx context.Context, w http.ResponseWriter, err error, usuarioID int64) bool {
	if errors.Is(err, ErrPINIncorrecto) && !errors.As(err, new(ErrPINBloqueado)) {
		if quedan, errQ := s.intentosRestantesCelular(ctx, usuarioID); errQ == nil {
			ResponderPINIncorrecto(w, quedan)
			return true
		}
	}
	return s.ResponderErrorPIN(w, err)
}

// ResponderErrorPIN escribe la respuesta de un error de RequierePIN; false si err no es uno de ellos.
func (s *Servicio) ResponderErrorPIN(w http.ResponseWriter, err error) bool {
	var bloq ErrPINBloqueado
	switch {
	case errors.As(err, &bloq):
		seg := bloq.Segundos(s.reloj.Ahora())
		w.Header().Set("Retry-After", strconv.Itoa(seg))
		servidor.ResponderError(w, http.StatusTooManyRequests, "pin_bloqueado",
			"Demasiados intentos. Probá de nuevo en "+strconv.Itoa(minutos(seg))+" min.")
	case errors.Is(err, ErrPINRequerido):
		servidor.ResponderError(w, http.StatusConflict, "pin_requerido", msjPINRequerido)
	case errors.Is(err, ErrFormatoPIN):
		servidor.ResponderError(w, http.StatusBadRequest, "pin_formato", ErrFormatoPIN.Error())
	case errors.Is(err, ErrPINIncorrecto):
		servidor.ResponderError(w, http.StatusForbidden, "pin_incorrecto", ErrPINIncorrecto.Error())
	case errors.Is(err, ErrSinDueno), errors.Is(err, ErrPINSinConfigurar):
		servidor.ResponderError(w, http.StatusConflict, "falta_dueno", msjFaltaDueno)
	default:
		return false
	}
	return true
}

func (m *manejador) verOperador(w http.ResponseWriter, r *http.Request) {
	op, ok := m.operadorActual(w, r)
	if !ok {
		return
	}
	m.responderOperador(w, r.Context(), op)
}

type pedidoCambiarOperador struct {
	UsuarioID int64            `json:"usuario_id"`
	PIN       registro.Secreto `json:"pin"`
}

func (m *manejador) cambiarOperador(w http.ResponseWriter, r *http.Request) {
	op, ok := m.operadorActual(w, r)
	if !ok {
		return
	}
	var p pedidoCambiarOperador
	// El error de decodificación no se registra: puede citar el PIN.
	if err := servidor.LeerJSON(w, r, &p); err != nil {
		m.datosInvalidos(w)
		return
	}
	nuevo, err := m.svc.CambiarOperador(r.Context(), op.DispositivoID, p.UsuarioID, p.PIN)
	if err != nil {
		if !m.responderPIN(w, err) {
			m.interno(w, "cambiar el operador", err)
		}
		return
	}
	m.responderOperador(w, r.Context(), nuevo)
}

// salir baja al Dueño verificado a «sin verificar»; con un Cajero no hace nada.
func (m *manejador) salir(w http.ResponseWriter, r *http.Request) {
	op, ok := m.operadorActual(w, r)
	if !ok {
		return
	}
	if op.Rol == rolDueno {
		m.svc.OlvidarVerificacion(op.DispositivoID)
		op.DuenoVerificado = false
	}
	m.responderOperador(w, r.Context(), op)
}

func (m *manejador) listar(w http.ResponseWriter, r *http.Request) {
	op, ok := m.operadorActual(w, r)
	if !ok {
		return
	}
	// La caja elige operador de esta misma lista: las bajas y el último ingreso son solo del Dueño.
	esDueno := op.Rol == rolDueno
	listar := m.svc.ListarActivos
	// Sin pedir las bajas no van los encargados: no operan la caja y ningún cliente los tiene que ofrecer (CP-127).
	todos := esDueno && r.URL.Query().Get("incluir_bajas") == "1"
	if todos {
		listar = m.svc.ListarConBajas
	}
	lista, err := listar(r.Context())
	if err != nil {
		m.interno(w, "listar", err)
		return
	}
	out := make([]usuarioJSON, 0, len(lista))
	for _, u := range lista {
		if !todos && u.Rol == rolEncargado {
			continue
		}
		if !esDueno {
			u.UltimoIngreso = nil
		}
		out = append(out, aUsuarioJSON(u))
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"usuarios": out})
}

// autorizar pide el PIN del Dueño (o lo exime si está verificado). Devuelve false si ya respondió.
func (m *manejador) autorizar(w http.ResponseWriter, r *http.Request, op operador.Operador, accion string, pin registro.Secreto) (Autorizacion, bool) {
	if pin == "" && !m.svc.Exento(r.Context()) {
		if ok, err := m.svc.HayDueno(r.Context()); err == nil && !ok {
			servidor.ResponderError(w, http.StatusConflict, "falta_dueno", msjFaltaDueno)
			return Autorizacion{}, false
		}
		servidor.ResponderError(w, http.StatusConflict, "pin_requerido", msjPINRequerido)
		return Autorizacion{}, false
	}
	aut, err := m.svc.RequierePIN(r.Context(), Solicitud{
		Accion: accion, OperadorID: op.UsuarioID, DispositivoID: op.DispositivoID, PIN: pin,
	})
	if err != nil {
		if !m.responderPIN(w, err) {
			m.interno(w, "autorizar", err)
		}
		return Autorizacion{}, false
	}
	return aut, true
}

type pedidoCrear struct {
	Nombre    string           `json:"nombre"`
	Rol       string           `json:"rol"` // CAJERO (por defecto) o ENCARGADO
	PINCajero registro.Secreto `json:"pin_cajero"`
	PIN       registro.Secreto `json:"pin"`
}

func (m *manejador) crear(w http.ResponseWriter, r *http.Request) {
	op, ok := m.operadorActual(w, r)
	if !ok {
		return
	}
	var p pedidoCrear
	if err := servidor.LeerJSON(w, r, &p); err != nil {
		m.datosInvalidos(w)
		return
	}
	rol, msjPIN := p.Rol, msjPINCajero
	switch rol {
	case "", rolCajero:
		rol = rolCajero
	case rolEncargado:
		msjPIN = msjPINEncargado
	default:
		m.datosInvalidos(w)
		return
	}
	aut, ok := m.autorizar(w, r, op, AccionUsuarioCreado, p.PIN)
	if !ok {
		return
	}
	u, err := m.svc.CrearUsuario(r.Context(), rol, p.Nombre, p.PINCajero, aut, op.UsuarioID, op.DispositivoID)
	if ResponderBloqueado(w, err) {
		return
	}
	switch {
	case err == nil:
		j := aUsuarioJSON(u)
		servidor.ResponderJSON(w, http.StatusCreated, map[string]usuarioJSON{"usuario": j})
	case errors.Is(err, ErrNombreInvalido):
		servidor.ResponderError(w, http.StatusBadRequest, "nombre_invalido", ErrNombreInvalido.Error())
	case errors.Is(err, ErrFormatoPIN):
		servidor.ResponderError(w, http.StatusBadRequest, "pin_formato", msjPIN)
	case errors.Is(err, ErrNombreRepetido):
		servidor.ResponderError(w, http.StatusConflict, "nombre_repetido", ErrNombreRepetido.Error())
	case errors.Is(err, ErrPINRepetido):
		servidor.ResponderError(w, http.StatusConflict, "pin_repetido", ErrPINRepetido.Error())
	default:
		m.interno(w, "crear el usuario", err)
	}
}

type pedidoBaja struct {
	PIN registro.Secreto `json:"pin"`
}

// idDeRuta lee {id}; ok es false si no es un número (404 no_existe).
func idDeRuta(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		servidor.ResponderError(w, http.StatusNotFound, "no_existe", ErrNoExiste.Error())
		return 0, false
	}
	return id, true
}

func (m *manejador) errorUsuario(w http.ResponseWriter, err error, msjDueno string) {
	if ResponderBloqueado(w, err) {
		return
	}
	switch {
	case errors.Is(err, ErrPINRepetido):
		servidor.ResponderError(w, http.StatusConflict, "pin_repetido", ErrPINRepetido.Error())
	case errors.Is(err, ErrNoExiste):
		servidor.ResponderError(w, http.StatusNotFound, "no_existe", ErrNoExiste.Error())
	case errors.Is(err, ErrSoloCajero):
		servidor.ResponderError(w, http.StatusConflict, "solo_cajero", msjSoloCajero)
	case errors.Is(err, ErrEsDueno):
		servidor.ResponderError(w, http.StatusConflict, "es_dueno", msjDueno)
	case errors.Is(err, ErrFormatoPIN):
		servidor.ResponderError(w, http.StatusBadRequest, "pin_formato", msjPINCajero)
	default:
		m.interno(w, "modificar el usuario", err)
	}
}

func (m *manejador) baja(w http.ResponseWriter, r *http.Request) {
	op, ok := m.operadorActual(w, r)
	if !ok {
		return
	}
	id, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	var p pedidoBaja
	if err := servidor.LeerJSON(w, r, &p); err != nil && !errors.Is(err, io.EOF) {
		m.datosInvalidos(w)
		return
	}
	aut, ok := m.autorizar(w, r, op, AccionUsuarioDesactivado, p.PIN)
	if !ok {
		return
	}
	if err := m.svc.DarDeBajaCajero(r.Context(), id, aut, op.UsuarioID, op.DispositivoID); err != nil {
		m.errorUsuario(w, err, ErrEsDueno.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type pedidoPIN struct {
	PINNuevo registro.Secreto `json:"pin_nuevo"`
	PIN      registro.Secreto `json:"pin"`
}

func (m *manejador) cambiarPIN(w http.ResponseWriter, r *http.Request) {
	op, ok := m.operadorActual(w, r)
	if !ok {
		return
	}
	id, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	var p pedidoPIN
	if err := servidor.LeerJSON(w, r, &p); err != nil {
		m.datosInvalidos(w)
		return
	}
	aut, ok := m.autorizar(w, r, op, AccionUsuarioPINCambiado, p.PIN)
	if !ok {
		return
	}
	if err := m.svc.CambiarPINCajero(r.Context(), id, p.PINNuevo, aut, op.UsuarioID, op.DispositivoID); err != nil {
		if errors.Is(err, ErrFormatoPIN) && m.svc.esEncargado(r.Context(), id) {
			servidor.ResponderError(w, http.StatusBadRequest, "pin_formato", msjPINEncargado)
			return
		}
		m.errorUsuario(w, err, msjPINDuenoEsAca)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// msjDuenoSinPermisos: los permisos son solo de los cajeros.
const msjDuenoSinPermisos = "El Dueño puede hacer todo: los permisos son de los cajeros."

func (m *manejador) verPermisos(w http.ResponseWriter, r *http.Request) {
	if _, ok := m.operadorActual(w, r); !ok {
		return
	}
	id, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	p, err := m.svc.PermisosDe(r.Context(), id)
	if err != nil {
		m.errorUsuario(w, err, msjDuenoSinPermisos)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, p)
}

func (m *manejador) fijarPermisos(w http.ResponseWriter, r *http.Request) {
	op, ok := m.operadorActual(w, r)
	if !ok {
		return
	}
	id, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	var p struct {
		Descuentos   *bool            `json:"descuentos"`
		AbrirCajon   *bool            `json:"abrir_cajon"`
		Devoluciones *bool            `json:"devoluciones"`
		Compras      *bool            `json:"compras"` // sin él, queda como estaba
		PIN          registro.Secreto `json:"pin"`
	}
	if err := servidor.LeerJSON(w, r, &p); err != nil || p.Descuentos == nil || p.AbrirCajon == nil || p.Devoluciones == nil {
		m.datosInvalidos(w)
		return
	}
	aut, ok := m.autorizar(w, r, op, AccionUsuarioPermisosCambiados, p.PIN)
	if !ok {
		return
	}
	nuevos := Permisos{Descuentos: *p.Descuentos, AbrirCajon: *p.AbrirCajon, Devoluciones: *p.Devoluciones}
	if p.Compras != nil {
		nuevos.Compras = *p.Compras
	} else {
		antes, err := m.svc.PermisosDe(r.Context(), id)
		if err != nil {
			m.errorUsuario(w, err, msjDuenoSinPermisos)
			return
		}
		nuevos.Compras = antes.Compras
	}
	if err := m.svc.FijarPermisos(r.Context(), id, nuevos, aut, op.UsuarioID, op.DispositivoID); err != nil {
		m.errorUsuario(w, err, msjDuenoSinPermisos)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// desbloquear levanta el bloqueo de un cajero con el PIN del Dueño. Ese PIN se verifica como siempre: con un Cajero
// operando, los errores cuentan contra él y lo bloquean.
func (m *manejador) desbloquear(w http.ResponseWriter, r *http.Request) {
	op, ok := m.operadorActual(w, r)
	if !ok {
		return
	}
	id, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	var p pedidoBaja
	if err := servidor.LeerJSON(w, r, &p); err != nil && !errors.Is(err, io.EOF) {
		m.datosInvalidos(w)
		return
	}
	aut, ok := m.autorizar(w, r, op, AccionUsuarioDesbloqueado, p.PIN)
	if !ok {
		return
	}
	if err := m.svc.DesbloquearCajero(r.Context(), id, aut, op.UsuarioID, op.DispositivoID); err != nil {
		m.errorUsuario(w, err, "El bloqueo del Dueño se levanta solo al pasar el tiempo.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// reactivar vuelve a dar de alta a un cajero con el PIN del Dueño.
func (m *manejador) reactivar(w http.ResponseWriter, r *http.Request) {
	op, ok := m.operadorActual(w, r)
	if !ok {
		return
	}
	id, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	var p pedidoBaja
	if err := servidor.LeerJSON(w, r, &p); err != nil && !errors.Is(err, io.EOF) {
		m.datosInvalidos(w)
		return
	}
	aut, ok := m.autorizar(w, r, op, AccionUsuarioReactivado, p.PIN)
	if !ok {
		return
	}
	err := m.svc.ReactivarCajero(r.Context(), id, aut, op.UsuarioID, op.DispositivoID)
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, ErrNombreRepetido):
		servidor.ResponderError(w, http.StatusConflict, "nombre_repetido", ErrNombreRepetido.Error())
	default:
		m.errorUsuario(w, err, "El Dueño no se da de baja.")
	}
}

// fijarVistaSimple prende o apaga la vista simple de una persona con el PIN del Dueño (RF-99, RN-21).
func (m *manejador) fijarVistaSimple(w http.ResponseWriter, r *http.Request) {
	op, ok := m.operadorActual(w, r)
	if !ok {
		return
	}
	id, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	var p struct {
		VistaSimple *bool            `json:"vista_simple"`
		PIN         registro.Secreto `json:"pin"`
	}
	if err := servidor.LeerJSON(w, r, &p); err != nil || p.VistaSimple == nil {
		m.datosInvalidos(w)
		return
	}
	aut, ok := m.autorizar(w, r, op, AccionUsuarioVistaSimple, p.PIN)
	if !ok {
		return
	}
	if err := m.svc.FijarVistaSimple(r.Context(), id, *p.VistaSimple, aut, op.UsuarioID, op.DispositivoID); err != nil {
		m.errorUsuario(w, err, ErrEsDueno.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
