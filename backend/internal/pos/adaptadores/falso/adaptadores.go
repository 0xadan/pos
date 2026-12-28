// Package falso provee dobles de prueba programables (con simulación de fallas)
// para los puertos VerificadorTurno y Catalogo de pos/servicio.
package falso

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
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

// MasUsadosPrevistos simula la lista previa a abrir el turno: la que se fijó con FijarMasUsados.
func (t *Turno) MasUsadosPrevistos(context.Context, db.Ejecutor) ([]servicio.MasUsadoTurno, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]servicio.MasUsadoTurno(nil), t.masUsados...), nil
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

// PacksDeProducto lista los códigos registrados como pack con precio y esas unidades.
func (c *Catalogo) PacksDeProducto(_ context.Context, _ db.Ejecutor, id, unidadesPorPack int64) ([]dominio.PackTicket, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.falla != nil {
		return nil, c.falla
	}
	var packs []dominio.PackTicket
	for codigo, p := range c.porCodigo {
		if p.ProductoID == id && p.UnidadesPorPack == unidadesPorPack && p.PrecioPackCentavos != nil {
			packs = append(packs, dominio.PackTicket{Codigo: codigo, PrecioCentavos: *p.PrecioPackCentavos})
		}
	}
	slices.SortFunc(packs, func(a, b dominio.PackTicket) int { return strings.Compare(a.Codigo, b.Codigo) })
	return packs, nil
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

// NombreGrupo: el catálogo falso no tiene grupos de precio.
func (c *Catalogo) NombreGrupo(context.Context, db.Ejecutor, int64) (string, error) { return "", nil }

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

type saldoVentaFalso struct {
	clienteID, ventaID int64
}

// Clientes es un puerto Clientes falso programable en memoria.
type Clientes struct {
	mu       sync.Mutex
	clientes map[int64]clienteFalso
	saldos   map[saldoVentaFalso]dinero.Centavos
	falla    error
}

var _ servicio.Clientes = (*Clientes)(nil)

// NuevoClientes arma un puerto Clientes falso vacío.
func NuevoClientes() *Clientes {
	return &Clientes{clientes: map[int64]clienteFalso{}, saldos: map[saldoVentaFalso]dinero.Centavos{}}
}

// FijarSaldoHastaVenta programa el saldo que devuelve SaldoHastaVenta para ese cliente y venta.
func (c *Clientes) FijarSaldoHastaVenta(clienteID, ventaID int64, saldo dinero.Centavos) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.saldos[saldoVentaFalso{clienteID, ventaID}] = saldo
}

// SaldoHastaVenta devuelve el saldo programado (false si no hay).
func (c *Clientes) SaldoHastaVenta(_ context.Context, _ db.Ejecutor, clienteID, ventaID int64) (dinero.Centavos, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.falla != nil {
		return 0, false, c.falla
	}
	s, ok := c.saldos[saldoVentaFalso{clienteID, ventaID}]
	return s, ok, nil
}

// FijarCliente registra un cliente y su estado activo en el doble.
func (c *Clientes) FijarCliente(cli dominio.ClienteVenta, activo bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clientes[cli.ID] = clienteFalso{cliente: cli, activo: activo}
}

// FallarCon programa una falla para las próximas llamadas a ObtenerCliente y SaldoHastaVenta.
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

// RegistradorCobros es un doble programable de servicio.RegistradorCobros.
type RegistradorCobros struct {
	mu        sync.Mutex
	siguiente int64
	falla     error
}

var _ servicio.RegistradorCobros = (*RegistradorCobros)(nil)

// NuevoRegistradorCobros arma un registrador de cobros falso.
func NuevoRegistradorCobros() *RegistradorCobros {
	return &RegistradorCobros{siguiente: 1}
}

// FallarCon programa una falla para las próximas llamadas a RegistrarCobroVenta.
func (r *RegistradorCobros) FallarCon(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.falla = err
}

// RegistrarCobroVenta simula la persistencia de pagos en memoria.
func (r *RegistradorCobros) RegistrarCobroVenta(_ context.Context, _ db.Ejecutor, pedido servicio.RegistroCobroVenta) ([]servicio.PagoRegistrado, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.falla != nil {
		return nil, r.falla
	}
	ahora := time.Now().UTC().Truncate(time.Millisecond)
	out := make([]servicio.PagoRegistrado, 0, len(pedido.Tramos))
	for _, tr := range pedido.Tramos {
		var vuelto dinero.Centavos
		if tr.Medio == dominio.MedioEfectivo && tr.EfectivoRecibidoCentavos != nil {
			vuelto = *tr.EfectivoRecibidoCentavos - tr.MontoCentavos
		}
		var aut *int64
		if tr.Medio == dominio.MedioFiado && pedido.AutorizadoPor != nil {
			v := *pedido.AutorizadoPor
			aut = &v
		}
		id := r.siguiente
		r.siguiente++
		out = append(out, servicio.PagoRegistrado{
			ID:             id,
			VentaID:        pedido.VentaID,
			TurnoID:        pedido.TurnoID,
			Medio:          tr.Medio,
			MontoCentavos:  tr.MontoCentavos,
			VueltoCentavos: vuelto,
			Estado:         "APROBADO",
			AutorizadoPor:  aut,
			CreatedAt:      ahora,
		})
	}
	return out, nil
}

// VerificadorPIN es un doble programable de servicio.VerificadorPIN.
type VerificadorPIN struct {
	mu        sync.Mutex
	duenoID   int64
	pinValido string
	llamadas  int
	falla     error

	verificado bool
}

var _ servicio.VerificadorPIN = (*VerificadorPIN)(nil)

// NuevoVerificadorPIN arma un verificador de PIN falso.
func NuevoVerificadorPIN(duenoID int64, pinValido string) *VerificadorPIN {
	return &VerificadorPIN{duenoID: duenoID, pinValido: pinValido}
}

// FallarCon programa una falla fija para VerificarDueno.
func (v *VerificadorPIN) FallarCon(err error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.falla = err
}

// Llamadas devuelve cuántas veces se invocó VerificarDueno.
func (v *VerificadorPIN) Llamadas() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.llamadas
}

// DuenoVerificado: el falso nunca exime del PIN, salvo que se programe.
func (v *VerificadorPIN) DuenoVerificado(context.Context) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.verificado
}

// MarcarVerificado programa si el Dueño figura verificado.
func (v *VerificadorPIN) MarcarVerificado(b bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.verificado = b
}

// VerificarDueno valida el formato y el PIN contra pinValido.
func (v *VerificadorPIN) VerificarDueno(_ context.Context, _ string, _, _ int64, pin registro.Secreto) (int64, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.llamadas++
	if v.falla != nil {
		return 0, v.falla
	}
	s := string(pin)
	if len(s) < 4 || len(s) > 8 {
		return 0, dominio.ErrPINFormato
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, dominio.ErrPINFormato
		}
	}
	if s != v.pinValido {
		return 0, dominio.ErrPINIncorrecto
	}
	return v.duenoID, nil
}

// EventoPublicado registra un evento entregado a PublicadorOutbox falso.
type EventoPublicado struct {
	Tipo    string
	Payload any
}

// PublicadorOutbox es un doble programable de servicio.PublicadorOutbox.
type PublicadorOutbox struct {
	mu          sync.Mutex
	siguiente   int64
	publicados  []EventoPublicado
	despertares int
	falla       error
}

var _ servicio.PublicadorOutbox = (*PublicadorOutbox)(nil)

// NuevoPublicadorOutbox arma un publicador de outbox falso.
func NuevoPublicadorOutbox() *PublicadorOutbox {
	return &PublicadorOutbox{siguiente: 1}
}

// FallarCon programa una falla para Publicar.
func (o *PublicadorOutbox) FallarCon(err error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.falla = err
}

// Publicar registra el evento publicado en memoria o devuelve falla.
func (o *PublicadorOutbox) Publicar(_ context.Context, _ db.Ejecutor, tipo string, payload any) (int64, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.falla != nil {
		return 0, o.falla
	}
	id := o.siguiente
	o.siguiente++
	o.publicados = append(o.publicados, EventoPublicado{Tipo: tipo, Payload: payload})
	return id, nil
}

// Despertar contabiliza un despertar del worker tras el commit.
func (o *PublicadorOutbox) Despertar() {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.despertares++
}

// Publicados devuelve una copia de los eventos publicados.
func (o *PublicadorOutbox) Publicados() []EventoPublicado {
	o.mu.Lock()
	defer o.mu.Unlock()
	out := make([]EventoPublicado, len(o.publicados))
	copy(out, o.publicados)
	return out
}

// Despertares devuelve cuántas veces se llamó Despertar.
func (o *PublicadorOutbox) Despertares() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.despertares
}

// RegistradorDevoluciones es un doble programable de servicio.RegistradorDevoluciones.
type RegistradorDevoluciones struct {
	mu          sync.Mutex
	disponibles map[int64]map[dominio.MedioPago]dinero.Centavos
	pagos       map[int64][]servicio.PagoRegistrado
	registradas []servicio.RegistroDevolucion
	falla       error
}

var _ servicio.RegistradorDevoluciones = (*RegistradorDevoluciones)(nil)

// NuevoRegistradorDevoluciones arma un registrador de devoluciones falso.
func NuevoRegistradorDevoluciones() *RegistradorDevoluciones {
	return &RegistradorDevoluciones{
		disponibles: map[int64]map[dominio.MedioPago]dinero.Centavos{},
		pagos:       map[int64][]servicio.PagoRegistrado{},
	}
}

// FallarCon programa una falla para las operaciones de devolución.
func (r *RegistradorDevoluciones) FallarCon(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.falla = err
}

// FijarDisponible programa el disponible por medio para una venta.
func (r *RegistradorDevoluciones) FijarDisponible(ventaID int64, disp map[dominio.MedioPago]dinero.Centavos) {
	r.mu.Lock()
	defer r.mu.Unlock()
	copia := make(map[dominio.MedioPago]dinero.Centavos, len(disp))
	for k, v := range disp {
		copia[k] = v
	}
	r.disponibles[ventaID] = copia
}

// RegistrarDevolucion simula la persistencia contable de la devolución en memoria.
func (r *RegistradorDevoluciones) RegistrarDevolucion(_ context.Context, _ db.Ejecutor, pedido servicio.RegistroDevolucion) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.falla != nil {
		return r.falla
	}
	r.registradas = append(r.registradas, pedido)
	if pedido.VentaID != nil {
		disp := r.disponibles[*pedido.VentaID]
		for _, tr := range pedido.Tramos {
			if disp != nil {
				disp[tr.Medio] -= tr.MontoCentavos
			}
		}
	}
	return nil
}

// DisponiblePorMedioDeVenta devuelve los montos programados para la venta.
func (r *RegistradorDevoluciones) DisponiblePorMedioDeVenta(_ context.Context, _ db.Ejecutor, ventaID int64) (map[dominio.MedioPago]dinero.Centavos, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.falla != nil {
		return nil, r.falla
	}
	src := r.disponibles[ventaID]
	out := make(map[dominio.MedioPago]dinero.Centavos, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out, nil
}

// ListarPagosDeVenta devuelve los pagos programados para la venta.
func (r *RegistradorDevoluciones) ListarPagosDeVenta(_ context.Context, _ db.Ejecutor, ventaID int64) ([]servicio.PagoRegistrado, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.falla != nil {
		return nil, r.falla
	}
	src := r.pagos[ventaID]
	out := make([]servicio.PagoRegistrado, len(src))
	copy(out, src)
	return out, nil
}
