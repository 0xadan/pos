package dominio

// Tecla C (alternar Ticket ↔ Factura).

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

// MarcarFactura enciende o apaga facturar_manual: solo en EnCurso, sin tramos cobrados ni cobro abierto
// (con cobro abierto o tramos cobrados la venta está EsperandoPago).
func (v *Venta) MarcarFactura(facturar bool) error {
	if v.Estado != VentaEnCurso {
		return ErrFacturaTrasCobro
	}
	v.FacturarManual = facturar
	return nil
}

// Validaciones al abrir el cobro (T-PC3-05, RF-54, RN-09, RN-11, RN-16).
const (
	CodigoRubroNoHabilitado  = "rubro_no_habilitado"
	CodigoRubroNoHabilitadoC = "rubro_no_habilitado_c"
	CodigoFaltaReceptor      = "falta_receptor"
	CodigoReceptorFijado     = "receptor_fijado"
)

var (
	ErrRubroNoHabilitado  = &Error{CodigoRubroNoHabilitado, "Esa cuenta no puede facturar algún rubro del ticket."}
	ErrRubroNoHabilitadoC = &Error{CodigoRubroNoHabilitadoC, "Ese CUIT no puede facturar algún rubro del ticket."}
	ErrFaltaReceptor      = &Error{CodigoFaltaReceptor, "Pedí DNI, CUIT o CUIL."}
	ErrReceptorFijado     = &Error{CodigoReceptorFijado, "Ya se identificó al cliente con otro documento."}
)
