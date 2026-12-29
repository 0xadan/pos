package servicio

import (
	"sync"
	"time"
)

const (
	esperaMinimaMP    = 2 * time.Second
	esperaMaximaMP    = 120 * time.Second
	limiteHastaManual = 60 * time.Second
)

var escalonLimiteMP = [...]time.Duration{4 * time.Second, 8 * time.Second, 16 * time.Second, 30 * time.Second}

type estadoLimiteCuenta struct {
	desde    time.Time
	seguidos int
	proxima  time.Time
}

// ControlLimiteMP coordina la espera ante 429 de Mercado Pago (ADR 0031) y el
// candado por cuenta entre el poller de cobros recibidos y el poller QR.
type ControlLimiteMP struct {
	mu      sync.Mutex
	cuentas map[int64]*estadoLimiteCuenta
	// mudas son las cuentas en las que la comprobación previa a facturar no obtuvo respuesta. Aparte de la espera ante 429:
	// un corte al comprobar un cobro viejo no frena el cobro de la caja.
	mudas map[int64]*estadoLimiteCuenta
	locks map[int64]*sync.Mutex
}

// NuevoControlLimiteMP crea el coordinador compartido de límites y locks por cuenta MP.
func NuevoControlLimiteMP() *ControlLimiteMP {
	return &ControlLimiteMP{
		cuentas: map[int64]*estadoLimiteCuenta{},
		mudas:   map[int64]*estadoLimiteCuenta{},
		locks:   map[int64]*sync.Mutex{},
	}
}

func (c *ControlLimiteMP) estadoCuenta(id int64) *estadoLimiteCuenta {
	st := c.cuentas[id]
	if st == nil {
		st = &estadoLimiteCuenta{}
		c.cuentas[id] = st
	}
	return st
}

// LockCuenta devuelve el mutex exclusivo de la cuenta para serializar llamadas a MP.
func (c *ControlLimiteMP) LockCuenta(cuentaID int64) *sync.Mutex {
	c.mu.Lock()
	defer c.mu.Unlock()
	m := c.locks[cuentaID]
	if m == nil {
		m = &sync.Mutex{}
		c.locks[cuentaID] = m
	}
	return m
}

// Estado informa si la cuenta está en racha 429, hasta cuándo espera y si superó los 60 s (Manual).
func (c *ControlLimiteMP) Estado(cuentaID int64, ahora time.Time) (limitado bool, hasta time.Time, manual bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	st := c.cuentas[cuentaID]
	if st == nil || st.desde.IsZero() {
		return false, time.Time{}, false
	}
	st.corregir(ahora)
	return true, st.proxima, ahora.Sub(st.desde) >= limiteHastaManual
}

// corregir trae a ahora lo que se anotó con la hora de la PC adelantada (RNF-15).
func (st *estadoLimiteCuenta) corregir(ahora time.Time) {
	if st.desde.After(ahora) {
		st.desde = ahora
	}
	if st.proxima.Sub(ahora) > esperaMaximaMP {
		st.proxima = ahora
	}
}

// esperando dice si todavía no llegó la próxima hora permitida. Una más lejana que la espera máxima se calculó con la hora
// de la PC adelantada (RNF-15): no frena.
func esperando(proxima, ahora time.Time) bool {
	return ahora.Before(proxima) && proxima.Sub(ahora) <= esperaMaximaMP
}

// PuedeConsultar indica si la cuenta puede salir a la red ahora o debe esperar por un 429.
func (c *ControlLimiteMP) PuedeConsultar(cuentaID int64, ahora time.Time) (hasta time.Time, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	st := c.cuentas[cuentaID]
	if st == nil || st.desde.IsZero() || !esperando(st.proxima, ahora) {
		return time.Time{}, true
	}
	return st.proxima, false
}

// Registrar429 anota un 429 para la cuenta y devuelve la próxima hora permitida y si cambió.
func (c *ControlLimiteMP) Registrar429(cuentaID int64, ahora time.Time, retryAfter time.Duration) (hasta time.Time, cambio bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	st := c.estadoCuenta(cuentaID)
	eraActiva := !st.desde.IsZero()
	if !eraActiva {
		st.desde = ahora
	}
	st.corregir(ahora)
	antes := st.proxima
	st.seguidos++
	var esp time.Duration
	if retryAfter > 0 {
		esp = min(max(retryAfter, esperaMinimaMP), esperaMaximaMP)
	} else {
		esp = escalonLimiteMP[min(st.seguidos, len(escalonLimiteMP))-1]
	}
	st.proxima = ahora.Add(esp)
	return st.proxima, !eraActiva || !st.proxima.Equal(antes)
}

// RegistrarExito limpia la racha 429 de la cuenta y devuelve true si estaba limitada.
func (c *ControlLimiteMP) RegistrarExito(cuentaID int64) (salio bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	st := c.cuentas[cuentaID]
	if st == nil || st.desde.IsZero() {
		return false
	}
	*st = estadoLimiteCuenta{}
	return true
}

// escalonSinRespuesta es la espera creciente cuando Mercado Pago no contesta una comprobación.
var escalonSinRespuesta = [...]time.Duration{4 * time.Second, 8 * time.Second, 16 * time.Second, 30 * time.Second, time.Minute, 2 * time.Minute}

// PuedeComprobar indica si la cuenta puede volver a intentar la comprobación previa a facturar.
func (c *ControlLimiteMP) PuedeComprobar(cuentaID int64, ahora time.Time) (hasta time.Time, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	st := c.mudas[cuentaID]
	if st == nil || !esperando(st.proxima, ahora) {
		return time.Time{}, true
	}
	return st.proxima, false
}

// RegistrarSinRespuesta alarga la espera de la cuenta y la devuelve.
func (c *ControlLimiteMP) RegistrarSinRespuesta(cuentaID int64, ahora time.Time) time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	st := c.mudas[cuentaID]
	if st == nil {
		st = &estadoLimiteCuenta{}
		c.mudas[cuentaID] = st
	}
	espera := escalonSinRespuesta[min(st.seguidos, len(escalonSinRespuesta)-1)]
	st.seguidos++
	st.proxima = ahora.Add(espera)
	return espera
}

// RegistrarRespuesta borra la espera de la cuenta.
func (c *ControlLimiteMP) RegistrarRespuesta(cuentaID int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.mudas, cuentaID)
}
