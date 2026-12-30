package dominio

import "time"

// ErrTransferenciaRepetida: ya hay un cobro por transferencia por el mismo monto y en la misma cuenta. Puede ser la misma
// plata: no se cobra hasta que alguien diga que es otra (RN-03, RN-12, T-NUE-154).
var ErrTransferenciaRepetida = &Error{"transferencia_repetida", "Ya hay un cobro por transferencia igual. Fijate si es la misma."}

// TransferenciaParecida es un cobro ya anotado que puede ser la misma transferencia.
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
