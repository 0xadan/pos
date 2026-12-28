package servicio

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/reloj"
)

// Manejador de facturación (T-PC3-04, RN-01, RN-04, RN-16, CU-02 paso 1, ADR 0040). Crea los comprobantes
// PendienteCAE de una venta o de un cobro de cuenta corriente y pide su emisión; nunca llama a ARCA.

// Eventos que crean los comprobantes PendienteCAE.
const (
	// EventoVentaFacturacionPedida: {venta_id, politica, facturar_manual, cuit_factura}; lo publica el repartidor de pos.
	EventoVentaFacturacionPedida = "VentaFacturacionPedida"
	// EventoCobroCCFacturacionPedida: {pago_id}; lo publica contabilidad en Alt+W digital.
	EventoCobroCCFacturacionPedida = "CobroCCFacturacionPedida"
	// EventoCobroRecibidoFacturacionPedida: {cobro_recibido_id, manual, tope_centavos}; lo publica pagos (poller o «Facturar»), ADR 0047.
	EventoCobroRecibidoFacturacionPedida = "CobroRecibidoFacturacionPedida"
)

// EsperaPuntoVentaFaltante es lo que espera el evento mientras a un CUIT le falta el punto de venta (dec. 6).
const EsperaPuntoVentaFaltante = 5 * time.Minute

// EsperaTransferencia es cada cuánto se mira si ya se eligió la transferencia de un pago retenido (ADR 0084).
const EsperaTransferencia = time.Minute

// pagoRetenido: el pago p puede ser un cobro recibido que ya se facturó y falta elegir cuál (RN-23.3, ADR 0084).
const pagoRetenido = `(p.id_externo IS NULL AND EXISTS (SELECT 1 FROM transferencia_a_elegir t WHERE t.pago_id = p.id AND t.ninguna_en IS NULL))`

// facturadoPorSuCobro: la plata del pago p ya salió con la factura de su cobro recibido. Anulada entera con Nota de
// Crédito deja de contar (con NC parcial sigue contando, ADR 0109).
const facturadoPorSuCobro = `EXISTS (SELECT 1 FROM cobro_recibido cr JOIN comprobante_fiscal cf ON cf.cobro_recibido_id = cr.id
	WHERE cr.pago_id = p.id AND cf.tipo_cbte = 11 AND cf.estado <> 'AnuladaConNC')`

// cuitDelCobro: el CUIT de la cuenta donde entró de verdad la plata del pago p, si se unió a un cobro recibido; puede ser
// otra que la anotada, y factura siempre la que cobró (RN-16, RN-23.5). Vacío si no está unido.
const cuitDelCobro = `(SELECT cq.cuit FROM cobro_recibido cr JOIN cuenta_cobro cq ON cq.id = cr.cuenta_cobro_id WHERE cr.pago_id = p.id)`

// errPuntoVentaCambio: entre la lectura y el cierre del evento un CUIT perdió el punto de venta; se reintenta.
var errPuntoVentaCambio = errors.New("fiscal: un CUIT perdió el punto de venta antes de crear el comprobante")

// PublicadorOutbox publica eventos en la transacción de quien llama (lo cumple *outbox.Outbox).
type PublicadorOutbox interface {
	Publicar(ctx context.Context, tx db.Ejecutor, tipo string, payload any) (int64, error)
}

// ManejadorFacturacion crea los comprobantes de VentaFacturacionPedida, CobroCCFacturacionPedida y CobroRecibidoFacturacionPedida.
type ManejadorFacturacion struct {
	base  *db.Base
	pol   dominio.PoliticaFacturacion
	pub   PublicadorOutbox
	reloj reloj.Reloj
	// revisorCobros es el último control de la factura automática de un cobro (nil en pruebas de otra cosa).
	revisorCobros RevisorCobros
	// sinCUIT recuerda los pagos de cuentas sin CUIT ya avisados: un único Warn por pago, aunque el evento se reintente.
	sinCUIT sync.Map
}

var _ outbox.Manejador = (*ManejadorFacturacion)(nil)

// NuevoManejadorFacturacion arma el manejador.
func NuevoManejadorFacturacion(b *db.Base, pol dominio.PoliticaFacturacion, pub PublicadorOutbox, r reloj.Reloj) *ManejadorFacturacion {
	return &ManejadorFacturacion{base: b, pol: pol, pub: pub, reloj: r}
}

// Registrar suma los tres eventos al outbox, sin tope de intentos. Los de una venta o un cobro de cuenta van en el carril
// de la caja: no llaman a la red y tienen que quedar resueltos antes del ticket, que sale detrás por id (ADR 0043 y 0074).
// El de un cobro recibido no tiene ticket y puede preguntarle a Mercado Pago: va en el fiscal (ADR 0114).
func (m *ManejadorFacturacion) Registrar(o *outbox.Outbox) {
	o.Registrar(EventoVentaFacturacionPedida, m, outbox.Politica{MaxIntentos: outbox.SinTope})
	o.Registrar(EventoCobroCCFacturacionPedida, m, outbox.Politica{MaxIntentos: outbox.SinTope})
	o.Registrar(EventoCobroRecibidoFacturacionPedida, m, outbox.Politica{MaxIntentos: outbox.SinTope, Carril: outbox.CarrilFiscal})
}

// plan es lo que falta crear y si algún CUIT espera su punto de venta.
type plan struct {
	crear   []pedidoConPV
	faltaPV bool
	// retenido: hay un pago que espera que se elija su transferencia; los demás se facturan igual.
	retenido bool
	sinPV    []string // CUIT del comercio a los que les falta el punto de venta (para el mensaje de la devolución)
	// esperanPV: lo que se crearía si esos CUIT tuvieran punto de venta.
	esperanPV []dominio.ComprobanteAPedir
	// omitidos: pagos sin comprobante por falta de receptor sobre el tope de RN-09 (T-PC3-08, pendiente 2).
	omitidos int
}

type pedidoConPV struct {
	dominio.ComprobanteAPedir
	PuntoVenta int
}

// pedidoVentaFacturacion y pedidoCobroCCFacturacion son lo que este módulo lee de VentaFacturacionPedida (pos) y de
// CobroCCFacturacionPedida (contabilidad); cmd/server/contratos_campos_test.go compara sus campos con los del emisor.
type pedidoVentaFacturacion struct {
	VentaID        int64  `json:"venta_id"`
	Politica       string `json:"politica"`
	FacturarManual bool   `json:"facturar_manual"`
	CuitFactura    string `json:"cuit_factura"`
	TopeCentavos   *int64 `json:"tope_centavos"`
}

type pedidoCobroCCFacturacion struct {
	PagoID       int64  `json:"pago_id"`
	TopeCentavos *int64 `json:"tope_centavos"`
}

// cerrarIlegible cierra sin facturar un pedido que no se puede leer y lo deja en el registro (solo id y tipo).
func cerrarIlegible(ev outbox.Evento) (outbox.Resultado, error) {
	slog.Warn("facturación: pedido ilegible, se cierra sin facturar", "evento_id", ev.ID, "evento", ev.Tipo)
	return outbox.Resultado{}, nil
}

// Manejar decide en Resultado.Aplicar, en la transacción que cierra el evento. Un evento sin política (formato
// anterior a T-PC3-04) o ilegible se cierra sin facturar.
func (m *ManejadorFacturacion) Manejar(ctx context.Context, ev outbox.Evento) (outbox.Resultado, error) {
	var calcular func(ctx context.Context, q db.Ejecutor, pol dominio.PoliticaFacturacion) (plan, error)
	switch ev.Tipo {
	case EventoVentaFacturacionPedida:
		var p pedidoVentaFacturacion
		if err := json.Unmarshal(ev.Payload, &p); err != nil || p.VentaID <= 0 || p.Politica == "" {
			return cerrarIlegible(ev)
		}
		calcular = func(ctx context.Context, q db.Ejecutor, pol dominio.PoliticaFacturacion) (plan, error) {
			return m.planVenta(ctx, q, pol, p.VentaID, p.FacturarManual, p.CuitFactura, p.TopeCentavos)
		}
	case EventoCobroRecibidoFacturacionPedida:
		return m.manejarCobroRecibido(ctx, ev)
	case EventoCobroCCFacturacionPedida:
		var p pedidoCobroCCFacturacion
		if err := json.Unmarshal(ev.Payload, &p); err != nil || p.PagoID <= 0 {
			return cerrarIlegible(ev)
		}
		calcular = func(ctx context.Context, q db.Ejecutor, pol dominio.PoliticaFacturacion) (plan, error) {
			return m.planCC(ctx, q, pol, p.PagoID, p.TopeCentavos)
		}
	default:
		return outbox.Resultado{}, fmt.Errorf("fiscal: evento %q no es de facturación", ev.Tipo)
	}

	// El cálculo corre dos veces (lectura y aplicación): la lectura va callada para que el aviso de la política salga una vez.
	polLectura := m.politicaCallada()
	var previo plan
	if err := m.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		previo, err = calcular(ctx, q, polLectura)
		return err
	}); err != nil {
		return outbox.Resultado{}, err
	}
	res := outbox.Resultado{Aplicar: func(ctx context.Context, tx db.Ejecutor) error {
		p, err := calcular(ctx, tx, m.pol)
		if err != nil {
			return err
		}
		if p.faltaPV && !previo.faltaPV {
			return errPuntoVentaCambio
		}
		for _, c := range p.crear {
			id, err := m.insertar(ctx, tx, c)
			if err != nil {
				return err
			}
			if err := publicarEmision(ctx, m.pub, tx, id); err != nil {
				return err
			}
		}
		return nil
	}}
	if previo.omitidos > 0 && !previo.faltaPV && !previo.retenido {
		// No es una falla: el evento cierra con un código fijo y queda a la vista en «Facturación pendiente».
		res.Cierre = dominio.CierreOmitidoReceptor
	}
	if previo.faltaPV {
		slog.Warn("facturación: a un CUIT le falta el punto de venta; el comprobante espera", "evento_id", ev.ID,
			"evento", ev.Tipo, "espera", EsperaPuntoVentaFaltante.String())
		res.SeguirEn = EsperaPuntoVentaFaltante
	}
	if previo.retenido {
		res.SeguirEn = EsperaTransferencia
	}
	return res, nil
}

// politicaCallada es la política sin log: el cálculo de solo lectura no repite el aviso.
func (m *ManejadorFacturacion) politicaCallada() dominio.PoliticaFacturacion {
	if pd, ok := m.pol.(dominio.PoliticaDigitales); ok {
		pd.Log = slog.New(slog.DiscardHandler)
		return pd
	}
	return m.pol
}

// planVenta lee los pagos de la venta, aplica la política y descarta lo que ya tiene comprobante (en cualquier estado; el cobro recibido ya facturado y descartado tampoco se refactura).
func (m *ManejadorFacturacion) planVenta(ctx context.Context, q db.Ejecutor, pol dominio.PoliticaFacturacion, ventaID int64, manual bool, cuitFactura string, tope *int64) (plan, error) {
	filas, err := q.QueryContext(ctx, `SELECT p.id, p.medio, p.monto_centavos, COALESCE(`+cuitDelCobro+`, cc.cuit, ''),
			`+facturadoPorSuCobro+`, `+pagoRetenido+`
		FROM pago p LEFT JOIN cuenta_cobro cc ON cc.id = p.cuenta_cobro_id
		WHERE p.venta_id = ? AND p.devolucion_id IS NULL AND p.estado = 'APROBADO' ORDER BY p.id`, ventaID)
	if err != nil {
		return plan{}, fmt.Errorf("fiscal: leer pagos de la venta: %w", err)
	}
	var retenido bool
	venta := dominio.VentaAFacturar{VentaID: ventaID, FacturarManual: manual, CuitFactura: cuitFactura, TopeCentavos: tope}
	for filas.Next() {
		var pg dominio.PagoAFacturar
		var monto int64
		var ya int
		var espera bool
		if err := filas.Scan(&pg.ID, &pg.Medio, &monto, &pg.CuitCuenta, &ya, &espera); err != nil {
			filas.Close()
			return plan{}, err
		}
		if espera {
			retenido = true
			continue
		}
		pg.MontoCentavos, pg.CobroRecibidoFacturado = dinero.Centavos(monto), ya == 1
		venta.Pagos = append(venta.Pagos, pg)
	}
	if err := filas.Err(); err != nil {
		filas.Close()
		return plan{}, err
	}
	filas.Close()
	// Lo del fiado que ya se facturó por adelantado al cobrar de más no sale de nuevo en la «C» (ADR 0097).
	var anticipo int64
	if err := q.QueryRowContext(ctx, anticipoFacturado, ventaID).Scan(&anticipo); err != nil {
		return plan{}, fmt.Errorf("fiscal: leer lo facturado por adelantado: %w", err)
	}
	venta.AnticipoFacturado = dinero.Centavos(anticipo)
	// El receptor de la venta (migración 0021) se copia a cada comprobante al crearlo; el documento nunca va al log.
	var tipo, cond sql.NullInt64
	var nro sql.NullString
	if err := q.QueryRowContext(ctx, `SELECT receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva FROM venta WHERE id = ?`,
		ventaID).Scan(&tipo, &nro, &cond); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return plan{}, fmt.Errorf("fiscal: leer el receptor de la venta: %w", err)
	}
	if tipo.Valid && nro.Valid && cond.Valid {
		venta.Receptor = &dominio.Receptor{DocTipo: int(tipo.Int64), DocNro: nro.String, CondicionIVA: int(cond.Int64)}
	}
	p, err := m.armar(ctx, q, pol.Decidir(venta), false)
	p.omitidos, p.retenido = len(dominio.Omitidos(venta)), retenido
	return p, err
}

// anticipoFacturado: lo que el fiado de la venta ya tenía facturado cuando nació, cubierto con saldo a favor. Si ese cobro
// se anula después, sigue sin entrar en la «C»: lo vuelve a facturar el cobro correcto (cargo_cc_facturacion, ADR 0126).
const anticipoFacturado = `SELECT COALESCE(SUM(i.monto_centavos), 0) FROM imputacion_cc i
	JOIN movimiento_cc m ON m.id = i.cargo_movimiento_id
	WHERE m.venta_id = ? AND m.tipo = 'CARGO' AND i.facturable = 1 AND i.abono_movimiento_id < i.cargo_movimiento_id
	AND (EXISTS (SELECT 1 FROM pago a JOIN cobro_cc_excedente e ON e.pago_id = a.id WHERE a.movimiento_cc_id = i.abono_movimiento_id AND e.facturado = 1)
		OR EXISTS (SELECT 1 FROM ajuste_cc_facturado x WHERE x.movimiento_id = i.abono_movimiento_id))`

// planCC lee el abono y lo facturable imputado, y aplica la política.
// El receptor guardado en el movimiento del abono (migración 0022) se copia al comprobante; el documento nunca va al log.
func (m *ManejadorFacturacion) planCC(ctx context.Context, q db.Ejecutor, pol dominio.PoliticaFacturacion, pagoID int64, tope *int64) (plan, error) {
	var cuit string
	var facturable int64
	var yaFacturado, retenido bool
	var tipo, cond sql.NullInt64
	var nro sql.NullString
	err := q.QueryRowContext(ctx, `SELECT COALESCE(`+cuitDelCobro+`, NULLIF(cc.cuit, ''), (SELECT f.cuit_factura FROM cobro_cc_factura f WHERE f.pago_id = p.id), ''),
			(SELECT g.monto_centavos FROM cobro_cc_facturable g WHERE g.pago_id = p.id), -- 0 si el cobro se anuló
			`+facturadoPorSuCobro+`, `+pagoRetenido+`,
			mc.receptor_doc_tipo, mc.receptor_doc_nro, mc.receptor_condicion_iva
		FROM pago p LEFT JOIN cuenta_cobro cc ON cc.id = p.cuenta_cobro_id
		JOIN movimiento_cc mc ON mc.id = p.movimiento_cc_id
		WHERE p.id = ? AND p.movimiento_cc_id IS NOT NULL AND p.estado = 'APROBADO'`, pagoID).Scan(&cuit, &facturable, &yaFacturado, &retenido, &tipo, &nro, &cond)
	if errors.Is(err, sql.ErrNoRows) {
		return plan{}, nil
	}
	if err != nil {
		return plan{}, fmt.Errorf("fiscal: leer el cobro de cuenta corriente: %w", err)
	}
	if retenido {
		return plan{retenido: facturable > 0}, nil
	}
	if yaFacturado {
		// RN-23.3, RN-04: la misma plata ya salió con la factura de su cobro recibido. Si esa factura es por más que lo
		// facturable de la deuda, queda como está y lo avisa la conciliación (RF-89).
		return plan{}, nil
	}
	pago := dominio.PagoCC{PagoID: pagoID, CuitCuenta: cuit, TopeCentavos: tope}
	if tipo.Valid && nro.Valid && cond.Valid {
		pago.Receptor = &dominio.Receptor{DocTipo: int(tipo.Int64), DocNro: nro.String, CondicionIVA: int(cond.Int64)}
	}
	c := pol.DecidirCC(pago, dinero.Centavos(facturable))
	if c == nil {
		if facturable > 0 { // sobre el tope y sin receptor: queda en «Omitidos», no se pierde en silencio
			return plan{omitidos: 1}, nil
		}
		return plan{}, nil
	}
	return m.armar(ctx, q, []dominio.ComprobanteAPedir{*c}, true)
}

// armar quita lo que ya existe y busca el punto de venta de cada CUIT: sin él, ese comprobante espera.
//
// Un comprobante sin CUIT es un error (el evento reintenta y queda a la vista) cuando la marca de facturado ya está
// puesta: la C de efectivo/fiado (sin pago) y el cobro de cuenta corriente (cc). Para el pago digital de una cuenta
// sin CUIT se avisa y se sigue. Un CUIT que no existe (no está dado de alta; no se filtra por activo, RN-16) también es error, distinto de «falta el PV».
func (m *ManejadorFacturacion) armar(ctx context.Context, q db.Ejecutor, pedidos []dominio.ComprobanteAPedir, cc bool) (plan, error) {
	var p plan
	for _, c := range pedidos {
		existe, err := yaTieneComprobante(ctx, q, c)
		if err != nil {
			return plan{}, err
		}
		if existe {
			continue
		}
		if c.CUIT == "" && (cc || c.PagoID == 0) {
			return plan{}, fmt.Errorf("fiscal: falta el CUIT del comprobante (venta %d, pago %d)", c.VentaID, c.PagoID)
		}
		if c.CUIT == "" {
			if _, ya := m.sinCUIT.LoadOrStore(c.PagoID, struct{}{}); !ya {
				slog.Warn("facturación: el comprobante no tiene CUIT; no se crea", "venta_id", c.VentaID, "pago_id", c.PagoID)
			}
			continue
		}
		var pv sql.NullInt64
		err = q.QueryRowContext(ctx, `SELECT punto_venta FROM cuit_monotributo WHERE cuit = ?`, c.CUIT).Scan(&pv)
		if errors.Is(err, sql.ErrNoRows) {
			return plan{}, fmt.Errorf("fiscal: el CUIT %s no está dado de alta para facturar", c.CUIT)
		}
		if err != nil {
			return plan{}, fmt.Errorf("fiscal: leer el punto de venta: %w", err)
		}
		if !pv.Valid {
			p.faltaPV = true
			p.sinPV = append(p.sinPV, c.CUIT)
			p.esperanPV = append(p.esperanPV, c)
			continue
		}
		p.crear = append(p.crear, pedidoConPV{ComprobanteAPedir: c, PuntoVenta: int(pv.Int64)})
	}
	return p, nil
}

// yaTieneComprobante: un pago, una factura tipo 11 y una C por venta, en cualquier estado (incluido Descartado,
// para no recrear lo que T-PC3-08 descartó).
func yaTieneComprobante(ctx context.Context, q db.Ejecutor, c dominio.ComprobanteAPedir) (bool, error) {
	var n int
	var err error
	if c.CobroRecibidoID != 0 {
		err = q.QueryRowContext(ctx, `SELECT count(*) FROM comprobante_fiscal WHERE cobro_recibido_id = ? AND tipo_cbte = 11`, c.CobroRecibidoID).Scan(&n)
	} else if c.PagoID != 0 {
		err = q.QueryRowContext(ctx, `SELECT count(*) FROM comprobante_fiscal WHERE pago_id = ? AND tipo_cbte = 11`, c.PagoID).Scan(&n)
	} else {
		err = q.QueryRowContext(ctx, `SELECT count(*) FROM comprobante_fiscal
			WHERE venta_id = ? AND tipo_cbte = 11 AND pago_id IS NULL AND cobro_recibido_id IS NULL`, c.VentaID).Scan(&n)
	}
	if err != nil {
		return false, fmt.Errorf("fiscal: buscar el comprobante: %w", err)
	}
	return n > 0, nil
}

func (m *ManejadorFacturacion) insertar(ctx context.Context, tx db.Ejecutor, c pedidoConPV) (int64, error) {
	var venta, pago, cobro any
	if c.CobroRecibidoID != 0 {
		cobro = c.CobroRecibidoID
	}
	if c.VentaID != 0 {
		venta = c.VentaID
	}
	if c.PagoID != 0 {
		pago = c.PagoID
	}
	f := db.Fecha(m.reloj.Ahora())
	r, err := tx.ExecContext(ctx, `INSERT INTO comprobante_fiscal (venta_id, pago_id, cobro_recibido_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
			condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 11, ?, ?, ?, ?, 'PendienteCAE', 0, ?, ?)`,
		venta, pago, cobro, c.CUIT, c.PuntoVenta, c.Receptor.DocTipo, c.Receptor.DocNro, c.Receptor.CondicionIVA,
		int64(c.MontoCentavos), f, f)
	if err != nil {
		return 0, fmt.Errorf("fiscal: crear el comprobante: %w", err)
	}
	return r.LastInsertId()
}
