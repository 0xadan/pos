package configuracion

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

type seccionSalida struct {
	Huella            string          `json:"huella"`
	PendienteReinicio bool            `json:"pendiente_reinicio"`
	Valores           json.RawMessage `json:"valores"`
	Catalogo          []flagSalida    `json:"catalogo,omitempty"`
	// Solo en flags: los formatos de etiqueta de balanza que se pueden elegir (RF-03).
	FormatosBalanzaEAN []flags.FormatoBalanzaEAN `json:"formatos_balanza_ean,omitempty"`
}

type flagSalida struct {
	Clave    string `json:"clave"`
	Etapa    string `json:"etapa"`
	Editable bool   `json:"editable"`
	Aplica   string `json:"aplica"`
}

type resultadoSalida struct {
	Huella            string `json:"huella"`
	SinCambios        bool   `json:"sin_cambios"`
	PendienteReinicio bool   `json:"pendiente_reinicio"`
}

type manejador struct {
	svc       *Servicio
	alCambiar func(seccion string)
	logger    *slog.Logger
}

// Rutas expone la configuración (bajo servidor.ProtegerOrigen y
// sesion.Exigir). alCambiar se llama después de cada guardado con cambios;
// puede ser nil. nil logger = slog.Default().
func Rutas(s *Servicio, alCambiar func(seccion string), logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{svc: s, alCambiar: alCambiar, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/configuracion", m.leer)
		mux.HandleFunc("PUT /api/configuracion/{seccion}", m.guardar)
		mux.HandleFunc("POST /api/configuracion/atajos/restaurar", m.restaurarAtajos)
		mux.HandleFunc("POST /api/configuracion/pin-dueno", m.cambiarPIN)
		mux.HandleFunc("GET /api/primer-uso", m.verPrimerUso)
		mux.HandleFunc("POST /api/primer-uso/terminado", m.terminarPrimerUso)
	}
}

func (m *manejador) leer(w http.ResponseWriter, r *http.Request) {
	out := map[string]seccionSalida{}
	for nombre := range m.svc.secciones {
		e, err := m.svc.LeerPara(r.Context(), nombre)
		if err != nil {
			m.fallo(w, r, nombre, err)
			return
		}
		sec := seccionSalida{Huella: e.Huella, PendienteReinicio: e.PendienteReinicio, Valores: e.Contenido}
		if nombre == seccionFlags {
			for _, f := range flags.Catalogo() {
				if slices.Contains(e.Ocultas, f.Clave) {
					continue
				}
				sec.Catalogo = append(sec.Catalogo, flagSalida{f.Clave, f.Etapa, f.Editable, string(f.Aplica)})
			}
			sec.FormatosBalanzaEAN = flags.FormatosBalanzaEAN()
		}
		out[nombre] = sec
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejador) guardar(w http.ResponseWriter, r *http.Request) {
	var c struct {
		Huella  string          `json:"huella"`
		PIN     string          `json:"pin"`
		Valores json.RawMessage `json:"valores"`
	}
	nombre := r.PathValue("seccion")
	if err := servidor.LeerJSON(w, r, &c); err != nil || len(c.Valores) == 0 {
		datosInvalidos(w)
		return
	}
	m.aplicar(w, r, Pedido{Seccion: nombre, Contenido: c.Valores, Huella: c.Huella, PIN: registro.Secreto(c.PIN)})
}

func (m *manejador) restaurarAtajos(w http.ResponseWriter, r *http.Request) {
	var c struct {
		Huella string `json:"huella"`
		PIN    string `json:"pin"`
	}
	if err := servidor.LeerJSON(w, r, &c); err != nil {
		datosInvalidos(w)
		return
	}
	sec, ok := m.svc.secciones[seccionAtajos]
	if !ok {
		m.fallo(w, r, seccionAtajos, ErrSeccionDesconocida)
		return
	}
	m.aplicar(w, r, Pedido{Seccion: seccionAtajos, Contenido: slices.Clone(sec.PorDefecto), Huella: c.Huella, PIN: registro.Secreto(c.PIN)})
}

func (m *manejador) aplicar(w http.ResponseWriter, r *http.Request, p Pedido) {
	res, err := m.svc.Guardar(r.Context(), p)
	if err != nil {
		m.fallo(w, r, p.Seccion, err)
		return
	}
	if !res.SinCambios && m.alCambiar != nil {
		m.alCambiar(p.Seccion)
	}
	servidor.ResponderJSON(w, http.StatusOK, resultadoSalida(res))
}

func (m *manejador) cambiarPIN(w http.ResponseWriter, r *http.Request) {
	var c struct {
		Actual string `json:"pin_actual"`
		Nuevo  string `json:"pin_nuevo"`
	}
	if err := servidor.LeerJSON(w, r, &c); err != nil {
		datosInvalidos(w)
		return
	}
	disp, ok := sesion.DispositivoDe(r.Context())
	if !ok {
		m.fallo(w, r, "pin-dueno", errSinDispositivo)
		return
	}
	if err := m.svc.usu.CambiarPINDueno(r.Context(), registro.Secreto(c.Actual), registro.Secreto(c.Nuevo), disp.ID); err != nil {
		m.fallo(w, r, "pin-dueno", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func datosInvalidos(w http.ResponseWriter) {
	servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", "Hay un dato que no es válido.")
}

func (m *manejador) fallo(w http.ResponseWriter, r *http.Request, seccion string, err error) {
	if usuarios.ResponderBloqueado(w, err) {
		return
	}
	responder := func(estado int, codigo, mensaje string) {
		servidor.ResponderError(w, estado, codigo, mensaje)
	}
	switch {
	case errors.Is(err, ErrDatosInvalidos):
		m.logger.Warn("configuración: datos inválidos", "seccion", seccion, "error", err)
		// Los errores de atajos nombran la acción y la tecla (RF-27, CP-46).
		if seccion == seccionAtajos {
			detalle := strings.TrimPrefix(err.Error(), ErrDatosInvalidos.Error()+": ")
			responder(http.StatusBadRequest, "datos_invalidos", "Revisá los atajos. "+detalle)
			return
		}
		datosInvalidos(w)
	case errors.Is(err, usuarios.ErrPINRepetido):
		responder(http.StatusConflict, "pin_repetido", usuarios.ErrPINRepetido.Error())
	case errors.Is(err, usuarios.ErrPINRequerido):
		responder(http.StatusConflict, "pin_requerido", usuarios.ErrPINRequerido.Error())
	case errors.Is(err, usuarios.ErrFormatoPIN):
		responder(http.StatusBadRequest, "pin_formato", usuarios.ErrFormatoPIN.Error())
	case errors.Is(err, usuarios.ErrPINIncorrecto):
		responder(http.StatusForbidden, "pin_incorrecto", usuarios.ErrPINIncorrecto.Error())
	case errors.Is(err, usuarios.ErrPINSinConfigurar), errors.Is(err, usuarios.ErrSinDueno):
		responder(http.StatusConflict, "falta_dueno", "Primero configurá el PIN del Dueño.")
	case errors.Is(err, ErrSeccionDesconocida):
		responder(http.StatusNotFound, "no_existe", "Esa sección no existe.")
	case errors.Is(err, ErrReservada):
		if op, ok := operador.De(r.Context()); ok && op.Rol == operador.RolCajero {
			responder(http.StatusForbidden, "sin_permiso", "El aviso de retiro lo cambia solo el Dueño.")
			return
		}
		responder(http.StatusForbidden, "dueno_sin_verificar", "Entrá como Dueño con tu PIN para cambiar el aviso de retiro.")
	case errors.Is(err, ErrHuella):
		responder(http.StatusConflict, "configuracion_cambiada", "La configuración cambió. Volvé a abrirla.")
	default:
		m.logger.Error("configuración: error interno", "metodo", r.Method, "ruta", r.URL.Path, "error", err)
		responder(http.StatusInternalServerError, "error_interno", "Algo falló. Probá de nuevo.")
	}
}
