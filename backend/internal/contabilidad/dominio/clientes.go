package dominio

import (
	"pos/backend/internal/shared/cuit"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/solicitud"
)

const (
	maxNombreCliente   = 100
	maxTelefonoCliente = 40
	maxNotaMovCC       = 500
)

var locBuenosAires = reloj.ZonaAR()

// EstadoDeuda indica la situación del saldo frente al límite de fiado (RF-71).
type EstadoDeuda string

const (
	EstadoSinDeuda       EstadoDeuda = "sin_deuda"
	EstadoDentroLimite   EstadoDeuda = "dentro_limite"
	EstadoLimiteSuperado EstadoDeuda = "limite_superado"
)

// DatosCliente son los campos editables para crear o actualizar un cliente.
type DatosCliente struct {
	Nombre         string
	Telefono       *string
	DocNro         *string
	LimiteCentavos dinero.Centavos
	// LimitePorDefecto: el alta no mandó límite y toma el que fijó el Dueño (si no fijó ninguno, queda sin límite).
	LimitePorDefecto     bool
	SaldoInicialCentavos dinero.Centavos
	// PlazoDias es el plazo propio de pago (1 a 365); nil = usa el general. Solo se guarda con CambiarPlazo.
	PlazoDias    *int
	CambiarPlazo bool
	// PIN del Dueño: lo pide un Cajero al fijar o cambiar el límite de fiado (RN-21). No se guarda.
	PIN registro.Secreto
}

// Cliente es una ficha de CLIENTE con su saldo actual y estado de deuda.
type Cliente struct {
	ID             int64
	Nombre         string
	Telefono       *string
	DocNro         *string
	LimiteCentavos dinero.Centavos
	SaldoCentavos  dinero.Centavos
	EstadoDeuda    EstadoDeuda
	Activo         bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
	// PlazoDias es el plazo propio (nil = general); PlazoEfectivoDias, el que se aplica; Antiguedad, calculada (RF-86).
	PlazoDias         *int
	PlazoEfectivoDias int
	Antiguedad        Antiguedad
	// DeudaInicialCentavos es la deuda inicial vigente: el SALDO_INICIAL más sus correcciones (RF-21, ADR 0120).
	DeudaInicialCentavos dinero.Centavos
	// DeudaInicialPagadaCentavos es lo que ya se descontó de esa deuda. Solo lo llena MovimientosCliente.
	DeudaInicialPagadaCentavos dinero.Centavos
}

// TipoMovimientoCC es MOVIMIENTO_CC.tipo (7.2).
type TipoMovimientoCC string

const (
	MovCargo        TipoMovimientoCC = "CARGO"
	MovPago         TipoMovimientoCC = "PAGO"
	MovAjuste       TipoMovimientoCC = "AJUSTE"
	MovSaldoInicial TipoMovimientoCC = "SALDO_INICIAL"
)

// MovimientoCC es una fila inmutable de MOVIMIENTO_CC (7.2).
type MovimientoCC struct {
	ID            int64
	ClienteID     int64
	VentaID       *int64
	TurnoID       *int64
	UsuarioID     int64
	Tipo          TipoMovimientoCC
	MontoCentavos dinero.Centavos
	Facturado     bool
	Nota          *string
	FechaHora     time.Time
	CreatedAt     time.Time
	// Receptor del abono digital (T-PC3-12); nil = Consumidor Final. Solo lo guardan los PAGO.
	Receptor *ReceptorCC
	// Solo lectura, en la cuenta del cliente (T-DIS-06): número de ticket de la venta (nil si no viene de una venta) y
	// saldo después de este movimiento (ConSaldoCorrido).
	VentaNumeroTicket    *int64
	SaldoDespuesCentavos dinero.Centavos
	// Solo lectura, en los PAGO (T-NUE-48): con qué pagó, su pago y el comprobante (nil = no lleva).
	PagoID  *int64
	Medio   string
	Factura *FacturaCobro
	// Correccion: solo en el AJUSTE que corrige la deuda inicial (RF-21, ADR 0120); nil en los demás. Solo lectura.
	Correccion *CambioDeudaInicial
	// Anulacion: en el PAGO anulado y en el AJUSTE que lo anula (RF-21, ADR 0126); nil en los demás. Solo lectura.
	Anulacion *AnulacionCobro
	// BloqueoAnulacion dice por qué un PAGO sin anular todavía no se puede anular (código de error); "" si se puede.
	BloqueoAnulacion string
	// TurnoCerrado: el movimiento es de un turno que ya se cerró.
	TurnoCerrado bool
}

// EsDeudaInicial dice si el movimiento es la deuda inicial o una de sus correcciones.
func (m MovimientoCC) EsDeudaInicial() bool {
	return m.Tipo == MovSaldoInicial || m.Correccion != nil
}

// ConSaldoCorrido llena SaldoDespuesCentavos en una lista ordenada de la más nueva a la más vieja (fecha_hora DESC,
// id DESC): el saldo es la suma de los montos hasta ese movimiento inclusive (el saldo es SUM(monto), 7.2).
func ConSaldoCorrido(movs []MovimientoCC) []MovimientoCC {
	out := make([]MovimientoCC, len(movs))
	var saldo dinero.Centavos
	for i := len(movs) - 1; i >= 0; i-- {
		saldo += movs[i].MontoCentavos
		out[i] = movs[i]
		out[i].SaldoDespuesCentavos = saldo
	}
	return out
}

// ReceptorCC identifica al receptor de la factura de un cobro de cuenta (RN-09, RN-11).
type ReceptorCC struct {
	DocTipo      int
	DocNro       string
	CondicionIVA int
}

// AptitudCobroCC es el resultado de la consulta de solo lectura previa al cobro de cuenta.
type AptitudCobroCC struct {
	ExigeReceptor      bool
	FacturableCentavos dinero.Centavos
	TopeCentavos       dinero.Centavos
}

// Pago es un registro de PAGO (7.2).
type Pago struct {
	ID             int64
	VentaID        *int64
	MovimientoCCID *int64
	DevolucionID   *int64
	TurnoID        int64
	CuentaCobroID  *int64
	Medio          string
	MontoCentavos  dinero.Centavos
	VueltoCentavos dinero.Centavos
	Estado         string
	AprobadoManual bool
	IntentoCobroID *int64  // solo en un cobro integrado
	IDExterno      *string // pago externo, único (RN-12)
	// ComisionRealCentavos: comisión que informó MP (RN-26, ADR 0055); nil = no llegó. Solo se escribe en el INSERT.
	ComisionRealCentavos *dinero.Centavos
	AutorizadoPor        *int64
	MarcaTarjeta         *string
	Ultimos4             *string
	Cuotas               *int
	Lote                 *string
	Cupon                *string
	ClaveSolicitud       *string // clave por envío de un cobro de cuenta (ADR 0062); solo se escribe en el INSERT
	CreatedAt            time.Time
}

// TramoPagoVenta es un tramo de cobro de una venta en caja (RF-06, RF-21, RF-77).
type TramoPagoVenta struct {
	Medio                    string
	MontoCentavos            dinero.Centavos
	EfectivoRecibidoCentavos *dinero.Centavos
	CuentaCobroID            *int64
	AprobadoManual           bool
	IntentoCobroID           *int64
	IDExterno                *string
	ComisionRealCentavos     *dinero.Centavos
	MarcaTarjeta             *string
	Ultimos4                 *string
	Cuotas                   *int
	Lote                     *string
	Cupon                    *string
}

// PedidoCobroVentaTx es el pedido recibido por contabilidad dentro de la
// transacción de cobro de pos (efectivo y/o fiado, RF-06, RF-21, RF-40).
type PedidoCobroVentaTx struct {
	VentaID            int64
	TurnoID            int64
	UsuarioID          int64
	ClienteID          *int64
	TotalFinalCentavos dinero.Centavos
	Tramos             []TramoPagoVenta
	AutorizadoPor      *int64
	// FacturarManual: con C, el cargo de fiado nace facturado (T-PC3-04).
	FacturarManual bool
	// VendidaEn, solo en una venta sin sistema (RN-28.4): el cargo lleva esa fecha, y el fiado entra aunque el cliente esté
	// de baja o el fiado apagado, porque la mercadería ya salió.
	VendidaEn *time.Time
}

// ResultadoCobroVenta devuelve los pagos, el cargo en CC (si hubo fiado) y los
// totales netos verificados sin redondeo (RF-40).
type ResultadoCobroVenta struct {
	Pagos                    []Pago
	MovimientoCC             *MovimientoCC
	Cliente                  *Cliente
	EfectivoRecibidoCentavos dinero.Centavos
	VueltoCentavos           dinero.Centavos
	MontoFiadoCentavos       dinero.Centavos
	SuperoLimite             bool
}

// TramoDevolucion indica cuánto devolver por cada medio (1..5).
type TramoDevolucion struct {
	Medio         string
	MontoCentavos dinero.Centavos
	CuentaCobroID *int64
	// ComprobanteID es la factura que anula el tramo y SinNotaCredito, que ese pago no se facturó: dicen de qué cuenta sale.
	ComprobanteID  int64
	SinNotaCredito bool
}

// PedidoDevolucionTx es el pedido recibido por contabilidad dentro de la
// transacción de devolución de pos (RF-33, RF-35, RN-22, HU-17).
type PedidoDevolucionTx struct {
	DevolucionID  int64
	VentaID       *int64
	UsuarioID     int64
	ClienteID     *int64
	AutorizadoPor *int64
	Motivo        string
	Tramos        []TramoDevolucion
}

// Deudor representa a un cliente activo con deuda para la lista semanal (RF-71).
type Deudor struct {
	Cliente          Cliente
	UltimoMovimiento time.Time
	DiasDeuda        int
}

// EfectivoEsperadoTurno resume la fórmula RN-22 para un turno. El total
// sale de CalcularEsperado: armarlo con NuevoEfectivoEsperadoTurno.
type EfectivoEsperadoTurno struct {
	TurnoID                      int64
	FondoFijoCentavos            dinero.Centavos
	PagosEfectivoVentasCentavos  dinero.Centavos
	CobrosCCEfectivoCentavos     dinero.Centavos
	CobrosCCAnuladosCentavos     dinero.Centavos // efectivo, en positivo: resta
	IngresosCentavos             dinero.Centavos
	RetirosCentavos              dinero.Centavos
	PagosProveedorCentavos       dinero.Centavos
	GastosCentavos               dinero.Centavos
	DevolucionesEfectivoCentavos dinero.Centavos
	EsperadoEfectivoCentavos     dinero.Centavos
}

// NuevoEfectivoEsperadoTurno arma el resumen RN-22 del turno con el total
// calculado por CalcularEsperado (una sola fórmula para F2, Z y la API).
func NuevoEfectivoEsperadoTurno(turnoID int64, c ComponentesEsperado) EfectivoEsperadoTurno {
	return EfectivoEsperadoTurno{
		TurnoID:                      turnoID,
		FondoFijoCentavos:            c.FondoFijoCentavos,
		PagosEfectivoVentasCentavos:  c.PagosEfectivoVentasCentavos,
		CobrosCCEfectivoCentavos:     c.CobrosCCEfectivoCentavos,
		CobrosCCAnuladosCentavos:     c.CobrosCCAnuladosCentavos,
		IngresosCentavos:             c.IngresosCentavos,
		RetirosCentavos:              c.RetirosCentavos,
		PagosProveedorCentavos:       c.PagosProveedorCentavos,
		GastosCentavos:               c.GastosCentavos,
		DevolucionesEfectivoCentavos: c.DevolucionesEfectivoCentavos,
		EsperadoEfectivoCentavos:     CalcularEsperado(c),
	}
}

// Componentes devuelve las componentes RN-22 del resumen.
func (e EfectivoEsperadoTurno) Componentes() ComponentesEsperado {
	return ComponentesEsperado{
		FondoFijoCentavos:            e.FondoFijoCentavos,
		PagosEfectivoVentasCentavos:  e.PagosEfectivoVentasCentavos,
		CobrosCCEfectivoCentavos:     e.CobrosCCEfectivoCentavos,
		CobrosCCAnuladosCentavos:     e.CobrosCCAnuladosCentavos,
		IngresosCentavos:             e.IngresosCentavos,
		RetirosCentavos:              e.RetirosCentavos,
		PagosProveedorCentavos:       e.PagosProveedorCentavos,
		GastosCentavos:               e.GastosCentavos,
		DevolucionesEfectivoCentavos: e.DevolucionesEfectivoCentavos,
	}
}

// PedidoCobroCC es el pedido para cobrar deuda en efectivo en cuenta corriente.
type PedidoCobroCC struct {
	MontoCentavos            dinero.Centavos
	EfectivoRecibidoCentavos *dinero.Centavos
	Nota                     *string
	// T-PC3-04 (Alt+W digital en modo Manual, RF-77): vacío = EFECTIVO; TRANSFERENCIA, QR o TARJETA piden cuenta;
	// TARJETA pide además marca y cuotas (sin recargo); lote y cupón, los dos o ninguno (ADR 0132).
	Medio         string
	CuentaCobroID *int64
	MarcaTarjeta  *string
	Cuotas        *int
	Lote          *string
	Cupon         *string
	// Receptor (T-PC3-12): se guarda solo si el cobro es digital y la regla del tope lo pide o el tope está apagado.
	Receptor *ReceptorCC
	// Facturar es «Hacer factura por este pago» en efectivo (ADR 0096); en un cobro digital no cambia nada.
	// CuitFactura se elige solo si hay más de un CUIT apto.
	Facturar    bool
	CuitFactura string
	// AFavor acepta un monto mayor que la deuda: lo que sobra queda a favor del cliente (ADR 0097).
	AFavor bool
	// Imprimir pide el comprobante del cobro por la impresora (T-NUE-43).
	Imprimir bool
	// PIN del Dueño: lo pide un Cajero para confirmar un cobro digital a mano (RF-77, RN-21). Nunca se loguea.
	PIN registro.Secreto
	// TransferenciasVistas: claves de los cobros iguales que ya se mostraron y de los que se dijo que son otra (RN-03).
	TransferenciasVistas []string
	// ClaveSolicitud identifica el envío (ADR 0062): repetirla devuelve el primer cobro. nil = sin protección.
	ClaveSolicitud *string
}

// ResultadoValidacionCobroCC son los importes verificados de un cobro CC.
type ResultadoValidacionCobroCC struct {
	Medio                    string // EFECTIVO, TRANSFERENCIA, QR o TARJETA
	MontoCentavos            dinero.Centavos
	EfectivoRecibidoCentavos dinero.Centavos
	VueltoCentavos           dinero.Centavos
	Nota                     *string
}

// ResultadoCobroCC devuelve el saldo actualizado, movimiento y pago creados.
type ResultadoCobroCC struct {
	Cliente                  Cliente
	Movimiento               MovimientoCC
	Pago                     Pago
	EfectivoRecibidoCentavos dinero.Centavos
	SaldoAnteriorCentavos    dinero.Centavos
	SaldoActualCentavos      dinero.Centavos
	// FacturableCentavos es lo imputado a cargos sin facturar (0 en efectivo): si es mayor que 0 hay comprobante.
	FacturableCentavos dinero.Centavos
	// Repetido: la clave ya estaba y este es el primer cobro; no se escribió nada (ADR 0062).
	Repetido bool
	// FacturaPedida y CuitFactura: cobro en efectivo con factura pedida (ADR 0096).
	FacturaPedida bool
	CuitFactura   string
	// Factura es el comprobante del cobro (T-NUE-43); nil = no lleva.
	Factura *FacturaCobro
	// NadaParaFacturar: lo pagado no tenía nada facturable (saldo inicial o ya facturado), con el medio que fuera.
	// Solo en la respuesta del cobro, no al releerlo (T-NUE-94).
	NadaParaFacturar bool
	// Anulacion del cobro (ADR 0126); nil si vale. Un cobro anulado no factura nada.
	Anulacion *AnulacionCobro
}

// Estados del comprobante de un cobro, como los ve la pantalla.
const (
	FacturaCobroEnTramite = "en_tramite"
	FacturaCobroEmitida   = "emitida"
	FacturaCobroRechazada = "rechazada"
)

// FacturaCobro es la factura de un cobro de cuenta. ComprobanteID 0 = todavía no se creó.
type FacturaCobro struct {
	Estado             string
	ComprobanteID      int64
	PuntoVenta, Numero int64
	CAE                string
	MontoCentavos      dinero.Centavos
	// SaldoCentavos es el monto menos las Notas de Crédito con CAE (B-060).
	SaldoCentavos dinero.Centavos
}

func textoOpcional(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}

func docValido(doc string) bool {
	if len(doc) != 7 && len(doc) != 8 && len(doc) != 11 {
		return false
	}
	for i := 0; i < len(doc); i++ {
		if doc[i] < '0' || doc[i] > '9' {
			return false
		}
	}
	return true
}

// ValidarCliente normaliza espacios y valida los datos del cliente (RF-21, RF-71, RNF-12).
func ValidarCliente(d DatosCliente) (DatosCliente, error) {
	nombre := strings.TrimSpace(d.Nombre)
	nRunas := utf8.RuneCountInString(nombre)
	if nRunas == 0 || nRunas > maxNombreCliente {
		return DatosCliente{}, DatosInvalidos("El nombre tiene que tener entre 1 y 100 caracteres.")
	}
	tel := textoOpcional(d.Telefono)
	if tel != nil && utf8.RuneCountInString(*tel) > maxTelefonoCliente {
		return DatosCliente{}, DatosInvalidos("El teléfono no puede superar los 40 caracteres.")
	}
	doc := textoOpcional(d.DocNro)
	if doc != nil && !docValido(*doc) {
		return DatosCliente{}, DatosInvalidos("El DNI o CUIT tiene que tener 7, 8 u 11 números sin guiones.")
	}
	if doc != nil && len(*doc) == 11 {
		if _, err := cuit.Normalizar(*doc); err != nil {
			return DatosCliente{}, DatosInvalidos("El CUIT no es válido: revisá los números.")
		}
	}
	if d.LimiteCentavos < 0 || d.LimiteCentavos > dinero.MaxImporteCentavos {
		return DatosCliente{}, DatosInvalidos("El límite tiene que estar entre $0 y $100.000.000.")
	}
	if d.SaldoInicialCentavos < 0 || d.SaldoInicialCentavos > dinero.MaxImporteCentavos {
		return DatosCliente{}, DatosInvalidos("La deuda inicial tiene que estar entre $0 y $100.000.000.")
	}
	if d.PlazoDias != nil && (*d.PlazoDias < 1 || *d.PlazoDias > 365) {
		return DatosCliente{}, DatosInvalidos("El plazo de pago tiene que estar entre 1 y 365 días.")
	}
	return DatosCliente{
		Nombre:               nombre,
		Telefono:             tel,
		DocNro:               doc,
		LimiteCentavos:       d.LimiteCentavos,
		LimitePorDefecto:     d.LimitePorDefecto,
		SaldoInicialCentavos: d.SaldoInicialCentavos,
		PlazoDias:            d.PlazoDias,
		CambiarPlazo:         d.CambiarPlazo,
		PIN:                  d.PIN,
	}, nil
}

var sinAcentoCliente = map[rune]rune{
	'á': 'a', 'é': 'e', 'í': 'i', 'ó': 'o', 'ú': 'u', 'ü': 'u', 'ñ': 'n',
	'Á': 'a', 'É': 'e', 'Í': 'i', 'Ó': 'o', 'Ú': 'u', 'Ü': 'u', 'Ñ': 'n',
	'à': 'a', 'è': 'e', 'ì': 'i', 'ò': 'o', 'ù': 'u',
	'À': 'a', 'È': 'e', 'Ì': 'i', 'Ò': 'o', 'Ù': 'u',
	'â': 'a', 'ê': 'e', 'î': 'i', 'ô': 'o', 'û': 'u',
	'Â': 'a', 'Ê': 'e', 'Î': 'i', 'Ô': 'o', 'Û': 'u',
	'ä': 'a', 'ë': 'e', 'ï': 'i', 'ö': 'o',
	'Ä': 'a', 'Ë': 'e', 'Ï': 'i', 'Ö': 'o',
	'ç': 'c', 'Ç': 'c',
}

// NormalizarBusquedaCliente pasa a minúsculas, quita acentos/diéresis (ñ → n),
// recorta extremos y colapsa espacios internos.
func NormalizarBusquedaCliente(texto string) string {
	b := make([]byte, 0, len(texto))
	espacio := false
	for i := 0; i < len(texto); {
		c := texto[i]
		if c < utf8.RuneSelf {
			i++
			switch {
			case c == ' ' || (c >= '\t' && c <= '\r'):
				espacio = len(b) > 0
				continue
			case c >= 'A' && c <= 'Z':
				c += 'a' - 'A'
			}
			if espacio {
				b = append(b, ' ')
				espacio = false
			}
			b = append(b, c)
			continue
		}
		r, n := utf8.DecodeRuneInString(texto[i:])
		i += n
		if unicode.IsSpace(r) {
			espacio = len(b) > 0
			continue
		}
		if espacio {
			b = append(b, ' ')
			espacio = false
		}
		if a, ok := sinAcentoCliente[r]; ok {
			b = utf8.AppendRune(b, a)
		} else {
			b = utf8.AppendRune(b, unicode.ToLower(r))
		}
	}
	return string(b)
}

// EvaluarEstadoDeuda evalúa el estado visual del saldo frente al límite (RF-71).
// Si limite == 0 (sin límite) y saldo > 0 devuelve EstadoDentroLimite.
// Si limite > 0 y saldo >= limite devuelve EstadoLimiteSuperado.
func EvaluarEstadoDeuda(saldo, limite dinero.Centavos) EstadoDeuda {
	if saldo <= 0 {
		return EstadoSinDeuda
	}
	if limite > 0 && saldo >= limite {
		return EstadoLimiteSuperado
	}
	return EstadoDentroLimite
}

// SuperaLimite informa si aplicar un nuevo cargo superaría el límite (0 = sin límite).
func SuperaLimite(saldoActual, limite, cargo dinero.Centavos) bool {
	if limite <= 0 {
		return false
	}
	return cargo > limite-saldoActual
}

// ValidarClaveSolicitud exige la clave común (shared/solicitud). nil vale: sin clave (ADR 0062).
func ValidarClaveSolicitud(clave *string) error {
	if clave != nil && !solicitud.ClaveValida(*clave) {
		return DatosInvalidos("La clave de la solicitud no es válida.")
	}
	return nil
}

func igualOpcional[T comparable](a, b *T) bool {
	return a == b || (a != nil && b != nil && *a == *b)
}

// EsMismoCobroCC dice si el pedido repite el cobro ya guardado (ADR 0062). Compara valores normalizados: textos sin
// espacios en los extremos, medio vacío = EFECTIVO y recibido ausente = monto. El PIN no se compara.
// El receptor se compara si el primer cobro lo guardó. Si no lo guardó, uno nuevo es otro dato solo cuando se habría
// guardado: hay comprobante y no hay tope (sinTope, ADR 0041). Bajo el tope se ignoró y no quedó con qué comparar.
func EsMismoCobroCC(primero ResultadoCobroCC, clienteID int64, p PedidoCobroCC, sinTope bool) bool {
	medio := p.Medio
	if medio == "" {
		medio = "EFECTIVO"
	}
	recibido := p.MontoCentavos
	if p.EfectivoRecibidoCentavos != nil {
		recibido = *p.EfectivoRecibidoCentavos
	}
	pago, mov := primero.Pago, primero.Movimiento
	if mov.ClienteID != clienteID || pago.Medio != medio || pago.MontoCentavos != p.MontoCentavos ||
		primero.EfectivoRecibidoCentavos != recibido || !igualOpcional(pago.CuentaCobroID, p.CuentaCobroID) ||
		!igualOpcional(textoOpcional(mov.Nota), textoOpcional(p.Nota)) {
		return false
	}
	if medio == "TARJETA" && (!igualOpcional(textoOpcional(pago.MarcaTarjeta), textoOpcional(p.MarcaTarjeta)) ||
		!igualOpcional(pago.Cuotas, p.Cuotas) || !igualOpcional(textoOpcional(pago.Lote), textoOpcional(p.Lote)) ||
		!igualOpcional(textoOpcional(pago.Cupon), textoOpcional(p.Cupon))) {
		return false
	}
	if medio == "EFECTIVO" && (primero.FacturaPedida != p.Facturar ||
		(p.Facturar && p.CuitFactura != "" && p.CuitFactura != primero.CuitFactura)) {
		return false
	}
	if mov.Receptor == nil {
		return p.Receptor == nil || !sinTope || primero.FacturableCentavos == 0
	}
	return igualOpcional(mov.Receptor, p.Receptor)
}

const mensajeTarjetaIncompleta = "Completá marca, cuotas, lote y cupón para cobrar con tarjeta."

// ExigirLoteYCupon rechaza un cobro con tarjeta a mano sin lote o sin cupón: solo con «Controlar lotes de tarjeta»
// prendido (RF-53, RN-12, ADR 0132).
func (p PedidoCobroCC) ExigirLoteYCupon() error {
	if p.Medio == "TARJETA" && (textoOpcional(p.Lote) == nil || textoOpcional(p.Cupon) == nil) {
		return DatosInvalidos(mensajeTarjetaIncompleta)
	}
	return nil
}

// ValidarCobroCC valida el abono, efectivo recibido opcional y nota, y calcula
// el vuelto (RF-21, CP-29, RNF-12).
func ValidarCobroCC(saldoActual dinero.Centavos, p PedidoCobroCC) (ResultadoValidacionCobroCC, error) {
	if p.MontoCentavos <= 0 || p.MontoCentavos > dinero.MaxImporteCentavos {
		return ResultadoValidacionCobroCC{}, DatosInvalidos("El monto a cobrar tiene que ser mayor a $0 y hasta $100.000.000.")
	}
	nota := textoOpcional(p.Nota)
	if nota != nil && utf8.RuneCountInString(*nota) > maxNotaMovCC {
		return ResultadoValidacionCobroCC{}, DatosInvalidos("La nota no puede superar los 500 caracteres.")
	}
	medio := p.Medio
	if medio == "" {
		medio = "EFECTIVO"
	}
	switch medio {
	case "EFECTIVO":
		if p.CuentaCobroID != nil {
			return ResultadoValidacionCobroCC{}, DatosInvalidos("El efectivo no lleva cuenta de cobro.")
		}
	case "TRANSFERENCIA", "QR", "TARJETA":
		if p.EfectivoRecibidoCentavos != nil {
			return ResultadoValidacionCobroCC{}, DatosInvalidos("Ese medio de pago no lleva efectivo recibido.")
		}
		if p.CuentaCobroID == nil || *p.CuentaCobroID <= 0 {
			return ResultadoValidacionCobroCC{}, DatosInvalidos("Elegí una cuenta de cobro válida.")
		}
		if medio == "TARJETA" && (textoOpcional(p.MarcaTarjeta) == nil || p.Cuotas == nil || *p.Cuotas < 1 ||
			(textoOpcional(p.Lote) == nil) != (textoOpcional(p.Cupon) == nil)) {
			return ResultadoValidacionCobroCC{}, DatosInvalidos(mensajeTarjetaIncompleta)
		}
	default:
		return ResultadoValidacionCobroCC{}, DatosInvalidos("Ese medio de pago no está habilitado.")
	}
	recibido := p.MontoCentavos
	if p.EfectivoRecibidoCentavos != nil {
		recibido = *p.EfectivoRecibidoCentavos
		if recibido < p.MontoCentavos {
			return ResultadoValidacionCobroCC{}, DatosInvalidos("El efectivo recibido no puede ser menor al monto a cobrar.")
		}
		if recibido > dinero.MaxImporteCentavos {
			return ResultadoValidacionCobroCC{}, DatosInvalidos("El efectivo recibido no puede superar $100.000.000.")
		}
	}
	if saldoActual <= 0 {
		return ResultadoValidacionCobroCC{}, ErrSinDeuda
	}
	if p.MontoCentavos > saldoActual && !p.AFavor {
		return ResultadoValidacionCobroCC{}, ErrAbonoSuperaDeuda
	}
	return ResultadoValidacionCobroCC{
		Medio:                    medio,
		MontoCentavos:            p.MontoCentavos,
		EfectivoRecibidoCentavos: recibido,
		VueltoCentavos:           recibido - p.MontoCentavos,
		Nota:                     nota,
	}, nil
}

// CalcularDiasDeudaBA devuelve los días calendario transcurridos entre
// ultimoMov y ahora en zona America/Argentina/Buenos_Aires (0 si es futura).
func CalcularDiasDeudaBA(ultimoMov, ahora time.Time) int {
	movBA := ultimoMov.In(locBuenosAires)
	ahBA := ahora.In(locBuenosAires)
	dMov := time.Date(movBA.Year(), movBA.Month(), movBA.Day(), 0, 0, 0, 0, time.UTC)
	dAh := time.Date(ahBA.Year(), ahBA.Month(), ahBA.Day(), 0, 0, 0, 0, time.UTC)
	dias := int(dAh.Sub(dMov) / (24 * time.Hour))
	if dias < 0 {
		return 0
	}
	return dias
}

// ValidarCobroVenta valida los tramos de pago (EFECTIVO y/o FIADO) de una
// venta sin redondear ningún importe (RF-06, RF-21, RF-40, RF-71, RNF-12).
func ValidarCobroVenta(p PedidoCobroVentaTx) (ResultadoCobroVenta, error) {
	if p.VentaID <= 0 || p.TurnoID <= 0 || p.UsuarioID <= 0 {
		return ResultadoCobroVenta{}, DatosInvalidos("Los datos de la venta o del turno no son válidos.")
	}
	if p.TotalFinalCentavos <= 0 || p.TotalFinalCentavos > dinero.MaxImporteCentavos {
		return ResultadoCobroVenta{}, DatosInvalidos("El total a cobrar tiene que ser mayor a $0 y hasta $100.000.000.")
	}
	if len(p.Tramos) == 0 {
		return ResultadoCobroVenta{}, DatosInvalidos("Elegí al menos un medio de pago.")
	}

	if len(p.Tramos) > 5 {
		return ResultadoCobroVenta{}, DatosInvalidos("Podés usar hasta 5 pagos por venta.")
	}
	vistos := make(map[string]bool, len(p.Tramos))
	pagos := make([]Pago, 0, len(p.Tramos))
	var (
		suma             dinero.Centavos
		efectivoRecibido dinero.Centavos
		vueltoTotal      dinero.Centavos
		montoFiado       dinero.Centavos
	)

	for _, tr := range p.Tramos {
		switch tr.Medio {
		case "EFECTIVO", "FIADO", "TRANSFERENCIA", "QR", "TARJETA":
		default:
			return ResultadoCobroVenta{}, DatosInvalidos("Ese medio de pago no está habilitado.")
		}
		clave := tr.Medio
		if tr.Medio != "EFECTIVO" && tr.Medio != "FIADO" {
			var cuenta int64
			if tr.CuentaCobroID != nil {
				cuenta = *tr.CuentaCobroID
			}
			clave = tr.Medio + ":" + strconv.FormatInt(cuenta, 10)
		}
		if vistos[clave] {
			return ResultadoCobroVenta{}, DatosInvalidos("No podés repetir el mismo medio de pago.")
		}
		vistos[clave] = true

		if tr.MontoCentavos <= 0 || tr.MontoCentavos > dinero.MaxImporteCentavos {
			return ResultadoCobroVenta{}, DatosInvalidos("El monto de cada pago tiene que ser mayor a $0 y hasta $100.000.000.")
		}

		var vueltoTramo dinero.Centavos
		switch tr.Medio {
		case "EFECTIVO":
			if tr.EfectivoRecibidoCentavos == nil {
				return ResultadoCobroVenta{}, DatosInvalidos("Indicá el efectivo recibido.")
			}
			rec := *tr.EfectivoRecibidoCentavos
			if rec < tr.MontoCentavos {
				return ResultadoCobroVenta{}, DatosInvalidos("El efectivo recibido no puede ser menor al monto a cobrar.")
			}
			if rec > dinero.MaxImporteCentavos {
				return ResultadoCobroVenta{}, DatosInvalidos("El efectivo recibido no puede superar $100.000.000.")
			}
			vueltoTramo = rec - tr.MontoCentavos
			efectivoRecibido = rec
			vueltoTotal = vueltoTramo
		case "FIADO":
			if tr.EfectivoRecibidoCentavos != nil {
				return ResultadoCobroVenta{}, DatosInvalidos("El pago fiado no lleva efectivo recibido.")
			}
			if p.ClienteID == nil || *p.ClienteID <= 0 {
				return ResultadoCobroVenta{}, DatosInvalidos("Elegí un cliente válido para cobrar con fiado.")
			}
			montoFiado = tr.MontoCentavos
		case "TRANSFERENCIA", "QR", "TARJETA":
			if tr.EfectivoRecibidoCentavos != nil {
				return ResultadoCobroVenta{}, DatosInvalidos("Ese medio de pago no lleva efectivo recibido.")
			}
			if tr.CuentaCobroID == nil || *tr.CuentaCobroID <= 0 {
				return ResultadoCobroVenta{}, DatosInvalidos("Elegí una cuenta de cobro válida.")
			}
			if tr.Medio == "TARJETA" {
				if tr.IntentoCobroID != nil && !tr.AprobadoManual {
					if textoOpcional(tr.IDExterno) == nil {
						return ResultadoCobroVenta{}, DatosInvalidos("Falta el identificador externo del cobro con tarjeta.")
					}
				} else if textoOpcional(tr.MarcaTarjeta) == nil || tr.Cuotas == nil || *tr.Cuotas < 1 ||
					(textoOpcional(tr.Lote) == nil) != (textoOpcional(tr.Cupon) == nil) {
					return ResultadoCobroVenta{}, DatosInvalidos(mensajeTarjetaIncompleta)
				}
			}
		}

		if suma > dinero.MaxImporteCentavos-tr.MontoCentavos {
			return ResultadoCobroVenta{}, DatosInvalidos("La suma de los pagos supera el tope permitido.")
		}
		suma += tr.MontoCentavos

		ventaID := p.VentaID
		pagos = append(pagos, Pago{
			VentaID:              &ventaID,
			TurnoID:              p.TurnoID,
			CuentaCobroID:        tr.CuentaCobroID,
			Medio:                tr.Medio,
			MontoCentavos:        tr.MontoCentavos,
			VueltoCentavos:       vueltoTramo,
			Estado:               "APROBADO",
			AprobadoManual:       tr.AprobadoManual,
			IntentoCobroID:       tr.IntentoCobroID,
			IDExterno:            tr.IDExterno,
			ComisionRealCentavos: tr.ComisionRealCentavos,
			MarcaTarjeta:         tr.MarcaTarjeta,
			Ultimos4:             tr.Ultimos4,
			Cuotas:               tr.Cuotas,
			Lote:                 tr.Lote,
			Cupon:                tr.Cupon,
		})
	}

	if suma != p.TotalFinalCentavos {
		return ResultadoCobroVenta{}, DatosInvalidos("La suma de los pagos tiene que ser igual al total del ticket.")
	}

	return ResultadoCobroVenta{
		Pagos:                    pagos,
		EfectivoRecibidoCentavos: efectivoRecibido,
		VueltoCentavos:           vueltoTotal,
		MontoFiadoCentavos:       montoFiado,
	}, nil
}

// CuentaCobroCC es lo que Alt+W necesita de una cuenta de cobro (solo lectura, T-PC3-04).
type CuentaCobroCC struct {
	CUIT                string
	Activa              bool
	AdmiteTransferencia bool
	AdmiteQR            bool
	AdmiteTarjeta       bool
}

// Admite dice si la cuenta está activa y admite el medio.
func (c CuentaCobroCC) Admite(medio string) bool {
	if !c.Activa {
		return false
	}
	switch medio {
	case "TRANSFERENCIA":
		return c.AdmiteTransferencia
	case "QR":
		return c.AdmiteQR
	case "TARJETA":
		return c.AdmiteTarjeta
	}
	return false
}

// AbonoPendienteCC es un abono (movimiento < 0) con remanente sin imputar.
type AbonoPendienteCC struct {
	MovimientoID      int64
	RemanenteCentavos dinero.Centavos
	// YaFacturado: es el sobrante de un cobro que ya salió en su factura (ADR 0097).
	YaFacturado bool
}

// ReceptorDeDocumento arma el receptor Consumidor Final (condición 5) a partir del documento de la ficha: 7 u 8
// cifras es DNI (96) y 11 con dígito verificador es CUIT (80). false si no hay o no sirve.
func ReceptorDeDocumento(doc *string) (ReceptorCC, bool) {
	if doc == nil {
		return ReceptorCC{}, false
	}
	switch len(*doc) {
	case 7, 8:
		if _, err := strconv.ParseUint(*doc, 10, 64); err != nil {
			return ReceptorCC{}, false
		}
		return ReceptorCC{DocTipo: 96, DocNro: *doc, CondicionIVA: 5}, true
	case 11:
		n, err := cuit.Normalizar(*doc)
		if err != nil || n != *doc {
			return ReceptorCC{}, false
		}
		return ReceptorCC{DocTipo: 80, DocNro: n, CondicionIVA: 5}, true
	}
	return ReceptorCC{}, false
}
