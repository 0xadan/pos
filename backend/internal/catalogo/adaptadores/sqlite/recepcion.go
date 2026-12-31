package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
)

// Recepción por renglón (T-AND3-06, RF-98; migración 0145). Sus tablas son de solo agregado.

// sinCompraPosterior: ninguna compra vigente del pedido se cargó, ni se unió al pedido (T-NUE-138), después de la recepción re.
const sinCompraPosterior = `NOT EXISTS (SELECT 1 FROM compra_pedido_vigente v JOIN compra c ON c.id = v.compra_id
	WHERE v.pedido_id = re.pedido_id AND (c.created_at >= re.created_at
		OR EXISTS (SELECT 1 FROM compra_pedido_cambio u WHERE u.compra_id = c.id AND u.pedido_id = v.pedido_id AND u.created_at >= re.created_at))
	AND NOT EXISTS (SELECT 1 FROM compra_anulacion a WHERE a.compra_id = c.id))`

// recepcionSinCargar une a cada pedido pe su última recepción re, si todavía no se cargó la compra.
const recepcionSinCargar = `re.id = (SELECT max(x.id) FROM pedido_recepcion x WHERE x.pedido_id = pe.id) AND ` + sinCompraPosterior

// RecepcionDeClave busca una recepción por su clave.
func (*Repositorio) RecepcionDeClave(ctx context.Context, q db.Ejecutor, clave string) (huella string, hay bool, err error) {
	err = q.QueryRowContext(ctx, "SELECT huella_solicitud FROM pedido_recepcion WHERE clave_solicitud = ?", clave).Scan(&huella)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("buscar la clave de la recepción: %w", err)
	}
	return huella, true, nil
}

// InsertarRecepcion guarda la recepción con sus renglones.
func (*Repositorio) InsertarRecepcion(ctx context.Context, q db.Ejecutor, f servicio.FilaRecepcion) error {
	r, err := q.ExecContext(ctx, `INSERT INTO pedido_recepcion (pedido_id, usuario_id, dispositivo_id, clave_solicitud, huella_solicitud, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`, f.PedidoID, f.UsuarioID, f.DispositivoID, f.Clave, f.Huella, db.Fecha(f.CreatedAt))
	if err != nil {
		return fmt.Errorf("guardar la recepción: %w", err)
	}
	id, err := r.LastInsertId()
	if err != nil {
		return fmt.Errorf("guardar la recepción: %w", err)
	}
	for _, x := range f.Renglones {
		if _, err := q.ExecContext(ctx, "INSERT INTO pedido_recepcion_item (recepcion_id, item_id, esperada_milesimas, recibida_milesimas) VALUES (?, ?, ?, ?)",
			id, x.ItemID, int64(x.Esperada), int64(x.Recibida)); err != nil {
			return fmt.Errorf("guardar un renglón de la recepción: %w", err)
		}
	}
	return nil
}

// UltimaRecepcion trae la última del pedido con sus renglones, en el orden del pedido.
func (*Repositorio) UltimaRecepcion(ctx context.Context, q db.Ejecutor, pedidoID int64) (*dominio.Recepcion, bool, error) {
	var (
		r         dominio.Recepcion
		creada    string
		sinCargar bool
	)
	err := q.QueryRowContext(ctx, "SELECT re.id, re.created_at, "+sinCompraPosterior+` FROM pedido_recepcion re
		WHERE re.pedido_id = ? ORDER BY re.id DESC LIMIT 1`, pedidoID).Scan(&r.ID, &creada, &sinCargar)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("leer la recepción: %w", err)
	}
	if r.RecibidaEn, err = db.LeerFecha(creada); err != nil {
		return nil, false, err
	}
	filas, err := q.QueryContext(ctx, `SELECT x.item_id, i.producto_id, i.unidades_por_pack, x.esperada_milesimas, x.recibida_milesimas
		FROM pedido_recepcion_item x JOIN pedido_proveedor_item i ON i.id = x.item_id WHERE x.recepcion_id = ? ORDER BY x.item_id`, r.ID)
	if err != nil {
		return nil, false, fmt.Errorf("listar los renglones de la recepción: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var x dominio.RenglonRecepcion
		if err := filas.Scan(&x.ItemID, &x.ProductoID, &x.UnidadesPorPack, &x.Esperada, &x.Recibida); err != nil {
			return nil, false, fmt.Errorf("leer un renglón de la recepción: %w", err)
		}
		r.Renglones = append(r.Renglones, x)
	}
	return &r, sinCargar, filas.Err()
}

// FotosRemito lista las fotos del remito de un pedido.
func (*Repositorio) FotosRemito(ctx context.Context, q db.Ejecutor, pedidoID int64) ([]dominio.FotoEncargo, error) {
	return fotosDePedido(ctx, q, "pedido_recepcion_foto", pedidoID, 0)
}

// InsertarFotoRemito agrega una foto del remito.
func (*Repositorio) InsertarFotoRemito(ctx context.Context, q db.Ejecutor, f dominio.FotoEncargo, usuarioID int64) error {
	return insertarFotoPedido(ctx, q, "pedido_recepcion_foto", f, usuarioID)
}
