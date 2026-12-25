package servicio

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Nota de Crédito C por devolución (T-PC3-07, RF-38, CP-11, ADR 0044). La devolución de pos lee el plan antes del PIN
// (PlanNCEnLectura) y reserva las NC dentro de su propia transacción (ReservarNCEnTx): insertar la NC PendienteCAE es la
// reserva del saldo, y su emisión sale por el outbox (ComprobanteEmisionPedida). Nunca se llama a ARCA acá.

// Errores de bloqueo de una devolución (409).
var (
	ErrComprobantePendiente = dominio.ErrComprobantePendiente
	ErrComprobanteRechazado = dominio.ErrComprobanteRechazado
	ErrNCPendiente          = dominio.ErrNCPendiente
	ErrElegirTransferencia  = &dominio.Error{Codigo: "elegir_transferencia", Mensaje: "Primero elegí a qué transferencia corresponde este cobro, en Facturas pendientes."}
	ErrFacturacionEnCurso   = &dominio.Error{Codigo: "facturacion_en_curso", Mensaje: "La factura de esta venta se está generando. Probá de nuevo en unos segundos."}
	ErrFacturacionConError  = &dominio.Error{Codigo: "facturacion_con_error", Mensaje: "La factura de esta venta no se pudo generar. Revisá los CUIT de facturación y volvé a intentar."}
)

func errFaltaPuntoVenta(cuit string) *dominio.Error {
	return &dominio.Error{Codigo: "falta_punto_venta", Mensaje: "Al CUIT " + cuit +
		" le falta el punto de venta y la factura de esta venta no salió. Cargalo en la pantalla de CUIT de facturación y volvé a intentar."}
}

// DatosNC es lo que lee el repositorio para repartir y bloquear una devolución.
type DatosNC struct {
	Facturas       []dominio.FacturaNC // tipo 11 de la venta (cualquier estado), con su saldo reservable
	NCPendientes   int                 // NC de la venta en PendienteCAE
	NCRechazadas   int                 // NC de la venta en RechazadaARCA
	PagosAprobados map[string]int      // pagos digitales aprobados y sin devolver, por medio
}

// RepoNC persiste y lee lo de la NC por devolución.
type RepoNC interface {
	LeerNC(ctx context.Context, q db.Ejecutor, ventaID int64) (DatosNC, error)
	// InsertarNC crea la NC PendienteCAE copiando CUIT, PV, venta y receptor de la factura.
	InsertarNC(ctx context.Context, tx db.Ejecutor, asociadoID int64, monto dinero.Centavos, ahora time.Time) (int64, error)
	VincularNC(ctx context.Context, tx db.Ejecutor, devolucionID, comprobanteID, ncID int64, monto dinero.Centavos, ahora time.Time) error
	// NCVentaPorClave y RegistrarNCVenta son la Nota de Crédito sin devolución (ADR 0093).
	NCVentaPorClave(ctx context.Context, q db.Ejecutor, clave string) (NCVentaGuardada, bool, error)
	RegistrarNCVenta(ctx context.Context, tx db.Ejecutor, g NCVentaGuardada, clave string, usuarioID, duenoID int64, ahora time.Time) error
	// NC de la factura de un cobro de cuenta y «C» de nuevo (ADR 0109).
	LeerNCCuenta(ctx context.Context, q db.Ejecutor, comprobanteID int64) (DatosNCCobro, error)
	NCCuentaPorClave(ctx context.Context, q db.Ejecutor, clave string) (NCVentaGuardada, bool, error)
	RegistrarNCCuenta(ctx context.Context, tx db.Ejecutor, g NCVentaGuardada, clave string, usuarioID, duenoID int64, ahora time.Time) error
	LeerRefacturable(ctx context.Context, q db.Ejecutor, ventaID int64) (Refacturable, error)
	// PagosConFactura son los pagos digitales aprobados de la venta con sus Facturas C, las de su cobro recibido incluidas.
	PagosConFactura(ctx context.Context, q db.Ejecutor, ventaID int64) ([]PagoConFactura, error)
	// InsertarCDeNuevo usa de c la venta, el pago, el CUIT, el receptor y el monto; el punto de venta es el vigente del CUIT.
	InsertarCDeNuevo(ctx context.Context, tx db.Ejecutor, c dominio.Comprobante, ahora time.Time) (int64, error)
	// RubrosQueFaltan son los nombres de los rubros de la venta que el CUIT no factura (sin rubros cargados factura todos).
	RubrosQueFaltan(ctx context.Context, q db.Ejecutor, ventaID int64, cuit string) ([]string, error)
	// LeerNCCobro lee la factura de un cobro recibido y sus NC (RF-81, ADR 0048).
	LeerNCCobro(ctx context.Context, q db.Ejecutor, cobroID int64) (DatosNCCobro, error)
}

// ConFacturacionNC conecta la facturación de ventas (manejador y outbox) con el servicio para que la devolución calcule
// los bloqueos de facturación en curso y publique la emisión de la NC (RF-38, E1/V3).
func (s *Servicio) ConFacturacionNC(m *ManejadorFacturacion, pub PublicadorOutbox) *Servicio {
	s.fact, s.pub = m, pub
	return s
}

// PedidoNC es una devolución vista desde la NC.
type PedidoNC struct {
	VentaID int64
	// Total: devolución total o que deja la venta sin remanente (una NC por factura, por su saldo).
	Total      bool
	Tramos     []dominio.TramoNC
	Disponible map[string]dinero.Centavos // lo que queda por devolver por medio, antes de esta devolución
}

// NCReservada es una NC creada (PendienteCAE) por una devolución.
type NCReservada struct {
	ID, ComprobanteID int64
	MontoCentavos     dinero.Centavos
}

// ResultadoNC es lo que reservó una devolución. FacturacionConError: el evento de facturación quedó en ERROR y la
// devolución sale sin NC (E1).
type ResultadoNC struct {
	Notas               []NCReservada
	FacturacionConError bool
}

// PlanNCEnLectura hace todas las comprobaciones de la devolución (bloqueos y reparto) sin escribir; sirve para frenarla
// antes de pedir el PIN.
func (s *Servicio) PlanNCEnLectura(ctx context.Context, q db.Ejecutor, p PedidoNC) error {
	_, _, err := s.evaluarNC(ctx, q, p)
	return err
}

// ReservarNCEnTx repite las comprobaciones dentro de la transacción de la devolución (la escritura única de SQLite
// serializa) y reserva el saldo: inserta cada NC PendienteCAE, la vincula a la devolución y publica su emisión.
func (s *Servicio) ReservarNCEnTx(ctx context.Context, tx db.Ejecutor, devolucionID int64, p PedidoNC) (ResultadoNC, error) {
	planes, conError, err := s.evaluarNC(ctx, tx, p)
	if err != nil || conError {
		return ResultadoNC{FacturacionConError: conError}, err
	}
	if len(planes) > 0 && s.pub == nil {
		return ResultadoNC{}, fmt.Errorf("fiscal: publicador de outbox sin configurar para las notas de crédito")
	}
	ahora := s.reloj.Ahora()
	var out ResultadoNC
	for _, pl := range planes {
		id, err := s.repo.InsertarNC(ctx, tx, pl.ComprobanteID, pl.MontoCentavos, ahora)
		if err != nil {
			return ResultadoNC{}, err
		}
		if err := s.repo.VincularNC(ctx, tx, devolucionID, pl.ComprobanteID, id, pl.MontoCentavos, ahora); err != nil {
			return ResultadoNC{}, err
		}
		// Sin datos personales: solo el id del comprobante.
		if err := publicarEmision(ctx, s.pub, tx, id); err != nil {
			return ResultadoNC{}, err
		}
		out.Notas = append(out.Notas, NCReservada{ID: id, ComprobanteID: pl.ComprobanteID, MontoCentavos: pl.MontoCentavos})
	}
	return out, nil
}

func (s *Servicio) evaluarNC(ctx context.Context, q db.Ejecutor, p PedidoNC) ([]dominio.NCPlan, bool, error) {
	datos, err := s.repo.LeerNC(ctx, q, p.VentaID)
	if err != nil {
		return nil, false, err
	}
	estados := make([]dominio.EstadoComprobante, 0, len(datos.Facturas))
	for _, f := range datos.Facturas {
		estados = append(estados, f.Estado)
	}
	if err := dominio.BloqueoNC(estados, datos.NCRechazadas, datos.NCPendientes); err != nil {
		return nil, false, err
	}
	if s.fact != nil {
		bloqueo, conError, err := s.fact.bloqueoDeVenta(ctx, q, p.VentaID)
		if err != nil {
			return nil, false, err
		}
		if bloqueo != nil {
			return nil, false, bloqueo
		}
		if conError {
			return nil, true, nil
		}
	}
	planes, err := dominio.RepartirNC(dominio.EntradaNC{
		Total: p.Total, Facturas: datos.Facturas, PagosAprobados: datos.PagosAprobados, Disponible: p.Disponible, Tramos: p.Tramos,
	})
	return planes, false, err
}

// bloqueoDeVenta mira los eventos de facturación de la venta que siguen abiertos (VentaConfirmada y
// VentaFacturacionPedida con política) y calcula, con el mismo cálculo del manejador, si crearían un comprobante (E1).
// Devuelve el bloqueo (nil si no hay) o conError si un evento quedó en ERROR y crearía un comprobante (la devolución
// sale sin NC). Nunca escribe. Un cálculo que falla (CUIT sin alta) es facturacion_con_error, no un error interno.
func (m *ManejadorFacturacion) bloqueoDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (bloqueo *dominio.Error, conError bool, err error) {
	filas, err := q.QueryContext(ctx, `SELECT estado, payload_json, COALESCE(ultimo_error, '') FROM outbox
		WHERE estado <> 'PROCESADO' AND evento IN ('VentaConfirmada', 'VentaFacturacionPedida')
		AND json_extract(payload_json, '$.venta_id') = ? ORDER BY id`, ventaID)
	if err != nil {
		return nil, false, fmt.Errorf("fiscal: leer los eventos de facturación: %w", err)
	}
	type abierto struct {
		estado, payload, ultimoError string
	}
	var eventos []abierto
	for filas.Next() {
		var a abierto
		if err := filas.Scan(&a.estado, &a.payload, &a.ultimoError); err != nil {
			filas.Close()
			return nil, false, err
		}
		eventos = append(eventos, a)
	}
	if err := filas.Err(); err != nil {
		filas.Close()
		return nil, false, err
	}
	filas.Close()

	var enCurso, falla bool
	var sinPV []string
	for _, ev := range eventos {
		var p struct {
			VentaID        int64  `json:"venta_id"`
			Politica       string `json:"politica"`
			FacturarManual bool   `json:"facturar_manual"`
			CuitFactura    string `json:"cuit_factura"`
			TopeCentavos   *int64 `json:"tope_centavos"`
		}
		if json.Unmarshal([]byte(ev.payload), &p) != nil || p.VentaID <= 0 || p.Politica == "" {
			continue // sin política no se factura nunca (ADR 0040)
		}
		pl, err := m.planVenta(ctx, q, m.politicaCallada(), p.VentaID, p.FacturarManual, p.CuitFactura, p.TopeCentavos)
		if err != nil {
			// El cálculo mismo falla (por ejemplo, un CUIT sin alta): no es un 500, es un error de facturación.
			slog.Warn("fiscal: no se pudo calcular la facturación de la venta", "venta_id", ventaID)
			if ev.estado == "ERROR" {
				conError = true
			} else {
				falla = true
			}
			continue
		}
		if pl.retenido {
			return ErrElegirTransferencia, false, nil
		}
		if len(pl.crear) == 0 && !pl.faltaPV {
			continue // no crearía nada: no bloquea
		}
		switch {
		case ev.estado == "ERROR":
			conError = true
		case pl.faltaPV:
			sinPV = append(sinPV, pl.sinPV...)
		case ev.ultimoError != "":
			falla = true
		default:
			enCurso = true
		}
	}
	switch {
	case len(sinPV) > 0:
		slices.Sort(sinPV)
		return errFaltaPuntoVenta(sinPV[0]), false, nil
	case falla:
		return ErrFacturacionConError, false, nil
	case enCurso:
		return ErrFacturacionEnCurso, false, nil
	}
	return nil, conError, nil
}
