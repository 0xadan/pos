package auditoria

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

// consultaSQL arma la consulta del tablero con sus parámetros. Aparte para que
// la prueba del plan (I3 de RENDIMIENTO-PC-6) mire el mismo SQL que corre.
func consultaSQL(f FiltroConsulta) (string, []any) {
	q := `SELECT a.id, a.fecha_hora, a.accion, a.usuario_id, COALESCE(u.nombre,''), a.autorizado_por, COALESCE(z.nombre,''),
		a.dispositivo_id, COALESCE(d.nombre,''), a.entidad, a.entidad_id, a.detalle_json
		FROM log_auditoria a
		LEFT JOIN usuario u ON u.id = a.usuario_id
		LEFT JOIN usuario z ON z.id = a.autorizado_por
		LEFT JOIN dispositivo d ON d.id = a.dispositivo_id
		WHERE a.fecha_hora >= ? AND a.fecha_hora < ?`
	args := []any{db.Fecha(f.Desde), db.Fecha(f.Hasta)}
	if f.Accion != "" {
		q += " AND a.accion = ?"
		args = append(args, f.Accion)
	}
	if f.UsuarioID != 0 {
		q += " AND a.usuario_id = ?"
		args = append(args, f.UsuarioID)
	}
	if f.AntesDe != 0 {
		q += " AND a.id < ?"
		args = append(args, f.AntesDe)
	}
	q += " ORDER BY a.id DESC LIMIT ?"
	args = append(args, f.Limite+1)
	return q, args
}

func (s *Servicio) consultarSQL(ctx context.Context, f FiltroConsulta) (PaginaConsulta, error) {
	q, args := consultaSQL(f)

	pag := PaginaConsulta{Entradas: []EntradaConsulta{}}
	err := s.base.EnLectura(ctx, func(tx db.Ejecutor) error {
		rows, err := tx.QueryContext(ctx, q, args...)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var (
				e         EntradaConsulta
				fecha     string
				autID     sql.NullInt64
				autNombre string
				detalle   string
			)
			if err := rows.Scan(&e.ID, &fecha, &e.Accion, &e.Usuario.ID, &e.Usuario.Nombre, &autID, &autNombre,
				&e.Dispositivo.ID, &e.Dispositivo.Nombre, &e.Entidad, &e.EntidadID, &detalle); err != nil {
				return err
			}
			if e.FechaHora, err = db.LeerFecha(fecha); err != nil {
				return fmt.Errorf("auditoría %d: %w", e.ID, err)
			}
			if autID.Valid {
				e.Autorizante = &Persona{ID: autID.Int64, Nombre: autNombre}
			}
			red, err := registro.RedactarJSON([]byte(detalle))
			if err != nil || !json.Valid(red) {
				slog.Default().Error("auditoría: detalle no redactable", "id", e.ID)
				red = []byte("{}")
			}
			e.Detalle = json.RawMessage(red)
			pag.Entradas = append(pag.Entradas, e)
		}
		return rows.Err()
	})
	if err != nil {
		return PaginaConsulta{}, fmt.Errorf("consultar auditoría: %w", err)
	}
	if len(pag.Entradas) > f.Limite {
		pag.Entradas = pag.Entradas[:f.Limite]
		id := pag.Entradas[f.Limite-1].ID
		pag.SiguienteAntesDe = &id
	}
	return pag, nil
}

func (s *Servicio) usuariosSQL(ctx context.Context) ([]UsuarioFiltro, error) {
	out := []UsuarioFiltro{}
	err := s.base.EnLectura(ctx, func(tx db.Ejecutor) error {
		rows, err := tx.QueryContext(ctx, `SELECT id, nombre, rol, activo FROM usuario ORDER BY nombre, id`)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var u UsuarioFiltro
			if err := rows.Scan(&u.ID, &u.Nombre, &u.Rol, &u.Activo); err != nil {
				return err
			}
			out = append(out, u)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("listar usuarios del filtro: %w", err)
	}
	return out, nil
}
