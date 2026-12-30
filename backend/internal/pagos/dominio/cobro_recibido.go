package dominio

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"pos/backend/internal/shared/dinero"
)

// EstadoCobroRecibido es el estado de un cobro recibido (documento maestro 7.4, RN-23).
type EstadoCobroRecibido string

const (
	CobroRecibidoRecibido  EstadoCobroRecibido = "Recibido"
	CobroRecibidoARevisar  EstadoCobroRecibido = "ARevisar"
	CobroRecibidoAFacturar EstadoCobroRecibido = "AFacturar"
	CobroRecibidoNoEsVenta EstadoCobroRecibido = "NoEsVenta"
)

// EventoCobroRecibido representa una transición posible de un cobro recibido (7.4).
type EventoCobroRecibido string

const (
	EvCobroAFacturar      EventoCobroRecibido = "a_facturar"
	EvCobroNoCumpleRN23   EventoCobroRecibido = "no_cumple_rn23"
	EvCobroNoEsVenta      EventoCobroRecibido = "no_es_venta"
	EvCobroVolverARevisar EventoCobroRecibido = "volver_a_revisar"
)

// ErrTransicionCobroRecibido indica un cambio de estado no permitido en 7.4.
var ErrTransicionCobroRecibido = errors.New("pagos: transición de cobro recibido no permitida")

var transicionesCobroRecibido = map[EstadoCobroRecibido]map[EventoCobroRecibido]EstadoCobroRecibido{
	CobroRecibidoRecibido: {
		EvCobroAFacturar:    CobroRecibidoAFacturar,
		EvCobroNoCumpleRN23: CobroRecibidoARevisar,
		EvCobroNoEsVenta:    CobroRecibidoNoEsVenta,
	},
	CobroRecibidoARevisar: {
		EvCobroAFacturar: CobroRecibidoAFacturar,
		EvCobroNoEsVenta: CobroRecibidoNoEsVenta,
	},
	CobroRecibidoNoEsVenta: {
		EvCobroVolverARevisar: CobroRecibidoARevisar,
	},
}

// Valido informa si el estado pertenece al diagrama 7.4.
func (e EstadoCobroRecibido) Valido() bool {
	switch e {
	case CobroRecibidoRecibido, CobroRecibidoARevisar, CobroRecibidoAFacturar, CobroRecibidoNoEsVenta:
		return true
	default:
		return false
	}
}

// Aplicar ejecuta el evento sobre el estado según la tabla 7.4 o devuelve
// ErrTransicionCobroRecibido sin alterar el estado.
func (e EstadoCobroRecibido) Aplicar(ev EventoCobroRecibido) (EstadoCobroRecibido, error) {
	if hacia, ok := transicionesCobroRecibido[e][ev]; ok {
		return hacia, nil
	}
	return e, fmt.Errorf("%w: %s → %s", ErrTransicionCobroRecibido, e, ev)
}

// TipoCobroRecibido clasifica el ingreso acreditado en Mercado Pago (RF-80, RN-23).
type TipoCobroRecibido string

const (
	TipoCobroTransferenciaCVU TipoCobroRecibido = "TRANSFERENCIA_CVU"
	TipoCobroEnvioMP          TipoCobroRecibido = "ENVIO_MP"
	TipoCobroOtroIngreso      TipoCobroRecibido = "OTRO_INGRESO"
)

// EstadoConsultaCobros refleja el resultado de la última consulta de cobros de una cuenta.
type EstadoConsultaCobros string

const (
	ConsultaCobrosOK             EstadoConsultaCobros = "OK"
	ConsultaCobrosSinConexion    EstadoConsultaCobros = "SIN_CONEXION"
	ConsultaCobrosTokenRechazado EstadoConsultaCobros = "TOKEN_RECHAZADO"
)

// Valido informa si el estado de consulta pertenece a los admitidos en la base.
func (e EstadoConsultaCobros) Valido() bool {
	switch e {
	case ConsultaCobrosOK, ConsultaCobrosSinConexion, ConsultaCobrosTokenRechazado:
		return true
	default:
		return false
	}
}

// CobroRecibido representa un ingreso acreditado en Mercado Pago sin venta en caja (RF-80, RN-23).
type CobroRecibido struct {
	ID            int64
	CuentaCobroID int64
	CuentaNombre  string
	IDExterno     string
	OperacionID   string
	Monto         dinero.Centavos
	FechaPago     time.Time
	Tipo          TipoCobroRecibido
	Estado        EstadoCobroRecibido
	PagoID        *int64
	// VentaNumeroTicket es el ticket de la venta vinculada (solo lectura).
	VentaNumeroTicket *int64
	// NombrePagador y Medio: ver PagoMP (ADR 0100).
	NombrePagador, Medio string
	// VentaFacturada: la venta vinculada ya tiene la factura de ese pago. MarcadoPor: quién marcó «No es venta».
	VentaFacturada bool
	MarcadoPor     string
	// VentaSugerida es el ticket de la venta anotada a mano con otro monto (motivo monto_distinto_venta) y PagoAnotado el
	// pago que puede ser este cobro (motivo pago_anotado). Solo lectura.
	VentaSugerida *int64
	PagoAnotado   *PagoAnotado
	E2EFin        string
	CreatedAt     time.Time
	// MontoDevuelto es lo que Mercado Pago informó devuelto del cobro. MotivoGuardado es por qué el cierre o el worker lo
	// dejaron a revisar (cobro_retencion).
	MontoDevuelto  dinero.Centavos
	MotivoGuardado MotivoARevisar
	// ComisionReal es la comisión que informó MP al detectar el cobro (RN-26, ADR 0055); nil si no llegó.
	// Se guarda solo al insertar y no se lee en los listados.
	ComisionReal *dinero.Centavos
	// Comprobante es la Factura C vigente del cobro (solo lectura, RF-81).
	Comprobante *ComprobanteCobro
	// MotivoARevisar explica por qué un cobro ARevisar no se factura solo (solo lectura).
	MotivoARevisar MotivoARevisar
	// FacturaPedida: alguien tocó «Facturar» y el pedido todavía no se procesó (solo al buscar vínculos).
	FacturaPedida bool
	// FacturaEnCola: la factura automática ya se pidió y el worker todavía no la procesó; sale si el cobro sigue Recibido.
	FacturaEnCola bool
	// RetenidoPor son los tickets sin cobrar con ese total que había cuando llegó: no se facturó solo (ADR 0113).
	RetenidoPor []int64
	// Tickets son esos tickets, para mostrarlos (solo lectura).
	Tickets []TicketEsperando
	// Fiados son los clientes que deben justo este monto de algo ya facturado (motivo fiado_facturado). Solo lectura.
	Fiados []FiadoPosible
}

// TicketEsperando es un ticket sin cobrar (en espera o abierto en la caja) cuyo total coincide con un cobro que llegó.
// Hora es la de creación del ticket; TotalCentavos, el que tiene ahora.
type TicketEsperando struct {
	VentaID, NumeroTicket int64
	Hora                  time.Time
	Total                 dinero.Centavos
	EnEspera              bool
	Estado                string
}

// YaFacturado: tiene su factura o está por salir.
func (c CobroRecibido) YaFacturado() bool {
	return c.Estado == CobroRecibidoAFacturar || c.FacturaPedida
}

// ComprobanteCobro resume la factura de un cobro recibido para la pantalla.
type ComprobanteCobro struct {
	PuntoVenta      int
	ID              int64
	Estado          string
	Numero          *int64
	Monto           int64
	CobroRecibidoID int64
}

// EstadoConsultaCuenta resume el estado de monitoreo y la última consulta de una cuenta MP.
type EstadoConsultaCuenta struct {
	CuentaCobroID    int64
	CuentaNombre     string
	VerCobros        bool
	SonidoCobros     bool
	RubroID          int64 // 0 = sin rubro (RF-81)
	UltimaConsultaEn *time.Time
	UltimoIntentoEn  time.Time
	Estado           EstadoConsultaCobros
}

// Límites del intervalo de consulta de cobros recibidos (RF-80).
const (
	MinIntervaloCobrosS = 30
	MaxIntervaloCobrosS = 60
)

// ConfigCobrosRecibidos configura el monitoreo periódico de cobros recibidos (RF-80).
type ConfigCobrosRecibidos struct {
	IntervaloS int `json:"intervalo_s"`
	// Cuánto puede diferir un pago anotado a mano el mismo día para avisar al «Facturar»: el mayor de los dos (ver
	// MargenMontoCercano). Los dos en 0 = solo el monto igual.
	MontoCercanoPB       int64           `json:"monto_cercano_pb"`
	MontoCercanoCentavos dinero.Centavos `json:"monto_cercano_centavos"`
}

// Valores por defecto del monto «cercano»: 10 % o $ 500.
const (
	MontoCercanoPBPorDefecto                       = 1_000
	MontoCercanoCentavosPorDefecto dinero.Centavos = 50_000
	maxMontoCercanoCentavos        dinero.Centavos = 10_000_000_000
)

// ConfigCobrosRecibidosPorDefecto devuelve la configuración inicial (30 s).
func ConfigCobrosRecibidosPorDefecto() ConfigCobrosRecibidos {
	return ConfigCobrosRecibidos{IntervaloS: MinIntervaloCobrosS,
		MontoCercanoPB: MontoCercanoPBPorDefecto, MontoCercanoCentavos: MontoCercanoCentavosPorDefecto}
}

// ValidarConfigCobrosRecibidos exige un intervalo entre 30 y 60 segundos.
func ValidarConfigCobrosRecibidos(c ConfigCobrosRecibidos) error {
	if c.IntervaloS < MinIntervaloCobrosS || c.IntervaloS > MaxIntervaloCobrosS {
		return DatosInvalidos("Elegí un intervalo entre 30 y 60 segundos.")
	}
	if c.MontoCercanoPB < 0 || c.MontoCercanoPB > 10_000 || c.MontoCercanoCentavos < 0 || c.MontoCercanoCentavos > maxMontoCercanoCentavos {
		return DatosInvalidos("El margen de monto para avisar no es válido.")
	}
	return nil
}

// ClasificarPagoRecibido evalúa un pago de Mercado Pago y determina si es un
// cobro recibido entrante válido y en qué tipo y estado inicial entra (RN-23, RF-80).
func ClasificarPagoRecibido(p PagoMP, mpUserID int64) (TipoCobroRecibido, EstadoCobroRecibido, bool) {
	if p.ID <= 0 || p.Monto <= 0 {
		return "", "", false
	}
	// Un pago devuelto en parte sigue aprobado: se guarda para verlo, pero nunca se factura solo (ADR 0114).
	if p.Devuelto > 0 {
		p.Detalle = "accredited"
		tipo, _, ok := ClasificarPagoRecibido(conDevuelto(p, 0), mpUserID)
		return tipo, CobroRecibidoARevisar, ok
	}
	if p.Estado != "approved" || p.Detalle != "accredited" {
		return "", "", false
	}
	if p.CollectorID != 0 && p.CollectorID != mpUserID {
		return "", "", false
	}
	if EsTransferenciaCVU(p, mpUserID) {
		return TipoCobroTransferenciaCVU, CobroRecibidoRecibido, true
	}
	if mpUserID <= 0 || p.CollectorID != mpUserID {
		return "", "", false
	}
	if EsEnvioMP(p, mpUserID) {
		return TipoCobroEnvioMP, CobroRecibidoRecibido, true
	}
	return TipoCobroOtroIngreso, CobroRecibidoARevisar, true
}

func conDevuelto(p PagoMP, d dinero.Centavos) PagoMP {
	p.Devuelto = d
	return p
}

// PagoTransferenciaManual es un pago de transferencia pasado a mano que espera
// su cobro recibido (RN-03, RN-23).
type PagoTransferenciaManual struct {
	ID, CuentaCobroID int64
	Monto             dinero.Centavos
	InicioCobro       time.Time
	CreadoEn          time.Time
	// SinCobro: ya se dijo que no es ninguno de los cobros facturados que había (ADR 0084).
	SinCobro bool
	// Esperando: su factura está retenida hasta que se elija su cobro.
	Esperando bool
	// DeCuenta: es un cobro de cuenta corriente (Alt+W); el cliente suele transferir mucho antes de avisar.
	DeCuenta bool
	// VentaID e InicioVenta son los de la venta (cero en un cobro de cuenta): el ticket pudo estar en espera (ADR 0113).
	VentaID     int64
	InicioVenta time.Time
	// SinSistema: la venta se hizo en un celular sin conexión y InicioCobro es su hora (RN-28.5). Medio dice cómo se cobró.
	SinSistema bool
	Medio      string
	// NoSeUneSolo: quien pasó la venta dijo que no es ninguno de los cobros que había, o no eligió entre varios. Lo elige el
	// Dueño; mientras tanto compite por los cobros como cualquiera que espera.
	NoSeUneSolo bool
}

// horasSinSistema es hasta cuánto después de una venta sin sistema puede haber entrado su cobro.
func (v VentanaVinculo) horasSinSistema() time.Duration {
	if v.TicketMax > 0 {
		return v.TicketMax
	}
	return TicketMaxPorDefecto
}

// ventanaSinSistema: se une solo lo que entró desde la hora de la venta; para elegir se mira también antes y hasta que se
// pasó a la caja.
func (p PagoTransferenciaManual) ventanaSinSistema(v VentanaVinculo) (desde, hasta time.Time) {
	desde, hasta = p.InicioCobro, p.InicioCobro.Add(v.horasSinSistema())
	if v.ParaElegir {
		desde = desde.Add(-v.horasSinSistema())
		if t := p.CreadoEn.Add(v.Despues); t.After(hasta) {
			hasta = t
		}
	}
	return desde, hasta
}

// HastaCuando es hasta qué hora hay que buscar cobros que puedan ser de p.
func (p PagoTransferenciaManual) HastaCuando(v VentanaVinculo) time.Time {
	if p.SinSistema {
		v.ParaElegir = true
		_, hasta := p.ventanaSinSistema(v)
		return hasta
	}
	return p.CreadoEn.Add(v.Despues)
}

// EsCandidato dice si c puede ser la transferencia de p: misma cuenta y monto, dentro de la ventana y sin vínculo.
func (p PagoTransferenciaManual) EsCandidato(c CobroRecibido, v VentanaVinculo) bool {
	if c.PagoID != nil || c.CuentaCobroID != p.CuentaCobroID || c.Monto != p.Monto || (p.SinCobro && c.YaFacturado()) {
		return false
	}
	if c.Estado != CobroRecibidoRecibido && c.Estado != CobroRecibidoARevisar && c.Estado != CobroRecibidoAFacturar {
		return false
	}
	// El QR y la tarjeta de una venta sin sistema llegan como otro ingreso (RN-28.5, CP-118).
	if c.Tipo != TipoCobroTransferenciaCVU && c.Tipo != TipoCobroEnvioMP && (!p.SinSistema || p.Medio == "TRANSFERENCIA") {
		return false
	}
	if p.SinSistema {
		desde, hasta := p.ventanaSinSistema(v)
		return !c.FechaPago.Before(desde) && !c.FechaPago.After(hasta)
	}
	return !c.FechaPago.Before(p.InicioCobro.Add(-v.Antes)) && !c.FechaPago.After(p.CreadoEn.Add(v.Despues))
}

// AntesParaElegir es hasta cuánto antes de anotar el pago pudo hacerse la transferencia (RN-23.3, propuesta 0072).
// Fuera de la ventana de RN-03 nada se vincula solo: se pregunta.
const AntesParaElegir = 7 * 24 * time.Hour

// Amplia es la ventana para preguntar.
func (v VentanaVinculo) Amplia() VentanaVinculo {
	v.Antes = max(v.Antes, AntesParaElegir)
	return v
}

// TicketMaxPorDefecto es hasta cuánto antes de anotar el pago mira la ventana de una venta, aunque el ticket sea más viejo.
const TicketMaxPorDefecto = 12 * time.Hour

// DesdeTicket es desde cuándo pudo transferir el cliente de un ticket creado en creado, mirando desde ref, con max como tope
// (cero: TicketMaxPorDefecto).
func DesdeTicket(creado, ref time.Time, max time.Duration) time.Time {
	if max <= 0 {
		max = TicketMaxPorDefecto
	}
	if tope := ref.Add(-max); creado.Before(tope) {
		return tope
	}
	return creado
}

// VentanaParaElegir es dónde se buscan los cobros por los que p tiene que esperar: 7 días en un cobro de cuenta; en una venta,
// desde que se creó el ticket (puede haber estado en espera), sin achicar nunca la de RN-03.
func (p PagoTransferenciaManual) VentanaParaElegir(v VentanaVinculo) VentanaVinculo {
	if p.DeCuenta {
		return v.Amplia()
	}
	if p.SinSistema {
		v.Antes, v.ParaElegir = max(v.Antes, v.horasSinSistema()), true
		return v
	}
	if !p.InicioVenta.IsZero() {
		v.Antes = max(v.Antes, p.InicioCobro.Sub(DesdeTicket(p.InicioVenta, p.CreadoEn, v.TicketMax)))
	}
	return v
}

// obligaAElegir: facturar el pago teniendo a c de candidato puede facturar dos veces la misma plata. En un cobro de cuenta
// alcanza con que exista el candidato: si no se une, después se puede facturar aparte.
// También el que quedó frenado por un ticket en espera: hay que decir de quién es (ADR 0113).
func (c CobroRecibido) obligaAElegir(deCuenta bool) bool {
	return deCuenta || c.YaFacturado() || c.FacturaEnCola || len(c.RetenidoPor) > 0
}

// HayQueElegir: p sigue sin vínculo y puede ser uno de los cobros de su ventana (RN-23.3, ADR 0084 y 0085).
func HayQueElegir(p PagoTransferenciaManual, cobros []CobroRecibido, v VentanaVinculo) bool {
	return slices.ContainsFunc(cobros, func(c CobroRecibido) bool {
		return c.obligaAElegir(p.DeCuenta) && p.EsCandidato(c, p.VentanaParaElegir(v))
	})
}

// TransferenciaAElegir es un pago cuya factura espera que se elija a qué cobro recibido corresponde.
type TransferenciaAElegir struct {
	PagoID        int64
	VentaID       *int64
	NumeroTicket  *int64
	Cliente       string // en un cobro de cuenta
	CuentaCobroID int64
	CuentaNombre  string
	Monto         dinero.Centavos
	CreadoEn      time.Time
	Candidatos    []CobroRecibido
	// SinSistema: es de una venta hecha sin sistema. Espera a su cobro o al Dueño aunque no haya ningún candidato.
	SinSistema bool
}

// SigueEsperando: todavía hay un candidato por el que no se puede facturar sin preguntar.
func (t TransferenciaAElegir) SigueEsperando() bool {
	return t.SinSistema || slices.ContainsFunc(t.Candidatos, func(c CobroRecibido) bool { return c.obligaAElegir(t.VentaID == nil) })
}

// VentanaVinculo es la tolerancia de tiempo para emparejar un pago con un cobro.
type VentanaVinculo struct {
	Antes, Despues time.Duration
	// TicketMax: cuánto antes de anotar el pago puede llegar la ventana de una venta (cero: TicketMaxPorDefecto).
	TicketMax time.Duration
	// ParaElegir: es la ventana ancha, la de preguntar (VentanaParaElegir).
	ParaElegir bool
}

// seUneSolo: el cobro puede unirse sin preguntar. El frenado por un ticket en espera, solo con la venta de ese único ticket.
func (p PagoTransferenciaManual) seUneSolo(c CobroRecibido) bool {
	if p.SinSistema {
		if p.SinCobro || p.NoSeUneSolo || c.MontoDevuelto > 0 || len(c.RetenidoPor) > 0 {
			return false
		}
		// A revisar solo por ser otro ingreso, o porque el cierre lo dejó esperando a las ventas sin sistema.
		return c.Estado != CobroRecibidoARevisar || c.MotivoGuardado == MotivoVentaSinSistema ||
			(c.Tipo == TipoCobroOtroIngreso && c.MotivoGuardado == MotivoNinguno)
	}
	switch c.Estado {
	case CobroRecibidoRecibido, CobroRecibidoAFacturar:
		return true
	case CobroRecibidoARevisar:
		return !p.SinCobro && len(c.RetenidoPor) == 1 && c.RetenidoPor[0] == p.VentaID
	}
	return false
}

// ParVinculo une un pago con un cobro recibido.
type ParVinculo struct{ PagoID, CobroID int64 }

// ResultadoVinculo son los vínculos seguros y los cobros ambiguos a revisar.
type ResultadoVinculo struct {
	Pares    []ParVinculo
	ARevisar []int64 // ordenado por ID
	// HayQueElegir: el pago recién creado queda sin factura hasta que se elija su cobro (HayQueElegir).
	HayQueElegir bool
}

// EmparejarTransferenciaManual empareja pagos y cobros por cuenta, monto exacto
// y ventana de tiempo. Solo vincula cuando el par es único de ambos lados; si
// no, los cobros Recibido involucrados van a ARevisar (RN-03, RN-23).
func EmparejarTransferenciaManual(pagos []PagoTransferenciaManual, cobros []CobroRecibido, v VentanaVinculo) ResultadoVinculo {
	candidatos := make([][]int, len(pagos)) // índices de cobros por pago
	pagosDeCobro := make([]int, len(cobros))
	for i, p := range pagos {
		for j, c := range cobros {
			if !p.EsCandidato(c, v) {
				continue
			}
			candidatos[i] = append(candidatos[i], j)
			pagosDeCobro[j]++
		}
	}
	// Los que esperan que se elija compiten también por los de su ventana ancha, aunque no se unan solos a ellos.
	for i, p := range pagos {
		for j, c := range cobros {
			if p.Esperando && !slices.Contains(candidatos[i], j) && p.EsCandidato(c, p.VentanaParaElegir(v)) {
				pagosDeCobro[j]++
			}
		}
	}
	var res ResultadoVinculo
	pareado := make([]bool, len(cobros))
	for i, p := range pagos {
		if len(candidatos[i]) != 1 {
			continue
		}
		j := candidatos[i][0]
		// En una venta, tampoco si hay otro candidato desde que se creó el ticket (ADR 0113).
		if !p.DeCuenta && slices.ContainsFunc(cobros, func(c CobroRecibido) bool {
			return c.ID != cobros[j].ID && p.EsCandidato(c, p.VentanaParaElegir(v))
		}) {
			continue
		}
		if pagosDeCobro[j] == 1 && p.seUneSolo(cobros[j]) {
			res.Pares = append(res.Pares, ParVinculo{PagoID: p.ID, CobroID: cobros[j].ID})
			pareado[j] = true
		}
	}
	for j, c := range cobros {
		if pagosDeCobro[j] > 0 && !pareado[j] && c.Estado == CobroRecibidoRecibido {
			res.ARevisar = append(res.ARevisar, c.ID)
		}
	}
	sort.Slice(res.ARevisar, func(a, b int) bool { return res.ARevisar[a] < res.ARevisar[b] })
	return res
}

// PagoAnotado es un pago anotado a mano, para decir cuál puede ser el cobro. Cliente "" si no se sabe.
type PagoAnotado struct {
	Fecha   time.Time
	Cliente string
	Monto   dinero.Centavos
}

// MontoAFacturar es por cuánto se factura el cobro: lo que entró menos lo que Mercado Pago devolvió (ADR 0114).
func (c CobroRecibido) MontoAFacturar() dinero.Centavos { return max(c.Monto-c.MontoDevuelto, 0) }
