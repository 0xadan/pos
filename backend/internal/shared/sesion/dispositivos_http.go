package sesion

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"rsc.io/qr"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/usuarios"
)

// Configuración › Dispositivos, en la PC (RF-23). Solo el Dueño (permisos.Vedadas).

// Estados del acceso desde los celulares.
const (
	AccesoListo         = "listo"
	AccesoSinConfigurar = "sin_configurar"
	AccesoConProblema   = "con_problema"
)

// EstadoAcceso dice si la entrada de celulares está andando y en qué dirección.
type EstadoAcceso struct {
	Estado    string `json:"estado"`
	Direccion string `json:"direccion"`
}

// avisoDispositivos le avisa a la caja que cambió la lista o el código. No lleva datos.
const avisoDispositivos = "dispositivos_cambio"

// Publicador manda un aviso a las pantallas (lo cumple *tiemporeal.Difusor).
type Publicador interface {
	Publicar(tipo string, datos any) error
}

// PINDueno pide el PIN del Dueño (lo cumple *usuarios.Servicio).
type PINDueno interface {
	RequierePIN(ctx context.Context, s usuarios.Solicitud) (usuarios.Autorizacion, error)
	ResponderErrorPINDe(ctx context.Context, w http.ResponseWriter, err error, usuarioID int64) bool
}

const (
	msjAccesoSinConfigurar = "Falta preparar en esta PC el acceso desde el celular."
	msjAccesoConProblema   = "El acceso desde celulares no está andando. Miralo en Diagnóstico."
	msjCelularNoExiste     = "Ese celular ya no está en la lista."
)

type dispositivos struct {
	cel    *Celulares
	cod    *Codigos
	pin    PINDueno
	acceso func() EstadoAcceso
	pub    Publicador
	logger *slog.Logger
}

// RutasDispositivos registra la lista, el código y la baja (nil logger = slog.Default()).
func RutasDispositivos(c *Celulares, cod *Codigos, u PINDueno, acceso func() EstadoAcceso, p Publicador,
	logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &dispositivos{cel: c, cod: cod, pin: u, acceso: acceso, pub: p, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/dispositivos", m.listar)
		mux.HandleFunc("POST /api/dispositivos/codigo", m.codigo)
		mux.HandleFunc("POST /api/dispositivos/codigo/anular", m.anular)
		mux.HandleFunc("POST /api/dispositivos/{id}/baja", m.baja)
	}
}

type celularJSON struct {
	ID          int64   `json:"id"`
	Nombre      string  `json:"nombre"`
	VinculadoEn string  `json:"vinculado_en"`
	UltimoUso   *string `json:"ultimo_uso"`
}

type cajaJSON struct {
	VinculadoEn string `json:"vinculado_en"`
}

type listaDispositivosJSON struct {
	Acceso        EstadoAcceso `json:"acceso"`
	CodigoVenceEn *string      `json:"codigo_vence_en"`
	// El quinto error lo anuló; vale hasta pedir otro o anular a mano. El celular no se entera (codigo_invalido).
	CodigoAnuladoPorErrores bool          `json:"codigo_anulado_por_errores"`
	Caja                    *cajaJSON     `json:"caja"`
	Dispositivos            []celularJSON `json:"dispositivos"`
}

func (m *dispositivos) listar(w http.ResponseWriter, r *http.Request) {
	cs, err := m.cel.Listar(r.Context())
	if err != nil {
		m.interno(w, "listar los celulares", err)
		return
	}
	caja, err := m.cel.CajaVinculadaEn(r.Context())
	if err != nil {
		m.interno(w, "leer la caja", err)
		return
	}
	out := listaDispositivosJSON{Acceso: m.acceso(), CodigoAnuladoPorErrores: m.cod.AnuladoPorErrores(),
		Dispositivos: make([]celularJSON, 0, len(cs))}
	if caja != nil {
		out.Caja = &cajaJSON{VinculadoEn: db.Fecha(*caja)}
	}
	if v, hay := m.cod.VenceEn(); hay {
		f := db.Fecha(v)
		out.CodigoVenceEn = &f
	}
	for _, c := range cs {
		j := celularJSON{ID: c.ID, Nombre: c.Nombre, VinculadoEn: db.Fecha(c.VinculadoEn)}
		if c.UltimoUso != nil {
			f := db.Fecha(*c.UltimoUso)
			j.UltimoUso = &f
		}
		out.Dispositivos = append(out.Dispositivos, j)
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

type pedidoPINDueno struct {
	PIN registro.Secreto `json:"pin"`
}

// autorizar lee y comprueba el PIN. Con siempre lo exige aunque el Dueño ya esté verificado, y no lo deja verificado: el
// código da un acceso permanente. Sin siempre, es como el resto de la PC (ADR 0133). Escribe la respuesta si no autoriza.
func (m *dispositivos) autorizar(w http.ResponseWriter, r *http.Request, accion string, siempre bool) (usuarios.Autorizacion, operador.Operador, bool) {
	op, hay := operador.De(r.Context())
	if !hay {
		servidor.ResponderError(w, http.StatusUnauthorized, "sin_sesion", msjSinSesion)
		return usuarios.Autorizacion{}, op, false
	}
	var p pedidoPINDueno
	// El error de decodificación no se registra: puede citar el PIN.
	if err := servidor.LeerJSON(w, r, &p); err != nil && !errors.Is(err, io.EOF) {
		servidor.ResponderError(w, http.StatusBadRequest, "datos_invalidos", msjDatosInvalidos)
		return usuarios.Autorizacion{}, op, false
	}
	var aut usuarios.Autorizacion
	err := usuarios.ErrPINRequerido // no escribir nada no es un intento
	if !siempre || strings.TrimSpace(string(p.PIN)) != "" {
		aut, err = m.pin.RequierePIN(r.Context(), usuarios.Solicitud{
			Accion: accion, OperadorID: op.UsuarioID, DispositivoID: op.DispositivoID, PIN: p.PIN,
			SiemprePIN: siempre, SoloEstaAccion: siempre,
		})
	}
	if err != nil {
		// Acá solo llega el Dueño (permisos.Vedadas): el fallo cuenta contra él.
		if !m.pin.ResponderErrorPINDe(r.Context(), w, err, op.UsuarioID) {
			m.interno(w, "autorizar", err)
		}
		return usuarios.Autorizacion{}, op, false
	}
	return aut, op, true
}

type codigoRespuesta struct {
	Codigo  string   `json:"codigo"`
	Enlace  string   `json:"enlace"`
	VenceEn string   `json:"vence_en"`
	QR      []string `json:"qr"`
}

func (m *dispositivos) codigo(w http.ResponseWriter, r *http.Request) {
	acceso := m.acceso()
	switch acceso.Estado {
	case AccesoListo:
	case AccesoSinConfigurar:
		servidor.ResponderError(w, http.StatusConflict, "acceso_sin_configurar", msjAccesoSinConfigurar)
		return
	default:
		servidor.ResponderError(w, http.StatusConflict, "acceso_con_problema", msjAccesoConProblema)
		return
	}
	if _, _, ok := m.autorizar(w, r, AccionDispositivoVinculado, true); !ok {
		return
	}
	c := m.cod.Nuevo()
	// El código va en el fragmento: no viaja al servidor ni queda en sus registros.
	enlace := acceso.Direccion + "/#vincular=" + string(c.Codigo)
	matriz, err := matrizQR(enlace)
	if err != nil {
		m.cod.Anular()
		m.interno(w, "armar el QR", err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	servidor.ResponderJSON(w, http.StatusCreated, codigoRespuesta{
		Codigo: string(c.Codigo), Enlace: enlace, VenceEn: db.Fecha(c.VenceEn), QR: matriz,
	})
	m.avisar()
}

// matrizQR devuelve un renglón por fila, con '1' en los cuadros negros y sin el margen blanco.
func matrizQR(texto string) ([]string, error) {
	c, err := qr.Encode(texto, qr.M)
	if err != nil {
		return nil, errors.New("el enlace no entra en un QR") // sin el texto: lleva el código
	}
	filas := make([]string, c.Size)
	for y := range filas {
		b := make([]byte, c.Size)
		for x := range b {
			b[x] = '0'
			if c.Black(x, y) {
				b[x] = '1'
			}
		}
		filas[y] = string(b)
	}
	return filas, nil
}

func (m *dispositivos) anular(w http.ResponseWriter, _ *http.Request) {
	m.cod.Anular()
	w.WriteHeader(http.StatusNoContent)
	m.avisar()
}

func (m *dispositivos) baja(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		servidor.ResponderError(w, http.StatusNotFound, "no_existe", msjCelularNoExiste)
		return
	}
	aut, op, ok := m.autorizar(w, r, AccionDispositivoRevocado, false)
	if !ok {
		return
	}
	switch err := m.cel.Baja(r.Context(), id, aut, op.UsuarioID, op.DispositivoID); {
	case errors.Is(err, ErrCelularNoExiste):
		servidor.ResponderError(w, http.StatusNotFound, "no_existe", msjCelularNoExiste)
	case err != nil:
		m.interno(w, "dar de baja el celular", err)
	default:
		m.logger.Info("celular dado de baja", "dispositivo_id", id)
		m.avisar()
		w.WriteHeader(http.StatusNoContent)
	}
}

func (m *dispositivos) avisar() { avisarDispositivos(m.pub, m.logger) }

func avisarDispositivos(p Publicador, logger *slog.Logger) {
	if err := p.Publicar(avisoDispositivos, struct{}{}); err != nil {
		logger.Warn("no se pudo avisar el cambio de dispositivos", "error", err)
	}
}

func (m *dispositivos) interno(w http.ResponseWriter, que string, err error) {
	m.logger.Error("dispositivos: "+que, "error", err)
	servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", msjErrorInterno)
}
