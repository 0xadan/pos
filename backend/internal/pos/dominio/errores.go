// Package dominio contiene las entidades, máquinas de estados y reglas puras
// del módulo pos (ticket, ítems y validaciones). No importa infraestructura,
// adaptadores ni otros módulos de negocio (RNF-07, RNF-08).
package dominio

import (
	"strconv"

	"pos/backend/internal/shared/dinero"
)

// Error es un error de dominio de caja con código de API y mensaje corto en
// español rioplatense para el cajero. El detalle técnico va solo al log.
type Error struct {
	Codigo  string
	Mensaje string
}

func (e *Error) Error() string { return e.Codigo + ": " + e.Mensaje }

// Is permite comparar errores construidos (como GenericoNoCargado y PLUNoCargado)
// con errors.Is manteniendo identidad de código y mensaje.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && e != nil && t != nil && e.Codigo == t.Codigo && e.Mensaje == t.Mensaje
}

// Códigos de API del módulo pos.
const (
	CodigoDatosInvalidos      = "datos_invalidos"
	CodigoNoExiste            = "no_existe"
	CodigoCodigoInexistente   = "codigo_inexistente"
	CodigoGenericoNoCargado   = "generico_no_cargado"
	CodigoPLUNoCargado        = "plu_no_cargado"
	CodigoPesableSinPrecio    = "pesable_sin_precio"
	CodigoSinTurno            = "sin_turno"
	CodigoNoDisponible        = "no_disponible"
	CodigoTransicionInvalida  = "transicion_invalida"
	CodigoTicketVacio         = "ticket_vacio"
	CodigoCodigoBarraRepetido = "codigo_barra_repetido"
	CodigoFaltaDueno          = "falta_dueno"
	CodigoClienteInactivo     = "cliente_inactivo"
	CodigoPINRequerido        = "pin_requerido"
	CodigoPINIncorrecto       = "pin_incorrecto"
	CodigoPINFormato          = "pin_formato"
	CodigoClienteRequerido    = "cliente_requerido"
	CodigoTicketModificado    = "ticket_modificado"
	CodigoSinTicket           = "sin_ticket"
	// Reparto de la Nota de Crédito por devolución (RF-38): errores del cajero, no conflictos de estado.
	CodigoElegirComprobante        = "elegir_comprobante"
	CodigoComprobanteNoCorresponde = "comprobante_no_corresponde"
	CodigoNotaCreditoObligatoria   = "nota_credito_obligatoria"
	CodigoOfertaIncompleta         = "oferta_incompleta"
	CodigoAvisoNoCorresponde       = "aviso_no_corresponde"
)

// Errores fijos de caja y ticket. Se comparan con errors.Is (identidad).
var (
	ErrNoExiste                = &Error{CodigoNoExiste, "Eso no existe en el ticket."}
	ErrCodigoInexistente       = &Error{CodigoCodigoInexistente, "Ese código no existe."}
	ErrPesableSinPrecio        = &Error{CodigoPesableSinPrecio, "Ese pesable no tiene precio por kilo cargado."}
	ErrSinTurno                = &Error{CodigoSinTurno, "Primero abrí el turno."}
	ErrNoDisponible            = &Error{CodigoNoDisponible, "Los pesables por código llegan en una próxima versión."}
	ErrTransicionInvalida      = &Error{CodigoTransicionInvalida, "No se puede hacer ese cambio en el estado actual de la venta."}
	ErrTicketVacio             = &Error{CodigoTicketVacio, "No hay ítems en el ticket para enviar a espera."}
	ErrTicketVacioCobro        = &Error{CodigoTicketVacio, "Agregá algún producto antes de cobrar."}
	ErrCodigoBarraRepetido     = &Error{CodigoCodigoBarraRepetido, "Ese código de barras ya está cargado."}
	ErrFaltaDueno              = &Error{CodigoFaltaDueno, "Primero configurá el PIN del Dueño."}
	ErrFiadoDeshabilitado      = &Error{CodigoNoDisponible, "La cuenta corriente está deshabilitada."}
	ErrClienteInactivo         = &Error{CodigoClienteInactivo, "Ese cliente está dado de baja."}
	ErrClienteNoExiste         = &Error{CodigoNoExiste, "Ese cliente no existe."}
	ErrPINRequerido            = &Error{CodigoPINRequerido, "Ingresá el PIN del Dueño para autorizar fiado por encima del límite."}
	ErrPINIncorrecto           = &Error{CodigoPINIncorrecto, "PIN incorrecto."}
	ErrPINFormato              = &Error{CodigoPINFormato, "El PIN tiene que tener de 4 a 8 números."}
	ErrClienteRequerido        = &Error{CodigoClienteRequerido, "Elegí un cliente antes de cobrar con fiado."}
	ErrTicketModificado        = &Error{CodigoTicketModificado, "El ticket cambió. Revisá el total y cobrá de nuevo."}
	ErrSinTicketReimprimir     = &Error{CodigoSinTicket, "No hay ticket para reimprimir."}
	ErrSinTicketCobro          = &Error{CodigoSinTicket, "No hay un ticket abierto."}
	ErrSinPlataParaDevolver    = &Error{"sin_plata_para_devolver", "Con esto no queda plata para devolver: devolvé más o hacé la devolución total."}
	ErrClaveDevolucionRepetida = &Error{"clave_repetida", "Esa devolución ya se registró con otros datos. Revisá la venta antes de devolver de nuevo."}
	ErrVentaNoReimprimible     = &Error{"venta_no_reimprimible", "Esa venta no tiene ticket para reimprimir."}
	ErrCuponRepetido           = &Error{"cupon_repetido", "Ese cupón ya se cargó en ese lote y cuenta."}
	ErrComprobanteSinCAE       = &Error{"sin_cae", "Esa factura todavía no tiene CAE."}
	ErrUnSoloMedio             = &Error{"un_solo_medio", "Desde el celular se cobra con un solo medio."}
	ErrTarjetaEnLaCaja         = &Error{"tarjeta_en_la_caja", "Con tarjeta se cobra en la caja de la PC."}
)

// DatosInvalidos devuelve un error datos_invalidos con un mensaje claro para el cajero.
func DatosInvalidos(mensaje string) *Error {
	return &Error{CodigoDatosInvalidos, mensaje}
}

// PINRequerido devuelve un error pin_requerido con un mensaje claro para el cajero (RN-21).
func PINRequerido(mensaje string) *Error {
	return &Error{CodigoPINRequerido, mensaje}
}

// GenericoNoCargado indica que un código genérico 01–09 no tiene un producto activo asignado (RN-20).
func GenericoNoCargado(codigo string) *Error {
	return &Error{CodigoGenericoNoCargado, "No hay un genérico cargado con el código " + codigo + "."}
}

// PLUNoCargado indica que un PLU 100–399 no tiene un pesable activo asignado (RN-20, RF-63).
func PLUNoCargado(plu string) *Error {
	return &Error{CodigoPLUNoCargado, "No hay un pesable cargado con el PLU " + plu + "."}
}

// ErrCobroEnCurso: con un cobro abierto no se toca el ticket (RN-03).
var ErrCobroEnCurso = &Error{Codigo: "cobro_en_curso", Mensaje: "Hay un cobro en curso. Terminalo o cancelalo."}

// ErrCobroParcial: con un tramo ya cobrado la venta no se edita ni se cancela (T-PC2-07, 7.4).
var ErrCobroParcial = &Error{Codigo: "cobro_parcial", Mensaje: "Ya se cobró una parte de esta venta. Cobrá el resto (efectivo, a mano u otro medio); " +
	"si el cliente no sigue, cerrala y hacé la devolución desde Consultar ventas."}

// ErrPagoSinCerrar: Mercado Pago ya informó el pago de una venta pasada a mano y la venta sigue abierta.
func ErrPagoSinCerrar(monto dinero.Centavos) *Error {
	return &Error{Codigo: "pago_sin_cerrar", Mensaje: "El cliente ya pagó " + dinero.FormatearPantalla(monto) +
		" por Mercado Pago. Cobrá esta venta con esa cuenta para cerrarla (el pago se vincula solo); no la canceles ni la cambies."}
}

// ErrIntentoSinResolver: un cobro pasado a mano que Mercado Pago todavía no cerró impide abrir otro integrado
// en esa venta o cuenta. conPago: el pago ya llegó (D6) y lo que falta es cerrar la venta.
func ErrIntentoSinResolver(cuenta string, numeroTicket int64, conPago bool) *Error {
	if conPago {
		return &Error{Codigo: "intento_sin_resolver", Mensaje: "La venta " + strconv.FormatInt(numeroTicket, 10) +
			" ya tiene un pago de Mercado Pago sin cerrar: cobrala con esa cuenta para terminarla."}
	}
	return &Error{Codigo: "intento_sin_resolver", Mensaje: "Esta venta (o la cuenta " + cuenta + ", venta " + strconv.FormatInt(numeroTicket, 10) +
		") tiene un cobro pasado a mano que Mercado Pago todavía no cerró. Cobrá a mano o en efectivo."}
}

// ErrCobroDeCelularEnCurso: la venta del celular que se quiere cancelar espera un cobro (T-AND1-02).
var ErrCobroDeCelularEnCurso = &Error{"cobro_en_curso", "Ese celular está esperando un cobro. Hay que cancelarlo primero."}

// CobroDeCelularEnCurso es ErrCobroDeCelularEnCurso con el cobro que se está esperando.
type CobroDeCelularEnCurso struct {
	Medio         string
	MontoCentavos dinero.Centavos
}

func (e *CobroDeCelularEnCurso) Error() string { return ErrCobroDeCelularEnCurso.Error() }

// Unwrap permite comparar con errors.Is y leer código y mensaje.
func (e *CobroDeCelularEnCurso) Unwrap() error { return ErrCobroDeCelularEnCurso }
