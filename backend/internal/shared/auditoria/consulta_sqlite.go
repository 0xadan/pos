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

// Elección del plan del tablero (I3 de RENDIMIENTO-PC-6, RNF-01). Por el índice
// log_auditoria_fecha (migración 0056) SQLite lee todas las filas del período y
// las ordena por id; por rowid recorre de la más nueva para atrás, saltea las
// posteriores al período y corta al juntar el límite. Ordenar una fila (con sus
// LEFT JOIN y el detalle) cuesta unas costoRelativoOrden veces más que saltearla
// (medido: ~2,4 µs contra ~0,3 µs). topeOrdenPorFecha acota el orden en memoria.
const (
	topeOrdenPorFecha  = 10000
	costoRelativoOrden = 8
)

// usarIndiceFecha decide el plan con dos sondeos por el índice, acotados: el
// período se cuenta hasta topeOrdenPorFecha y las filas posteriores hasta
// costoRelativoOrden veces el período (más una). Va por índice solo si el
// período tiene menos filas que el tope y las posteriores superan ese múltiplo
// (período viejo). Si no, va por rowid, el plan de siempre: nunca queda peor
// que antes del índice. Los filtros de acción y usuario no se cuentan: con
// ellos los dos planes leen las mismas filas de más.
func usarIndiceFecha(ctx context.Context, tx db.Ejecutor, f FiltroConsulta) (bool, error) {
	contar := func(tope int, cond string, args ...any) (int, error) {
		var n int
		err := tx.QueryRowContext(ctx, `SELECT count(*) FROM (SELECT 1 FROM log_auditoria INDEXED BY log_auditoria_fecha
			WHERE `+cond+` LIMIT ?)`, append(args, tope)...).Scan(&n)
		return n, err
	}
	enPeriodo, err := contar(topeOrdenPorFecha, "fecha_hora >= ? AND fecha_hora < ?", db.Fecha(f.Desde), db.Fecha(f.Hasta))
	if err != nil || enPeriodo >= topeOrdenPorFecha {
		return false, err
	}
	umbral := costoRelativoOrden * enPeriodo
	posteriores, err := contar(umbral+1, "fecha_hora >= ?", db.Fecha(f.Hasta))
	if err != nil {
		return false, err
	}
	return posteriores > umbral, nil
}

// consultaSQL arma la consulta del tablero con sus parámetros. Con porIndice
// entra por el rango de fecha (log_auditoria_fecha) y ordena; si no, el «+»
// deja la fecha como filtro y SQLite recorre por rowid de atrás para adelante.
// Aparte para que la prueba del plan mire el mismo SQL que corre.
func consultaSQL(f FiltroConsulta, porIndice bool) (string, []any) {
	fecha := "+a.fecha_hora"
	if porIndice {
		fecha = "a.fecha_hora"
	}
	q := `SELECT a.id, a.fecha_hora, a.accion, a.usuario_id, COALESCE(u.nombre,''), a.autorizado_por, COALESCE(z.nombre,''),
		a.dispositivo_id, COALESCE(d.nombre,''), a.entidad, a.entidad_id, a.detalle_json
		FROM log_auditoria a
		LEFT JOIN usuario u ON u.id = a.usuario_id
		LEFT JOIN usuario z ON z.id = a.autorizado_por
		LEFT JOIN dispositivo d ON d.id = a.dispositivo_id
		WHERE ` + fecha + ` >= ? AND ` + fecha + ` < ?`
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
	pag := PaginaConsulta{Entradas: []EntradaConsulta{}}
	err := s.base.EnLectura(ctx, func(tx db.Ejecutor) error {
		porIndice, err := usarIndiceFecha(ctx, tx, f)
		if err != nil {
			return err
		}
		q, args := consultaSQL(f, porIndice)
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
			if e.Accion == AccionBackupSubido {
				e.Usuario.Nombre = "Sistema"
			}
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
