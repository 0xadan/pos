package falso

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

const (
	demoraPagoPoint      = 10 * time.Second
	demoraCancelacion202 = 2 * time.Second
)

type ordenPointFalsa struct {
	id                string
	pedido            dominio.PedidoTerminalCobro
	creada            time.Time
	cancelada         bool
	cancelacionPedida bool
	canceladaEn       time.Time
	devuelta          bool
}

// TerminalPoint implementa dominio.TerminalTarjeta simulando Mercado Pago Point
// sin red: es programable y determinista por prefijo de token TEST-point-*.
type TerminalPoint struct {
	alDevolver       func() (bool, error)
	devoluciones     int
	mu               sync.Mutex
	reloj            reloj.Reloj
	err              error
	rechazo          string
	cuotasPagadas    *int // nil: las del pedido
	ordenes          map[string]*ordenPointFalsa
	porClave         map[string]string
	llamadasCobro    []dominio.PedidoTerminalCobro
	llamadasConsulta []dominio.PedidoTerminalEstado
}

var _ dominio.TerminalTarjeta = (*TerminalPoint)(nil)

// NuevaTerminalPoint crea un adaptador falso de Mercado Pago Point.
func NuevaTerminalPoint(r reloj.Reloj) *TerminalPoint {
	if r == nil {
		r = reloj.Sistema{}
	}
	return &TerminalPoint{
		reloj:    r,
		ordenes:  map[string]*ordenPointFalsa{},
		porClave: map[string]string{},
	}
}

// ApruebaSiempre limpia cualquier error o rechazo programado.
func (t *TerminalPoint) ApruebaSiempre() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.err = nil
	t.rechazo = ""
}

// ProgramarRechazo hace que Cobrar y Consultar devuelvan estado RECHAZADO con ese mensaje.
func (t *TerminalPoint) ProgramarRechazo(mensaje string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.err = nil
	if mensaje == "" {
		mensaje = "Cobro rechazado por la terminal."
	}
	t.rechazo = mensaje
}

// FallarCon programa un error de comunicación/timeout en las operaciones.
func (t *TerminalPoint) FallarCon(err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.rechazo = ""
	t.err = err
}

// PagarEnCuotas hace que el cliente pague en n cuotas, aunque el pedido lleve otras (0: la terminal no las informa).
func (t *TerminalPoint) PagarEnCuotas(n int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cuotasPagadas = &n
}

// cuotasDe son las cuotas que informa la terminal: las programadas, las del token «TEST-point-cuotas-<n>-» o las del pedido.
func (t *TerminalPoint) cuotasDe(p dominio.PedidoTerminalCobro) int {
	if t.cuotasPagadas != nil {
		return *t.cuotasPagadas
	}
	if resto, ok := strings.CutPrefix(string(p.Token), "TEST-point-cuotas-"); ok {
		n, _, _ := strings.Cut(resto, "-")
		if v, err := strconv.Atoi(n); err == nil {
			return v
		}
	}
	return max(p.Cuotas, 1)
}

// LlamadasCobro devuelve una copia de los pedidos recibidos en Cobrar.
func (t *TerminalPoint) LlamadasCobro() []dominio.PedidoTerminalCobro {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]dominio.PedidoTerminalCobro, len(t.llamadasCobro))
	copy(out, t.llamadasCobro)
	return out
}

// LlamadasConsulta devuelve una copia de los pedidos recibidos en Consultar.
func (t *TerminalPoint) LlamadasConsulta() []dominio.PedidoTerminalEstado {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]dominio.PedidoTerminalEstado, len(t.llamadasConsulta))
	copy(out, t.llamadasConsulta)
	return out
}

func validarTokenPoint(token registro.Secreto) error {
	switch t := string(token); {
	case strings.HasPrefix(t, "TEST-point-limite5-"):
		return &dominio.LimiteMP{Espera: 5 * time.Second}
	case strings.HasPrefix(t, "TEST-point-limite-"):
		return &dominio.LimiteMP{}
	case strings.HasPrefix(t, "TEST-point-caido-"):
		return dominio.ErrMPSinConexion
	case !strings.HasPrefix(t, "TEST-"):
		return dominio.ErrMPTokenRechazado
	}
	return nil
}

func strVal(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func mismoPedidoPoint(a, b dominio.PedidoTerminalCobro) bool {
	return a.CuentaCobroID == b.CuentaCobroID &&
		a.MontoCentavos == b.MontoCentavos &&
		a.ReferenciaExterna == b.ReferenciaExterna &&
		a.Cuotas == b.Cuotas &&
		strVal(a.TerminalID) == strVal(b.TerminalID)
}

func (t *TerminalPoint) ver(o *ordenPointFalsa) dominio.RespuestaTerminal {
	ahora := t.reloj.Ahora()
	tok := string(o.pedido.Token)
	r := dominio.RespuestaTerminal{
		Estado:   dominio.TerminalPendiente,
		OrdenID:  o.id,
		StatusMP: "created",
	}
	switch {
	case o.devuelta:
		r.Estado = dominio.TerminalDevuelto
		r.StatusMP = "refunded"
	case o.cancelada:
		r.Estado = dominio.TerminalCancelado
		r.StatusMP = "canceled"
	case o.cancelacionPedida:
		if ahora.Sub(o.canceladaEn) >= demoraCancelacion202 {
			r.Estado = dominio.TerminalCancelado
			r.StatusMP = "canceled"
		} else {
			r.Estado = dominio.TerminalPendiente
			r.StatusMP = "at_terminal"
			r.CancelacionPendiente = true
		}
	case strings.HasPrefix(tok, "TEST-point-action-"):
		r.Estado = dominio.TerminalPendiente
		r.StatusMP = "action_required"
		r.RequiereAccion = true
	case strings.HasPrefix(tok, "TEST-point-rechaza-") && ahora.Sub(o.creada) >= demoraPagoPoint:
		r.Estado = dominio.TerminalRechazado
		r.StatusMP = "failed"
		r.Mensaje = "La terminal rechazó el cobro."
	case !strings.HasPrefix(tok, "TEST-point-rechaza-") && ahora.Sub(o.creada) >= demoraPagoPoint:
		pagoID := "PAY" + strings.TrimPrefix(o.id, "ORDPT")
		ext := "mp:" + pagoID
		marca := o.pedido.MarcaTarjeta
		if marca == "" {
			marca = "visa"
		}
		r.Estado = dominio.TerminalAprobado
		r.StatusMP = "processed"
		r.PagoID = pagoID
		r.IDExterno = &ext
		r.MontoCentavos = o.pedido.MontoCentavos
		r.MarcaTarjeta = marca
		r.Cuotas = t.cuotasDe(o.pedido)
	case o.pedido.Vencimiento > 0 && ahora.Sub(o.creada) >= o.pedido.Vencimiento:
		r.Estado = dominio.TerminalCancelado
		r.StatusMP = "expired"
	}
	return r
}

// Cobrar inicia una orden Point falsa o devuelve error según programación o prefijo.
func (t *TerminalPoint) Cobrar(ctx context.Context, p dominio.PedidoTerminalCobro) (dominio.RespuestaTerminal, error) {
	if err := ctx.Err(); err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.llamadasCobro = append(t.llamadasCobro, p)
	if t.err != nil {
		return dominio.RespuestaTerminal{}, t.err
	}
	if t.rechazo != "" {
		return dominio.RespuestaTerminal{
			Estado:  dominio.TerminalRechazado,
			Mensaje: t.rechazo,
		}, nil
	}
	if err := validarTokenPoint(p.Token); err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	if strings.HasPrefix(string(p.Token), "TEST-point-ocupada-") {
		return dominio.RespuestaTerminal{}, dominio.ErrTerminalOcupada
	}
	if p.TerminalID == nil || strings.TrimSpace(*p.TerminalID) == "" {
		return dominio.RespuestaTerminal{}, dominio.DatosInvalidos("Elegí una terminal Point para cobrar.")
	}
	if id, ya := t.porClave[p.ClaveIdempotencia]; ya {
		o := t.ordenes[id]
		if !mismoPedidoPoint(o.pedido, p) {
			return dominio.RespuestaTerminal{}, dominio.ErrOrdenMPClaveUsada
		}
		return t.ver(o), nil
	}
	id := "ORDPT" + strings.ReplaceAll(p.ClaveIdempotencia, "-", "")
	o := &ordenPointFalsa{
		id:     id,
		pedido: p,
		creada: t.reloj.Ahora(),
	}
	t.ordenes[id] = o
	t.porClave[p.ClaveIdempotencia] = id
	if strings.HasPrefix(string(p.Token), "TEST-point-timeout-ok-") {
		return dominio.RespuestaTerminal{}, dominio.ErrMPSinConexion
	}
	return dominio.RespuestaTerminal{
		Estado:   dominio.TerminalPendiente,
		OrdenID:  id,
		StatusMP: "created",
	}, nil
}

// Consultar devuelve el estado simulado de la orden, recuperando por clave si falta OrdenID (CP-22).
func (t *TerminalPoint) Consultar(ctx context.Context, p dominio.PedidoTerminalEstado) (dominio.RespuestaTerminal, error) {
	if err := ctx.Err(); err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.llamadasConsulta = append(t.llamadasConsulta, p)
	if t.err != nil {
		return dominio.RespuestaTerminal{}, t.err
	}
	if t.rechazo != "" {
		return dominio.RespuestaTerminal{
			Estado:  dominio.TerminalRechazado,
			Mensaje: t.rechazo,
		}, nil
	}
	if err := validarTokenPoint(p.Token); err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	var o *ordenPointFalsa
	if p.OrdenID != "" {
		o = t.ordenes[p.OrdenID]
	} else if id, ok := t.porClave[p.ClaveIdempotencia]; ok {
		o = t.ordenes[id]
	} else if p.PedidoOriginal != nil {
		if id, ok := t.porClave[p.PedidoOriginal.ClaveIdempotencia]; ok {
			o = t.ordenes[id]
		}
	}
	if o == nil {
		return dominio.RespuestaTerminal{
			Estado:   dominio.TerminalCancelado,
			OrdenID:  p.OrdenID,
			StatusMP: "expired",
		}, nil
	}
	return t.ver(o), nil
}

// Cancelar solicita cancelar la orden Point (simula 202 con TEST-point-202-).
func (t *TerminalPoint) Cancelar(ctx context.Context, p dominio.PedidoTerminalEstado) (dominio.RespuestaTerminal, error) {
	if err := ctx.Err(); err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.err != nil {
		return dominio.RespuestaTerminal{}, t.err
	}
	if err := validarTokenPoint(p.Token); err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	o := t.ordenes[p.OrdenID]
	if o == nil && p.ClaveIdempotencia != "" {
		if id, ok := t.porClave[p.ClaveIdempotencia]; ok {
			o = t.ordenes[id]
		}
	}
	if o == nil {
		return dominio.RespuestaTerminal{
			Estado:   dominio.TerminalCancelado,
			OrdenID:  p.OrdenID,
			StatusMP: "canceled",
		}, nil
	}
	if t.ver(o).Estado == dominio.TerminalAprobado {
		return dominio.RespuestaTerminal{}, dominio.ErrOrdenMPRechazada
	}
	if strings.HasPrefix(string(p.Token), "TEST-point-202-") {
		o.cancelacionPedida = true
		o.canceladaEn = t.reloj.Ahora()
		return dominio.RespuestaTerminal{
			Estado:               dominio.TerminalPendiente,
			OrdenID:              o.id,
			StatusMP:             "at_terminal",
			CancelacionPendiente: true,
		}, nil
	}
	o.cancelada = true
	return dominio.RespuestaTerminal{
		Estado:   dominio.TerminalCancelado,
		OrdenID:  o.id,
		StatusMP: "canceled",
	}, nil
}

// AlDevolver intercepta los pedidos de devolución: marcar dice si la orden queda «refunded». Solo pruebas.
func (t *TerminalPoint) AlDevolver(f func() (marcar bool, err error)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.alDevolver = f
}

// Devoluciones dice cuántas devoluciones se pidieron, para las pruebas.
func (t *TerminalPoint) Devoluciones() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.devoluciones
}

// Devolver simula la devolución total o parcial de la orden Point.
func (t *TerminalPoint) Devolver(ctx context.Context, p dominio.PedidoTerminalDevolucion) (dominio.RespuestaTerminal, error) {
	if err := ctx.Err(); err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.err != nil {
		return dominio.RespuestaTerminal{}, t.err
	}
	if err := validarTokenPoint(p.Token); err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	t.devoluciones++
	marcar, errDev := true, error(nil)
	if t.alDevolver != nil {
		marcar, errDev = t.alDevolver()
	}
	if o := t.ordenes[p.OrdenID]; o != nil && marcar {
		o.devuelta = true
	}
	if errDev != nil {
		return dominio.RespuestaTerminal{}, errDev
	}
	return dominio.RespuestaTerminal{
		Estado:   dominio.TerminalDevuelto,
		OrdenID:  p.OrdenID,
		StatusMP: "refunded",
	}, nil
}
