package dominio

import "pos/backend/internal/shared/dinero"

// Códigos de API de la Nota de Crédito por devolución (RF-38).
const (
	CodigoElegirComprobante        = "elegir_comprobante"
	CodigoComprobanteNoCorresponde = "comprobante_no_corresponde"
	CodigoNCSuperaSaldo            = "nc_supera_saldo"
	CodigoNotaCreditoObligatoria   = "nota_credito_obligatoria"
	CodigoCorrespondeNotaCredito   = "corresponde_nota_credito"
)

// Bloqueos de una devolución por el estado fiscal de la venta o del cobro.
var (
	ErrComprobantePendiente = &Error{Codigo: "comprobante_pendiente", Mensaje: "Esta venta tiene una factura esperando el CAE de ARCA. Probá de nuevo cuando esté autorizada."}
	ErrComprobanteRechazado = &Error{Codigo: "comprobante_rechazado", Mensaje: "Esta venta tiene un comprobante rechazado por ARCA. Hay que resolverlo antes de devolver."}
	ErrNCPendiente          = &Error{Codigo: "nc_pendiente", Mensaje: "La nota de crédito anterior de esta venta todavía espera el CAE. Probá de nuevo en un rato."}
)

// BloqueoNC es el único lugar donde se decide si el estado fiscal impide devolver: una factura o NC rechazada
// (primero), una factura pendiente de CAE y una NC pendiente. nil = no bloquea.
func BloqueoNC(facturas []EstadoComprobante, ncRechazadas, ncPendientes int) *Error {
	var pendiente, rechazada bool
	for _, e := range facturas {
		switch e {
		case PendienteCAE:
			pendiente = true
		case RechazadaARCA:
			rechazada = true
		}
	}
	switch {
	case rechazada || ncRechazadas > 0:
		return ErrComprobanteRechazado
	case pendiente:
		return ErrComprobantePendiente
	case ncPendientes > 0:
		return ErrNCPendiente
	}
	return nil
}

// EstadoTrasNC dice en qué estado queda la factura según lo que suman sus NC con CAE (7.4).
func EstadoTrasNC(monto, sumaNCconCAE dinero.Centavos) EstadoComprobante {
	switch {
	case sumaNCconCAE >= monto:
		return AnuladaConNC
	case sumaNCconCAE > 0:
		return ConNCParcial
	}
	return FacturadaCAE
}

// FacturaNC es una factura de la venta que puede recibir una NC. Medio "" = la C de la venta (efectivo y fiado).
type FacturaNC struct {
	ComprobanteID, PagoID int64
	Medio, CUIT           string
	Estado                EstadoComprobante
	MontoCentavos         dinero.Centavos
	SaldoReservable       dinero.Centavos // monto − NC en PendienteCAE o FacturadaCAE
	// Absorbido es lo de esta factura que ya se descontó sin devolución (ADR 0093): una devolución posterior no vuelve a
	// pedir Nota de Crédito por esa parte.
	Absorbido dinero.Centavos
}

// TramoNC es lo devuelto por un medio.
type TramoNC struct {
	Medio          string
	MontoCentavos  dinero.Centavos
	ComprobanteID  int64
	SinNotaCredito bool
}

// EntradaNC es todo lo que necesita el reparto, ya leído de la base.
type EntradaNC struct {
	Total          bool
	Facturas       []FacturaNC
	PagosAprobados map[string]int             // pagos digitales aprobados por medio, sin devolver
	Disponible     map[string]dinero.Centavos // lo que queda para devolver por medio
	Tramos         []TramoNC
}

// NCPlan es una NC a emitir contra una factura.
type NCPlan struct {
	ComprobanteID int64
	MontoCentavos dinero.Centavos
}

func (f FacturaNC) candidata() bool {
	return (f.Estado == FacturadaCAE || f.Estado == ConNCParcial) && f.SaldoReservable > 0
}

// nombreMedio es el medio como lo lee la persona en un mensaje.
func nombreMedio(medio string) string {
	switch medio {
	case "TRANSFERENCIA":
		return "transferencia"
	case "QR":
		return "QR"
	case "TARJETA":
		return "tarjeta"
	case "EFECTIVO":
		return "efectivo"
	case "FIADO":
		return "fiado"
	}
	return medio
}

func esEfectivoOFiado(medio string) bool { return medio == "EFECTIVO" || medio == "FIADO" }

// RepartirNC decide qué NC emitir por una devolución (puro). Los errores son *Error.
func RepartirNC(e EntradaNC) ([]NCPlan, error) {
	if e.Total {
		var out []NCPlan
		for _, f := range e.Facturas {
			if f.candidata() {
				out = append(out, NCPlan{f.ComprobanteID, f.SaldoReservable})
			}
		}
		return out, nil
	}
	acumulado := map[int64]dinero.Centavos{}
	sinPorMedio := map[string]dinero.Centavos{}
	for _, t := range e.Tramos {
		if t.MontoCentavos <= 0 {
			continue
		}
		if esEfectivoOFiado(t.Medio) {
			for _, f := range e.Facturas {
				if f.Medio == "" && f.candidata() {
					acumulado[f.ComprobanteID] += t.MontoCentavos
					break
				}
			}
			continue
		}
		if t.SinNotaCredito && t.ComprobanteID != 0 {
			return nil, &Error{CodigoDatosInvalidos, "Elegí una factura o marcá \"Sin nota de crédito\", no las dos."}
		}
		var cand []FacturaNC
		var saldoCand dinero.Centavos
		for _, f := range e.Facturas {
			if f.Medio == t.Medio && f.PagoID != 0 && f.candidata() {
				cand = append(cand, f)
				saldoCand += f.SaldoReservable
			}
		}
		pagos := e.PagosAprobados[t.Medio]
		if t.SinNotaCredito {
			if pagos <= len(cand) {
				return nil, &Error{CodigoNotaCreditoObligatoria, "Todos los pagos con " + nombreMedio(t.Medio) + " tienen factura. Elegí cuál anula la devolución."}
			}
			sinPorMedio[t.Medio] += t.MontoCentavos
			if libre := e.Disponible[t.Medio] - saldoCand; sinPorMedio[t.Medio] > libre {
				return nil, &Error{CodigoCorrespondeNotaCredito, "De " + nombreMedio(t.Medio) + " sin factura quedan " + dinero.FormatearPantalla(max(libre, 0)) + " para devolver. Por el resto elegí la factura."}
			}
			continue
		}
		if t.ComprobanteID != 0 {
			ok := false
			for _, f := range cand {
				ok = ok || f.ComprobanteID == t.ComprobanteID
			}
			if !ok {
				return nil, &Error{CodigoComprobanteNoCorresponde, "Esa factura no corresponde a la devolución de " + nombreMedio(t.Medio) + "."}
			}
			acumulado[t.ComprobanteID] += t.MontoCentavos
			continue
		}
		switch {
		case len(cand) == 0:
		case pagos <= 1 && len(cand) == 1:
			acumulado[cand[0].ComprobanteID] += t.MontoCentavos
		default:
			return nil, &Error{CodigoElegirComprobante, "Esta venta tiene más de un pago con " + nombreMedio(t.Medio) + ". Elegí la factura del pago que devolvés, o marcá \"Sin nota de crédito\" si ese pago no se facturó."}
		}
	}
	var out []NCPlan
	for _, f := range e.Facturas {
		m, ok := acumulado[f.ComprobanteID]
		if !ok {
			continue
		}
		if m > f.SaldoReservable && m <= f.SaldoReservable+f.Absorbido {
			m = f.SaldoReservable // lo demás ya salió con una Nota de Crédito sin devolución (ADR 0093)
		}
		if m > f.SaldoReservable {
			return nil, &Error{CodigoNCSuperaSaldo, "Esa factura admite hasta " + dinero.FormatearPantalla(f.SaldoReservable) + " de nota de crédito. Elegí otra o devolvé menos."}
		}
		out = append(out, NCPlan{f.ComprobanteID, m})
	}
	return out, nil
}
