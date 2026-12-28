package servicio

import (
	"context"
	"slices"
	"strings"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/sesion"
)

type detalleCobroAnulado struct {
	ClienteID       int64           `json:"cliente_id"`
	PagoID          int64           `json:"pago_id"`
	MovimientoID    int64           `json:"movimiento_id"`
	Medio           string          `json:"medio"`
	CuentaCobroID   *int64          `json:"cuenta_cobro_id,omitempty"`
	MontoCentavos   dinero.Centavos `json:"monto_centavos"`
	TurnoOriginalID int64           `json:"turno_original_id"`
	TurnoID         int64           `json:"turno_id"`
	Motivo          string          `json:"motivo"`
}

// AnularCobroCC anula entero un cobro de cuenta mal cargado (RF-21, RN-01, RN-22, ADR 0126), con PIN del Dueño, motivo y
// auditoría. Agrega un AJUSTE que devuelve la deuda, deja de contar lo que ese cobro había pagado y descuenta la plata del
// turno abierto. No borra nada, no devuelve plata y no sale a la red. Repetir la clave devuelve la primera anulación.
func (s *Servicio) AnularCobroCC(ctx context.Context, clienteID, pagoID int64, p dominio.PedidoAnulacionCobro) (dominio.ResultadoAnulacionCobro, error) {
	var out dominio.ResultadoAnulacionCobro
	if clienteID <= 0 {
		return out, dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	p, err := dominio.ValidarAnulacionCobro(pagoID, p)
	if err != nil {
		return out, err
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return out, ErrSinDispositivo
	}
	usuarioID, err := s.repo.DuenoConPIN(ctx, s.base.Lector())
	if err != nil {
		return out, err
	}
	usuarioID = operador.ID(ctx, usuarioID)
	autorizo := usuarioID
	// El permiso de devoluciones de un cajero no alcanza. Con el Dueño verificado en esta pantalla no se vuelve a escribir
	// el PIN, como en todo RN-21 (ADR 0052).
	if strings.TrimSpace(string(p.PIN)) != "" || !s.duenoVerificado(ctx) {
		if autorizo, err = s.autorizarConPIN(ctx, AccionCobroCCAnulado, "Ingresá el PIN del Dueño para anular el cobro.", usuarioID, p.PIN); err != nil {
			return out, err
		}
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		// Primero la clave: la única conexión de escritura pone en fila dos envíos a la vez.
		previa, err := s.repo.AnulacionPorClave(ctx, tx, p.ClaveSolicitud)
		if err != nil {
			return err
		}
		if previa != nil && (previa.PagoID != pagoID || previa.Motivo != p.Motivo) {
			return dominio.ErrClaveAnulacionRepetida
		}
		cobro, ok, err := s.repo.CobroCCPorPago(ctx, tx, pagoID)
		if err != nil {
			return err
		}
		if !ok || cobro.Movimiento.ClienteID != clienteID {
			return dominio.ErrPagoCCNoExiste
		}
		out.Repetida = previa != nil
		if previa == nil {
			nueva := dominio.AnulacionCobro{PagoID: pagoID, MontoCentavos: cobro.Pago.MontoCentavos, Motivo: p.Motivo, ClaveSolicitud: p.ClaveSolicitud,
				UsuarioID: usuarioID, AutorizadoPor: autorizo, CreatedAt: s.reloj.Ahora().UTC().Truncate(time.Millisecond)}
			if err := s.anularEnTx(ctx, tx, cobro, nueva, disp.ID); err != nil {
				return err
			}
			if previa, err = s.repo.AnulacionPorClave(ctx, tx, p.ClaveSolicitud); err != nil {
				return err
			}
		}
		movs, err := s.repo.ListarMovimientosCC(ctx, tx, clienteID)
		if err != nil {
			return err
		}
		for _, m := range movs { // el saldo de antes de la anulación, también al repetir la clave
			switch {
			case m.ID < previa.MovimientoID:
				out.SaldoAnteriorCentavos += m.MontoCentavos
			case m.ID == previa.MovimientoID:
				out.Movimiento = m
			}
		}
		if out.Cliente, err = s.clienteConAntiguedad(ctx, tx, clienteID); err != nil {
			return err
		}
		out.Anulacion, out.Pago = *previa, cobro.Pago
		out.SaldoActualCentavos = out.SaldoAnteriorCentavos + previa.MontoCentavos
		out.OtroTurno = previa.TurnoID != cobro.Pago.TurnoID
		return nil
	})
	if err != nil {
		return dominio.ResultadoAnulacionCobro{}, err
	}
	return out, nil
}

// anularEnTx controla que se pueda y guarda el AJUSTE, la anulación, lo que cubren otros saldos a favor y la auditoría.
func (s *Servicio) anularEnTx(ctx context.Context, tx db.Ejecutor, cobro dominio.ResultadoCobroCC, a dominio.AnulacionCobro, dispositivoID int64) error {
	if cobro.Anulacion != nil {
		return dominio.ErrCobroAnulado
	}
	clienteID := cobro.Movimiento.ClienteID
	cli, err := s.repo.ObtenerClientePorID(ctx, tx, clienteID)
	if err != nil {
		return err
	}
	if !cli.Activo {
		return dominio.ErrClienteInactivo
	}
	if a.TurnoID, err = s.ExigirTurnoAbierto(ctx, tx); err != nil {
		return err
	}
	f, err := s.repo.FacturaParaAnular(ctx, tx, a.PagoID)
	if err != nil {
		return err
	}
	if b := f.Bloqueo(); b != nil {
		return b
	}
	if a.MovimientoID, err = s.repo.InsertarMovimientoCC(ctx, tx, dominio.MovimientoCC{ClienteID: clienteID, TurnoID: &a.TurnoID, UsuarioID: a.UsuarioID,
		Tipo: dominio.MovAjuste, MontoCentavos: a.MontoCentavos, Nota: &a.Motivo, FechaHora: a.CreatedAt, CreatedAt: a.CreatedAt}); err != nil {
		return err
	}
	if a.ID, err = s.repo.InsertarAnulacionCobro(ctx, tx, a); err != nil {
		return err
	}
	if err := s.reaplicarSaldoAFavor(ctx, tx, clienteID, a.CreatedAt); err != nil {
		return err
	}
	_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID: a.UsuarioID, AutorizadoPor: &a.AutorizadoPor, DispositivoID: dispositivoID,
		Accion: AccionCobroCCAnulado, Entidad: "cliente", EntidadID: &clienteID,
		Detalle: detalleCobroAnulado{ClienteID: clienteID, PagoID: a.PagoID, MovimientoID: a.MovimientoID, Medio: cobro.Pago.Medio,
			CuentaCobroID: cobro.Pago.CuentaCobroID, MontoCentavos: a.MontoCentavos, TurnoOriginalID: cobro.Pago.TurnoID, TurnoID: a.TurnoID, Motivo: a.Motivo},
	})
	return err
}

// reaplicarSaldoAFavor usa lo que estaba a favor en las deudas que se volvieron a abrir: primero cada ajuste en la suya
// (la compra devuelta, la deuda inicial corregida) y el resto como siempre, de la más vieja a la más nueva (RN-01). Si un
// sobrante que ya salió en su factura fuera a parar a una compra que ya tiene la suya, no se anula: esa plata quedaría
// facturada dos veces (RN-04, ADR 0097).
func (s *Servicio) reaplicarSaldoAFavor(ctx context.Context, tx db.Ejecutor, clienteID int64, ahora time.Time) error {
	deudas, err := s.repo.DeudasConSaldo(ctx, tx, clienteID)
	if err != nil {
		return err
	}
	propios, err := s.repo.AjustesPropiosPendientes(ctx, tx, clienteID)
	if err != nil {
		return err
	}
	for _, aj := range propios {
		suyas := slices.DeleteFunc(slices.Clone(deudas), func(d dominio.DeudaCC) bool {
			return d.MovimientoID != aj.CargoID && (aj.CargoID != 0 || !d.Inicial)
		})
		if monto := min(aj.RemanenteCentavos, sinImputar(suyas)); monto > 0 {
			if _, err := s.aplicarAbono(ctx, tx, suyas, dominio.AbonoCC{MovimientoID: aj.MovimientoID, MontoCentavos: monto}, ahora); err != nil {
				return err
			}
			if deudas, err = s.repo.DeudasConSaldo(ctx, tx, clienteID); err != nil {
				return err
			}
		}
	}
	r, err := s.aplicarRemanentes(ctx, tx, clienteID, 0, deudas, ahora)
	if err != nil {
		return err
	}
	if r.SobreFacturadoCentavos > 0 {
		return dominio.ErrAnularSaldoFacturado
	}
	return nil
}
