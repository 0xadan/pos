package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
)

// IntentoDeOrden busca la orden de la caja de un pago por external_reference o mp_order_id; id 0 = no es de ninguna venta.
// Si es la de un cobro de cuenta (ADR 0128) devuelve solo el medio: intento_cobro_id es de ventas.
func (*Repositorio) IntentoDeOrden(ctx context.Context, q db.Ejecutor, externalRef, orderID string) (int64, string, error) {
	var (
		id    int64
		medio string
	)
	if externalRef == "" && orderID == "" {
		return 0, "", nil
	}
	err := q.QueryRowContext(ctx, `SELECT id, medio FROM intento_cobro
		WHERE external_reference = NULLIF(?, '') OR mp_order_id = NULLIF(?, '') ORDER BY id DESC LIMIT 1`, externalRef, orderID).Scan(&id, &medio)
	if errors.Is(err, sql.ErrNoRows) {
		err = q.QueryRowContext(ctx, `SELECT 0, medio FROM intento_cobro_cc
			WHERE external_reference = NULLIF(?, '') OR mp_order_id = NULLIF(?, '') ORDER BY id DESC LIMIT 1`, externalRef, orderID).Scan(&id, &medio)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", nil
	}
	if err != nil {
		return 0, "", fmt.Errorf("buscar la orden de un pago: %w", err)
	}
	return id, medio, nil
}

// ComisionInformadaExiste dice si la comisión de ese pago ya se anotó.
func (*Repositorio) ComisionInformadaExiste(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error) {
	return existe(ctx, q, "SELECT 1 FROM comision_informada WHERE id_externo = ?", idExterno)
}

// InsertarComisionInformada anota la comisión de un pago. La tabla es de solo agregado.
func (*Repositorio) InsertarComisionInformada(ctx context.Context, tx db.Ejecutor, c dominio.ComisionInformada, ahora time.Time) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO comision_informada
		(cuenta_cobro_id, id_externo, intento_cobro_id, medio, cuotas, monto_centavos, comision_centavos, fecha_pago, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.CuentaCobroID, c.IDExterno, c.IntentoCobroID, c.Medio, c.Cuotas, int64(c.Monto), int64(c.Comision),
		db.Fecha(c.FechaPago), db.Fecha(ahora)); err != nil {
		return fmt.Errorf("anotar la comisión de un pago: %w", err)
	}
	return nil
}

// ListarComisionesInformadas devuelve las de los pagos hechos desde una fecha, de una cuenta o de todas (cuentaID = 0), sin
// los que después tuvieron plata devuelta: el cobro sin venta, la parte de un cobro mixto o la venta, por ese mismo medio.
// Una transferencia de la caja no tiene orden: su parte se junta por el id del pago guardado en el intento.
func (*Repositorio) ListarComisionesInformadas(ctx context.Context, q db.Ejecutor, cuentaID int64, desde time.Time) ([]dominio.ComisionInformada, error) {
	filas, err := q.QueryContext(ctx, `SELECT ci.cuenta_cobro_id, ci.medio, ci.cuotas, ci.monto_centavos, ci.comision_centavos, ci.fecha_pago
		FROM comision_informada ci
		WHERE ci.fecha_pago >= ?1 AND (?2 = 0 OR ci.cuenta_cobro_id = ?2)
			AND NOT EXISTS (SELECT 1 FROM cobro_recibido cr WHERE cr.id_externo = ci.id_externo AND cr.monto_devuelto_centavos > 0)
			AND NOT EXISTS (SELECT 1 FROM devolucion_tramo dt JOIN intento_cobro i ON i.id = dt.intento_id
				WHERE i.id = ci.intento_cobro_id
					OR CAST(json_extract(i.respuesta_json, '$.`+dominio.ClaveRespuestaIDExterno+`') AS TEXT) = ci.id_externo)
			AND NOT EXISTS (SELECT 1 FROM devolucion d JOIN pago n ON n.devolucion_id = d.id
				WHERE n.medio = ci.medio AND (n.cuenta_cobro_id IS NULL OR n.cuenta_cobro_id = ci.cuenta_cobro_id)
					AND d.venta_id = COALESCE((SELECT i.venta_id FROM intento_cobro i WHERE i.id = ci.intento_cobro_id),
						(SELECT p.venta_id FROM pago p WHERE p.id_externo = ci.id_externo)))
		ORDER BY ci.id`, db.Fecha(desde), cuentaID)
	if err != nil {
		return nil, fmt.Errorf("listar comisiones informadas: %w", err)
	}
	defer filas.Close()
	var out []dominio.ComisionInformada
	for filas.Next() {
		var (
			c      dominio.ComisionInformada
			cuotas sql.NullInt64
			fecha  string
		)
		if err := filas.Scan(&c.CuentaCobroID, &c.Medio, &cuotas, &c.Monto, &c.Comision, &fecha); err != nil {
			return nil, fmt.Errorf("leer comisión informada: %w", err)
		}
		if cuotas.Valid {
			n := int(cuotas.Int64)
			c.Cuotas = &n
		}
		if c.FechaPago, err = db.LeerFecha(fecha); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, filas.Err()
}
