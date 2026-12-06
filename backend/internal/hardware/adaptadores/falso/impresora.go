// Package falso es la FakeImpresora (CLAUDE.md "Hardware"): nunca toca la
// impresora real. Guarda cada envío en memoria y, con ruta, lo agrega a un
// archivo (en make dev, <POS_DIR_DATOS>/impresora-falsa.bin).
package falso

import (
	"context"
	"fmt"
	"os"
	"sync"

	"pos/backend/internal/hardware/servicio"
)

// Impresora es la impresora falsa, con fallas programables en cola.
type Impresora struct {
	mu       sync.Mutex
	ruta     string
	envios   [][]byte
	fallas   []error
	intentos int
}

var _ servicio.Impresora = (*Impresora)(nil)

// NuevaImpresora arma la impresora falsa. ruta "" = solo memoria; si no, el
// archivo se crea (0600) en el primer envío que sale y después se agrega.
func NuevaImpresora(ruta string) *Impresora {
	return &Impresora{ruta: ruta}
}

// FallarProximos encola fallas: cada Enviar consume una (nil = éxito).
func (i *Impresora) FallarProximos(errs ...error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.fallas = append(i.fallas, errs...)
}

// Enviar guarda una copia de datos; con una falla en cola, no escribe nada.
func (i *Impresora) Enviar(_ context.Context, datos []byte) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.intentos++
	if len(i.fallas) > 0 {
		err := i.fallas[0]
		i.fallas = i.fallas[1:]
		if err != nil {
			return err
		}
	}
	if i.ruta != "" {
		f, err := os.OpenFile(i.ruta, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
		if err != nil {
			return fmt.Errorf("%w: impresora falsa: %w", servicio.ErrNoEnviado, err)
		}
		_, errEsc := f.Write(datos)
		errCerrar := f.Close()
		if errEsc != nil || errCerrar != nil {
			return fmt.Errorf("%w: impresora falsa: %w", servicio.ErrIncierto, firstErr(errEsc, errCerrar))
		}
	}
	i.envios = append(i.envios, append([]byte(nil), datos...))
	return nil
}

func firstErr(a, b error) error {
	if a != nil {
		return a
	}
	return b
}

// Envios devuelve copias de los envíos que salieron, en orden.
func (i *Impresora) Envios() [][]byte {
	i.mu.Lock()
	defer i.mu.Unlock()
	out := make([][]byte, len(i.envios))
	for k, e := range i.envios {
		out[k] = append([]byte(nil), e...)
	}
	return out
}

// Intentos es la cantidad de llamadas a Enviar, con o sin falla.
func (i *Impresora) Intentos() int {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.intentos
}
