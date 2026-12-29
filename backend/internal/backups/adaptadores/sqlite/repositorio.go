// Package sqlite guarda el registro de backups, la cola de subida y la
// conexion con Drive (migracion 0033) y los secretos cifrados (RF-25, RN-07).
//
// Los repositorios no tienen estado: cada metodo recibe el db.Ejecutor (la
// transaccion de quien llama o el lector).
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/shared/db"
)

// Repositorio es el acceso a backup, backup_subida y drive_conexion.
type Repositorio struct{}

func NuevoRepositorio() *Repositorio { return &Repositorio{} }

// InsertarBackup agrega la fila de backup (id, creadoEn de b se ignoran: created_at = ahora).
func (*Repositorio) InsertarBackup(ctx context.Context, q db.Ejecutor, b dominio.Backup, ahora time.Time) (int64, error) {
	var archivo, sha, errCorto any
	var tam any
	if b.Archivo != "" {
		archivo, tam, sha = b.Archivo, b.TamanoBytes, b.SHA256
	}
	if b.Error != "" {
		errCorto = b.Error
	}
	origen, turno := dominio.OrigenCierreZ, any(b.TurnoID)
	if b.SinTurno() {
		origen, turno = b.Origen, nil
	}
	r, err := q.ExecContext(ctx, `INSERT INTO backup (turno_id, origen, estado, archivo, tamano_bytes, sha256, error, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, turno, origen, b.Estado, archivo, tam, sha, errCorto, db.Fecha(ahora))
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}

// EncolarSubida agrega la subida PENDIENTE de un backup CREADO, vencida ya.
func (*Repositorio) EncolarSubida(ctx context.Context, q db.Ejecutor, backupID int64, ahora time.Time) error {
	f := db.Fecha(ahora)
	_, err := q.ExecContext(ctx, `INSERT INTO backup_subida (backup_id, estado, intentos, proximo_intento, created_at, updated_at)
		VALUES (?, 'PENDIENTE', 0, ?, ?, ?)`, backupID, f, f, f)
	return err
}

// Conexion lee la fila única de drive_conexion.
func (*Repositorio) Conexion(ctx context.Context, q db.Ejecutor) (dominio.Conexion, error) {
	var c dominio.Conexion
	var carpeta, en sql.NullString
	if err := q.QueryRowContext(ctx, "SELECT estado, carpeta_id, conectada_en FROM drive_conexion WHERE id = 1").Scan(&c.Estado, &carpeta, &en); err != nil {
		return dominio.Conexion{}, err
	}
	c.CarpetaID = carpeta.String
	if en.Valid {
		t, err := db.LeerFecha(en.String)
		if err != nil {
			return dominio.Conexion{}, err
		}
		c.ConectadaEn = &t
	}
	return c, nil
}

const columnasBackup = `b.id, b.turno_id, b.origen, b.estado, b.archivo, b.tamano_bytes, b.sha256, b.error, b.created_at,
	s.estado, s.drive_file_id, s.intentos, s.proximo_intento, s.ultimo_error, s.subido_en`

// ListarBackups devuelve los últimos backups (el más reciente primero) con su subida.
func (*Repositorio) ListarBackups(ctx context.Context, q db.Ejecutor, limite int) ([]dominio.Backup, error) {
	rows, err := q.QueryContext(ctx, "SELECT "+columnasBackup+`, COALESCE(
		(SELECT u.nombre FROM caja_turno t JOIN usuario u ON u.id = t.usuario_id WHERE t.id = b.turno_id),
		(SELECT u.nombre FROM log_auditoria a JOIN usuario u ON u.id = a.usuario_id
		 WHERE b.turno_id IS NULL AND a.accion = 'BACKUP_CREADO' AND a.entidad = 'backup' AND a.entidad_id = b.id LIMIT 1),
		'') FROM backup b LEFT JOIN backup_subida s ON s.backup_id = b.id
		ORDER BY b.id DESC LIMIT ?`, limite)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []dominio.Backup
	for rows.Next() {
		var cajero string
		b, err := leerBackup(rows, &cajero)
		if err != nil {
			return nil, err
		}
		b.CajeroNombre = cajero
		out = append(out, b)
	}
	return out, rows.Err()
}

// ObtenerSubida devuelve la subida de un backup; dominio.ErrBackupNoExiste si no hay cola para ese id.
func (*Repositorio) ObtenerSubida(ctx context.Context, q db.Ejecutor, backupID int64) (dominio.Subida, error) {
	var estado string
	var id, prox, ue, subido sql.NullString
	var intentos int
	err := q.QueryRowContext(ctx, `SELECT estado, drive_file_id, intentos, proximo_intento, ultimo_error, subido_en
		FROM backup_subida WHERE backup_id = ?`, backupID).Scan(&estado, &id, &intentos, &prox, &ue, &subido)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.Subida{}, dominio.ErrBackupNoExiste
	}
	if err != nil {
		return dominio.Subida{}, err
	}
	return armarSubida(estado, id, intentos, prox, ue, subido)
}

// ReintentarSubida pasa la subida de ERROR a PENDIENTE, vencida ya. Devuelve
// false si no estaba en ERROR.
func (*Repositorio) ReintentarSubida(ctx context.Context, q db.Ejecutor, backupID int64, ahora time.Time) (bool, error) {
	f := db.Fecha(ahora)
	r, err := q.ExecContext(ctx, `UPDATE backup_subida SET estado = 'PENDIENTE', proximo_intento = ?, updated_at = ?
		WHERE backup_id = ? AND estado = 'ERROR'`, f, f, backupID)
	if err != nil {
		return false, err
	}
	n, err := r.RowsAffected()
	return n == 1, err
}

// unaFila exige que el UPDATE de cierre haya tocado exactamente una fila: si no,
// la subida ya no estaba en el estado esperado (error, no exito silencioso).
func unaFila(r sql.Result, err error, que string, backupID int64) error {
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("%s del backup %d: %w", que, backupID, dominio.ErrSubidaCambio)
	}
	return nil
}

type escaner interface{ Scan(dest ...any) error }

func leerBackup(r escaner, extra ...any) (dominio.Backup, error) {
	var b dominio.Backup
	var archivo, sha, ec sql.NullString
	var tam, turno sql.NullInt64
	var creado string
	var sEstado, sID, sProx, sErr, sSubido sql.NullString
	var sIntentos sql.NullInt64
	if err := r.Scan(append([]any{&b.ID, &turno, &b.Origen, &b.Estado, &archivo, &tam, &sha, &ec, &creado,
		&sEstado, &sID, &sIntentos, &sProx, &sErr, &sSubido}, extra...)...); err != nil {
		return b, err
	}
	b.TurnoID = turno.Int64
	b.Archivo, b.SHA256, b.Error, b.TamanoBytes = archivo.String, sha.String, ec.String, tam.Int64
	t, err := db.LeerFecha(creado)
	if err != nil {
		return b, err
	}
	b.CreadoEn = t
	if sEstado.Valid {
		s, err := armarSubida(sEstado.String, sID, int(sIntentos.Int64), sProx, sErr, sSubido)
		if err != nil {
			return b, err
		}
		b.Subida = &s
	}
	return b, nil
}

func armarSubida(estado string, id sql.NullString, intentos int, prox, ue, subido sql.NullString) (dominio.Subida, error) {
	s := dominio.Subida{Estado: dominio.EstadoSubida(estado), DriveFileID: id.String, Intentos: intentos, UltimoError: ue.String}
	var err error
	if s.ProximoIntento, err = fechaOpcional(prox); err != nil {
		return s, err
	}
	s.SubidoEn, err = fechaOpcional(subido)
	return s, err
}

func fechaOpcional(s sql.NullString) (*time.Time, error) {
	if !s.Valid {
		return nil, nil
	}
	t, err := db.LeerFecha(s.String)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// ObtenerBackup devuelve un backup con su subida; dominio.ErrBackupNoExiste si no existe.
func (*Repositorio) ObtenerBackup(ctx context.Context, q db.Ejecutor, id int64) (dominio.Backup, error) {
	b, err := leerBackup(q.QueryRowContext(ctx, "SELECT "+columnasBackup+` FROM backup b LEFT JOIN backup_subida s ON s.backup_id = b.id
		WHERE b.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.Backup{}, dominio.ErrBackupNoExiste
	}
	return b, err
}

// SiguienteVencida devuelve el backup PENDIENTE vencido mas nuevo (la cola sube de a una). Uno
// programado más lejos que la espera máxima quedó de una hora adelantada que se corrigió: también le toca.
func (*Repositorio) SiguienteVencida(ctx context.Context, q db.Ejecutor, ahora time.Time) (int64, bool, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT backup_id FROM backup_subida
		WHERE estado = 'PENDIENTE' AND (proximo_intento IS NULL OR proximo_intento <= ? OR proximo_intento > ?)
		ORDER BY backup_id DESC LIMIT 1`, db.Fecha(ahora), db.Fecha(ahora.Add(dominio.EsperaSubidaMaxima))).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return id, err == nil, err
}

// IniciarIntento pasa PENDIENTE a SUBIENDO. false si ya no estaba PENDIENTE.
func (*Repositorio) IniciarIntento(ctx context.Context, q db.Ejecutor, backupID int64, ahora time.Time) (bool, error) {
	f := db.Fecha(ahora)
	r, err := q.ExecContext(ctx, `UPDATE backup_subida SET estado = 'SUBIENDO', ultimo_intento_en = ?, updated_at = ?
		WHERE backup_id = ? AND estado = 'PENDIENTE'`, f, f, backupID)
	if err != nil {
		return false, err
	}
	n, err := r.RowsAffected()
	return n == 1, err
}

// GuardarDriveFileID guarda el ID generado antes de subir (solo si no habia uno).
func (*Repositorio) GuardarDriveFileID(ctx context.Context, q db.Ejecutor, backupID int64, id string, ahora time.Time) error {
	r, err := q.ExecContext(ctx, `UPDATE backup_subida SET drive_file_id = ?, updated_at = ?
		WHERE backup_id = ? AND estado = 'SUBIENDO' AND drive_file_id IS NULL`, id, db.Fecha(ahora), backupID)
	return unaFila(r, err, "guardar el id", backupID)
}

// MarcarSubido cierra la subida (SUBIENDO a SUBIDO) con el ID ya guardado.
func (*Repositorio) MarcarSubido(ctx context.Context, q db.Ejecutor, backupID int64, ahora time.Time) error {
	f := db.Fecha(ahora)
	r, err := q.ExecContext(ctx, `UPDATE backup_subida SET estado = 'SUBIDO', intentos = intentos + 1, subido_en = ?,
		proximo_intento = NULL, ultimo_error = NULL, updated_at = ? WHERE backup_id = ? AND estado = 'SUBIENDO'`, f, f, backupID)
	return unaFila(r, err, "marcar subido", backupID)
}

// ProgramarReintento vuelve a PENDIENTE gastando un intento.
func (*Repositorio) ProgramarReintento(ctx context.Context, q db.Ejecutor, backupID int64, proximo time.Time, codigo string, ahora time.Time) error {
	r, err := q.ExecContext(ctx, `UPDATE backup_subida SET estado = 'PENDIENTE', intentos = intentos + 1, proximo_intento = ?,
		ultimo_error = ?, updated_at = ? WHERE backup_id = ? AND estado = 'SUBIENDO'`, db.Fecha(proximo), codigo, db.Fecha(ahora), backupID)
	return unaFila(r, err, "programar el reintento", backupID)
}

// MarcarError pasa a ERROR (solo sale con Reintentar) gastando un intento.
func (*Repositorio) MarcarError(ctx context.Context, q db.Ejecutor, backupID int64, codigo string, ahora time.Time) error {
	r, err := q.ExecContext(ctx, `UPDATE backup_subida SET estado = 'ERROR', intentos = intentos + 1, proximo_intento = NULL,
		ultimo_error = ?, updated_at = ? WHERE backup_id = ? AND estado = 'SUBIENDO'`, codigo, db.Fecha(ahora), backupID)
	return unaFila(r, err, "marcar error", backupID)
}

// SoltarSinGastar vuelve a PENDIENTE sin gastar intentos ni mover proximo_intento.
func (*Repositorio) SoltarSinGastar(ctx context.Context, q db.Ejecutor, backupID int64, ahora time.Time) error {
	r, err := q.ExecContext(ctx, `UPDATE backup_subida SET estado = 'PENDIENTE', updated_at = ?
		WHERE backup_id = ? AND estado = 'SUBIENDO'`, db.Fecha(ahora), backupID)
	return unaFila(r, err, "soltar la subida", backupID)
}

// RecuperarSubiendo pasa SUBIENDO a PENDIENTE, vencida ya (arranque del servidor).
func (*Repositorio) RecuperarSubiendo(ctx context.Context, q db.Ejecutor, ahora time.Time) error {
	f := db.Fecha(ahora)
	_, err := q.ExecContext(ctx, `UPDATE backup_subida SET estado = 'PENDIENTE', proximo_intento = ?, updated_at = ?
		WHERE estado = 'SUBIENDO'`, f, f)
	return err
}

// RecuperarSubiendoViejas pasa a PENDIENTE, vencida ya, las SUBIENDO cuyo ultimo
// intento es anterior a `antes` (el cierre fallo y nadie las retomo) o quedo en el futuro (se corrigio la hora). Devuelve cuantas.
func (*Repositorio) RecuperarSubiendoViejas(ctx context.Context, q db.Ejecutor, antes, ahora time.Time) (int, error) {
	f := db.Fecha(ahora)
	r, err := q.ExecContext(ctx, `UPDATE backup_subida SET estado = 'PENDIENTE', proximo_intento = ?, updated_at = ?
		WHERE estado = 'SUBIENDO' AND (ultimo_intento_en IS NULL OR ultimo_intento_en < ? OR ultimo_intento_en > ?)`, f, f, db.Fecha(antes), f)
	if err != nil {
		return 0, err
	}
	n, err := r.RowsAffected()
	return int(n), err
}

// LimpiarIDsPendientes olvida los drive_file_id de lo PENDIENTE o en ERROR (otra app u otra cuenta de Google no los ve).
func (*Repositorio) LimpiarIDsPendientes(ctx context.Context, q db.Ejecutor, ahora time.Time) error {
	_, err := q.ExecContext(ctx, `UPDATE backup_subida SET drive_file_id = NULL, updated_at = ?
		WHERE estado IN ('PENDIENTE', 'ERROR') AND drive_file_id IS NOT NULL`, db.Fecha(ahora))
	return err
}

// FijarConectada deja la conexion CONECTADA; limpiarCarpeta olvida la carpeta guardada.
func (*Repositorio) FijarConectada(ctx context.Context, q db.Ejecutor, ahora time.Time, limpiarCarpeta bool) error {
	f := db.Fecha(ahora)
	if limpiarCarpeta {
		_, err := q.ExecContext(ctx, `UPDATE drive_conexion SET estado = 'CONECTADA', carpeta_id = NULL, conectada_en = ?, updated_at = ? WHERE id = 1`, f, f)
		return err
	}
	_, err := q.ExecContext(ctx, `UPDATE drive_conexion SET estado = 'CONECTADA', conectada_en = ?, updated_at = ? WHERE id = 1`, f, f)
	return err
}

// FijarDesconectada deja la conexion DESCONECTADA (la carpeta se conserva).
func (*Repositorio) FijarDesconectada(ctx context.Context, q db.Ejecutor, ahora time.Time) error {
	_, err := q.ExecContext(ctx, `UPDATE drive_conexion SET estado = 'DESCONECTADA', conectada_en = NULL, updated_at = ? WHERE id = 1`, db.Fecha(ahora))
	return err
}

// FijarReautorizar pasa CONECTADA a REAUTORIZAR (invalid_grant).
func (*Repositorio) FijarReautorizar(ctx context.Context, q db.Ejecutor, ahora time.Time) error {
	_, err := q.ExecContext(ctx, `UPDATE drive_conexion SET estado = 'REAUTORIZAR', updated_at = ?
		WHERE id = 1 AND estado = 'CONECTADA'`, db.Fecha(ahora))
	return err
}

// GuardarCarpeta guarda el ID de la carpeta antes de crearla (solo si no habia una).
// Devuelve la carpeta vigente (la guardada o la que ya estaba).
func (*Repositorio) GuardarCarpeta(ctx context.Context, q db.Ejecutor, id string, ahora time.Time) (string, error) {
	if _, err := q.ExecContext(ctx, `UPDATE drive_conexion SET carpeta_id = ?, updated_at = ? WHERE id = 1 AND carpeta_id IS NULL`, id, db.Fecha(ahora)); err != nil {
		return "", err
	}
	var vigente string
	err := q.QueryRowContext(ctx, "SELECT carpeta_id FROM drive_conexion WHERE id = 1").Scan(&vigente)
	return vigente, err
}

// LimpiarCarpeta olvida la carpeta (se creo otra al fallar la anterior).
func (*Repositorio) LimpiarCarpeta(ctx context.Context, q db.Ejecutor, ahora time.Time) error {
	_, err := q.ExecContext(ctx, `UPDATE drive_conexion SET carpeta_id = NULL, updated_at = ? WHERE id = 1`, db.Fecha(ahora))
	return err
}

// UltimoZSinBackup devuelve el ultimo turno cerrado con Cierre Z (el de cierre mas reciente) si no
// tiene fila en backup. false si no hay turnos cerrados, el ultimo ya tiene su fila o la base se
// restauro de un backup despues de ese cierre (RESTAURAR_BACKUP posterior: el Z es anterior a su
// fila de backup, no hubo corte). Solo lectura.
func (*Repositorio) UltimoZSinBackup(ctx context.Context, q db.Ejecutor) (int64, bool, error) {
	var id int64
	var fila sql.NullInt64
	// Primero el ultimo turno cerrado y recien despues su backup y la auditoria: con la
	// subconsulta en la lista de columnas, SQLite la evaluaba por cada turno cerrado antes de
	// ordenar (RENDIMIENTO-PC-6, I4: 1.000 turnos sin fila tardaban mas de 10 s al arrancar).
	err := q.QueryRowContext(ctx, `WITH ultimo AS (SELECT id, cierre FROM caja_turno
		WHERE estado = 'CERRADO' ORDER BY cierre DESC, id DESC LIMIT 1)
		SELECT u.id, COALESCE((SELECT b.id FROM backup b WHERE b.turno_id = u.id LIMIT 1),
			(SELECT a.id FROM log_auditoria a WHERE a.accion = 'RESTAURAR_BACKUP' AND a.fecha_hora >= u.cierre LIMIT 1))
		FROM ultimo u`).Scan(&id, &fila)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, !fila.Valid, nil
}

// BytesSubidos suma lo que este POS subió a Drive. No consulta Drive.
func (*Repositorio) BytesSubidos(ctx context.Context, q db.Ejecutor) (int64, error) {
	var total int64
	err := q.QueryRowContext(ctx, `SELECT COALESCE(SUM(b.tamano_bytes), 0) FROM backup b
		JOIN backup_subida s ON s.backup_id = b.id WHERE s.estado = 'SUBIDO'`).Scan(&total)
	return total, err
}
