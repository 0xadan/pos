package dominio

import (
	"cmp"
	"slices"
)

// EstadoFacturaVenta resume la facturación de una venta para la lista de
// ventas (T-DIS-04). No es un estado nuevo: se deriva de los estados de sus
// comprobantes (7.4) y de los eventos de facturación abiertos.
type EstadoFacturaVenta string

const (
	FacturaSin          EstadoFacturaVenta = "SIN"          // sin factura (o todas descartadas)
	FacturaFacturada    EstadoFacturaVenta = "FACTURADA"    // todas con CAE (incluye las que tienen NC)
	FacturaEnTramite    EstadoFacturaVenta = "EN_TRAMITE"   // alguna PendienteCAE o pedido sin procesar
	FacturaReintentando EstadoFacturaVenta = "REINTENTANDO" // el outbox ya reintentó y sigue
	FacturaConError     EstadoFacturaVenta = "CON_ERROR"    // falló y no se reintenta solo (Facturación pendiente)
	FacturaRechazada    EstadoFacturaVenta = "RECHAZADA"    // alguna RechazadaARCA
)

// ConteoFiscalVenta cuenta las facturas (tipo 11, no descartadas) de una
// venta por estado y el pedido de facturación abierto (VentaFacturacionPedida).
type ConteoFiscalVenta struct {
	ConCAE       int // FacturadaCAE, ConNCParcial o AnuladaConNC
	Pendientes   int // PendienteCAE
	Reintentando int // PendienteCAE cuya emisión ya tuvo intentos
	ConError     int // PendienteCAE cuya emisión quedó en ERROR
	Rechazadas   int // RechazadaARCA

	PedidoAbierto      bool
	PedidoReintentando bool
	PedidoConError     bool

	// Omitida: un VentaFacturacionPedida de la venta se cerró con omitido_receptor (algún pago quedó sin
	// factura a propósito). No cambia el estado: es un aviso aparte.
	Omitida bool
}

// ResumirFactura devuelve el peor estado: rechazada, con error,
// reintentando, en trámite, facturada y, sin nada, sin factura.
func ResumirFactura(c ConteoFiscalVenta) EstadoFacturaVenta {
	switch {
	case c.Rechazadas > 0:
		return FacturaRechazada
	case c.ConError > 0 || c.PedidoConError:
		return FacturaConError
	case c.Reintentando > 0 || c.PedidoReintentando:
		return FacturaReintentando
	case c.Pendientes > 0 || c.PedidoAbierto:
		return FacturaEnTramite
	case c.ConCAE > 0:
		return FacturaFacturada
	default:
		return FacturaSin
	}
}

var ordenMedios = map[MedioPago]int{
	MedioEfectivo: 1, MedioTransferencia: 2, MedioQR: 3, MedioTarjeta: 4, MedioFiado: 5,
}

// OrdenarMedios deja cada medio una vez, en el orden de la caja (los
// desconocidos al final, por nombre). Nunca nil.
func OrdenarMedios(ms []MedioPago) []MedioPago {
	out := make([]MedioPago, 0, len(ms))
	for _, m := range ms {
		if !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	rango := func(m MedioPago) int {
		if r, ok := ordenMedios[m]; ok {
			return r
		}
		return len(ordenMedios) + 1
	}
	slices.SortFunc(out, func(a, b MedioPago) int { return cmp.Or(cmp.Compare(rango(a), rango(b)), cmp.Compare(a, b)) })
	return out
}
