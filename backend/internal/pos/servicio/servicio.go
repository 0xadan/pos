// Package servicio implementa los casos de uso de la caja (ticket en curso,
// escaneo RN-20, agrupación RF-60, borrado auditado RN-21 y alta rápida CP-02).
// Depende solo de pos/dominio, shared y puertos propios (RNF-07, RNF-08).
package servicio

import (
	"context"
	"errors"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
)

// AccionItemBorrado audita cada uso de Supr sobre un ítem del ticket (RN-21, sin PIN).
const AccionItemBorrado = "ITEM_BORRADO"

// Acciones devuelve el catálogo de acciones de auditoría del módulo pos.
func Acciones() []string { return []string{AccionItemBorrado} }

const entidadItemVenta = "item_venta"

// ErrSinDispositivo: el pedido HTTP no pasó por el middleware de sesión (error de armado, 500).
var ErrSinDispositivo = errors.New("pos: pedido sin dispositivo de sesión")

// MasUsadoTurno es la referencia de un producto en Más usados fijada al abrir turno (RF-63).
type MasUsadoTurno struct {
	Posicion   int
	ProductoID int64
	Activo     bool
}

// VerificadorTurno verifica que exista un turno de caja ABIERTO (RF-20, ADR 0011)
// y lee los Más usados fijados en su apertura (RF-63).
type VerificadorTurno interface {
	ExigirTurnoAbierto(ctx context.Context, q db.Ejecutor) (int64, error)
	MasUsadosDeTurno(ctx context.Context, q db.Ejecutor, turnoID int64) ([]MasUsadoTurno, error)
}

// AltaProductoRapido son los datos mínimos para dar de alta un producto desde caja (CP-02).
type AltaProductoRapido struct {
	Codigo              string
	Nombre              string
	PrecioVentaCentavos dinero.Centavos
	CategoriaID         int64
	Marca               *string
	CostoCentavos       dinero.Centavos
}

// ProductoRapidoCreado es el producto y código recién creados en el catálogo.
type ProductoRapidoCreado struct {
	ID                  int64
	RubroID             int64
	Nombre              string
	Marca               *string
	CategoriaID         int64
	PrecioVentaCentavos dinero.Centavos
	CostoCentavos       dinero.Centavos
	CostoReal           bool
	Codigo              string
}

// Catalogo es el puerto de lectura y alta mínima de productos para caja.
type Catalogo interface {
	BuscarActivoPorCodigoBarra(ctx context.Context, q db.Ejecutor, codigo string) (dominio.ProductoTicket, bool, error)
	BuscarActivoPorReferencia(ctx context.Context, q db.Ejecutor, ref string) (dominio.ProductoTicket, bool, error)
	BuscarActivoPorGenerico(ctx context.Context, q db.Ejecutor, codigo string) (dominio.ProductoTicket, bool, error)
	BuscarActivoPorPLU(ctx context.Context, q db.Ejecutor, plu int64) (dominio.ProductoTicket, bool, error)
	BuscarActivoPorID(ctx context.Context, q db.Ejecutor, id int64) (dominio.ProductoTicket, bool, error)
	ListarProductosPanel(ctx context.Context, q db.Ejecutor) ([]dominio.ProductoPanel, error)
	LeerProductosPanelPorIDs(ctx context.Context, q db.Ejecutor, ids []int64) ([]dominio.ProductoPanel, error)
	CrearProductoConCodigoTx(ctx context.Context, tx db.Ejecutor, d AltaProductoRapido) (ProductoRapidoCreado, error)
	// BuscarProductos busca por texto (A, M, B) solo entre activos (RF-01).
	BuscarProductos(ctx context.Context, q db.Ejecutor, f dominio.FiltroBusqueda) (dominio.ResultadoBusqueda, error)
}

// Clientes es el puerto de consulta de clientes y saldos vigentes para caja.
type Clientes interface {
	ObtenerCliente(ctx context.Context, q db.Ejecutor, clienteID int64) (dominio.ClienteVenta, bool, error)
}

// Repositorio es el puerto de persistencia de venta e item_venta.
type Repositorio interface {
	DuenoConPIN(ctx context.Context, q db.Ejecutor) (int64, error)
	LeerEnCurso(ctx context.Context, q db.Ejecutor, dispositivoID int64) (*dominio.Venta, error)
	LeerPorID(ctx context.Context, q db.Ejecutor, dispositivoID, ventaID int64) (*dominio.Venta, error)
	ListarPausadas(ctx context.Context, q db.Ejecutor, dispositivoID int64) ([]dominio.Venta, error)
	ContarPausadas(ctx context.Context, q db.Ejecutor, dispositivoID int64) (int, error)
	SiguienteNumeroTicket(ctx context.Context, q db.Ejecutor) (int64, error)
	InsertarVenta(ctx context.Context, tx db.Ejecutor, v dominio.Venta) (int64, error)
	ActualizarTotalesVenta(ctx context.Context, tx db.Ejecutor, v dominio.Venta) error
	ActualizarEstadoVenta(ctx context.Context, tx db.Ejecutor, v dominio.Venta, estadoEsperado dominio.EstadoVenta) error
	ActualizarClienteVenta(ctx context.Context, tx db.Ejecutor, ventaID int64, clienteID *int64) error
	InsertarItem(ctx context.Context, tx db.Ejecutor, item dominio.ItemVenta) (int64, error)
	ActualizarCantidadItem(ctx context.Context, tx db.Ejecutor, item dominio.ItemVenta) error
}

// Servicio orquesta los casos de uso de venta en caja.
type Servicio struct {
	base            *db.Base
	repo            Repositorio
	turno           VerificadorTurno
	cat             Catalogo
	clientes        Clientes
	reloj           reloj.Reloj
	aud             *auditoria.Servicio
	agruparEscaneos bool
	fiadoEnabled    bool
}

// Nuevo arma el servicio pos con sus puertos e interruptor de agrupación (10.5).
// Mantiene compatibilidad con pruebas previas usando fiadoEnabled = true y
// detectando si turno implementa Clientes.
func Nuevo(b *db.Base, repo Repositorio, turno VerificadorTurno, cat Catalogo, r reloj.Reloj, aud *auditoria.Servicio, agruparEscaneos bool) *Servicio {
	clientes, _ := turno.(Clientes)
	return NuevoConClientes(b, repo, turno, cat, clientes, r, aud, agruparEscaneos, true)
}

// NuevoConClientes arma el servicio pos con puerto Clientes y flag fiado_enabled explícitos.
func NuevoConClientes(b *db.Base, repo Repositorio, turno VerificadorTurno, cat Catalogo, clientes Clientes,
	r reloj.Reloj, aud *auditoria.Servicio, agruparEscaneos, fiadoEnabled bool) *Servicio {
	return &Servicio{
		base:            b,
		repo:            repo,
		turno:           turno,
		cat:             cat,
		clientes:        clientes,
		reloj:           r,
		aud:             aud,
		agruparEscaneos: agruparEscaneos,
		fiadoEnabled:    fiadoEnabled,
	}
}

func (s *Servicio) ahora() time.Time {
	return s.reloj.Ahora().UTC().Truncate(time.Millisecond)
}

func dispositivoDe(ctx context.Context) (sesion.Dispositivo, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return sesion.Dispositivo{}, ErrSinDispositivo
	}
	return disp, nil
}
