package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"pos/backend/internal/shared/registro"
	"strconv"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

type clienteSalida struct {
	ID             int64   `json:"id"`
	Nombre         string  `json:"nombre"`
	Telefono       *string `json:"telefono"`
	DocNro         *string `json:"doc_nro"`
	LimiteCentavos int64   `json:"limite_centavos"`
	SaldoCentavos  int64   `json:"saldo_centavos"`
	EstadoDeuda    string  `json:"estado_deuda"`
	// DeudaInicialCentavos es la vigente: la cargada al crear el cliente más sus correcciones (ADR 0120).
	DeudaInicialCentavos int64   `json:"deuda_inicial_centavos"`
	Activo               bool    `json:"activo"`
	CreatedAt            string  `json:"created_at"`
	UpdatedAt            string  `json:"updated_at"`
	DeletedAt            *string `json:"deleted_at"`

	PlazoDias         *int             `json:"plazo_dias"`
	PlazoEfectivoDias int              `json:"plazo_efectivo_dias"`
	Antiguedad        antiguedadSalida `json:"antiguedad"`
}

type antiguedadSalida struct {
	Tramo0a30Centavos  int64   `json:"tramo_0_30_centavos"`
	Tramo31a60Centavos int64   `json:"tramo_31_60_centavos"`
	TramoMas60Centavos int64   `json:"tramo_mas_60_centavos"`
	VencidoCentavos    int64   `json:"vencido_centavos"`
	DiasDeudaMasVieja  int     `json:"dias_deuda_mas_vieja"`
	DeudaMasViejaDesde *string `json:"deuda_mas_vieja_desde"`
	VencidoDesde       string  `json:"vencido_desde,omitempty"`
}

// plazoDeJSON interpreta plazo_dias: ausente = no cambia; null = usa el general; número = propio.
// El rango lo valida el dominio.
func plazoDeJSON(raw json.RawMessage) (plazo *int, cambiar bool, err error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil, false, nil
	}
	if string(raw) == "null" {
		return nil, true, nil
	}
	var n int
	if err := json.Unmarshal(raw, &n); err != nil {
		return nil, false, dominio.DatosInvalidos("El plazo de pago tiene que estar entre 1 y 365 días.")
	}
	return &n, true, nil
}

type respuestaCliente struct {
	Cliente clienteSalida `json:"cliente"`
}

type respuestaListaClientes struct {
	Clientes []clienteSalida `json:"clientes"`
}

type movimientoCCSalida struct {
	ID            int64   `json:"id"`
	ClienteID     int64   `json:"cliente_id"`
	VentaID       *int64  `json:"venta_id"`
	TurnoID       *int64  `json:"turno_id"`
	UsuarioID     int64   `json:"usuario_id"`
	Tipo          string  `json:"tipo"`
	MontoCentavos int64   `json:"monto_centavos"`
	Facturado     bool    `json:"facturado"`
	Nota          *string `json:"nota"`
	FechaHora     string  `json:"fecha_hora"`
	CreatedAt     string  `json:"created_at"`
}

// movimientoCuentaSalida es una fila de la cuenta del cliente (T-DIS-06): el movimiento, el número de ticket de su
// venta (null si no viene de una venta) y el saldo después del movimiento.
type movimientoCuentaSalida struct {
	movimientoCCSalida
	VentaNumeroTicket    *int64 `json:"venta_numero_ticket"`
	SaldoDespuesCentavos int64  `json:"saldo_despues_centavos"`
	// Solo en los PAGO (T-NUE-48).
	PagoID  *int64              `json:"pago_id"`
	Medio   *string             `json:"medio"`
	Factura *facturaCobroSalida `json:"factura"`
	// Solo en el AJUSTE que corrige la deuda inicial (ADR 0120).
	Correccion *correccionDeudaSalida `json:"correccion_deuda_inicial"`
	// En el PAGO anulado y en el AJUSTE que lo anula (ADR 0126).
	Anulacion *anulacionSalida `json:"anulacion"`
	// BloqueoAnulacion: por qué un PAGO todavía no se puede anular (el mismo código de error que daría); null si se puede.
	BloqueoAnulacion *string `json:"bloqueo_anulacion"`
	// TurnoCerrado: al anularlo, el descuento va al turno de hoy.
	TurnoCerrado bool `json:"turno_cerrado"`
}

type ultimoPagoSalida struct {
	MontoCentavos int64  `json:"monto_centavos"`
	FechaHora     string `json:"fecha_hora"`
}

type respuestaMovimientos struct {
	Cliente     clienteSalida            `json:"cliente"`
	UltimoPago  *ultimoPagoSalida        `json:"ultimo_pago"`
	Movimientos []movimientoCuentaSalida `json:"movimientos"`
	// Cuánto de la deuda inicial vigente ya se pagó: si se corrige por debajo de esto, la diferencia queda a favor.
	DeudaInicialPagadaCentavos int64 `json:"deuda_inicial_pagada_centavos"`
}

type deudorSalida struct {
	Cliente          clienteSalida `json:"cliente"`
	UltimoMovimiento string        `json:"ultimo_movimiento"`
	DiasDeuda        int           `json:"dias_deuda"`
}

type respuestaDeudores struct {
	Deudores []deudorSalida `json:"deudores"`
}

type pagoSalida struct {
	ID             int64  `json:"id"`
	VentaID        *int64 `json:"venta_id"`
	MovimientoCCID *int64 `json:"movimiento_cc_id"`
	DevolucionID   *int64 `json:"devolucion_id"`
	TurnoID        int64  `json:"turno_id"`
	Medio          string `json:"medio"`
	CuentaCobroID  *int64 `json:"cuenta_cobro_id"`
	AprobadoManual bool   `json:"aprobado_manual"`
	MontoCentavos  int64  `json:"monto_centavos"`
	VueltoCentavos int64  `json:"vuelto_centavos"`
	Estado         string `json:"estado"`
	CreatedAt      string `json:"created_at"`
}

type respuestaCobroCC struct {
	Cliente                  clienteSalida       `json:"cliente"`
	Movimiento               movimientoCCSalida  `json:"movimiento"`
	Pago                     pagoSalida          `json:"pago"`
	EfectivoRecibidoCentavos int64               `json:"efectivo_recibido_centavos"`
	SaldoAnteriorCentavos    int64               `json:"saldo_anterior_centavos"`
	SaldoActualCentavos      int64               `json:"saldo_actual_centavos"`
	Factura                  *facturaCobroSalida `json:"factura"`
	// SinFacturaMotivo: "nada_para_facturar" cuando no lleva factura porque no había qué facturar (T-NUE-94).
	SinFacturaMotivo string `json:"sin_factura_motivo,omitempty"`
	// Anulacion: el cobro se anuló (ADR 0126); null si vale.
	Anulacion *anulacionSalida `json:"anulacion"`
}

type facturaCobroSalida struct {
	Estado        string  `json:"estado"`
	ComprobanteID *int64  `json:"comprobante_id"`
	PuntoVenta    *int64  `json:"punto_venta"`
	Numero        *int64  `json:"numero"`
	CAE           *string `json:"cae"`
	MontoCentavos int64   `json:"monto_centavos"`
	// SaldoCentavos, solo en los movimientos: el monto menos las Notas de Crédito con CAE; 0 = anulada entera (B-060).
	SaldoCentavos *int64 `json:"saldo_centavos,omitempty"`
}

func salidaFactura(f *dominio.FacturaCobro) *facturaCobroSalida {
	if f == nil {
		return nil
	}
	s := &facturaCobroSalida{Estado: f.Estado, MontoCentavos: int64(f.MontoCentavos)}
	if f.ComprobanteID != 0 {
		s.ComprobanteID, s.PuntoVenta = &f.ComprobanteID, &f.PuntoVenta
	}
	if f.Numero != 0 {
		s.Numero = &f.Numero
	}
	if f.CAE != "" {
		s.CAE = &f.CAE
	}
	return s
}

// conSaldo suma lo que le queda a la factura; sin comprobante todavía no hay nada anulado.
func conSaldo(f *dominio.FacturaCobro) *facturaCobroSalida {
	s := salidaFactura(f)
	if s != nil {
		saldo := int64(f.SaldoCentavos)
		if f.ComprobanteID == 0 {
			saldo = int64(f.MontoCentavos)
		}
		s.SaldoCentavos = &saldo
	}
	return s
}

func salidaCobroCC(res dominio.ResultadoCobroCC) respuestaCobroCC {
	out := respuestaCobroCC{
		Cliente:                  salidaCliente(res.Cliente),
		Movimiento:               salidaMovimientoCC(res.Movimiento),
		Pago:                     salidaPago(res.Pago),
		EfectivoRecibidoCentavos: int64(res.EfectivoRecibidoCentavos),
		SaldoAnteriorCentavos:    int64(res.SaldoAnteriorCentavos),
		SaldoActualCentavos:      int64(res.SaldoActualCentavos),
	}
	out.Factura = salidaFactura(res.Factura)
	out.Anulacion = salidaAnulacion(res.Anulacion)
	if res.NadaParaFacturar {
		out.SinFacturaMotivo = dominio.ErrNadaParaFacturar.Codigo
	}
	return out
}

func salidaCliente(c dominio.Cliente) clienteSalida {
	var deleted *string
	if c.DeletedAt != nil {
		f := db.Fecha(*c.DeletedAt)
		deleted = &f
	}
	return clienteSalida{
		ID:             c.ID,
		Nombre:         c.Nombre,
		Telefono:       c.Telefono,
		DocNro:         c.DocNro,
		LimiteCentavos: int64(c.LimiteCentavos),
		SaldoCentavos:  int64(c.SaldoCentavos),
		EstadoDeuda:    string(c.EstadoDeuda),

		DeudaInicialCentavos: int64(c.DeudaInicialCentavos),

		Activo:    c.Activo,
		CreatedAt: db.Fecha(c.CreatedAt),
		UpdatedAt: db.Fecha(c.UpdatedAt),
		DeletedAt: deleted,

		PlazoDias:         c.PlazoDias,
		PlazoEfectivoDias: c.PlazoEfectivoDias,
		Antiguedad:        salidaAntiguedad(c.Antiguedad),
	}
}

func salidaAntiguedad(a dominio.Antiguedad) antiguedadSalida {
	var desde *string
	if a.DeudaMasViejaDesde != nil {
		f := db.Fecha(*a.DeudaMasViejaDesde)
		desde = &f
	}
	return antiguedadSalida{
		Tramo0a30Centavos:  int64(a.Tramo0a30Centavos),
		Tramo31a60Centavos: int64(a.Tramo31a60Centavos),
		TramoMas60Centavos: int64(a.TramoMas60Centavos),
		VencidoCentavos:    int64(a.VencidoCentavos),
		DiasDeudaMasVieja:  a.DiasDeudaMasVieja,
		DeudaMasViejaDesde: desde,
		VencidoDesde:       a.VencidoDesde,
	}
}

func salidaMovimientoCC(m dominio.MovimientoCC) movimientoCCSalida {
	return movimientoCCSalida{
		ID:            m.ID,
		ClienteID:     m.ClienteID,
		VentaID:       m.VentaID,
		TurnoID:       m.TurnoID,
		UsuarioID:     m.UsuarioID,
		Tipo:          string(m.Tipo),
		MontoCentavos: int64(m.MontoCentavos),
		Facturado:     m.Facturado,
		Nota:          m.Nota,
		FechaHora:     db.Fecha(m.FechaHora),
		CreatedAt:     db.Fecha(m.CreatedAt),
	}
}

func salidaPago(p dominio.Pago) pagoSalida {
	return pagoSalida{
		ID:             p.ID,
		VentaID:        p.VentaID,
		MovimientoCCID: p.MovimientoCCID,
		DevolucionID:   p.DevolucionID,
		TurnoID:        p.TurnoID,
		Medio:          p.Medio,
		CuentaCobroID:  p.CuentaCobroID,
		AprobadoManual: p.AprobadoManual,
		MontoCentavos:  int64(p.MontoCentavos),
		VueltoCentavos: int64(p.VueltoCentavos),
		Estado:         p.Estado,
		CreatedAt:      db.Fecha(p.CreatedAt),
	}
}

func parsearIDCliente(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	return id, nil
}

func (m *manejador) listarClientes(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var incluirBajas bool
	if raw := q.Get("incluir_bajas"); raw != "" {
		b, err := strconv.ParseBool(raw)
		if err != nil {
			m.responderFallo(w, r, dominio.DatosInvalidos("El parámetro incluir_bajas no es válido."))
			return
		}
		incluirBajas = b
	}
	lista, err := m.svc.ListarClientes(r.Context(), incluirBajas, q.Get("q"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]clienteSalida, 0, len(lista))
	for _, c := range lista {
		s := salidaCliente(c)
		sinDatosPersonales(r, &s)
		out = append(out, s)
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaListaClientes{Clientes: out})
}

type crearClienteEntrada struct {
	Nombre               *string          `json:"nombre"`
	Telefono             *string          `json:"telefono"`
	DocNro               *string          `json:"doc_nro"`
	LimiteCentavos       *int64           `json:"limite_centavos"`
	SaldoInicialCentavos *int64           `json:"saldo_inicial_centavos"`
	PlazoDias            json.RawMessage  `json:"plazo_dias"`
	PIN                  registro.Secreto `json:"pin"`
}

func (m *manejador) crearCliente(w http.ResponseWriter, r *http.Request) {
	var e crearClienteEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.Nombre == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos del cliente no son válidos."))
		return
	}
	var limite, saldoInicial dinero.Centavos
	if e.LimiteCentavos != nil {
		limite = dinero.Centavos(*e.LimiteCentavos)
	}
	if e.SaldoInicialCentavos != nil {
		saldoInicial = dinero.Centavos(*e.SaldoInicialCentavos)
	}
	plazo, cambiar, err := plazoDeJSON(e.PlazoDias)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	c, err := m.svc.CrearCliente(r.Context(), dominio.DatosCliente{
		PlazoDias:            plazo,
		CambiarPlazo:         cambiar,
		Nombre:               *e.Nombre,
		Telefono:             e.Telefono,
		DocNro:               e.DocNro,
		LimiteCentavos:       limite,
		LimitePorDefecto:     e.LimiteCentavos == nil,
		SaldoInicialCentavos: saldoInicial,
		PIN:                  e.PIN,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, respuestaCliente{Cliente: salidaCliente(c)})
}

func (m *manejador) obtenerCliente(w http.ResponseWriter, r *http.Request) {
	id, err := parsearIDCliente(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	c, err := m.svc.ObtenerCliente(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	s := salidaCliente(c)
	sinDatosPersonales(r, &s)
	servidor.ResponderJSON(w, http.StatusOK, respuestaCliente{Cliente: s})
}

type actualizarClienteEntrada struct {
	Nombre         *string          `json:"nombre"`
	Telefono       *string          `json:"telefono"`
	DocNro         *string          `json:"doc_nro"`
	LimiteCentavos *int64           `json:"limite_centavos"`
	PlazoDias      json.RawMessage  `json:"plazo_dias"`
	PIN            registro.Secreto `json:"pin"`
}

func (m *manejador) actualizarCliente(w http.ResponseWriter, r *http.Request) {
	id, err := parsearIDCliente(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	var e actualizarClienteEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.Nombre == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos del cliente no son válidos."))
		return
	}
	var limite dinero.Centavos
	if e.LimiteCentavos != nil {
		limite = dinero.Centavos(*e.LimiteCentavos)
	}
	plazo, cambiar, err := plazoDeJSON(e.PlazoDias)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	c, err := m.svc.ActualizarCliente(r.Context(), id, dominio.DatosCliente{
		PlazoDias:      plazo,
		CambiarPlazo:   cambiar,
		Nombre:         *e.Nombre,
		Telefono:       e.Telefono,
		DocNro:         e.DocNro,
		LimiteCentavos: limite,
		PIN:            e.PIN,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaCliente{Cliente: salidaCliente(c)})
}

func (m *manejador) darDeBajaCliente(w http.ResponseWriter, r *http.Request) {
	id, err := parsearIDCliente(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	if err := m.svc.DarDeBajaCliente(r.Context(), id); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (m *manejador) reactivarCliente(w http.ResponseWriter, r *http.Request) {
	id, err := parsearIDCliente(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	if err := m.svc.ReactivarCliente(r.Context(), id); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (m *manejador) movimientosCliente(w http.ResponseWriter, r *http.Request) {
	id, err := parsearIDCliente(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	cli, movs, err := m.svc.MovimientosCliente(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]movimientoCuentaSalida, 0, len(movs))
	var ultimo *ultimoPagoSalida
	for _, mv := range movs {
		f := movimientoCuentaSalida{movimientoCCSalida: salidaMovimientoCC(mv),
			VentaNumeroTicket: mv.VentaNumeroTicket, SaldoDespuesCentavos: int64(mv.SaldoDespuesCentavos),
			PagoID: mv.PagoID, Factura: conSaldo(mv.Factura), Correccion: salidaCorreccion(mv.Correccion),
			Anulacion: salidaAnulacion(mv.Anulacion), TurnoCerrado: mv.TurnoCerrado}
		if mv.BloqueoAnulacion != "" {
			f.BloqueoAnulacion = &mv.BloqueoAnulacion
		}
		if mv.Medio != "" {
			f.Medio = &mv.Medio
		}
		out = append(out, f)
		if ultimo == nil && mv.Tipo == dominio.MovPago && mv.Anulacion == nil { // la lista viene de lo más nuevo a lo más viejo
			ultimo = &ultimoPagoSalida{MontoCentavos: -int64(mv.MontoCentavos), FechaHora: db.Fecha(mv.FechaHora)}
		}
	}
	cliente := salidaCliente(cli)
	sinDatosPersonales(r, &cliente)
	servidor.ResponderJSON(w, http.StatusOK, respuestaMovimientos{
		Cliente:     cliente,
		UltimoPago:  ultimo,
		Movimientos: out,

		DeudaInicialPagadaCentavos: int64(cli.DeudaInicialPagadaCentavos),
	})
}

func (m *manejador) listarDeudores(w http.ResponseWriter, r *http.Request) {
	var minDias int
	if raw := r.URL.Query().Get("min_dias"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			m.responderFallo(w, r, dominio.DatosInvalidos("Los días mínimos no son válidos."))
			return
		}
		minDias = n
	}
	lista, err := m.svc.ListarDeudores(r.Context(), minDias, r.URL.Query().Get("orden"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]deudorSalida, 0, len(lista))
	for _, d := range lista {
		cliente := salidaCliente(d.Cliente)
		sinDatosPersonales(r, &cliente)
		out = append(out, deudorSalida{
			Cliente:          cliente,
			UltimoMovimiento: db.Fecha(d.UltimoMovimiento),
			DiasDeuda:        d.DiasDeuda,
		})
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaDeudores{Deudores: out})
}

type cobroCCEntrada struct {
	MontoCentavos            *int64  `json:"monto_centavos"`
	EfectivoRecibidoCentavos *int64  `json:"efectivo_recibido_centavos"`
	Nota                     *string `json:"nota"`
	// Alt+W digital en modo Manual (T-PC3-04, RF-77): vacío = EFECTIVO.
	Medio         string  `json:"medio"`
	CuentaCobroID *int64  `json:"cuenta_cobro_id"`
	MarcaTarjeta  *string `json:"marca_tarjeta"`
	Cuotas        *int    `json:"cuotas"`
	Lote          *string `json:"lote"`
	Cupon         *string `json:"cupon"`
	// PIN del Dueño: lo pide un Cajero al confirmar un cobro digital a mano (RF-77).
	PIN registro.Secreto `json:"pin"`
	// Cobros iguales que ya se mostraron y de los que se dijo que son otra transferencia (RN-03, ADR 0146).
	TransferenciasVistas []string `json:"transferencias_vistas"`
	// Clave por envío (ADR 0062 punto 7): obligatoria; repetirla devuelve el primer cobro con 200.
	ClaveSolicitud *string `json:"clave_solicitud"`
	// Acepta un monto mayor que la deuda: el resto queda a favor (ADR 0097).
	AFavor bool `json:"a_favor"`
	// Comprobante del cobro por la impresora (T-NUE-43).
	Imprimir bool `json:"imprimir"`
	// «Hacer factura por este pago» en efectivo (ADR 0096).
	Facturar    bool   `json:"facturar"`
	CuitFactura string `json:"cuit_factura"`
	// Receptor de la factura (T-PC3-12); nunca se loguea.
	Receptor *struct {
		DocTipo      int    `json:"doc_tipo"`
		DocNro       string `json:"doc_nro"`
		CondicionIVA int    `json:"condicion_iva"`
	} `json:"receptor"`
}

func (m *manejador) cobrarCC(w http.ResponseWriter, r *http.Request) {
	id, err := parsearIDCliente(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	var e cobroCCEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.MontoCentavos == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos del cobro no son válidos."))
		return
	}
	if e.ClaveSolicitud == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Falta la clave de la solicitud."))
		return
	}
	var recibido *dinero.Centavos
	if e.EfectivoRecibidoCentavos != nil {
		c := dinero.Centavos(*e.EfectivoRecibidoCentavos)
		recibido = &c
	}
	var rec *dominio.ReceptorCC
	if e.Receptor != nil {
		rec = &dominio.ReceptorCC{DocTipo: e.Receptor.DocTipo, DocNro: e.Receptor.DocNro, CondicionIVA: e.Receptor.CondicionIVA}
	}
	res, err := m.svc.CobrarCuentaCorriente(r.Context(), id, dominio.PedidoCobroCC{
		Receptor:                 rec,
		Facturar:                 e.Facturar,
		Imprimir:                 e.Imprimir,
		AFavor:                   e.AFavor,
		CuitFactura:              e.CuitFactura,
		MontoCentavos:            dinero.Centavos(*e.MontoCentavos),
		EfectivoRecibidoCentavos: recibido,
		Nota:                     e.Nota,
		Medio:                    e.Medio,
		CuentaCobroID:            e.CuentaCobroID,
		MarcaTarjeta:             e.MarcaTarjeta,
		Cuotas:                   e.Cuotas,
		Lote:                     e.Lote,
		Cupon:                    e.Cupon,
		PIN:                      e.PIN,
		TransferenciasVistas:     e.TransferenciasVistas,
		ClaveSolicitud:           e.ClaveSolicitud,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusCreated
	if res.Repetido {
		estado = http.StatusOK
	}
	out := salidaCobroCC(res)
	sinDatosPersonales(r, &out.Cliente)
	servidor.ResponderJSON(w, estado, out)
}

type aptitudCobroCCSalida struct {
	ExigeReceptor      bool  `json:"exige_receptor"`
	FacturableCentavos int64 `json:"facturable_centavos"`
	TopeCentavos       int64 `json:"tope_centavos"`
}

// aptitudCobroCC es la consulta de solo lectura previa al cobro de cuenta (T-PC3-12, RN-09).
func (m *manejador) aptitudCobroCC(w http.ResponseWriter, r *http.Request) {
	id, err := parsearIDCliente(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	monto, err := strconv.ParseInt(r.URL.Query().Get("monto"), 10, 64)
	if err != nil || monto <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("El monto a cobrar no es válido."))
		return
	}
	ap, err := m.svc.AptitudCobroCC(r.Context(), id, medioDeFacturacion(r), dinero.Centavos(monto))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, aptitudCobroCCSalida{ExigeReceptor: ap.ExigeReceptor,
		FacturableCentavos: int64(ap.FacturableCentavos), TopeCentavos: int64(ap.TopeCentavos)})
}

type filaPreviaSalida struct {
	MovimientoID      int64  `json:"movimiento_id"`
	FechaHora         string `json:"fecha_hora"`
	Tipo              string `json:"tipo"`
	VentaNumeroTicket *int64 `json:"venta_numero_ticket"`
	DebiaCentavos     int64  `json:"debia_centavos"`
	PagaCentavos      int64  `json:"paga_centavos"`
	QuedaCentavos     int64  `json:"queda_centavos"`
}

type previaCobroSalida struct {
	DebeCentavos       int64                 `json:"debe_centavos"`
	PagaCentavos       int64                 `json:"paga_centavos"`
	VaADeberCentavos   int64                 `json:"va_a_deber_centavos"`
	AFavorCentavos     int64                 `json:"a_favor_centavos"`
	Filas              []filaPreviaSalida    `json:"filas"`
	FacturableCentavos int64                 `json:"facturable_centavos"`
	ExigeReceptor      bool                  `json:"exige_receptor"`
	TopeCentavos       int64                 `json:"tope_centavos"`
	Receptor           *receptorPreviaSalida `json:"receptor"`
}

type receptorPreviaSalida struct {
	Nombre       string `json:"nombre"`
	DocTipo      int    `json:"doc_tipo"`
	DocNro       string `json:"doc_nro"`
	CondicionIVA int    `json:"condicion_iva"`
}

// previaCobroCC es GET /api/clientes/{id}/cobro-previa?monto=&medio= (RF-21).
func (m *manejador) previaCobroCC(w http.ResponseWriter, r *http.Request) {
	id, err := parsearIDCliente(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	monto, err := strconv.ParseInt(r.URL.Query().Get("monto"), 10, 64)
	if err != nil || monto <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("El monto a cobrar no es válido."))
		return
	}
	p, err := m.svc.PrevisualizarCobroCC(r.Context(), id, medioDeFacturacion(r), dinero.Centavos(monto))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	esCelularPedido := esCelular(r)
	out := previaCobroSalida{DebeCentavos: int64(p.Debe), PagaCentavos: int64(p.Paga), VaADeberCentavos: int64(p.VaADeber),
		AFavorCentavos: int64(p.AFavor), Filas: []filaPreviaSalida{}, FacturableCentavos: int64(p.Facturable),
		ExigeReceptor: p.ExigeDatos, TopeCentavos: int64(p.TopeCentavo)}
	// El receptor lleva el documento del cliente: a un celular no va.
	if r := p.Receptor; r != nil && !esCelularPedido {
		out.Receptor = &receptorPreviaSalida{Nombre: p.ReceptorNombre, DocTipo: r.DocTipo, DocNro: r.DocNro, CondicionIVA: r.CondicionIVA}
	}
	for _, f := range p.Filas {
		out.Filas = append(out.Filas, filaPreviaSalida{MovimientoID: f.Movimiento.ID, FechaHora: db.Fecha(f.Movimiento.FechaHora),
			Tipo: string(f.Movimiento.Tipo), VentaNumeroTicket: f.Movimiento.VentaNumeroTicket,
			DebiaCentavos: int64(f.Debia), PagaCentavos: int64(f.Paga), QuedaCentavos: int64(f.Debia - f.Paga)})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// medioDeFacturacion: para las cuentas de solo lectura, el efectivo con factura pedida se factura igual que un medio
// digital (ADR 0096).
func medioDeFacturacion(r *http.Request) string {
	medio := r.URL.Query().Get("medio")
	if r.URL.Query().Get("facturar") == "true" && (medio == "" || medio == "EFECTIVO") {
		return "TRANSFERENCIA"
	}
	return medio
}

func parsearPagoCC(r *http.Request) (int64, int64, error) {
	cliente, err := parsearIDCliente(r)
	if err != nil {
		return 0, 0, err
	}
	pago, err := strconv.ParseInt(r.PathValue("pago_id"), 10, 64)
	if err != nil || pago <= 0 {
		return 0, 0, dominio.ErrPagoCCNoExiste
	}
	return cliente, pago, nil
}

// detallePagoCC es GET /api/clientes/{id}/pagos/{pago_id} (T-NUE-43): para saber cómo va la factura.
func (m *manejador) detallePagoCC(w http.ResponseWriter, r *http.Request) {
	cliente, pago, err := parsearPagoCC(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	res, err := m.svc.DetallePagoCC(r.Context(), cliente, pago)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaCobroCC(res))
}

// imprimirPagoCC es POST /api/clientes/{id}/pagos/{pago_id}/imprimir: reimpresión.
func (m *manejador) imprimirPagoCC(w http.ResponseWriter, r *http.Request) {
	cliente, pago, err := parsearPagoCC(r)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	if err := m.svc.ReimprimirCobroCC(r.Context(), cliente, pago); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusAccepted, map[string]bool{"enviado": true})
}

// imprimirDeudores es POST /api/clientes/deudores/imprimir {"filtro"} (T-NUE-47).
func (m *manejador) imprimirDeudores(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Filtro string `json:"filtro"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Pedido inválido."))
		return
	}
	if err := m.svc.ImprimirDeudores(r.Context(), e.Filtro); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]bool{"impreso": true})
}
