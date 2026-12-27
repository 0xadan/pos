// Package http expone /api/fiscal/cuits… (RF-09, RN-21, RNF-04). Nunca devuelve
// certificado, clave, token ni sign, y no los escribe en los logs.
package http

import (
	"errors"
	"log/slog"
	"net/http"
	"pos/backend/internal/shared/usuarios"
	"strings"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

type manejador struct {
	svc    *servicio.Servicio
	conc   *servicio.Conciliador // T-PC5-08
	logger *slog.Logger
}

// Rutas registra los endpoints fiscales en el mux.
func Rutas(svc *servicio.Servicio, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{svc: svc, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/fiscal/cuits", m.listar)
		mux.HandleFunc("PUT /api/fiscal/cuits/{cuit}", m.guardarDatos)
		mux.HandleFunc("POST /api/fiscal/cuits/{cuit}/certificado", m.cargarCertificado)
		mux.HandleFunc("POST /api/fiscal/cuits/{cuit}/wsaa/probar", m.probar)
		mux.HandleFunc("GET /api/fiscal/cuits/{cuit}/rubros", m.leerRubros)
		mux.HandleFunc("PUT /api/fiscal/cuits/{cuit}/rubros", m.guardarRubros)
		mux.HandleFunc("GET /api/fiscal/condiciones-iva", m.condicionesIVA)
		mux.HandleFunc("GET /api/fiscal/comprobantes", m.listarComprobantes)
		mux.HandleFunc("PUT /api/fiscal/comprobantes/{id}/entrega", m.registrarEntrega)
		// T-PC3-09: tope anual del monotributo.
		mux.HandleFunc("GET /api/fiscal/tope", m.resumenTope)
		mux.HandleFunc("GET /api/fiscal/topes", m.listarTopes)
		mux.HandleFunc("POST /api/fiscal/topes", m.altaTope)
		mux.HandleFunc("PUT /api/fiscal/topes/{id}", m.editarTope)
		// T-NUE-102: lo facturado fuera del sistema, para el tope.
		mux.HandleFunc("GET /api/fiscal/cuits/{cuit}/facturado-externo", m.listarFacturadoExterno)
		mux.HandleFunc("PUT /api/fiscal/cuits/{cuit}/facturado-externo/{mes}", m.guardarFacturadoExterno)
		mux.HandleFunc("POST /api/fiscal/cuits/{cuit}/facturado-externo/{mes}/borrar", m.borrarFacturadoExterno)
		mux.HandleFunc("POST /api/fiscal/cuits/{cuit}/facturado-externo/nada", m.sinFacturadoExterno)
		// T-PC3-08: contingencia fiscal.
		mux.HandleFunc("GET /api/fiscal/pendientes", m.pendientes)
		mux.HandleFunc("POST /api/fiscal/pendientes/{id}/reintentar", m.reintentar) // T-DIS-06
		mux.HandleFunc("POST /api/fiscal/comprobantes/{id}/receptor", m.receptor)
		mux.HandleFunc("POST /api/fiscal/comprobantes/{id}/reenviar", m.reenviar)
		mux.HandleFunc("POST /api/fiscal/comprobantes/{id}/descartar", m.descartar)
		mux.HandleFunc("POST /api/fiscal/comprobantes/{id}/destrabar", m.destrabar)
		// T-PC3-11: Nota de Crédito de un cobro recibido.
		mux.HandleFunc("POST /api/fiscal/cobros-recibidos/{id}/nota-credito", m.notaCreditoCobro)
		// T-NUE-40: Nota de Crédito de una venta sin devolución.
		mux.HandleFunc("POST /api/ventas/{id}/comprobantes/{cid}/nota-credito", m.notaCreditoVenta)
		mux.HandleFunc("POST /api/fiscal/comprobantes/{id}/nota-credito", m.notaCreditoCuenta)
		mux.HandleFunc("GET /api/ventas/{id}/factura-de-nuevo", m.opcionesFacturaDeNuevo)
		mux.HandleFunc("POST /api/ventas/{id}/factura-de-nuevo", m.facturaDeNuevo)
	}
}

func estadoDe(codigo string) int {
	switch codigo {
	case dominio.CodigoDatosInvalidos, dominio.ErrEntregaInvalida.Codigo, dominio.CodigoPINFormato, servicio.CodigoRubrosVacios:
		return http.StatusBadRequest
	case dominio.CodigoPINIncorrecto, dominio.CodigoSinPermiso:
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
	if c, ok := errors.AsType[*servicio.ConflictoARCA](err); ok {
		responderConflicto(w, c)
		return
	}
	if a, ok := errors.AsType[*servicio.AtrasadasSinConfirmar](err); ok {
		responderAtrasadas(w, a)
		return
	}
	if e, ok := errors.AsType[*dominio.Error](err); ok {
		// Los códigos de la API van en minúscula (T-PC3-08): NO_TRABADO se informa como no_trabado.
		codigo := strings.ToLower(e.Codigo)
		servidor.ResponderError(w, estadoDe(codigo), codigo, e.Mensaje)
		return
	}
	// Solo el tipo de ruta y el error: nunca el cuerpo del pedido.
	m.logger.Error("fiscal: error interno", "metodo", r.Method, "ruta", r.Pattern, "error", err)
	servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", "Algo falló. Probá de nuevo.")
}

// responderAtrasadas es el 409 facturas_atrasadas: las que saldrían solas van dentro del objeto de error.
func responderAtrasadas(w http.ResponseWriter, a *servicio.AtrasadasSinConfirmar) {
	type factura struct {
		VentaID       *int64 `json:"venta_id"`
		PagoID        *int64 `json:"pago_id"`
		Cobrado       string `json:"cobrado"`
		MontoCentavos int64  `json:"monto_centavos"`
	}
	idONada := func(id int64) *int64 {
		if id == 0 {
			return nil
		}
		return &id
	}
	fs := make([]factura, 0, len(a.Facturas))
	for _, f := range a.Facturas {
		fs = append(fs, factura{VentaID: idONada(f.VentaID), PagoID: idONada(f.PagoID), Cobrado: db.Fecha(f.Cobrado), MontoCentavos: int64(f.MontoCentavos)})
	}
	servidor.ResponderJSON(w, http.StatusConflict, map[string]any{"error": map[string]any{
		"codigo": dominio.ErrFacturasAtrasadas.Codigo, "mensaje": dominio.ErrFacturasAtrasadas.Mensaje,
		"facturas": fs, "total_centavos": int64(a.Total())}})
}

func (m *manejador) cuerpoInvalido(w http.ResponseWriter) {
	servidor.ResponderError(w, http.StatusBadRequest, dominio.CodigoDatosInvalidos, "Los datos no son válidos.")
}

type certificadoSalida struct {
	Estado        string  `json:"estado"`
	Vence         *string `json:"vence"`
	DiasRestantes int     `json:"dias_restantes"`
	Huella        string  `json:"huella"`
	CargadoEn     *string `json:"cargado_en"`
}

type cuitSalida struct {
	CUIT              string            `json:"cuit"`
	RazonSocial       string            `json:"razon_social"`
	Activo            bool              `json:"activo"`
	Domicilio         string            `json:"domicilio"`
	InicioActividades string            `json:"inicio_actividades"`
	IIBB              string            `json:"iibb"`
	PuntoVenta        *int              `json:"punto_venta"`
	Categoria         string            `json:"categoria"`
	Certificado       certificadoSalida `json:"certificado"`
	ProbadoEn         *string           `json:"probado_en"`
}

func (m *manejador) salida(c dominio.CuitFiscal) cuitSalida {
	estado, dias := dominio.EstadoCertificado(c.CertVence, m.svc.Ahora())
	cert := certificadoSalida{Estado: string(estado), DiasRestantes: dias, Huella: c.CertHuella}
	if !c.CertVence.IsZero() {
		v := db.Fecha(c.CertVence)
		cert.Vence = &v
	}
	cert.CargadoEn = fechaONada(c.CertCargadoEn)
	return cuitSalida{
		CUIT: c.CUIT, RazonSocial: c.RazonSocial, Activo: c.Activo,
		Domicilio: c.Domicilio, InicioActividades: c.InicioActividades, IIBB: c.IIBB,
		PuntoVenta: c.PuntoVenta, Categoria: c.Categoria, Certificado: cert,
		ProbadoEn: fechaONada(c.ProbadoEn),
	}
}

func fechaONada(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	f := db.Fecha(t)
	return &f
}

func (m *manejador) listar(w http.ResponseWriter, r *http.Request) {
	lista, err := m.svc.ListarFiscal(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]cuitSalida, 0, len(lista))
	for _, c := range lista {
		out = append(out, m.salida(c))
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"entorno": m.svc.Entorno(), "cuits": out})
}

type datosEntrada struct {
	Domicilio         string           `json:"domicilio"`
	InicioActividades string           `json:"inicio_actividades"`
	IIBB              string           `json:"iibb"`
	PuntoVenta        *int             `json:"punto_venta"`
	Categoria         string           `json:"categoria"`
	PIN               registro.Secreto `json:"pin"`
	// ConfirmarAtrasadas: el Dueño vio las facturas en espera que van a salir (409 facturas_atrasadas).
	ConfirmarAtrasadas bool `json:"confirmar_atrasadas"`
}

func (m *manejador) guardarDatos(w http.ResponseWriter, r *http.Request) {
	var e datosEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.cuerpoInvalido(w)
		return
	}
	c, err := m.svc.GuardarDatos(r.Context(), r.PathValue("cuit"), dominio.DatosFiscalesCuit{
		Domicilio: e.Domicilio, InicioActividades: e.InicioActividades, IIBB: e.IIBB,
		PuntoVenta: e.PuntoVenta, Categoria: e.Categoria,
	}, e.PIN, e.ConfirmarAtrasadas)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cuit": m.salida(c)})
}

type certificadoEntrada struct {
	CertPEM  string           `json:"cert_pem"`
	ClavePEM registro.Secreto `json:"clave_pem"`
	PIN      registro.Secreto `json:"pin"`
	// ConfirmarAtrasadas: igual que en los datos fiscales.
	ConfirmarAtrasadas bool `json:"confirmar_atrasadas"`
}

func (m *manejador) cargarCertificado(w http.ResponseWriter, r *http.Request) {
	var e certificadoEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.cuerpoInvalido(w)
		return
	}
	c, err := m.svc.CargarCertificado(r.Context(), r.PathValue("cuit"), []byte(e.CertPEM), e.ClavePEM, e.PIN, e.ConfirmarAtrasadas)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cuit": m.salida(c)})
}

func (m *manejador) probar(w http.ResponseWriter, r *http.Request) {
	ta, err := m.svc.ProbarConexion(r.Context(), r.PathValue("cuit"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]string{"vence": db.Fecha(ta.Vence), "entorno": m.svc.Entorno()})
}

type rubrosEntrada struct {
	RubroIDs []int64          `json:"rubro_ids"`
	PIN      registro.Secreto `json:"pin"`
}

func (m *manejador) leerRubros(w http.ResponseWriter, r *http.Request) {
	ids, err := m.svc.RubrosDelCuit(r.Context(), r.PathValue("cuit"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"rubro_ids": ids})
}

func (m *manejador) guardarRubros(w http.ResponseWriter, r *http.Request) {
	var e rubrosEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.cuerpoInvalido(w)
		return
	}
	ids, err := m.svc.GuardarRubros(r.Context(), r.PathValue("cuit"), e.RubroIDs, e.PIN)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"rubro_ids": ids})
}

func (m *manejador) condicionesIVA(w http.ResponseWriter, r *http.Request) {
	var lista []dominio.CondicionIVA
	err := m.svc.LeerBase(r.Context(), func(q db.Ejecutor) (err error) {
		lista, err = m.svc.CondicionesIVA(r.Context(), q)
		return err
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	type c struct {
		ID          int    `json:"id"`
		Descripcion string `json:"descripcion"`
	}
	out := make([]c, 0, len(lista))
	for _, x := range lista {
		out = append(out, c{ID: x.ID, Descripcion: x.Desc})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"condiciones": out})
}
