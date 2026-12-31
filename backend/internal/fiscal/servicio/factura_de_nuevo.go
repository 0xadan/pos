package servicio

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Volver a facturar un pago digital cuya factura se anuló entera (RF-38, RN-04, ADR 0124). Comparte con la «C» de nuevo
// el pedido, el PIN, la auditoría y la emisión.

var (
	errNotaSinAutorizar = &dominio.Error{Codigo: dominio.ErrNCPendiente.Codigo,
		Mensaje: "La nota de crédito todavía no está autorizada. Probá de nuevo en un rato."}
	errNotaRechazada = &dominio.Error{Codigo: dominio.ErrComprobanteRechazado.Codigo,
		Mensaje: "ARCA rechazó la nota de crédito: resolvela primero en Facturas pendientes."}
	errPlataYaFacturada = &dominio.Error{Codigo: ErrElegirTransferencia.Codigo,
		Mensaje: "Puede que esta plata ya esté en otra factura: no se facturó de nuevo. Buscá en Cobros recibidos otro cobro por el mismo monto."}
	errFaltaDocumento  = &dominio.Error{Codigo: dominio.ErrReceptorRequerido.Codigo, Mensaje: "Hay que poner el documento del cliente."}
	errPagoConOtroCuit = &dominio.Error{Codigo: dominio.CodigoDatosInvalidos,
		Mensaje: "La factura de un pago sale siempre con el CUIT de la cuenta que lo cobró."}
)

// RevisorPagos dice si la plata de un pago digital puede ser la de un cobro recibido que ya tiene factura (ADR 0114).
type RevisorPagos interface {
	PagoPorElegir(ctx context.Context, q db.Ejecutor, pagoID int64) (bool, error)
}

// ConRevisorPagos conecta el control de RevisorPagos; sin él no se rehace la factura de ningún pago.
func (s *Servicio) ConRevisorPagos(r RevisorPagos) *Servicio {
	s.rev = r
	return s
}

// PagoConFactura es un pago digital de la venta y sus facturas, en orden de id.
type PagoConFactura struct {
	Refacturable  // Ultima: por el pago entero y con el CUIT de la cuenta que lo cobró
	Medio, Cuenta string
	Facturas      []FacturaDePago
}

// FacturaDePago es una Factura C de un pago con lo que suman sus notas de crédito.
type FacturaDePago struct {
	dominio.Comprobante
	Notas                       dinero.Centavos // en cualquier estado
	NotasPendientes, Rechazadas int
}

// completar decide si el pago se puede volver a facturar, y deja en Ultima el receptor de la última anulada.
func (p *PagoConFactura) completar() error {
	var anulada, vigente *FacturaDePago
	for i := range p.Facturas {
		switch f := &p.Facturas[i]; f.Estado {
		case dominio.Descartado:
		case dominio.AnuladaConNC:
			anulada = f
		default:
			vigente = f
		}
	}
	switch {
	case vigente != nil && vigente.Notas >= vigente.MontoCentavos && vigente.Rechazadas > 0:
		return errNotaRechazada
	case vigente != nil && vigente.Notas >= vigente.MontoCentavos && vigente.NotasPendientes > 0:
		return errNotaSinAutorizar
	case anulada == nil:
		return errNadaAnulado
	case vigente != nil:
		p.MontoCentavos, p.UltimaNuevaID = 0, vigente.ID
		return nil
	case !p.Confirmada:
		return errVentaConDevolucion
	}
	p.Ultima.DocTipo, p.Ultima.DocNro, p.Ultima.CondicionIVAReceptor = anulada.DocTipo, anulada.DocNro, anulada.CondicionIVAReceptor
	return nil
}

// leerPagoRefacturable: MontoCentavos 0 = ya se volvió a facturar, con UltimaNuevaID.
func (s *Servicio) leerPagoRefacturable(ctx context.Context, q db.Ejecutor, ventaID, pagoID int64) (Refacturable, error) {
	pagos, err := s.repo.PagosConFactura(ctx, q, ventaID)
	if err != nil {
		return Refacturable{}, err
	}
	i := slices.IndexFunc(pagos, func(p PagoConFactura) bool { return p.Ultima.PagoID == pagoID })
	if i < 0 {
		return Refacturable{}, errNadaAnulado
	}
	if err := pagos[i].completar(); err != nil || pagos[i].MontoCentavos <= 0 {
		return pagos[i].Refacturable, err
	}
	if s.rev == nil {
		return Refacturable{}, errors.New("fiscal: falta el control de pagos para volver a facturar un pago")
	}
	duda, err := s.rev.PagoPorElegir(ctx, q, pagoID)
	if err != nil {
		return Refacturable{}, err
	}
	if duda {
		return Refacturable{}, errPlataYaFacturada
	}
	return pagos[i].Refacturable, nil
}

// opcionesDePagos lista los pagos que se pueden volver a facturar. Si no hay ninguno, dice por qué.
func (s *Servicio) opcionesDePagos(ctx context.Context, q db.Ejecutor, ventaID int64) ([]OpcionDeNuevo, error) {
	pagos, err := s.repo.PagosConFactura(ctx, q, ventaID)
	if err != nil {
		return nil, err
	}
	var out []OpcionDeNuevo
	motivo := errNadaAnulado
	for _, p := range pagos {
		if err := p.completar(); err != nil {
			e, ok := errors.AsType[*dominio.Error](err)
			if !ok {
				return nil, err
			}
			if motivo == errNadaAnulado {
				motivo = e
			}
			continue
		}
		if p.MontoCentavos > 0 {
			o := opcionDe(p.Refacturable)
			o.PagoID, o.Medio, o.Cuenta = p.Ultima.PagoID, p.Medio, p.Cuenta
			out = append(out, o)
		}
	}
	if len(out) == 0 {
		return nil, motivo
	}
	return out, nil
}

func opcionDe(r Refacturable) OpcionDeNuevo {
	u := r.Ultima
	return OpcionDeNuevo{MontoCentavos: r.MontoCentavos, CUIT: u.CUIT, Receptor: ReceptorEnmascarado{DocTipo: u.DocTipo,
		DocNroEnmascarado: dominio.EnmascararDocumento(fmt.Sprint(u.DocNro)), CondicionIVA: u.CondicionIVAReceptor}}
}

// armarPagoDeNuevo aplica el receptor corregido. El de un pago puede ser Consumidor Final (99/0/5) bajo el tope.
func (s *Servicio) armarPagoDeNuevo(ctx context.Context, q db.Ejecutor, r Refacturable, p PedidoFacturaDeNuevo) (dominio.Comprobante, error) {
	c := r.Ultima
	if c.CUIT == "" {
		return c, errCuitNoApto
	}
	if p.CUIT != "" && p.CUIT != c.CUIT {
		return c, errPagoConOtroCuit
	}
	if p.Receptor != nil && *p.Receptor == (dominio.Receptor{DocTipo: 99, DocNro: "0", CondicionIVA: 5}) {
		c.DocTipo, c.DocNro, c.CondicionIVAReceptor, p.Receptor = 99, 0, 5, nil
	}
	c, err := s.conReceptor(ctx, q, c, p.Receptor)
	if errors.Is(err, dominio.ErrReceptorRequerido) {
		return c, errFaltaDocumento
	}
	return c, err
}
