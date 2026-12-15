package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
)

// InsertarNota agrega una nota pendiente (RF-91).
func (*Repositorio) InsertarNota(ctx context.Context, q db.Ejecutor, texto string, usuarioID, dispositivoID, turnoOrigenID int64, ahora time.Time) (int64, error) {
	res, err := q.ExecContext(ctx, `INSERT INTO nota_turno (texto, creada_por, dispositivo_id, turno_origen_id, creada_en)
		VALUES (?, ?, ?, ?, ?)`, texto, usuarioID, dispositivoID, nuloSiCero(turnoOrigenID), db.Fecha(ahora))
	if err != nil {
		return 0, fmt.Errorf("guardar la nota: %w", err)
	}
	return res.LastInsertId()
}

const selectNota = `SELECT n.id, n.texto, n.creada_por, uc.nombre, n.creada_en,
	COALESCE(n.hecha_por, 0), COALESCE(uh.nombre, ''), COALESCE(n.hecha_en, ''), COALESCE(n.turno_origen_id, 0)
	FROM nota_turno n
	JOIN usuario uc ON uc.id = n.creada_por
	LEFT JOIN usuario uh ON uh.id = n.hecha_por`

func leerNota(sc interface{ Scan(...any) error }) (dominio.NotaTurno, error) {
	var (
		n             dominio.NotaTurno
		creada, hecha string
	)
	if err := sc.Scan(&n.ID, &n.Texto, &n.CreadaPorID, &n.CreadaPor, &creada, &n.HechaPorID, &n.HechaPor, &hecha, &n.TurnoOrigenID); err != nil {
		return n, err
	}
	var err error
	if n.CreadaEn, err = db.LeerFecha(creada); err != nil {
		return n, fmt.Errorf("fecha de la nota %d: %w", n.ID, err)
	}
	if hecha != "" {
		if n.HechaEn, err = db.LeerFecha(hecha); err != nil {
			return n, fmt.Errorf("fecha de la nota %d: %w", n.ID, err)
		}
	}
	return n, nil
}

// ListarNotas lee las notas según el filtro. Las pendientes salen de la más vieja a la más nueva; las
// hechas y «todas», de la más nueva a la más vieja.
func (*Repositorio) ListarNotas(ctx context.Context, q db.Ejecutor, f dominio.FiltroNotas) ([]dominio.NotaTurno, error) {
	consulta := selectNota
	switch f {
	case dominio.NotasPendientes:
		consulta += ` WHERE n.hecha_por IS NULL ORDER BY n.id`
	case dominio.NotasHechas:
		consulta += ` WHERE n.hecha_por IS NOT NULL ORDER BY n.hecha_en DESC, n.id DESC`
	default:
		consulta += ` ORDER BY n.id DESC`
	}
	filas, err := q.QueryContext(ctx, consulta)
	if err != nil {
		return nil, fmt.Errorf("listar las notas: %w", err)
	}
	defer filas.Close()
	out := []dominio.NotaTurno{}
	for filas.Next() {
		n, err := leerNota(filas)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, filas.Err()
}

// ObtenerNota lee una nota por id.
func (*Repositorio) ObtenerNota(ctx context.Context, q db.Ejecutor, id int64) (dominio.NotaTurno, error) {
	n, err := leerNota(q.QueryRowContext(ctx, selectNota+` WHERE n.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return n, dominio.ErrNotaNoExiste
	}
	return n, err
}

// MarcarNotaHecha pasa la nota de pendiente a hecha con usuario y hora (RF-91).
func (r *Repositorio) MarcarNotaHecha(ctx context.Context, q db.Ejecutor, id, usuarioID int64, ahora time.Time) error {
	res, err := q.ExecContext(ctx, `UPDATE nota_turno SET hecha_por = ?, hecha_en = ?
		WHERE id = ? AND hecha_por IS NULL`, usuarioID, db.Fecha(ahora), id)
	if err != nil {
		return fmt.Errorf("marcar la nota hecha: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 1 {
		return nil
	}
	if _, err := r.ObtenerNota(ctx, q, id); err != nil {
		return err
	}
	return dominio.ErrNotaYaHecha
}

func nuloSiCero(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}
