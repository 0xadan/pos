// Package casoscobro es solo de pruebas (B-102a, ARQ-07): la tabla de casos común a los dos motores de cobro con
// QR de Mercado Pago (ventas en pos, deudas en contabilidad) y el Mercado Pago de guion que usan los dos. Ningún
// código de producción lo importa.
package casoscobro

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/registro"
)

// MP es un Mercado Pago de guion, sin red: guarda las órdenes por X-Idempotency-Key (como el real), anota cada
// llamada y responde lo que diga el caso.
type MP struct {
	mu      sync.Mutex
	ordenes map[string]*orden // por clave
	porID   map[string]*orden
	ops     []string
	pedidos []dominio.PedidoOrdenQR
	errores map[string]error // por operación
	// perder: la orden queda creada y la respuesta no llega.
	perder bool
	// alCancelar es el estado en que queda una orden pendiente al cancelarla ("" = canceled).
	alCancelar    string
	cancelaciones []Cancelacion
}

// Cancelacion es un pedido de cancelar recibido (también los que fallaron): la clave con la que llegó y la del
// intento que creó esa orden.
type Cancelacion struct{ Clave, ClaveIntento string }

type orden struct {
	id, status, pagoID string
	pedido             dominio.PedidoOrdenQR
	otroMonto          int64
}

// NuevoMP arma el guion vacío: crea órdenes pendientes y no falla.
func NuevoMP() *MP {
	return &MP{ordenes: map[string]*orden{}, porID: map[string]*orden{}, errores: map[string]error{}}
}

func (m *MP) entrar(op string) error {
	m.ops = append(m.ops, op)
	return m.errores[op]
}

func (o *orden) ver() dominio.OrdenMP {
	r := dominio.OrdenMP{ID: o.id, ReferenciaExterna: o.pedido.ReferenciaExterna, Status: o.status, Monto: o.pedido.Monto}
	if o.status == "processed" || o.status == "refunded" { // como el cliente real
		r.PagoID = o.pagoID
	}
	if o.otroMonto > 0 {
		r.Monto += 100
	}
	return r
}

// CrearOrdenQR devuelve la misma orden ante la misma clave; con otro cuerpo, «clave ya usada».
func (m *MP) CrearOrdenQR(_ context.Context, _ registro.Secreto, p dominio.PedidoOrdenQR) (dominio.OrdenMP, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pedidos = append(m.pedidos, p)
	if err := m.entrar("crear"); err != nil {
		return dominio.OrdenMP{}, err
	}
	o, ok := m.ordenes[p.ClaveIdempotencia]
	if !ok {
		n := len(m.ordenes) + 1
		o = &orden{id: fmt.Sprintf("ORD%d", n), pagoID: fmt.Sprintf("PAY%d", n), status: "created", pedido: p}
		m.ordenes[p.ClaveIdempotencia], m.porID[o.id] = o, o
	} else if o.pedido != p {
		return dominio.OrdenMP{}, dominio.ErrOrdenMPClaveUsada
	}
	if m.perder {
		return dominio.OrdenMP{}, dominio.ErrMPSinConexion
	}
	return o.ver(), nil
}

// ConsultarOrden lee la orden.
func (m *MP) ConsultarOrden(_ context.Context, _ registro.Secreto, id string) (dominio.OrdenMP, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.entrar("consultar"); err != nil {
		return dominio.OrdenMP{}, err
	}
	o, ok := m.porID[id]
	if !ok {
		return dominio.OrdenMP{}, dominio.ErrOrdenMPRechazada
	}
	return o.ver(), nil
}

// CancelarOrden solo cancela una orden pendiente, como el adaptador falso del producto.
func (m *MP) CancelarOrden(_ context.Context, _ registro.Secreto, id, clave string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.porID[id]
	intento := ""
	if ok {
		intento = o.pedido.ClaveIdempotencia
	}
	m.cancelaciones = append(m.cancelaciones, Cancelacion{Clave: clave, ClaveIntento: intento})
	if err := m.entrar("cancelar"); err != nil {
		return err
	}
	switch {
	case !ok:
		return dominio.ErrOrdenMPRechazada
	case o.status == "created" && m.alCancelar != "":
		o.status = m.alCancelar // el cliente pagó justo antes: la cancelación no llega a tiempo
		return dominio.ErrOrdenMPRechazada
	case o.status == "created":
		o.status = "canceled"
		return nil
	case o.status == "canceled":
		return dominio.ErrOrdenMPYaCancelada
	}
	return dominio.ErrOrdenMPRechazada
}

// DevolverOrden no lo usa ningún caso.
func (m *MP) DevolverOrden(context.Context, registro.Secreto, string, string) error { return nil }

// Poner deja todas las órdenes creadas en ese estado de Mercado Pago.
func (m *MP) Poner(status string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, o := range m.ordenes {
		if o.status == "created" {
			o.status = status
		}
	}
}

// Devolver deja devueltas las órdenes pagadas (alguien las devolvió desde Mercado Pago).
func (m *MP) Devolver() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, o := range m.ordenes {
		if o.status == "processed" {
			o.status = "refunded"
		}
	}
}

// Contracargar deja las órdenes pagadas en un estado que el sistema no reconoce.
func (m *MP) Contracargar() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, o := range m.ordenes {
		if o.status == "processed" || o.status == "refunded" {
			o.status, o.pagoID = "charged_back", ""
		}
	}
}

// PagarConID deja pagadas las órdenes pendientes informando ese ID de pago.
func (m *MP) PagarConID(pagoID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, o := range m.ordenes {
		if o.status == "created" {
			o.status, o.pagoID = "processed", pagoID
		}
	}
}

// Cancelaciones son los pedidos de cancelar recibidos.
func (m *MP) Cancelaciones() []Cancelacion {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Cancelacion(nil), m.cancelaciones...)
}

// PagarOtroMonto deja las órdenes pendientes pagadas, con $ 1 de diferencia.
func (m *MP) PagarOtroMonto() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, o := range m.ordenes {
		if o.status == "created" {
			o.status, o.otroMonto = "processed", 1
		}
	}
}

// Fallar hace que esas operaciones ("crear", "consultar", "cancelar") devuelvan err; nil lo quita.
func (m *MP) Fallar(err error, ops ...string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, op := range ops {
		m.errores[op] = err
	}
}

// PerderRespuesta: mientras sea true, crear deja la orden hecha y devuelve «sin conexión».
func (m *MP) PerderRespuesta(si bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.perder = si
}

// AlCancelar fija el estado en que queda una orden pendiente cuando se intenta cancelar.
func (m *MP) AlCancelar(status string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.alCancelar = status
}

// Ordenes es cuántas órdenes distintas existen en Mercado Pago.
func (m *MP) Ordenes() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.ordenes)
}

// Pedidos son los pedidos de creación recibidos, contando los fallidos.
func (m *MP) Pedidos() []dominio.PedidoOrdenQR {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]dominio.PedidoOrdenQR(nil), m.pedidos...)
}

// Llamadas es la secuencia de operaciones, con las repeticiones seguidas juntas: "crear consultar×3 cancelar".
func (m *MP) Llamadas() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []string
	for i := 0; i < len(m.ops); {
		j := i
		for j < len(m.ops) && m.ops[j] == m.ops[i] {
			j++
		}
		if j-i > 1 {
			out = append(out, fmt.Sprintf("%s×%d", m.ops[i], j-i))
		} else {
			out = append(out, m.ops[i])
		}
		i = j
	}
	return strings.Join(out, " ")
}

// Cantidad es cuántas llamadas hubo en total.
func (m *MP) Cantidad() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.ops)
}
