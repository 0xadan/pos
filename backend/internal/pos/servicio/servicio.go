// Package servicio implementa los casos de uso de la caja (ticket en curso,
// escaneo RN-20, agrupación RF-60, borrado auditado RN-21 y alta rápida CP-02).
// Depende solo de pos/dominio, shared y puertos propios (RNF-07, RNF-08).
package servicio

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
)

// Acciones de auditoría del módulo pos (RN-21).
const (
	AccionItemBorrado          = "ITEM_BORRADO"
	AccionItemRestaurado       = "ITEM_RESTAURADO"
	AccionTicketCancelado      = "TICKET_CANCELADO"
	AccionTicketRecuperado     = "TICKET_RECUPERADO"
	AccionFiadoSobreLimite     = "FIADO_SOBRE_LIMITE"
	AccionTicketReimpreso      = "TICKET_REIMPRESO"
	AccionDescuentoManual      = dominio.AuditoriaDescuentoManual
	AccionRecargoManual        = "RECARGO_MANUAL"
	AccionDevolucionRegistrada = dominio.AuditoriaDevolucionRegistrada
	AccionCajonAbierto         = dominio.AuditoriaCajonAbierto
	AccionCobroDigitalManual   = "COBRO_DIGITAL_MANUAL"
	AccionCobroPointManual     = "COBRO_POINT_MANUAL"
	AccionCobroQRPasadoManual  = "COBRO_QR_PASADO_MANUAL"
	AccionCuotasDistintas      = "CUOTAS_DISTINTAS"
	AccionPagoQRSinVenta       = "PAGO_QR_SIN_VENTA"
	AccionPagoQRNoCoincide     = "PAGO_QR_NO_COINCIDE"
	AccionCobroQRSinConfirmar  = "COBRO_QR_SIN_CONFIRMAR"
	AccionVinculoCobroFallido  = "VINCULO_COBRO_FALLIDO"
	AccionRubroConfirmado      = "RUBRO_CONFIRMADO"
	// AccionCobroOtraTransferencia: había un cobro por transferencia igual y se dijo que es otra (RN-03). Con PIN solo si esa
	// transferencia es candidata de otro pago que espera al Dueño.
	AccionCobroOtraTransferencia = "COBRO_OTRA_TRANSFERENCIA"
)

// Acciones devuelve el catálogo de acciones de auditoría del módulo pos.
func Acciones() []string {
	return []string{
		AccionItemBorrado,
		AccionItemRestaurado,
		AccionPartesDevueltas,
		AccionParteDevueltaAMano,
		AccionParteNoSalio,
		AccionTicketCancelado,
		AccionTicketRecuperado,
		AccionFiadoSobreLimite,
		AccionTicketReimpreso,
		AccionDescuentoManual,
		AccionRecargoManual,
		AccionDevolucionRegistrada,
		AccionCajonAbierto,
		AccionCobroDigitalManual,
		AccionCobroPointManual,
		AccionCobroQRPasadoManual,
		AccionCuotasDistintas,
		AccionPagoQRSinVenta,
		AccionPagoQRNoCoincide,
		AccionCobroQRSinConfirmar,
		AccionVinculoCobroFallido,
		AccionRubroConfirmado,
		AccionCobroOtraTransferencia,
		AccionVentasContingenciaPasadas,
	}
}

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
	// MasUsadosPrevistos es la lista que se fijaría si se abriera el turno ahora (caja sin turno).
	MasUsadosPrevistos(ctx context.Context, q db.Ejecutor) ([]MasUsadoTurno, error)
}

// AltaProductoRapido son los datos mínimos para dar de alta un producto desde caja (CP-02).
type AltaProductoRapido struct {
	Codigo              string
	Nombre              string
	PrecioVentaCentavos dinero.Centavos
	CategoriaID         int64
	Marca               *string
	CostoCentavos       dinero.Centavos
	// IVAPB es el IVA a sumarle al costo (0 = ya incluido, RF-92); GrupoPrecioID suma el producto a un grupo
	// (RF-93). Solo el Dueño.
	IVAPB               dinero.PuntosBasicos
	GrupoPrecioID       *int64
	ConfirmarDiferencia bool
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
	// PacksDeProducto lista los códigos con precio de pack y esas unidades, en
	// orden de código (para el «+» de una línea de pack, RF-34).
	PacksDeProducto(ctx context.Context, q db.Ejecutor, id, unidadesPorPack int64) ([]dominio.PackTicket, error)
	ListarProductosPanel(ctx context.Context, q db.Ejecutor) ([]dominio.ProductoPanel, error)
	LeerProductosPanelPorIDs(ctx context.Context, q db.Ejecutor, ids []int64) ([]dominio.ProductoPanel, error)
	// NombreGrupo es el grupo de precio del producto ("" = sin grupo, RF-93).
	NombreGrupo(ctx context.Context, q db.Ejecutor, productoID int64) (string, error)
	CrearProductoConCodigoTx(ctx context.Context, tx db.Ejecutor, d AltaProductoRapido) (ProductoRapidoCreado, error)
	// BuscarProductos busca por texto (A, M, B) solo entre activos (RF-01).
	BuscarProductos(ctx context.Context, q db.Ejecutor, f dominio.FiltroBusqueda) (dominio.ResultadoBusqueda, error)
}

// Clientes es el puerto de consulta de clientes y saldos vigentes para caja.
type Clientes interface {
	ObtenerCliente(ctx context.Context, q db.Ejecutor, clienteID int64) (dominio.ClienteVenta, bool, error)
	// SaldoHastaVenta es el saldo del cliente hasta el cargo de esa venta,
	// inclusive (ticket del fiado, 11.1); false si la venta no tiene cargo suyo.
	SaldoHastaVenta(ctx context.Context, q db.Ejecutor, clienteID, ventaID int64) (dinero.Centavos, bool, error)
}

// RegistroCobroVenta describe los datos necesarios para persistir pagos y cargo CC en la tx de cobro.
type RegistroCobroVenta struct {
	VentaID            int64
	TurnoID            int64
	UsuarioID          int64
	ClienteID          *int64
	TotalFinalCentavos dinero.Centavos
	Tramos             []dominio.TramoCobro
	AutorizadoPor      *int64
	// Integrados son los tramos que cobró Mercado Pago (vacío en un cobro manual).
	Integrados []CobroIntegrado
	// FacturarManual (tecla C): el cargo de fiado nace facturado, porque la factura C lo cubre (T-PC3-04, dec. 4).
	FacturarManual bool
	// VendidaEn, solo en una venta sin sistema: la fecha del cargo del fiado (RN-28.4).
	VendidaEn *time.Time
}

// CobroIntegrado vincula el PAGO del tramo con su intento y su pago externo (RN-12).
type CobroIntegrado struct {
	Tramo     int // posición en Tramos
	IntentoID int64
	IDExterno string
	// ComisionReal es la comisión que informó MP del pago externo (RN-26); nil si no llegó.
	ComisionReal *dinero.Centavos
}

// PagoRegistrado representa un pago de venta ya guardado en la base.
type PagoRegistrado struct {
	ID             int64
	VentaID        int64
	TurnoID        int64
	CuentaCobroID  *int64
	Medio          dominio.MedioPago
	MontoCentavos  dinero.Centavos
	VueltoCentavos dinero.Centavos
	Estado         string
	AutorizadoPor  *int64
	MarcaTarjeta   *string
	Ultimos4       *string
	Cuotas         *int
	Lote           *string
	Cupon          *string
	CreatedAt      time.Time
}

// PedidoTerminalTarjeta contiene los datos para cobrar con tarjeta en la terminal.
type PedidoTerminalTarjeta struct {
	ClaveIdempotencia string
	CuentaCobroID     int64
	TerminalID        *string
	MontoCentavos     dinero.Centavos
	MarcaTarjeta      string
	Ultimos4          *string
	Cuotas            int
	Lote              string
	Cupon             string
}

// RespuestaTerminalTarjeta describe el resultado devuelto por la terminal.
type RespuestaTerminalTarjeta struct {
	Aprobado bool
	Mensaje  string
}

// Pagos es el puerto de consulta de cuentas de cobro y terminal de tarjeta.
type Pagos interface {
	ObtenerCuenta(ctx context.Context, q db.Ejecutor, id int64) (dominio.CuentaCobro, bool, error)
	CobrarTarjeta(ctx context.Context, p PedidoTerminalTarjeta) (RespuestaTerminalTarjeta, error)
	// TransferenciasParecidas son los cobros por transferencia de esa cuenta y monto anotados desde esa hora (RN-03);
	// con sinUnir, solo los anotados a mano que no se sabe qué transferencia son.
	TransferenciasParecidas(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, desde time.Time, sinUnir bool) ([]dominio.TransferenciaParecida, error)
	// EsperaEleccion dice si ese pago externo es candidato de un pago a mano cuya factura espera que elija el Dueño.
	EsperaEleccion(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error)
}

// RegistradorCobros es el puerto de persistencia de pagos de venta y cargos en CC.
type RegistradorCobros interface {
	RegistrarCobroVenta(ctx context.Context, tx db.Ejecutor, pedido RegistroCobroVenta) ([]PagoRegistrado, error)
}

// TipoDevolucion distingue el origen de una devolución en el registro (ADR 0020).
type TipoDevolucion string

const (
	DevolucionVenta  TipoDevolucion = "VENTA"
	DevolucionSena   TipoDevolucion = "SENA"
	DevolucionEnvase TipoDevolucion = "ENVASE"
)

// Devolucion representa una fila de la tabla devolucion (7.2, RF-33, RF-35).
type Devolucion struct {
	ID            int64
	VentaID       *int64
	Tipo          TipoDevolucion
	UsuarioID     int64
	AutorizadoPor *int64
	Motivo        string
	Total         bool
	MontoCentavos dinero.Centavos
	FechaHora     time.Time
	CreatedAt     time.Time
	// ClaveSolicitud identifica el envío (ADR 0084); solo se escribe en el alta.
	ClaveSolicitud *string
}

// DevolucionGuardada es una devolución con lo que hace falta para saber si un envío la repite.
type DevolucionGuardada struct {
	Devolucion
	Items  map[int64]dinero.Milesimas            // por ítem de venta
	Medios map[dominio.MedioPago]dinero.Centavos // FIADO es lo que no salió por otro medio
}

// VentaResumen resume una venta cerrada para consulta y devolución (Alt+T).
type VentaResumen struct {
	ID                 int64
	NumeroTicket       int64
	TurnoID            int64
	DispositivoID      int64
	ClienteID          *int64
	ClienteNombre      *string
	FechaHora          time.Time
	TotalFinalCentavos dinero.Centavos
	DevueltoCentavos   dinero.Centavos
	RemanenteCentavos  dinero.Centavos
	Estado             dominio.EstadoVenta
	// T-DIS-04: medios de los pagos aprobados (orden de la caja) y facturación resumida.
	Medios  []dominio.MedioPago
	Fiscal  dominio.ConteoFiscalVenta
	Factura dominio.EstadoFacturaVenta
}

// FiltroVentas acota el listado de ventas: [Desde, Hasta) (nil = sin límite),
// número de ticket y total exacto opcionales (AND). T-DIS-04.
type FiltroVentas struct {
	Desde, Hasta  *time.Time
	NumeroTicket  *int64
	TotalCentavos *dinero.Centavos
	Medio         dominio.MedioPago // vacío = todos (RF-47)
	ClienteID     *int64
	Limite        int
}

// RegistroDevolucion contiene los datos necesarios para persistir pagos negativos
// y ajustes de CC en la transacción de una devolución.
type RegistroDevolucion struct {
	DevolucionID  int64
	VentaID       *int64
	UsuarioID     int64
	ClienteID     *int64
	AutorizadoPor *int64
	Motivo        string
	Tramos        []dominio.TramoDevolucion
}

// RegistradorDevoluciones es el puerto de persistencia contable de devoluciones.
type RegistradorDevoluciones interface {
	RegistrarDevolucion(ctx context.Context, tx db.Ejecutor, pedido RegistroDevolucion) error
	DisponiblePorMedioDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (map[dominio.MedioPago]dinero.Centavos, error)
	ListarPagosDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) ([]PagoRegistrado, error)
}

// VerificadorPIN es el puerto de autorización por PIN del Dueño (RN-21).
type VerificadorPIN interface {
	VerificarDueno(ctx context.Context, accion string, operadorID, dispositivoID int64, pin registro.Secreto) (int64, error)
	// DuenoVerificado dice si el Dueño entró con su PIN en este dispositivo y
	// por eso ninguna acción de RN-21 le pide el PIN de nuevo (RF-32).
	DuenoVerificado(ctx context.Context) bool
}

// PublicadorOutbox es el puerto de publicación transaccional de eventos posteriores.
type PublicadorOutbox interface {
	Publicar(ctx context.Context, tx db.Ejecutor, tipo string, payload any) (int64, error)
	Despertar()
}

// Repositorio es el puerto de persistencia de venta e item_venta.
type Repositorio interface {
	RepositorioContingencia
	// CelularDeVenta dice si la venta es de un celular (aunque esté dado de baja) y cómo se llama.
	CelularDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (nombre string, es bool, err error)
	// PedidosDeImpresion dice si el ticket de la venta ya se pidió alguna vez y cuál es su pedido de facturación (0 si
	// no tiene).
	PedidosDeImpresion(ctx context.Context, q db.Ejecutor, ventaID int64) (pedido bool, facturacionID int64, err error)
	DuenoConPIN(ctx context.Context, q db.Ejecutor) (int64, error)
	LeerEnCurso(ctx context.Context, q db.Ejecutor, dispositivoID int64) (*dominio.Venta, error)
	LeerPorID(ctx context.Context, q db.Ejecutor, dispositivoID, ventaID int64) (*dominio.Venta, error)
	// LeerEsperandoPago devuelve la venta con un cobro abierto, o nil.
	LeerEsperandoPago(ctx context.Context, q db.Ejecutor, dispositivoID int64) (*dominio.Venta, error)
	ListarPausadas(ctx context.Context, q db.Ejecutor, dispositivoID int64) ([]dominio.Venta, error)
	ContarPausadas(ctx context.Context, q db.Ejecutor, dispositivoID int64) (int, error)
	// ListarClavesPausadas devuelve las ventas en espera de todos los dispositivos (Cierre Z).
	ListarClavesPausadas(ctx context.Context, q db.Ejecutor) ([]ClaveVenta, error)
	SiguienteNumeroTicket(ctx context.Context, q db.Ejecutor) (int64, error)
	InsertarVenta(ctx context.Context, tx db.Ejecutor, v dominio.Venta) (int64, error)
	ActualizarTotalesVenta(ctx context.Context, tx db.Ejecutor, v dominio.Venta) error
	ActualizarTotalesEnCobro(ctx context.Context, tx db.Ejecutor, v dominio.Venta) error
	// Devoluciones de las partes ya cobradas de un cobro mixto (solo agregado; cambian de estado).
	// IntentoConFacturaVigente: la plata del intento ya tiene una factura (como cobro recibido) sin anular.
	IntentoConFacturaVigente(ctx context.Context, q db.Ejecutor, intentoID int64) (bool, error)
	InsertarDevolucionTramo(ctx context.Context, tx db.Ejecutor, d DevolucionTramo) error
	CambiarDevolucionTramo(ctx context.Context, tx db.Ejecutor, id int64, desde, hacia string, en time.Time) (bool, error)
	DevolucionesTramoDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) ([]DevolucionTramo, error)
	DevolucionesTramoSinResolver(ctx context.Context, q db.Ejecutor) ([]DevolucionTramo, error)
	LeerDevolucionTramo(ctx context.Context, q db.Ejecutor, id int64) (DevolucionTramo, bool, error)
	ActualizarEstadoVenta(ctx context.Context, tx db.Ejecutor, v dominio.Venta, estadoEsperado dominio.EstadoVenta) error
	ActualizarClienteVenta(ctx context.Context, tx db.Ejecutor, ventaID int64, clienteID *int64) error
	// ActualizarFacturaVenta enciende o apaga la marca de factura de una venta EnCurso (tecla C).
	ActualizarFacturaVenta(ctx context.Context, tx db.Ejecutor, ventaID int64, facturar bool) error
	// LeerReceptorVenta devuelve el receptor y el tope congelado de la venta (T-PC3-05).
	LeerReceptorVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (ReceptorGuardado, error)
	// GuardarReceptorVenta fija el tope (si tope != nil) y, con escribirReceptor, el receptor (nil lo borra).
	GuardarReceptorVenta(ctx context.Context, tx db.Ejecutor, ventaID int64, escribirReceptor bool, r *ReceptorPedido, tope *int64) error
	// ListarCuentasCobroActivas devuelve (id, cuit) de las cuentas de cobro activas, para la aptitud de rubros (T-PC3-05).
	ListarCuentasCobroActivas(ctx context.Context, q db.Ejecutor) ([]dominio.CuentaCobro, error)
	// LeerDocumentoCliente devuelve el doc_nro del cliente ("" si no tiene).
	LeerDocumentoCliente(ctx context.Context, q db.Ejecutor, clienteID int64) (string, error)
	// ActualizarClienteVentaEsperando cambia el cliente de una venta EsperandoPago con una parte ya cobrada.
	ActualizarClienteVentaEsperando(ctx context.Context, tx db.Ejecutor, ventaID int64, clienteID *int64) error
	// ActualizarNotaVenta guarda o borra (nil) la nota de una venta EnCurso.
	ActualizarNotaVenta(ctx context.Context, tx db.Ejecutor, ventaID int64, nota *string) error
	// ActualizarSenaVenta guarda o borra (nil) la seña de una venta EnCurso o Pausada (RF-02).
	ActualizarSenaVenta(ctx context.Context, tx db.Ejecutor, ventaID int64, sena *string) error
	// UltimoDescarte dice cuándo se descartó desde la espera (false si no se descartó así); VentaRecuperada,
	// la venta nueva que ya salió de ella.
	UltimoDescarte(ctx context.Context, q db.Ejecutor, ventaID int64) (time.Time, bool, error)
	VentaRecuperada(ctx context.Context, q db.Ejecutor, ventaID int64) (int64, bool, error)
	InsertarItem(ctx context.Context, tx db.Ejecutor, item dominio.ItemVenta) (int64, error)
	ActualizarCantidadItem(ctx context.Context, tx db.Ejecutor, item dominio.ItemVenta) error
	// AjustesMontoAnulados son los descuentos por monto que la venta tuvo y hoy están en 0.
	AjustesMontoAnulados(ctx context.Context, q db.Ejecutor, ventaID int64) ([]dominio.ItemVenta, error)
	// DescuentosEnPausa son los descuentos a mano en pausa, también los de una venta que ya no está abierta.
	DescuentosEnPausa(ctx context.Context, q db.Ejecutor, ventaID int64) ([]dominio.ItemVenta, error)
	// HuboDescuentoPorMonto dice si algún renglón quedó marcado para una oferta por monto.
	HuboDescuentoPorMonto(ctx context.Context, q db.Ejecutor) (bool, error)
	// UltimaConfirmada devuelve la última venta Confirmada del dispositivo (de
	// cualquier turno), sin ítems, o nil si no hay (RF-47).
	UltimaConfirmada(ctx context.Context, q db.Ejecutor, dispositivoID int64) (*dominio.Venta, error)
	// VentaParaTicket devuelve una venta con sus ítems activos, el nombre del
	// operador y sus pagos aprobados, o nil si no existe (RF-04, 11.1).
	VentaParaTicket(ctx context.Context, q db.Ejecutor, ventaID int64) (*VentaTicket, error)
	// LeerVentaPorID devuelve cualquier venta por ID con sus ítems activos, o nil si no existe.
	LeerVentaPorID(ctx context.Context, q db.Ejecutor, ventaID int64) (*dominio.Venta, error)
	// ListarVentasEntre lista ventas confirmadas, parcialmente devueltas o
	// anuladas según el filtro, con sus medios y el conteo fiscal (T-DIS-04).
	ListarVentasEntre(ctx context.Context, q db.Ejecutor, f FiltroVentas) ([]VentaResumen, error)
	// VentasInforme lee las ventas de [desde, hasta) con ítems y pagos, y DatosInformeSinVentas las devoluciones de
	// venta y los rubros (RF-64). Las ventas se piden por tramos de días (B-016).
	VentasInforme(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.VentaInforme, error)
	DatosInformeSinVentas(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) (dominio.DatosInforme, error)
	// VentasRentabilidad, DatosRentabilidadSinVentas y ProductosMapa leen lo que necesitan la rentabilidad neta y el
	// mapa (RF-22, RN-26). Las ventas se piden por tramos de días (B-016).
	VentasRentabilidad(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.VentaRentabilidad, error)
	DatosRentabilidadSinVentas(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) (dominio.DatosRentabilidad, error)
	ProductosMapa(ctx context.Context, q db.Ejecutor) ([]dominio.ProductoMapa, error)
	// ProductosPorTicket, VentasDeOferta y DatosRentabilidadVentas alimentan combos sugeridos y el resultado de una oferta (T-PC5-12).
	ProductosPorTicket(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.TicketProductos, error)
	VentasDeOferta(ctx context.Context, q db.Ejecutor, ofertaID int64) ([]int64, error)
	// UnidadesPorTicketDeOferta son las unidades que llevó con la oferta cada venta confirmada que la tiene.
	UnidadesPorTicketDeOferta(ctx context.Context, q db.Ejecutor, ofertaID int64) ([]int64, error)
	DatosRentabilidadVentas(ctx context.Context, q db.Ejecutor, ids []int64) (dominio.DatosRentabilidad, error)
	// VendidoPorOferta, VentasConOfertas y VendidoDeProducto alimentan la lista y el simulador de ofertas (T-NUE-32).
	VendidoPorOferta(ctx context.Context, q db.Ejecutor) (map[int64]dinero.Milesimas, error)
	VentasConOfertas(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) (map[int64][]int64, error)
	VendidoDeProducto(ctx context.Context, q db.Ejecutor, productoID int64, desde, hasta time.Time) (dinero.Milesimas, error)
	// ResumenPorMonto y UltimaVentaDeMonto alimentan «Cómo le fue» y el ejemplo de la oferta por monto (RF-14).
	ResumenPorMonto(ctx context.Context, q db.Ejecutor, ofertaID int64, minimo dinero.Centavos, periodos []Periodo) (ResumenPorMonto, error)
	UltimaVentaDeMonto(ctx context.Context, q db.Ejecutor, minimo dinero.Centavos) (int64, bool, error)
	// VendidoEnOferta y VendidoDeProductos separan unidades de gramos para la oferta por categoría (RN-31).
	VendidoEnOferta(ctx context.Context, q db.Ejecutor, ofertaID int64) (unidades, gramos dinero.Milesimas, err error)
	VendidoDeProductos(ctx context.Context, q db.Ejecutor, productoIDs []int64, desde, hasta time.Time) (map[int64]dinero.Milesimas, error)
	// EventosControl lee de LOG_AUDITORIA los cajones sin venta, las devoluciones
	// y los descuentos de [desde, hasta), con nombres de usuario y autorizante (RF-76).
	EventosControl(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.FilaAuditoriaControl, error)
	// InsertarDevolucionItems guarda las líneas de una devolución (solo agregado).
	InsertarDevolucionItems(ctx context.Context, tx db.Ejecutor, devolucionID int64, items []dominio.ItemADevolver, creado time.Time) error
	// ActualizarDevueltoItem actualiza devuelto_milesimas de un ítem (antes de anular la venta).
	ActualizarDevueltoItem(ctx context.Context, tx db.Ejecutor, ventaID, itemID int64, devueltoMilesimas dinero.Milesimas) error
	// DevueltoPorItem es el importe devuelto hasta ahora de cada renglón de la venta.
	DevueltoPorItem(ctx context.Context, q db.Ejecutor, ventaID int64) (map[int64]dinero.Centavos, error)
	// DevolucionPorClave devuelve la devolución registrada con esa clave de solicitud, o nil.
	DevolucionPorClave(ctx context.Context, q db.Ejecutor, clave string) (*DevolucionGuardada, error)
	// InsertarDevolucion inserta una fila en devolucion (solo agregado) y devuelve su id.
	InsertarDevolucion(ctx context.Context, tx db.Ejecutor, d Devolucion) (int64, error)
	// ListarDevolucionesDeVenta devuelve las devoluciones de una venta en orden de creación.
	ListarDevolucionesDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) ([]Devolucion, error)
}

// VentaTicket es lo que se lee de la base para imprimir el ticket no fiscal.
type VentaTicket struct {
	Venta    dominio.Venta
	Operador string
	Pagos    []PagoRegistrado
}

// Servicio orquesta los casos de uso de venta en caja.
type Servicio struct {
	recargos        atomic.Pointer[dominio.TablaRecargos] // RF-53: tabla cuotas → recargo del Dueño
	base            *db.Base
	repo            Repositorio
	turno           VerificadorTurno
	cat             Catalogo
	clientes        Clientes
	cobros          RegistradorCobros
	devoluciones    RegistradorDevoluciones
	pagos           Pagos
	sinSistema      CobrosSinSistema // RN-28: los cobros recibidos de las ventas sin sistema
	arranque        time.Time        // cuándo se prendió el sistema (RN-28.9); cero: no se sabe
	stock           Stock            // RF-19: nil = no mueve stock
	pin             VerificadorPIN
	outbox          PublicadorOutbox
	reloj           reloj.Reloj
	aud             *auditoria.Servicio
	agruparEscaneos func() bool // se leen en cada uso: rigen al instante (propuesta 0149)
	fiadoEnabled    func() bool
	quitados        quitados // «Deshacer» del último renglón quitado
	// T-PC4-01: formato de la etiqueta de la balanza (nil = no se interpreta).
	muBalanza      sync.RWMutex
	formatoBalanza *dominio.FormatoBalanza
	// muImpresion protege los dos siguientes, que cambian en caliente (RF-47).
	muImpresion      sync.RWMutex
	impresionModo    string
	impresionDefault string

	// T-PC3-04: CUIT aptos para la factura C y clave de la política (vacía = sin facturación automática).
	cuitsFact     CuitsFacturables
	clavePolitica string
	// topeReceptor da el tope de RN-09 vigente (T-PC3-05); nil = sin tope.
	topeReceptor func() dinero.Centavos
	// exigeReceptor es la regla de RN-09 (fiscal/dominio.ExigeIdentificacion); nil con tope > 0 = exige (falla cerrado).
	exigeReceptor func(monto, tope dinero.Centavos) bool

	// T-PC3-06: pertenencia y CAE de los comprobantes de una venta (botón "Imprimir factura").
	comprobantes ComprobantesVenta
	// T-PC5-01: ofertas en la línea de venta (nil = sin ofertas).
	ofertas Ofertas
	// avisoMontoPB es desde qué parte del monto se avisa «Le faltan…» (nil = 90 %).
	avisoMontoPB func() dinero.PuntosBasicos
	// T-PC5-06: comisiones de cobro y umbrales del mapa (RF-22, RN-26).
	comisiones Comisiones
	cfgMapa    dominio.ConfigRentabilidad
	// T-PC3-07: Nota de Crédito por devolución (nil = sin NC).
	notas NotasCredito
	// T-NUE-161: sorteo con cupones (nil = sin sorteos).
	sorteos    Sorteos
	logSorteos *slog.Logger
	// T-DIS-04: impresión del informe de ventas a pedido (nil = sin impresora).
	impInforme ImpresoraInforme

	qr         PagosQR
	configQR   func() ConfigQR
	avisadorQR AvisadorQR
	// visor del cliente (RF-52)
	avisadorVisor AvisadorQR
	visorActivo   func() bool
	// controlarLotes exige lote y cupón en la tarjeta a mano; nil = sí (ADR 0132).
	controlarLotes func() bool
	muVisor        sync.Mutex // leer y avisar, de a uno: un aviso viejo no pisa al de «ya se cobró»
	coordMP        CoordinadorCuentaMP
	// poller: estado por cuenta y lock por intento del cobro con QR (ADR 0031).
	poller   pollerQR
	muMarcas sync.Mutex
	// devolucionesEnCurso: un candado por intento cuya parte se está devolviendo (ADR 0094).
	devolucionesEnCurso sync.Map
	marcas              map[int64]marcaQR
}

// ConFlagsVigentes hace que agrupar escaneos y el fiado se lean en cada uso.
func (s *Servicio) ConFlagsVigentes(agruparEscaneos, fiado func() bool) *Servicio {
	s.agruparEscaneos, s.fiadoEnabled = agruparEscaneos, fiado
	return s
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
	return NuevoCompleto(b, repo, turno, cat, clientes, nil, nil, nil, r, aud, agruparEscaneos, fiadoEnabled, "preguntar", "no_imprimir")
}

// NuevoCompleto arma el servicio pos con todos los puertos y configuración de cobro e impresión (10.5).
func NuevoCompleto(b *db.Base, repo Repositorio, turno VerificadorTurno, cat Catalogo,
	clientes Clientes, cobros RegistradorCobros, pin VerificadorPIN, outbox PublicadorOutbox,
	r reloj.Reloj, aud *auditoria.Servicio, agruparEscaneos, fiadoEnabled bool,
	impresionModo, impresionDefault string) *Servicio {
	if impresionModo == "" {
		impresionModo = "preguntar"
	}
	if impresionDefault == "" {
		impresionDefault = "no_imprimir"
	}
	devoluciones, _ := cobros.(RegistradorDevoluciones)
	return &Servicio{
		base:             b,
		repo:             repo,
		turno:            turno,
		cat:              cat,
		clientes:         clientes,
		cobros:           cobros,
		devoluciones:     devoluciones,
		pin:              pin,
		outbox:           outbox,
		reloj:            r,
		aud:              aud,
		agruparEscaneos:  func() bool { return agruparEscaneos },
		fiadoEnabled:     func() bool { return fiadoEnabled },
		impresionModo:    impresionModo,
		impresionDefault: impresionDefault,
	}
}

// ConStock configura el puerto Stock (RF-19). Sin puerto, ni las ventas ni las devoluciones mueven stock.
func (s *Servicio) ConStock(st Stock) *Servicio {
	s.stock = st
	return s
}

// ComprobantesVenta es el puerto hacia fiscal para reimprimir una factura (T-PC3-06, RF-55). Devuelve nil si el
// comprobante es de la venta y tiene CAE; dominio.ErrNoExiste si no es de esa venta (o no existe);
// dominio.ErrComprobanteSinCAE si todavía no tiene CAE.
type ComprobantesVenta interface {
	ComprobanteImprimible(ctx context.Context, q db.Ejecutor, ventaID, comprobanteID int64) error
}

// PedidoNotaCredito es una devolución vista desde la Nota de Crédito (RF-38).
type PedidoNotaCredito struct {
	VentaID int64
	// Total: devolución total o que deja la venta sin remanente (una NC por factura, por su saldo).
	Total      bool
	Tramos     []dominio.TramoDevolucion
	Disponible map[dominio.MedioPago]dinero.Centavos // lo que queda por devolver por medio, antes de esta devolución
}

// ReservaNotaCredito es lo que reservó una devolución. FacturacionConError: el evento de facturación quedó en ERROR y la
// devolución sale sin NC.
type ReservaNotaCredito struct {
	Notas               []NotaCreditoCreada
	FacturacionConError bool
}

// NotasCredito es el puerto hacia fiscal para la Nota de Crédito por devolución (RF-38, CP-11). Planificar hace las
// comprobaciones (bloqueos y reparto) en lectura, antes del PIN, sin escribir; Reservar las repite dentro de la
// transacción de la devolución y crea las NC PendienteCAE con su evento de emisión. Los errores son *dominio.Error.
type NotasCredito interface {
	Planificar(ctx context.Context, q db.Ejecutor, p PedidoNotaCredito) error
	// Emitiria dice, con las mismas comprobaciones, si esa devolución saldría con Nota de Crédito.
	Emitiria(ctx context.Context, q db.Ejecutor, p PedidoNotaCredito) (bool, error)
	Reservar(ctx context.Context, tx db.Ejecutor, devolucionID int64, p PedidoNotaCredito) (ReservaNotaCredito, error)
}

// ConNotasCredito configura el puerto NotasCredito (nil = las devoluciones no emiten NC).
func (s *Servicio) ConNotasCredito(nc NotasCredito) *Servicio {
	s.notas = nc
	return s
}

// ConComprobantes configura el puerto ComprobantesVenta.
func (s *Servicio) ConComprobantes(c ComprobantesVenta) *Servicio {
	s.comprobantes = c
	return s
}

// ConControlarLotes conecta la opción «Controlar lotes de tarjeta» (controlar_lotes, RF-53, ADR 0132).
func (s *Servicio) ConControlarLotes(f func() bool) *Servicio {
	s.controlarLotes = f
	return s
}

func valorTexto(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// ConPagos configura el puerto Pagos (cuentas de cobro y terminal de tarjeta).
func (s *Servicio) ConPagos(p Pagos) *Servicio {
	s.pagos = p
	return s
}

// FijarImpresion cambia impresion_modo e impresion_default para los cobros
// siguientes (RF-05, RF-47).
func (s *Servicio) FijarImpresion(modo, porDefecto string) error {
	switch modo {
	case "siempre", "nunca", "preguntar":
	default:
		return fmt.Errorf("impresion_modo %q inválido", modo)
	}
	switch porDefecto {
	case "imprimir", "no_imprimir":
	default:
		return fmt.Errorf("impresion_default %q inválido", porDefecto)
	}
	s.muImpresion.Lock()
	defer s.muImpresion.Unlock()
	s.impresionModo, s.impresionDefault = modo, porDefecto
	return nil
}

func (s *Servicio) impresion() (modo, porDefecto string) {
	s.muImpresion.RLock()
	defer s.muImpresion.RUnlock()
	return s.impresionModo, s.impresionDefault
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

// ClaveVenta identifica una venta y el dispositivo que la tiene.
type ClaveVenta struct{ VentaID, DispositivoID int64 }
