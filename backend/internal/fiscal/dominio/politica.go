package dominio

import (
	"errors"

	"pos/backend/internal/shared/dinero"
)

// STUB de T-PC3-04 (F3, pruebas primero): firmas de la política de facturación (RN-01, RN-04, RN-16).
// La lógica real la escribe el desarrollador; todo devuelve "no implementado".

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
}

// ComprobanteAPedir es un comprobante a crear. PagoID 0 = sin pago (la factura C de efectivo/fiado).
type ComprobanteAPedir struct {
	VentaID       int64
	PagoID        int64
	CUIT          string
	MontoCentavos dinero.Centavos
	Receptor      Receptor
}

// PagoCC es un cobro digital de cuenta corriente (Alt+W).
type PagoCC struct {
	PagoID     int64
	CuitCuenta string
}

// PoliticaFacturacion decide qué comprobantes crear (Strategy, RN-01).
type PoliticaFacturacion interface {
	Decidir(v VentaAFacturar) []ComprobanteAPedir
	// DecidirCC devuelve nil si lo facturable es 0.
	DecidirCC(p PagoCC, facturableCentavos dinero.Centavos) *ComprobanteAPedir
}

// politicaStub no decide nada: las pruebas fallan por aserción hasta que se escriba la real.
type politicaStub struct{}

func (politicaStub) Decidir(VentaAFacturar) []ComprobanteAPedir           { return nil }
func (politicaStub) DecidirCC(PagoCC, dinero.Centavos) *ComprobanteAPedir { return nil }

// NuevaPolitica devuelve la política de la clave, o error si no existe.
func NuevaPolitica(clave string) (PoliticaFacturacion, error) {
	if clave == ClavePoliticaDigitales {
		return politicaStub{}, nil
	}
	return nil, errors.New("no implementado")
}
