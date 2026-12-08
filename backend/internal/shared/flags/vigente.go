package flags

import "sync/atomic"

// Vigente guarda los flags que se pueden cambiar en caliente (RF-47). Los
// slices de Features no se modifican después de Fijar.
type Vigente struct {
	p atomic.Pointer[Features]
}

// NuevoVigente arranca con f.
func NuevoVigente(f Features) *Vigente {
	v := &Vigente{}
	v.Fijar(f)
	return v
}

// Actual devuelve los flags vigentes.
func (v *Vigente) Actual() Features { return *v.p.Load() }

// Fijar reemplaza los flags vigentes.
func (v *Vigente) Fijar(f Features) { v.p.Store(&f) }
