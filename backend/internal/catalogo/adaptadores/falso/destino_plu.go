package falso

import (
	"bytes"
	"context"
	"io/fs"
	"sync"
	"time"
)

// DestinoPLU es el falso del destino del archivo de PLU (nunca toca el disco).
// Solo cuenta una escritura (y devuelve cambiado) si el contenido cambió.
type DestinoPLU struct {
	mu         sync.Mutex
	ruta       string
	contenido  []byte
	escrituras int
	falla      error
}

// NuevoDestinoPLU arma el falso vacío.
func NuevoDestinoPLU() *DestinoPLU { return &DestinoPLU{} }

// Escribir guarda ruta y contenido.
func (d *DestinoPLU) Escribir(_ context.Context, ruta string, contenido []byte) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.falla != nil {
		return false, d.falla
	}
	d.ruta = ruta
	if d.escrituras > 0 && bytes.Equal(d.contenido, contenido) {
		return false, nil
	}
	d.contenido = append([]byte(nil), contenido...)
	d.escrituras++
	return true, nil
}

// Leer devuelve lo último escrito (con fecha cero); fs.ErrNotExist si no se escribió nada.
func (d *DestinoPLU) Leer(context.Context, string) ([]byte, time.Time, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.escrituras == 0 {
		return nil, time.Time{}, fs.ErrNotExist
	}
	return append([]byte(nil), d.contenido...), time.Time{}, nil
}

// FallarCon hace que Escribir devuelva err; nil lo vuelve a la normalidad.
func (d *DestinoPLU) FallarCon(err error) {
	d.mu.Lock()
	d.falla = err
	d.mu.Unlock()
}

// Contenido devuelve lo último escrito.
func (d *DestinoPLU) Contenido() []byte {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]byte(nil), d.contenido...)
}

// Ruta devuelve la última ruta escrita.
func (d *DestinoPLU) Ruta() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.ruta
}

// Escrituras cuenta las escrituras con contenido distinto.
func (d *DestinoPLU) Escrituras() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.escrituras
}
