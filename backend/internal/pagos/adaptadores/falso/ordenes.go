package falso

import (
	"context"
	"strings"
	"sync"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

const demoraPagoQR = 10 * time.Second

type ordenFalsa struct {
	pedido    dominio.PedidoOrdenQR
	creada    time.Time
	vence     bool // nunca paga
	cancelada bool
	devuelta  bool
}

// OrdenesMP simula el QR sin red, según el prefijo del token: "TEST-qr-vence-"
// nunca paga, "TEST-qr-caido-" no responde, otro "TEST-" paga a los 10 s. Sin
// "TEST-" se rechaza. "TEST-qr-limite-" responde 429 sin Retry-After y
// "TEST-qr-limite5-" 429 con 5 s. Los ID salen de la clave: no se repiten al reiniciar.
type OrdenesMP struct {
	mu       sync.Mutex
	reloj    reloj.Reloj
	ordenes  map[string]*ordenFalsa
	llamadas map[string]int
	// momento de cada ConsultarOrden por token. Solo para pruebas (T-PC2-08): también cuenta las
	// consultas rechazadas por 429 u otro error, porque se registra antes de validar el token.
	consultas map[string][]time.Time
}

// NuevasOrdenesMP crea el adaptador falso.
func NuevasOrdenesMP(r reloj.Reloj) *OrdenesMP {
	return &OrdenesMP{reloj: r, ordenes: map[string]*ordenFalsa{}, llamadas: map[string]int{}, consultas: map[string][]time.Time{}}
}

func validarTokenOrdenes(token registro.Secreto) error {
	switch t := string(token); {
	case strings.HasPrefix(t, "TEST-qr-limite5-"):
		return &dominio.LimiteMP{Espera: 5 * time.Second}
	case strings.HasPrefix(t, "TEST-qr-limite-"):
		return &dominio.LimiteMP{}
	case strings.HasPrefix(t, "TEST-qr-caido-"):
		return dominio.ErrMPSinConexion
	case !strings.HasPrefix(t, "TEST-"):
		return dominio.ErrMPTokenRechazado
	}
	return nil
}

// entrar cuenta la llamada (también la limitada) y valida el token. Con f.mu tomado.
func (f *OrdenesMP) entrar(token registro.Secreto) error {
	f.llamadas[string(token)]++
	return validarTokenOrdenes(token)
}

// Llamadas devuelve cuántos pedidos recibió ese token, para las pruebas.
func (f *OrdenesMP) Llamadas(token registro.Secreto) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.llamadas[string(token)]
}

func (f *OrdenesMP) ver(id string) dominio.OrdenMP {
	o, ok := f.ordenes[id]
	if !ok { // se perdió al reiniciar el falso
		return dominio.OrdenMP{ID: id, Status: "expired"}
	}
	r := dominio.OrdenMP{ID: id, ReferenciaExterna: o.pedido.ReferenciaExterna, Status: "created", Monto: o.pedido.Monto}
	pasado := f.reloj.Ahora().Sub(o.creada)
	switch {
	case o.cancelada:
		r.Status = "canceled"
	case !o.vence && pasado >= demoraPagoQR:
		r.Status, r.PagoID = "processed", "PAY"+strings.TrimPrefix(id, "ORD")
	case pasado >= o.pedido.Vencimiento:
		r.Status = "expired"
	}
	if o.devuelta {
		r.Status = "refunded"
	}
	return r
}

// CrearOrdenQR devuelve la misma orden ante la misma clave.
func (f *OrdenesMP) CrearOrdenQR(_ context.Context, token registro.Secreto, p dominio.PedidoOrdenQR) (dominio.OrdenMP, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.entrar(token); err != nil {
		return dominio.OrdenMP{}, err
	}
	id := "ORD" + strings.ReplaceAll(p.ClaveIdempotencia, "-", "")
	if o, ok := f.ordenes[id]; ok {
		if o.pedido != p {
			return dominio.OrdenMP{}, dominio.ErrOrdenMPClaveUsada
		}
	} else {
		f.ordenes[id] = &ordenFalsa{pedido: p, creada: f.reloj.Ahora(), vence: strings.HasPrefix(string(token), "TEST-qr-vence-")}
	}
	return f.ver(id), nil
}

// ConsultasDe devuelve el momento (según el reloj) de cada consulta de ese token, para las pruebas.
func (f *OrdenesMP) ConsultasDe(token registro.Secreto) []time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]time.Time(nil), f.consultas[string(token)]...)
}

// ConsultarOrden devuelve el estado según el reloj.
func (f *OrdenesMP) ConsultarOrden(_ context.Context, token registro.Secreto, id string) (dominio.OrdenMP, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.consultas[string(token)] = append(f.consultas[string(token)], f.reloj.Ahora())
	if err := f.entrar(token); err != nil {
		return dominio.OrdenMP{}, err
	}
	return f.ver(id), nil
}

// CancelarOrden solo cancela una orden pendiente.
func (f *OrdenesMP) CancelarOrden(_ context.Context, token registro.Secreto, id, _ string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.entrar(token); err != nil {
		return err
	}
	switch f.ver(id).Status {
	case "created":
		f.ordenes[id].cancelada = true
		return nil
	case "canceled":
		return dominio.ErrOrdenMPYaCancelada
	}
	return dominio.ErrOrdenMPRechazada
}

// DevolverOrden marca la orden como devuelta.
func (f *OrdenesMP) DevolverOrden(_ context.Context, token registro.Secreto, id, _ string) error {
	if err := f.entrar(token); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	o, ok := f.ordenes[id]
	if !ok {
		return dominio.ErrOrdenMPRechazada
	}
	o.devuelta = true
	return nil
}
