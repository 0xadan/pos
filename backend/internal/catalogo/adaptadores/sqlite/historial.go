package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// InsertarHistorial agrega una fila a HISTORIAL_PRECIO (solo agregado).
func (*Repositorio) InsertarHistorial(ctx context.Context, q db.Ejecutor, h dominio.HistorialPrecio) (int64, error) {
	f := db.Fecha(h.FechaHora)
	r, err := q.ExecContext(ctx, `INSERT INTO historial_precio (producto_id, usuario_id, campo,
		valor_anterior_centavos, valor_nuevo_centavos, origen, fecha_hora, created_at, compra_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		h.ProductoID, h.UsuarioID, string(h.Campo), entero(h.ValorAnteriorCentavos),
		entero(h.ValorNuevoCentavos), string(h.Origen), f, f, entero(h.CompraID))
	if err != nil {
		return 0, fmt.Errorf("registrar historial de precio: %w", err)
	}
	return r.LastInsertId()
}

// ListarHistorial devuelve el historial de un producto en orden de id.
func (*Repositorio) ListarHistorial(ctx context.Context, q db.Ejecutor, productoID int64) ([]dominio.HistorialPrecio, error) {
	filas, err := q.QueryContext(ctx, `SELECT h.id, h.producto_id, h.usuario_id, h.campo, h.valor_anterior_centavos,
		h.valor_nuevo_centavos, h.origen, h.fecha_hora, h.compra_id, c.numero_comprobante, COALESCE(p.nombre, ''), COALESCE(u.nombre, '')
		FROM historial_precio h LEFT JOIN compra c ON c.id = h.compra_id LEFT JOIN proveedor p ON p.id = c.proveedor_id
		LEFT JOIN usuario u ON u.id = h.usuario_id WHERE h.producto_id = ? ORDER BY h.id`, productoID)
	if err != nil {
		return nil, fmt.Errorf("listar historial: %w", err)
	}
	defer filas.Close()
	hs := []dominio.HistorialPrecio{}
	for filas.Next() {
		var (
			h              dominio.HistorialPrecio
			campo, origen  string
			anterior, nuev sql.NullInt64
			fecha          string
			compra         sql.NullInt64
			numero         sql.NullString
		)
		if err := filas.Scan(&h.ID, &h.ProductoID, &h.UsuarioID, &campo, &anterior, &nuev, &origen, &fecha,
			&compra, &numero, &h.Proveedor, &h.Usuario); err != nil {
			return nil, fmt.Errorf("leer historial: %w", err)
		}
		h.Campo = dominio.CampoPrecio(campo)
		h.CompraID, h.CompraNumero = enteroNulo[int64](compra), textoNulo(numero)
		h.Origen = dominio.OrigenPrecio(origen)
		h.ValorAnteriorCentavos = enteroNulo[dinero.Centavos](anterior)
		h.ValorNuevoCentavos = enteroNulo[dinero.Centavos](nuev)
		if h.FechaHora, err = db.LeerFecha(fecha); err != nil {
			return nil, err
		}
		hs = append(hs, h)
	}
	return hs, filas.Err()
}
