package servicio

import (
	"context"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

func (s *Servicio) exigirFiado() error {
	if !s.fiadoEnabled {
		return dominio.ErrFiadoDeshabilitado
	}
	return nil
}

// CrearCliente crea un cliente activo y, si saldo_inicial_centavos > 0, registra
// el movimiento SALDO_INICIAL en la misma transacción (RF-21, RF-71).
func (s *Servicio) CrearCliente(ctx context.Context, d dominio.DatosCliente) (dominio.Cliente, error) {
	if err := s.exigirFiado(); err != nil {
		return dominio.Cliente{}, err
	}
	validado, err := dominio.ValidarCliente(d)
	if err != nil {
		return dominio.Cliente{}, err
	}
	var out dominio.Cliente
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var usuarioID int64
		if validado.SaldoInicialCentavos > 0 {
			var err error
			usuarioID, err = s.repo.DuenoConPIN(ctx, tx)
			if err != nil {
				return err
			}
		}
		ahora := s.reloj.Ahora().UTC().Truncate(time.Millisecond)
		id, err := s.repo.InsertarCliente(ctx, tx, validado, ahora)
		if err != nil {
			return err
		}
		if validado.SaldoInicialCentavos > 0 {
			if _, err := s.repo.InsertarMovimientoCC(ctx, tx, dominio.MovimientoCC{
				ClienteID:     id,
				TurnoID:       nil,
				UsuarioID:     usuarioID,
				Tipo:          dominio.MovSaldoInicial,
				MontoCentavos: validado.SaldoInicialCentavos,
				Facturado:     false,
				FechaHora:     ahora,
				CreatedAt:     ahora,
			}); err != nil {
				return err
			}
		}
		cli, err := s.repo.ObtenerClientePorID(ctx, tx, id)
		if err != nil {
			return err
		}
		out = cli
		return nil
	})
	if err != nil {
		return dominio.Cliente{}, err
	}
	return out, nil
}

// ObtenerCliente devuelve la ficha de un cliente con su saldo actual.
func (s *Servicio) ObtenerCliente(ctx context.Context, id int64) (dominio.Cliente, error) {
	if id <= 0 {
		return dominio.Cliente{}, dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	return s.repo.ObtenerClientePorID(ctx, s.base.Lector(), id)
}

// ListarClientes devuelve los clientes filtrados por estado y búsqueda normalizada.
func (s *Servicio) ListarClientes(ctx context.Context, incluirBajas bool, texto string) ([]dominio.Cliente, error) {
	return s.repo.ListarClientes(ctx, s.base.Lector(), incluirBajas, texto)
}

// ActualizarCliente edita nombre, teléfono, documento y límite de un cliente activo.
func (s *Servicio) ActualizarCliente(ctx context.Context, id int64, d dominio.DatosCliente) (dominio.Cliente, error) {
	if err := s.exigirFiado(); err != nil {
		return dominio.Cliente{}, err
	}
	if id <= 0 {
		return dominio.Cliente{}, dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	validado, err := dominio.ValidarCliente(d)
	if err != nil {
		return dominio.Cliente{}, err
	}
	var out dominio.Cliente
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		ahora := s.reloj.Ahora().UTC().Truncate(time.Millisecond)
		if err := s.repo.ActualizarCliente(ctx, tx, id, validado, ahora); err != nil {
			return err
		}
		cli, err := s.repo.ObtenerClientePorID(ctx, tx, id)
		if err != nil {
			return err
		}
		out = cli
		return nil
	})
	if err != nil {
		return dominio.Cliente{}, err
	}
	return out, nil
}

// DarDeBajaCliente da de baja lógica un cliente activo cuyo saldo sea cero.
func (s *Servicio) DarDeBajaCliente(ctx context.Context, id int64) error {
	if err := s.exigirFiado(); err != nil {
		return err
	}
	if id <= 0 {
		return dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		ahora := s.reloj.Ahora().UTC().Truncate(time.Millisecond)
		return s.repo.DarDeBajaCliente(ctx, tx, id, ahora)
	})
}

// ReactivarCliente vuelve a activar un cliente dado de baja.
func (s *Servicio) ReactivarCliente(ctx context.Context, id int64) error {
	if err := s.exigirFiado(); err != nil {
		return err
	}
	if id <= 0 {
		return dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		ahora := s.reloj.Ahora().UTC().Truncate(time.Millisecond)
		return s.repo.ReactivarCliente(ctx, tx, id, ahora)
	})
}

// MovimientosCliente devuelve el cliente y el historial de sus movimientos CC.
func (s *Servicio) MovimientosCliente(ctx context.Context, id int64) (dominio.Cliente, []dominio.MovimientoCC, error) {
	if id <= 0 {
		return dominio.Cliente{}, nil, dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	var (
		cli  dominio.Cliente
		movs []dominio.MovimientoCC
	)
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		cli, err = s.repo.ObtenerClientePorID(ctx, q, id)
		if err != nil {
			return err
		}
		movs, err = s.repo.ListarMovimientosCC(ctx, q, id)
		return err
	})
	if err != nil {
		return dominio.Cliente{}, nil, err
	}
	return cli, movs, nil
}

// ListarDeudores devuelve los clientes activos con saldo > 0 y al menos minDias
// transcurridos en America/Argentina/Buenos_Aires desde su último movimiento.
func (s *Servicio) ListarDeudores(ctx context.Context, minDias int) ([]dominio.Deudor, error) {
	if minDias < 0 {
		return nil, dominio.DatosInvalidos("Los días mínimos no pueden ser negativos.")
	}
	todos, err := s.repo.ListarDeudores(ctx, s.base.Lector())
	if err != nil {
		return nil, err
	}
	ahora := s.reloj.Ahora().UTC()
	out := make([]dominio.Deudor, 0, len(todos))
	for _, d := range todos {
		d.DiasDeuda = dominio.CalcularDiasDeudaBA(d.UltimoMovimiento, ahora)
		if d.DiasDeuda >= minDias {
			out = append(out, d)
		}
	}
	return out, nil
}

// CobrarCuentaCorriente registra en una transacción un pago en efectivo de CC
// (MOVIMIENTO_CC tipo PAGO + PAGO EFECTIVO del turno abierto, RF-21, RN-22, CP-29).
func (s *Servicio) CobrarCuentaCorriente(ctx context.Context, clienteID int64, p dominio.PedidoCobroCC) (dominio.ResultadoCobroCC, error) {
	if err := s.exigirFiado(); err != nil {
		return dominio.ResultadoCobroCC{}, err
	}
	if clienteID <= 0 {
		return dominio.ResultadoCobroCC{}, dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	var out dominio.ResultadoCobroCC
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		turnoID, err := s.ExigirTurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		usuarioID, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
		cliAntes, err := s.repo.ObtenerClientePorID(ctx, tx, clienteID)
		if err != nil {
			return err
		}
		if !cliAntes.Activo {
			return dominio.ErrClienteInactivo
		}
		val, err := dominio.ValidarCobroCC(cliAntes.SaldoCentavos, p)
		if err != nil {
			return err
		}

		ahora := s.reloj.Ahora().UTC().Truncate(time.Millisecond)
		mov := dominio.MovimientoCC{
			ClienteID:     clienteID,
			TurnoID:       &turnoID,
			UsuarioID:     usuarioID,
			Tipo:          dominio.MovPago,
			MontoCentavos: -val.MontoCentavos,
			Facturado:     false,
			Nota:          val.Nota,
			FechaHora:     ahora,
			CreatedAt:     ahora,
		}
		movID, err := s.repo.InsertarMovimientoCC(ctx, tx, mov)
		if err != nil {
			return err
		}
		mov.ID = movID

		pago := dominio.Pago{
			MovimientoCCID: &movID,
			TurnoID:        turnoID,
			Medio:          "EFECTIVO",
			MontoCentavos:  val.MontoCentavos,
			VueltoCentavos: val.VueltoCentavos,
			Estado:         "APROBADO",
			CreatedAt:      ahora,
		}
		pagoID, err := s.repo.InsertarPagoCC(ctx, tx, pago)
		if err != nil {
			return err
		}
		pago.ID = pagoID

		cliDespues, err := s.repo.ObtenerClientePorID(ctx, tx, clienteID)
		if err != nil {
			return err
		}
		out = dominio.ResultadoCobroCC{
			Cliente:                  cliDespues,
			Movimiento:               mov,
			Pago:                     pago,
			EfectivoRecibidoCentavos: val.EfectivoRecibidoCentavos,
			SaldoAnteriorCentavos:    cliAntes.SaldoCentavos,
			SaldoActualCentavos:      cliDespues.SaldoCentavos,
		}
		return nil
	})
	if err != nil {
		return dominio.ResultadoCobroCC{}, err
	}
	return out, nil
}

// EfectivoEsperadoTurnoAbierto calcula el efectivo esperado (RN-22) del turno abierto.
func (s *Servicio) EfectivoEsperadoTurnoAbierto(ctx context.Context) (dominio.EfectivoEsperadoTurno, error) {
	var out dominio.EfectivoEsperadoTurno
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		turnoID, err := s.ExigirTurnoAbierto(ctx, q)
		if err != nil {
			return err
		}
		out, err = s.repo.EfectivoEsperadoTurno(ctx, q, turnoID)
		return err
	})
	if err != nil {
		return dominio.EfectivoEsperadoTurno{}, err
	}
	return out, nil
}

// ResumenClienteEn lee un cliente y su estado activo dentro del ejecutor de
// quien llama (puerto de lectura para el módulo pos).
func (s *Servicio) ResumenClienteEn(ctx context.Context, q db.Ejecutor, clienteID int64) (dominio.Cliente, bool, error) {
	if q == nil {
		q = s.base.Lector()
	}
	cli, err := s.repo.ObtenerClientePorID(ctx, q, clienteID)
	if err != nil {
		return dominio.Cliente{}, false, err
	}
	return cli, cli.Activo, nil
}

// SaldoHastaVentaEn devuelve el saldo del cliente hasta el CARGO de esa venta
// (ticket del fiado, 11.1), dentro del ejecutor de quien llama (nil = lector).
func (s *Servicio) SaldoHastaVentaEn(ctx context.Context, q db.Ejecutor, clienteID, ventaID int64) (dinero.Centavos, bool, error) {
	if q == nil {
		q = s.base.Lector()
	}
	return s.repo.SaldoHastaVenta(ctx, q, clienteID, ventaID)
}

// RegistrarCobroVentaEnTx registra dentro de la transacción de pos los pagos
// de una venta (EFECTIVO y/o FIADO) y, si hubo fiado, el CARGO en cuenta
// corriente tras validar cliente activo, fiado_enabled y límite (RF-06, RF-21,
// RF-40, RF-71, CP-29, CP-34, CP-43).
func (s *Servicio) RegistrarCobroVentaEnTx(ctx context.Context, tx db.Ejecutor, p dominio.PedidoCobroVentaTx) (dominio.ResultadoCobroVenta, error) {
	for _, tr := range p.Tramos {
		if tr.Medio == "FIADO" {
			if err := s.exigirFiado(); err != nil {
				return dominio.ResultadoCobroVenta{}, err
			}
			break
		}
	}

	res, err := dominio.ValidarCobroVenta(p)
	if err != nil {
		return dominio.ResultadoCobroVenta{}, err
	}

	ahora := s.reloj.Ahora().UTC().Truncate(time.Millisecond)
	if res.MontoFiadoCentavos > 0 {
		cliAntes, err := s.repo.ObtenerClientePorID(ctx, tx, *p.ClienteID)
		if err != nil {
			return dominio.ResultadoCobroVenta{}, err
		}
		if !cliAntes.Activo {
			return dominio.ResultadoCobroVenta{}, dominio.ErrClienteInactivo
		}
		supero := dominio.SuperaLimite(cliAntes.SaldoCentavos, cliAntes.LimiteCentavos, res.MontoFiadoCentavos)
		if supero && (p.AutorizadoPor == nil || *p.AutorizadoPor <= 0) {
			return dominio.ResultadoCobroVenta{}, dominio.ErrAutorizacionRequerida
		}
		res.SuperoLimite = supero

		vID := p.VentaID
		tID := p.TurnoID
		mov := dominio.MovimientoCC{
			ClienteID:     cliAntes.ID,
			VentaID:       &vID,
			TurnoID:       &tID,
			UsuarioID:     p.UsuarioID,
			Tipo:          dominio.MovCargo,
			MontoCentavos: res.MontoFiadoCentavos,
			Facturado:     false,
			FechaHora:     ahora,
			CreatedAt:     ahora,
		}
		movID, err := s.repo.InsertarMovimientoCC(ctx, tx, mov)
		if err != nil {
			return dominio.ResultadoCobroVenta{}, err
		}
		mov.ID = movID
		res.MovimientoCC = &mov
	}

	for i := range res.Pagos {
		res.Pagos[i].CreatedAt = ahora
		if res.Pagos[i].Medio == "FIADO" && res.SuperoLimite && p.AutorizadoPor != nil {
			aut := *p.AutorizadoPor
			res.Pagos[i].AutorizadoPor = &aut
		}
		pagoID, err := s.repo.InsertarPagoVenta(ctx, tx, res.Pagos[i])
		if err != nil {
			return dominio.ResultadoCobroVenta{}, err
		}
		res.Pagos[i].ID = pagoID
	}

	if res.MontoFiadoCentavos > 0 {
		cliDespues, err := s.repo.ObtenerClientePorID(ctx, tx, *p.ClienteID)
		if err != nil {
			return dominio.ResultadoCobroVenta{}, err
		}
		res.Cliente = &cliDespues
	}
	return res, nil
}
