package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// InsertarComision agrega una fila de comisión (RN-26). La tabla es de solo
// agregado: no hay UPDATE ni DELETE.
func (*Repositorio) InsertarComision(ctx context.Context, tx db.Ejecutor, cuentaID int64, d dominio.DatosComision, vigenteDesde time.Time, usuarioID int64, ahora time.Time) (dominio.ComisionCobro, error) {
	var cuotas sql.NullInt64
	if d.Cuotas != nil {
		cuotas = sql.NullInt64{Int64: int64(*d.Cuotas), Valid: true}
	}
	creado := ahora.UTC().Truncate(time.Millisecond)
	res, err := tx.ExecContext(ctx, `INSERT INTO comision_cobro
		(cuenta_cobro_id, medio, cuotas, comision_pb, vigente_desde, usuario_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		cuentaID, d.Medio, cuotas, d.ComisionPB, db.Fecha(vigenteDesde.UTC().Truncate(time.Millisecond)), usuarioID, db.Fecha(creado))
	if err != nil {
		return dominio.ComisionCobro{}, fmt.Errorf("insertar comisión: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return dominio.ComisionCobro{}, err
	}
	return dominio.ComisionCobro{
		ID: id, CuentaCobroID: cuentaID, Medio: d.Medio, Cuotas: d.Cuotas,
		ComisionPB: dinero.PuntosBasicos(d.ComisionPB), VigenteDesde: vigenteDesde.UTC().Truncate(time.Millisecond),
		UsuarioID: usuarioID, CreatedAt: creado,
	}, nil
}

// ListarComisiones devuelve las filas de una cuenta (cuentaID > 0) o de todas
// (cuentaID = 0), por id ascendente.
func (*Repositorio) ListarComisiones(ctx context.Context, q db.Ejecutor, cuentaID int64) ([]dominio.ComisionCobro, error) {
	filas, err := q.QueryContext(ctx, `SELECT id, cuenta_cobro_id, medio, cuotas, comision_pb, vigente_desde, usuario_id, created_at
		FROM comision_cobro WHERE ? = 0 OR cuenta_cobro_id = ? ORDER BY id`, cuentaID, cuentaID)
	if err != nil {
		return nil, fmt.Errorf("listar comisiones: %w", err)
	}
	defer filas.Close()
	var out []dominio.ComisionCobro
	for filas.Next() {
		var (
			c          dominio.ComisionCobro
			cuotas     sql.NullInt64
			pb         int64
			desde, cre string
		)
		if err := filas.Scan(&c.ID, &c.CuentaCobroID, &c.Medio, &cuotas, &pb, &desde, &c.UsuarioID, &cre); err != nil {
			return nil, fmt.Errorf("leer comisión: %w", err)
		}
		if cuotas.Valid {
			n := int(cuotas.Int64)
			c.Cuotas = &n
		}
		c.ComisionPB = dinero.PuntosBasicos(pb)
		if c.VigenteDesde, err = db.LeerFecha(desde); err != nil {
			return nil, err
		}
		if c.CreatedAt, err = db.LeerFecha(cre); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, filas.Err()
}
