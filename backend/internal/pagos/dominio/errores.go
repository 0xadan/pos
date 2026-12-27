// Package dominio contiene las entidades, reglas puras y puertos del módulo
// pagos (cuentas de cobro, CUITs de monotributo y TerminalTarjeta). No importa
// infraestructura, adaptadores ni otros módulos de negocio (RNF-07, RNF-08).
package dominio

import "time"

// Error es un error de dominio del módulo pagos con código de API y mensaje
// corto en español rioplatense para el usuario. El detalle técnico va al log.
type Error struct {
	Codigo  string
	Mensaje string
}

func (e *Error) Error() string { return e.Codigo + ": " + e.Mensaje }

// Is permite comparar errores por código y mensaje con errors.Is.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && e != nil && t != nil && e.Codigo == t.Codigo && e.Mensaje == t.Mensaje
}

// Códigos de API del módulo pagos.
const (
	CodigoDatosInvalidos = "datos_invalidos"
	CodigoNoExiste       = "no_existe"
	CodigoNoDisponible   = "no_disponible"
	CodigoPINRequerido   = "pin_requerido"
	CodigoPINIncorrecto  = "pin_incorrecto"
	CodigoPINFormato     = "pin_formato"
	CodigoFaltaDueno     = "falta_dueno"
)

// Errores fijos del módulo pagos.
var (
	ErrCuitNoExiste           = &Error{CodigoNoExiste, "Ese CUIT no existe."}
	ErrCuentaNoExiste         = &Error{CodigoNoExiste, "Esa cuenta de cobro no existe."}
	ErrCuitInactivo           = &Error{CodigoDatosInvalidos, "Ese CUIT está dado de baja."}
	ErrCuentaInactiva         = &Error{CodigoDatosInvalidos, "Esa cuenta de cobro está dada de baja."}
	ErrCuitYaActivo           = &Error{CodigoDatosInvalidos, "Ese CUIT ya está activo."}
	ErrCuentaYaActivo         = &Error{CodigoDatosInvalidos, "Esa cuenta de cobro ya está activa."}
	ErrCuentaConCobros        = &Error{CodigoDatosInvalidos, "Esa cuenta ya tiene cobros: no se puede cambiar el CUIT."}
	ErrCuentaMPConCobros      = &Error{CodigoDatosInvalidos, "Esa cuenta ya tiene cobros: no se puede cambiar la cuenta de Mercado Pago."}
	ErrMPTokenRechazado       = &Error{"mp_token_rechazado", "Mercado Pago rechazó el token."}
	ErrMPSinConexion          = &Error{CodigoNoDisponible, "No pudimos conectar con Mercado Pago. Probá de nuevo."}
	ErrTokenIlegible          = &Error{CodigoDatosInvalidos, "No se puede leer el acceso de esa cuenta a Mercado Pago. Volvé a conectarla en Configuración."}
	ErrTransferenciaResuelta  = &Error{"transferencia_resuelta", "Esa transferencia ya se eligió."}
	ErrCobroNoCorresponde     = &Error{"cobro_no_corresponde", "Ese cobro ya no se puede elegir. Actualizá la lista."}
	ErrMPLecturaCortada       = &Error{"mp_lectura_cortada", "Hay más pagos de los que se pueden leer juntos."}
	ErrMPLimite               = &Error{"mp_limite", "Mercado Pago pide esperar un momento."}
	ErrCuentaMPRepetida       = &Error{CodigoDatosInvalidos, "Esa cuenta de Mercado Pago ya está conectada en otra."}
	ErrCuentaSinMP            = &Error{CodigoDatosInvalidos, "Esa cuenta no está conectada a Mercado Pago."}
	ErrCajaMPNoValida         = &Error{CodigoDatosInvalidos, "Esa sucursal o caja no es de esta cuenta."}
	ErrCuitRepetido           = &Error{"cuit_repetido", "Ya existe un CUIT cargado con ese número."}
	ErrNombreRepetido         = &Error{"nombre_repetido", "Ya existe otra cuenta activa con ese nombre."}
	ErrCuitConCuentas         = &Error{"cuit_con_cuentas", "No podés dar de baja un CUIT que tiene cuentas activas."}
	ErrOrdenMPRechazada       = &Error{"mp_orden_rechazada", "Mercado Pago rechazó la orden."}
	ErrOrdenMPClaveUsada      = &Error{"mp_clave_usada", "Mercado Pago ya recibió ese cobro con otros datos."}
	ErrOrdenMPBloqueada       = &Error{"mp_orden_bloqueada", "El cliente está pagando, esperá."}
	ErrOrdenMPYaCancelada     = &Error{"mp_orden_cancelada", "Ese cobro ya estaba cancelado."}
	ErrCuentaConCobroQR       = &Error{"cobro_en_curso", "Hay un cobro sin resolver en esa cuenta."}
	ErrCuentaConPagoSinAnotar = &Error{"cobro_en_curso", "Esa cuenta tiene un pago sin anotar. Resolvelo primero."}
	ErrCuentaSinTransferencia = &Error{CodigoDatosInvalidos, "Esa cuenta no admite transferencias."}
	ErrCuentaSinCajaMP        = &Error{CodigoDatosInvalidos, "Esa cuenta no tiene una caja de Mercado Pago elegida."}
	ErrTerminalNoDisponible   = &Error{CodigoNoDisponible, "La terminal de tarjeta no respondió. Revisá e intentá de nuevo."}
	ErrTerminalRechazada      = &Error{CodigoDatosInvalidos, "La terminal rechazó el cobro con tarjeta."}
	ErrCobroVinculado         = &Error{CodigoDatosInvalidos, "Ese cobro ya está ligado a una venta o a un cobro de deuda."}
	ErrCobroSinRubro          = &Error{CodigoDatosInvalidos, "Elegí el rubro de la cuenta antes de facturar."}
	ErrFacturarSinVerCobros   = &Error{CodigoDatosInvalidos, "Para facturarlos solos, prendé también «Ver los cobros que entran sin venta»."}
	ErrRubroNoHabilitado      = &Error{CodigoDatosInvalidos, "Ese rubro no está habilitado para el CUIT de la cuenta."}
	ErrCobroSobreTope         = &Error{CodigoDatosInvalidos, "Este monto pide los datos del cliente: no se puede facturar a Consumidor Final desde acá."}
	ErrCobroEstado            = &Error{CodigoDatosInvalidos, "Ese cobro no se puede facturar en su estado actual."}
	ErrCobroDevuelto          = &Error{"cobro_devuelto", "Mercado Pago devolvió toda la plata de este cobro. No se factura."}
	ErrCobroYaAnotado         = &Error{"pago_anotado", "Puede ser un pago que ya anotaste a mano. Si lo facturás, la misma plata puede quedar con dos facturas."}
	ErrTerminalOcupada        = &Error{"terminal_ocupada", "La terminal Point ya tiene otro cobro en curso."}
)

// DatosInvalidos devuelve un error datos_invalidos con mensaje para el usuario.
func DatosInvalidos(mensaje string) *Error {
	return &Error{CodigoDatosInvalidos, mensaje}
}

// NoExiste devuelve un error no_existe con mensaje para el usuario.
func NoExiste(mensaje string) *Error {
	return &Error{CodigoNoExiste, mensaje}
}

// PINRequerido devuelve un error pin_requerido con mensaje para el usuario (RN-21).
func PINRequerido(mensaje string) *Error {
	return &Error{CodigoPINRequerido, mensaje}
}

// LimiteMP es la respuesta 429 de Mercado Pago ("demasiados pedidos"). No es
// un corte de red: Espera es lo que pidió Retry-After (cero si no vino o no se
// entiende; la acota quien consulta). Se compara con errors.Is(ErrMPLimite).
type LimiteMP struct{ Espera time.Duration }

func (l *LimiteMP) Error() string { return ErrMPLimite.Error() }

// Unwrap hace que errors.Is(l, ErrMPLimite) sea verdadero.
func (l *LimiteMP) Unwrap() error { return ErrMPLimite }

// ClaveDeOtroCuit rechaza una clave de Mercado Pago cuyo CUIT no es el de la cuenta (RF-07, RN-16).
func ClaveDeOtroCuit(cuit string) error {
	if len(cuit) == 11 {
		cuit = cuit[:2] + "-" + cuit[2:10] + "-" + cuit[10:]
	}
	return &Error{"cuit_distinto", "Esa clave es de otro CUIT (" + cuit + ")."}
}
