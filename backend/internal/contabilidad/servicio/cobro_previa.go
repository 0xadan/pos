package servicio

import (
	"context"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// FilaPreviaCobro es una deuda abierta y lo que le paga el cobro.
type FilaPreviaCobro struct {
	Movimiento dominio.MovimientoCC
	Debia      dinero.Centavos
	Paga       dinero.Centavos
}

// PreviaCobroCC es la tabla «Qué se paga» (RF-21, RN-01): solo lectura.
type PreviaCobroCC struct {
	Debe        dinero.Centavos
	Paga        dinero.Centavos
	VaADeber    dinero.Centavos
	AFavor      dinero.Centavos
	Filas       []FilaPreviaCobro // de la deuda más vieja a la más nueva
	Facturable  dinero.Centavos
	ExigeDatos  bool
	TopeCentavo dinero.Centavos
	// Receptor es a nombre de quién saldría la factura si el cobro no manda otro (ADR 0104); nil = Consumidor
	// Final sin identificar, o no hay factura.
	Receptor       *dominio.ReceptorCC
	ReceptorNombre string
}

// PrevisualizarCobroCC dice, sin escribir nada, qué deudas paga un cobro de ese monto y medio.
func (s *Servicio) PrevisualizarCobroCC(ctx context.Context, clienteID int64, medio string, monto dinero.Centavos) (PreviaCobroCC, error) {
	var out PreviaCobroCC
	if clienteID <= 0 {
		return out, dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	if monto <= 0 || monto > dinero.MaxImporteCentavos {
		return out, dominio.DatosInvalidos("El monto a cobrar tiene que ser mayor a $0 y hasta $100.000.000.")
	}
	digital := false
	switch medio {
	case "", "EFECTIVO":
	case "TRANSFERENCIA", "QR", "TARJETA":
		digital = true
	default:
		return out, dominio.DatosInvalidos("Ese medio de pago no es válido.")
	}
	if digital && !s.receptorCableado() {
		return out, errSinReceptorCC
	}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		cli, err := s.repo.ObtenerClientePorID(ctx, q, clienteID)
		if err != nil {
			return err
		}
		sim, err := s.simular(ctx, q, clienteID, monto, digital)
		if err != nil {
			return err
		}
		movs, err := s.repo.ListarMovimientosCC(ctx, q, clienteID)
		if err != nil {
			return err
		}
		porID := make(map[int64]dominio.MovimientoCC, len(movs))
		for _, m := range movs {
			porID[m.ID] = m
		}
		out = PreviaCobroCC{Debe: cli.SaldoCentavos, Paga: monto, Facturable: sim.Facturable}
		out.VaADeber, out.AFavor = max(cli.SaldoCentavos-monto, 0), max(monto-cli.SaldoCentavos, 0)
		for _, d := range sim.Abiertas {
			out.Filas = append(out.Filas, FilaPreviaCobro{Movimiento: porID[d.MovimientoID],
				Debia: d.MontoCentavos - d.ImputadoCentavos, Paga: sim.Pagado[d.MovimientoID]})
		}
		if digital {
			out.TopeCentavo = s.topeReceptor()
			out.ExigeDatos = out.Facturable > 0 && s.exigeReceptor(out.Facturable, out.TopeCentavo)
			if out.Facturable > 0 {
				if out.Receptor, err = s.receptorDeFicha(ctx, q, cli); err != nil {
					return err
				}
				if out.Receptor != nil {
					out.ReceptorNombre = cli.Nombre
				}
			}
		}
		return nil
	})
	return out, err
}
