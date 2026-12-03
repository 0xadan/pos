// Package falso tiene adaptadores falsos de contabilidad para pruebas y
// desarrollo: VentasRecientes programable, con fallas y registro de llamadas.
package falso

import (
	"context"
	"slices"
	"sync"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/db"
)

// Llamada es una consulta recibida: la ventana [Desde, Hasta).
type Llamada struct{ Desde, Hasta time.Time }

// Ventas es un VentasRecientes falso, seguro entre goroutines.
type Ventas struct {
	mu       sync.Mutex
	filas    []dominio.VentaProducto
	falla    error
	llamadas []Llamada
}

var _ servicio.VentasRecientes = (*Ventas)(nil)

// NuevoVentas arma el falso con estas filas.
func NuevoVentas(filas ...dominio.VentaProducto) *Ventas {
	return &Ventas{filas: slices.Clone(filas)}
}

// Fijar reemplaza las filas.
func (v *Ventas) Fijar(filas ...dominio.VentaProducto) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.filas = slices.Clone(filas)
}

// FallarCon hace que las próximas Listar devuelvan err (nil vuelve a andar).
func (v *Ventas) FallarCon(err error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.falla = err
}

// Llamadas devuelve una copia de las consultas recibidas.
func (v *Ventas) Llamadas() []Llamada {
	v.mu.Lock()
	defer v.mu.Unlock()
	return slices.Clone(v.llamadas)
}

// Listar registra la llamada y devuelve las filas con Fecha en [desde, hasta).
func (v *Ventas) Listar(_ context.Context, _ db.Ejecutor, desde, hasta time.Time) ([]dominio.VentaProducto, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.llamadas = append(v.llamadas, Llamada{Desde: desde, Hasta: hasta})
	if v.falla != nil {
		return nil, v.falla
	}
	var out []dominio.VentaProducto
	for _, f := range v.filas {
		if !f.Fecha.Before(desde) && f.Fecha.Before(hasta) {
			out = append(out, f)
		}
	}
	return out, nil
}
