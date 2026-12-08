package usuarios

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

// Acciones de auditoría de este paquete (RN-21, RF-46).
const (
	AccionPINRechazado        = "PIN_RECHAZADO"
	AccionPINDuenoConfigurado = "PIN_DUENO_CONFIGURADO"
	AccionPINDuenoCambiado    = "PIN_DUENO_CAMBIADO"
)

// Acciones devuelve el catálogo de este paquete para auditoria.NuevoServicio.
func Acciones() []string {
	return []string{AccionPINRechazado, AccionPINDuenoConfigurado, AccionPINDuenoCambiado}
}

// Valores de la tabla usuario.
const (
	rolDueno      = "DUENO"
	nombreDueno   = "Dueño"
	entidadAudito = "usuario"
)

// Motivos del rechazo en detalle_json.
const (
	motivoIncorrecto = "incorrecto"
	motivoFormato    = "formato"
)

// errAccionVacia: RequierePIN sin acción es un error de programación.
var errAccionVacia = errors.New("solicitud de PIN sin acción")

// errVariosDuenos: no debería pasar (AsegurarDueno crea uno solo).
var errVariosDuenos = errors.New("hay más de un usuario Dueño sin baja")

// Usuario es un usuario sin el hash del PIN.
type Usuario struct {
	ID       int64
	Nombre   string
	Rol      string
	TienePIN bool
	Activo   bool
}

// Servicio maneja al Dueño y su PIN.
type Servicio struct {
	base  *db.Base
	reloj reloj.Reloj
	hash  *Hasheador
	aud   *auditoria.Servicio
}

// NuevoServicio arma el servicio. La auditoría tiene que aceptar Acciones().
func NuevoServicio(b *db.Base, r reloj.Reloj, h *Hasheador, a *auditoria.Servicio) *Servicio {
	return &Servicio{base: b, reloj: r, hash: h, aud: a}
}

// consultaDueno trae los Dueños sin baja lógica (pueden tener activo = 0).
const consultaDueno = `SELECT id, nombre, rol, pin_hash, activo FROM usuario
	WHERE rol = 'DUENO' AND deleted_at IS NULL ORDER BY id LIMIT 2`

// filaDueno es el Dueño con su hash (solo dentro del paquete).
type filaDueno struct {
	Usuario
	pinHash sql.NullString
}

// leerDueno devuelve el único Dueño sin baja lógica (puede tener activo = 0); ErrSinDueno si no hay.
func leerDueno(ctx context.Context, q db.Ejecutor) (filaDueno, error) {
	rows, err := q.QueryContext(ctx, consultaDueno)
	if err != nil {
		return filaDueno{}, fmt.Errorf("buscar el Dueño: %w", err)
	}
	defer rows.Close()
	var fs []filaDueno
	for rows.Next() {
		var f filaDueno
		var activo int64
		if err := rows.Scan(&f.ID, &f.Nombre, &f.Rol, &f.pinHash, &activo); err != nil {
			return filaDueno{}, fmt.Errorf("leer el Dueño: %w", err)
		}
		f.Activo = activo == 1
		f.TienePIN = f.pinHash.Valid
		fs = append(fs, f)
	}
	if err := rows.Err(); err != nil {
		return filaDueno{}, fmt.Errorf("leer el Dueño: %w", err)
	}
	switch len(fs) {
	case 0:
		return filaDueno{}, ErrSinDueno
	case 1:
		return fs[0], nil
	default:
		return filaDueno{}, errVariosDuenos
	}
}

// HayDueno dice si hay un Dueño sin baja lógica (puede tener activo = 0).
func (s *Servicio) HayDueno(ctx context.Context) (bool, error) {
	var hay bool
	if err := s.base.Lector().QueryRowContext(ctx,
		"SELECT EXISTS (SELECT 1 FROM usuario WHERE rol = 'DUENO' AND deleted_at IS NULL)").Scan(&hay); err != nil {
		return false, fmt.Errorf("buscar el Dueño: %w", err)
	}
	return hay, nil
}

// Dueno devuelve el Dueño sin baja lógica (puede tener activo = 0); ErrSinDueno si no hay.
func (s *Servicio) Dueno(ctx context.Context) (Usuario, error) {
	f, err := leerDueno(ctx, s.base.Lector())
	if err != nil {
		return Usuario{}, err
	}
	return f.Usuario, nil
}

// AsegurarDueno crea el Dueño sin PIN si no hay uno sin baja lógica (hueco 4). Corre
// en una transacción IMMEDIATE sobre la única conexión de escritura, así dos
// llamadas simultáneas (aun de dos procesos) dejan un solo Dueño. creado dice
// si lo creó esta llamada.
func (s *Servicio) AsegurarDueno(ctx context.Context) (Usuario, bool, error) {
	var u Usuario
	creado := false
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		f, err := leerDueno(ctx, tx)
		if err == nil {
			u = f.Usuario
			return nil
		}
		if !errors.Is(err, ErrSinDueno) {
			return err
		}
		ahora := db.Fecha(s.reloj.Ahora())
		r, err := tx.ExecContext(ctx, `INSERT INTO usuario (nombre, rol, pin_hash, activo, created_at, updated_at)
			VALUES (?, ?, NULL, 1, ?, ?)`, nombreDueno, rolDueno, ahora, ahora)
		if err != nil {
			return fmt.Errorf("crear el Dueño: %w", err)
		}
		id, err := r.LastInsertId()
		if err != nil {
			return fmt.Errorf("crear el Dueño: %w", err)
		}
		u = Usuario{ID: id, Nombre: nombreDueno, Rol: rolDueno, TienePIN: false, Activo: true}
		creado = true
		return nil
	})
	if err != nil {
		return Usuario{}, false, err
	}
	return u, creado, nil
}

// FijarPINDueno guarda el primer PIN del Dueño y audita
// PIN_DUENO_CONFIGURADO en la misma transacción. Si ya hay PIN, da
// ErrPINYaConfigurado sin tocar nada (para cambiarlo, CambiarPINDueno). Un Dueño
// inactivo (activo = 0) cuenta como que no hay Dueño: ErrSinDueno.
func (s *Servicio) FijarPINDueno(ctx context.Context, pin registro.Secreto, dispositivoID int64) error {
	if err := ValidarFormatoPIN(pin); err != nil {
		return err
	}
	d, err := s.Dueno(ctx)
	if err != nil {
		return err
	}
	if !d.Activo {
		return ErrSinDueno
	}
	if d.TienePIN {
		return ErrPINYaConfigurado
	}
	// Argon2 fuera de la transacción: no retiene la conexión de escritura.
	phc, err := s.hash.Hashear(pin)
	if err != nil {
		return err
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		f, err := leerDueno(ctx, tx)
		if err != nil {
			return err
		}
		if !f.Activo {
			return ErrSinDueno
		}
		if f.TienePIN {
			return ErrPINYaConfigurado
		}
		ahora := db.Fecha(s.reloj.Ahora())
		r, err := tx.ExecContext(ctx, `UPDATE usuario SET pin_hash = ?, updated_at = ?
			WHERE id = ? AND pin_hash IS NULL`, phc, ahora, f.ID)
		if err != nil {
			return fmt.Errorf("guardar el PIN del Dueño: %w", err)
		}
		n, err := r.RowsAffected()
		if err != nil {
			return fmt.Errorf("guardar el PIN del Dueño: %w", err)
		}
		if n != 1 {
			return ErrPINYaConfigurado
		}
		id := f.ID
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     id,
			DispositivoID: dispositivoID,
			Accion:        AccionPINDuenoConfigurado,
			Entidad:       entidadAudito,
			EntidadID:     &id,
		})
		return err
	})
}

// CambiarPINDueno reemplaza el PIN del Dueño y audita PIN_DUENO_CAMBIADO en
// la misma transacción (RF-26, RN-21). El PIN actual se verifica con
// RequierePIN (un rechazo queda auditado).
func (s *Servicio) CambiarPINDueno(ctx context.Context, actual, nuevo registro.Secreto, dispositivoID int64) error {
	if err := ValidarFormatoPIN(nuevo); err != nil {
		return err
	}
	previo, err := leerDueno(ctx, s.base.Lector())
	if err != nil {
		return err
	}
	if _, err := s.RequierePIN(ctx, Solicitud{
		Accion: AccionPINDuenoCambiado, OperadorID: previo.ID, DispositivoID: dispositivoID, PIN: actual,
	}); err != nil {
		return err
	}
	// Argon2 fuera de la transacción: no retiene la conexión de escritura.
	phc, err := s.hash.Hashear(nuevo)
	if err != nil {
		return err
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		// La condición sobre el hash anterior evita pisar un cambio simultáneo.
		r, err := tx.ExecContext(ctx, `UPDATE usuario SET pin_hash = ?, updated_at = ?
			WHERE id = ? AND pin_hash = ? AND activo = 1`, phc, db.Fecha(s.reloj.Ahora()), previo.ID, previo.pinHash)
		if err != nil {
			return fmt.Errorf("cambiar el PIN del Dueño: %w", err)
		}
		n, err := r.RowsAffected()
		if err != nil {
			return fmt.Errorf("cambiar el PIN del Dueño: %w", err)
		}
		if n != 1 {
			return ErrPINIncorrecto
		}
		id := previo.ID
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     id,
			AutorizadoPor: &id,
			DispositivoID: dispositivoID,
			Accion:        AccionPINDuenoCambiado,
			Entidad:       entidadAudito,
			EntidadID:     &id,
		})
		return err
	})
}

// Solicitud pide autorizar una acción de RN-21 con el PIN del Dueño.
type Solicitud struct {
	Accion        string // acción de RN-21 que se quiere autorizar (no vacía)
	OperadorID    int64  // en PC-1 = Dueño
	DispositivoID int64
	PIN           registro.Secreto
}

// Autorizacion es el resultado de un PIN correcto: la acción la guarda en su
// fila de auditoría como autorizado_por.
type Autorizacion struct{ AutorizadoPor int64 }

// detalleRechazo es el detalle_json de PIN_RECHAZADO (nunca el PIN ni el hash).
type detalleRechazo struct {
	AccionSolicitada string `json:"accion_solicitada"`
	Motivo           string `json:"motivo"`
}

// RequierePIN verifica el PIN del Dueño para una acción sensible.
//
// Se llama ANTES de abrir la transacción de la acción: un rechazo se audita
// con su propia transacción (RegistrarSolo) y, como hay una sola conexión de
// escritura, adentro de otra transacción espera hasta que venza ctx.
//
//   - Sin Dueño, o Dueño inactivo (activo = 0): ErrSinDueno, sin auditoría
//     ni Argon2 (RN-21: un usuario desactivado no autoriza). Dueño sin PIN: ErrPINSinConfigurar (sin auditoría).
//   - Formato inválido: ErrFormatoPIN, auditado (motivo "formato"), sin Argon2.
//   - PIN incorrecto: ErrPINIncorrecto, auditado (motivo "incorrecto").
//   - pin_hash guardado dañado: ErrHashInvalido, sin auditoría.
//   - PIN correcto: Autorizacion del Dueño, sin fila propia.
//
// No toca intentos_fallidos ni bloqueado_hasta (el bloqueo es de PC-4).
func (s *Servicio) RequierePIN(ctx context.Context, sol Solicitud) (Autorizacion, error) {
	if strings.TrimSpace(sol.Accion) == "" {
		return Autorizacion{}, errAccionVacia
	}
	d, err := leerDueno(ctx, s.base.Lector())
	if err != nil {
		return Autorizacion{}, err
	}
	if !d.Activo {
		return Autorizacion{}, ErrSinDueno
	}
	if !d.pinHash.Valid {
		return Autorizacion{}, ErrPINSinConfigurar
	}
	if err := ValidarFormatoPIN(sol.PIN); err != nil {
		return Autorizacion{}, s.rechazar(ctx, sol, d.ID, motivoFormato, ErrFormatoPIN)
	}
	ok, err := s.hash.Verificar(sol.PIN, d.pinHash.String)
	if err != nil {
		return Autorizacion{}, err
	}
	if !ok {
		return Autorizacion{}, s.rechazar(ctx, sol, d.ID, motivoIncorrecto, ErrPINIncorrecto)
	}
	return Autorizacion{AutorizadoPor: d.ID}, nil
}

// rechazar audita PIN_RECHAZADO y devuelve motivoErr (unido al error de la
// auditoría, si falló).
func (s *Servicio) rechazar(ctx context.Context, sol Solicitud, duenoID int64, motivo string, motivoErr error) error {
	id := duenoID
	_, err := s.aud.RegistrarSolo(ctx, auditoria.Entrada{
		UsuarioID:     sol.OperadorID,
		DispositivoID: sol.DispositivoID,
		Accion:        AccionPINRechazado,
		Entidad:       entidadAudito,
		EntidadID:     &id,
		Detalle:       detalleRechazo{AccionSolicitada: sol.Accion, Motivo: motivo},
	})
	if err != nil {
		return errors.Join(motivoErr, err)
	}
	return motivoErr
}
