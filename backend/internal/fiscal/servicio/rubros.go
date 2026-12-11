package servicio

import (
	"context"
	"fmt"
	"slices"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

// Rubros que puede facturar cada CUIT (T-PC3-05, RF-54, RN-21, dec. 2). Sin filas el CUIT factura todo; una vez
// configurado no vuelve a «todos» por accidente (el PUT vacío se rechaza).

// ErrRubrosVacios: el PUT sin rubros.
var ErrRubrosVacios = &dominio.Error{Codigo: CodigoRubrosVacios, Mensaje: "Marcá al menos un rubro."}

var errRubroInvalido = &dominio.Error{Codigo: dominio.CodigoDatosInvalidos, Mensaje: "Ese rubro no existe."}

// CodigoRubrosVacios es el código de ErrRubrosVacios.
const CodigoRubrosVacios = "rubros_vacios"

// RubrosDelCuit devuelve los rubros habilitados, ordenados; vacío = factura todos.
func (s *Servicio) RubrosDelCuit(ctx context.Context, cuit string) ([]int64, error) {
	var out []int64
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := s.leer(ctx, q, cuit); err != nil {
			return err
		}
		var err error
		out, err = s.RubrosHabilitados(ctx, q, cuit)
		return err
	})
	if out == nil {
		out = []int64{}
	}
	return out, err
}

// GuardarRubros reemplaza la lista con PIN del Dueño y auditoría (detalle {cuit, accion:"rubros_cuit", rubro_ids}).
// Un PUT sin cambios no escribe ni audita.
func (s *Servicio) GuardarRubros(ctx context.Context, cuit string, ids []int64, pin registro.Secreto) ([]int64, error) {
	if len(ids) == 0 {
		return nil, ErrRubrosVacios
	}
	nuevos := slices.Clone(ids)
	slices.Sort(nuevos)
	nuevos = slices.Compact(nuevos)
	if _, err := s.ObtenerFiscal(ctx, cuit); err != nil {
		return nil, err
	}
	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin)
	if err != nil {
		return nil, err
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		for _, id := range nuevos {
			var n int
			if e := tx.QueryRowContext(ctx, `SELECT count(*) FROM rubro WHERE id = ? AND deleted_at IS NULL`, id).Scan(&n); e != nil {
				return e
			}
			if n == 0 {
				return errRubroInvalido
			}
		}
		antes, err := s.RubrosHabilitados(ctx, tx, cuit)
		if err != nil {
			return err
		}
		if slices.Equal(antes, nuevos) {
			return nil
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM cuit_rubro WHERE cuit = ?`, cuit); err != nil {
			return fmt.Errorf("fiscal: guardar rubros: %w", err)
		}
		f := db.Fecha(s.ahora())
		for _, id := range nuevos {
			if _, err := tx.ExecContext(ctx, `INSERT INTO cuit_rubro (cuit, rubro_id, created_at) VALUES (?, ?, ?)`, cuit, id, f); err != nil {
				return fmt.Errorf("fiscal: guardar rubros: %w", err)
			}
		}
		return s.auditar(ctx, tx, disp, operadorID, duenoID, map[string]any{"cuit": cuit, "accion": "rubros_cuit", "rubro_ids": nuevos})
	})
	if err != nil {
		return nil, err
	}
	return nuevos, nil
}
