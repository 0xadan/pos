package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// deudaInicialVigente es la deuda inicial de c.id: el SALDO_INICIAL más sus correcciones (ADR 0120).
const deudaInicialVigente = `(COALESCE((SELECT SUM(si.monto_centavos) FROM movimiento_cc si WHERE si.cliente_id = c.id AND si.tipo = 'SALDO_INICIAL'), 0)
		+ COALESCE((SELECT SUM(k.nueva_centavos - k.anterior_centavos) FROM correccion_deuda_inicial k WHERE k.cliente_id = c.id), 0))`

// cambioDeudaInicial arma el cambio de un movimiento leído con LEFT JOIN; nil si no es una corrección.
func cambioDeudaInicial(anterior, nueva sql.NullInt64) *dominio.CambioDeudaInicial {
	if !anterior.Valid {
		return nil
	}
	return &dominio.CambioDeudaInicial{AnteriorCentavos: dinero.Centavos(anterior.Int64), NuevaCentavos: dinero.Centavos(nueva.Int64)}
}

// InsertarCorreccionDeuda agrega una corrección de la deuda inicial (solo agregado, 0113).
func (*Repositorio) InsertarCorreccionDeuda(ctx context.Context, tx db.Ejecutor, c dominio.CorreccionDeuda) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO correccion_deuda_inicial
		(movimiento_id, cliente_id, anterior_centavos, nueva_centavos, motivo, clave_solicitud, usuario_id, autorizado_por, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, c.MovimientoID, c.ClienteID, int64(c.AnteriorCentavos), int64(c.NuevaCentavos),
		c.Motivo, c.ClaveSolicitud, c.UsuarioID, c.AutorizadoPor, db.Fecha(c.CreatedAt)); err != nil {
		return fmt.Errorf("guardar la corrección de la deuda inicial: %w", err)
	}
	return nil
}

// CorreccionDeudaPorClave devuelve la corrección guardada con esa clave y el saldo del cliente antes de ella.
func (*Repositorio) CorreccionDeudaPorClave(ctx context.Context, q db.Ejecutor, clave string) (dominio.CorreccionDeuda, dinero.Centavos, bool, error) {
	c := dominio.CorreccionDeuda{ClaveSolicitud: clave}
	var anterior, nueva, saldo int64
	var creado string
	err := q.QueryRowContext(ctx, `SELECT k.movimiento_id, k.cliente_id, k.anterior_centavos, k.nueva_centavos, k.motivo, k.usuario_id,
			k.autorizado_por, k.created_at,
			COALESCE((SELECT SUM(m.monto_centavos) FROM movimiento_cc m WHERE m.cliente_id = k.cliente_id AND m.id < k.movimiento_id), 0)
		FROM correccion_deuda_inicial k WHERE k.clave_solicitud = ?`, clave).Scan(&c.MovimientoID, &c.ClienteID, &anterior, &nueva, &c.Motivo,
		&c.UsuarioID, &c.AutorizadoPor, &creado, &saldo)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.CorreccionDeuda{}, 0, false, nil
	}
	if err != nil {
		return dominio.CorreccionDeuda{}, 0, false, fmt.Errorf("leer la corrección por clave: %w", err)
	}
	c.AnteriorCentavos, c.NuevaCentavos = dinero.Centavos(anterior), dinero.Centavos(nueva)
	if c.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return dominio.CorreccionDeuda{}, 0, false, fmt.Errorf("corrección %d created_at: %w", c.MovimientoID, err)
	}
	return c, dinero.Centavos(saldo), true, nil
}
