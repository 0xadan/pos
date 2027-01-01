package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Apagado de ofertas bajo el costo (RN-25, 0147).

const columnasApagada = `a.motivo, COALESCE(a.producto_id, 0),
	a.costo_centavos, a.precio_centavos, a.apagada_en`

// leerApagada lee columnasApagada, precedidas y seguidas de las columnas propias de quien consulta.
func leerApagada(f escaneable, antes []any, despues ...any) (dominio.Apagada, error) {
	var a dominio.Apagada
	var costo, precio int64
	var desde string
	dest := append(append(antes, &a.Motivo, &a.ProductoID, &costo, &precio, &desde), despues...)
	if err := f.Scan(dest...); err != nil {
		return a, err
	}
	a.CostoCentavos, a.PrecioCentavos = dinero.Centavos(costo), dinero.Centavos(precio)
	var err error
	a.Desde, err = db.LeerFecha(desde)
	return a, err
}

// apagadaAbierta es el apagado sin resolver de la oferta (nil = no está apagada) y si ya se sacó su cartel.
func (r *Repositorio) apagadaAbierta(ctx context.Context, q db.Ejecutor, id int64) (*dominio.Apagada, bool, error) {
	var sacado bool
	a, err := leerApagada(q.QueryRowContext(ctx, `SELECT `+columnasApagada+`, a.sacado_en IS NOT NULL
		FROM oferta_apagada a WHERE a.oferta_id = ? AND a.resuelta_en IS NULL`, id), nil, &sacado)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("leer el apagado de la oferta %d: %w", id, err)
	}
	return &a, sacado, nil
}

type apagadaDeOferta struct {
	apagada *dominio.Apagada
	sacado  bool
}

// apagadasAbiertas lee de una vez los apagados sin resolver, por oferta: la caja lista las ofertas en cada escaneo.
func (*Repositorio) apagadasAbiertas(ctx context.Context, q db.Ejecutor) (map[int64]apagadaDeOferta, error) {
	filas, err := q.QueryContext(ctx, `SELECT a.oferta_id, `+columnasApagada+`, a.sacado_en IS NOT NULL
		FROM oferta_apagada a WHERE a.resuelta_en IS NULL`)
	if err != nil {
		return nil, fmt.Errorf("leer las ofertas apagadas: %w", err)
	}
	defer func() { _ = filas.Close() }()
	out := map[int64]apagadaDeOferta{}
	for filas.Next() {
		var id int64
		var sacado bool
		a, err := leerApagada(filas, []any{&id}, &sacado)
		if err != nil {
			return nil, fmt.Errorf("leer una oferta apagada: %w", err)
		}
		out[id] = apagadaDeOferta{&a, sacado}
	}
	return out, filas.Err()
}

// Apagar anota el apagado; si la oferta ya tiene uno abierto no hace nada.
func (*Repositorio) Apagar(ctx context.Context, q db.Ejecutor, ofertaID int64, a dominio.Apagada) error {
	if _, err := q.ExecContext(ctx, `INSERT INTO oferta_apagada (oferta_id, motivo, producto_id, costo_centavos, precio_centavos, apagada_en)
		SELECT ?, ?, ?, ?, ?, ? WHERE NOT EXISTS (SELECT 1 FROM oferta_apagada WHERE oferta_id = ? AND resuelta_en IS NULL)`,
		ofertaID, a.Motivo, nulo(a.ProductoID), int64(a.CostoCentavos), int64(a.PrecioCentavos), db.Fecha(a.Desde), ofertaID); err != nil {
		return fmt.Errorf("apagar la oferta %d: %w", ofertaID, err)
	}
	return nil
}

// ResolverApagado cierra el apagado abierto de la oferta, si hay uno.
func (*Repositorio) ResolverApagado(ctx context.Context, q db.Ejecutor, ofertaID int64, ahora time.Time) error {
	if _, err := q.ExecContext(ctx, `UPDATE oferta_apagada SET resuelta_en = ? WHERE oferta_id = ? AND resuelta_en IS NULL`,
		db.Fecha(ahora), ofertaID); err != nil {
		return fmt.Errorf("prender la oferta %d: %w", ofertaID, err)
	}
	return nil
}

// FijarBajoPiso guarda si la oferta se guardó con la autorización del Dueño.
func (*Repositorio) FijarBajoPiso(ctx context.Context, q db.Ejecutor, ofertaID int64, autorizada bool) error {
	if _, err := q.ExecContext(ctx, `UPDATE oferta SET bajo_piso_autorizada = ? WHERE id = ?`, autorizada, ofertaID); err != nil {
		return fmt.Errorf("guardar la autorización de la oferta %d: %w", ofertaID, err)
	}
	return nil
}

// ApagadasSinSacar son las ofertas con un apagado abierto sin «Ya lo saqué», tengan o no cartel impreso.
func (*Repositorio) ApagadasSinSacar(ctx context.Context, q db.Ejecutor) ([]dominio.CartelColgado, error) {
	filas, err := q.QueryContext(ctx, `SELECT o.id, o.titulo, o.estado, o.vigencia_hasta, o.updated_at, `+columnasApagada+`
		FROM oferta_apagada a JOIN oferta o ON o.id = a.oferta_id
		WHERE a.resuelta_en IS NULL AND a.sacado_en IS NULL AND o.deleted_at IS NULL ORDER BY o.id`)
	if err != nil {
		return nil, fmt.Errorf("leer las ofertas apagadas: %w", err)
	}
	defer func() { _ = filas.Close() }()
	var out []dominio.CartelColgado
	for filas.Next() {
		var c dominio.CartelColgado
		var hasta, actualizada string
		a, err := leerApagada(filas, []any{&c.OfertaID, &c.Titulo, &c.Estado, &hasta, &actualizada})
		if err != nil {
			return nil, fmt.Errorf("leer una oferta apagada: %w", err)
		}
		if c.VigenciaHasta, err = db.LeerFecha(hasta); err != nil {
			return nil, err
		}
		if c.ActualizadaEn, err = db.LeerFecha(actualizada); err != nil {
			return nil, err
		}
		c.Apagada = &a
		out = append(out, c)
	}
	return out, filas.Err()
}

// MarcarApagadaSacada anota quién y cuándo tocó «Ya lo saqué» en el apagado abierto. No pisa una marca anterior.
func (*Repositorio) MarcarApagadaSacada(ctx context.Context, q db.Ejecutor, ofertaID, usuarioID int64, ahora time.Time) error {
	if _, err := q.ExecContext(ctx, `UPDATE oferta_apagada SET sacado_en = ?, sacado_por = ?
		WHERE oferta_id = ? AND resuelta_en IS NULL AND sacado_en IS NULL`, db.Fecha(ahora), usuarioID, ofertaID); err != nil {
		return fmt.Errorf("marcar como sacado el cartel de la oferta apagada %d: %w", ofertaID, err)
	}
	return nil
}
