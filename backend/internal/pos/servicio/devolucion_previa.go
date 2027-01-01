package servicio

import (
	"context"
	"errors"
	"maps"
	"slices"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// PreviaDevolucionPedido es lo que el cajero marcó para devolver, sin registrar nada.
type PreviaDevolucionPedido struct {
	VentaID int64
	Total   bool
	Items   []dominio.ItemDevolucionSolicitado
	// Tramos son los que ya eligió el cajero, con su factura; vacío = los que proponga la previa.
	Tramos []dominio.TramoDevolucion
}

// seResuelveAlDevolver dice si ese error de la Nota de Crédito se arregla eligiendo factura o tramos en la devolución:
// la previa no falla por eso.
func seResuelveAlDevolver(err error) bool {
	var e *dominio.Error
	if !errors.As(err, &e) {
		return false
	}
	switch e.Codigo {
	case dominio.CodigoElegirComprobante, dominio.CodigoNotaCreditoObligatoria, "corresponde_nota_credito", "nc_supera_saldo":
		return true
	}
	return false
}

// PreviaDevolucion es lo que daría esa devolución hoy.
type PreviaDevolucion struct {
	MontoCentavos            dinero.Centavos
	PagadoCentavos           dinero.Centavos
	DescuentoPerdidoCentavos dinero.Centavos
	// Medios es el reparto que haría la devolución; en una parcial con más de un medio, el propuesto.
	Medios      []dominio.TramoDevolucion
	NotaCredito bool
}

// repartoPropuesto llena primero el efectivo y después los demás medios, hasta lo que queda en cada uno.
func repartoPropuesto(monto dinero.Centavos, disp map[dominio.MedioPago]dinero.Centavos) []dominio.TramoDevolucion {
	medios := slices.Sorted(maps.Keys(disp))
	if i := slices.Index(medios, dominio.MedioEfectivo); i > 0 {
		medios = append([]dominio.MedioPago{dominio.MedioEfectivo}, slices.Delete(medios, i, i+1)...)
	}
	var tramos []dominio.TramoDevolucion
	for _, m := range medios {
		if parte := min(monto, disp[m]); parte > 0 {
			tramos = append(tramos, dominio.TramoDevolucion{Medio: m, MontoCentavos: parte})
			monto -= parte
		}
	}
	return tramos
}

// PreviaDevolucion calcula la devolución en lectura, con la misma cuenta que RegistrarDevolucion: sin PIN, sin turno,
// sin escribir ni auditar (T-NUE-160, RN-18). La pantalla no repite la cuenta del descuento por monto.
func (s *Servicio) PreviaDevolucion(ctx context.Context, p PreviaDevolucionPedido) (PreviaDevolucion, error) {
	var out PreviaDevolucion
	if p.VentaID <= 0 {
		return out, dominio.DatosInvalidos("Esa venta no es válida.")
	}
	if s.devoluciones == nil {
		return out, errors.New("pos: registrador de devoluciones sin configurar")
	}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		v, err := s.repo.LeerVentaPorID(ctx, q, p.VentaID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrNoExiste
		}
		devs, err := s.repo.ListarDevolucionesDeVenta(ctx, q, p.VentaID)
		if err != nil {
			return err
		}
		yaDevuelto := sumarYaDevuelto(devs)
		disp, err := s.devoluciones.DisponiblePorMedioDeVenta(ctx, q, p.VentaID)
		if err != nil {
			return err
		}
		conSaldo := 0
		for _, d := range disp {
			if d > 0 {
				conSaldo++
			}
		}
		// El motivo no cambia la cuenta: se pone uno para pasar la validación.
		pedido := dominio.PedidoDevolucion{Motivo: "previa", Total: p.Total, Items: p.Items, Tramos: p.Tramos}
		// Una parcial con más de un medio pide decir cuánto va por cada uno: la previa propone un reparto.
		if !p.Total && conSaldo > 1 && len(p.Tramos) == 0 {
			uno := map[dominio.MedioPago]dinero.Centavos{dominio.MedioEfectivo: v.TotalFinalCentavos - yaDevuelto}
			cuenta, err := dominio.ValidarDevolucion(v, yaDevuelto, uno, pedido)
			if err != nil {
				return err
			}
			pedido.Tramos = repartoPropuesto(cuenta.MontoCentavos, disp)
		}
		res, err := dominio.ValidarDevolucion(v, yaDevuelto, disp, pedido)
		if err != nil {
			return err
		}
		if err := s.controlarDevolucionConOferta(ctx, q, v, res); err != nil {
			return err
		}
		out = PreviaDevolucion{
			MontoCentavos: res.MontoCentavos, PagadoCentavos: res.PagadoCentavos,
			DescuentoPerdidoCentavos: res.DescuentoPerdidoCentavos, Medios: res.Tramos,
		}
		if s.notas == nil {
			return nil
		}
		out.NotaCredito, err = s.notas.Emitiria(ctx, q, pedidoNotaCredito(p.VentaID, pedido, res, disp))
		if seResuelveAlDevolver(err) {
			out.NotaCredito, err = true, nil
		}
		return err
	})
	return out, err
}
