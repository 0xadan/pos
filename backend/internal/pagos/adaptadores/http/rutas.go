// Package http expone la API JSON de CUITs de monotributo y cuentas de cobro
// (RF-07, RN-21, RNF-08, T-PC1-23).
package http

import (
	"errors"
	"log/slog"
	"net/http"
	"pos/backend/internal/shared/usuarios"
	"strconv"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

type manejador struct {
	svc    *servicio.Servicio
	logger *slog.Logger
}

// Rutas registra los endpoints /api/cuits y /api/cuentas-cobro en el mux.
func Rutas(svc *servicio.Servicio, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{svc: svc, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/cuits", m.listarCuits)
		mux.HandleFunc("POST /api/cuits", m.crearCuit)
		mux.HandleFunc("PUT /api/cuits/{cuit}", m.modificarCuit)
		mux.HandleFunc("POST /api/cuits/{cuit}/baja", m.bajaCuit)
		mux.HandleFunc("POST /api/cuits/{cuit}/reactivar", m.reactivarCuit)

		mux.HandleFunc("GET /api/cuentas-cobro", m.listarCuentas)
		mux.HandleFunc("POST /api/cuentas-cobro", m.crearCuenta)
		mux.HandleFunc("PUT /api/cuentas-cobro/{id}", m.modificarCuenta)
		mux.HandleFunc("POST /api/cuentas-cobro/{id}/baja", m.bajaCuenta)
		mux.HandleFunc("POST /api/cuentas-cobro/{id}/reactivar", m.reactivarCuenta)

		mux.HandleFunc("POST /api/cuentas-cobro/{id}/mp", m.conectarMP)
		mux.HandleFunc("POST /api/cuentas-cobro/{id}/mp/verificar", m.verificarMP)
		mux.HandleFunc("GET /api/cuentas-cobro/{id}/mp/sucursales", m.sucursalesMP)
		mux.HandleFunc("GET /api/cuentas-cobro/{id}/mp/cajas", m.cajasMP)
		mux.HandleFunc("PUT /api/cuentas-cobro/{id}/mp/caja", m.elegirCajaMP)
		mux.HandleFunc("GET /api/cuentas-cobro/{id}/mp/terminales", m.terminalesMP)
		mux.HandleFunc("PUT /api/cuentas-cobro/{id}/mp/terminal", m.guardarTerminalMP)
		mux.HandleFunc("POST /api/cuentas-cobro/{id}/mp/quitar", m.quitarMP)

		mux.HandleFunc("GET /api/cuentas-cobro/{id}/comisiones", m.listarComisiones)
		mux.HandleFunc("POST /api/cuentas-cobro/{id}/comisiones", m.cargarComision)

		mux.HandleFunc("GET /api/cobros-recibidos", m.listarCobrosRecibidos)
		mux.HandleFunc("GET /api/cobros-recibidos/cierre-z", m.vistaPreviaCierre)
		mux.HandleFunc("POST /api/cobros-recibidos/actualizar", m.actualizarCobrosRecibidos)
		mux.HandleFunc("GET /api/transferencias-a-elegir", m.transferenciasAElegir)
		mux.HandleFunc("POST /api/transferencias-a-elegir/{pago}", m.elegirTransferencia)
		mux.HandleFunc("PUT /api/cuentas-cobro/{id}/cobros", m.configurarCobrosCuenta)
		mux.HandleFunc("PUT /api/cuentas-cobro/{id}/facturacion", m.configurarFacturacionCuenta)
		mux.HandleFunc("GET /api/cobros-recibidos/{id}/dudas", m.dudasCobro)
		mux.HandleFunc("POST /api/cobros-recibidos/{id}/facturar", m.facturarCobro)
		mux.HandleFunc("POST /api/cobros-recibidos/{id}/no-es-venta", m.noEsVentaCobro)
		mux.HandleFunc("POST /api/cobros-recibidos/{id}/volver-a-revisar", m.volverARevisarCobro)
	}
}

func estadoDe(codigo string) int {
	switch codigo {
	case dominio.CodigoDatosInvalidos, dominio.CodigoPINFormato:
		return http.StatusBadRequest
	case dominio.CodigoPINIncorrecto:
		return http.StatusForbidden
	case dominio.CodigoNoExiste:
		return http.StatusNotFound
	default:
		return http.StatusConflict
	}
}

func (m *manejador) responderFallo(w http.ResponseWriter, r *http.Request, err error) {
	if usuarios.ResponderBloqueado(w, err) {
		return
	}
	if errors.Is(err, dominio.ErrTransicionCobroRecibido) {
		servidor.ResponderError(w, http.StatusConflict, "transicion_no_permitida", "Ese cobro no se puede pasar a ese estado.")
		return
	}
	if e, ok := errors.AsType[*dominio.Error](err); ok {
		servidor.ResponderError(w, estadoDe(e.Codigo), e.Codigo, e.Mensaje)
		return
	}
	m.logger.Error("pagos: error interno", "metodo", r.Method, "ruta", r.URL.Path, "error", err)
	servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", "Algo falló. Probá de nuevo.")
}

type cuitSalida struct {
	CUIT        string `json:"cuit"`
	RazonSocial string `json:"razon_social"`
	Activo      bool   `json:"activo"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func salidaCuit(c dominio.CuitMonotributo) cuitSalida {
	return cuitSalida{
		CUIT:        c.CUIT,
		RazonSocial: c.RazonSocial,
		Activo:      c.Activo,
		CreatedAt:   db.Fecha(c.CreatedAt),
		UpdatedAt:   db.Fecha(c.UpdatedAt),
	}
}

type cuentaSalida struct {
	ID                  int64   `json:"id"`
	CUIT                string  `json:"cuit"`
	Tipo                string  `json:"tipo"`
	Nombre              string  `json:"nombre"`
	Alias               *string `json:"alias"`
	CVU                 *string `json:"cvu"`
	TerminalID          *string `json:"terminal_id"`
	AdmiteTransferencia bool    `json:"admite_transferencia"`
	AdmiteQR            bool    `json:"admite_qr"`
	AdmiteTarjeta       bool    `json:"admite_tarjeta"`
	// Las dos tarjetas por separado.
	AdmiteTarjetaManual bool    `json:"admite_tarjeta_manual"`
	AdmitePoint         bool    `json:"admite_point"`
	Activo              bool    `json:"activo"`
	CreatedAt           string  `json:"created_at"`
	UpdatedAt           string  `json:"updated_at"`
	MPUserID            *string `json:"mp_user_id"`
	MPStoreID           *string `json:"mp_store_id"`
	MPExternalPosID     *string `json:"mp_external_pos_id"`
	VerCobros           bool    `json:"ver_cobros"`
	SonidoCobros        bool    `json:"sonido_cobros"`
	// Conexión con Mercado Pago (null hasta la primera consulta; nunca el token).
	MPEstado   *string `json:"mp_estado"`
	ProbadaEn  *string `json:"probada_en"`
	UltimaOKEn *string `json:"ultima_ok_en"`
	MPCUIT     *string `json:"mp_cuit"`
	// Facturación automática de cobros recibidos (RF-81). Pausada = tiene rubro y está apagada.
	FacturarAutomatico bool    `json:"facturar_automatico"`
	FacturarDesde      *string `json:"facturar_desde"`
	RubroID            *int64  `json:"rubro_id"`
	Pausada            bool    `json:"pausada"`
	// El token nunca sale; una cuenta MP siempre lo tiene (migración 0014).
	TieneToken bool `json:"tiene_token"`
}

func salidaCuenta(c dominio.CuentaCobro) cuentaSalida {
	var desde *string
	if c.FacturarDesde != nil {
		f := db.Fecha(*c.FacturarDesde)
		desde = &f
	}
	opcional := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}
	fecha := func(t *time.Time) *string {
		if t == nil {
			return nil
		}
		f := db.Fecha(*t)
		return &f
	}
	return cuentaSalida{
		MPEstado:            opcional(c.Conexion.Estado),
		ProbadaEn:           fecha(c.Conexion.ProbadaEn),
		UltimaOKEn:          fecha(c.Conexion.UltimaOK),
		MPCUIT:              opcional(c.Conexion.CUIT),
		FacturarAutomatico:  c.FacturarAutomatico,
		FacturarDesde:       desde,
		RubroID:             c.RubroID,
		Pausada:             !c.FacturarAutomatico && c.FacturarDesde != nil,
		ID:                  c.ID,
		CUIT:                c.CUIT,
		Tipo:                string(c.Tipo),
		Nombre:              c.Nombre,
		Alias:               c.Alias,
		CVU:                 c.CVU,
		TerminalID:          c.TerminalID,
		AdmiteTransferencia: c.AdmiteTransferencia,
		AdmiteQR:            c.AdmiteQR,
		AdmiteTarjeta:       c.AdmiteTarjeta,
		AdmiteTarjetaManual: c.AdmiteTarjeta && !c.SinTarjetaManual,
		AdmitePoint:         c.AdmiteTarjeta && !c.SinPoint,
		Activo:              c.Activo,
		CreatedAt:           db.Fecha(c.CreatedAt),
		UpdatedAt:           db.Fecha(c.UpdatedAt),
		MPUserID:            c.MPUserID,
		MPStoreID:           c.MPStoreID,
		MPExternalPosID:     c.MPExternalPosID,
		VerCobros:           c.VerCobros,
		SonidoCobros:        c.SonidoCobros,
		TieneToken:          c.Tipo == dominio.TipoCuentaMP,
	}
}

type cuitEntrada struct {
	CUIT        string            `json:"cuit"`
	RazonSocial string            `json:"razon_social"`
	PIN         *registro.Secreto `json:"pin"`
}

type modificarCuitEntrada struct {
	RazonSocial string            `json:"razon_social"`
	PIN         *registro.Secreto `json:"pin"`
}

type pinEntrada struct {
	PIN *registro.Secreto `json:"pin"`
}

type cuentaEntrada struct {
	CUIT                string            `json:"cuit"`
	Tipo                string            `json:"tipo"`
	Nombre              string            `json:"nombre"`
	Alias               *string           `json:"alias"`
	CVU                 *string           `json:"cvu"`
	TerminalID          *string           `json:"terminal_id"`
	AdmiteTransferencia bool              `json:"admite_transferencia"`
	AdmiteQR            bool              `json:"admite_qr"`
	AdmiteTarjeta       bool              `json:"admite_tarjeta"`
	AdmiteTarjetaManual *bool             `json:"admite_tarjeta_manual"`
	AdmitePoint         *bool             `json:"admite_point"`
	PIN                 *registro.Secreto `json:"pin"`
}

func leerPIN(p *registro.Secreto) registro.Secreto {
	if p == nil {
		return ""
	}
	return *p
}

func (m *manejador) listarCuits(w http.ResponseWriter, r *http.Request) {
	incluirBajas := r.URL.Query().Get("incluir_bajas") == "1" || r.URL.Query().Get("incluir_bajas") == "true"
	lista, err := m.svc.ListarCuits(r.Context(), incluirBajas)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]cuitSalida, 0, len(lista))
	for _, c := range lista {
		out = append(out, salidaCuit(c))
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cuits": out})
}

func (m *manejador) crearCuit(w http.ResponseWriter, r *http.Request) {
	var e cuitEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos del CUIT no son válidos."))
		return
	}
	c, err := m.svc.CrearCuit(r.Context(), dominio.DatosCuitMonotributo{
		CUIT:        e.CUIT,
		RazonSocial: e.RazonSocial,
	}, leerPIN(e.PIN))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, map[string]any{"cuit": salidaCuit(c)})
}

func (m *manejador) modificarCuit(w http.ResponseWriter, r *http.Request) {
	var e modificarCuitEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos del CUIT no son válidos."))
		return
	}
	c, err := m.svc.ModificarCuit(r.Context(), r.PathValue("cuit"), e.RazonSocial, leerPIN(e.PIN))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cuit": salidaCuit(c)})
}

func (m *manejador) bajaCuit(w http.ResponseWriter, r *http.Request) {
	var e pinEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
		return
	}
	c, err := m.svc.BajaCuit(r.Context(), r.PathValue("cuit"), leerPIN(e.PIN))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cuit": salidaCuit(c)})
}

func (m *manejador) reactivarCuit(w http.ResponseWriter, r *http.Request) {
	var e pinEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
		return
	}
	c, err := m.svc.ReactivarCuit(r.Context(), r.PathValue("cuit"), leerPIN(e.PIN))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cuit": salidaCuit(c)})
}

func (m *manejador) listarCuentas(w http.ResponseWriter, r *http.Request) {
	incluirBajas := r.URL.Query().Get("incluir_bajas") == "1" || r.URL.Query().Get("incluir_bajas") == "true"
	medio := r.URL.Query().Get("medio")
	lista, err := m.svc.ListarCuentas(r.Context(), incluirBajas, medio)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]cuentaSalida, 0, len(lista))
	for _, c := range lista {
		out = append(out, salidaCuenta(c))
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cuentas": out})
}

func (m *manejador) crearCuenta(w http.ResponseWriter, r *http.Request) {
	var e cuentaEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos de la cuenta de cobro no son válidos."))
		return
	}
	c, err := m.svc.CrearCuenta(r.Context(), e.tarjetas(dominio.DatosCuentaCobro{
		CUIT:                e.CUIT,
		Tipo:                dominio.TipoCuenta(e.Tipo),
		Nombre:              e.Nombre,
		Alias:               e.Alias,
		CVU:                 e.CVU,
		TerminalID:          e.TerminalID,
		AdmiteTransferencia: e.AdmiteTransferencia,
		AdmiteQR:            e.AdmiteQR,
		AdmiteTarjeta:       e.AdmiteTarjeta,
	}), leerPIN(e.PIN))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, map[string]any{"cuenta": salidaCuenta(c)})
}

// tarjetas aplica admite_tarjeta_manual y admite_point. Sin ninguno de los dos, vale admite_tarjeta; con uno
// solo, el otro toma admite_tarjeta.
func (e cuentaEntrada) tarjetas(d dominio.DatosCuentaCobro) dominio.DatosCuentaCobro {
	if e.AdmiteTarjetaManual == nil && e.AdmitePoint == nil {
		return d
	}
	manual, point := e.AdmiteTarjeta, e.AdmiteTarjeta
	if e.AdmiteTarjetaManual != nil {
		manual = *e.AdmiteTarjetaManual
	}
	if e.AdmitePoint != nil {
		point = *e.AdmitePoint
	}
	d.AdmiteTarjeta, d.SinTarjetaManual, d.SinPoint, d.TarjetaElegida = manual || point, !manual, !point, true
	return d
}

func leerID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		servidor.ResponderError(w, http.StatusBadRequest, dominio.CodigoDatosInvalidos, "El identificador de cuenta no es válido.")
		return 0, false
	}
	return id, true
}

func (m *manejador) modificarCuenta(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}
	var e cuentaEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos de la cuenta de cobro no son válidos."))
		return
	}
	c, err := m.svc.ModificarCuenta(r.Context(), id, e.tarjetas(dominio.DatosCuentaCobro{
		CUIT:                e.CUIT,
		Tipo:                dominio.TipoCuenta(e.Tipo),
		Nombre:              e.Nombre,
		Alias:               e.Alias,
		CVU:                 e.CVU,
		TerminalID:          e.TerminalID,
		AdmiteTransferencia: e.AdmiteTransferencia,
		AdmiteQR:            e.AdmiteQR,
		AdmiteTarjeta:       e.AdmiteTarjeta,
	}), leerPIN(e.PIN))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cuenta": salidaCuenta(c)})
}

func (m *manejador) bajaCuenta(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}
	var e pinEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
		return
	}
	c, err := m.svc.BajaCuenta(r.Context(), id, leerPIN(e.PIN))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cuenta": salidaCuenta(c)})
}

func (m *manejador) reactivarCuenta(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}
	var e pinEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
		return
	}
	c, err := m.svc.ReactivarCuenta(r.Context(), id, leerPIN(e.PIN))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cuenta": salidaCuenta(c)})
}
