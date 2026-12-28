package usuarios

import (
	"context"
	"fmt"
	"slices"
	"time"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/registro"
)

// PIN único entre los usuarios activos (RF-26, ADR 0107). Los hashes Argon2 no se comparan entre sí: el PIN
// nuevo se verifica contra el de cada uno. Decir «ya lo usa otra persona» revela que ese PIN existe, así que solo
// se llega acá con el PIN del Dueño ya autorizado y con un tope de coincidencias.

// ErrPINRepetido: el PIN nuevo ya es el de otro usuario activo.
var ErrPINRepetido error = errUsuario("Ese PIN ya lo usa otra persona.")

const (
	maxPINRepetidos     = 5
	ventanaPINRepetidos = time.Hour
	motivoRepetido      = "pin_repetido"
)

// exigirPINLibre rechaza pin si es el de otro usuario activo (exceptoID es quien lo cambia; 0 en un alta). Después
// de maxPINRepetidos coincidencias en una hora no deja poner ningún PIN (ErrPINBloqueado), para que no sirva para
// adivinar los de los demás. accion, actorID y dispositivo son para auditar el rechazo.
func (s *Servicio) exigirPINLibre(ctx context.Context, pin registro.Secreto, exceptoID int64, accion string, actorID, dispositivo int64) error {
	ahora := s.reloj.Ahora()
	s.mm.Lock()
	s.repetidos = slices.DeleteFunc(s.repetidos, func(t time.Time) bool { return ahora.Sub(t) >= ventanaPINRepetidos })
	var vence time.Time
	if len(s.repetidos) >= maxPINRepetidos {
		vence = s.repetidos[0].Add(ventanaPINRepetidos)
	}
	s.mm.Unlock()
	if !vence.IsZero() {
		return ErrPINBloqueado{Hasta: vence, Espera: vence.Sub(ahora)}
	}

	rows, err := s.base.Lector().QueryContext(ctx, `SELECT id, pin_hash FROM usuario
		WHERE activo = 1 AND deleted_at IS NULL AND pin_hash IS NOT NULL AND id <> ?`, exceptoID)
	if err != nil {
		return fmt.Errorf("leer los usuarios: %w", err)
	}
	defer rows.Close()
	type otro struct {
		id  int64
		phc string
	}
	var otros []otro
	for rows.Next() {
		var o otro
		if err := rows.Scan(&o.id, &o.phc); err != nil {
			return fmt.Errorf("leer los usuarios: %w", err)
		}
		otros = append(otros, o)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("leer los usuarios: %w", err)
	}
	rows.Close()

	for _, o := range otros {
		// Un hash dañado no frena el cambio: poner un PIN nuevo es justamente cómo se arregla.
		if ok, err := s.hash.Verificar(pin, o.phc); err != nil || !ok {
			continue
		}
		s.mm.Lock()
		s.repetidos = append(s.repetidos, ahora)
		s.mm.Unlock()
		id := o.id
		if _, err := s.aud.RegistrarSolo(ctx, auditoria.Entrada{
			UsuarioID: actorID, DispositivoID: dispositivo, Accion: AccionPINRechazado, Entidad: entidadAudito, EntidadID: &id,
			Detalle: detalleRechazo{AccionSolicitada: accion, Motivo: motivoRepetido},
		}); err != nil {
			return err
		}
		return ErrPINRepetido
	}
	return nil
}
