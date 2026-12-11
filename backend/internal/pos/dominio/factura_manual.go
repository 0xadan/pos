package dominio

// STUB de T-PC3-04 (F3, pruebas primero): tecla C (alternar Ticket ↔ Factura).

// CodigoFacturaTrasCobro es el código de API de ErrFacturaTrasCobro.
const CodigoFacturaTrasCobro = "factura_tras_cobro"

// ErrFacturaTrasCobro: la marca de factura se cambia antes de cobrar.
var ErrFacturaTrasCobro = &Error{CodigoFacturaTrasCobro, "Marcá la factura antes de cobrar."}

// Errores de la tecla C y del CUIT de la factura.
const (
	CodigoSinCuitFacturable    = "sin_cuit_facturable"
	CodigoCuitFacturaRequerido = "cuit_factura_requerido"
	CodigoCuitFacturaInvalido  = "cuit_factura_invalido"
)

var (
	ErrSinCuitFacturable    = &Error{CodigoSinCuitFacturable, "No hay un CUIT listo para facturar."}
	ErrCuitFacturaRequerido = &Error{CodigoCuitFacturaRequerido, "Elegí el CUIT de la factura."}
	ErrCuitFacturaInvalido  = &Error{CodigoCuitFacturaInvalido, "Ese CUIT no está listo para facturar."}
)

// MarcarFactura enciende o apaga facturar_manual: solo en EnCurso, sin tramos cobrados ni cobro abierto.
func (v *Venta) MarcarFactura(facturar bool) error {
	return &Error{"no_implementado", "no implementado"}
}
