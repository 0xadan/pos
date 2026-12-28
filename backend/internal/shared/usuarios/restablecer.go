package usuarios

import (
	"context"
	"fmt"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

// PIN olvidado del Dueño (RF-26, RN-21, ADR 0121). La frase de las copias la comprueba el comando
// `pos-server dueno-pin restablecer`, el único que llega acá: ninguna ruta de la API lo ofrece.

// ErrPINCambiado: otro cambió el PIN del Dueño mientras se ponía el nuevo.
var ErrPINCambiado error = errUsuario("El PIN cambió mientras tanto. Probá de nuevo.")

// motivoFrase no cuenta para el bloqueo por PIN fallidos (hayFallosContraOtro mira solo motivoIncorrecto).
const motivoFrase = "frase_incorrecta"

// RestablecerPINDueno pone un PIN nuevo sin pedir el actual, levanta el bloqueo del Dueño y audita
// PIN_DUENO_RESTABLECIDO, todo en la misma transacción. Quien llama ya comprobó la frase. Sin PIN todavía da
// ErrPINSinConfigurar (el primero es FijarPINDueno); si otro lo cambió mientras tanto, ErrPINCambiado.
func (s *Servicio) RestablecerPINDueno(ctx context.Context, nuevo registro.Secreto, dispositivoID int64) error {
	if err := ValidarFormatoPIN(nuevo); err != nil {
		return err
	}
	previo, err := leerDueno(ctx, s.base.Lector())
	if err != nil {
		return err
	}
	if !previo.Activo {
		return ErrSinDueno
	}
	if !previo.TienePIN {
		return ErrPINSinConfigurar
	}
	if err := s.exigirPINLibre(ctx, nuevo, previo.ID, AccionPINDuenoRestablecido, previo.ID, dispositivoID); err != nil {
		return err
	}
	// Argon2 fuera de la transacción: no retiene la conexión de escritura.
	phc, err := s.hash.Hashear(nuevo)
	if err != nil {
		return err
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		// La condición sobre el hash anterior evita pisar un cambio simultáneo.
		r, err := tx.ExecContext(ctx, `UPDATE usuario SET pin_hash = ?, updated_at = ?, intentos_fallidos = 0, bloqueado_hasta = NULL
			WHERE id = ? AND pin_hash = ? AND activo = 1`, phc, db.Fecha(s.reloj.Ahora()), previo.ID, previo.pinHash)
		if err != nil {
			return fmt.Errorf("restablecer el PIN del Dueño: %w", err)
		}
		n, err := r.RowsAffected()
		if err != nil {
			return fmt.Errorf("restablecer el PIN del Dueño: %w", err)
		}
		if n != 1 {
			return ErrPINCambiado
		}
		id := previo.ID
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     id,
			DispositivoID: dispositivoID,
			Accion:        AccionPINDuenoRestablecido,
			Entidad:       entidadAudito,
			EntidadID:     &id,
		})
		return err
	})
}

// RegistrarFraseRechazada audita como PIN_RECHAZADO una frase que no es la cargada, al poner un PIN nuevo. No suma
// intentos de PIN.
func (s *Servicio) RegistrarFraseRechazada(ctx context.Context, dispositivoID int64) error {
	return s.RegistrarFraseRechazadaEn(ctx, dispositivoID, AccionPINDuenoRestablecido)
}

// RegistrarFraseRechazadaEn es RegistrarFraseRechazada diciendo para qué se pidió la frase (la acción que no se hizo).
func (s *Servicio) RegistrarFraseRechazadaEn(ctx context.Context, dispositivoID int64, accion string) error {
	d, err := s.Dueno(ctx)
	if err != nil {
		return err
	}
	_, err = s.aud.RegistrarSolo(ctx, auditoria.Entrada{
		UsuarioID: d.ID, DispositivoID: dispositivoID, Accion: AccionPINRechazado,
		Entidad: entidadAudito, EntidadID: &d.ID,
		Detalle: detalleRechazo{AccionSolicitada: accion, Motivo: motivoFrase},
	})
	return err
}
