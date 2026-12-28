package servicio

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/outbox"
)

// Facturación de un cobro recibido sin venta (RF-81, RN-23, ADR 0047): una Factura C a Consumidor Final por su monto y con
// el CUIT de la cuenta. Todo se decide dentro de la transacción que cierra el evento; nunca se llama a ARCA acá.

// RevisorCobros es lo que pagos comprueba antes de emitir la factura automática de un cobro recibido (ADR 0114).
type RevisorCobros interface {
	// ComprobarDevolucion corre fuera de toda transacción (pregunta a Mercado Pago); con una espera, se reintenta después.
	ComprobarDevolucion(ctx context.Context, cobroID int64) (time.Duration, error)
	// FrenarSiDuplica corre en la transacción que crearía el comprobante; true si dejó el cobro a revisar.
	FrenarSiDuplica(ctx context.Context, tx db.Ejecutor, cobroID int64) (bool, error)
}

// ConRevisorCobros conecta el último control de la factura automática.
func (m *ManejadorFacturacion) ConRevisorCobros(r RevisorCobros) *ManejadorFacturacion {
	m.revisorCobros = r
	return m
}

type decisionCobro struct {
	accion dominio.AccionCobro
	cierre string
	estado string
	cobro  dominio.CobroRecibidoAFacturar
}

func (m *ManejadorFacturacion) evaluarCobro(ctx context.Context, q db.Ejecutor, cobroID int64, manual bool, tope *int64) (decisionCobro, error) {
	var (
		c                        dominio.CobroAEvaluar
		cuit, tipo, fecha        string
		monto, devuelto          int64
		vinculado, activa, tiene int
		habilitado, yaCobrado    int
		desde                    sql.NullString
	)
	err := q.QueryRowContext(ctx, `SELECT cr.estado, cr.tipo, cr.monto_centavos, cr.monto_devuelto_centavos, cr.fecha_pago, cr.pago_id IS NOT NULL,
			cc.cuit, cc.facturar_automatico, cc.facturar_desde,
			EXISTS (SELECT 1 FROM comprobante_fiscal f WHERE f.cobro_recibido_id = cr.id AND f.tipo_cbte = 11),
			cc.rubro_id IS NOT NULL AND (NOT EXISTS (SELECT 1 FROM cuit_rubro r WHERE r.cuit = cc.cuit)
				OR EXISTS (SELECT 1 FROM cuit_rubro r WHERE r.cuit = cc.cuit AND r.rubro_id = cc.rubro_id))
,
			EXISTS (SELECT 1 FROM intento_cobro i WHERE i.estado = 'Aprobado'
					AND CAST(json_extract(i.respuesta_json, '$.id_externo') AS TEXT) = cr.id_externo)
				OR EXISTS (SELECT 1 FROM intento_cobro_cc i WHERE i.estado = 'Aprobado'
					AND CAST(json_extract(i.respuesta_json, '$.id_externo') AS TEXT) = cr.id_externo)
				OR EXISTS (SELECT 1 FROM pago p WHERE p.id_externo = cr.id_externo AND p.movimiento_cc_id IS NOT NULL)
		FROM cobro_recibido cr JOIN cuenta_cobro cc ON cc.id = cr.cuenta_cobro_id WHERE cr.id = ?`, cobroID).
		Scan(&c.Estado, &tipo, &monto, &devuelto, &fecha, &vinculado, &cuit, &activa, &desde, &tiene, &habilitado, &yaCobrado)
	if errors.Is(err, sql.ErrNoRows) {
		return decisionCobro{accion: dominio.CobroOmitir, cierre: dominio.CierreOmitidoCobro}, nil
	}
	if err != nil {
		return decisionCobro{}, fmt.Errorf("fiscal: leer el cobro recibido: %w", err)
	}
	c.Existe, c.Tipo, c.MontoCentavos, c.MontoDevuelto = true, tipo, dinero.Centavos(monto), dinero.Centavos(devuelto)
	c.YaCobrado = yaCobrado == 1
	c.Vinculado, c.CuentaActiva, c.TieneComprobante, c.RubroHabilitado = vinculado == 1, activa == 1, tiene == 1, habilitado == 1
	c.Manual, c.TopeCentavos = manual, tope
	if c.FechaPago, err = db.LeerFecha(fecha); err != nil {
		return decisionCobro{}, err
	}
	if desde.Valid {
		t, err := db.LeerFecha(desde.String)
		if err != nil {
			return decisionCobro{}, err
		}
		c.FacturarDesde = &t
	}
	accion, cierre := dominio.EvaluarCobroRecibido(c, m.reloj.Ahora())
	return decisionCobro{accion: accion, cierre: cierre, estado: c.Estado,
		cobro: dominio.CobroRecibidoAFacturar{CobroID: cobroID, CuitCuenta: cuit, MontoCentavos: c.MontoCentavos - c.MontoDevuelto}}, nil
}

// pedidoCobroRecibidoFacturacion es lo que se lee de CobroRecibidoFacturacionPedida (pagos).
type pedidoCobroRecibidoFacturacion struct {
	CobroID      int64  `json:"cobro_recibido_id"`
	Manual       bool   `json:"manual"`
	TopeCentavos *int64 `json:"tope_centavos"`
}

// manejarCobroRecibido: el cobro pasa a AFacturar en la misma transacción que crea el comprobante (no al encolar).
func (m *ManejadorFacturacion) manejarCobroRecibido(ctx context.Context, ev outbox.Evento) (outbox.Resultado, error) {
	var p pedidoCobroRecibidoFacturacion
	if err := json.Unmarshal(ev.Payload, &p); err != nil || p.CobroID <= 0 {
		return cerrarIlegible(ev)
	}
	var previo decisionCobro
	var plan plan
	revisar := !p.Manual && m.revisorCobros != nil
	if revisar {
		var sinPV bool
		if err := m.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
			if previo, err = m.evaluarCobro(ctx, q, p.CobroID, false, p.TopeCentavos); err != nil || previo.accion != dominio.CobroFacturar {
				return err
			}
			// Sin punto de venta no hay qué emitir: no se le pregunta nada a Mercado Pago.
			pl, err := m.armar(ctx, q, []dominio.ComprobanteAPedir{dominio.DecidirCobroRecibido(previo.cobro)}, true)
			sinPV = pl.faltaPV
			return err
		}); err != nil {
			return outbox.Resultado{}, err
		}
		if previo.accion == dominio.CobroFacturar && !sinPV {
			espera, err := m.revisorCobros.ComprobarDevolucion(ctx, p.CobroID)
			if err != nil || espera > 0 {
				return outbox.Resultado{SeguirEn: espera}, err
			}
		}
	}
	if err := m.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		if previo, err = m.evaluarCobro(ctx, q, p.CobroID, p.Manual, p.TopeCentavos); err != nil {
			return err
		}
		if previo.accion == dominio.CobroFacturar {
			plan, err = m.armar(ctx, q, []dominio.ComprobanteAPedir{dominio.DecidirCobroRecibido(previo.cobro)}, true)
		}
		return err
	}); err != nil {
		return outbox.Resultado{}, err
	}
	res := outbox.Resultado{Aplicar: func(ctx context.Context, tx db.Ejecutor) error {
		ahora, err := m.evaluarCobro(ctx, tx, p.CobroID, p.Manual, p.TopeCentavos)
		if err != nil {
			return err
		}
		switch {
		case ahora.accion == dominio.CobroARevisar && ahora.estado == "Recibido":
			return pasarCobro(ctx, tx, p.CobroID, "ARevisar")
		case ahora.accion != dominio.CobroFacturar || previo.accion != dominio.CobroFacturar:
			return nil
		}
		if revisar {
			if frenado, err := m.revisorCobros.FrenarSiDuplica(ctx, tx, p.CobroID); err != nil || frenado {
				return err
			}
		}
		if plan.faltaPV {
			return nil
		}
		pl, err := m.armar(ctx, tx, []dominio.ComprobanteAPedir{dominio.DecidirCobroRecibido(ahora.cobro)}, true)
		if err != nil {
			return err
		}
		if pl.faltaPV {
			return errPuntoVentaCambio
		}
		for _, c := range pl.crear {
			id, err := m.insertar(ctx, tx, c)
			if err != nil {
				return err
			}
			if err := pasarCobro(ctx, tx, p.CobroID, "AFacturar"); err != nil {
				return err
			}
			if err := publicarEmision(ctx, m.pub, tx, id); err != nil {
				return err
			}
		}
		return nil
	}}
	switch {
	case previo.accion != dominio.CobroFacturar:
		res.Cierre = previo.cierre
	case plan.faltaPV:
		slog.Warn("facturación: a un CUIT le falta el punto de venta; el comprobante espera", "evento_id", ev.ID,
			"evento", ev.Tipo, "espera", EsperaPuntoVentaFaltante.String())
		res.SeguirEn = EsperaPuntoVentaFaltante
	}
	return res, nil
}

// pasarCobro cambia el estado del cobro (7.4) desde Recibido o ARevisar; con otro estado es un error (reintenta).
func pasarCobro(ctx context.Context, tx db.Ejecutor, id int64, hacia string) error {
	r, err := tx.ExecContext(ctx, `UPDATE cobro_recibido SET estado = ? WHERE id = ? AND pago_id IS NULL AND estado IN ('Recibido', 'ARevisar')`, hacia, id)
	if err != nil {
		return fmt.Errorf("fiscal: pasar el cobro %d a %s: %w", id, hacia, err)
	}
	if n, err := r.RowsAffected(); err != nil || n != 1 {
		return fmt.Errorf("fiscal: el cobro %d cambió antes de facturarlo", id)
	}
	return nil
}
