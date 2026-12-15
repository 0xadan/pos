package sqlite

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
)

// EventosControl lee de LOG_AUDITORIA los cajones sin venta, devoluciones y
// descuentos de [desde, hasta), del más viejo al más nuevo (RF-76). Las aperturas
// de la prueba de hardware (origen consola) no cuentan: no son de la caja.
func (*Repositorio) EventosControl(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.FilaAuditoriaControl, error) {
	filas, err := q.QueryContext(ctx, `SELECT a.id, a.fecha_hora, a.accion, COALESCE(u.nombre, ''),
			COALESCE(z.nombre, ''), a.detalle_json
		FROM log_auditoria a
		LEFT JOIN usuario u ON u.id = a.usuario_id
		LEFT JOIN usuario z ON z.id = a.autorizado_por
		WHERE (a.accion IN (?, ?) OR (a.accion = ? AND json_extract(a.detalle_json, '$.origen') = 'caja'))
		AND a.fecha_hora >= ? AND a.fecha_hora < ?
		ORDER BY a.fecha_hora, a.id`,
		dominio.AuditoriaDevolucionRegistrada, dominio.AuditoriaDescuentoManual, dominio.AuditoriaCajonAbierto,
		db.Fecha(desde), db.Fecha(hasta))
	if err != nil {
		return nil, fmt.Errorf("informe de control: %w", err)
	}
	defer filas.Close()
	var out []dominio.FilaAuditoriaControl
	for filas.Next() {
		var f dominio.FilaAuditoriaControl
		var fecha, detalle string
		if err := filas.Scan(&f.ID, &fecha, &f.Accion, &f.Usuario, &f.Autorizante, &detalle); err != nil {
			return nil, fmt.Errorf("informe de control: %w", err)
		}
		if f.FechaHora, err = db.LeerFecha(fecha); err != nil {
			return nil, fmt.Errorf("informe de control, fecha de la auditoría %d: %w", f.ID, err)
		}
		// Un detalle ilegible deja motivo y monto en cero: el evento igual se informa.
		var d struct {
			VentaID         *int64 `json:"venta_id"`
			Motivo          string `json:"motivo"`
			MontoCentavos   int64  `json:"monto_centavos"`
			ImporteCentavos int64  `json:"importe_centavos"`
			Descripcion     string `json:"descripcion"`
		}
		_ = json.Unmarshal([]byte(detalle), &d)
		f.VentaID, f.Motivo, f.Descripcion = d.VentaID, d.Motivo, d.Descripcion
		f.Monto = d.MontoCentavos
		if f.Accion == dominio.AuditoriaDescuentoManual {
			f.Monto = d.ImporteCentavos
		}
		out = append(out, f)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("informe de control: %w", err)
	}
	return out, nil
}
