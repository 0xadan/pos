package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// EstadoComprobante es el estado fiscal de un comprobante (7.4); el valor es el de la columna `estado`.
type EstadoComprobante string

const (
	PendienteCAE  EstadoComprobante = "PendienteCAE"
	FacturadaCAE  EstadoComprobante = "FacturadaCAE"
	RechazadaARCA EstadoComprobante = "RechazadaARCA"
	ConNCParcial  EstadoComprobante = "ConNCParcial"
	AnuladaConNC  EstadoComprobante = "AnuladaConNC"
	Descartado    EstadoComprobante = "Descartado"
)

// PuedePasarA dice si el grafo de 7.4 permite el cambio (el mismo que los triggers de la migración 0019).
func (e EstadoComprobante) PuedePasarA(otro EstadoComprobante) bool {
	switch e {
	case PendienteCAE:
		return otro == FacturadaCAE || otro == RechazadaARCA
	case RechazadaARCA:
		return otro == PendienteCAE || otro == Descartado
	case FacturadaCAE:
		return otro == ConNCParcial || otro == AnuladaConNC
	case ConNCParcial:
		return otro == AnuladaConNC
	}
	return false
}

// Serie es la numeración de ARCA: CUIT + punto de venta + tipo (RN-10).
type Serie struct {
	CUIT       string
	PuntoVenta int
	Tipo       int
}

// Comprobante es un comprobante fiscal guardado (tabla comprobante_fiscal).
type Comprobante struct {
	ID                   int64
	CUIT                 string
	PuntoVenta, TipoCbte int
	Numero               int64 // 0 = sin número
	FechaCbte            time.Time
	DocTipo              int
	DocNro               int64
	CondicionIVAReceptor int // 0 = Consumidor Final (5)
	MontoCentavos        dinero.Centavos
	CAE, CAEVto          string
	Estado               EstadoComprobante
	Intentos             int
	Entrega              Entrega   // vacía = sin entrega (T-PC3-06)
	VentaID, PagoID      int64     // 0 = no tiene
	CbteAsociadoID       int64     // NC: id de la factura que anula; 0 = no tiene
	Asociado             *CbteAsoc // NC: datos de esa factura para ARCA
	UltimoIntento        time.Time // hora del último envío o consulta sin resolver (updated_at)
}

// Serie devuelve la serie de numeración del comprobante.
func (c Comprobante) Serie() Serie {
	return Serie{CUIT: c.CUIT, PuntoVenta: c.PuntoVenta, Tipo: c.TipoCbte}
}

// Solicitud arma el pedido de CAE con el número ya guardado.
func (c Comprobante) Solicitud() SolicitudCAE {
	cond := c.CondicionIVAReceptor
	if cond == 0 {
		cond = condicionConsumidorFinal
	}
	var asoc *CbteAsoc
	if c.Asociado != nil {
		a := *c.Asociado
		asoc = &a
	}
	return SolicitudCAE{PtoVta: c.PuntoVenta, CbteTipo: c.TipoCbte, Concepto: 1, DocTipo: c.DocTipo, DocNro: c.DocNro,
		Nro: c.Numero, Fecha: c.FechaCbte, ImpTotalCentavos: c.MontoCentavos, CondicionIVAReceptorId: cond, Asociado: asoc}
}

// ComprobanteEmitido es un comprobante con los datos de su emisor (cuit_monotributo) para imprimirlo o listarlo.
type ComprobanteEmitido struct {
	Comprobante
	RazonSocial, Domicilio, IIBB, InicioActividades string
	Medio                                           string          // medio del pago de la factura (TRANSFERENCIA, QR, TARJETA); vacío en la C y en una NC
	NCConCAE                                        dinero.Centavos // lo que suman las NC con CAE de esta factura (0 en una NC)
	CobroRecibidoID                                 int64           // cobro recibido que facturó (RN-23); 0 = no tiene. Unido a una venta, VentaID es esa venta
}
