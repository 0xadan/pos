package dominio

// Entrega es cómo recibió el cliente su comprobante (RF-55, ADR 0043). Vive en la columna `entrega`; vacía = sin entrega.
type Entrega string

// Valores de la entrega.
const (
	EntregaImpreso   Entrega = "IMPRESO"   // lo marca el worker de la impresora o el botón "Imprimir factura"
	EntregaDigital   Entrega = "DIGITAL"   // se abrió el WhatsApp con el enlace
	EntregaRechazado Entrega = "RECHAZADO" // el cliente no la quiere
)

// Errores de la entrega.
var (
	ErrSinCAE          = &Error{"sin_cae", "Esa factura todavía no tiene CAE."}
	ErrEntregaInvalida = &Error{"entrega_invalida", "Esa forma de entrega no es válida."}
)

// ValidarEntregaManual valida la entrega que llega por API: solo DIGITAL o RECHAZADO (IMPRESO la marca el worker)
// y solo con CAE. La entrega inválida gana sobre la falta de CAE.
func ValidarEntregaManual(e Entrega, c Comprobante) error {
	if e != EntregaDigital && e != EntregaRechazado {
		return ErrEntregaInvalida
	}
	if c.CAE == "" {
		return ErrSinCAE
	}
	return nil
}

// NombreCondicionIVA es el nombre de la condición IVA del receptor que imprime la factura (0 = Consumidor Final).
// Vacío si no es una de las cuatro de respaldo.
func NombreCondicionIVA(id int) string {
	switch id {
	case 0, 5:
		return "Consumidor Final"
	case 1:
		return "IVA Responsable Inscripto"
	case 4:
		return "IVA Sujeto Exento"
	case 6:
		return "Responsable Monotributo"
	}
	return ""
}

// EtiquetaDoc es el nombre del tipo de documento del receptor; vacío para 99 (sin identificar) y los demás.
func EtiquetaDoc(tipo int) string {
	switch tipo {
	case 80:
		return "CUIT"
	case 86:
		return "CUIL"
	case 96:
		return "DNI"
	}
	return ""
}
