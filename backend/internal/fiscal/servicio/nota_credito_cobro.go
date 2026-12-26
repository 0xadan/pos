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

// Nota de Crédito C de un cobro recibido desde la pantalla de cobros (RF-81, RF-38, ADR 0048): reglas de ADR 0044 con
// la reserva de saldo por inserción. PIN del Dueño y auditoría NOTA_CREDITO_COBRO (RN-21). Nunca se llama a ARCA acá.

// AccionNotaCreditoCobro es la acción de auditoría de RN-21.
const AccionNotaCreditoCobro = "NOTA_CREDITO_COBRO"

var (
	errCobroNoExiste   = &dominio.Error{Codigo: dominio.CodigoNoExiste, Mensaje: "Ese cobro no existe."}
	errCobroSinFactura = &dominio.Error{Codigo: "cobro_sin_factura", Mensaje: "Ese cobro no tiene una factura propia para anular."}
	errNCPorDevolucion = &dominio.Error{Codigo: "nc_por_devolucion", Mensaje: "Ese cobro no tiene factura propia: la factura es de su venta (la nota de crédito sale por la devolución) o de su cobro de deuda."}
	errNCMonto         = &dominio.Error{Codigo: dominio.CodigoDatosInvalidos, Mensaje: "El monto de la nota de crédito no es válido."}
	errNCSinSaldo      = &dominio.Error{Codigo: dominio.CodigoDatosInvalidos, Mensaje: "Esa factura admite como máximo el saldo que queda sin anular."}
)

// DatosNCCobro es lo que lee el repositorio para la NC de un cobro recibido.
type DatosNCCobro struct {
	Existe         bool
	TieneFactura   bool // factura tipo 11 vigente con cobro_recibido_id
	FacturaDeVenta bool // sin factura propia, pero el cobro está vinculado a un pago facturado por la venta
	FacturaID      int64
	Estado         string
	MontoCentavos  int64
	SaldoCentavos  int64 // monto − NC en PendienteCAE o FacturadaCAE
	NCPendientes   int
	NCRechazadas   int
}

// PedidoNCCobro es la NC pedida; MontoCentavos 0 = total (el saldo que queda).
type PedidoNCCobro struct {
	PIN           registro.Secreto
	MontoCentavos dinero.Centavos
	// Motivo es opcional (hasta 200 letras) y queda en la auditoría, con los documentos enmascarados.
	Motivo string
}

// ResultadoNCCobro es la NC creada (PendienteCAE).
type ResultadoNCCobro struct {
	NCID          int64
	MontoCentavos dinero.Centavos
}

// evaluarNCCobro hace los bloqueos y calcula el monto: la misma lógica en la lectura y en la transacción.
func (s *Servicio) evaluarNCCobro(ctx context.Context, q db.Ejecutor, cobroID int64, pedido dinero.Centavos) (DatosNCCobro, dinero.Centavos, error) {
	d, err := s.repo.LeerNCCobro(ctx, q, cobroID)
	if err != nil {
		return d, 0, err
	}
	switch {
	case !d.Existe:
		return d, 0, errCobroNoExiste
	case !d.TieneFactura && d.FacturaDeVenta:
		return d, 0, errNCPorDevolucion
	case !d.TieneFactura:
		return d, 0, errCobroSinFactura
	}
	if err := dominio.BloqueoNC([]dominio.EstadoComprobante{dominio.EstadoComprobante(d.Estado)}, d.NCRechazadas, d.NCPendientes); err != nil {
		return d, 0, err
	}
	monto := pedido
	if monto == 0 {
		monto = dinero.Centavos(d.SaldoCentavos)
	}
	if d.SaldoCentavos <= 0 || int64(monto) > d.SaldoCentavos {
		return d, 0, errNCSinSaldo
	}
	return d, monto, nil
}

// NotaCreditoCobro emite (por el outbox) la NC total o parcial de la factura de un cobro recibido.
func (s *Servicio) NotaCreditoCobro(ctx context.Context, cobroID int64, p PedidoNCCobro) (ResultadoNCCobro, error) {
	if p.MontoCentavos < 0 {
		return ResultadoNCCobro{}, errNCMonto
	}
	var motivo string
	if strings.TrimSpace(p.Motivo) != "" {
		var err error
		if motivo, err = motivoValido(p.Motivo); err != nil {
			return ResultadoNCCobro{}, err
		}
	}
	if s.pub == nil {
		return ResultadoNCCobro{}, errors.New("fiscal: publicador de outbox sin configurar para las notas de crédito")
	}
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		_, _, err := s.evaluarNCCobro(ctx, q, cobroID, p.MontoCentavos)
		return err
	}); err != nil {
		return ResultadoNCCobro{}, err
	}
	disp, op, dueno, err := s.verificarPINPara(ctx, p.PIN, AccionNotaCreditoCobro)
	if err != nil {
		return ResultadoNCCobro{}, err
	}
	var out ResultadoNCCobro
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		d, monto, err := s.evaluarNCCobro(ctx, tx, cobroID, p.MontoCentavos)
		if err != nil {
			return err
		}
		id, err := s.repo.InsertarNC(ctx, tx, d.FacturaID, monto, s.reloj.Ahora())
		if err != nil {
			return err
		}
		if err := s.publicarEmision(ctx, tx, id); err != nil {
			return err
		}
		out = ResultadoNCCobro{NCID: id, MontoCentavos: monto}
		detalle := map[string]any{
			"cobro_recibido_id": cobroID, "factura_id": d.FacturaID, "monto_centavos": int64(monto), "total": p.MontoCentavos == 0,
		}
		if motivo != "" {
			detalle["motivo"] = motivo
		}
		return s.auditarComprobante(ctx, tx, AccionNotaCreditoCobro, op, dueno, disp.ID, id, detalle)
	})
	return out, err
}
