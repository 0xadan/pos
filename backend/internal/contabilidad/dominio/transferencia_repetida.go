package dominio

import (
	"time"

	"pos/backend/internal/shared/registro"
)

// ErrTransferenciaRepetida: ya hay un cobro por transferencia por el mismo monto y en la misma cuenta. Puede ser la misma
// plata: la deuda no se cobra hasta que alguien diga que es otra (RN-03, RN-12, ADR 0146).
var ErrTransferenciaRepetida = &Error{Codigo: "transferencia_repetida", Mensaje: "Ya hay un cobro por transferencia igual. Fijate si es la misma."}

// TransferenciaParecida es un cobro ya anotado, de una venta o de una deuda, que puede ser la misma transferencia.
type TransferenciaParecida struct {
	Clave        string
	NumeroTicket *int64 // nil: un cobro de cuenta
	CreadoEn     time.Time
	AMano        bool
}

// TransferenciaRepetida es ErrTransferenciaRepetida con los cobros que hacen dudar.
type TransferenciaRepetida struct{ Parecidas []TransferenciaParecida }

func (e *TransferenciaRepetida) Error() string { return ErrTransferenciaRepetida.Error() }

// Unwrap permite comparar con errors.Is y leer código y mensaje.
func (e *TransferenciaRepetida) Unwrap() error { return ErrTransferenciaRepetida }

// PedidoConfirmarEspera es la transferencia elegida en la espera. TransferenciasVistas son las claves de los cobros iguales
// que ya se mostraron y de los que se dijo que son otra. El PIN del Dueño nunca se loguea.
type PedidoConfirmarEspera struct {
	PagoMP               int64
	TransferenciasVistas []string
	PIN                  registro.Secreto
}
