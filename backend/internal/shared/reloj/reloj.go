// Package reloj es el puerto de la hora del sistema (RNF-15: UTC).
package reloj

import (
	"sync"
	"time"
)

// Reloj da la hora actual, siempre en UTC.
type Reloj interface {
	Ahora() time.Time
}

// Sistema es el reloj real.
type Sistema struct{}

// Ahora devuelve la hora del sistema en UTC.
func (Sistema) Ahora() time.Time { return time.Now().UTC() }

// Falso es un reloj para pruebas: no avanza solo. Es seguro para usar desde
// varias goroutines.
type Falso struct {
	mu    sync.Mutex
	ahora time.Time
}

// NuevoFalso devuelve un reloj falso parado en inicio.
func NuevoFalso(inicio time.Time) *Falso { return &Falso{ahora: inicio.UTC()} }

// Ahora devuelve la hora fijada, en UTC.
func (f *Falso) Ahora() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ahora
}

// Avanzar mueve el reloj d hacia adelante.
func (f *Falso) Avanzar(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ahora = f.ahora.Add(d)
}
