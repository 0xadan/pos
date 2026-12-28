package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// Cierres sin emitir de un CobroRecibidoFacturacionPedida (códigos fijos, sin datos de terceros; ADR 0047).
const (
	// CierreOmitidoPausa: la cuenta está pausada; el cobro queda Recibido y se puede facturar a mano.
	CierreOmitidoPausa = "omitido_pausa"
	// CierreOmitidoCobro: el cobro ya no corresponde (vinculado, con comprobante, de otro estado, anterior a la activación)
	// o no cumple RN-23 y pasó a ARevisar.
	CierreOmitidoCobro = "omitido_cobro"
)

// LimiteDiasCobroRecibido es el plazo (días corridos desde fecha_pago) para facturar solo (RN-23.4, RN-19).
const LimiteDiasCobroRecibido = 5

// CobroRecibidoAFacturar es lo que se factura de un cobro recibido (RF-81, RN-23.5).
type CobroRecibidoAFacturar struct {
	CobroID       int64
	CuitCuenta    string
	MontoCentavos dinero.Centavos
}

// DecidirCobroRecibido arma la Factura C a Consumidor Final por el monto exacto y con el CUIT de la cuenta (RN-16).
func DecidirCobroRecibido(c CobroRecibidoAFacturar) ComprobanteAPedir {
	return ComprobanteAPedir{
		CobroRecibidoID: c.CobroID,
		CUIT:            c.CuitCuenta,
		MontoCentavos:   c.MontoCentavos,
		Receptor:        Receptor{DocTipo: 99, DocNro: "0", CondicionIVA: 5},
	}
}

// CobroAEvaluar es el estado del cobro y de su cuenta al decidir (leído dentro de la transacción).
type CobroAEvaluar struct {
	Existe           bool
	Estado           string // Recibido | ARevisar | AFacturar | NoEsVenta
	Tipo             string // TRANSFERENCIA_CVU | ENVIO_MP | OTRO_INGRESO
	MontoCentavos    dinero.Centavos
	MontoDevuelto    dinero.Centavos // lo que Mercado Pago informó devuelto
	FechaPago        time.Time
	Vinculado        bool // tiene pago_id
	YaCobrado        bool // su id externo ya cerró una venta o un cobro de cuenta
	TieneComprobante bool // algún comprobante tipo 11, en cualquier estado (el Descartado no se refactura)
	CuentaActiva     bool
	FacturarDesde    *time.Time
	RubroHabilitado  bool
	Manual           bool
	TopeCentavos     *int64 // nil = ilegible: falla cerrado
}

// AccionCobro es lo que hay que hacer con el cobro.
type AccionCobro int

// Acciones posibles.
const (
	CobroOmitir AccionCobro = iota
	CobroARevisar
	CobroFacturar
)

// EvaluarCobroRecibido decide si el cobro se factura y, si no, con qué código se cierra el evento (RN-23, ADR 0047).
// Manual ignora pausa, facturar_desde, plazo y tipo, pero no el vínculo, el tope, el rubro ni un comprobante previo.
func EvaluarCobroRecibido(c CobroAEvaluar, ahora time.Time) (AccionCobro, string) {
	if !c.Existe || c.Vinculado || c.YaCobrado || c.TieneComprobante {
		return CobroOmitir, CierreOmitidoCobro
	}
	// Con toda la plata devuelta no hay qué facturar (ADR 0114).
	quedo := c.MontoCentavos - c.MontoDevuelto
	if c.MontoDevuelto > 0 && quedo <= 0 {
		return CobroARevisar, CierreOmitidoCobro
	}
	if c.Manual {
		if c.Estado != "Recibido" && c.Estado != "ARevisar" {
			return CobroOmitir, CierreOmitidoCobro
		}
	} else {
		if c.Estado != "Recibido" {
			return CobroOmitir, CierreOmitidoCobro
		}
		if !c.CuentaActiva {
			return CobroOmitir, CierreOmitidoPausa
		}
		if c.FacturarDesde == nil || c.FechaPago.Before(*c.FacturarDesde) {
			return CobroOmitir, CierreOmitidoCobro
		}
		if c.Tipo != "TRANSFERENCIA_CVU" && c.Tipo != "ENVIO_MP" {
			return CobroOmitir, CierreOmitidoCobro
		}
	}
	if c.TopeCentavos == nil || ExigeIdentificacion(quedo, dinero.Centavos(*c.TopeCentavos)) {
		return CobroARevisar, CierreOmitidoCobro
	}
	if !c.Manual && ahora.Sub(c.FechaPago) > LimiteDiasCobroRecibido*24*time.Hour {
		return CobroARevisar, CierreOmitidoCobro
	}
	if !c.RubroHabilitado {
		return CobroARevisar, CierreOmitidoCobro
	}
	return CobroFacturar, ""
}
