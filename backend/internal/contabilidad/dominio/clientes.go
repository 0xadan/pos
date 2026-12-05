package dominio

import (
	"strings"
	"time"
	_ "time/tzdata"
	"unicode"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

const (
	maxNombreCliente   = 100
	maxTelefonoCliente = 40
	maxNotaMovCC       = 500
)

var locBuenosAires = cargarLocBA()

func cargarLocBA() *time.Location {
	loc, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		return time.FixedZone("America/Argentina/Buenos_Aires", -3*60*60)
	}
	return loc
}

// EstadoDeuda indica la situación del saldo frente al límite de fiado (RF-71).
type EstadoDeuda string

const (
	EstadoSinDeuda       EstadoDeuda = "sin_deuda"
	EstadoDentroLimite   EstadoDeuda = "dentro_limite"
	EstadoLimiteSuperado EstadoDeuda = "limite_superado"
)

// DatosCliente son los campos editables para crear o actualizar un cliente.
type DatosCliente struct {
	Nombre               string
	Telefono             *string
	DocNro               *string
	LimiteCentavos       dinero.Centavos
	SaldoInicialCentavos dinero.Centavos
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
}

// Pago es un registro de PAGO (7.2).
type Pago struct {
	ID             int64
	VentaID        *int64
	MovimientoCCID *int64
	DevolucionID   *int64
	TurnoID        int64
	Medio          string
	MontoCentavos  dinero.Centavos
	VueltoCentavos dinero.Centavos
	Estado         string
	CreatedAt      time.Time
}

// Deudor representa a un cliente activo con deuda para la lista semanal (RF-71).
type Deudor struct {
	Cliente          Cliente
	UltimoMovimiento time.Time
	DiasDeuda        int
}

// EfectivoEsperadoTurno resume la fórmula RN-22 para un turno.
type EfectivoEsperadoTurno struct {
	TurnoID                      int64
	FondoFijoCentavos            dinero.Centavos
	PagosEfectivoVentasCentavos  dinero.Centavos
	CobrosCCEfectivoCentavos     dinero.Centavos
	DevolucionesEfectivoCentavos dinero.Centavos
	EsperadoEfectivoCentavos     dinero.Centavos
}

// PedidoCobroCC es el pedido para cobrar deuda en efectivo en cuenta corriente.
type PedidoCobroCC struct {
	MontoCentavos            dinero.Centavos
	EfectivoRecibidoCentavos *dinero.Centavos
	Nota                     *string
}

// ResultadoValidacionCobroCC son los importes verificados de un cobro CC.
type ResultadoValidacionCobroCC struct {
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
	if d.LimiteCentavos < 0 || d.LimiteCentavos > dinero.MaxImporteCentavos {
		return DatosCliente{}, DatosInvalidos("El límite tiene que estar entre $0 y $100.000.000.")
	}
	if d.SaldoInicialCentavos < 0 || d.SaldoInicialCentavos > dinero.MaxImporteCentavos {
		return DatosCliente{}, DatosInvalidos("El saldo inicial tiene que estar entre $0 y $100.000.000.")
	}
	return DatosCliente{
		Nombre:               nombre,
		Telefono:             tel,
		DocNro:               doc,
		LimiteCentavos:       d.LimiteCentavos,
		SaldoInicialCentavos: d.SaldoInicialCentavos,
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
	if p.MontoCentavos > saldoActual {
		return ResultadoValidacionCobroCC{}, ErrAbonoSuperaDeuda
	}
	return ResultadoValidacionCobroCC{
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
