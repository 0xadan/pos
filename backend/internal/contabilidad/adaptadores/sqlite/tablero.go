package sqlite

import (
	"context"
	"fmt"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Los pagos de venta de [desde, hasta), con la regla del Cierre X. El turno va por el índice pago_turno_medio: los que
// cerraron antes de «desde» no pueden tener nada de ese rato.
const pagosEntre = ` FROM pago WHERE venta_id IS NOT NULL AND estado = 'APROBADO' AND created_at >= ?1 AND created_at < ?2
	AND turno_id IN (SELECT id FROM caja_turno WHERE cierre IS NULL OR cierre >= ?1)`

// VentasEntre suma lo vendido en [desde, hasta) por medio y cuenta las ventas, sin mirar de qué turno son (RF-79).
func (*Repositorio) VentasEntre(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.VentasMedio, int, error) {
	ini, fin := db.Fecha(desde), db.Fecha(hasta)
	var ventas int
	if err := q.QueryRowContext(ctx, `SELECT count(DISTINCT venta_id)`+pagosEntre, ini, fin).Scan(&ventas); err != nil {
		return nil, 0, fmt.Errorf("contar las ventas del día: %w", err)
	}
	filas, err := q.QueryContext(ctx, `SELECT medio, SUM(monto_centavos)`+pagosEntre+` GROUP BY medio`, ini, fin)
	if err != nil {
		return nil, 0, fmt.Errorf("sumar las ventas del día: %w", err)
	}
	defer filas.Close()
	out := []dominio.VentasMedio{}
	for filas.Next() {
		var (
			medio string
			monto int64
		)
		if err := filas.Scan(&medio, &monto); err != nil {
			return nil, 0, fmt.Errorf("leer las ventas del día: %w", err)
		}
		out = append(out, dominio.VentasMedio{Medio: medio, MontoCentavos: dinero.Centavos(monto)})
	}
	return out, ventas, filas.Err()
}
