// Package falso provee dobles de prueba programables (con simulación de fallas)
// para los puertos VerificadorTurno y Catalogo de pos/servicio.
package falso

import (
	"context"
	"sync"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Turno es un VerificadorTurno falso programable.
type Turno struct {
	mu      sync.Mutex
	turnoID int64
	falla   error
}

var _ servicio.VerificadorTurno = (*Turno)(nil)

// NuevoTurno arma un verificador falso con el turno abierto indicado (<= 0 = sin turno).
func NuevoTurno(turnoID int64) *Turno {
	return &Turno{turnoID: turnoID}
}

// FijarTurno cambia el turno simulado (<= 0 simula turno cerrado).
func (t *Turno) FijarTurno(turnoID int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.turnoID = turnoID
}

// FallarCon hace que ExigirTurnoAbierto devuelva err (nil vuelve a la normalidad).
func (t *Turno) FallarCon(err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.falla = err
}

// ExigirTurnoAbierto simula la verificación del turno abierto.
func (t *Turno) ExigirTurnoAbierto(context.Context, db.Ejecutor) (int64, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.falla != nil {
		return 0, t.falla
	}
	if t.turnoID <= 0 {
		return 0, dominio.ErrSinTurno
	}
	return t.turnoID, nil
}

// Catalogo es un puerto Catalogo falso programable en memoria.
type Catalogo struct {
	mu        sync.Mutex
	porCodigo map[string]dominio.ProductoTicket
	porRef    map[string]dominio.ProductoTicket
	porGen    map[string]dominio.ProductoTicket
	siguiente int64
	falla     error
}

var _ servicio.Catalogo = (*Catalogo)(nil)

// NuevoCatalogo arma un catálogo falso vacío.
func NuevoCatalogo() *Catalogo {
	return &Catalogo{
		porCodigo: map[string]dominio.ProductoTicket{},
		porRef:    map[string]dominio.ProductoTicket{},
		porGen:    map[string]dominio.ProductoTicket{},
		siguiente: 1000,
	}
}

// FallarCon programa una falla en todas las operaciones del catálogo falso.
func (c *Catalogo) FallarCon(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.falla = err
}

// AgregarCodigoBarra registra un producto para búsqueda por código de barras.
func (c *Catalogo) AgregarCodigoBarra(codigo string, p dominio.ProductoTicket) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.porCodigo[codigo] = p
}

// AgregarReferencia registra un producto para búsqueda por referencia.
func (c *Catalogo) AgregarReferencia(ref string, p dominio.ProductoTicket) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.porRef[ref] = p
}

// AgregarGenerico registra un producto para búsqueda por genérico.
func (c *Catalogo) AgregarGenerico(codigo string, p dominio.ProductoTicket) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.porGen[codigo] = p
}

// BuscarActivoPorCodigoBarra busca en memoria por código de barras.
func (c *Catalogo) BuscarActivoPorCodigoBarra(_ context.Context, _ db.Ejecutor, codigo string) (dominio.ProductoTicket, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.falla != nil {
		return dominio.ProductoTicket{}, false, c.falla
	}
	p, ok := c.porCodigo[codigo]
	return p, ok, nil
}

// BuscarActivoPorReferencia busca en memoria por referencia.
func (c *Catalogo) BuscarActivoPorReferencia(_ context.Context, _ db.Ejecutor, ref string) (dominio.ProductoTicket, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.falla != nil {
		return dominio.ProductoTicket{}, false, c.falla
	}
	p, ok := c.porRef[ref]
	return p, ok, nil
}

// BuscarActivoPorGenerico busca en memoria por código genérico.
func (c *Catalogo) BuscarActivoPorGenerico(_ context.Context, _ db.Ejecutor, codigo string) (dominio.ProductoTicket, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.falla != nil {
		return dominio.ProductoTicket{}, false, c.falla
	}
	p, ok := c.porGen[codigo]
	return p, ok, nil
}

// CrearProductoConCodigoTx crea en memoria el producto rápido y lo registra por código.
func (c *Catalogo) CrearProductoConCodigoTx(_ context.Context, _ db.Ejecutor, d servicio.AltaProductoRapido) (servicio.ProductoRapidoCreado, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.falla != nil {
		return servicio.ProductoRapidoCreado{}, c.falla
	}
	if _, existe := c.porCodigo[d.Codigo]; existe {
		return servicio.ProductoRapidoCreado{}, dominio.ErrCodigoBarraRepetido
	}
	c.siguiente++
	id := c.siguiente
	precio := d.PrecioVentaCentavos
	c.porCodigo[d.Codigo] = dominio.ProductoTicket{
		ProductoID:          id,
		RubroID:             1,
		Nombre:              d.Nombre,
		Tipo:                "NORMAL",
		PrecioVentaCentavos: &precio,
		CostoCentavos:       d.CostoCentavos,
		CostoReal:           d.CostoCentavos > 0,
		UnidadesPorPack:     1,
	}
	return servicio.ProductoRapidoCreado{
		ID:                  id,
		RubroID:             1,
		Nombre:              d.Nombre,
		Marca:               d.Marca,
		CategoriaID:         d.CategoriaID,
		PrecioVentaCentavos: dinero.Centavos(d.PrecioVentaCentavos),
		CostoCentavos:       d.CostoCentavos,
		CostoReal:           d.CostoCentavos > 0,
		Codigo:              d.Codigo,
	}, nil
}
