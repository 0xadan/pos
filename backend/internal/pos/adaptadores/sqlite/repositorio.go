// Package sqlite implementa pos/servicio.Repositorio sobre SQLite (0006_ventas.sql).
// Las consultas corren sobre el db.Ejecutor pasado por el servicio.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Repositorio es el adaptador SQLite del módulo pos.
type Repositorio struct{}

var _ servicio.Repositorio = (*Repositorio)(nil)

// NuevoRepositorio arma el repositorio de ventas.
func NuevoRepositorio(*db.Base) *Repositorio { return &Repositorio{} }

func bit(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func entero(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}

func texto(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func enteroNulo(n sql.NullInt64) *int64 {
	if !n.Valid {
		return nil
	}
	v := n.Int64
	return &v
}

func textoNulo(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	v := s.String
	return &v
}

// DuenoConPIN devuelve el Dueño activo, sin baja y con PIN.
func (*Repositorio) DuenoConPIN(ctx context.Context, q db.Ejecutor) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT id FROM usuario
		WHERE rol = 'DUENO' AND activo = 1 AND deleted_at IS NULL AND pin_hash IS NOT NULL
		ORDER BY id LIMIT 1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, dominio.ErrFaltaDueno
	}
	if err != nil {
		return 0, fmt.Errorf("buscar el Dueño: %w", err)
	}
	return id, nil
}

// LeerEnCurso devuelve el ticket EnCurso del dispositivo con sus ítems activos
// (cantidad_milesimas > 0) en orden de creación, o nil si no hay ninguno.
func (r *Repositorio) LeerEnCurso(ctx context.Context, q db.Ejecutor, dispositivoID int64) (*dominio.Venta, error) {
	var (
		v                     dominio.Venta
		cliente               sql.NullInt64
		fechaHora, creado     string
		bruto, ajustes, final int64
		estado                string
		facturarManual        int64
		motivo                sql.NullString
	)
	err := q.QueryRowContext(ctx, `SELECT id, numero_ticket, turno_id, usuario_id, dispositivo_id, cliente_id,
		fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos,
		estado, facturar_manual, motivo_cancelacion, created_at
		FROM venta
		WHERE dispositivo_id = ? AND estado = 'EnCurso'`, dispositivoID).
		Scan(&v.ID, &v.NumeroTicket, &v.TurnoID, &v.UsuarioID, &v.DispositivoID, &cliente,
			&fechaHora, &bruto, &ajustes, &final,
			&estado, &facturarManual, &motivo, &creado)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("leer ticket en curso: %w", err)
	}
	v.ClienteID = enteroNulo(cliente)
	if v.FechaHora, err = db.LeerFecha(fechaHora); err != nil {
		return nil, fmt.Errorf("venta %d fecha_hora: %w", v.ID, err)
	}
	if v.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return nil, fmt.Errorf("venta %d created_at: %w", v.ID, err)
	}
	v.TotalBrutoCentavos = dinero.Centavos(bruto)
	v.AjustesCentavos = dinero.Centavos(ajustes)
	v.TotalFinalCentavos = dinero.Centavos(final)
	v.Estado = dominio.EstadoVenta(estado)
	v.FacturarManual = facturarManual == 1
	v.MotivoCancelacion = textoNulo(motivo)

	items, err := r.leerItemsActivos(ctx, q, v.ID)
	if err != nil {
		return nil, err
	}
	v.Items = items
	if len(v.Items) > 0 {
		ult := v.Items[len(v.Items)-1].ID
		v.UltimoItemID = &ult
	}
	return &v, nil
}

func (*Repositorio) leerItemsActivos(ctx context.Context, q db.Ejecutor, ventaID int64) ([]dominio.ItemVenta, error) {
	filas, err := q.QueryContext(ctx, `SELECT iv.id, iv.venta_id, iv.producto_id, iv.rubro_id, iv.oferta_id, iv.item_ajustado_id,
		iv.tipo, iv.descripcion, iv.cantidad_milesimas, iv.unidades_por_pack,
		iv.precio_unitario_centavos, iv.importe_centavos, iv.costo_unitario_centavos,
		iv.costo_estimado, iv.devuelto_milesimas, iv.created_at,
		EXISTS (SELECT 1 FROM item_venta aj WHERE aj.item_ajustado_id = iv.id AND aj.cantidad_milesimas > 0)
		FROM item_venta iv
		WHERE iv.venta_id = ? AND iv.cantidad_milesimas > 0
		ORDER BY iv.id`, ventaID)
	if err != nil {
		return nil, fmt.Errorf("leer ítems de venta %d: %w", ventaID, err)
	}
	defer filas.Close()

	items := []dominio.ItemVenta{}
	for filas.Next() {
		var (
			it                        dominio.ItemVenta
			prod, rubro, oferta, ajID sql.NullInt64
			tipo                      string
			cant, precio, imp, costo  int64
			costoEst, devuelto        int64
			creado                    string
		)
		if err := filas.Scan(&it.ID, &it.VentaID, &prod, &rubro, &oferta, &ajID,
			&tipo, &it.Descripcion, &cant, &it.UnidadesPorPack,
			&precio, &imp, &costo, &costoEst, &devuelto, &creado, &it.TieneAjuste); err != nil {
			return nil, fmt.Errorf("leer ítem de venta %d: %w", ventaID, err)
		}
		it.ProductoID = enteroNulo(prod)
		it.RubroID = enteroNulo(rubro)
		it.OfertaID = enteroNulo(oferta)
		it.ItemAjustadoID = enteroNulo(ajID)
		it.Tipo = dominio.TipoItem(tipo)
		it.CantidadMilesimas = dinero.Milesimas(cant)
		it.PrecioUnitarioCentavos = dinero.Centavos(precio)
		it.ImporteCentavos = dinero.Centavos(imp)
		it.CostoUnitarioCentavos = dinero.Centavos(costo)
		it.CostoEstimado = costoEst == 1
		it.DevueltoMilesimas = dinero.Milesimas(devuelto)
		var err error
		if it.CreatedAt, err = db.LeerFecha(creado); err != nil {
			return nil, fmt.Errorf("ítem %d created_at: %w", it.ID, err)
		}
		items = append(items, it)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("leer ítems de venta %d: %w", ventaID, err)
	}
	return items, nil
}

// SiguienteNumeroTicket devuelve el próximo número de ticket correlativo.
func (*Repositorio) SiguienteNumeroTicket(ctx context.Context, q db.Ejecutor) (int64, error) {
	var siguiente int64
	if err := q.QueryRowContext(ctx, "SELECT COALESCE(MAX(numero_ticket), 0) + 1 FROM venta").Scan(&siguiente); err != nil {
		return 0, fmt.Errorf("calcular número de ticket: %w", err)
	}
	return siguiente, nil
}

// InsertarVenta guarda una venta nueva y devuelve su id.
func (*Repositorio) InsertarVenta(ctx context.Context, tx db.Ejecutor, v dominio.Venta) (int64, error) {
	res, err := tx.ExecContext(ctx, `INSERT INTO venta
		(numero_ticket, turno_id, usuario_id, dispositivo_id, cliente_id, fecha_hora,
		 total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, motivo_cancelacion, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		v.NumeroTicket, v.TurnoID, v.UsuarioID, v.DispositivoID, entero(v.ClienteID), db.Fecha(v.FechaHora),
		int64(v.TotalBrutoCentavos), int64(v.AjustesCentavos), int64(v.TotalFinalCentavos),
		string(v.Estado), bit(v.FacturarManual), texto(v.MotivoCancelacion), db.Fecha(v.CreatedAt))
	if err != nil {
		return 0, fmt.Errorf("guardar venta: %w", err)
	}
	return res.LastInsertId()
}

// ActualizarTotalesVenta actualiza los importes de una venta EnCurso.
func (*Repositorio) ActualizarTotalesVenta(ctx context.Context, tx db.Ejecutor, v dominio.Venta) error {
	res, err := tx.ExecContext(ctx, `UPDATE venta
		SET total_bruto_centavos = ?, ajustes_centavos = ?, total_final_centavos = ?
		WHERE id = ? AND estado = 'EnCurso'`,
		int64(v.TotalBrutoCentavos), int64(v.AjustesCentavos), int64(v.TotalFinalCentavos), v.ID)
	if err != nil {
		return fmt.Errorf("actualizar totales de venta %d: %w", v.ID, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("actualizar totales de venta %d: %w", v.ID, err)
	}
	if n != 1 {
		return dominio.ErrTransicionInvalida
	}
	return nil
}

// InsertarItem guarda una línea nueva de item_venta y devuelve su id.
func (*Repositorio) InsertarItem(ctx context.Context, tx db.Ejecutor, item dominio.ItemVenta) (int64, error) {
	res, err := tx.ExecContext(ctx, `INSERT INTO item_venta
		(venta_id, producto_id, rubro_id, oferta_id, item_ajustado_id, tipo, descripcion,
		 cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
		 costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.VentaID, entero(item.ProductoID), entero(item.RubroID), entero(item.OfertaID), entero(item.ItemAjustadoID),
		string(item.Tipo), item.Descripcion, int64(item.CantidadMilesimas), item.UnidadesPorPack,
		int64(item.PrecioUnitarioCentavos), int64(item.ImporteCentavos), int64(item.CostoUnitarioCentavos),
		bit(item.CostoEstimado), int64(item.DevueltoMilesimas), db.Fecha(item.CreatedAt))
	if err != nil {
		return 0, fmt.Errorf("guardar ítem de venta %d: %w", item.VentaID, err)
	}
	return res.LastInsertId()
}

// ActualizarCantidadItem actualiza cantidad e importe de una línea de venta EnCurso.
func (*Repositorio) ActualizarCantidadItem(ctx context.Context, tx db.Ejecutor, item dominio.ItemVenta) error {
	res, err := tx.ExecContext(ctx, `UPDATE item_venta
		SET cantidad_milesimas = ?, importe_centavos = ?
		WHERE id = ? AND venta_id = ?
		  AND EXISTS (SELECT 1 FROM venta v WHERE v.id = item_venta.venta_id AND v.estado = 'EnCurso')`,
		int64(item.CantidadMilesimas), int64(item.ImporteCentavos), item.ID, item.VentaID)
	if err != nil {
		return fmt.Errorf("actualizar ítem %d: %w", item.ID, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("actualizar ítem %d: %w", item.ID, err)
	}
	if n != 1 {
		return dominio.ErrNoExiste
	}
	return nil
}
