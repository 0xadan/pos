package usuarios

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

// Bloqueo por PIN incorrecto (RN-21, supuesto 3 del plan T-PC4-02). El primero dura DuracionBloqueo; si se repite
// dentro de VentanaBloqueos, crece (auditoría 2026-12-26, B-022; ADR 0052, enmienda del 2026-12-27).
const (
	MaxIntentos     = 5
	DuracionBloqueo = 5 * time.Minute
	VentanaBloqueos = 24 * time.Hour
)

// escalaBloqueo: cuánto dura el primer bloqueo de la ventana, el segundo, y del tercero en adelante.
var escalaBloqueo = [...]time.Duration{DuracionBloqueo, 15 * time.Minute, time.Hour}

// DuracionDelBloqueo dice cuánto dura un bloqueo nuevo según cuántos tuvo ya ese usuario dentro de VentanaBloqueos.
func DuracionDelBloqueo(previos int) time.Duration {
	return escalaBloqueo[min(max(previos, 0), len(escalaBloqueo)-1)]
}

// desdeCelular es la condición, sobre una fila de log_auditoria, de haber nacido en un celular.
const desdeCelular = `EXISTS (SELECT 1 FROM dispositivo d WHERE d.id = log_auditoria.dispositivo_id AND d.tipo = '` +
	tipoCelular + `')`

// bloqueosRecientes cuenta los bloqueos del usuario desde `desde`: los de la caja o, con celular, los de los celulares
// (cada uno escala aparte). Salen de la auditoría, que se escribe en la misma transacción que el bloqueo; un PIN bien
// puesto no los borra.
func bloqueosRecientes(ctx context.Context, q db.Ejecutor, id int64, desde time.Time, celular bool) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM log_auditoria
		WHERE entidad = ? AND entidad_id = ? AND accion = ? AND fecha_hora >= ? AND `+desdeCelular+` = ?`,
		entidadAudito, id, AccionUsuarioBloqueado, db.Fecha(desde), celular).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("leer los bloqueos de PIN: %w", err)
	}
	return n, nil
}

// ErrPINBloqueado: el usuario está bloqueado hasta Hasta. Cumple
// errors.Is(err, ErrPINIncorrecto), así una traducción vieja falla cerrada.
type ErrPINBloqueado struct {
	Hasta time.Time
	// Espera es lo que faltaba al responder (para Retry-After sin otro reloj).
	Espera time.Duration
}

func (e ErrPINBloqueado) Error() string {
	return "Demasiados intentos. Probá de nuevo en unos minutos."
}

// Is hace que un bloqueo cuente como PIN incorrecto.
func (e ErrPINBloqueado) Is(objetivo error) bool { return objetivo == ErrPINIncorrecto }

// Segundos son los segundos que faltan desde ahora, redondeados hacia arriba (0 si ya venció).
func (e ErrPINBloqueado) Segundos(ahora time.Time) int {
	d := e.Hasta.Sub(ahora)
	if d <= 0 {
		return 0
	}
	return int((d + time.Second - 1) / time.Second)
}

const motivoBloqueado = "bloqueado"

// marcaBloqueo identifica un rechazo «bloqueado» ya auditado.
type marcaBloqueo struct{ sujeto, dispositivo int64 }

// pedido es una verificación de PIN.
type pedido struct {
	accion      string
	actorID     int64 // usuario de la fila de auditoría
	dispositivo int64
	pin         registro.Secreto
	duenoID     int64  // dueño del PIN (entidad auditada)
	phc         string // hash contra el que se verifica
	sujetoID    int64  // a quien le cuentan los intentos
}

type estadoIntentos struct {
	intentos int64
	hasta    *time.Time
}

func (e estadoIntentos) bloqueado(ahora time.Time) bool {
	return e.hasta != nil && ahora.Before(*e.hasta)
}

func leerEstado(ctx context.Context, q db.Ejecutor, id int64) (estadoIntentos, error) {
	var e estadoIntentos
	var h sql.NullString
	err := q.QueryRowContext(ctx, "SELECT intentos_fallidos, bloqueado_hasta FROM usuario WHERE id = ?", id).Scan(&e.intentos, &h)
	if errors.Is(err, sql.ErrNoRows) {
		return e, nil
	}
	if err != nil {
		return e, fmt.Errorf("leer los intentos de PIN: %w", err)
	}
	if h.Valid {
		t, err := db.LeerFecha(h.String)
		if err != nil {
			return e, fmt.Errorf("leer el bloqueo de PIN: %w", err)
		}
		e.hasta = &t
	}
	return e, nil
}

// sujetoAjeno es a quien le cuenta el fallo cuando el PIN probado es de otro; 0 cuando es el propio.
func (p pedido) sujetoAjeno() int64 {
	if p.sujetoID == p.duenoID {
		return 0
	}
	return p.sujetoID
}

// hayFallosContraOtro dice si entre los últimos n fallos del usuario (los que cuenta intentos_fallidos) hay alguno
// contra el PIN de otro. Sale de la auditoría, que se escribe en la misma transacción que el contador. Los fallos de
// los celulares no están en ese contador y no se miran.
func hayFallosContraOtro(ctx context.Context, q db.Ejecutor, id, n int64) (bool, error) {
	var hay bool
	err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM (SELECT entidad_id FROM log_auditoria
		WHERE accion = ? AND json_extract(detalle_json, '$.motivo') = ? AND NOT `+desdeCelular+`
			AND COALESCE(json_extract(detalle_json, '$.sujeto_id'), entidad_id) = ?
		ORDER BY id DESC LIMIT ?) WHERE entidad_id <> ?)`, AccionPINRechazado, motivoIncorrecto, id, n, id).Scan(&hay)
	if err != nil {
		return false, fmt.Errorf("leer los fallos de PIN: %w", err)
	}
	return hay, nil
}

// verificarPIN es la verificación genérica: bloqueo, Argon2 fuera de la
// transacción y cuenta de intentos dentro de ella (una sola conexión de escritura).
// También con el PIN correcto se relee el bloqueo después de Argon2: los fallos
// que corren en paralelo pueden haber bloqueado mientras se verificaba.
func (s *Servicio) verificarPIN(ctx context.Context, p pedido) error {
	st, err := leerEstado(ctx, s.base.Lector(), p.sujetoID)
	if err != nil {
		return err
	}
	if st.bloqueado(s.reloj.Ahora()) {
		return s.rechazoBloqueado(ctx, nil, p, *st.hasta)
	}
	if err := ValidarFormatoPIN(p.pin); err != nil {
		return s.rechazarSolo(ctx, p, motivoFormato, ErrFormatoPIN)
	}
	ok, err := s.hash.Verificar(p.pin, p.phc)
	if err != nil {
		return err
	}
	if ok {
		// Una sola lectura decide: si no hay nada que limpiar, no se escribe (así
		// el correcto no toma la conexión de escritura); si hay, se relee abajo.
		if st, err = leerEstado(ctx, s.base.Lector(), p.sujetoID); err != nil {
			return err
		}
		if st.intentos == 0 && st.hasta == nil {
			return nil
		}
	}
	var resultado error
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		st, err := leerEstado(ctx, tx, p.sujetoID)
		if err != nil {
			return err
		}
		ahora := s.reloj.Ahora()
		if st.bloqueado(ahora) {
			resultado = s.rechazoBloqueado(ctx, tx, p, *st.hasta)
			return nil
		}
		if ok {
			// Entrar con el PIN propio no borra los fallos contra el PIN de otro (el del Dueño): si no, un Cajero los
			// prueba sin fin volviendo a entrar. Los borran el PIN del Dueño bien puesto, el desbloqueo, un PIN nuevo y
			// el fin de un bloqueo.
			if p.duenoID == p.sujetoID && st.hasta == nil {
				ajenos, err := hayFallosContraOtro(ctx, tx, p.sujetoID, st.intentos)
				if err != nil || ajenos {
					return err
				}
			}
			_, err := tx.ExecContext(ctx, "UPDATE usuario SET intentos_fallidos = 0, bloqueado_hasta = NULL WHERE id = ?", p.sujetoID)
			if err != nil {
				return fmt.Errorf("limpiar los intentos de PIN: %w", err)
			}
			return nil
		}
		if st.hasta != nil { // el bloqueo ya venció: el contador arranca de nuevo
			st.intentos = 0
		}
		st.intentos++
		var hasta any
		bloquea := st.intentos >= MaxIntentos
		var venceTxt string
		if bloquea {
			previos, err := bloqueosRecientes(ctx, tx, p.sujetoID, ahora.Add(-VentanaBloqueos), false)
			if err != nil {
				return err
			}
			venceTxt = db.Fecha(ahora.Add(DuracionDelBloqueo(previos)))
			hasta = venceTxt
		}
		if _, err := tx.ExecContext(ctx, "UPDATE usuario SET intentos_fallidos = ?, bloqueado_hasta = ? WHERE id = ?",
			st.intentos, hasta, p.sujetoID); err != nil {
			return fmt.Errorf("sumar un intento de PIN: %w", err)
		}
		id := p.duenoID
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: p.actorID, DispositivoID: p.dispositivo, Accion: AccionPINRechazado,
			Entidad: entidadAudito, EntidadID: &id,
			Detalle: detalleRechazo{AccionSolicitada: p.accion, Motivo: motivoIncorrecto, SujetoID: p.sujetoAjeno()},
		}); err != nil {
			return err
		}
		if bloquea {
			sujeto := p.sujetoID
			if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
				UsuarioID: p.actorID, DispositivoID: p.dispositivo, Accion: AccionUsuarioBloqueado,
				Entidad: entidadAudito, EntidadID: &sujeto,
				Detalle: map[string]string{"hasta": venceTxt},
			}); err != nil {
				return err
			}
		}
		resultado = ErrPINIncorrecto
		return nil
	})
	if err != nil {
		return err
	}
	return resultado
}

// rechazoBloqueado devuelve ErrPINBloqueado y audita como mucho un rechazo
// «bloqueado» por usuario, dispositivo y bloqueo. Con tx nil usa su propia transacción.
func (s *Servicio) rechazoBloqueado(ctx context.Context, tx db.Ejecutor, p pedido, hasta time.Time) error {
	errB := ErrPINBloqueado{Hasta: hasta, Espera: hasta.Sub(s.reloj.Ahora())}
	m := marcaBloqueo{sujeto: p.sujetoID, dispositivo: p.dispositivo}
	s.mm.Lock()
	ya := s.marcas[m].Equal(hasta)
	s.marcas[m] = hasta
	s.mm.Unlock()
	if ya {
		return errB
	}
	id := p.duenoID
	e := auditoria.Entrada{
		UsuarioID: p.actorID, DispositivoID: p.dispositivo, Accion: AccionPINRechazado,
		Entidad: entidadAudito, EntidadID: &id,
		Detalle: detalleRechazo{AccionSolicitada: p.accion, Motivo: motivoBloqueado},
	}
	var err error
	if tx != nil {
		_, err = s.aud.Registrar(ctx, tx, e)
	} else {
		_, err = s.aud.RegistrarSolo(ctx, e)
	}
	if err != nil {
		return errors.Join(errB, err)
	}
	return errB
}

// rechazarSolo audita un rechazo (formato) en su propia transacción.
func (s *Servicio) rechazarSolo(ctx context.Context, p pedido, motivo string, motivoErr error) error {
	id := p.duenoID
	_, err := s.aud.RegistrarSolo(ctx, auditoria.Entrada{
		UsuarioID: p.actorID, DispositivoID: p.dispositivo, Accion: AccionPINRechazado,
		Entidad: entidadAudito, EntidadID: &id,
		Detalle: detalleRechazo{AccionSolicitada: p.accion, Motivo: motivo},
	})
	if err != nil {
		return errors.Join(motivoErr, err)
	}
	return motivoErr
}

// IntentosRestantesDueno dice cuántos PIN errados puede poner todavía el Dueño antes de la espera (0 = ya está
// bloqueado).
func (s *Servicio) IntentosRestantesDueno(ctx context.Context) (int, error) {
	d, err := s.Dueno(ctx)
	if err != nil {
		return 0, err
	}
	return s.intentosRestantes(ctx, d.ID)
}

// intentosRestantes es cuántos PIN errados le faltan a un usuario para quedar bloqueado.
func (s *Servicio) intentosRestantes(ctx context.Context, usuarioID int64) (int, error) {
	e, err := leerEstado(ctx, s.base.Lector(), usuarioID)
	if err != nil {
		return 0, err
	}
	if e.bloqueado(s.reloj.Ahora()) {
		return 0, nil
	}
	return max(0, MaxIntentos-int(e.intentos)), nil
}
