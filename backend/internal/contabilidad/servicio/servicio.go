// Package servicio tiene los casos de uso de contabilidad. T-PC1-09: apertura
// del turno de caja con fondo fijo (RF-20), auditada en la misma transacción
// (RN-21, RF-46), y la lista de Más usados fijada al abrir (RF-63).
package servicio

import (
	"context"
	"errors"
	"fmt"
	"pos/backend/internal/shared/usuarios"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

// AccionTurnoAbierto es la apertura del turno (RN-21: auditada, sin PIN, C3).
const AccionTurnoAbierto = "TURNO_ABIERTO"

// AccionCobroDigitalManual es el cobro de deuda por Transferencia, QR o Tarjeta en modo Manual (RN-21, sin PIN
// hasta que haya Cajero, T-PC3-04). La misma acción la usa pos para el cobro digital manual de una venta.
const AccionCobroDigitalManual = "COBRO_DIGITAL_MANUAL"

// AccionLimiteFiadoCambiado es fijar o cambiar el límite de fiado de un cliente (RN-21: un Cajero pide el PIN del Dueño).
const AccionLimiteFiadoCambiado = "LIMITE_FIADO_CAMBIADO"

// AccionCobroCCAnulado es anular un cobro de cuenta corriente (RN-21, con PIN y motivo).
const AccionCobroCCAnulado = "COBRO_CC_ANULADO"

// AccionDeudaInicialCorregida es corregir la deuda inicial de un cliente, o cargarla después de crearlo (RN-21, con PIN).
const AccionDeudaInicialCorregida = "DEUDA_INICIAL_CORREGIDA"

// AccionVinculoCobroFallido es la misma acción que usa pos cuando un pago no se pudo ligar a su cobro recibido (RN-23).
const AccionVinculoCobroFallido = "VINCULO_COBRO_FALLIDO"

// EventoCobroCCFacturacionPedida pide crear la factura de un cobro de cuenta corriente: {pago_id}. Lo consume fiscal.
const EventoCobroCCFacturacionPedida = "CobroCCFacturacionPedida"

// Movimientos y cierres de caja (RN-21: auditados, sin PIN; T-PC1-18).
const (
	AccionRetiroCaja      = "RETIRO_CAJA"
	AccionIngresoCaja     = "INGRESO_CAJA"
	AccionPagoProveedor   = "PAGO_PROVEEDOR"
	AccionCierreX         = "CIERRE_X"
	AccionCierreZ         = "CIERRE_Z"
	AccionCierreReimpreso = "CIERRE_REIMPRESO"
)

// Acciones devuelve el catálogo de acciones de este módulo para auditoria.NuevoServicio.
func Acciones() []string {
	return []string{AccionTurnoAbierto, AccionRetiroCaja, AccionIngresoCaja, AccionPagoProveedor,
		AccionCierreX, AccionCierreZ, AccionCierreReimpreso, AccionCobroDigitalManual, AccionLimiteFiadoCambiado, AccionDeudaInicialCorregida, AccionCobroCCAnulado, AccionVinculoCobroFallido,
		AccionCobroTransferenciaCC, AccionCobroOtraTransferencia, AccionCobroIntegradoCC, AccionPasadoManualCC, AccionTardioCC, accionQRNoCoincide, accionQRSinConfirmar, AccionEfectivoEsperadoVisto, AccionArqueoDeclarado, AccionLoteControlado, AccionCobroCCReimpreso}
}

// AccionCobroCCReimpreso: se volvió a imprimir el comprobante de un cobro de cuenta (RN-21: sin PIN, auditado).
const AccionCobroCCReimpreso = "COBRO_CC_REIMPRESO"

// AccionEfectivoEsperadoVisto: el Dueño miró cuánto efectivo debería haber en el cajón, fuera del cierre.
const AccionEfectivoEsperadoVisto = "EFECTIVO_ESPERADO_VISTO"

// AccionArqueoDeclarado: se contó el cajón y se declaró sin cerrar el turno (RF-20).
const AccionArqueoDeclarado = "ARQUEO_DECLARADO"

// entidadTurno es LOG_AUDITORIA.entidad de la apertura.
const entidadTurno = "caja_turno"

// ErrSinDispositivo: el pedido no pasó por la sesión (error de armado, 500).
var ErrSinDispositivo = errors.New("contabilidad: pedido sin dispositivo de sesión")

// VentasRecientes es el puerto de las ventas de la ventana de Más usados
// (decisión 7). Devuelve una fila por línea de venta con fecha en
// [desde, hasta), sin agrupar: el conteo y el desempate son del dominio.
type VentasRecientes interface {
	Listar(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.VentaProducto, error)
}

// Repositorio es el puerto de persistencia de contabilidad. Cada método
// recibe el ejecutor (transacción de escritura o pool de lectura) de quien llama.
type Repositorio interface {
	// DuenoConPIN devuelve el Dueño activo, sin baja y con PIN; si no hay,
	// dominio.ErrFaltaDueno.
	DuenoConPIN(ctx context.Context, q db.Ejecutor) (int64, error)
	// NumeroTicket devuelve el número de ticket de una venta.
	NumeroTicket(ctx context.Context, q db.Ejecutor, ventaID int64) (int64, error)
	// TicketsEnCurso lista los tickets que impiden el Cierre Z.
	TicketsEnCurso(ctx context.Context, q db.Ejecutor) ([]dominio.TicketAbierto, error)
	// TurnoAbierto devuelve el turno ABIERTO o nil.
	TurnoAbierto(ctx context.Context, q db.Ejecutor) (*dominio.Turno, error)
	// UltimoRegistro es la fecha más nueva entre ventas confirmadas, turnos y auditoría; cero = no hay nada.
	UltimoRegistro(ctx context.Context, q db.Ejecutor) (time.Time, error)
	// BloqueosDePIN: cuántos bloqueos de PIN hubo desde esa hora y de quiénes (del más reciente al más viejo).
	BloqueosDePIN(ctx context.Context, q db.Ejecutor, desde time.Time) (int, []string, error)
	// UltimoRegistroTurno es la fecha más nueva entre los pagos, los movimientos de caja y las anulaciones de cobros de
	// cuenta del turno; cero = no hay nada.
	UltimoRegistroTurno(ctx context.Context, q db.Ejecutor, turnoID int64) (time.Time, error)
	// InsertarTurno crea un turno ABIERTO; si ya hay otro, dominio.ErrTurnoAbierto.
	InsertarTurno(ctx context.Context, q db.Ejecutor, usuarioID, dispositivoID int64, t dominio.Turno) (int64, error)
	// Candidatos lee los productos que pueden entrar en Más usados.
	Candidatos(ctx context.Context, q db.Ejecutor) ([]dominio.Candidato, error)
	// InsertarMasUsados guarda la lista del turno (solo agregado).
	InsertarMasUsados(ctx context.Context, q db.Ejecutor, turnoID int64, l []dominio.MasUsado, ahora time.Time) error
	// MasUsados lee la lista del turno con los datos de hoy de cada producto.
	MasUsados(ctx context.Context, q db.Ejecutor, turnoID int64) ([]dominio.ProductoMasUsado, error)
	// InsertarCliente crea un cliente activo y devuelve su id.
	InsertarCliente(ctx context.Context, q db.Ejecutor, d dominio.DatosCliente, ahora time.Time) (int64, error)
	// ObtenerClientePorID devuelve un cliente con su saldo y estado de deuda, o ErrClienteNoExiste.
	ObtenerClientePorID(ctx context.Context, q db.Ejecutor, id int64) (dominio.Cliente, error)
	// SaldoHastaVenta devuelve el saldo del cliente hasta el CARGO de esa venta,
	// inclusive; false si esa venta no tiene CARGO de ese cliente.
	SaldoHastaVenta(ctx context.Context, q db.Ejecutor, clienteID, ventaID int64) (dinero.Centavos, bool, error)
	// ListarClientes devuelve clientes filtrados opcionalmente por estado y búsqueda normalizada.
	ListarClientes(ctx context.Context, q db.Ejecutor, incluirBajas bool, texto string) ([]dominio.Cliente, error)
	// ActualizarCliente modifica datos editables de un cliente activo.
	ActualizarCliente(ctx context.Context, q db.Ejecutor, id int64, d dominio.DatosCliente, ahora time.Time) error
	// DarDeBajaCliente marca un cliente como inactivo si su saldo es cero.
	DarDeBajaCliente(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error
	// ReactivarCliente reactiva un cliente dado de baja si su doc_nro no colisiona.
	ReactivarCliente(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error
	// InsertarMovimientoCC agrega un movimiento inmutable en cuenta corriente.
	InsertarMovimientoCC(ctx context.Context, q db.Ejecutor, m dominio.MovimientoCC) (int64, error)
	// ListarMovimientosCC lista los movimientos de un cliente en orden fecha_hora DESC, id DESC.
	ListarMovimientosCC(ctx context.Context, q db.Ejecutor, clienteID int64) ([]dominio.MovimientoCC, error)
	// ListarDeudores devuelve los clientes activos con saldo > 0 ordenados por saldo DESC, id ASC.
	ListarDeudores(ctx context.Context, q db.Ejecutor) ([]dominio.Deudor, error)
	// MovimientosParaAntiguedad devuelve los movimientos de esos clientes (fecha_hora ASC, id ASC) para RF-86.
	MovimientosParaAntiguedad(ctx context.Context, q db.Ejecutor, ids []int64) (map[int64][]dominio.MovimientoCC, error)
	// LimiteFiadoDefecto devuelve el límite de deuda que se copia a un cliente nuevo; nil = sin límite.
	LimiteFiadoDefecto(ctx context.Context, q db.Ejecutor) (*dinero.Centavos, error)
	// GuardarLimiteFiadoDefecto lo guarda; nil lo quita.
	GuardarLimiteFiadoDefecto(ctx context.Context, q db.Ejecutor, limite *dinero.Centavos, ahora time.Time) error
	// InsertarPagoCC agrega un registro de pago vinculado a un movimiento de CC.
	InsertarPagoCC(ctx context.Context, q db.Ejecutor, p dominio.Pago) (int64, error)
	InsertarCobroCCFactura(ctx context.Context, q db.Ejecutor, pagoID int64, cuit string, ahora time.Time) error
	InsertarExcedenteCC(ctx context.Context, q db.Ejecutor, pagoID int64, monto dinero.Centavos, facturado bool, ahora time.Time) error
	CobroCCPorPago(ctx context.Context, q db.Ejecutor, pagoID int64) (dominio.ResultadoCobroCC, bool, error)
	FacturaDePagoCC(ctx context.Context, q db.Ejecutor, pagoID int64) (*dominio.FacturaCobro, bool, error)
	// Esperas de transferencia del cobro de cuenta (T-NUE-45).
	InsertarEspera(ctx context.Context, q db.Ejecutor, e dominio.EsperaTransferencia) (int64, error)
	EsperaPorID(ctx context.Context, q db.Ejecutor, id int64) (dominio.EsperaTransferencia, bool, error)
	EsperaPorClave(ctx context.Context, q db.Ejecutor, clave string) (dominio.EsperaTransferencia, bool, error)
	UltimaEspera(ctx context.Context, q db.Ejecutor, clienteID int64) (dominio.EsperaTransferencia, bool, error)
	EsperasEnBusqueda(ctx context.Context, q db.Ejecutor, desde time.Time) ([]dominio.EsperaTransferencia, error)
	EsperasAbiertas(ctx context.Context, q db.Ejecutor) ([]dominio.EsperaTransferencia, error)
	GuardarCandidatas(ctx context.Context, q db.Ejecutor, id int64, candidatas []dominio.TransferenciaCC) error
	AprobarEspera(ctx context.Context, q db.Ejecutor, id, pagoID int64) error
	CancelarEsperas(ctx context.Context, q db.Ejecutor, clienteID int64) error

	// Cobros de cuenta con QR o Point (T-NUE-124, 0123).
	InsertarIntentoCC(ctx context.Context, tx db.Ejecutor, i dominio.IntentoCobroCC) (dominio.IntentoCobroCC, error)
	IntentoCCPorID(ctx context.Context, q db.Ejecutor, id int64) (dominio.IntentoCobroCC, bool, error)
	IntentoCCPorClave(ctx context.Context, q db.Ejecutor, clave string) (dominio.IntentoCobroCC, bool, error)
	UltimoIntentoCC(ctx context.Context, q db.Ejecutor, clienteID int64) (dominio.IntentoCobroCC, bool, error)
	IntentosCCAbiertos(ctx context.Context, q db.Ejecutor) ([]dominio.IntentoCobroCC, error)
	// IntentoCCEsperando es el que espera el pago sin pasarse a mano; clienteID 0 = de cualquier cliente.
	IntentoCCEsperando(ctx context.Context, q db.Ejecutor, clienteID int64) (dominio.IntentoCobroCC, bool, error)
	IntentosCCConAviso(ctx context.Context, q db.Ejecutor) ([]dominio.IntentoCobroCC, error)
	CambiarIntentoCC(ctx context.Context, tx db.Ejecutor, desde string, i dominio.IntentoCobroCC) error
	MarcarIntentoCCVisto(ctx context.Context, tx db.Ejecutor, id int64, en time.Time) error
	UnirPagoManualCC(ctx context.Context, tx db.Ejecutor, clienteID, cuentaID int64, medio string, monto dinero.Centavos, desde time.Time, idExterno string) (int64, error)
	// PagosManualesDeOtrosCC son los cobros así anotados a mano a otros clientes después de «desde», uno por cliente.
	PagosManualesDeOtrosCC(ctx context.Context, q db.Ejecutor, menosClienteID, cuentaID int64, medio string, monto dinero.Centavos, desde time.Time) ([]dominio.PagoAnotadoA, error)
	PonerIDExternoCC(ctx context.Context, tx db.Ejecutor, pagoID int64, idExterno string) error
	// InsertarPagoCelular y DispositivoDeCobroCC: desde qué dispositivo se pidió un cobro de deuda (0 = la PC).
	InsertarPagoCelular(ctx context.Context, q db.Ejecutor, pagoID, dispositivoID int64) error
	DispositivoDeCobroCC(ctx context.Context, q db.Ejecutor, pagoID int64, clave string) (int64, error)
	// CobroCCPorClave devuelve el cobro de cuenta ya guardado con esa clave de envío, con los saldos de ese momento y
	// sin la ficha del cliente; false si la clave no se usó (ADR 0062).
	CobroCCPorClave(ctx context.Context, q db.Ejecutor, clave string) (dominio.ResultadoCobroCC, bool, error)
	// InsertarPagoVenta agrega un registro de pago vinculado a una venta (solo agregado).
	InsertarPagoVenta(ctx context.Context, q db.Ejecutor, p dominio.Pago) (int64, error)
	// InsertarPagoDevolucion agrega un registro de pago negativo vinculado a una devolución (solo agregado).
	InsertarPagoDevolucion(ctx context.Context, q db.Ejecutor, p dominio.Pago) (int64, error)
	// PagosDevolvibles devuelve los pagos con cuenta de una venta, con su factura vigente, y lo ya devuelto por medio y cuenta.
	PagosDevolvibles(ctx context.Context, q db.Ejecutor, ventaID int64) ([]dominio.PagoDevolvible, map[string]map[int64]dinero.Centavos, error)
	// ListarPagosDeVenta devuelve los pagos de una venta ordenados por id ASC.
	ListarPagosDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) ([]dominio.Pago, error)
	// DisponiblePorMedioDeVenta devuelve el remanente devolvible por medio de una venta.
	DisponiblePorMedioDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (map[string]dinero.Centavos, error)
	// Notas para el turno siguiente (T-PC4-08, RF-91).

	// InsertarNota agrega una nota pendiente y devuelve su id.
	InsertarNota(ctx context.Context, q db.Ejecutor, texto string, usuarioID, dispositivoID, turnoOrigenID int64, ahora time.Time) (int64, error)
	// ListarNotas devuelve las notas según el filtro, de la más vieja a la más nueva (las hechas, de la última a la primera).
	ListarNotas(ctx context.Context, q db.Ejecutor, f dominio.FiltroNotas) ([]dominio.NotaTurno, error)
	// MarcarNotaHecha la pasa de pendiente a hecha; ErrNotaNoExiste o ErrNotaYaHecha.
	MarcarNotaHecha(ctx context.Context, q db.Ejecutor, id, usuarioID int64, ahora time.Time) error
	// ObtenerNota devuelve una nota con los nombres; ErrNotaNoExiste si no está.
	ObtenerNota(ctx context.Context, q db.Ejecutor, id int64) (dominio.NotaTurno, error)

	// Mermas y consumo interno (T-PC5-07, RF-51).

	// ProductoParaMerma lee lo necesario de un producto; ErrProductoNoExiste si no está.
	ProductoParaMerma(ctx context.Context, q db.Ejecutor, id int64) (dominio.ProductoMerma, error)
	// InsertarMerma agrega una baja (solo agregado) y devuelve su id.
	InsertarMerma(ctx context.Context, q db.Ejecutor, m dominio.MermaConsumo, dispositivoID int64) (int64, error)
	// MermaPorClave devuelve la baja con esa clave de envío; false si no se usó.
	MermaPorClave(ctx context.Context, q db.Ejecutor, clave string) (dominio.MermaConsumo, bool, error)
	// ObtenerMerma devuelve una baja con los nombres; ErrMermaNoExiste si no está.
	ObtenerMerma(ctx context.Context, q db.Ejecutor, id int64) (dominio.MermaConsumo, error)
	// ListarMermas devuelve las bajas con fecha en [desde, hasta), la más nueva primero.
	ListarMermas(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.MermaConsumo, error)

	// EfectivoEsperadoTurno calcula el efectivo esperado (RN-22) del turno indicado.
	EfectivoEsperadoTurno(ctx context.Context, q db.Ejecutor, turnoID int64) (dominio.EfectivoEsperadoTurno, error)

	// Imputación FIFO y cuenta de cobro de Alt+W (T-PC3-04, RN-01, RF-86).

	// CuentaCobroParaCC lee la cuenta de cobro (solo lectura); false si no existe.
	CuentaCobroParaCC(ctx context.Context, q db.Ejecutor, id int64) (dominio.CuentaCobroCC, bool, error)
	// DeudasConSaldo devuelve los movimientos > 0 del cliente (fecha_hora, id) con lo ya imputado.
	DeudasConSaldo(ctx context.Context, q db.Ejecutor, clienteID int64) ([]dominio.DeudaCC, error)
	// ReceptorDePagoCC dice si el cobro de cuenta quedó con receptor y el tope que viajó en su pedido de factura.
	ReceptorDePagoCC(ctx context.Context, q db.Ejecutor, pagoID int64) (conReceptor bool, tope *int64, err error)
	// AnotarAjusteFacturado guarda lo del saldo a favor de una devolución de fiado que ya estaba facturado.
	AnotarAjusteFacturado(ctx context.Context, tx db.Ejecutor, ajusteID, cargoID int64, libre dinero.Centavos, ahora time.Time) error
	// AbonosConRemanente devuelve los abonos (< 0) del cliente con algo sin imputar, en orden fecha_hora, id.
	AbonosConRemanente(ctx context.Context, q db.Ejecutor, clienteID int64) ([]dominio.AbonoPendienteCC, error)
	// CargoDeVenta devuelve el CARGO de la venta y lo que le queda sin imputar; ok=false si no tiene (T-PC3-07, V1).
	CargoDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (movimientoID int64, libreCentavos dinero.Centavos, ok bool, err error)
	// InsertarImputacion agrega una imputación (solo agregado).
	InsertarImputacion(ctx context.Context, tx db.Ejecutor, i dominio.Imputacion, ahora time.Time) error
	// InsertarCorreccionDeuda agrega una corrección de la deuda inicial (solo agregado, ADR 0120).
	InsertarCorreccionDeuda(ctx context.Context, tx db.Ejecutor, c dominio.CorreccionDeuda) error
	// CorreccionDeudaPorClave devuelve la corrección con esa clave de envío y el saldo de antes; false si no se usó.
	CorreccionDeudaPorClave(ctx context.Context, q db.Ejecutor, clave string) (dominio.CorreccionDeuda, dinero.Centavos, bool, error)
	// Anulación de un cobro de cuenta (ADR 0126).
	InsertarAnulacionCobro(ctx context.Context, tx db.Ejecutor, a dominio.AnulacionCobro) (int64, error)
	AnulacionPorClave(ctx context.Context, q db.Ejecutor, clave string) (*dominio.AnulacionCobro, error)
	// FacturaParaAnular mira si la factura del cobro impide anularlo.
	FacturaParaAnular(ctx context.Context, q db.Ejecutor, pagoID int64) (dominio.FacturaDeCobroAnular, error)
	// AjustesPropiosPendientes son los saldos a favor que bajan primero una deuda en particular.
	AjustesPropiosPendientes(ctx context.Context, q db.Ejecutor, clienteID int64) ([]dominio.AjustePropio, error)
	// MarcarCargoFacturado pasa un CARGO de facturado 0 a 1.
	MarcarCargoFacturado(ctx context.Context, tx db.Ejecutor, movimientoID int64) error

	// Movimientos y cierres de caja (T-PC1-18).

	// InsertarMovimiento agrega un movimiento de caja (solo agregado).
	InsertarMovimiento(ctx context.Context, q db.Ejecutor, m dominio.MovimientoCaja) (int64, error)
	// ObtenerMovimiento devuelve un movimiento con nombres; inexistente: ErrMovimientoNoExiste.
	ObtenerMovimiento(ctx context.Context, q db.Ejecutor, id int64) (dominio.DetalleMovimiento, error)
	// MovimientoPorClave devuelve el movimiento guardado con esa clave de envío; false si no hay.
	MovimientoPorClave(ctx context.Context, q db.Ejecutor, clave string) (dominio.DetalleMovimiento, bool, error)
	// ProveedorActivo devuelve el nombre; inexistente o de baja: ErrProveedorInvalido.
	ProveedorActivo(ctx context.Context, q db.Ejecutor, id int64) (string, error)
	// ListarMovimientosTurno lista los movimientos del turno hasta "hasta" (inclusive).
	ListarMovimientosTurno(ctx context.Context, q db.Ejecutor, turnoID int64, hasta time.Time) ([]dominio.DetalleMovimiento, error)
	// ResumenTurno arma el resumen del turno hasta "hasta"; inexistente: ErrSinTurno.
	ResumenTurno(ctx context.Context, q db.Ejecutor, turnoID int64, hasta time.Time) (dominio.ResumenTurno, error)
	// VentasEntre suma lo vendido en [desde, hasta) por medio, y cuántas ventas fueron, de cualquier turno.
	VentasEntre(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.VentasMedio, int, error)
	// Control de los lotes de tarjeta después del cierre (ADR 0130).
	HuboLotes(ctx context.Context, q db.Ejecutor) (bool, error)
	CierresDeLotes(ctx context.Context, q db.Ejecutor, conPagos bool) ([]dominio.CierreLote, error)
	ControlesDeLotes(ctx context.Context, q db.Ejecutor) ([]dominio.ControlLote, error)
	InsertarControlLote(ctx context.Context, tx db.Ejecutor, c dominio.ControlLote) (int64, error)
	// CerrarTurno pasa el turno ABIERTO a CERRADO; si no está ABIERTO, ErrSinTurno.
	CerrarTurno(ctx context.Context, q db.Ejecutor, turnoID int64, esperado, contado, diferencia dinero.Centavos, cierre time.Time, nota string) error
	// ContarBloqueosCierre cuenta las ventas EnCurso con ítems activos y EsperandoPago.
	ContarBloqueosCierre(ctx context.Context, q db.Ejecutor) (int, error)
	// ContarParcialesCierre cuenta las ventas EsperandoPago con un tramo ya cobrado (intento Aprobado).
	ContarParcialesCierre(ctx context.Context, q db.Ejecutor) (int, error)
	// ContarPausadas cuenta los tickets en espera.
	ContarPausadas(ctx context.Context, q db.Ejecutor) (int, error)
	// ListarCerrados devuelve los turnos CERRADO, el más reciente primero; deUsuario 0 = los de todos.
	ListarCerrados(ctx context.Context, q db.Ejecutor, limite int, deUsuario int64) ([]dominio.CierreTurno, error)
	// ObtenerCierre devuelve un turno CERRADO; abierto o inexistente: ErrCierreNoExiste.
	ObtenerCierre(ctx context.Context, q db.Ejecutor, turnoID int64) (dominio.CierreTurno, error)
	// PausadasAlCerrar devuelve los tickets en espera que quedaron y los que canceló el cierre.
	PausadasAlCerrar(ctx context.Context, q db.Ejecutor, turnoID int64) (quedaron, canceladas int, err error)
	// InsertarConteo guarda el conteo billete por billete del cierre (solo agregado).
	InsertarConteo(ctx context.Context, tx db.Ejecutor, turnoID int64, conteo []dominio.RenglonConteo, ahora time.Time) error
	// InsertarConciliacionesLote guarda los resultados de conciliación de lotes del turno.
	InsertarConciliacionesLote(ctx context.Context, tx db.Ejecutor, turnoID, usuarioID int64, lotes []dominio.ConciliacionLote, ahora time.Time) error
	// ListarConciliacionesLote devuelve las conciliaciones de lote guardadas de un turno.
	ListarConciliacionesLote(ctx context.Context, q db.Ejecutor, turnoID int64) ([]dominio.ConciliacionLote, error)
}

// PublicadorOutbox publica eventos en la transacción de quien llama (RNF-08);
// Despertar avisa al worker después del commit. El real es outbox.Outbox.
type PublicadorOutbox interface {
	Publicar(ctx context.Context, tx db.Ejecutor, tipo string, payload any) (int64, error)
	Despertar()
}

// Servicio es contabilidad.
type Servicio struct {
	nombreComercio  func() string
	base            *db.Base
	repo            Repositorio
	ventas          VentasRecientes
	reloj           reloj.Reloj
	aud             *auditoria.Servicio
	cfg             func() flags.MasUsados // se leen en cada uso: rigen al instante (propuesta 0149)
	fiadoEnabled    func() bool
	pub             PublicadorOutbox
	crearBackup     func(context.Context, int64, registro.Secreto) (bool, error)
	cancelarEspera  func(ctx context.Context, tx db.Ejecutor, usuarioID int64) (int, error)
	facturasCobros  func(ctx context.Context, tx db.Ejecutor, vistos []int64) (dominio.FacturasCobros, error)
	pin             AutorizadorPIN
	salud           *salud
	plazoFiado      func() int
	impMermas       ImpresoraMermas
	stockGlobal     func() bool
	descontarMerma  func(ctx context.Context, tx db.Ejecutor, mermaID, productoID int64, tipo dominio.TipoMerma, cantidad dinero.Milesimas) error
	vincular        func(ctx context.Context, tx db.Ejecutor, pagoID int64) error
	alAbrirTurno    func(ctx context.Context, turnoID int64) error // después del commit de AbrirTurno (I1 de PC-6)
	avisosExtra     []FuenteAvisos
	masUsadosActivo func() bool            // nil = prendido
	controlarLotes  func() bool            // nil = prendido (ADR 0132)
	avisoRetiro     func() dinero.Centavos // nil = sin aviso (RF-20)

	// Receptor del cobro de cuenta (T-PC3-12): inyectadas para no importar fiscal.
	topeReceptor    func() dinero.Centavos
	exigeReceptor   func(monto, tope dinero.Centavos) bool
	validarReceptor func(ctx context.Context, q db.Ejecutor, r dominio.ReceptorCC) error
	impDeudores     ImpresoraDeudores
	cuitsFactura    func(ctx context.Context, q db.Ejecutor) ([]string, error)
	transf          *transferencias // nil = sin «Esperar transferencia»
	integ           *integrados     // nil = sin cobro de cuenta con QR
}

// ConVinculoCobros conecta la búsqueda del cobro recibido de una transferencia de Alt+W (RN-23.3), en la transacción
// del cobro. Sin ella no se vincula nada.
func (s *Servicio) ConVinculoCobros(f func(ctx context.Context, tx db.Ejecutor, pagoID int64) error) *Servicio {
	s.vincular = f
	return s
}

// ConCuitsFactura conecta los CUIT listos para facturar (certificado y punto de venta), para «Hacer factura por este
// pago» en efectivo (ADR 0096). Sin él, no se puede pedir.
func (s *Servicio) ConCuitsFactura(f func(ctx context.Context, q db.Ejecutor) ([]string, error)) *Servicio {
	s.cuitsFactura = f
	return s
}

// ConReceptorCC conecta el tope de RN-09, la regla que lo aplica y la validación del receptor del cobro de cuenta.
// Sin alguna de las tres, el cobro digital de cuenta falla (error de armado).
func (s *Servicio) ConReceptorCC(tope func() dinero.Centavos, exige func(monto, tope dinero.Centavos) bool,
	validar func(ctx context.Context, q db.Ejecutor, r dominio.ReceptorCC) error) *Servicio {
	s.topeReceptor, s.exigeReceptor, s.validarReceptor = tope, exige, validar
	return s
}

// plazoFiadoPorDefecto es el valor de fiado_plazo_dias (10.5) cuando no se conecta el flag.
const plazoFiadoPorDefecto = 30

// ConPlazoFiado conecta el plazo general de pago del fiado (fiado_plazo_dias), que se lee en cada llamada.
// Sin él, vale 30.
func (s *Servicio) ConPlazoFiado(f func() int) *Servicio {
	s.plazoFiado = f
	return s
}

func (s *Servicio) plazoGeneral() int {
	if s.plazoFiado == nil {
		return plazoFiadoPorDefecto
	}
	if p := s.plazoFiado(); p >= 1 && p <= 365 {
		return p
	}
	return plazoFiadoPorDefecto
}

// errSinReceptorCC: el servicio se armó sin ConReceptorCC (error de armado, 500).
var errSinReceptorCC = errors.New("contabilidad: falta el receptor del cobro de cuenta")

func (s *Servicio) receptorCableado() bool {
	return s.topeReceptor != nil && s.exigeReceptor != nil && s.validarReceptor != nil
}

// ConOutbox conecta el publicador de eventos de caja (pulso del cajón e
// impresos). Sin él, los movimientos y cierres fallan como error de armado.
func (s *Servicio) ConOutbox(pub PublicadorOutbox) *Servicio {
	s.pub = pub
	return s
}

// ConBackup conecta la copia local que se crea después de confirmar el Cierre Z. Devuelve true si la frase
// escrita en el Z se ignoró porque ya hay una cargada (ADR 0063); el error nunca frena el cierre.
func (s *Servicio) ConBackup(crear func(context.Context, int64, registro.Secreto) (fraseIgnorada bool, err error)) *Servicio {
	s.crearBackup = crear
	return s
}

// ConCancelarEspera conecta la cancelación de los tickets en espera dentro de la transacción del Cierre Z
// (RF-02, RF-20). Sin ella quedan en espera.
func (s *Servicio) ConCancelarEspera(f func(ctx context.Context, tx db.Ejecutor, usuarioID int64) (int, error)) *Servicio {
	s.cancelarEspera = f
	return s
}

// ConFacturasCobros conecta el pedido de las facturas de los cobros recibidos dentro de la transacción del Cierre Z
// (RN-23, ADR 0114). Corre antes de cancelar los tickets en espera, que cuentan para no duplicar.
func (s *Servicio) ConFacturasCobros(f func(ctx context.Context, tx db.Ejecutor, vistos []int64) (dominio.FacturasCobros, error)) *Servicio {
	s.facturasCobros = f
	return s
}

// AutorizadorPIN es el puerto del PIN del Dueño (RN-21); lo cumple *usuarios.Servicio.
type AutorizadorPIN interface {
	RequierePIN(ctx context.Context, sol usuarios.Solicitud) (usuarios.Autorizacion, error)
}

// ConPIN conecta la verificación del PIN del Dueño que pide un Cajero al confirmar
// a mano un cobro digital de cuenta (RF-77). Sin ella ese cobro falla cerrado.
func (s *Servicio) ConPIN(p AutorizadorPIN) *Servicio {
	s.pin = p
	return s
}

// errSinOutbox: el servicio se armó sin ConOutbox (error de armado, 500).
var errSinOutbox = errors.New("contabilidad: falta el outbox")

// ConFlagsVigentes hace que «Más usados» y el fiado se lean en cada uso. La cantidad y los días de «Más usados»
// valen desde el próximo turno: la lista se fija al abrirlo (RF-63).
func (s *Servicio) ConFlagsVigentes(masUsados func() flags.MasUsados, fiado func() bool) *Servicio {
	s.cfg, s.fiadoEnabled = masUsados, fiado
	return s
}

// Nuevo arma el servicio con fiadoEnabled = true por defecto (compatibilidad).
func Nuevo(b *db.Base, repo Repositorio, ventas VentasRecientes, r reloj.Reloj,
	aud *auditoria.Servicio, cfg flags.MasUsados) (*Servicio, error) {
	return NuevoConFlags(b, repo, ventas, r, aud, cfg, true)
}

// NuevoConFlags arma el servicio con configuración explícita de fiado_enabled (10.5).
// La auditoría tiene que aceptar Acciones(); mas_usados.cantidad y mas_usados.dias
// tienen que ser mayores que cero.
func NuevoConFlags(b *db.Base, repo Repositorio, ventas VentasRecientes, r reloj.Reloj,
	aud *auditoria.Servicio, cfg flags.MasUsados, fiadoEnabled bool) (*Servicio, error) {
	if cfg.Cantidad <= 0 {
		return nil, fmt.Errorf("mas_usados.cantidad tiene que ser mayor que cero (es %d)", cfg.Cantidad)
	}
	if cfg.Dias <= 0 {
		return nil, fmt.Errorf("mas_usados.dias tiene que ser mayor que cero (es %d)", cfg.Dias)
	}
	return &Servicio{
		base:         b,
		repo:         repo,
		ventas:       ventas,
		reloj:        r,
		aud:          aud,
		cfg:          func() flags.MasUsados { return cfg },
		fiadoEnabled: func() bool { return fiadoEnabled },
	}, nil
}
