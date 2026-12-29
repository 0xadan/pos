package tiemporeal

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

// LimiteLectura es el tope de un mensaje del cliente (en PC-1 no manda
// nada): más grande, se cierra con 1009.
const LimiteLectura = 1024

// Valores por defecto del ping (plan T-PC1-08 a, "WebSocket").
const (
	intervaloPingPorDefecto = 25 * time.Second
	esperaPingPorDefecto    = 10 * time.Second
)

// esperaEscritura es el tope para mandar un mensaje.
const esperaEscritura = 10 * time.Second

// Opciones del WebSocket; los ceros toman los valores por defecto (25 s y 10 s).
type Opciones struct {
	IntervaloPing time.Duration
	EsperaPing    time.Duration
}

// Sesiones es lo que /ws necesita de la sesión (lo cumple *sesion.Servicio):
// volver a verificar el token después de registrarse en el difusor y anotar
// el uso del dispositivo.
type Sesiones interface {
	Verificar(ctx context.Context, token registro.Secreto) (sesion.Dispositivo, error)
	MarcarUso(ctx context.Context, dispositivoID int64) error
}

type manejador struct {
	dif     *Difusor
	ses     Sesiones
	version string
	op      Opciones
	logger  *slog.Logger
}

// Rutas registra GET /ws. El dispositivo sale del contexto: en la caja va
// detrás de sesion.Exigir y servidor.ProtegerOrigen; en la entrada de
// celulares, de sesion.IdentificarCelular y servidor.ProtegerOrigenDe.
func Rutas(d *Difusor, s Sesiones, version string, op Opciones, logger *slog.Logger) servidor.Registrador {
	if op.IntervaloPing <= 0 {
		op.IntervaloPing = intervaloPingPorDefecto
	}
	if op.EsperaPing <= 0 {
		op.EsperaPing = esperaPingPorDefecto
	}
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	h := &manejador{dif: d, ses: s, version: version, op: op, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /ws", h.ws)
	}
}

type dispositivoHola struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
}

type hola struct {
	Tipo        string          `json:"tipo"`
	Version     string          `json:"version"`
	Dispositivo dispositivoHola `json:"dispositivo"`
}

func (m *manejador) ws(w http.ResponseWriter, r *http.Request) {
	disp, ok := sesion.DispositivoDe(r.Context())
	if !ok { // no pasó por Exigir: error de armado
		servidor.ResponderError(w, http.StatusUnauthorized, "sin_sesion",
			"Esta pantalla no está emparejada. Pedile al Dueño que la empareje.")
		return
	}
	// Origin exacto además del chequeo de Accept (que no mira el esquema).
	origen, celular := servidor.OrigenDe(r.Context())
	cookie := sesion.NombreCookie
	if celular {
		cookie = sesion.NombreCookieDe(origen)
	} else {
		origen = "http://" + r.Host
	}
	if o, con := r.Header["Origin"]; con && (len(o) != 1 || o[0] != origen) {
		servidor.ResponderError(w, http.StatusForbidden, "origen_no_permitido", "Pedido rechazado.")
		return
	}
	c, err := websocket.Accept(w, r, nil) // sin InsecureSkipVerify ni OriginPatterns
	if err != nil {
		m.logger.Debug("ws: no se aceptó la conexión", "error", err)
		return
	}
	defer c.CloseNow()
	// La conexión secuestrada hereda el plazo del ReadTimeout del servidor: se limpia.
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Time{})
	_ = rc.SetWriteDeadline(time.Time{})
	c.SetReadLimit(LimiteLectura)

	ctx, cancelar := context.WithCancel(r.Context())
	defer cancelar()

	cortar := make(chan struct{})
	var unaVez sync.Once
	// Sin Rol: a un celular no le llega ningún aviso publicado hasta que haya alguno listado.
	mensajes, baja, err := m.dif.RegistrarConexion(Conexion{Dispositivo: disp.ID, Tipo: disp.Tipo},
		func() { unaVez.Do(func() { close(cortar) }) })
	if err != nil {
		_ = c.Close(websocket.StatusGoingAway, "")
		return
	}
	defer baja()

	// Carrera con un reemparejo: si el token cambió entre Exigir y Registrar,
	// CerrarDispositivo ya pasó y no cortó esta conexión. Ya registrada, se
	// vuelve a verificar: si no vale, 1008 (y baja por el defer).
	if !m.sigueValida(ctx, r, cookie, disp.ID) {
		_ = c.Close(websocket.StatusPolicyViolation, "")
		return
	}
	if err := m.ses.MarcarUso(ctx, disp.ID); err != nil {
		if errors.Is(err, sesion.ErrSinSesion) {
			_ = c.Close(websocket.StatusPolicyViolation, "")
			return
		}
		m.logger.Warn("ws: no se pudo anotar el uso del dispositivo", "dispositivo_id", disp.ID, "error", err)
	}

	saludo, _ := json.Marshal(hola{Tipo: "hola", Version: m.version,
		Dispositivo: dispositivoHola{ID: disp.ID, Nombre: disp.Nombre}})
	if err := m.escribir(ctx, c, saludo); err != nil {
		return
	}

	// Lectura con bucle propio: atiende pong y cierre, y corta con 1009 si
	// el cliente manda más de LimiteLectura. (CloseRead deja colgado el
	// manejador ante un mensaje que nadie lee.)
	finLectura := make(chan struct{})
	go func() {
		defer close(finLectura)
		for {
			if _, _, err := c.Read(ctx); err != nil {
				return
			}
		}
	}()

	tic := time.NewTicker(m.op.IntervaloPing)
	defer tic.Stop()
	for {
		select {
		case <-cortar:
			_ = c.Close(websocket.StatusGoingAway, "")
			return
		case <-finLectura:
			return
		case <-ctx.Done():
			return
		case b := <-mensajes:
			if err := m.escribir(ctx, c, b); err != nil {
				return
			}
		case <-tic.C:
			pctx, cancelarPing := context.WithTimeout(ctx, m.op.EsperaPing)
			err := c.Ping(pctx)
			cancelarPing()
			if err != nil {
				m.logger.Debug("ws: el cliente no contestó el ping", "dispositivo_id", disp.ID)
				return
			}
		}
	}
}

// sigueValida vuelve a verificar la cookie del pedido: tiene que seguir
// siendo el token vigente del mismo dispositivo.
func (m *manejador) sigueValida(ctx context.Context, r *http.Request, cookie string, id int64) bool {
	ck, err := r.Cookie(cookie)
	if err != nil || ck.Value == "" {
		return false
	}
	d, err := m.ses.Verificar(ctx, registro.Secreto(ck.Value))
	if err != nil {
		if !errors.Is(err, sesion.ErrSinSesion) {
			m.logger.Error("ws: no se pudo volver a verificar la sesión", "error", err)
		}
		return false
	}
	return d.ID == id
}

func (m *manejador) escribir(ctx context.Context, c *websocket.Conn, b []byte) error {
	wctx, cancelar := context.WithTimeout(ctx, esperaEscritura)
	defer cancelar()
	return c.Write(wctx, websocket.MessageText, b)
}
