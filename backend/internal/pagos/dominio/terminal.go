package dominio

import (
	"context"
	"time"

	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// EstadoTerminal representa el resultado de una operación sobre una terminal de tarjeta.
type EstadoTerminal string

const (
	TerminalAprobado  EstadoTerminal = "APROBADO"
	TerminalRechazado EstadoTerminal = "RECHAZADO"
	TerminalPendiente EstadoTerminal = "PENDIENTE"
	TerminalCancelado EstadoTerminal = "CANCELADO"
	TerminalDevuelto  EstadoTerminal = "DEVUELTO"
)

// PedidoTerminalCobro contiene los datos para iniciar un cobro con tarjeta (RF-53).
type PedidoTerminalCobro struct {
	ClaveIdempotencia string
	CuentaCobroID     int64
	TerminalID        *string
	MontoCentavos     dinero.Centavos
	MarcaTarjeta      string
	Ultimos4          *string
	Cuotas            int
	Lote              string
	Cupon             string
	Token             registro.Secreto
	ReferenciaExterna string
	Descripcion       string
	Vencimiento       time.Duration
}

// PedidoTerminalEstado identifica un intento de cobro en terminal para consultar o cancelar (RF-53, CP-22).
type PedidoTerminalEstado struct {
	CuentaCobroID     int64
	OrdenID           string
	ClaveIdempotencia string
	Token             registro.Secreto
	PedidoOriginal    *PedidoTerminalCobro
}

// RespuestaTerminal describe el estado devuelto por una terminal de tarjeta.
type RespuestaTerminal struct {
	Estado               EstadoTerminal
	IDExterno            *string
	OrdenID              string
	PagoID               string
	MontoCentavos        dinero.Centavos
	StatusMP             string
	CancelacionPendiente bool
	RequiereAccion       bool
	MarcaTarjeta         string
	Ultimos4             *string
	Cuotas               int
	Lote                 string
	Cupon                string
	Mensaje              string
}

// PedidoTerminalDevolucion contiene los datos para anular o devolver un cobro con tarjeta.
type PedidoTerminalDevolucion struct {
	ClaveIdempotencia string
	CuentaCobroID     int64
	TerminalID        *string
	OrdenID           string
	Token             registro.Secreto
	MontoCentavos     dinero.Centavos
	IDExternoOriginal *string
}

// TerminalSinIntento la implementan solo las terminales que cobran sin INTENTO_COBRO: la Manual (cupón cargado a mano) y
// la falsa de pruebas. Su clave "venta-<id>-manual" no es un UUID por intento, así que ninguna terminal integrada
// (Point, Payway) puede cobrar por ese camino: sin intento no hay "Consultar antes de reintentar" (RN-14, PC-2 H8).
// Ojo: un envoltorio de la terminal (log, métricas) tiene que reexponer CobraSinIntento; si no, el cobro Manual se
// rechaza (la guarda falla cerrado).
type TerminalSinIntento interface {
	CobraSinIntento()
}

// TerminalTarjeta es el puerto de cobro con tarjeta (Manual en PC-1, MP Point en
// PC-2, Payway en PC-6; RF-53).
type TerminalTarjeta interface {
	Cobrar(ctx context.Context, p PedidoTerminalCobro) (RespuestaTerminal, error)
	Consultar(ctx context.Context, p PedidoTerminalEstado) (RespuestaTerminal, error)
	Cancelar(ctx context.Context, p PedidoTerminalEstado) (RespuestaTerminal, error)
	Devolver(ctx context.Context, p PedidoTerminalDevolucion) (RespuestaTerminal, error)
}
