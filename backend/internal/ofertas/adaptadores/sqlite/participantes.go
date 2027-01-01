package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
)

// Participantes devuelve las filas vigentes de la oferta, por producto (0149_oferta_categoria.sql).
func (r *Repositorio) Participantes(ctx context.Context, q db.Ejecutor, ofertaID int64) (map[int64]dominio.FilaParticipante, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, producto_id, participa, participo, subio_costo, motivo, creado_en
		FROM oferta_participante_vigente WHERE oferta_id = ?`, ofertaID)
	if err != nil {
		return nil, fmt.Errorf("leer participantes de la oferta: %w", err)
	}
	defer rows.Close()
	out := map[int64]dominio.FilaParticipante{}
	for rows.Next() {
		var f dominio.FilaParticipante
		var motivo sql.NullString
		var creado string
		if err := rows.Scan(&f.ID, &f.ProductoID, &f.Participa, &f.Participo, &f.SubioCosto, &motivo, &creado); err != nil {
			return nil, fmt.Errorf("leer participantes de la oferta: %w", err)
		}
		f.Motivo = dominio.Motivo(motivo.String)
		if f.CreadoEn, err = db.LeerFecha(creado); err != nil {
			return nil, err
		}
		out[f.ProductoID] = f
	}
	return out, rows.Err()
}

// ParticipaSegunLoGuardado mira una sola fila: la última del producto en la oferta.
func (r *Repositorio) ParticipaSegunLoGuardado(ctx context.Context, q db.Ejecutor, ofertaID, productoID int64) (bool, error) {
	var participa bool
	err := q.QueryRowContext(ctx, `SELECT COALESCE((SELECT participa FROM oferta_participante
		WHERE oferta_id = ? AND producto_id = ? ORDER BY id DESC LIMIT 1), 0)`, ofertaID, productoID).Scan(&participa)
	if err != nil {
		return false, fmt.Errorf("leer si el producto participa en la oferta %d: %w", ofertaID, err)
	}
	return participa, nil
}

// AgregarParticipante anota una fila (solo agregado).
func (r *Repositorio) AgregarParticipante(ctx context.Context, q db.Ejecutor, p servicio.Participacion) error {
	var motivo any
	if p.Motivo != "" {
		motivo = string(p.Motivo)
	}
	_, err := q.ExecContext(ctx, `INSERT INTO oferta_participante (oferta_id, producto_id, participa, motivo, subio_costo,
		precio_centavos, costo_centavos, comision_pb, usuario_id, creado_en) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.OfertaID, p.ProductoID, p.Participa, motivo, p.SubioCosto, int64(p.PrecioCentavos), int64(p.CostoCentavos),
		int64(p.ComisionPB), nulo(p.UsuarioID), db.Fecha(p.CreadoEn))
	if err != nil {
		return fmt.Errorf("anotar participante de la oferta %d: %w", p.OfertaID, err)
	}
	return nil
}

// FijarSalidasVistas guarda la última salida que el Dueño vio; no cambia updated_at.
func (r *Repositorio) FijarSalidasVistas(ctx context.Context, q db.Ejecutor, ofertaID, hasta int64) error {
	if _, err := q.ExecContext(ctx, `UPDATE oferta SET salidas_vistas_id = ? WHERE id = ?`, hasta, ofertaID); err != nil {
		return fmt.Errorf("guardar las salidas vistas de la oferta %d: %w", ofertaID, err)
	}
	return nil
}
