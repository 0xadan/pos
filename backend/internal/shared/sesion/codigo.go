package sesion

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"

	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

// Código de un solo uso para vincular un celular (RF-23, CP-103).
const (
	vigenciaCodigo  = 10 * time.Minute
	erroresDeCodigo = 5 // al quinto se anula
)

// ErrCodigoInvalido: no hay código, está mal, venció, ya se usó o se anuló. No se distingue.
var ErrCodigoInvalido = errors.New("código inválido")

// CodigoVigente es un código recién pedido.
type CodigoVigente struct {
	Codigo  registro.Secreto
	VenceEn time.Time
}

// Codigos guarda en memoria el único código vigente: reiniciar el servidor lo anula.
type Codigos struct {
	reloj reloj.Reloj

	mu      sync.Mutex
	vigente CodigoVigente // Codigo vacío = no hay
	errores int
	anulado bool // por errores, hasta pedir otro o anular a mano
}

// NuevosCodigos arranca sin ningún código.
func NuevosCodigos(r reloj.Reloj) *Codigos { return &Codigos{reloj: r} }

// Nuevo pide un código de 6 números; reemplaza al anterior.
func (c *Codigos) Nuevo() CodigoVigente {
	// rand.Int con rand.Reader no devuelve error: si la fuente falla, el proceso se corta.
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		panic(fmt.Sprintf("generar el código de vinculación: %v", err))
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.vigente = CodigoVigente{
		Codigo:  registro.Secreto(fmt.Sprintf("%06d", n.Int64())),
		VenceEn: c.reloj.Ahora().Add(vigenciaCodigo),
	}
	c.errores = 0
	c.anulado = false
	return c.vigente
}

// AnuladoPorErrores dice si el quinto error anuló el último código.
func (c *Codigos) AnuladoPorErrores() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.anulado
}

// VenceEn dice hasta cuándo sirve el código vigente; false si no hay ninguno que sirva.
func (c *Codigos) VenceEn() (time.Time, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.sirve() {
		return time.Time{}, false
	}
	return c.vigente.VenceEn, true
}

// Anular descarta el código, haya o no.
func (c *Codigos) Anular() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.vigente = CodigoVigente{}
	c.anulado = false
}

// Usar ejecuta alta si el código es el vigente y lo gasta solo si alta no falla. El candado se mantiene durante el alta:
// dos pedidos a la vez con un código dan un alta sola. Si el código no sirve, no llama a alta.
func (c *Codigos) Usar(codigo registro.Secreto, alta func() error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.sirve() {
		return ErrCodigoInvalido
	}
	if subtle.ConstantTimeCompare([]byte(codigo), []byte(c.vigente.Codigo)) != 1 {
		c.errores++
		if c.errores >= erroresDeCodigo {
			c.vigente = CodigoVigente{}
			c.anulado = true
		}
		return ErrCodigoInvalido
	}
	if err := alta(); err != nil {
		return err
	}
	c.vigente = CodigoVigente{}
	return nil
}

// sirve: con c.mu tomado.
func (c *Codigos) sirve() bool {
	return c.vigente.Codigo != "" && c.reloj.Ahora().Before(c.vigente.VenceEn)
}
