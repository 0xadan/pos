package dominio

import (
	"errors"
	"log/slog"

	"pos/backend/internal/shared/dinero"
)

// Política de facturación por pago (T-PC3-04, RN-01, RN-04, RN-16).

// ClavePoliticaDigitales es la clave de config/features.json → politica_facturacion (RN-01 por defecto).
const ClavePoliticaDigitales = "digitales"

// Receptor es el receptor del comprobante: por defecto Consumidor Final 99 / "0" / 5.
type Receptor struct {
	DocTipo      int
	DocNro       string
	CondicionIVA int
}

// PagoAFacturar es un pago de la venta tal como está guardado (monto ya con recargo y neto de vuelto).
type PagoAFacturar struct {
	ID                     int64
	Medio                  string // EFECTIVO, TRANSFERENCIA, QR, TARJETA, FIADO
	MontoCentavos          dinero.Centavos
	CuitCuenta             string // vacío en efectivo y fiado
	CobroRecibidoFacturado bool   // el pago está vinculado a un cobro recibido que ya tiene comprobante (RN-23.3)
}

// VentaAFacturar es la entrada de la política.
type VentaAFacturar struct {
	VentaID        int64
	FacturarManual bool   // tecla C
	CuitFactura    string // CUIT elegido para la parte efectivo/fiado con C
	Pagos          []PagoAFacturar
	// T-PC3-05: receptor de la venta (nil = Consumidor Final) y tope congelado (nil = evento viejo, 99/"0"/5; 0 = apagado).
	Receptor     *Receptor
	TopeCentavos *int64
	// AnticipoFacturado es la parte del fiado que ya salió en la factura de un cobro anterior (ADR 0097).
	AnticipoFacturado dinero.Centavos
}

// ComprobanteAPedir es un comprobante a crear. PagoID 0 = sin pago (la factura C de efectivo/fiado).
type ComprobanteAPedir struct {
	VentaID int64
	PagoID  int64
	// CobroRecibidoID: la factura de un cobro recibido sin venta (RF-81); VentaID y PagoID quedan en 0.
	CobroRecibidoID int64
	CUIT            string
	MontoCentavos   dinero.Centavos
	Receptor        Receptor
}

// PagoCC es un cobro digital de cuenta corriente (Alt+W).
type PagoCC struct {
	PagoID     int64
	CuitCuenta string
	// Receptor guardado con el cobro (T-PC3-12); nil = Consumidor Final.
	Receptor *Receptor
	// TopeCentavos: tope de RN-09 que viajó en el evento. nil = evento viejo (99/"0"/5 sin chequeo); 0 = apagado.
	TopeCentavos *int64
}

// PoliticaFacturacion decide qué comprobantes crear (Strategy, RN-01).
type PoliticaFacturacion interface {
	Decidir(v VentaAFacturar) []ComprobanteAPedir
	// DecidirCC devuelve nil si lo facturable es 0.
	DecidirCC(p PagoCC, facturableCentavos dinero.Centavos) *ComprobanteAPedir
}

// PoliticaDigitales es RN-01: un comprobante por cada pago digital; el efectivo y el fiado solo con C.
//
// CondicionIVAReceptor es la condición IVA del receptor (arca_condicion_iva_receptor_default); 0 vale 5, Consumidor Final.
type PoliticaDigitales struct {
	CondicionIVAReceptor int
	Log                  *slog.Logger // T-PC3-05: Warn del comprobante omitido; nil = slog.Default()
}

const condicionIVAConsumidorFinal = 5

func (p PoliticaDigitales) logger() *slog.Logger {
	if p.Log != nil {
		return p.Log
	}
	return slog.Default()
}

// receptor es siempre consumidor final anónimo (99/"0"); solo cambia la condición IVA configurada.
func (p PoliticaDigitales) receptor() Receptor {
	c := p.CondicionIVAReceptor
	if c <= 0 {
		c = condicionIVAConsumidorFinal
	}
	return Receptor{DocTipo: 99, DocNro: "0", CondicionIVA: c}
}

// receptorVenta elige el receptor de un comprobante: sin tope en el evento (viejo) siempre 99/"0"/5; con tope, el de
// la venta si hay; sin receptor y monto igual o superior al tope no se crea (ok=false, RN-09).
func (pd PoliticaDigitales) receptorVenta(v VentaAFacturar, monto dinero.Centavos) (Receptor, bool) {
	if sinReceptorSobreTope(v, monto) {
		return Receptor{}, false
	}
	if v.TopeCentavos != nil && v.Receptor != nil {
		return *v.Receptor, true
	}
	return pd.receptor(), true
}

// sinReceptorSobreTope: hay tope, no hay receptor y el monto lo alcanza (RN-09): el comprobante no se crea.
func sinReceptorSobreTope(v VentaAFacturar, monto dinero.Centavos) bool {
	return v.TopeCentavos != nil && v.Receptor == nil && ExigeIdentificacion(monto, dinero.Centavos(*v.TopeCentavos))
}

// Omitidos devuelve los pagos (0 = la C de efectivo y fiado) que Decidir no crea por falta de receptor sobre el tope.
func Omitidos(v VentaAFacturar) []int64 {
	var out []int64
	var sinPago dinero.Centavos
	for _, p := range v.Pagos {
		switch {
		case esDigital(p.Medio):
			if !p.CobroRecibidoFacturado && p.MontoCentavos > 0 && sinReceptorSobreTope(v, p.MontoCentavos) {
				out = append(out, p.ID)
			}
		case p.Medio == "EFECTIVO" || p.Medio == "FIADO":
			sinPago += p.MontoCentavos
		}
	}
	sinPago -= v.AnticipoFacturado
	if v.FacturarManual && sinPago > 0 && sinReceptorSobreTope(v, sinPago) {
		out = append(out, 0)
	}
	return out
}

func esDigital(medio string) bool {
	return medio == "TRANSFERENCIA" || medio == "QR" || medio == "TARJETA"
}

// Decidir arma los comprobantes de la venta: uno por pago digital (CUIT de su cuenta, RN-16) y, con C, uno aparte
// por efectivo + fiado con el CUIT elegido.
func (pd PoliticaDigitales) Decidir(v VentaAFacturar) []ComprobanteAPedir {
	var out []ComprobanteAPedir
	var sinPago dinero.Centavos
	omitir := func(pagoID int64) {
		if lg := pd.logger(); lg != nil {
			lg.Warn("comprobante sin receptor sobre el tope: no se crea", "venta_id", v.VentaID, "pago_id", pagoID)
		}
	}
	for _, p := range v.Pagos {
		switch {
		case esDigital(p.Medio):
			if p.CobroRecibidoFacturado || p.MontoCentavos <= 0 {
				continue
			}
			rec, ok := pd.receptorVenta(v, p.MontoCentavos)
			if !ok {
				omitir(p.ID)
				continue
			}
			out = append(out, ComprobanteAPedir{VentaID: v.VentaID, PagoID: p.ID, CUIT: p.CuitCuenta,
				MontoCentavos: p.MontoCentavos, Receptor: rec})
		case p.Medio == "EFECTIVO" || p.Medio == "FIADO":
			sinPago += p.MontoCentavos
		}
	}
	sinPago -= v.AnticipoFacturado
	if v.FacturarManual && sinPago > 0 {
		if rec, ok := pd.receptorVenta(v, sinPago); ok {
			out = append(out, ComprobanteAPedir{VentaID: v.VentaID, CUIT: v.CuitFactura, MontoCentavos: sinPago,
				Receptor: rec})
		} else {
			omitir(0)
		}
	}
	return out
}

// DecidirCC factura lo imputado a cargos sin facturar; sin nada facturable, nil.
func (pd PoliticaDigitales) DecidirCC(p PagoCC, facturable dinero.Centavos) *ComprobanteAPedir {
	if facturable <= 0 {
		return nil
	}
	rec := pd.receptor()
	switch {
	case p.Receptor != nil:
		rec = *p.Receptor
	case p.TopeCentavos != nil && ExigeIdentificacion(facturable, dinero.Centavos(*p.TopeCentavos)):
		pd.logger().Warn("comprobante sin receptor sobre el tope: no se crea", "pago_id", p.PagoID)
		return nil
	}
	return &ComprobanteAPedir{PagoID: p.PagoID, CUIT: p.CuitCuenta, MontoCentavos: facturable, Receptor: rec}
}

// NuevaPolitica devuelve la política de la clave, o error si no existe.
func NuevaPolitica(clave string) (PoliticaFacturacion, error) {
	return NuevaPoliticaConReceptor(clave, condicionIVAConsumidorFinal)
}

// NuevaPoliticaConReceptor es NuevaPolitica con la condición IVA del receptor de config/features.json.
func NuevaPoliticaConReceptor(clave string, condicionIVA int) (PoliticaFacturacion, error) {
	if clave == ClavePoliticaDigitales {
		if condicionIVA != 0 && condicionIVA != condicionIVAConsumidorFinal {
			return nil, errors.New("arca_condicion_iva_receptor_default tiene que ser 5 (Consumidor Final); por ahora no se admite otro valor")
		}
		return PoliticaDigitales{CondicionIVAReceptor: condicionIVA}, nil
	}
	return nil, errors.New("política de facturación desconocida")
}
