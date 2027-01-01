// Package dominio tiene las entidades y reglas de contabilidad: turno de caja
// (documento maestro 7.2, CAJA_TURNO; RF-20) y el cálculo de Más usados
// (RF-63). No importa infraestructura: ni base, ni HTTP, ni JSON (RNF-07).
package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// Error es un error de contabilidad con código de API y mensaje para el
// cajero (rioplatense, corto y sin jerga). El detalle técnico va al log.
type Error struct {
	Codigo  string
	Mensaje string
}

func (e *Error) Error() string { return e.Codigo + ": " + e.Mensaje }

// CodigoDatosInvalidos es el código de API de un dato mal cargado (400).
const CodigoDatosInvalidos = "datos_invalidos"

// CodigoNoExiste es el código de API de un recurso inexistente (404).
const CodigoNoExiste = "no_existe"

// DatosInvalidos devuelve un error datos_invalidos con mensaje para el cajero.
func DatosInvalidos(mensaje string) *Error {
	return &Error{CodigoDatosInvalidos, mensaje}
}

// Errores fijos de contabilidad. Se comparan con errors.Is (identidad).
var (
	ErrFondoInvalido         = &Error{CodigoDatosInvalidos, "El fondo fijo tiene que ser un importe entre $0 y $100.000.000."}
	ErrTurnoAbierto          = &Error{"turno_abierto", "La caja ya está abierta."}
	ErrSinTurno              = &Error{"sin_turno", "Primero abrí el turno."}
	ErrFaltaDueno            = &Error{"falta_dueno", "Primero configurá el PIN del Dueño."}
	ErrClienteNoExiste       = &Error{CodigoNoExiste, "Ese cliente no existe."}
	ErrDocRepetido           = &Error{"doc_repetido", "Ya hay un cliente activo con ese DNI o CUIT."}
	ErrFaltaReceptor         = &Error{"falta_receptor", "Pedí DNI, CUIT o CUIL."}
	ErrClienteInactivo       = &Error{"cliente_inactivo", "Ese cliente está dado de baja."}
	ErrClienteYaActivo       = &Error{"cliente_ya_activo", "Ese cliente ya está activo."}
	ErrClienteConSaldo       = &Error{"cliente_con_saldo", "No podés dar de baja un cliente con saldo pendiente."}
	ErrSinDeuda              = &Error{"sin_deuda", "Ese cliente no tiene deuda para cobrar."}
	ErrAbonoSuperaDeuda      = &Error{"abono_supera_deuda", "El monto a cobrar no puede superar la deuda actual."}
	ErrSinCuitFacturable     = &Error{"sin_cuit_facturable", "No hay un CUIT listo para facturar."}
	ErrCuitFacturaRequerido  = &Error{"cuit_factura_requerido", "Elegí el CUIT de la factura."}
	ErrCuitFacturaInvalido   = &Error{"cuit_factura_invalido", "Ese CUIT no está listo para facturar."}
	ErrNadaParaFacturar      = &Error{"nada_para_facturar", "Ese pago no tiene nada para facturar."}
	ErrPagoCCNoExiste        = &Error{"no_existe", "Ese cobro no existe."}
	ErrFiadoDeshabilitado    = &Error{"no_disponible", "La cuenta corriente está deshabilitada."}
	ErrAutorizacionRequerida = &Error{"autorizacion_requerida", "Hace falta el PIN del Dueño para fiar por encima del límite."}

	// Movimientos y cierres de caja (T-PC1-18).
	ErrMontoInvalido     = &Error{CodigoDatosInvalidos, "El monto tiene que ser un importe entre $0,01 y $100.000.000."}
	ErrConceptoInvalido  = &Error{CodigoDatosInvalidos, "Escribí un concepto de hasta 80 caracteres."}
	ErrProveedorInvalido = &Error{CodigoDatosInvalidos, "Elegí un proveedor activo."}
	ErrContadoInvalido   = &Error{CodigoDatosInvalidos, "El efectivo contado tiene que ser un importe entre $0 y $100.000.000."}
	ErrTicketEnCurso     = &Error{"ticket_en_curso", "Cobrá, cancelá o poné en espera el ticket antes de cerrar."}
	// ErrCobroParcialCierre: una venta EsperandoPago con un tramo ya cobrado (T-PC2-07, RF-33).
	ErrCobroParcialCierre = &Error{"cobro_parcial", "Hay una venta con una parte ya cobrada. Cobrá el resto en la caja antes de cerrar; si corresponde, después hacé la devolución desde Consultar ventas."}
	ErrEsperadoCambio     = &Error{"esperado_cambio", "La caja cambió mientras contabas. Revisá el resumen de nuevo."}
	ErrCierreNoExiste     = &Error{CodigoNoExiste, "Ese cierre no existe."}
	ErrMovimientoNoExiste = &Error{CodigoNoExiste, "Ese movimiento no existe."}
	ErrCuponRepetido      = &Error{"cupon_repetido", "Ese cupón ya se cargó en ese lote y cuenta."}
	// ErrClaveCobroRepetida: la clave del envío ya se usó para un cobro de cuenta con otros datos (ADR 0062).
	ErrClaveCobroRepetida = &Error{"clave_repetida", "Ese cobro ya se registró con otros datos. Revisá la cuenta del cliente."}
	// ErrClaveMovimientoRepetida: la clave del envío ya se usó para un movimiento de caja con otros datos (ADR 0019).
	ErrClaveMovimientoRepetida = &Error{"clave_repetida", "El movimiento anterior ya se registró, con otros datos. Si este es otro, registralo de nuevo."}
	// ErrClaveMermaRepetida: la clave del envío ya se usó para una baja de mercadería con otros datos (RF-51).
	ErrClaveMermaRepetida = &Error{"clave_repetida", "La baja anterior ya se anotó, con otros datos. Si esta es otra, tocá de nuevo."}
)

// PINRequerido es un pin_requerido con el mensaje de la acción (RN-21).
func PINRequerido(mensaje string) *Error { return &Error{"pin_requerido", mensaje} }

// CuponRepetido es ErrCuponRepetido con la venta que ya usó ese cupón.
type CuponRepetido struct {
	VentaNumeroTicket int64
}

func (e *CuponRepetido) Error() string { return ErrCuponRepetido.Error() }

// Unwrap permite comparar con errors.Is(err, ErrCuponRepetido).
func (e *CuponRepetido) Unwrap() error { return ErrCuponRepetido }

// TicketAbierto es un ticket que impide el Cierre Z.
type TicketAbierto struct {
	NumeroTicket int64
	Productos    int // renglones activos
	// T-AND1-02: de quién es, para poder cancelar desde la PC el que dejó un celular.
	VentaID           int64
	DispositivoNombre string
	EsCelular         bool
	DadoDeBaja        bool
	Estado            string
	TotalCentavos     dinero.Centavos
	UsuarioNombre     string
	Desde             time.Time
	// Medio y MontoCentavos son los del cobro en espera (QR o TRANSFERENCIA); Medio vacío si no hay.
	Medio         string
	MontoCentavos dinero.Centavos
}

// TicketEnCurso es ErrTicketEnCurso con los tickets que traban el cierre.
type TicketEnCurso struct{ Tickets []TicketAbierto }

func (e *TicketEnCurso) Error() string { return ErrTicketEnCurso.Error() }

// Unwrap permite comparar con errors.Is(err, ErrTicketEnCurso).
func (e *TicketEnCurso) Unwrap() error { return ErrTicketEnCurso }

// EsperadoCambio es ErrEsperadoCambio con cuánto cambió el efectivo desde que lo vio el cajero.
type EsperadoCambio struct{ CambioCentavos dinero.Centavos }

func (e *EsperadoCambio) Error() string { return ErrEsperadoCambio.Error() }

// Unwrap permite comparar con errors.Is(err, ErrEsperadoCambio).
func (e *EsperadoCambio) Unwrap() error { return ErrEsperadoCambio }
