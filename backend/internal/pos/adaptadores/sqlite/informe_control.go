package sqlite

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// EventosControl lee de LOG_AUDITORIA los cajones sin venta, devoluciones y
// descuentos de [desde, hasta), del más viejo al más nuevo (RF-76). Las aperturas
// de la prueba de hardware (origen consola) no cuentan: no son de la caja.
func (*Repositorio) EventosControl(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.FilaAuditoriaControl, error) {
	filas, err := q.QueryContext(ctx, `SELECT a.id, a.fecha_hora, a.accion, COALESCE(u.nombre, ''),
			COALESCE(z.nombre, ''), a.detalle_json, v.numero_ticket,
			CASE WHEN a.accion = ? THEN (SELECT COUNT(*) FROM item_venta i
				WHERE i.venta_id = v.id AND i.tipo <> 'AJUSTE' AND i.cantidad_milesimas > 0) ELSE 0 END,
			COALESCE(it.precio_unitario_centavos, 0), COALESCE(it.tipo = 'PESABLE', 0)
		FROM log_auditoria a
		LEFT JOIN usuario u ON u.id = a.usuario_id
		LEFT JOIN usuario z ON z.id = a.autorizado_por
		LEFT JOIN venta v ON v.id = json_extract(a.detalle_json, '$.venta_id')
		LEFT JOIN item_venta it ON a.accion = ? AND it.id = a.entidad_id
		WHERE (a.accion IN (?, ?, ?, ?, ?, ?) OR (a.accion = ? AND json_extract(a.detalle_json, '$.origen') = 'caja'))
		AND a.fecha_hora >= ? AND a.fecha_hora < ?
		ORDER BY a.fecha_hora, a.id`,
		dominio.AuditoriaTicketCancelado, dominio.AuditoriaItemBorrado,
		dominio.AuditoriaDevolucionRegistrada, dominio.AuditoriaDescuentoManual, dominio.AuditoriaTicketCancelado,
		dominio.AuditoriaItemBorrado, dominio.AuditoriaRetiroCaja, dominio.AuditoriaIngresoCaja,
		dominio.AuditoriaCajonAbierto, db.Fecha(desde), db.Fecha(hasta))
	if err != nil {
		return nil, fmt.Errorf("informe de control: %w", err)
	}
	defer filas.Close()
	var out []dominio.FilaAuditoriaControl
	for filas.Next() {
		var f dominio.FilaAuditoriaControl
		var fecha, detalle string
		if err := filas.Scan(&f.ID, &fecha, &f.Accion, &f.Usuario, &f.Autorizante, &detalle,
			&f.NumeroTicket, &f.Productos, &f.PrecioUnitario, &f.Pesable); err != nil {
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
			TotalFinal      int64  `json:"total_final_centavos"`
			Descripcion     string `json:"descripcion"`
			Concepto        string `json:"concepto"`
			Modo            string `json:"modo"`
			Valor           int64  `json:"valor"`
			Anterior        int64  `json:"cantidad_anterior_milesimas"`
			Nueva           int64  `json:"cantidad_nueva_milesimas"`
		}
		_ = json.Unmarshal([]byte(detalle), &d)
		f.VentaID, f.Motivo, f.Descripcion = d.VentaID, d.Motivo, d.Descripcion
		f.Modo, f.Valor = d.Modo, d.Valor
		f.CantidadQuitada = dinero.Milesimas(d.Anterior - d.Nueva)
		f.Monto = d.MontoCentavos
		switch f.Accion {
		case dominio.AuditoriaDescuentoManual:
			f.Monto = d.ImporteCentavos
		case dominio.AuditoriaTicketCancelado:
			f.Monto = d.TotalFinal
		case dominio.AuditoriaRetiroCaja, dominio.AuditoriaIngresoCaja:
			f.Descripcion = d.Concepto
		}
		out = append(out, f)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("informe de control: %w", err)
	}
	return out, nil
}
