// Package fiscal conecta hardware/servicio (FuenteFacturas y RegistroEntrega) con fiscal/servicio y el outbox, sin que
// hardware conozca el módulo fiscal (T-PC3-06, RF-55, RN-13).
package fiscal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	hwdominio "pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
)

// Fuente implementa servicio.FuenteFacturas y servicio.RegistroEntrega.
type Fuente struct {
	base   *db.Base
	svc    *fiscalservicio.Servicio
	prueba bool
	gancho func(etapa string) // solo pruebas: corre entre las lecturas del snapshot
}

// Etapas del gancho de pruebas de FacturasDeVenta.
const (
	EtapaTrasEvento = "tras_evento"
	EtapaTrasLista  = "tras_lista"
)

// ConGancho fija un gancho que FacturasDeVenta llama tras leer el evento y tras leer la lista (para forzar un
// intercalado en las pruebas). En producción no se usa.
func (f *Fuente) ConGancho(g func(etapa string)) *Fuente { f.gancho = g; return f }

func (f *Fuente) enGancho(etapa string) {
	if f.gancho != nil {
		f.gancho(etapa)
	}
}

var (
	_ servicio.FuenteFacturas  = (*Fuente)(nil)
	_ servicio.RegistroEntrega = (*Fuente)(nil)
)

// Nuevo arma la fuente.
func Nuevo(b *db.Base, svc *fiscalservicio.Servicio) *Fuente { return &Fuente{base: b, svc: svc} }

// EnEntorno fija el modo de ARCA: fuera de producción, cada factura sale marcada como de prueba.
func (f *Fuente) EnEntorno(modoARCA string) *Fuente {
	f.prueba = modoARCA != fiscaldominio.EntornoProduccion
	return f
}

// MarcarImpresos delega en fiscal: marca IMPRESO en la transacción que cierra el evento.
func (f *Fuente) MarcarImpresos(ctx context.Context, tx db.Ejecutor, ids []int64, sobrescribir bool) error {
	return f.svc.MarcarImpresos(ctx, tx, ids, sobrescribir)
}

// emisionConFalla dice si el evento de emisión del comprobante ya falló alguna vez. «estado <> 'PROCESADO'» no cambia
// el resultado (ninguna de las fallas es de un evento procesado): repite la condición del índice outbox_abiertos para
// no recorrer todo el outbox en cada impresión (auditoría 2026-12-26, B-018).
func emisionConFalla(ctx context.Context, q db.Ejecutor, comprobanteID int64) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM outbox WHERE evento = 'ComprobanteEmisionPedida' AND estado <> 'PROCESADO'
		AND json_extract(payload_json, '$.comprobante_id') = ?
		AND (estado = 'ERROR' OR (estado != 'PROCESADO' AND ultimo_error IS NOT NULL)
			OR (estado = 'PENDIENTE' AND intentos > 0) OR (estado = 'EN_PROCESO' AND intentos > 1))`, comprobanteID).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("hardware: leer el evento de emisión: %w", err)
	}
	return n > 0, nil
}

// FacturasDeVenta devuelve el estado de la facturación de la venta y sus Facturas C con CAE, en orden de id.
// facturacionEventoID 0 (reimpresión) cuenta como resuelta: no hay evento que esperar. La factura de un cobro recibido
// unido a la venta entra solo en la reimpresión: no la pidió esta venta, así que el ticket ni la espera ni la imprime solo.
func (f *Fuente) FacturasDeVenta(ctx context.Context, ventaID, facturacionEventoID int64) (servicio.FacturasVenta, error) {
	var out servicio.FacturasVenta
	var lista []fiscalservicio.ComprobanteVenta
	var eventoConError bool
	// Una sola lectura (mismo snapshot) y el evento antes que la lista: si el evento ya estaba PROCESADO, la lista
	// seguro incluye lo que creó (si no, el ticket saldría sin factura dándola por resuelta).
	err := f.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if facturacionEventoID == 0 {
			out.Resuelta = true
		} else {
			ok, err := outbox.EstaProcesado(ctx, q, facturacionEventoID)
			if err != nil {
				return err
			}
			out.Resuelta = ok
			var e sql.NullString
			err = q.QueryRowContext(ctx, `SELECT ultimo_error FROM outbox WHERE id = ?`, facturacionEventoID).Scan(&e)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("hardware: leer el evento de facturación: %w", err)
			}
			// «omitido_receptor» no es una falla: un pago quedó sin factura a propósito y el ticket espera el CAE de los demás.
			eventoConError = e.Valid && e.String != "" && e.String != fiscaldominio.CierreOmitidoReceptor
		}
		f.enGancho(EtapaTrasEvento)
		var err error
		if lista, err = f.svc.ComprobantesDeVentaEn(ctx, q, ventaID); err != nil {
			return err
		}
		if facturacionEventoID != 0 {
			lista = slices.DeleteFunc(lista, func(c fiscalservicio.ComprobanteVenta) bool { return c.CobroRecibidoID != 0 })
		}
		viejas, err := reemplazadas(ctx, q, ventaID)
		if err != nil {
			return err
		}
		lista = slices.DeleteFunc(lista, func(c fiscalservicio.ComprobanteVenta) bool { return viejas[c.ID] })
		f.enGancho(EtapaTrasLista)
		for _, c := range lista {
			if c.TipoCbte != 11 || c.Estado != fiscaldominio.PendienteCAE { // las NC no cuentan para el ticket (T-PC3-07)
				continue
			}
			// Fallas previas a reservar el número (TA, último autorizado, serie ocupada) quedan en el evento de
			// emisión y no suben `intentos` del comprobante. La emisión corre en otro carril (ADR 0074): la toma ya suma
			// el intento, así que el primero EN_PROCESO es ARCA contestando y no una falla.
			falla, err := emisionConFalla(ctx, q, c.ID)
			if err != nil {
				return err
			}
			if falla {
				eventoConError = true
			}
			// Serie ocupada: otro comprobante de la misma serie tiene número sin CAE e intentos > 0 (incierto o
			// incidente). El outbox deja ese evento sin error (SeguirEn), así que se mira la serie, no el evento.
			var n int
			if err := q.QueryRowContext(ctx, `SELECT count(*) FROM comprobante_fiscal o JOIN comprobante_fiscal c
				ON o.cuit = c.cuit AND o.punto_venta = c.punto_venta AND o.tipo_cbte = c.tipo_cbte AND o.id <> c.id
				WHERE c.id = ? AND o.estado = 'PendienteCAE' AND o.numero IS NOT NULL AND o.cae IS NULL AND o.intentos > 0`,
				c.ID).Scan(&n); err != nil {
				return fmt.Errorf("hardware: leer la serie: %w", err)
			}
			if n > 0 {
				eventoConError = true
			}
		}
		return nil
	})
	if err != nil {
		return out, err
	}
	out.ConError = eventoConError
	var ticket int64
	for _, c := range lista {
		switch {
		case c.TipoCbte != 11:
		case c.Estado == fiscaldominio.PendienteCAE:
			out.Pendientes++
			if c.Intentos > 0 {
				out.ConError = true
			}
		case c.CAE != "":
			if ticket == 0 {
				if ticket, err = f.numeroTicket(ctx, ventaID); err != nil {
					return out, err
				}
			}
			fi, err := f.armar(ctx, c, ticket)
			if err != nil {
				return out, err
			}
			out.Facturas = append(out.Facturas, fi)
		}
	}
	return out, nil
}

// reemplazadas son las facturas anuladas enteras de los pagos de la venta que se volvieron a hacer (ADR 0124). No salen con
// las demás: queda la nueva, y la vieja se imprime de a una con Factura.
func reemplazadas(ctx context.Context, q db.Ejecutor, ventaID int64) (map[int64]bool, error) {
	filas, err := q.QueryContext(ctx, `SELECT c.id FROM pago p
		JOIN comprobante_fiscal c ON c.tipo_cbte = 11 AND c.estado = 'AnuladaConNC'
			AND (c.pago_id = p.id OR c.cobro_recibido_id IN (SELECT r.id FROM cobro_recibido r WHERE r.pago_id = p.id))
		WHERE p.venta_id = ? AND EXISTS (SELECT 1 FROM comprobante_fiscal h WHERE h.pago_id = p.id AND h.tipo_cbte = 11
			AND h.id > c.id AND h.estado <> 'Descartado')`, ventaID)
	if err != nil {
		return nil, fmt.Errorf("hardware: leer las facturas rehechas: %w", err)
	}
	defer filas.Close()
	out := map[int64]bool{}
	for filas.Next() {
		var id int64
		if err := filas.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, filas.Err()
}

// FacturasDePago devuelve el estado de la facturación de un pago de cuenta corriente y su Factura C con CAE (la suya o
// la del cobro recibido ligado, RN-23.3). facturacionEventoID 0 cuenta como resuelta.
func (f *Fuente) FacturasDePago(ctx context.Context, pagoID, facturacionEventoID int64) (servicio.FacturasVenta, error) {
	out := servicio.FacturasVenta{Resuelta: facturacionEventoID == 0}
	var ids []int64
	err := f.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if facturacionEventoID != 0 {
			ok, err := outbox.EstaProcesado(ctx, q, facturacionEventoID)
			if err != nil {
				return err
			}
			out.Resuelta = ok
			var e sql.NullString
			err = q.QueryRowContext(ctx, `SELECT ultimo_error FROM outbox WHERE id = ?`, facturacionEventoID).Scan(&e)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("hardware: leer el evento de facturación: %w", err)
			}
			out.ConError = e.Valid && e.String != "" && e.String != fiscaldominio.CierreOmitidoReceptor
		}
		filas, err := q.QueryContext(ctx, `SELECT id FROM comprobante_fiscal WHERE tipo_cbte = 11 AND (pago_id = ?1
			OR cobro_recibido_id IN (SELECT id FROM cobro_recibido WHERE pago_id = ?1)) ORDER BY id`, pagoID)
		if err != nil {
			return fmt.Errorf("hardware: leer las facturas del pago: %w", err)
		}
		defer filas.Close()
		for filas.Next() {
			var id int64
			if err := filas.Scan(&id); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		return filas.Err()
	})
	if err != nil {
		return out, err
	}
	for _, id := range ids {
		c, err := f.svc.ComprobanteDe(ctx, id)
		if err != nil {
			return out, err
		}
		switch {
		case c.Estado == fiscaldominio.PendienteCAE:
			out.Pendientes++
			out.ConError = out.ConError || c.Intentos > 0
		case c.CAE != "":
			fi, err := f.armar(ctx, c, 0)
			if err != nil {
				return out, err
			}
			out.Facturas = append(out.Facturas, fi)
		}
	}
	return out, nil
}

// Factura devuelve una Factura C o una Nota de Crédito C con CAE; error si no existe, no tiene CAE o no es de una venta.
func (f *Fuente) Factura(ctx context.Context, comprobanteID int64) (servicio.FacturaImprimible, error) {
	c, err := f.svc.ComprobanteDe(ctx, comprobanteID)
	if err != nil {
		return servicio.FacturaImprimible{}, err
	}
	if (c.TipoCbte != 11 && c.TipoCbte != 13) || c.CAE == "" {
		return servicio.FacturaImprimible{}, hwdominio.ErrFacturaSinCAE
	}
	if c.VentaID == 0 {
		return servicio.FacturaImprimible{}, errors.New("hardware: la factura no es de una venta")
	}
	ticket, err := f.numeroTicket(ctx, c.VentaID)
	if err != nil {
		return servicio.FacturaImprimible{}, err
	}
	return f.armar(ctx, c, ticket)
}

func (f *Fuente) numeroTicket(ctx context.Context, ventaID int64) (int64, error) {
	var n int64
	err := f.base.EnLectura(ctx, func(q db.Ejecutor) error {
		return q.QueryRowContext(ctx, `SELECT numero_ticket FROM venta WHERE id = ?`, ventaID).Scan(&n)
	})
	if err != nil {
		return 0, fmt.Errorf("hardware: leer el número de ticket de la venta %d: %w", ventaID, err)
	}
	return n, nil
}

func (f *Fuente) armar(ctx context.Context, c fiscalservicio.ComprobanteVenta, ticket int64) (servicio.FacturaImprimible, error) {
	cond := c.CondicionIVAReceptor
	if cond == 0 {
		cond = 5
	}
	nombre, err := f.svc.NombreCondicionIVA(ctx, cond)
	if err != nil {
		return servicio.FacturaImprimible{}, err
	}
	var asoc *hwdominio.AsociadoFactura
	if c.TipoCbte == 13 && c.Asociado != nil {
		asoc = &hwdominio.AsociadoFactura{TipoCbte: c.Asociado.Tipo, PuntoVenta: c.Asociado.PtoVta, Numero: c.Asociado.Nro}
	}
	return servicio.FacturaImprimible{ComprobanteID: c.ID, Impresa: c.Entrega == fiscaldominio.EntregaImpreso, Datos: hwdominio.DatosFactura{
		TipoCbte: c.TipoCbte, Asociado: asoc,
		RazonSocial: c.RazonSocial, CUIT: c.CUIT, IIBB: c.IIBB, Domicilio: c.Domicilio, InicioActividades: c.InicioActividades,
		PuntoVenta: c.PuntoVenta, Numero: c.Numero, FechaCbte: c.FechaCbte, DocTipo: c.DocTipo, DocNro: c.DocNro,
		CondicionIVAID: cond, CondicionIVA: nombre, NumeroTicket: ticket, MontoCentavos: c.MontoCentavos,
		CAE: c.CAE, CAEVto: c.CAEVto, URLQR: c.URLQR, Prueba: f.prueba,
	}}, nil
}
