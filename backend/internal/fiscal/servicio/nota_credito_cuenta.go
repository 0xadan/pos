package servicio

import (
	"context"
	"errors"
	"strings"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// Correcciones de facturas que no nacen de una venta cerrada (ADR 0109): la Nota de Crédito de la factura de un cobro de
// cuenta y la «C» de nuevo sobre una venta cuya «C» se anuló. PIN del Dueño y auditoría; nunca se llama a ARCA acá.

// Acciones de auditoría de RN-21.
const (
	AccionNotaCreditoCuenta = "NOTA_CREDITO_COBRO_CUENTA"
	AccionFacturaDeNuevo    = "FACTURA_C_DE_NUEVO"
)

var (
	errNoEsFacturaDeCuenta = &dominio.Error{Codigo: dominio.CodigoNoExiste, Mensaje: "Esa factura no es de un cobro de cuenta."}
	errNadaAnulado         = &dominio.Error{Codigo: "nada_para_facturar", Mensaje: "Esa venta no tiene nada anulado para volver a facturar."}
	errVentaConDevolucion  = &dominio.Error{Codigo: "venta_con_devolucion", Mensaje: "Esa venta tiene devoluciones: no se puede volver a facturar."}
)

// Refacturable es lo que queda para volver a facturar de una venta.
type Refacturable struct {
	Confirmada    bool
	MontoCentavos dinero.Centavos
	UltimaNuevaID int64 // la última «C» hecha de nuevo; 0 = ninguna
}

// NotaCreditoCuenta anula (total o parcial) la factura de un cobro de cuenta. Repetir el envío devuelve la primera.
func (s *Servicio) NotaCreditoCuenta(ctx context.Context, cbteID int64, p PedidoNCVenta) (ResultadoNCVenta, error) {
	p.Motivo = strings.TrimSpace(p.Motivo)
	switch {
	case p.Clave == "":
		return ResultadoNCVenta{}, errNCClaveFalta
	case !claveValida(p.Clave):
		return ResultadoNCVenta{}, &dominio.Error{Codigo: dominio.CodigoDatosInvalidos, Mensaje: "La clave de la solicitud no es válida."}
	case p.MontoCentavos < 0 || p.MontoCentavos > dinero.MaxImporteCentavos:
		return ResultadoNCVenta{}, errNCMonto
	case p.Motivo == "":
		return ResultadoNCVenta{}, errNCMotivo
	}
	motivo, err := motivoValido(p.Motivo)
	if err != nil {
		return ResultadoNCVenta{}, err
	}
	p.Motivo = motivo
	if s.pub == nil {
		return ResultadoNCVenta{}, errors.New("fiscal: publicador de outbox sin configurar para las notas de crédito")
	}
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		_, _, err := s.evaluarNCCuenta(ctx, q, cbteID, p)
		return err
	}); err != nil {
		return ResultadoNCVenta{}, err
	}
	disp, op, dueno, err := s.verificarPINPara(ctx, p.PIN, AccionNotaCreditoCuenta)
	if err != nil {
		return ResultadoNCVenta{}, err
	}
	var out ResultadoNCVenta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		previa, monto, err := s.evaluarNCCuenta(ctx, tx, cbteID, p)
		if err != nil {
			return err
		}
		if previa != nil {
			out = ResultadoNCVenta{NCVentaGuardada: *previa, Repetida: true}
			return nil
		}
		ahora := s.reloj.Ahora()
		id, err := s.repo.InsertarNC(ctx, tx, cbteID, monto, ahora)
		if err != nil {
			return err
		}
		g := NCVentaGuardada{ComprobanteID: cbteID, NCID: id, MontoCentavos: monto, Total: p.MontoCentavos == 0,
			Motivo: p.Motivo, Estado: string(dominio.PendienteCAE)}
		if err := s.repo.RegistrarNCCuenta(ctx, tx, g, p.Clave, op, dueno, ahora); err != nil {
			return err
		}
		if err := s.publicarEmision(ctx, tx, id); err != nil {
			return err
		}
		out = ResultadoNCVenta{NCVentaGuardada: g}
		return s.auditarComprobante(ctx, tx, AccionNotaCreditoCuenta, op, dueno, disp.ID, id, map[string]any{
			"factura_id": cbteID, "monto_centavos": int64(monto), "total": g.Total, "motivo": p.Motivo,
		})
	})
	if err != nil {
		return ResultadoNCVenta{}, err
	}
	return out, nil
}

func (s *Servicio) evaluarNCCuenta(ctx context.Context, q db.Ejecutor, cbteID int64, p PedidoNCVenta) (*NCVentaGuardada, dinero.Centavos, error) {
	g, ok, err := s.repo.NCCuentaPorClave(ctx, q, p.Clave)
	if err != nil {
		return nil, 0, err
	}
	if ok {
		if !p.repite(g, 0, cbteID) {
			return nil, 0, errNCClaveRepetida
		}
		return &g, 0, nil
	}
	d, err := s.repo.LeerNCCuenta(ctx, q, cbteID)
	if err != nil {
		return nil, 0, err
	}
	if !d.Existe {
		return nil, 0, errNoEsFacturaDeCuenta
	}
	if err := dominio.BloqueoNC([]dominio.EstadoComprobante{dominio.EstadoComprobante(d.Estado)}, d.NCRechazadas, d.NCPendientes); err != nil {
		return nil, 0, err
	}
	monto := p.MontoCentavos
	if monto == 0 {
		monto = dinero.Centavos(d.SaldoCentavos)
	}
	if d.SaldoCentavos <= 0 || int64(monto) > d.SaldoCentavos {
		return nil, 0, errNCSinSaldo
	}
	return nil, monto, nil
}

// FacturaDeNuevo es la «C» que vuelve a salir por lo anulado.
type FacturaDeNuevo struct {
	ComprobanteID int64
	MontoCentavos dinero.Centavos
	Repetida      bool
}

// FacturarDeNuevoVenta saca otra «C» por lo que se anuló con Nota de Crédito y todavía no se volvió a facturar. No
// mueve plata. Repetirlo devuelve la que ya salió.
func (s *Servicio) FacturarDeNuevoVenta(ctx context.Context, ventaID int64, pin registro.Secreto) (FacturaDeNuevo, error) {
	if s.pub == nil {
		return FacturaDeNuevo{}, errors.New("fiscal: publicador de outbox sin configurar para las facturas")
	}
	evaluar := func(q db.Ejecutor) (Refacturable, error) {
		r, err := s.repo.LeerRefacturable(ctx, q, ventaID)
		switch {
		case err != nil:
			return r, err
		case r.MontoCentavos <= 0 && r.UltimaNuevaID == 0:
			return r, errNadaAnulado
		case r.MontoCentavos > 0 && !r.Confirmada:
			return r, errVentaConDevolucion
		}
		return r, nil
	}
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error { _, err := evaluar(q); return err }); err != nil {
		return FacturaDeNuevo{}, err
	}
	disp, op, dueno, err := s.verificarPINPara(ctx, pin, AccionFacturaDeNuevo)
	if err != nil {
		return FacturaDeNuevo{}, err
	}
	var out FacturaDeNuevo
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		r, err := evaluar(tx)
		if err != nil {
			return err
		}
		if r.MontoCentavos <= 0 {
			out = FacturaDeNuevo{ComprobanteID: r.UltimaNuevaID, Repetida: true}
			return nil
		}
		id, err := s.repo.InsertarCDeNuevo(ctx, tx, ventaID, r.MontoCentavos, s.reloj.Ahora())
		if err != nil {
			return err
		}
		if id == 0 {
			return &dominio.Error{Codigo: "falta_punto_venta", Mensaje: "A ese CUIT le falta el punto de venta."}
		}
		if err := s.publicarEmision(ctx, tx, id); err != nil {
			return err
		}
		out = FacturaDeNuevo{ComprobanteID: id, MontoCentavos: r.MontoCentavos}
		return s.auditarComprobante(ctx, tx, AccionFacturaDeNuevo, op, dueno, disp.ID, id, map[string]any{
			"venta_id": ventaID, "monto_centavos": int64(r.MontoCentavos),
		})
	})
	if err != nil {
		return FacturaDeNuevo{}, err
	}
	return out, nil
}
