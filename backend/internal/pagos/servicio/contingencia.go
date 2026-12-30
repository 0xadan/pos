package servicio

import (
	"context"
	"slices"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// PagoDeVentaSinSistema es el pago digital de una venta sin sistema recién pasada. CobroElegido es el que marcó quien la pasó.
type PagoDeVentaSinSistema struct {
	PagoID, CuentaCobroID int64
	Tarjeta               bool
	CobroElegido          *int64
}

// EsperaCobro dice si un pago de esa cuenta tiene que esperar su cobro. Una terminal que no es de Mercado Pago no tiene cobro
// que esperar: es una tarjeta a mano como cualquiera (RN-28.6).
func (s *Servicio) EsperaCobro(ctx context.Context, q db.Ejecutor, cuentaID int64, tarjeta bool) (bool, error) {
	c, ok, err := s.repo.ObtenerCuenta(ctx, q, cuentaID)
	return !tarjeta || !ok || c.VerCobros, err
}

// CobrosParaVentaSinSistema son los cobros recibidos que pueden ser esa venta, antes de pasarla.
func (s *Servicio) CobrosParaVentaSinSistema(ctx context.Context, q db.Ejecutor, cuentaID int64, medio string, monto dinero.Centavos, hora time.Time) ([]dominio.CobroRecibido, error) {
	return s.repo.CandidatosSinSistema(ctx, q, dominio.PagoTransferenciaManual{CuentaCobroID: cuentaID, Medio: medio, Monto: monto,
		InicioCobro: hora, CreadoEn: s.ahora()}, s.ventanaVinculo)
}

// UnirVentasSinSistema decide qué pagos esperan y une los que no dejan dudas (RN-28.5 y 28.6). Va en la transacción que pasa las
// ventas, con todas ya guardadas: así dos ventas iguales no se reparten mal un solo cobro. No llama a Mercado Pago.
func (s *Servicio) UnirVentasSinSistema(ctx context.Context, tx db.Ejecutor, pagos []PagoDeVentaSinSistema) error {
	ahora := s.ahora()
	var cuentas []int64
	retenidos := make([]PagoDeVentaSinSistema, 0, len(pagos))
	for _, p := range pagos {
		espera, err := s.EsperaCobro(ctx, tx, p.CuentaCobroID, p.Tarjeta)
		if err != nil {
			return err
		}
		if !espera {
			if _, err := s.repo.VincularTransferenciaManual(ctx, tx, p.PagoID, s.ventanaVinculo); err != nil {
				return err
			}
			continue
		}
		if err := s.repo.RetenerPago(ctx, tx, p.PagoID, ahora); err != nil {
			return err
		}
		retenidos = append(retenidos, p)
		if !slices.Contains(cuentas, p.CuentaCobroID) {
			cuentas = append(cuentas, p.CuentaCobroID)
		}
	}
	if err := s.aplicarElegidos(ctx, tx, retenidos); err != nil {
		return err
	}
	for _, id := range cuentas {
		if _, err := s.repo.AplicarVinculos(ctx, tx, id, s.ventanaVinculo); err != nil {
			return err
		}
	}
	return s.resolverSinOpciones(ctx, tx)
}

// aplicarElegidos une lo que eligió quien pasa, si ese cobro sigue siendo posible. Si no, el pago queda esperando al Dueño.
func (s *Servicio) aplicarElegidos(ctx context.Context, tx db.Ejecutor, pagos []PagoDeVentaSinSistema) error {
	for _, p := range pagos {
		if p.CobroElegido == nil {
			continue
		}
		abiertas, err := s.repo.TransferenciasAElegir(ctx, tx, s.ventanaVinculo)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(abiertas, func(t dominio.TransferenciaAElegir) bool { return t.PagoID == p.PagoID })
		if i < 0 {
			continue
		}
		k := slices.IndexFunc(abiertas[i].Candidatos, func(c dominio.CobroRecibido) bool { return c.ID == *p.CobroElegido })
		if k < 0 {
			continue
		}
		if err := s.repo.VincularCobroRecibido(ctx, tx, p.PagoID, *p.CobroElegido, abiertas[i].Candidatos[k].IDExterno); err != nil {
			return err
		}
	}
	return nil
}

// EstadosSinSistema dice qué ventas quedaron unidas a su cobro y cuáles esperan.
func (s *Servicio) EstadosSinSistema(ctx context.Context, q db.Ejecutor, ventas []int64) (unidas, esperando map[int64]bool, err error) {
	return s.repo.EstadosSinSistema(ctx, q, ventas)
}
