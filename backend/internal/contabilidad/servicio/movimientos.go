package servicio

import (
	"context"
	"fmt"
	"pos/backend/internal/shared/operador"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/sesion"
)

// entidadMovimiento es LOG_AUDITORIA.entidad de los movimientos de caja.
const entidadMovimiento = "movimiento_caja"

// detalleMovimiento es el detalle_json de RETIRO_CAJA, INGRESO_CAJA y
// PAGO_PROVEEDOR (nulls explícitos).
type detalleMovimiento struct {
	TurnoID       int64           `json:"turno_id"`
	MontoCentavos dinero.Centavos `json:"monto_centavos"`
	Concepto      *string         `json:"concepto"`
	ProveedorID   *int64          `json:"proveedor_id"`
}

// accionMovimiento es la acción RN-21 de cada tipo que se carga por API.
var accionMovimiento = map[dominio.TipoMovimiento]string{
	dominio.MovCajaRetiro:        AccionRetiroCaja,
	dominio.MovCajaIngreso:       AccionIngresoCaja,
	dominio.MovCajaPagoProveedor: AccionPagoProveedor,
}

// ahoraMs es la hora del reloj en UTC, truncada a milisegundos (como se guarda).
func (s *Servicio) ahoraMs() time.Time { return s.reloj.Ahora().UTC().Truncate(time.Millisecond) }

// RegistrarMovimiento registra un retiro (R), un ingreso (Alt+I) o un pago a
// proveedor (Y) (RF-50, RF-69, HU-20). En una transacción: turno abierto →
// validación → proveedor activo → movimiento → auditoría (RN-21) → pulso del
// cajón (vence a los 60 s) → ticket interno (vence a los 120 s). Después del
// commit despierta al worker. No compara contra el esperado (arqueo ciego).
// Con ClaveSolicitud, repetir el mismo envío devuelve el primer movimiento sin
// escribir nada, aunque el turno ya se haya cerrado; con otros datos,
// ErrClaveMovimientoRepetida (ADR 0019).
func (s *Servicio) RegistrarMovimiento(ctx context.Context, p dominio.PedidoMovimiento) (dominio.DetalleMovimiento, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return dominio.DetalleMovimiento{}, ErrSinDispositivo
	}
	if s.pub == nil {
		return dominio.DetalleMovimiento{}, errSinOutbox
	}
	if err := dominio.ValidarClaveSolicitud(p.ClaveSolicitud); err != nil {
		return dominio.DetalleMovimiento{}, err
	}
	ped, errPedido := dominio.ValidarMovimiento(p)
	var out dominio.DetalleMovimiento
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		// Primero la clave: la única conexión de escritura pone en fila dos envíos a la vez.
		if p.ClaveSolicitud != nil {
			primero, ok, err := s.repo.MovimientoPorClave(ctx, tx, *p.ClaveSolicitud)
			if err != nil {
				return err
			}
			if ok {
				if errPedido != nil || !ped.MismoMovimiento(primero.MovimientoCaja) {
					return dominio.ErrClaveMovimientoRepetida
				}
				out, out.Repetido = primero, true
				return nil
			}
		}
		turnoID, err := s.ExigirTurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		if errPedido != nil {
			return errPedido
		}
		accion, ok := accionMovimiento[ped.Tipo]
		if !ok {
			return fmt.Errorf("contabilidad: movimiento %q sin acción de auditoría", ped.Tipo)
		}
		if ped.ProveedorID != nil {
			if _, err := s.repo.ProveedorActivo(ctx, tx, *ped.ProveedorID); err != nil {
				return err
			}
		}
		usuario, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
		usuario = operador.ID(ctx, usuario)

		ahora := s.ahoraMs()
		id, err := s.repo.InsertarMovimiento(ctx, tx, dominio.MovimientoCaja{
			TurnoID: turnoID, UsuarioID: usuario, Tipo: ped.Tipo, ProveedorID: ped.ProveedorID,
			MontoCentavos: ped.MontoCentavos, Concepto: ped.Concepto, FechaHora: ahora, CreatedAt: ahora,
			ClaveSolicitud: ped.ClaveSolicitud,
		})
		if err != nil {
			return err
		}
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     usuario,
			DispositivoID: disp.ID,
			Accion:        accion,
			Entidad:       entidadMovimiento,
			EntidadID:     &id,
			Detalle: detalleMovimiento{TurnoID: turnoID, MontoCentavos: ped.MontoCentavos,
				Concepto: ped.Concepto, ProveedorID: ped.ProveedorID},
		}); err != nil {
			return err
		}
		if _, err := s.pub.Publicar(ctx, tx, EventoCajonAperturaPedida, payloadCajon{
			MovimientoID: id, DispositivoID: disp.ID, VenceEn: ahora.Add(VentanaCajon),
		}); err != nil {
			return err
		}
		if _, err := s.pub.Publicar(ctx, tx, EventoCajaImpresionPedida, payloadCaja{
			Tipo: ImpresionMovimiento, MovimientoID: id, MovimientoTipo: string(ped.Tipo), TurnoID: turnoID,
			DispositivoID: disp.ID, VenceEn: ahora.Add(VentanaImpresion),
		}); err != nil {
			return err
		}
		out, err = s.repo.ObtenerMovimiento(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.DetalleMovimiento{}, err
	}
	if !out.Repetido {
		s.pub.Despertar()
	}
	return out, nil
}

// Movimiento devuelve un movimiento con nombres (para el ticket interno).
func (s *Servicio) Movimiento(ctx context.Context, id int64) (dominio.DetalleMovimiento, error) {
	return s.repo.ObtenerMovimiento(ctx, s.base.Lector(), id)
}
