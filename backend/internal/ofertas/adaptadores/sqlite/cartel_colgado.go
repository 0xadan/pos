package sqlite

import (
	"context"
	"fmt"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
)

// AnotarCartelImpreso anota la última impresión de un cartel de la oferta y borra la marca de sacado.
func (*Repositorio) AnotarCartelImpreso(ctx context.Context, q db.Ejecutor, ofertaID int64, ahora time.Time) error {
	if _, err := q.ExecContext(ctx, `INSERT INTO oferta_cartel (oferta_id, impreso_en) VALUES (?, ?)
		ON CONFLICT (oferta_id) DO UPDATE SET impreso_en = excluded.impreso_en, sacado_en = NULL, sacado_por = NULL`,
		ofertaID, db.Fecha(ahora)); err != nil {
		return fmt.Errorf("anotar el cartel impreso de la oferta %d: %w", ofertaID, err)
	}
	return nil
}

// CartelesSinSacar devuelve las ofertas con cartel impreso y sin marcar.
func (*Repositorio) CartelesSinSacar(ctx context.Context, q db.Ejecutor) ([]dominio.CartelColgado, error) {
	filas, err := q.QueryContext(ctx, `SELECT o.id, o.titulo, o.estado, o.vigencia_hasta, o.updated_at, c.impreso_en
		FROM oferta_cartel c JOIN oferta o ON o.id = c.oferta_id WHERE c.sacado_en IS NULL AND o.deleted_at IS NULL ORDER BY o.id`)
	if err != nil {
		return nil, fmt.Errorf("leer los carteles sin sacar: %w", err)
	}
	defer func() { _ = filas.Close() }()
	var out []dominio.CartelColgado
	for filas.Next() {
		var c dominio.CartelColgado
		var hasta, actualizada, impreso string
		if err := filas.Scan(&c.OfertaID, &c.Titulo, &c.Estado, &hasta, &actualizada, &impreso); err != nil {
			return nil, fmt.Errorf("leer un cartel sin sacar: %w", err)
		}
		if c.VigenciaHasta, err = db.LeerFecha(hasta); err != nil {
			return nil, err
		}
		if c.ActualizadaEn, err = db.LeerFecha(actualizada); err != nil {
			return nil, err
		}
		if c.ImpresoEn, err = db.LeerFecha(impreso); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, filas.Err()
}

// TieneCartelSinSacar dice si la oferta tiene un cartel impreso sin marcar.
func (*Repositorio) TieneCartelSinSacar(ctx context.Context, q db.Ejecutor, ofertaID int64) (bool, error) {
	var hay bool
	if err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM oferta_cartel WHERE oferta_id = ? AND sacado_en IS NULL)`, ofertaID).Scan(&hay); err != nil {
		return false, fmt.Errorf("leer el cartel de la oferta %d: %w", ofertaID, err)
	}
	return hay, nil
}

// MarcarCartelSacado anota quién y cuándo tocó «Ya lo saqué». No pisa una marca anterior.
func (*Repositorio) MarcarCartelSacado(ctx context.Context, q db.Ejecutor, ofertaID, usuarioID int64, ahora time.Time) error {
	if _, err := q.ExecContext(ctx, `UPDATE oferta_cartel SET sacado_en = ?, sacado_por = ? WHERE oferta_id = ? AND sacado_en IS NULL`,
		db.Fecha(ahora), usuarioID, ofertaID); err != nil {
		return fmt.Errorf("marcar como sacado el cartel de la oferta %d: %w", ofertaID, err)
	}
	return nil
}
