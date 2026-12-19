// Package falso tiene adaptadores falsos del catálogo para desarrollo y
// pruebas (nunca salen a la red).
package falso

import (
	"context"
	"sync"

	"pos/backend/internal/catalogo/dominio"
)

// EAN fijos del falso (fixture de 01b-api-ean.md, con dígito verificador).
const (
	EANEncontrado   = "7790000000010" // Galletitas de agua, Marca Ejemplo, 300 g
	EANNoEncontrado = "7790000000997"
	EANSinConexion  = "7790000000508"
)

// Foto y ficha del producto fijo del falso. El dominio .invalid no existe
// (RFC 2606): nada sale a la red, la foto la arma DescargadorFoto.
const (
	FotoEncontrado  = "https://fotos.falso.invalid/" + EANEncontrado + ".png"
	FichaEncontrado = "https://fichas.falso.invalid/producto/" + EANEncontrado
)

// Modo del falso.
type Modo int

// Modos: normal (mapa fijo), sin conexión o no encontrado para todo, y
// apagado (POS_EAN=apagado: siempre sin conexión).
const (
	ModoNormal Modo = iota
	ModoSinConexion
	ModoNoEncontrado
	ModoApagado
)

// ConsultorEAN es el falso del puerto servicio.ConsultorEAN.
type ConsultorEAN struct {
	mu       sync.Mutex
	modo     Modo
	mapa     map[string]dominio.ResultadoEAN
	llamadas int
}

// NuevoConsultorEAN arma el falso con el mapa fijo.
func NuevoConsultorEAN(m Modo) *ConsultorEAN {
	return &ConsultorEAN{modo: m, mapa: map[string]dominio.ResultadoEAN{
		EANEncontrado: {Codigo: EANEncontrado, Nombre: "Galletitas de agua", NombreES: "Galletitas de agua",
			Marca: "Marca Ejemplo", Cantidad: "300 g", FotoURL: FotoEncontrado, FichaURL: FichaEncontrado},
	}}
}

// Fuente es el nombre que queda en CACHE_EAN.
func (*ConsultorEAN) Fuente() string { return "falso" }

// FijarModo cambia el modo.
func (c *ConsultorEAN) FijarModo(m Modo) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.modo = m
}

// Agregar suma (o reemplaza) un producto en el mapa.
func (c *ConsultorEAN) Agregar(r dominio.ResultadoEAN) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mapa[r.Codigo] = r
}

// Llamadas cuenta las consultas recibidas (en modo apagado no cuenta: no hay consulta).
func (c *ConsultorEAN) Llamadas() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.llamadas
}

// Consultar responde según el modo y el mapa.
func (c *ConsultorEAN) Consultar(_ context.Context, ean string) (dominio.ResultadoEAN, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch c.modo {
	case ModoApagado:
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	case ModoSinConexion:
		c.llamadas++
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	case ModoNoEncontrado:
		c.llamadas++
		return dominio.ResultadoEAN{}, dominio.ErrEANNoEncontrado
	}
	c.llamadas++
	if ean == EANSinConexion {
		return dominio.ResultadoEAN{}, dominio.ErrEANSinConexion
	}
	r, ok := c.mapa[ean]
	if !ok {
		return dominio.ResultadoEAN{}, dominio.ErrEANNoEncontrado
	}
	return r, nil
}
