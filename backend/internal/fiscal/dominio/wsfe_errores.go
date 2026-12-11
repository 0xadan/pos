package dominio

import "fmt"

var (
	ErrFaltaCondicionIVA = &Error{CodigoDatosInvalidos, "Falta la condición frente al IVA del cliente."}
	ErrSolicitudInvalida = &Error{CodigoDatosInvalidos, "Los datos de la factura no son válidos."}
	ErrTipoNoSoportado   = &Error{CodigoDatosInvalidos, "Ese tipo de comprobante todavía no se emite."}
)

// Observacion es un código y mensaje de ARCA.
type Observacion struct {
	Codigo  int
	Mensaje string
}

// RechazoARCA es un rechazo seguro (no se emitió).
type RechazoARCA struct{ Observaciones []Observacion }

func (r *RechazoARCA) Error() string {
	if len(r.Observaciones) == 0 {
		return "ARCA rechazó el comprobante."
	}
	return fmt.Sprintf("ARCA rechazó el comprobante: %d %s", r.Observaciones[0].Codigo, r.Observaciones[0].Mensaje)
}

// Tiene dice si el rechazo trae ese código.
func (r *RechazoARCA) Tiene(codigo int) bool {
	for _, o := range r.Observaciones {
		if o.Codigo == codigo {
			return true
		}
	}
	return false
}

// rechazosSeguros es la lista cerrada de códigos que garantizan que no se emitió (RN-10, RNF-13).
var rechazosSeguros = map[int]bool{
	10016: true, 10041: true, 10044: true, 10045: true, 10046: true, 10047: true,
	10056: true, 10057: true, 10058: true, 10059: true, 10060: true,
	10242: true, 10243: true, 10244: true, 10245: true, 10246: true, 10238: true, 10247: true, 10249: true,
}

// EsRechazoSeguro: true si todos los códigos están en la lista cerrada.
func EsRechazoSeguro(codigos []int) bool {
	if len(codigos) == 0 {
		return false
	}
	for _, c := range codigos {
		if !rechazosSeguros[c] {
			return false
		}
	}
	return true
}

// Errores de transporte y de TA frente a WSFE.
var (
	ErrWSFENoDisponible  = &Error{"arca_no_disponible", "No hay conexión con la facturación de ARCA. Probá de nuevo en un rato."}
	ErrResultadoIncierto = &Error{"arca_incierto", "Todavía no sabemos si ARCA emitió la factura. Se consulta antes de volver a pedirla."}
	ErrTARechazado       = &Error{"ta_rechazado", "ARCA no aceptó el acceso guardado. Hay que pedir uno nuevo."}
	ErrCUITNoIncluida    = &Error{"ta_cuit_no_incluida", "Ese CUIT no está habilitado en el acceso de ARCA."}
)

// Errores de configuración y de certificado guardado frente a WSFE (T-PC3-02, tanda 3).
var (
	ErrSinPuntoVenta = &Error{"sin_punto_venta", "Falta cargar el punto de venta de este CUIT."}
	// ErrCertificadoGuardadoVencido: el certificado ya cargado venció (409; la carga de uno vencido sigue en 400).
	ErrCertificadoGuardadoVencido = &Error{"certificado_vencido", "El certificado de este CUIT venció. Cargá uno nuevo."}
)
