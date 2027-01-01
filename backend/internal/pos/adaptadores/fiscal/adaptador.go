// Package fiscal conecta pos/servicio.CuitsFacturables con fiscal/servicio sin que pos importe fiscal (ADR 0040).
package fiscal

import (
	"context"
	"errors"

	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	posdominio "pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Adaptador implementa pos/servicio.CuitsFacturables sobre *fiscalservicio.Servicio.
type Adaptador struct{ svc *fiscalservicio.Servicio }

var (
	_ servicio.CuitsFacturables  = (*Adaptador)(nil)
	_ servicio.ComprobantesVenta = (*Adaptador)(nil)
	_ servicio.NotasCredito      = (*Adaptador)(nil)
)

// Nuevo arma el adaptador.
func Nuevo(svc *fiscalservicio.Servicio) *Adaptador { return &Adaptador{svc: svc} }

// CuitsParaFacturar lista los CUIT con certificado y punto de venta.
func (a *Adaptador) CuitsParaFacturar(ctx context.Context, q db.Ejecutor) ([]servicio.CuitFacturable, error) {
	cs, err := a.svc.CuitsParaFacturar(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]servicio.CuitFacturable, 0, len(cs))
	for _, c := range cs {
		out = append(out, servicio.CuitFacturable{CUIT: c.CUIT, RazonSocial: c.RazonSocial})
	}
	return out, nil
}

// RubrosHabilitados delega en fiscal/servicio; vacío = el CUIT factura todo (RF-54, dec. 2).
func (a *Adaptador) RubrosHabilitados(ctx context.Context, q db.Ejecutor, cuit string) ([]int64, error) {
	return a.svc.RubrosHabilitados(ctx, q, cuit)
}

// CondicionesIVA devuelve los Id de la caché persistida o el respaldo {1, 4, 5, 6}. No consulta a ARCA (dec. 8).
func (a *Adaptador) CondicionesIVA(ctx context.Context, q db.Ejecutor) ([]int, error) {
	cs, err := a.svc.CondicionesIVA(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]int, 0, len(cs))
	for _, c := range cs {
		out = append(out, c.ID)
	}
	return out, nil
}

// SugerenciaTope delega en fiscal/servicio: lee la base local y nunca consulta a ARCA (T-PC3-09).
func (a *Adaptador) SugerenciaTope(ctx context.Context, q db.Ejecutor) (servicio.SugerenciaTope, error) {
	s, err := a.svc.SugerenciaTope(ctx, q)
	if err != nil {
		return servicio.SugerenciaTope{}, err
	}
	out := servicio.SugerenciaTope{CuitSugerido: s.CuitSugerido, Niveles: make([]servicio.NivelTopeCuit, 0, len(s.Niveles))}
	for _, n := range s.Niveles {
		x := servicio.NivelTopeCuit{CUIT: n.CUIT, Nivel: string(n.Nivel)}
		if n.PorcentajePB != nil {
			pb := int64(*n.PorcentajePB)
			x.PorcentajePB = &pb
		}
		out.Niveles = append(out.Niveles, x)
	}
	return out, nil
}

// ComprobanteImprimible verifica que el comprobante sea de la venta y tenga CAE (botón "Imprimir factura", RF-55).
// No es de esa venta o no existe: ErrNoExiste; sin CAE: ErrComprobanteSinCAE.
func (a *Adaptador) ComprobanteImprimible(ctx context.Context, q db.Ejecutor, ventaID, comprobanteID int64) error {
	c, ok, err := a.svc.ObtenerComprobante(ctx, q, comprobanteID)
	if err != nil {
		return err
	}
	if !ok || c.VentaID != ventaID {
		return posdominio.ErrNoExiste
	}
	if (c.TipoCbte != 11 && c.TipoCbte != 13) || c.CAE == "" {
		return posdominio.ErrComprobanteSinCAE
	}
	return nil
}

// Planificar hace los bloqueos y el reparto de la NC en lectura, sin escribir (RF-38).
func (a *Adaptador) Planificar(ctx context.Context, q db.Ejecutor, p servicio.PedidoNotaCredito) error {
	return traducir(a.svc.PlanNCEnLectura(ctx, q, pedidoFiscal(p)))
}

// Emitiria dice si la devolución saldría con Nota de Crédito, sin escribir.
func (a *Adaptador) Emitiria(ctx context.Context, q db.Ejecutor, p servicio.PedidoNotaCredito) (bool, error) {
	hay, err := a.svc.HayNCEnLectura(ctx, q, pedidoFiscal(p))
	return hay, traducir(err)
}

// Reservar crea las NC PendienteCAE de la devolución y publica su emisión, dentro de la transacción de pos.
func (a *Adaptador) Reservar(ctx context.Context, tx db.Ejecutor, devolucionID int64, p servicio.PedidoNotaCredito) (servicio.ReservaNotaCredito, error) {
	r, err := a.svc.ReservarNCEnTx(ctx, tx, devolucionID, pedidoFiscal(p))
	if err != nil {
		return servicio.ReservaNotaCredito{}, traducir(err)
	}
	out := servicio.ReservaNotaCredito{FacturacionConError: r.FacturacionConError}
	for _, n := range r.Notas {
		out.Notas = append(out.Notas, servicio.NotaCreditoCreada{ID: n.ID, ComprobanteID: n.ComprobanteID, MontoCentavos: n.MontoCentavos,
			Estado: string(fiscaldominio.PendienteCAE)})
	}
	return out, nil
}

func pedidoFiscal(p servicio.PedidoNotaCredito) fiscalservicio.PedidoNC {
	out := fiscalservicio.PedidoNC{VentaID: p.VentaID, Total: p.Total, Disponible: make(map[string]dinero.Centavos, len(p.Disponible))}
	for _, t := range p.Tramos {
		out.Tramos = append(out.Tramos, fiscaldominio.TramoNC{Medio: string(t.Medio), MontoCentavos: t.MontoCentavos,
			ComprobanteID: t.ComprobanteID, SinNotaCredito: t.SinNotaCredito})
	}
	for m, d := range p.Disponible {
		out.Disponible[string(m)] = d
	}
	return out
}

// traducir pasa los errores de dominio de fiscal a los de pos (mismo código y mensaje); el resto sigue igual.
func traducir(err error) error {
	var fe *fiscaldominio.Error
	if errors.As(err, &fe) {
		return &posdominio.Error{Codigo: fe.Codigo, Mensaje: fe.Mensaje}
	}
	return err
}
