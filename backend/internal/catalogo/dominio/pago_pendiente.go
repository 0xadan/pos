package dominio

import (
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

// Estados del pago pendiente (RF-43): PENDIENTE→PAGADO|ANULADO; los dos finales.
const (
	EstadoPagoPendiente = "PENDIENTE"
	EstadoPagoPagado    = "PAGADO"
	EstadoPagoAnulado   = "ANULADO"
)

var (
	ErrPagoCerrado = &Error{"pago_cerrado", "Ese pago ya está cerrado."}
	// Reabrir (T-NUE-08).
	ErrPagoNoPagado    = &Error{"pago_no_pagado", "Ese pago no está marcado como pagado."}
	ErrPagoYaReabierto = &Error{"pago_ya_reabierto", "Ese pago ya se volvió a pendiente."}
)

// PagoPendiente es un pago a un proveedor anotado para una fecha. Vence es un
// día local "AAAA-MM-DD".
type PagoPendiente struct {
	ID              int64
	ProveedorID     int64
	ProveedorNombre string
	Concepto        string
	Monto           dinero.Centavos
	Vence           string
	Estado          string
	// RepiteDia es el día del mes en que vence un pago mensual; 0 = no se repite.
	RepiteDia int
	// CompraID es la compra de la que nació; nil si se anotó a mano.
	CompraID *int64
	// ReabrePagoID es el pago marcado pagado por error que este reemplaza; ReabiertoComoID, el inverso.
	ReabrePagoID    *int64
	ReabiertoComoID *int64
}

const tope = 365

// RepiteMensual es el único valor de «se repite» (RF-43).
const RepiteMensual = "mensual"

// SiguienteMensual es el vencimiento del mes que sigue a vence, en el día pedido; si ese mes es más corto,
// el último. El día se guarda aparte para que un 31 no quede en 28 después de febrero.
func SiguienteMensual(vence string, dia int) (string, bool) {
	v, ok := parseDia(vence)
	if !ok || dia < 1 || dia > 31 {
		return "", false
	}
	mes := time.Date(v.Year(), v.Month()+1, 1, 0, 0, 0, 0, time.UTC)
	ultimo := mes.AddDate(0, 1, -1).Day()
	return mes.AddDate(0, 0, min(dia, ultimo)-1).Format("2006-01-02"), true
}

// DiaDelMes devuelve el día del mes de un "AAAA-MM-DD"; 0 si no es un día.
func DiaDelMes(s string) int {
	t, ok := parseDia(s)
	if !ok {
		return 0
	}
	return t.Day()
}

func parseDia(s string) (time.Time, bool) {
	t, err := time.Parse("2006-01-02", s)
	return t, err == nil && t.Format("2006-01-02") == s
}

// ValidarPagoPendiente valida el alta; hoy y vence son días locales.
func ValidarPagoPendiente(concepto string, monto dinero.Centavos, vence, hoy string) error {
	if n := utf8.RuneCountInString(strings.TrimSpace(concepto)); n < 1 || n > 120 {
		return DatosInvalidos("Escribí el concepto (hasta 120 letras).")
	}
	if monto <= 0 {
		return DatosInvalidos("El monto tiene que ser mayor que cero.")
	}
	if monto > dinero.MaxImporteCentavos {
		return DatosInvalidos("El monto es demasiado grande.")
	}
	v, ok := parseDia(vence)
	h, okh := parseDia(hoy)
	if !ok || !okh {
		return DatosInvalidos("La fecha de vencimiento no es válida.")
	}
	if d := int(v.Sub(h).Hours() / 24); d < -tope || d > tope {
		return DatosInvalidos("La fecha de vencimiento no es válida.")
	}
	return nil
}

// ErrorPagoRepetido pregunta antes de anotar dos veces el mismo pago, con el día para el que ya está (AAAA-MM-DD).
func ErrorPagoRepetido(vence string) *Error {
	dia := vence
	if len(vence) == len("2006-01-02") {
		dia = vence[8:] + "/" + vence[5:7]
	}
	return &Error{"pago_repetido", "Ya hay un pago igual anotado para el " + dia + ". ¿Anotarlo de nuevo?"}
}

// EsPagoRepetido dice si ya hay un PENDIENTE con igual proveedor, monto y vence.
func EsPagoRepetido(nuevo PagoPendiente, existentes []PagoPendiente) bool {
	for _, e := range existentes {
		if e.Estado == EstadoPagoPendiente && e.ProveedorID == nuevo.ProveedorID &&
			e.Monto == nuevo.Monto && e.Vence == nuevo.Vence {
			return true
		}
	}
	return false
}

// SituacionVencimiento es el estado de un pago pendiente respecto de hoy.
type SituacionVencimiento string

const (
	SituacionVencido     SituacionVencimiento = "VENCIDO"
	SituacionVenceHoy    SituacionVencimiento = "VENCE_HOY"
	SituacionVenceManana SituacionVencimiento = "VENCE_MANANA"
	SituacionAlDia       SituacionVencimiento = "AL_DIA"
)

// SituacionPago devuelve la situación y los días para vencer (negativo si venció).
func SituacionPago(vence, hoy string) (SituacionVencimiento, int) {
	v, _ := parseDia(vence)
	h, _ := parseDia(hoy)
	d := int(v.Sub(h).Hours() / 24)
	switch {
	case d < 0:
		return SituacionVencido, d
	case d == 0:
		return SituacionVenceHoy, d
	case d == 1:
		return SituacionVenceManana, d
	}
	return SituacionAlDia, d
}

// AvisoPago es un aviso de un pago vencido o por vencer.
type AvisoPago struct {
	Codigo          string
	Nivel           string
	Texto           string
	PagoID          int64
	ProveedorID     int64
	ProveedorNombre string
	Concepto        string
	Monto           dinero.Centavos
	Vence           string
	DiasParaVencer  int
}

// AvisosPagos arma los avisos de los pagos PENDIENTE vencidos, de hoy o de
// mañana: graves primero, después por vencimiento e id.
func AvisosPagos(hoy string, pagos []PagoPendiente) []AvisoPago {
	var out []AvisoPago
	for _, p := range pagos {
		if p.Estado != EstadoPagoPendiente {
			continue
		}
		sit, dias := SituacionPago(p.Vence, hoy)
		a := AvisoPago{PagoID: p.ID, ProveedorID: p.ProveedorID, ProveedorNombre: p.ProveedorNombre,
			Concepto: p.Concepto, Monto: p.Monto, Vence: p.Vence, DiasParaVencer: dias}
		var cabeza string
		switch sit {
		case SituacionVencido:
			a.Codigo, a.Nivel, cabeza = "PAGO_PROVEEDOR_VENCIDO", "grave", "Venció el pago a "
		case SituacionVenceHoy:
			a.Codigo, a.Nivel, cabeza = "PAGO_PROVEEDOR_POR_VENCER", "advertencia", "Vence hoy el pago a "
		case SituacionVenceManana:
			a.Codigo, a.Nivel, cabeza = "PAGO_PROVEEDOR_POR_VENCER", "advertencia", "Vence mañana el pago a "
		default:
			continue
		}
		a.Texto = cabeza + p.ProveedorNombre + ": " + dinero.FormatearPantalla(p.Monto) + " (" + p.Concepto + ")"
		out = append(out, a)
	}
	sort.SliceStable(out, func(i, j int) bool {
		gi, gj := out[i].Nivel == "grave", out[j].Nivel == "grave"
		if gi != gj {
			return gi
		}
		if out[i].Vence != out[j].Vence {
			return out[i].Vence < out[j].Vence
		}
		return out[i].PagoID < out[j].PagoID
	})
	return out
}

// DiaLocal devuelve el día "AAAA-MM-DD" en America/Argentina/Buenos_Aires
// (UTC-3, sin horario de verano).
func DiaLocal(t time.Time) string {
	loc, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		loc = time.FixedZone("ART", -3*3600)
	}
	return t.In(loc).Format("2006-01-02")
}
