package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
)

// ResultadoEntorno es lo que VerificarEntornoARCA vio y decidió.
type ResultadoEntorno struct {
	Guardado   string // entorno leído antes ("" si no había)
	Registrado bool   // se escribió el entorno actual
	Virgen     bool   // sin comprobantes, eventos de facturación, cobros ni intentos pendientes
}

// VerificarEntornoARCA compara el modo actual de POS_ARCA con el guardado en
// la base y, si corresponde, lo registra (T-PC6-16, ADR 0066). Todo en una
// transacción: ante un error no escribe nada.
func VerificarEntornoARCA(ctx context.Context, b *db.Base, actual string, ahora time.Time) (ResultadoEntorno, error) {
	var r ResultadoEntorno
	err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		r = ResultadoEntorno{}
		err := tx.QueryRowContext(ctx, `SELECT entorno FROM entorno_arca WHERE id = 1`).Scan(&r.Guardado)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		// Nombres de los eventos de facturación (literales: importar pos/servicio crearía un ciclo).
		// Virgen = nada que pueda facturarse con el modo de prueba. EXISTS corta en la primera fila.
		// Cobro recibido sin venta: se factura a mano (RN-23, ADR 0047). Intento abierto: puede confirmar una venta facturable.
		var hay bool
		if err := tx.QueryRowContext(ctx, `SELECT
				EXISTS (SELECT 1 FROM comprobante_fiscal) OR
				EXISTS (SELECT 1 FROM outbox WHERE estado <> 'PROCESADO' AND evento IN
					('VentaConfirmada', 'VentaFacturacionPedida', 'CobroCCFacturacionPedida',
					 'CobroRecibidoFacturacionPedida', 'ComprobanteEmisionPedida')) OR
				EXISTS (SELECT 1 FROM cobro_recibido WHERE estado IN ('Recibido', 'ARevisar')) OR
				EXISTS (SELECT 1 FROM intento_cobro WHERE estado IN ('Creado', 'EsperandoPago', 'Timeout'))`).Scan(&hay); err != nil {
			return err
		}
		r.Virgen = !hay
		registrar, err := dominio.DecidirEntornoARCA(r.Guardado, r.Virgen, actual)
		if err != nil {
			return err
		}
		if !registrar {
			return nil
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO entorno_arca (id, entorno, actualizado_en) VALUES (1, ?, ?)`,
			actual, db.Fecha(ahora)); err != nil {
			return err
		}
		r.Registrado = true
		return nil
	})
	if err != nil {
		return ResultadoEntorno{}, err
	}
	return r, nil
}
