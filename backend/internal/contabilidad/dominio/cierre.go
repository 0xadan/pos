package dominio

import (
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

// ComponentesEsperado son los sumandos de RN-22 para un turno. Retiros,
// pagos a proveedores y gastos van en positivo (restan); las devoluciones en
// efectivo vienen ya negativas, como en PAGO (suman).
type ComponentesEsperado struct {
	FondoFijoCentavos            dinero.Centavos
	PagosEfectivoVentasCentavos  dinero.Centavos // neto de vuelto
	CobrosCCEfectivoCentavos     dinero.Centavos
	CobrosCCAnuladosCentavos     dinero.Centavos // efectivo, en positivo: resta
	IngresosCentavos             dinero.Centavos
	RetirosCentavos              dinero.Centavos
	PagosProveedorCentavos       dinero.Centavos
	GastosCentavos               dinero.Centavos
	DevolucionesEfectivoCentavos dinero.Centavos
}

// CalcularEsperado aplica RN-22: fondo + efectivo de ventas + cobros CC en
// efectivo − los anulados + ingresos − retiros − pagos a proveedores − gastos +
// devoluciones. Puede dar negativo (supuesto 4: sin tope contra el esperado).
func CalcularEsperado(c ComponentesEsperado) dinero.Centavos {
	return c.FondoFijoCentavos +
		c.PagosEfectivoVentasCentavos +
		c.CobrosCCEfectivoCentavos -
		c.CobrosCCAnuladosCentavos +
		c.IngresosCentavos -
		c.RetirosCentavos -
		c.PagosProveedorCentavos -
		c.GastosCentavos +
		c.DevolucionesEfectivoCentavos
}

// Diferencia es contado − esperado (RF-20): positiva = Sobrante, negativa =
// Faltante, cero = Sin diferencia.
func Diferencia(contado, esperado dinero.Centavos) dinero.Centavos {
	return contado - esperado
}

// VentasMedio es el total cobrado de ventas con un medio (PAGO.medio). En
// EFECTIVO es neto de vuelto, como PAGO.monto_centavos.
type VentasMedio struct {
	Medio         string
	MontoCentavos dinero.Centavos
}

// VentasCuenta es el neto cobrado (ventas menos devoluciones) en una cuenta de cobro.
type VentasCuenta struct {
	CuentaCobroID int64
	CuentaNombre  string
	MontoCentavos dinero.Centavos
}

// VentasMedioCuenta es un renglón de «Ventas por medio y por cuenta»: solo ventas cobradas (sin cobros
// de cuenta ni devoluciones), así que sus montos suman el total vendido.
type VentasMedioCuenta struct {
	Medio          string
	CuentaCobroID  *int64 // nil: efectivo, fiado y lo que no tiene cuenta
	CuentaNombre   string
	CantidadVentas int
	MontoCentavos  dinero.Centavos
	Lotes          []string // solo tarjeta a mano
}

// CobrosMedioCuenta son las deudas cobradas en el turno con un medio que no es efectivo, por cuenta. No descuenta lo
// anulado, que va en CobrosAnulados.
type CobrosMedioCuenta struct {
	Medio         string
	CuentaCobroID *int64 // nil: sin cuenta
	CuentaNombre  string
	MontoCentavos dinero.Centavos
}

// ResumenTurno es lo que muestran e imprimen el Cierre X, F2 y el Cierre Z.
// Todo se suma por PAGO.turno_id y MOVIMIENTO_CAJA.turno_id hasta Hasta
// (inclusive): un ticket pausado cuenta en el turno donde se cobró.
type ResumenTurno struct {
	TurnoID         int64
	Apertura        time.Time
	Hasta           time.Time
	Operador        string // quien abrió el turno
	CantidadVentas  int    // ventas distintas con PAGO de este turno
	VentasPorMedio  []VentasMedio
	VentasDetalle   []VentasMedioCuenta
	VentasPorCuenta []VentasCuenta
	LotesTarjeta    []LoteTarjetaEsperado
	Componentes     ComponentesEsperado
	Movimientos     []DetalleMovimiento
	CobrosAnulados  []CobrosAnulados // de cualquier medio, anulados en este turno
	// CobrosDigitales son las deudas cobradas sin efectivo; las de efectivo están en Componentes.
	CobrosDigitales []CobrosMedioCuenta
	SinSistema      VentasSinSistema
}

// VentasSinSistema son las ventas hechas en un celular sin conexión y pasadas en este turno (RN-28.1). Ya están sumadas en el
// resto del resumen: es un renglón aparte, no plata de más.
type VentasSinSistema struct {
	Cantidad      int
	MontoCentavos dinero.Centavos
	PorMedio      []VentasMedio
	// EfectivoYaContado es el efectivo de las que se cobraron antes de un Cierre Z anterior a pasarlas (RN-28.9): esa plata se
	// contó en ese cierre. El esperado no cambia (RN-22).
	EfectivoYaContado dinero.Centavos
}

// EsperadoCentavos es el efectivo esperado del resumen (RN-22).
func (r ResumenTurno) EsperadoCentavos() dinero.Centavos { return CalcularEsperado(r.Componentes) }

// CierreTurno es un turno CERRADO con los importes congelados en CAJA_TURNO.
type CierreTurno struct {
	TurnoID            int64
	Apertura, Cierre   time.Time
	Operador           string
	FondoFijoCentavos  dinero.Centavos
	EsperadoCentavos   dinero.Centavos
	ContadoCentavos    dinero.Centavos
	DiferenciaCentavos dinero.Centavos
	Conteo             []RenglonConteo // nil si no se cargó billete por billete
	CerradoPor         string          // quien hizo el Z (Operador es quien abrió)
	AbrioID, CerroID   int64           // sus usuarios: el Cajero ve solo los cierres que abrió o cerró
	VendidoCentavos    dinero.Centavos // ventas cobradas en el turno
	CantidadVentas     int
	Nota               string // nota del cierre; "" sin nota
}

// PreviaCierre es F2 y el paso 1 del Z: no se guarda.
type PreviaCierre struct {
	Resumen            ResumenTurno
	EsperadoCentavos   dinero.Centavos
	ContadoCentavos    dinero.Centavos
	DiferenciaCentavos dinero.Centavos
	TicketsEnEspera    int              // los que se van a cancelar al cerrar
	EsperasCuenta      []EsperaDeCuenta // cobros de cuenta esperando una transferencia, sin confirmar
	Avisos             []Aviso
}

// ResultadoCierreZ es el turno recién cerrado.
type ResultadoCierreZ struct {
	Resumen            ResumenTurno
	EsperadoCentavos   dinero.Centavos
	ContadoCentavos    dinero.Centavos
	DiferenciaCentavos dinero.Centavos
	Cierre             time.Time
	TicketsEnEspera    int // los que quedaron en espera (con plata sin cerrar)
	TicketsCancelados  int
	// Facturas de cobros recibidos pedidas por este cierre y cobros que dejó a revisar (RN-23, ADR 0114).
	FacturasCobros      int
	MontoFacturasCobros dinero.Centavos
	CobrosARevisar      int
	Nota                string
	ConciliacionesLote  []ConciliacionLote
	LotesPendientes     int
	LotesConDiferencia  int
	Avisos              []Aviso
	Backup              BackupResumen // el de este Z (los Avisos hablan del anterior)
	FraseIgnorada       bool          // escribieron una frase y ya había una cargada: rige la cargada
}

// ImpresionCierre es lo que hace falta para imprimir un X o un Z.
type ImpresionCierre struct {
	Resumen            ResumenTurno
	Cierre             *CierreTurno // nil si el turno sigue abierto
	TicketsEnEspera    int          // en un turno cerrado, los que quedaron en espera
	TicketsCancelados  int
	ConciliacionesLote []ConciliacionLote
}

// LoteTarjetaEsperado representa los pagos con tarjeta agrupados por (cuenta, lote)
// en el turno actual (RF-20, RN-22).
type LoteTarjetaEsperado struct {
	CuentaCobroID    int64
	CuentaNombre     string
	Lote             string
	CantidadPagos    int
	EsperadoCentavos dinero.Centavos
}

// DeclaracionLote es el monto informado por el cajero para un lote de tarjeta al cerrar Z.
type DeclaracionLote struct {
	CuentaCobroID     int64
	Lote              string
	DeclaradoCentavos *dinero.Centavos
	Conciliado        bool
}

// ConciliacionLote es el resultado de comparar lo esperado vs. lo declarado para un lote.
type ConciliacionLote struct {
	CuentaCobroID      int64
	CuentaNombre       string
	Lote               string
	CantidadPagos      int
	EsperadoCentavos   dinero.Centavos
	DeclaradoCentavos  *dinero.Centavos
	DiferenciaCentavos *dinero.Centavos // declarado - esperado (nil si declarado == nil)
	Conciliado         bool
}

// ResumenConciliacionLotes agrupa la conciliación de lotes de tarjeta del cierre Z.
type ResumenConciliacionLotes struct {
	Lotes              []ConciliacionLote
	LotesPendientes    int
	LotesConDiferencia int
}

type claveLote struct {
	cuentaID int64
	lote     string
}

// ConciliarLotes valida las declaraciones de lotes de tarjeta contra los lotes
// esperados del turno y calcula diferencias (declarado - esperado) y conteos de
// lotes pendientes o con diferencia (RF-20, RN-22).
func ConciliarLotes(esperados []LoteTarjetaEsperado, declaraciones []DeclaracionLote) (ResumenConciliacionLotes, error) {
	espIdx := make(map[claveLote]int, len(esperados))
	for i, e := range esperados {
		espIdx[claveLote{cuentaID: e.CuentaCobroID, lote: strings.TrimSpace(e.Lote)}] = i
	}

	declPorClave := make(map[claveLote]DeclaracionLote, len(declaraciones))
	for _, d := range declaraciones {
		clave := claveLote{cuentaID: d.CuentaCobroID, lote: strings.TrimSpace(d.Lote)}
		if _, ok := espIdx[clave]; !ok {
			return ResumenConciliacionLotes{}, DatosInvalidos("Ese lote de tarjeta no corresponde a los cobros del turno.")
		}
		if _, dup := declPorClave[clave]; dup {
			return ResumenConciliacionLotes{}, DatosInvalidos("No podés informar el mismo lote de tarjeta más de una vez.")
		}
		if d.DeclaradoCentavos == nil {
			if d.Conciliado {
				return ResumenConciliacionLotes{}, DatosInvalidos("Ingresá el importe declarado antes de conciliar el lote.")
			}
		} else if *d.DeclaradoCentavos < 0 || *d.DeclaradoCentavos > dinero.MaxImporteCentavos {
			return ResumenConciliacionLotes{}, DatosInvalidos("El monto declarado del lote tiene que estar entre $0 y $100.000.000.")
		}
		declPorClave[clave] = d
	}

	res := ResumenConciliacionLotes{
		Lotes: make([]ConciliacionLote, 0, len(esperados)),
	}
	for _, e := range esperados {
		clave := claveLote{cuentaID: e.CuentaCobroID, lote: strings.TrimSpace(e.Lote)}
		item := ConciliacionLote{
			CuentaCobroID:    e.CuentaCobroID,
			CuentaNombre:     e.CuentaNombre,
			Lote:             e.Lote,
			CantidadPagos:    e.CantidadPagos,
			EsperadoCentavos: e.EsperadoCentavos,
		}
		if d, ok := declPorClave[clave]; ok && d.DeclaradoCentavos != nil {
			decl := *d.DeclaradoCentavos
			diff := decl - e.EsperadoCentavos
			item.DeclaradoCentavos = &decl
			item.DiferenciaCentavos = &diff
			item.Conciliado = d.Conciliado
			if diff != 0 {
				res.LotesConDiferencia++
			}
		}
		if !item.Conciliado {
			res.LotesPendientes++
		}
		res.Lotes = append(res.Lotes, item)
	}
	return res, nil
}

// NotaCierreMax es el largo máximo de la nota del cierre, en caracteres.
const NotaCierreMax = 200

// NotaCierre limpia la nota opcional del Cierre Z.
func NotaCierre(nota string) (string, error) {
	nota = strings.TrimSpace(nota)
	if utf8.RuneCountInString(nota) > NotaCierreMax {
		return "", DatosInvalidos("La nota del cierre es muy larga.")
	}
	return nota, nil
}

// FacturasCobros es lo que pidió el cierre sobre los cobros recibidos (ids), y cuánto suman los pedidos.
type FacturasCobros struct {
	Pedidas, Retenidas []int64
	MontoCentavos      dinero.Centavos
}
