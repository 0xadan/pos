package dominio

import (
	"cmp"
	"pos/backend/internal/shared/reloj"
	"regexp"
	"slices"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Conciliación del mes para el contador (T-PC5-08, RF-89, RF-48, RN-04, RN-19, RN-23, RN-02, CP-68, CP-69).
// Todo es lógica pura sobre datos ya guardados: no consulta a Mercado Pago ni a ARCA y no cambia nada.

// HorasPendienteVencido es lo que puede esperar un comprobante PendienteCAE antes de ser una inconsistencia (RN-19).
const HorasPendienteVencido = 24

// Tipos de inconsistencia (RF-89 a, b, c, d).
const (
	IncSinComprobante    = "sin_comprobante"     // (a) pago digital sin comprobante con CAE
	IncPendienteVencido  = "pendiente_vencido"   // (a) PendienteCAE de más de 24 h
	IncRechazado         = "rechazado"           // (a) RechazadaARCA sin resolver
	IncDescartado        = "descartado"          // (a) descartado por el Dueño, sin otro comprobante
	IncAnuladaSinRehacer = "anulada_sin_rehacer" // pago de una venta con su factura anulada entera y sin otra (ADR 0124)
	IncCobroSinFactura   = "cobro_sin_factura"   // (b) cobro recibido sin venta, sin factura vigente y sin «No es venta»
	IncMontoDistinto     = "monto_distinto"      // (c) el comprobante no coincide con su pago o cobro
	IncDobleComprobante  = "doble_comprobante"   // el pago o cobro tiene más de una factura vigente (H19 a)
	IncCuitDistinto      = "cuit_distinto"       // la factura es de otro CUIT que la cuenta del pago (RN-16, H19 b)
	IncDevolucionSinNC   = "devolucion_sin_nc"   // (d) devolución de un pago facturado sin Nota de Crédito
	AccionFacturar       = "facturar"            // acciones sugeridas: la conciliación nunca las ejecuta
	AccionMarcarNoVenta  = "marcar_no_es_venta"  //
	AccionRevisar        = "revisar"             //
	PantallaComprobantes = "comprobantes"        // pantallas que ya existen para resolver cada caso
	PantallaContingencia = "contingencia"        //
	PantallaCobros       = "cobros_recibidos"    //
	PantallaDevoluciones = "devoluciones"        //
)

var reMes = regexp.MustCompile(`^[0-9]{4}-(0[1-9]|1[0-2])$`)

// Mes es un mes calendario en hora de Argentina, «AAAA-MM».
type Mes string

// ErrMesInvalido: el mes no tiene la forma AAAA-MM.
var ErrMesInvalido = &Error{CodigoDatosInvalidos, "Elegí un mes con la forma AAAA-MM (por ejemplo 2026-11)."}

// ParsearMes valida «AAAA-MM».
func ParsearMes(s string) (Mes, error) {
	if !reMes.MatchString(s) || s < "2000-01" {
		return "", ErrMesInvalido
	}
	return Mes(s), nil
}

func (m Mes) inicio() time.Time {
	t, _ := time.Parse("2006-01", string(m))
	return t
}

// Dias devuelve el primer día del mes y el primero del siguiente («AAAA-MM-DD»): [desde, hasta).
func (m Mes) Dias() (desde, hasta string) {
	return m.inicio().Format("2006-01-02"), m.inicio().AddDate(0, 1, 0).Format("2006-01-02")
}

// InstantesUTC devuelve [desde, hasta) como instantes UTC (el mes de Argentina empieza a las 03:00 UTC; sale de reloj.ZonaAR).
func (m Mes) InstantesUTC() (desde, hasta string) {
	const f = "2006-01-02T15:04:05.000Z"
	y, mm, _ := m.inicio().Date()
	d := time.Date(y, mm, 1, 0, 0, 0, 0, reloj.ZonaAR())
	return d.UTC().Format(f), d.AddDate(0, 1, 0).UTC().Format(f)
}

// Fin devuelve el último instante del mes (hora de Argentina).
func (m Mes) Fin() time.Time {
	_, hasta := m.InstantesUTC()
	t, _ := time.Parse("2006-01-02T15:04:05.000Z", hasta)
	return t.Add(-time.Millisecond)
}

// MesDeInstante devuelve el mes de Argentina de un instante UTC guardado («2026-12-01T02:50:00.000Z» es noviembre).
func MesDeInstante(utc string) Mes {
	t, err := time.Parse("2006-01-02T15:04:05.000Z", utc)
	if err != nil {
		return ""
	}
	return Mes(t.In(reloj.ZonaAR()).Format("2006-01"))
}

// MesDeDia devuelve el mes de un día «AAAA-MM-DD».
func MesDeDia(dia string) Mes {
	if len(dia) < 7 {
		return ""
	}
	return Mes(dia[:7])
}

// PagoConc es un pago digital (Transferencia, QR o Tarjeta) de una venta o de la cuenta corriente, o su devolución.
type PagoConc struct {
	ID, VentaID, MovimientoCCID, DevolucionID int64
	Medio, CUIT, Cuenta, Fecha                string // Fecha: instante UTC de created_at
	Monto                                     dinero.Centavos
	// Point: la tarjeta se cobró con la terminal Point (o la devolución devuelve un cobro así).
	Point bool
	// VentaConDevolucion: la venta del pago tiene devoluciones, así que ya no se vuelve a facturar.
	VentaConDevolucion bool
	// FacturableCC es lo imputado a cargos no facturados (RN-01); solo aplica a un pago de cuenta corriente.
	FacturableCC dinero.Centavos
	// Anulado: cobro de cuenta anulado después, en este mes o en otro. No se pide su factura (ADR 0126).
	Anulado bool
}

// CobroAnuladoConc es un cobro de cuenta digital anulado en el mes: resta en el mes en que se anuló (RF-89, ADR 0126).
type CobroAnuladoConc struct {
	AnulacionID, PagoID, ClienteID                 int64
	Cliente, Medio, CUIT, Cuenta, Fecha, AnuladoEn string // Fecha: la del cobro; las dos, instantes UTC
	Monto                                          dinero.Centavos
	Point                                          bool
	// PlataEntro: Mercado Pago había confirmado esa plata.
	PlataEntro bool
}

// ComprobanteConc es un comprobante (Factura o NC) tal como está guardado.
type ComprobanteConc struct {
	ID, PagoID, VentaID, CobroRecibidoID, AsociadoID int64
	CUIT, Estado, Numero, FechaCbte, CAE, Creado     string // Numero ya viene como «0002-00000015»
	PuntoVenta, TipoCbte, DocTipo, Condicion         int
	DocNro, NumeroAsociado                           string // NumeroAsociado: el de la factura que anula una NC
	Monto                                            dinero.Centavos
	// Medio del pago del que nace ("" si es una C de efectivo o fiado, un cobro recibido o una NC).
	Medio string
}

// EsNC dice si es una Nota de Crédito C.
func (c ComprobanteConc) EsNC() bool { return c.TipoCbte == 13 }

// ConCAE dice si el comprobante tiene CAE (cuenta como facturado).
func (c ComprobanteConc) ConCAE() bool { return c.CAE != "" }

// CobroConc es un cobro recibido sin venta (RN-23).
type CobroConc struct {
	ID, PagoID                  int64
	CUIT, Cuenta, Estado, Fecha string
	Monto                       dinero.Centavos
	// Devuelto es lo que Mercado Pago informó devuelto del cobro.
	Devuelto dinero.Centavos
	// Medio en el que se cuenta un cobro sin venta: TRANSFERENCIA u OTRO.
	Medio string
	// NombrePagador es «Juan P.» (ADR 0100); "" si no se guardó.
	NombrePagador string
}

// DevolucionConc es una devolución del mes con lo que hay que saber de sus medios y sus NC.
type DevolucionConc struct {
	ID, VentaID            int64
	Fecha, CUIT            string // CUIT: el menor de los tramos devueltos con factura (vacío si ninguno la tenía)
	Monto, DigitalDevuelto dinero.Centavos
	Facturada              bool // algún pago digital devuelto tenía comprobante con CAE
	NotasDeCredito         int
	// NCs: las Notas de Crédito de la devolución (con su estado y su alta); de ellas sale EstadoNC.
	NCs []ComprobanteConc
	// EstadoNC lo completa Conciliar: "" sin NC, o "con_cae", "en_tramite" o "trabada" (gana la peor).
	EstadoNC    string
	VentaNumero int64 // numero_ticket de la venta; lo completa Conciliar
	// Tramos: lo devuelto por cada medio digital, juzgado contra las facturas de los pagos de ese medio (H15 de PC-5).
	Tramos []TramoDevolucion
}

// TramoDevolucion es lo que una devolución devolvió de un medio digital. El pago negativo no apunta a su pago de
// origen: el origen son los pagos aprobados del mismo medio en la venta (ADR 0044 #8).
type TramoDevolucion struct {
	Medio    string
	Devuelto dinero.Centavos
	CUIT     string // el menor CUIT de las facturas con CAE de los pagos del medio
	// Facturado: lo devuelto supera lo cobrado del medio en pagos sin factura con CAE, así que salió de un pago
	// facturado. Hasta ese monto la devolución sin NC puede ser legítima (`sin_nota_credito`, ADR 0044 #8).
	Facturado bool
	ConNC     bool // la devolución tiene una NC contra la factura de algún pago del medio
}

// SinNC dice si el tramo devolvió un pago facturado sin su Nota de Crédito (ADR 0056 #5).
func (t TramoDevolucion) SinNC() bool { return t.Devuelto > 0 && t.Facturado && !t.ConNC }

// CUITs son los CUIT de los tramos con factura, sin repetir.
func (d DevolucionConc) CUITs() []string {
	var out []string
	for _, t := range d.Tramos {
		if t.CUIT != "" && !slices.Contains(out, t.CUIT) {
			out = append(out, t.CUIT)
		}
	}
	return out
}

// ConsultaCuenta es la última consulta de una cuenta con cobros recibidos (RF-80).
type ConsultaCuenta struct {
	CuentaID             int64
	CUIT, Nombre, Ultima string // Ultima vacía = todavía no consultó
	EstadoConsulta       string
}

// EntradaConciliacion son los datos del mes que lee el repositorio, sin interpretar.
type EntradaConciliacion struct {
	Mes   Mes
	Ahora time.Time
	// Pagos: pagos digitales aprobados del mes (positivos) y devoluciones digitales del mes (negativos).
	Pagos []PagoConc
	// ComprobantesDePagos: los comprobantes tipo 11 de esos pagos, de cualquier mes.
	ComprobantesDePagos []ComprobanteConc
	// CobrosAnulados: los cobros de cuenta digitales anulados en el mes, sean de cualquier mes.
	CobrosAnulados       []CobroAnuladoConc
	Cobros               []CobroConc
	ComprobantesDeCobros []ComprobanteConc
	// ConCAE: todos los comprobantes con CAE cuya fecha_cbte cae en el mes (facturas y NC), de cualquier origen.
	ConCAE       []ComprobanteConc
	Devoluciones []DevolucionConc
	Consultas    []ConsultaCuenta
	// NCSinCAE: las NC nacidas en el mes que siguen PendienteCAE o RechazadaARCA (H16 de PC-5).
	NCSinCAE []NCConc
	// NumerosVenta: numero_ticket por id de venta, de las ventas que nombran las inconsistencias y las devoluciones.
	NumerosVenta map[int64]int64
	// FacturadoMedios: lo facturado (menos las NC) del mes por CUIT y medio, sin las «C» de efectivo o fiado.
	FacturadoMedios []TotalMedio
}

// Medios de cobro de la conciliación (RF-89). OTRO: ingresos de Mercado Pago sin venta que no son transferencias.
const (
	MedioTransferencia = "TRANSFERENCIA"
	MedioQR            = "QR"
	MedioTarjetaPoint  = "TARJETA_POINT"
	MedioTarjetaManual = "TARJETA_MANUAL"
	MedioOtro          = "OTRO"
)

// TotalMedio son los números de un medio de cobro en el mes, de un CUIT o (sin CUIT) de varios.
type TotalMedio struct {
	CUIT, Medio        string
	Cobros             int
	Cobrado, Facturado dinero.Centavos
}

// SumarMedios junta los totales por medio en el orden de la pantalla. Los cuatro medios van siempre; OTRO, solo
// si tiene algo.
func SumarMedios(ts []TotalMedio) []TotalMedio {
	orden := []string{MedioTransferencia, MedioQR, MedioTarjetaPoint, MedioTarjetaManual, MedioOtro}
	out := make([]TotalMedio, len(orden))
	for i, m := range orden {
		out[i].Medio = m
	}
	for _, t := range ts {
		if i := slices.Index(orden, t.Medio); i >= 0 {
			out[i].Cobros += t.Cobros
			out[i].Cobrado += t.Cobrado
			out[i].Facturado += t.Facturado
		}
	}
	if o := out[len(out)-1]; o == (TotalMedio{Medio: MedioOtro}) {
		out = out[:len(out)-1]
	}
	return out
}

func medioDePago(p PagoConc) string {
	switch {
	case p.Medio != "TARJETA":
		return p.Medio
	case p.Point:
		return MedioTarjetaPoint
	}
	return MedioTarjetaManual
}

// NCConc es una Nota de Crédito con la devolución que la originó (0 si anula un cobro recibido, ADR 0048).
type NCConc struct {
	ComprobanteConc
	DevolucionID int64
}

// Referencia dice de qué nace una inconsistencia.
type Referencia struct {
	PagoID, VentaID, CobroRecibidoID, ComprobanteID, DevolucionID int64
	VentaNumero                                                   int64 // numero_ticket de VentaID (0 sin venta)
}

// Inconsistencia es un caso para revisar, con la acción sugerida y la pantalla que ya existe para resolverlo.
type Inconsistencia struct {
	Tipo, CUIT, Detalle string
	Acciones            []string
	Pantalla            string
	Ref                 Referencia
	Fecha               string // día «AAAA-MM-DD» del pago, cobro o devolución
	Monto               dinero.Centavos
	MontoComprobante    *dinero.Centavos
	Comprobantes        []int64 // doble_comprobante: las facturas vigentes del pago
	NotaCredito         bool    // la inconsistencia es de una Nota de Crédito trabada, no de una factura (H16)
	// Para «Qué es» y la hora de la pantalla (T-NUE-49): instante UTC del pago, cobro, devolución o NC; cuenta y medio
	// cuando hay un pago o un cobro.
	FechaHora, Cuenta, Medio string
	NombrePagador            string // solo en cobro_sin_factura y cuando el cobro lo tiene guardado (ADR 0100)
}

// FacturadoOtroMes es un pago del mes cuyo comprobante tiene fecha de otro mes: no es una inconsistencia.
type FacturadoOtroMes struct {
	CUIT        string
	PagoID      int64
	Monto       dinero.Centavos
	Comprobante int64
	FechaCbte   string
}

// TotalesCuit son los números de un CUIT en el mes (RF-89 e).
type TotalesCuit struct {
	CUIT string
	// Facturas y NC con CAE del mes por fecha_cbte; Facturado = Facturas − NC. PorC: parte de Facturas por «C» (efectivo o fiado).
	Facturas, NotasCredito, Facturado, FacturadoPorC dinero.Centavos
	// CobradoDigital: pagos digitales − devoluciones digitales − cobros de cuenta anulados + cobros recibidos que no son «No es venta» (sin lo devuelto).
	CobradoDigital       dinero.Centavos
	CantFacturas, CantNC int
}

// Resultado es la conciliación completa; con los mismos datos da siempre lo mismo.
type Resultado struct {
	Mes             Mes
	Totales         []TotalesCuit
	Inconsistencias []Inconsistencia
	OtroMes         []FacturadoOtroMes
	NotasCredito    []ComprobanteConc
	Devoluciones    []DevolucionConc
	Consultas       []ConsultaCuenta
	// Medios: totales por CUIT y medio; SumarMedios los junta.
	Medios []TotalMedio
	// CobrosAnulados: «Cobro anulado: la plata entró», para revisar que se haya cargado de nuevo.
	CobrosAnulados []CobroAnuladoConc
}

func dia(utc string) string {
	t, err := time.Parse("2006-01-02T15:04:05.000Z", utc)
	if err != nil {
		return ""
	}
	return t.In(reloj.ZonaAR()).Format("2006-01-02")
}

func vigente(c ComprobanteConc) bool { return c.TipoCbte == 11 && c.Estado != "Descartado" }

func conCAEEstado(estado string) bool {
	return estado == "FacturadaCAE" || estado == "ConNCParcial" || estado == "AnuladaConNC"
}

// pendienteVencido: PendienteCAE de más de 24 h desde que nació (RN-19).
func pendienteVencido(c ComprobanteConc, ahora time.Time) bool {
	t, err := time.Parse("2006-01-02T15:04:05.000Z", c.Creado)
	return err == nil && c.Estado == "PendienteCAE" && ahora.Sub(t) > HorasPendienteVencido*time.Hour
}

// estadoNCDevolucion resume las NC de una devolución (RF-89, HU-12): "" sin NC; si hay varias gana la peor,
// trabada (RechazadaARCA, o PendienteCAE de más de 24 h) > en_tramite (PendienteCAE) > con_cae (con CAE).
func estadoNCDevolucion(ncs []ComprobanteConc, ahora time.Time) string {
	rango := map[string]int{"": 0, "con_cae": 1, "en_tramite": 2, "trabada": 3}
	peor := ""
	for _, n := range ncs {
		e := ""
		switch {
		case n.Estado == string(RechazadaARCA) || pendienteVencido(n, ahora):
			e = "trabada"
		case n.Estado == string(PendienteCAE):
			e = "en_tramite"
		case n.ConCAE():
			e = "con_cae"
		}
		if rango[e] > rango[peor] {
			peor = e
		}
	}
	return peor
}

// juzgar devuelve la inconsistencia de un origen (pago o cobro) según su comprobante, o nil. esperado es lo que tiene que
// facturar ese origen; otroMes se completa si el comprobante tiene CAE y es de otro mes.
func juzgar(inc Inconsistencia, esperado dinero.Centavos, cs []ComprobanteConc, mes Mes, ahora time.Time, sinFactura string) (*Inconsistencia, *ComprobanteConc) {
	var vig *ComprobanteConc
	var vigentes []int64
	descartado := false
	for i := range cs {
		switch {
		case vigente(cs[i]):
			vigentes = append(vigentes, cs[i].ID)
			if vig == nil {
				vig = &cs[i]
			}
		case cs[i].TipoCbte == 11:
			descartado = true
		}
	}
	inc.Monto = esperado
	switch {
	case vig == nil && descartado:
		inc.Tipo, inc.Acciones, inc.Pantalla = IncDescartado, []string{AccionFacturar}, PantallaComprobantes
		inc.Detalle = "El comprobante fue descartado por el Dueño y no hay otro."
		return &inc, nil
	case vig == nil:
		inc.Tipo = sinFactura
		inc.Acciones, inc.Pantalla = []string{AccionFacturar}, PantallaComprobantes
		inc.Detalle = "Cobrado sin comprobante con CAE."
		if sinFactura == IncCobroSinFactura {
			inc.Acciones, inc.Pantalla = []string{AccionFacturar, AccionMarcarNoVenta}, PantallaCobros
			inc.Detalle = "Cobro recibido sin venta, sin factura y sin la marca «No es venta»."
		}
		return &inc, nil
	}
	inc.Ref.ComprobanteID = vig.ID
	if len(vigentes) > 1 {
		inc.Tipo, inc.Acciones, inc.Pantalla = IncDobleComprobante, []string{AccionRevisar}, PantallaComprobantes
		inc.Detalle = "El pago tiene más de un comprobante vigente."
		inc.Comprobantes = vigentes
		return &inc, nil
	}
	m := vig.Monto
	inc.MontoComprobante = &m
	switch {
	case inc.CUIT != "" && vig.CUIT != inc.CUIT:
		inc.Tipo, inc.Acciones, inc.Pantalla = IncCuitDistinto, []string{AccionRevisar}, PantallaComprobantes
		inc.Detalle = "El comprobante pertenece a otro CUIT que la cuenta del pago."
		return &inc, nil
	case vig.Estado == "RechazadaARCA":
		inc.Tipo, inc.Acciones, inc.Pantalla = IncRechazado, []string{AccionRevisar}, PantallaContingencia
		inc.Detalle = "ARCA rechazó el comprobante y sigue sin resolver."
		return &inc, nil
	case pendienteVencido(*vig, ahora):
		inc.Tipo, inc.Acciones, inc.Pantalla = IncPendienteVencido, []string{AccionRevisar}, PantallaContingencia
		inc.Detalle = "El comprobante sigue en trámite hace más de 24 horas."
		return &inc, nil
	case vig.Monto != esperado:
		inc.Tipo, inc.Acciones, inc.Pantalla = IncMontoDistinto, []string{AccionRevisar}, PantallaComprobantes
		inc.Detalle = "El monto del comprobante no es el del cobro."
		return &inc, nil
	}
	if vig.ConCAE() && conCAEEstado(vig.Estado) && MesDeDia(vig.FechaCbte) != mes {
		return nil, vig
	}
	return nil, nil
}

// sinAnuladasDeCobro quita las facturas de cobro recibido ya anuladas con NC: el Dueño las resolvió y no tapan ni
// duplican a la factura propia del pago.
func sinAnuladasDeCobro(cs []ComprobanteConc) []ComprobanteConc {
	return slices.DeleteFunc(slices.Clone(cs), func(c ComprobanteConc) bool {
		return c.CobroRecibidoID != 0 && c.Estado == string(AnuladaConNC)
	})
}

// sinReemplazadas deja, de las facturas del pago de una venta, las que no están anuladas enteras; si todas lo están, la
// última. anulada dice que quedó solo esa (ADR 0124).
func sinReemplazadas(cs []ComprobanteConc) (quedan []ComprobanteConc, anulada bool) {
	var ultima *ComprobanteConc
	otra := false
	for i := range cs {
		if cs[i].Estado == string(AnuladaConNC) {
			ultima = &cs[i]
			continue
		}
		quedan = append(quedan, cs[i])
		otra = otra || vigente(cs[i])
	}
	if ultima == nil || otra {
		return quedan, false
	}
	return []ComprobanteConc{*ultima}, true
}

// facturaDeCobro devuelve la factura vigente del cobro recibido vinculado (RN-23.3), o nil. Sale por el ingreso entero
// aunque solo una parte de la deuda fuera facturable.
func facturaDeCobro(cs []ComprobanteConc) *ComprobanteConc {
	for i := range cs {
		if vigente(cs[i]) && cs[i].CobroRecibidoID != 0 {
			return &cs[i]
		}
	}
	return nil
}

// Conciliar cruza los cobros digitales con los comprobantes del mes (RF-89). No decide nada por nadie: solo informa.
func Conciliar(e EntradaConciliacion) Resultado {
	r := Resultado{Mes: e.Mes, NotasCredito: []ComprobanteConc{}, Inconsistencias: []Inconsistencia{}, OtroMes: []FacturadoOtroMes{},
		Devoluciones: slices.Clone(e.Devoluciones), Consultas: e.Consultas, Medios: slices.Clone(e.FacturadoMedios),
		CobrosAnulados: []CobroAnuladoConc{}}
	tot := map[string]*TotalesCuit{}
	de := func(cuit string) *TotalesCuit {
		if tot[cuit] == nil {
			tot[cuit] = &TotalesCuit{CUIT: cuit}
		}
		return tot[cuit]
	}
	porPago := map[int64][]ComprobanteConc{}
	for _, c := range e.ComprobantesDePagos {
		porPago[c.PagoID] = append(porPago[c.PagoID], c)
	}
	porCobro := map[int64][]ComprobanteConc{}
	for _, c := range e.ComprobantesDeCobros {
		porCobro[c.CobroRecibidoID] = append(porCobro[c.CobroRecibidoID], c)
	}
	ahora := e.Ahora.UTC()
	for i := range r.Devoluciones {
		r.Devoluciones[i].EstadoNC = estadoNCDevolucion(r.Devoluciones[i].NCs, ahora)
		r.Devoluciones[i].VentaNumero = e.NumerosVenta[r.Devoluciones[i].VentaID]
	}

	for _, p := range e.Pagos {
		if !esDigital(p.Medio) {
			continue
		}
		cuit := p.CUIT
		cs := porPago[p.ID]
		if cuit == "" {
			for _, c := range cs {
				if vigente(c) {
					cuit = c.CUIT
				}
			}
		}
		if cuit != "" { // sin cuenta ni comprobante no hay CUIT al que sumar: queda como inconsistencia (H19 c)
			de(cuit).CobradoDigital += p.Monto // las devoluciones traen monto negativo
			m := TotalMedio{CUIT: cuit, Medio: medioDePago(p), Cobrado: p.Monto}
			if p.DevolucionID == 0 {
				m.Cobros = 1
			}
			r.Medios = append(r.Medios, m)
		}
		if p.DevolucionID != 0 || p.Anulado { // un cobro anulado no lleva factura: resta en el mes en que se anuló
			continue
		}
		esperado := p.Monto
		var deCobro *ComprobanteConc
		if p.MovimientoCCID != 0 {
			// Un cobro de cuenta corriente solo factura lo imputado a cargos no facturados (RN-01).
			esperado = p.FacturableCC
			quedan := sinAnuladasDeCobro(cs)
			anulada := len(quedan) < len(cs)
			cs = quedan
			deCobro = facturaDeCobro(cs)
			if deCobro == nil && (esperado == 0 || (anulada && !slices.ContainsFunc(cs, vigente))) {
				continue // sin nada para facturar, o el Dueño ya anuló con una NC la factura del cobro recibido
			}
		}
		inc := Inconsistencia{CUIT: cuit, Fecha: dia(p.Fecha), Ref: Referencia{PagoID: p.ID, VentaID: p.VentaID},
			FechaHora: p.Fecha, Cuenta: p.Cuenta, Medio: p.Medio}
		if p.VentaID != 0 {
			quedan, anulada := sinReemplazadas(cs)
			if cs = quedan; anulada && !p.VentaConDevolucion {
				inc.Tipo, inc.Monto, inc.Ref.ComprobanteID = IncAnuladaSinRehacer, esperado, cs[0].ID
				inc.Acciones, inc.Pantalla = []string{AccionFacturar}, PantallaComprobantes
				inc.Detalle = "La factura se anuló con Nota de Crédito y no se volvió a hacer."
				r.Inconsistencias = append(r.Inconsistencias, inc)
				continue
			}
		}
		malo, otro := juzgar(inc, esperado, cs, e.Mes, ahora, IncSinComprobante)
		if malo != nil && malo.Tipo == IncMontoDistinto && deCobro != nil {
			malo.Detalle = "Se facturó el ingreso entero, pero solo una parte de la deuda (o nada) era para facturar."
			if deCobro.Estado == string(ConNCParcial) {
				malo = nil // el Dueño ya la corrigió con una NC
			}
		}
		if malo != nil {
			r.Inconsistencias = append(r.Inconsistencias, *malo)
		}
		if otro != nil {
			r.OtroMes = append(r.OtroMes, FacturadoOtroMes{CUIT: cuit, PagoID: p.ID, Monto: esperado, Comprobante: otro.ID, FechaCbte: otro.FechaCbte})
		}
	}

	for _, a := range e.CobrosAnulados {
		if a.CUIT != "" {
			de(a.CUIT).CobradoDigital -= a.Monto
			r.Medios = append(r.Medios, TotalMedio{CUIT: a.CUIT, Medio: medioDePago(PagoConc{Medio: a.Medio, Point: a.Point}), Cobrado: -a.Monto})
		}
		if a.PlataEntro {
			r.CobrosAnulados = append(r.CobrosAnulados, a)
		}
	}

	for _, c := range e.Cobros {
		// Un cobro vinculado a una venta (pago_id) se cuenta una sola vez, por el pago (RF-89, RN-23).
		if c.PagoID != 0 || c.Estado == "NoEsVenta" {
			continue
		}
		// Lo devuelto no es plata cobrada ni para facturar (ADR 0114).
		quedo := max(c.Monto-c.Devuelto, 0)
		de(c.CUIT).CobradoDigital += quedo
		r.Medios = append(r.Medios, TotalMedio{CUIT: c.CUIT, Medio: c.Medio, Cobros: 1, Cobrado: quedo})
		cs := porCobro[c.ID]
		// Una factura anulada con NC es una resolución del Dueño: no se vuelve a reclamar.
		anulada := false
		for _, x := range cs {
			if vigente(x) && x.Estado == "AnuladaConNC" {
				anulada = true
			}
		}
		if anulada {
			continue
		}
		inc := Inconsistencia{CUIT: c.CUIT, Fecha: dia(c.Fecha), Ref: Referencia{CobroRecibidoID: c.ID},
			FechaHora: c.Fecha, Cuenta: c.Cuenta, Medio: c.Medio, NombrePagador: c.NombrePagador}
		// Con todo devuelto y sin factura no hay nada que reclamar.
		if quedo == 0 && !slices.ContainsFunc(cs, vigente) {
			continue
		}
		// Se factura lo que quedó; la factura entera, de antes de la devolución, sigue bien.
		esperado := quedo
		if slices.ContainsFunc(cs, func(x ComprobanteConc) bool { return vigente(x) && x.Monto == c.Monto }) {
			esperado = c.Monto
		}
		malo, otro := juzgar(inc, esperado, cs, e.Mes, ahora, IncCobroSinFactura)
		if malo != nil {
			r.Inconsistencias = append(r.Inconsistencias, *malo)
		}
		if otro != nil {
			r.OtroMes = append(r.OtroMes, FacturadoOtroMes{CUIT: c.CUIT, Monto: c.Monto, Comprobante: otro.ID, FechaCbte: otro.FechaCbte})
		}
	}

	// Una inconsistencia por medio devuelto sin su NC, con el CUIT de la factura de ese pago (RN-16), no por venta (H15).
	for _, d := range e.Devoluciones {
		for _, t := range d.Tramos {
			if t.SinNC() {
				r.Inconsistencias = append(r.Inconsistencias, Inconsistencia{Tipo: IncDevolucionSinNC, CUIT: t.CUIT, Fecha: dia(d.Fecha),
					Detalle: "Se devolvió un pago facturado y no hay Nota de Crédito.", Acciones: []string{AccionRevisar}, Pantalla: PantallaDevoluciones,
					Monto: t.Devuelto, Ref: Referencia{DevolucionID: d.ID, VentaID: d.VentaID}, FechaHora: d.Fecha, Medio: t.Medio})
			}
		}
	}

	// Una NC trabada es una inconsistencia de su CUIT con el mismo criterio que una factura (RN-19, ADR 0045): la
	// rechazada se reenvía y no se descarta; la pendiente espera 24 h (H16).
	for _, n := range e.NCSinCAE {
		inc := Inconsistencia{CUIT: n.CUIT, Fecha: dia(n.Creado), FechaHora: n.Creado, Acciones: []string{AccionRevisar}, Pantalla: PantallaContingencia, Monto: n.Monto, NotaCredito: true,
			Ref: Referencia{ComprobanteID: n.ID, VentaID: n.VentaID, CobroRecibidoID: n.CobroRecibidoID, DevolucionID: n.DevolucionID}}
		m := n.Monto
		inc.MontoComprobante = &m
		switch {
		case n.Estado == string(RechazadaARCA):
			inc.Tipo, inc.Detalle = IncRechazado, "ARCA rechazó la Nota de Crédito y sigue sin resolver."
		case pendienteVencido(n.ComprobanteConc, ahora):
			inc.Tipo, inc.Detalle = IncPendienteVencido, "La Nota de Crédito sigue en trámite hace más de 24 horas."
		default:
			continue
		}
		r.Inconsistencias = append(r.Inconsistencias, inc)
	}

	for i := range r.Inconsistencias {
		r.Inconsistencias[i].Ref.VentaNumero = e.NumerosVenta[r.Inconsistencias[i].Ref.VentaID]
	}

	for _, c := range e.ConCAE {
		t := de(c.CUIT)
		if c.EsNC() {
			t.NotasCredito += c.Monto
			t.CantNC++
			r.NotasCredito = append(r.NotasCredito, c)
			continue
		}
		t.Facturas += c.Monto
		t.CantFacturas++
		// «C» a pedido: efectivo o fiado de una venta, sin pago digital detrás, o un cobro de cuenta en efectivo (ADR 0096).
		if c.VentaID != 0 && c.PagoID == 0 || c.VentaID == 0 && c.PagoID != 0 && c.Medio == "EFECTIVO" {
			t.FacturadoPorC += c.Monto
		}
	}
	for _, c := range e.Consultas {
		de(c.CUIT)
	}
	for _, t := range tot {
		t.Facturado = t.Facturas - t.NotasCredito
		r.Totales = append(r.Totales, *t)
	}
	slices.SortFunc(r.Totales, func(a, b TotalesCuit) int { return cmp.Compare(a.CUIT, b.CUIT) })
	slices.SortFunc(r.Inconsistencias, func(a, b Inconsistencia) int {
		return cmp.Or(cmp.Compare(a.CUIT, b.CUIT), cmp.Compare(a.Fecha, b.Fecha), cmp.Compare(a.Tipo, b.Tipo),
			cmp.Compare(a.Ref.PagoID, b.Ref.PagoID), cmp.Compare(a.Ref.CobroRecibidoID, b.Ref.CobroRecibidoID), cmp.Compare(a.Ref.DevolucionID, b.Ref.DevolucionID),
			cmp.Compare(a.Ref.ComprobanteID, b.Ref.ComprobanteID))
	})
	slices.SortFunc(r.OtroMes, func(a, b FacturadoOtroMes) int {
		return cmp.Or(cmp.Compare(a.CUIT, b.CUIT), cmp.Compare(a.PagoID, b.PagoID), cmp.Compare(a.Comprobante, b.Comprobante))
	})
	slices.SortFunc(r.NotasCredito, func(a, b ComprobanteConc) int {
		return cmp.Or(cmp.Compare(a.CUIT, b.CUIT), cmp.Compare(a.FechaCbte, b.FechaCbte), cmp.Compare(a.ID, b.ID))
	})
	slices.SortFunc(r.Devoluciones, func(a, b DevolucionConc) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(r.Consultas, func(a, b ConsultaCuenta) int {
		return cmp.Or(cmp.Compare(a.CUIT, b.CUIT), cmp.Compare(a.CuentaID, b.CuentaID))
	})
	return r
}
