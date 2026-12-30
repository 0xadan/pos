package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// BusquedaPagoAnotado dice qué pagos anotados a mano pueden ser un cobro que se va a facturar a mano (RN-23):
// los de monto igual creados en [Desde, Hasta] y los que difieren hasta Margen creados en [DiaDesde, DiaHasta).
type BusquedaPagoAnotado struct {
	Monto              dinero.Centavos
	Margen             dinero.Centavos
	Desde, Hasta       time.Time
	DiaDesde, DiaHasta time.Time
}

// MargenMontoCercano es el mayor entre pb puntos básicos del monto y el fijo. No es plata que se cobre: es un umbral,
// y truncar equivale a comparar diferencia*10000 <= pb*monto.
func MargenMontoCercano(monto dinero.Centavos, pb int64, fijo dinero.Centavos) dinero.Centavos {
	return max(monto*dinero.Centavos(pb)/10_000, fijo)
}

// BusquedaDe arma la búsqueda para un cobro: 7 días antes de su pago y hasta ahora, y el mismo día (Buenos Aires)
// para un monto distinto.
func BusquedaDe(c CobroRecibido, ahora time.Time, cfg ConfigCobrosRecibidos) BusquedaPagoAnotado {
	f := c.FechaPago.In(ZonaBuenosAires)
	dia := time.Date(f.Year(), f.Month(), f.Day(), 0, 0, 0, 0, ZonaBuenosAires)
	return BusquedaPagoAnotado{
		Monto: c.Monto, Margen: MargenMontoCercano(c.Monto, cfg.MontoCercanoPB, cfg.MontoCercanoCentavos),
		Desde: c.FechaPago.Add(-AntesParaElegir), Hasta: ahora,
		DiaDesde: dia, DiaHasta: dia.AddDate(0, 0, 1),
	}
}

// CandidatoPagoAnotado es un pago de una venta o de un cobro de cuenta que puede ser el cobro que se quiere facturar.
// No lleva ningún dato de quien pagó.
type CandidatoPagoAnotado struct {
	PagoID        int64
	Fecha         time.Time
	Medio         string
	Monto         dinero.Centavos
	CuentaCobroID *int64
	Cuenta        string
	VentaTicket   *int64
	DeCuenta      bool
	Cliente       string
	// Factura del pago que no esté descartada; nil si no tiene.
	Factura *FacturaDePago
}

// FacturaDePago resume la factura de un pago anotado.
type FacturaDePago struct {
	Estado     string
	Numero     *int64
	PuntoVenta int
}

// PagoAnotadoError es ErrCobroYaAnotado con los pagos que hacen dudar.
// Dudas son todos los motivos, el principal primero.
type PagoAnotadoError struct {
	Candidatos []CandidatoPagoAnotado
	Dudas      []DudaCobro
}

// TopeEsperaTransferenciaCC es hasta cuánto después de abrirla la espera de transferencia de un cobro de cuenta puede
// recibir su pago («Buscar de nuevo»): el mismo tope que contabilidad/dominio.TopeBuscarDeNuevo. Mientras siga abierta,
// un cobro por ese monto en esa cuenta no se factura solo (auditoría 2026-12-26, N-02).
const TopeEsperaTransferenciaCC = 12 * time.Hour

// MotivoSinComprobar: al «Facturar» a mano no se le pudo preguntar a Mercado Pago si el cobro se devolvió (ADR 0114,
// enmienda de 2026-12-26). Es solo un aviso de ese pedido: no se guarda en el cobro ni lo pasa a «A revisar».
const MotivoSinComprobar MotivoARevisar = "sin_comprobar"

// DudaCobro es un motivo por el que facturar el cobro puede duplicar (o sobrar) una factura, con sus datos.
type DudaCobro struct {
	Motivo        MotivoARevisar
	MontoDevuelto dinero.Centavos
	// MontoAFacturar es por cuánto sale la factura con esa devolución: lo que quedó.
	MontoAFacturar dinero.Centavos
	VentaSugerida  *int64
	Tickets        []TicketEsperando
	Fiados         []FiadoPosible
}

func (e *PagoAnotadoError) Error() string { return ErrCobroYaAnotado.Error() }

// Unwrap permite errors.Is(err, ErrCobroYaAnotado).
func (e *PagoAnotadoError) Unwrap() error { return ErrCobroYaAnotado }

// Mensaje es el aviso de cada duda, para mostrar antes de «Facturar igual».
func (d DudaCobro) Mensaje() string {
	switch d.Motivo {
	case MotivoDevuelto:
		return "Mercado Pago devolvió parte de este cobro. Si lo facturás, sale por " + dinero.FormatearPantalla(d.MontoAFacturar) + "."
	case MotivoTicketEnEspera:
		return "Hay un ticket sin cobrar por este monto. Si lo facturás y después cobrás el ticket, puede quedar con dos facturas."
	case MotivoCobroAbierto:
		return "La caja está esperando una transferencia por este monto."
	case MotivoMontoDistintoVenta:
		return "Hay ventas anotadas a mano a esa hora por otro monto. Puede ser esa plata."
	case MotivoRestaurado:
		return "Puede haberse facturado antes de recuperar la copia. Fijate en ARCA."
	case MotivoNoFigura:
		return "Mercado Pago no muestra este cobro. Fijate en la cuenta antes de facturarlo."
	case MotivoSinComprobar:
		return "No se pudo preguntar a Mercado Pago si este cobro se devolvió. Fijate en la cuenta antes de facturarlo."
	case MotivoVentaSinSistema:
		return "Puede ser de una venta hecha sin sistema. Pasala a la caja o elegí su cobro antes de facturarlo."
	case MotivoFiadoFacturado:
		return "Puede ser el pago de un fiado ya facturado. Si es ese pago, anotalo en su cuenta: facturando acá queda con dos facturas."
	default:
		return ErrCobroYaAnotado.Mensaje
	}
}
