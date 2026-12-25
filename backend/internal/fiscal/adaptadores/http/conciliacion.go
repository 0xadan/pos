package http

import (
	"log/slog"
	"net/http"
	"regexp"

	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// Conciliación del mes y exportación para el contador (T-PC5-08, RF-48, RF-89). Solo lectura de la base local.

// RutasConciliacion registra GET /api/fiscal/conciliacion, /api/fiscal/exportacion/comprobantes y /api/fiscal/exportacion/paquete.
func RutasConciliacion(c *servicio.Conciliador, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{conc: c, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/fiscal/conciliacion", m.conciliacion)
		mux.HandleFunc("GET /api/fiscal/exportacion/comprobantes", m.exportarComprobantes)
		mux.HandleFunc("GET /api/fiscal/exportacion/paquete", m.exportarPaquete)
	}
}

var reCuitParam = regexp.MustCompile(`^[0-9]{11}$`)

// parametrosMes lee mes (obligatorio) y cuit (opcional, 11 dígitos).
func (m *manejador) parametrosMes(w http.ResponseWriter, r *http.Request) (mes, cuit string, ok bool) {
	q := r.URL.Query()
	mes, cuit = q.Get("mes"), q.Get("cuit")
	if cuit != "" && !reCuitParam.MatchString(cuit) {
		m.cuerpoInvalido(w)
		return "", "", false
	}
	return mes, cuit, true
}

type totalesSalida struct {
	CUIT           string          `json:"cuit"`
	RazonSocial    string          `json:"razon_social"`
	Facturas       int64           `json:"facturas_centavos"`
	NotasCredito   int64           `json:"notas_credito_centavos"`
	Facturado      int64           `json:"facturado_centavos"`
	FacturadoPorC  int64           `json:"facturado_por_c_centavos"`
	CobradoDigital int64           `json:"cobrado_digital_centavos"`
	CantFacturas   int             `json:"facturas_cantidad"`
	CantNC         int             `json:"notas_credito_cantidad"`
	Tope           *topeCuitSalida `json:"tope"`
}

type topeCuitSalida struct {
	TopeAnual    *int64 `json:"tope_anual_centavos"`
	Facturado12M int64  `json:"facturado_12_meses_centavos"`
	EnTramite    int64  `json:"en_tramite_centavos"`
	Nivel        string `json:"nivel"`
	PorcentajePB *int64 `json:"porcentaje_pb"`
}

type inconsistenciaSalida struct {
	Tipo             string   `json:"tipo"`
	CUIT             string   `json:"cuit"`
	Fecha            string   `json:"fecha"`
	FechaHora        string   `json:"fecha_hora"`
	CuentaNombre     string   `json:"cuenta_nombre,omitempty"`
	Medio            string   `json:"medio,omitempty"`
	NombrePagador    string   `json:"nombre_pagador,omitempty"`
	Detalle          string   `json:"detalle"`
	Monto            int64    `json:"monto_centavos"`
	MontoComprobante *int64   `json:"monto_comprobante_centavos"`
	Acciones         []string `json:"acciones"`
	Pantalla         string   `json:"pantalla"`
	PagoID           int64    `json:"pago_id,omitempty"`
	VentaID          int64    `json:"venta_id,omitempty"`
	VentaNumero      int64    `json:"venta_numero,omitempty"` // numero_ticket de la venta
	CobroRecibidoID  int64    `json:"cobro_recibido_id,omitempty"`
	ComprobanteID    int64    `json:"comprobante_id,omitempty"`
	DevolucionID     int64    `json:"devolucion_id,omitempty"`
	NotaCredito      bool     `json:"nota_credito,omitempty"` // la inconsistencia es de una NC trabada (H16)
	Comprobantes     []int64  `json:"comprobantes,omitempty"` // doble_comprobante: las facturas vigentes del pago
}

type otroMesSalida struct {
	CUIT          string `json:"cuit"`
	PagoID        int64  `json:"pago_id,omitempty"`
	Monto         int64  `json:"monto_centavos"`
	ComprobanteID int64  `json:"comprobante_id"`
	FechaCbte     string `json:"fecha_comprobante"`
}

type ncSalida struct {
	ComprobanteID int64  `json:"comprobante_id"`
	CUIT          string `json:"cuit"`
	Fecha         string `json:"fecha_comprobante"`
	Numero        string `json:"numero"`
	Asociada      string `json:"factura_asociada"`
	Monto         int64  `json:"monto_centavos"`
}

type devolucionSalida struct {
	ID              int64   `json:"id"`
	VentaID         int64   `json:"venta_id"`
	VentaNumero     int64   `json:"venta_numero"`
	CUIT            string  `json:"cuit"`
	Fecha           string  `json:"fecha_hora"`
	Monto           int64   `json:"monto_centavos"`
	DigitalDevuelto int64   `json:"digital_devuelto_centavos"`
	Facturada       bool    `json:"pago_facturado"`
	NotasCredito    int     `json:"notas_credito"`
	EstadoNC        *string `json:"nota_credito_estado"` // null sin NC; con_cae, en_tramite o trabada
}

type consultaSalida struct {
	CuentaID int64  `json:"cuenta_id"`
	CUIT     string `json:"cuit"`
	Nombre   string `json:"nombre"`
	Ultima   string `json:"ultima_consulta_en"` // vacía: todavía no consultó
	Estado   string `json:"estado_consulta"`
}

type medioSalida struct {
	Medio     string `json:"medio"`
	Cobros    int    `json:"cobros"`
	Cobrado   int64  `json:"cobrado_centavos"`
	Facturado int64  `json:"facturado_centavos"`
}

// cobroAnuladoSalida es un cobro de cuenta anulado en el mes cuya plata Mercado Pago había confirmado (RF-89).
type cobroAnuladoSalida struct {
	PagoID        int64  `json:"pago_id"`
	ClienteID     int64  `json:"cliente_id"`
	ClienteNombre string `json:"cliente_nombre"`
	CUIT          string `json:"cuit"`
	CuentaNombre  string `json:"cuenta_nombre"`
	Medio         string `json:"medio"`
	Monto         int64  `json:"monto_centavos"`
	Cobrado       string `json:"cobro_fecha_hora"`
	Anulado       string `json:"anulado_fecha_hora"`
}

type conciliacionSalida struct {
	Mes              string                 `json:"mes"`
	CUIT             string                 `json:"cuit"`
	Aclaracion       string                 `json:"aclaracion_tope"`
	Cuits            []totalesSalida        `json:"cuits"`
	Inconsistencias  []inconsistenciaSalida `json:"inconsistencias"`
	FacturadoOtroMes []otroMesSalida        `json:"facturado_en_otro_mes"`
	NotasCredito     []ncSalida             `json:"notas_credito"`
	Devoluciones     []devolucionSalida     `json:"devoluciones"`
	Consultas        []consultaSalida       `json:"ultima_consulta_cuentas"`
	Medios           []medioSalida          `json:"medios"`
	CobrosAnulados   []cobroAnuladoSalida   `json:"cobros_anulados"`
}

func i64(c dinero.Centavos) int64 { return int64(c) }

func salidaConciliacion(c servicio.Conciliacion) conciliacionSalida {
	o := conciliacionSalida{Mes: string(c.Mes), CUIT: c.CUIT, Aclaracion: c.Aclaracion, Cuits: []totalesSalida{},
		Inconsistencias: []inconsistenciaSalida{}, FacturadoOtroMes: []otroMesSalida{}, NotasCredito: []ncSalida{},
		Devoluciones: []devolucionSalida{}, Consultas: []consultaSalida{}, Medios: []medioSalida{}, CobrosAnulados: []cobroAnuladoSalida{}}
	for _, x := range c.Medios {
		o.Medios = append(o.Medios, medioSalida{Medio: x.Medio, Cobros: x.Cobros, Cobrado: i64(x.Cobrado), Facturado: i64(x.Facturado)})
	}
	for _, x := range c.CobrosAnulados {
		o.CobrosAnulados = append(o.CobrosAnulados, cobroAnuladoSalida{PagoID: x.PagoID, ClienteID: x.ClienteID, ClienteNombre: x.Cliente, CUIT: x.CUIT,
			CuentaNombre: x.Cuenta, Medio: x.Medio, Monto: i64(x.Monto), Cobrado: x.Fecha, Anulado: x.AnuladoEn})
	}
	for _, x := range c.Cuits {
		t := totalesSalida{CUIT: x.CUIT, RazonSocial: x.RazonSocial, Facturas: i64(x.Facturas), NotasCredito: i64(x.NotasCredito),
			Facturado: i64(x.Facturado), FacturadoPorC: i64(x.FacturadoPorC), CobradoDigital: i64(x.CobradoDigital),
			CantFacturas: x.CantFacturas, CantNC: x.CantNC}
		if x.Tope != nil {
			ts := &topeCuitSalida{Facturado12M: i64(x.Tope.Facturado), EnTramite: i64(x.Tope.EnTramite), Nivel: string(x.Tope.Estado.Nivel)}
			if x.Tope.TopeAnualCentavos != nil {
				v := i64(*x.Tope.TopeAnualCentavos)
				pb := int64(x.Tope.Estado.PorcentajePB)
				ts.TopeAnual, ts.PorcentajePB = &v, &pb
			}
			t.Tope = ts
		}
		o.Cuits = append(o.Cuits, t)
	}
	for _, i := range c.Inconsistencias {
		s := inconsistenciaSalida{Tipo: i.Tipo, CUIT: i.CUIT, Fecha: i.Fecha, FechaHora: i.FechaHora, CuentaNombre: i.Cuenta, Medio: i.Medio, NombrePagador: i.NombrePagador, Detalle: i.Detalle, Monto: i64(i.Monto), Acciones: i.Acciones,
			Pantalla: i.Pantalla, PagoID: i.Ref.PagoID, VentaID: i.Ref.VentaID, VentaNumero: i.Ref.VentaNumero, CobroRecibidoID: i.Ref.CobroRecibidoID,
			ComprobanteID: i.Ref.ComprobanteID, DevolucionID: i.Ref.DevolucionID, NotaCredito: i.NotaCredito, Comprobantes: i.Comprobantes}
		if i.MontoComprobante != nil {
			v := i64(*i.MontoComprobante)
			s.MontoComprobante = &v
		}
		o.Inconsistencias = append(o.Inconsistencias, s)
	}
	for _, x := range c.OtroMes {
		o.FacturadoOtroMes = append(o.FacturadoOtroMes, otroMesSalida{CUIT: x.CUIT, PagoID: x.PagoID, Monto: i64(x.Monto), ComprobanteID: x.Comprobante, FechaCbte: x.FechaCbte})
	}
	for _, x := range c.NotasCredito {
		o.NotasCredito = append(o.NotasCredito, ncSalida{ComprobanteID: x.ID, CUIT: x.CUIT, Fecha: x.FechaCbte, Numero: x.Numero, Asociada: x.NumeroAsociado, Monto: i64(x.Monto)})
	}
	for _, x := range c.Devoluciones {
		s := devolucionSalida{ID: x.ID, VentaID: x.VentaID, VentaNumero: x.VentaNumero, CUIT: x.CUIT, Fecha: x.Fecha, Monto: i64(x.Monto),
			DigitalDevuelto: i64(x.DigitalDevuelto), Facturada: x.Facturada, NotasCredito: x.NotasDeCredito}
		if x.EstadoNC != "" {
			e := x.EstadoNC
			s.EstadoNC = &e
		}
		o.Devoluciones = append(o.Devoluciones, s)
	}
	for _, x := range c.Consultas {
		o.Consultas = append(o.Consultas, consultaSalida{CuentaID: x.CuentaID, CUIT: x.CUIT, Nombre: x.Nombre, Ultima: x.Ultima, Estado: x.EstadoConsulta})
	}
	return o
}

// GET /api/fiscal/conciliacion?mes=AAAA-MM[&cuit=...]
func (m *manejador) conciliacion(w http.ResponseWriter, r *http.Request) {
	mes, cuit, ok := m.parametrosMes(w, r)
	if !ok {
		return
	}
	c, err := m.conc.Conciliar(r.Context(), mes, cuit)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaConciliacion(c))
}

func (m *manejador) descargar(w http.ResponseWriter, tipo, nombre string, datos []byte) {
	w.Header().Set("Content-Type", tipo)
	w.Header().Set("Content-Disposition", `attachment; filename="`+nombre+`"`)
	if _, err := w.Write(datos); err != nil {
		m.logger.Warn("fiscal: no se pudo enviar la exportación", "error", err)
	}
}

// GET /api/fiscal/exportacion/comprobantes?mes=AAAA-MM&cuit=... (CSV, RF-48)
func (m *manejador) exportarComprobantes(w http.ResponseWriter, r *http.Request) {
	mes, cuit, ok := m.parametrosMes(w, r)
	if !ok {
		return
	}
	datos, err := m.conc.ComprobantesCSV(r.Context(), mes, cuit)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	m.descargar(w, "text/csv; charset=utf-8", "comprobantes-"+cuit+"-"+mes+".csv", datos)
}

// GET /api/fiscal/exportacion/paquete?mes=AAAA-MM[&cuit=...] (ZIP del mes para el contador, RF-89)
func (m *manejador) exportarPaquete(w http.ResponseWriter, r *http.Request) {
	mes, cuit, ok := m.parametrosMes(w, r)
	if !ok {
		return
	}
	nombre, datos, err := m.conc.Paquete(r.Context(), mes, cuit)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	m.descargar(w, "application/zip", nombre, datos)
}
