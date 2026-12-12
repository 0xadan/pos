package dominio

import "pos/backend/internal/shared/dinero"

// AcumuladoCuit es lo facturado por un CUIT en la ventana del tope (RN-02): Facturado = facturas con CAE − NC con CAE;
// EnTramite = facturas pendientes; PrimeraFactura = fecha (AAAA-MM-DD) de la primera factura de la ventana ("" si no hay).
type AcumuladoCuit struct {
	Facturado, EnTramite dinero.Centavos
	PrimeraFactura       string
}

// Errores de los topes por categoría (RF-11).
var (
	ErrTopeDuplicado = &Error{"tope_duplicado", "Ya hay un tope de esa categoría con esa fecha de vigencia."}
	ErrTopeNoExiste  = &Error{CodigoNoExiste, "Ese tope no existe."}
	// ErrTopeInvalido: categoría, monto o vigencia mal cargados.
	ErrTopeInvalido = &Error{CodigoDatosInvalidos, "El tope no es válido: revisá la categoría (A a K), el monto y la fecha."}
)
