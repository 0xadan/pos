// Package falso implementa un adaptador TerminalTarjeta programable para
// pruebas y desarrollo sin red (RF-53, RNF-08).
package falso

import (
	"context"
	"sync"

	"pos/backend/internal/pagos/dominio"
)

// TerminalFalsa simula una terminal de tarjeta aprobando, rechazando o fallando
// según se programe, y registra las llamadas de cobro realizadas.
type TerminalFalsa struct {
	mu       sync.Mutex
	err      error
	rechazo  string
	llamadas []dominio.PedidoTerminalCobro
}

var _ dominio.TerminalTarjeta = (*TerminalFalsa)(nil)

// CobraSinIntento marca a la terminal falsa como apta para el cobro sin INTENTO_COBRO.
func (*TerminalFalsa) CobraSinIntento() {}

// NuevaTerminal devuelve una TerminalFalsa configurada para aprobar por defecto.
func NuevaTerminal() *TerminalFalsa {
	return &TerminalFalsa{}
}

// ApruebaSiempre limpia cualquier error o rechazo programado.
func (t *TerminalFalsa) ApruebaSiempre() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.err = nil
	t.rechazo = ""
}

// ProgramarRechazo hace que Cobrar devuelva estado RECHAZADO con ese mensaje.
func (t *TerminalFalsa) ProgramarRechazo(mensaje string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.err = nil
	if mensaje == "" {
		mensaje = "Cobro rechazado por la terminal."
	}
	t.rechazo = mensaje
}

// FallarCon programa un error de comunicación/timeout en las operaciones.
func (t *TerminalFalsa) FallarCon(err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.rechazo = ""
	t.err = err
}

// LlamadasCobro devuelve una copia de los pedidos recibidos en Cobrar.
func (t *TerminalFalsa) LlamadasCobro() []dominio.PedidoTerminalCobro {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]dominio.PedidoTerminalCobro, len(t.llamadas))
	copy(out, t.llamadas)
	return out
}

// Cobrar simula el cobro con tarjeta según el estado programado.
func (t *TerminalFalsa) Cobrar(ctx context.Context, p dominio.PedidoTerminalCobro) (dominio.RespuestaTerminal, error) {
	if err := ctx.Err(); err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.llamadas = append(t.llamadas, p)
	if t.err != nil {
		return dominio.RespuestaTerminal{}, t.err
	}
	if t.rechazo != "" {
		return dominio.RespuestaTerminal{
			Estado:  dominio.TerminalRechazado,
			Mensaje: t.rechazo,
		}, nil
	}
	return dominio.RespuestaTerminal{
		Estado:       dominio.TerminalAprobado,
		MarcaTarjeta: p.MarcaTarjeta,
		Ultimos4:     p.Ultimos4,
		Cuotas:       p.Cuotas,
		Lote:         p.Lote,
		Cupon:        p.Cupon,
	}, nil
}

// Consultar devuelve el estado simulado o el error programado.
func (t *TerminalFalsa) Consultar(ctx context.Context, _ dominio.PedidoTerminalEstado) (dominio.RespuestaTerminal, error) {
	if err := ctx.Err(); err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.err != nil {
		return dominio.RespuestaTerminal{}, t.err
	}
	if t.rechazo != "" {
		return dominio.RespuestaTerminal{
			Estado:  dominio.TerminalRechazado,
			Mensaje: t.rechazo,
		}, nil
	}
	return dominio.RespuestaTerminal{Estado: dominio.TerminalAprobado}, nil
}

// Cancelar devuelve estado CANCELADO o el error programado.
func (t *TerminalFalsa) Cancelar(ctx context.Context, _ dominio.PedidoTerminalEstado) (dominio.RespuestaTerminal, error) {
	if err := ctx.Err(); err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.err != nil {
		return dominio.RespuestaTerminal{}, t.err
	}
	return dominio.RespuestaTerminal{Estado: dominio.TerminalCancelado}, nil
}

// Devolver devuelve estado DEVUELTO o el error programado.
func (t *TerminalFalsa) Devolver(ctx context.Context, _ dominio.PedidoTerminalDevolucion) (dominio.RespuestaTerminal, error) {
	if err := ctx.Err(); err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.err != nil {
		return dominio.RespuestaTerminal{}, t.err
	}
	return dominio.RespuestaTerminal{Estado: dominio.TerminalDevuelto}, nil
}
