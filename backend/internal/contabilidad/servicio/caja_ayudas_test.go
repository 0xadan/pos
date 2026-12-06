// Ayudas de las pruebas de movimientos y cierres de caja (T-PC1-18, tanda 2):
// SQLite en t.TempDir(), reloj falso, outbox real envuelto en un espía (cuenta
// Despertar y puede fallar a pedido) y datos con los números del plan:
// HU-18 (fondo $20.000 + Alt+I $10.000), HU-20 ("Distribuidora Sur", Y
// $40.000), HU-06 parcial (R $50.000) y el turno "completo" (esperado $19.700).
// RF-20 RF-50 RF-69 RN-21 RN-22 CP-15 CP-45.
//
// Contrato que asumen estas pruebas (además de lo de la tanda 1):
//
// backend/internal/contabilidad/dominio
//
//	var ErrMovimientoNoExiste = &Error{CodigoNoExiste, "…"}          // id inexistente
//	type DetalleMovimiento struct {
//		MovimientoCaja                 // embebido (ID, TurnoID, UsuarioID, Tipo, ProveedorID, MontoCentavos, Concepto, FechaHora, CreatedAt)
//		ProveedorNombre *string        // JOIN proveedor (nombre de hoy)
//		UsuarioNombre   string
//	}
//	type VentasMedio struct { Medio string; MontoCentavos dinero.Centavos } // PAGO.medio; EFECTIVO neto de vuelto
//	type ResumenTurno struct {
//		TurnoID        int64
//		Apertura       time.Time
//		Hasta          time.Time            // corte (inclusive); en el Z, el cierre
//		Operador       string               // quien abrió el turno
//		CantidadVentas int                  // ventas distintas con PAGO de este turno
//		VentasPorMedio []VentasMedio        // solo pagos de ventas, orden por medio ASC, sin medios en cero
//		Componentes    ComponentesEsperado  // RN-22 (por PAGO.turno_id y movimiento_caja.turno_id)
//		Movimientos    []DetalleMovimiento  // fecha_hora, id ASC
//	}
//	func (r ResumenTurno) EsperadoCentavos() dinero.Centavos // = CalcularEsperado(r.Componentes)
//	type CierreTurno struct {
//		TurnoID  int64
//		Apertura, Cierre time.Time
//		Operador string
//		FondoFijoCentavos, EsperadoCentavos, ContadoCentavos, DiferenciaCentavos dinero.Centavos // congelados en caja_turno
//	}
//	type PreviaCierre struct {
//		Resumen ResumenTurno
//		EsperadoCentavos, ContadoCentavos, DiferenciaCentavos dinero.Centavos
//	}
//	type ResultadoCierreZ struct {
//		Resumen ResumenTurno
//		EsperadoCentavos, ContadoCentavos, DiferenciaCentavos dinero.Centavos
//		Cierre          time.Time
//		TicketsEnEspera int
//	}
//	type ImpresionCierre struct {     // lo que necesita hardware para imprimir X/Z
//		Resumen         ResumenTurno
//		Cierre          *CierreTurno  // nil si el turno sigue abierto
//		TicketsEnEspera int           // en un turno cerrado, lo congelado al cerrar (detalle "pausadas" del CIERRE_Z)
//	}
//
// backend/internal/contabilidad/servicio
//
//	const (
//		AccionRetiroCaja      = "RETIRO_CAJA"
//		AccionIngresoCaja     = "INGRESO_CAJA"
//		AccionPagoProveedor   = "PAGO_PROVEEDOR"
//		AccionCierreX         = "CIERRE_X"
//		AccionCierreZ         = "CIERRE_Z"
//		AccionCierreReimpreso = "CIERRE_REIMPRESO"
//	)                                                  // las 6 en Acciones()
//	const (
//		EventoCajonAperturaPedida = "CajonAperturaPedida"   // igual que pos y hardware
//		EventoCajaImpresionPedida = "CajaImpresionPedida"
//		VentanaCajon              = 60 * time.Second
//		VentanaImpresion          = 120 * time.Second
//		ImpresionMovimiento       = "MOVIMIENTO"
//		ImpresionCierreX          = "CIERRE_X"
//		ImpresionCierreZ          = "CIERRE_Z"
//	)
//	type PublicadorOutbox interface {
//		Publicar(ctx context.Context, tx db.Ejecutor, tipo string, payload any) (int64, error)
//		Despertar()
//	}
//	func (s *Servicio) ConOutbox(pub PublicadorOutbox) *Servicio
//	func (s *Servicio) RegistrarMovimiento(ctx context.Context, p dominio.PedidoMovimiento) (dominio.DetalleMovimiento, error)
//	func (s *Servicio) CierreX(ctx context.Context, imprimir bool, hasta *time.Time) (dominio.ResumenTurno, error) // hasta nil = ahora
//	func (s *Servicio) PreviaZ(ctx context.Context, contado dinero.Centavos) (dominio.PreviaCierre, error)
//	func (s *Servicio) CerrarZ(ctx context.Context, contado, esperadoVisto dinero.Centavos) (dominio.ResultadoCierreZ, error)
//	func (s *Servicio) ListarCierres(ctx context.Context, limite int) ([]dominio.CierreTurno, error) // CERRADO, más reciente primero
//	func (s *Servicio) ReimprimirCierre(ctx context.Context, turnoID int64) error
//	func (s *Servicio) Movimiento(ctx context.Context, id int64) (dominio.DetalleMovimiento, error)              // para FuenteCaja
//	func (s *Servicio) ImpresionCierre(ctx context.Context, turnoID int64, hasta *time.Time) (dominio.ImpresionCierre, error) // para FuenteCaja
//
// Payloads (JSON, fechas UTC):
//
//	CajonAperturaPedida: {"movimiento_id", "dispositivo_id", "vence_en"}            (vence_en = ahora + 60 s)
//	CajaImpresionPedida: {"tipo", "movimiento_id"?, "movimiento_tipo"?, "turno_id",
//	                      "hasta"?, "reimpresion", "dispositivo_id", "vence_en"}      (vence_en = ahora + 120 s)
//	  MOVIMIENTO lleva movimiento_id y movimiento_tipo (RETIRO | INGRESO | PAGO_PROVEEDOR: el aviso lo nombra);
//	  CIERRE_X lleva hasta (el mismo del resumen); CIERRE_Z no lleva hasta.
//
// Detalle de auditoría (usuario = Dueño, dispositivo de la sesión, sin autorizante):
//
//	RETIRO_CAJA / INGRESO_CAJA / PAGO_PROVEEDOR: entidad "movimiento_caja", entidad_id = movimiento,
//	  {"turno_id", "monto_centavos", "concepto", "proveedor_id"}
//	CIERRE_X: entidad "caja_turno", {"turno_id", "hasta", "impreso"}
//	CIERRE_Z: entidad "caja_turno", {"turno_id", "esperado_efectivo_centavos",
//	  "contado_efectivo_centavos", "diferencia_centavos", "pausadas"}
//	CIERRE_REIMPRESO: entidad "caja_turno", {"turno_id"}
package servicio_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/outbox"
)

// espia envuelve el outbox real: cuenta Despertar y puede fallar al publicar.
type espia struct {
	ob *outbox.Outbox

	mu          sync.Mutex
	fallar      error
	despertares int
}

var _ servicio.PublicadorOutbox = (*espia)(nil)

func (p *espia) Publicar(ctx context.Context, tx db.Ejecutor, tipo string, payload any) (int64, error) {
	p.mu.Lock()
	err := p.fallar
	p.mu.Unlock()
	if err != nil {
		return 0, err
	}
	return p.ob.Publicar(ctx, tx, tipo, payload)
}

func (p *espia) Despertar() {
	p.mu.Lock()
	p.despertares++
	p.mu.Unlock()
	p.ob.Despertar()
}

func (p *espia) FallarCon(err error) {
	p.mu.Lock()
	p.fallar = err
	p.mu.Unlock()
}

func (p *espia) Despertares() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.despertares
}

type entornoCaja struct {
	*entorno
	pub *espia
}

// nuevaCaja arma el servicio (Dueño con PIN, acciones del módulo) con el
// outbox real vía espía.
func nuevaCaja(t *testing.T) *entornoCaja {
	t.Helper()
	return nuevaCajaDe(t, nuevoEntorno(t))
}

// nuevaCajaDe conecta el outbox (vía espía) a un entorno ya armado.
func nuevaCajaDe(t *testing.T, e *entorno) *entornoCaja {
	t.Helper()
	ob := outbox.Nuevo(e.base, e.reloj, slog.New(slog.NewTextHandler(io.Discard, nil)))
	pub := &espia{ob: ob}
	e.svc.ConOutbox(pub)
	return &entornoCaja{entorno: e, pub: pub}
}

// ahoraMs es la hora del reloj falso como la guarda el servicio.
func (e *entornoCaja) ahoraMs() time.Time { return e.reloj.Ahora().UTC().Truncate(time.Millisecond) }

// proveedor da de alta un proveedor por SQL (contabilidad no importa catálogo,
// TestContabilidad_NoImportaCatalogo); deBaja lo deja inactivo.
func (e *entornoCaja) proveedor(nombre string, deBaja bool) int64 {
	e.t.Helper()
	f := db.Fecha(apertura.Add(-24 * time.Hour))
	id := e.exec(`INSERT INTO proveedor (nombre, activo, created_at, updated_at) VALUES (?, 1, ?, ?)`, nombre, f, f)
	if deBaja {
		e.exec(`UPDATE proveedor SET activo = 0, deleted_at = ?, updated_at = ? WHERE id = ?`, f, f, id)
	}
	return id
}

var numeroTicket int64 = 100

// venta inserta una venta por SQL en el turno indicado (ver T-PC1-16).
func (e *entornoCaja) venta(turno int64, total int64, estado string) int64 {
	e.t.Helper()
	numeroTicket++
	f := db.Fecha(e.reloj.Ahora())
	return e.exec(`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
		total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
		VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?, 0, ?)`, numeroTicket, turno, e.dueno, e.caja, f, total, total, estado, f)
}

// item agrega una línea del genérico 01; anulado = Supr (devuelto = cantidad).
func (e *entornoCaja) item(venta int64, anulado bool) {
	e.t.Helper()
	dev := 0
	if anulado {
		dev = 1000
	}
	e.exec(`INSERT INTO item_venta (venta_id, producto_id, tipo, descripcion, cantidad_milesimas, unidades_por_pack,
		precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
		VALUES (?, ?, 'GENERICO', 'Almacén', 1000, 1, 100000, 100000, 0, 1, ?, ?)`, venta, e.generico("01"), dev, db.Fecha(e.reloj.Ahora()))
}

// pago inserta un PAGO de venta (EFECTIVO neto + vuelto, o FIADO).
func (e *entornoCaja) pago(venta, turno int64, medio string, monto, vuelto int64) {
	e.t.Helper()
	var aut any
	if medio == "FIADO" {
		aut = e.dueno
	}
	e.exec(`INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, autorizado_por, created_at)
		VALUES (?, ?, ?, ?, ?, 'APROBADO', ?, ?)`, venta, turno, medio, monto, vuelto, aut, db.Fecha(e.reloj.Ahora()))
}

// ventaEfectivo es una venta Confirmada cobrada en efectivo en el turno.
func (e *entornoCaja) ventaEfectivo(turno, total, vuelto int64) int64 {
	e.t.Helper()
	v := e.venta(turno, total, "Confirmada")
	e.item(v, false)
	e.pago(v, turno, "EFECTIVO", total, vuelto)
	return v
}

func (e *entornoCaja) avanzar() { e.reloj.Avanzar(time.Minute) }

func (e *entornoCaja) mov(tipo dominio.TipoMovimiento, monto int64, concepto string, proveedor int64) dominio.DetalleMovimiento {
	e.t.Helper()
	p := dominio.PedidoMovimiento{Tipo: tipo, MontoCentavos: dinero.Centavos(monto)}
	if concepto != "" {
		p.Concepto = &concepto
	}
	if proveedor != 0 {
		p.ProveedorID = &proveedor
	}
	m, err := e.svc.RegistrarMovimiento(conCaja(e.t), p)
	if err != nil {
		e.t.Fatalf("RegistrarMovimiento(%s %d): %v", tipo, monto, err)
	}
	return m
}

// datosCompleto son los ids del turno "completo" del plan.
type datosCompleto struct {
	turno      int64
	sur        int64
	ingreso    dominio.DetalleMovimiento
	retiro     dominio.DetalleMovimiento
	pagoProv   dominio.DetalleMovimiento
	ventaEf    int64
	ventaFiado int64
}

// turnoCompleto arma el turno del plan: fondo $50.000; venta en efectivo de
// $1.700 pagada con $2.000; venta fiado de $2.500; cobro de cuenta corriente
// en efectivo de $3.000; Alt+I $10.000; R $5.000; Y $40.000 → esperado $19.700.
func (e *entornoCaja) turnoCompleto() datosCompleto {
	e.t.Helper()
	tu := e.abrir(5_000_000)
	d := datosCompleto{turno: tu.ID, sur: e.proveedor("Distribuidora Sur", false)}
	e.avanzar()
	d.ventaEf = e.ventaEfectivo(tu.ID, 170_000, 30_000)
	e.avanzar()
	d.ventaFiado = e.venta(tu.ID, 250_000, "Confirmada")
	e.item(d.ventaFiado, false)
	e.pago(d.ventaFiado, tu.ID, "FIADO", 250_000, 0)
	e.avanzar()
	cli, err := e.svc.CrearCliente(conCaja(e.t), dominio.DatosCliente{Nombre: "Juan Pérez", LimiteCentavos: 2_000_000, SaldoInicialCentavos: 500_000})
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(e.t), cli.ID, dominio.PedidoCobroCC{MontoCentavos: 300_000}); err != nil {
		e.t.Fatal(err)
	}
	e.avanzar()
	d.ingreso = e.mov(dominio.MovCajaIngreso, 1_000_000, "Cambio del banco", 0)
	e.avanzar()
	d.retiro = e.mov(dominio.MovCajaRetiro, 500_000, "Depósito en el banco", 0)
	e.avanzar()
	d.pagoProv = e.mov(dominio.MovCajaPagoProveedor, 4_000_000, "", d.sur)
	e.avanzar()
	return d
}

type filaOutbox struct {
	ID      int64
	Evento  string
	Payload string
	Estado  string
}

func (e *entornoCaja) outbox() []filaOutbox {
	e.t.Helper()
	filas, err := e.base.Lector().QueryContext(e.t.Context(), "SELECT id, evento, payload_json, estado FROM outbox ORDER BY id")
	if err != nil {
		e.t.Fatal(err)
	}
	defer filas.Close()
	var out []filaOutbox
	for filas.Next() {
		var f filaOutbox
		if err := filas.Scan(&f.ID, &f.Evento, &f.Payload, &f.Estado); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, f)
	}
	return out
}

// payloadCajon es CajonAperturaPedida publicado por contabilidad.
type payloadCajon struct {
	MovimientoID  *int64     `json:"movimiento_id"`
	DispositivoID int64      `json:"dispositivo_id"`
	VenceEn       *time.Time `json:"vence_en"`
}

// payloadCaja es CajaImpresionPedida.
type payloadCaja struct {
	Tipo           string     `json:"tipo"`
	MovimientoID   *int64     `json:"movimiento_id"`
	MovimientoTipo *string    `json:"movimiento_tipo"`
	TurnoID        int64      `json:"turno_id"`
	Hasta          *time.Time `json:"hasta"`
	Reimpresion    *bool      `json:"reimpresion"`
	DispositivoID  int64      `json:"dispositivo_id"`
	VenceEn        *time.Time `json:"vence_en"`
}

func decodificar[T any](e *entornoCaja, f filaOutbox) T {
	e.t.Helper()
	var p T
	if err := json.Unmarshal([]byte(f.Payload), &p); err != nil {
		e.t.Fatalf("payload de %s ilegible: %v (%s)", f.Evento, err, f.Payload)
	}
	return p
}

type filaAud struct {
	UsuarioID     int64
	AutorizadoPor *int64
	DispositivoID int64
	Entidad       string
	EntidadID     *int64
	Detalle       string
}

func (e *entornoCaja) auditorias(accion string) []filaAud {
	e.t.Helper()
	filas, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT usuario_id, autorizado_por, dispositivo_id,
		entidad, entidad_id, detalle_json FROM log_auditoria WHERE accion = ? ORDER BY id`, accion)
	if err != nil {
		e.t.Fatal(err)
	}
	defer filas.Close()
	var out []filaAud
	for filas.Next() {
		var f filaAud
		if err := filas.Scan(&f.UsuarioID, &f.AutorizadoPor, &f.DispositivoID, &f.Entidad, &f.EntidadID, &f.Detalle); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, f)
	}
	return out
}

// estadoTurno lee el estado y las columnas de cierre de caja_turno.
type estadoTurno struct {
	Estado                        string
	Esperado, Contado, Diferencia *int64
	Cierre                        *string
}

func (e *entornoCaja) turno(id int64) estadoTurno {
	e.t.Helper()
	var s estadoTurno
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT estado, esperado_efectivo_centavos,
		contado_efectivo_centavos, diferencia_centavos, cierre FROM caja_turno WHERE id = ?`, id).
		Scan(&s.Estado, &s.Esperado, &s.Contado, &s.Diferencia, &s.Cierre); err != nil {
		e.t.Fatal(err)
	}
	return s
}

// totalFilas cuenta lo que un rechazo no debe dejar: movimientos, outbox y auditoría de caja.
func (e *entornoCaja) totalFilas() [3]int {
	e.t.Helper()
	return [3]int{
		e.contar("SELECT count(*) FROM movimiento_caja"),
		e.contar("SELECT count(*) FROM outbox"),
		e.contar(`SELECT count(*) FROM log_auditoria WHERE accion IN
			('RETIRO_CAJA', 'INGRESO_CAJA', 'PAGO_PROVEEDOR', 'CIERRE_X', 'CIERRE_Z', 'CIERRE_REIMPRESO')`),
	}
}

func cents(v int64) dinero.Centavos { return dinero.Centavos(v) }

// mismoJSONParcial dice si el detalle JSON tiene clave = valor (número entero).
func mismoJSONParcial(detalle, clave string, valor int64) bool {
	var m map[string]any
	if json.Unmarshal([]byte(detalle), &m) != nil {
		return false
	}
	v, ok := m[clave].(float64)
	return ok && int64(v) == valor
}
