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
	mu        sync.Mutex
	turnoID   int64
	masUsados []servicio.MasUsadoTurno
	falla     error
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

// FijarMasUsados configura la lista simulada de Más usados del turno.
func (t *Turno) FijarMasUsados(lista ...servicio.MasUsadoTurno) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.masUsados = append([]servicio.MasUsadoTurno(nil), lista...)
}

// FallarCon hace que ExigirTurnoAbierto y MasUsadosDeTurno devuelvan err (nil vuelve a la normalidad).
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

// MasUsadosDeTurno simula la lectura de Más usados del turno abierto.
func (t *Turno) MasUsadosDeTurno(_ context.Context, _ db.Ejecutor, turnoID int64) ([]servicio.MasUsadoTurno, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.falla != nil {
		return nil, t.falla
	}
	if t.turnoID <= 0 || t.turnoID != turnoID {
		return nil, dominio.ErrSinTurno
	}
	out := make([]servicio.MasUsadoTurno, len(t.masUsados))
	copy(out, t.masUsados)
	return out, nil
}

// Catalogo es un puerto Catalogo falso programable en memoria.
type Catalogo struct {
	mu        sync.Mutex
	porCodigo map[string]dominio.ProductoTicket
	porRef    map[string]dominio.ProductoTicket
	porGen    map[string]dominio.ProductoTicket
	porPLU    map[int64]dominio.ProductoTicket
	porID     map[int64]dominio.ProductoTicket
	panel     map[int64]dominio.ProductoPanel
	busqueda  dominio.ResultadoBusqueda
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
		porPLU:    map[int64]dominio.ProductoTicket{},
		porID:     map[int64]dominio.ProductoTicket{},
		panel:     map[int64]dominio.ProductoPanel{},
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
	if p.ProductoID > 0 {
		c.porID[p.ProductoID] = p
	}
}

// AgregarReferencia registra un producto para búsqueda por referencia.
func (c *Catalogo) AgregarReferencia(ref string, p dominio.ProductoTicket) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.porRef[ref] = p
	if p.ProductoID > 0 {
		c.porID[p.ProductoID] = p
	}
}

// AgregarGenerico registra un producto para búsqueda por genérico.
func (c *Catalogo) AgregarGenerico(codigo string, p dominio.ProductoTicket) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.porGen[codigo] = p
	if p.ProductoID > 0 {
		c.porID[p.ProductoID] = p
	}
}

// AgregarPesable registra un producto para búsqueda por PLU e ID.
func (c *Catalogo) AgregarPesable(plu int64, p dominio.ProductoTicket) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.porPLU[plu] = p
	if p.ProductoID > 0 {
		c.porID[p.ProductoID] = p
	}
}

// AgregarProductoPanel registra un producto en el panel lateral falso.
func (c *Catalogo) AgregarProductoPanel(p dominio.ProductoPanel) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.panel[p.ProductoID] = p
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

// BuscarActivoPorPLU busca en memoria por PLU.
func (c *Catalogo) BuscarActivoPorPLU(_ context.Context, _ db.Ejecutor, plu int64) (dominio.ProductoTicket, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.falla != nil {
		return dominio.ProductoTicket{}, false, c.falla
	}
	p, ok := c.porPLU[plu]
	return p, ok, nil
}

// BuscarActivoPorID busca en memoria por ID.
func (c *Catalogo) BuscarActivoPorID(_ context.Context, _ db.Ejecutor, id int64) (dominio.ProductoTicket, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.falla != nil {
		return dominio.ProductoTicket{}, false, c.falla
	}
	p, ok := c.porID[id]
	return p, ok, nil
}

// ListarProductosPanel lista los genéricos y pesables activos del catálogo falso.
func (c *Catalogo) ListarProductosPanel(_ context.Context, _ db.Ejecutor) ([]dominio.ProductoPanel, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.falla != nil {
		return nil, c.falla
	}
	out := make([]dominio.ProductoPanel, 0, len(c.panel))
	for _, p := range c.panel {
		if p.Activo && (p.Tipo == "PRECIO_LIBRE" || p.Tipo == "PESABLE") {
			out = append(out, p)
		}
	}
	return out, nil
}

// LeerProductosPanelPorIDs devuelve las fichas de panel para los IDs solicitados.
func (c *Catalogo) LeerProductosPanelPorIDs(_ context.Context, _ db.Ejecutor, ids []int64) ([]dominio.ProductoPanel, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.falla != nil {
		return nil, c.falla
	}
	out := make([]dominio.ProductoPanel, 0, len(ids))
	for _, id := range ids {
		if p, ok := c.panel[id]; ok {
			out = append(out, p)
		}
	}
	return out, nil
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
	prod := dominio.ProductoTicket{
		ProductoID:          id,
		RubroID:             1,
		Nombre:              d.Nombre,
		Tipo:                "NORMAL",
		PrecioVentaCentavos: &precio,
		CostoCentavos:       d.CostoCentavos,
		CostoReal:           d.CostoCentavos > 0,
		UnidadesPorPack:     1,
	}
	c.porCodigo[d.Codigo] = prod
	c.porID[id] = prod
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

// FijarBusqueda programa lo que devuelve BuscarProductos.
func (c *Catalogo) FijarBusqueda(r dominio.ResultadoBusqueda) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.busqueda = dominio.ResultadoBusqueda{Filas: append([]dominio.FilaBusqueda{}, r.Filas...), HayMas: r.HayMas}
}

// BuscarProductos devuelve el resultado programado con FijarBusqueda (vacío por defecto).
func (c *Catalogo) BuscarProductos(_ context.Context, _ db.Ejecutor, _ dominio.FiltroBusqueda) (dominio.ResultadoBusqueda, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.falla != nil {
		return dominio.ResultadoBusqueda{}, c.falla
	}
	return dominio.ResultadoBusqueda{Filas: append([]dominio.FilaBusqueda{}, c.busqueda.Filas...), HayMas: c.busqueda.HayMas}, nil
}

type clienteFalso struct {
	cliente dominio.ClienteVenta
	activo  bool
}

// Clientes es un puerto Clientes falso programable en memoria.
type Clientes struct {
	mu       sync.Mutex
	clientes map[int64]clienteFalso
	falla    error
}

var _ servicio.Clientes = (*Clientes)(nil)

// NuevoClientes arma un puerto Clientes falso vacío.
func NuevoClientes() *Clientes {
	return &Clientes{clientes: map[int64]clienteFalso{}}
}

// FijarCliente registra un cliente y su estado activo en el doble.
func (c *Clientes) FijarCliente(cli dominio.ClienteVenta, activo bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clientes[cli.ID] = clienteFalso{cliente: cli, activo: activo}
}

// FallarCon programa una falla para las próximas llamadas a ObtenerCliente.
func (c *Clientes) FallarCon(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.falla = err
}

// ObtenerCliente devuelve el cliente programado o ErrClienteNoExiste.
func (c *Clientes) ObtenerCliente(_ context.Context, _ db.Ejecutor, clienteID int64) (dominio.ClienteVenta, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.falla != nil {
		return dominio.ClienteVenta{}, false, c.falla
	}
	f, ok := c.clientes[clienteID]
	if !ok {
		return dominio.ClienteVenta{}, false, dominio.ErrClienteNoExiste
	}
	return f.cliente, f.activo, nil
}
