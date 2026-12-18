package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
)

var _ servicio.RepositorioCartel = (*Repositorio)(nil)

// columnasCartel no trae la imagen (salvo en LeerCartel): una cola de 20 carteles pesa hasta 20 MiB.
const columnasCartel = `id, oferta_id, modelo_cartel_id, version, descripcion, copias, alto_px, huella, estado, intento_en, impresa_en, created_at, updated_at`

func leerCartel(f interface{ Scan(...any) error }, conImagen bool) (servicio.FilaCartel, error) {
	var (
		c                  servicio.FilaCartel
		oferta, modelo     sql.NullInt64
		intento, impresa   sql.NullString
		creado, modificado string
		imagen             []byte
	)
	dest := []any{&c.ID, &oferta, &modelo, &c.Version, &c.Descripcion, &c.Copias, &c.AltoPx, &c.Huella, &c.Estado, &intento, &impresa, &creado, &modificado}
	if conImagen {
		dest = append(dest, &imagen)
	}
	if err := f.Scan(dest...); err != nil {
		return c, err
	}
	if oferta.Valid {
		v := oferta.Int64
		c.OfertaID = &v
	}
	if modelo.Valid {
		v := modelo.Int64
		c.ModeloCartelID = &v
	}
	var err error
	if intento.Valid {
		t, err := db.LeerFecha(intento.String)
		if err != nil {
			return c, err
		}
		c.IntentoEn = &t
	}
	if impresa.Valid {
		t, err := db.LeerFecha(impresa.String)
		if err != nil {
			return c, err
		}
		c.ImpresaEn = &t
	}
	if c.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return c, err
	}
	if c.UpdatedAt, err = db.LeerFecha(modificado); err != nil {
		return c, err
	}
	c.Imagen = imagen
	return c, nil
}

// InsertarCartel agrega un cartel PENDIENTE con su imagen. El trigger de la base también rechaza el 21.º.
func (*Repositorio) InsertarCartel(ctx context.Context, q db.Ejecutor, f servicio.NuevaFilaCartel, ahora time.Time) (int64, error) {
	var oferta, modelo any
	if f.OfertaID != nil {
		oferta = *f.OfertaID
	}
	if f.ModeloCartelID != nil {
		modelo = *f.ModeloCartelID
	}
	t := db.Fecha(ahora)
	res, err := q.ExecContext(ctx, `INSERT INTO cola_cartel (oferta_id, modelo_cartel_id, version, descripcion, copias, alto_px, huella, imagen_png, estado, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'PENDIENTE', ?, ?)`, oferta, modelo, f.Version, f.Descripcion, f.Copias, f.AltoPx, f.Huella, f.Imagen, t, t)
	if err != nil {
		if strings.Contains(err.Error(), "hay 20 pendientes") {
			return 0, dominio.NuevoError(dominio.CodigoColaLlena, "Hay 20 carteles en la cola. Imprimí o descartá alguno.")
		}
		return 0, fmt.Errorf("insertar cartel: %w", err)
	}
	return res.LastInsertId()
}

// ContarPendientesCartel cuenta los PENDIENTE.
func (*Repositorio) ContarPendientesCartel(ctx context.Context, q db.Ejecutor) (int, error) {
	var n int
	if err := q.QueryRowContext(ctx, `SELECT count(*) FROM cola_cartel WHERE estado = 'PENDIENTE'`).Scan(&n); err != nil {
		return 0, fmt.Errorf("contar carteles: %w", err)
	}
	return n, nil
}

func (*Repositorio) uno(ctx context.Context, q db.Ejecutor, donde string, conImagen bool, args ...any) (servicio.FilaCartel, bool, error) {
	cols := columnasCartel
	if conImagen {
		cols += ", imagen_png"
	}
	f, err := leerCartel(q.QueryRowContext(ctx, "SELECT "+cols+" FROM cola_cartel WHERE "+donde, args...), conImagen)
	if errors.Is(err, sql.ErrNoRows) {
		return f, false, nil
	}
	if err != nil {
		return f, false, fmt.Errorf("leer cartel: %w", err)
	}
	return f, true, nil
}

// PendientePorHuella devuelve el PENDIENTE de esa imagen, si hay (índice único).
func (r *Repositorio) PendientePorHuella(ctx context.Context, q db.Ejecutor, huella string) (servicio.FilaCartel, bool, error) {
	return r.uno(ctx, q, `huella = ? AND estado = 'PENDIENTE'`, false, huella)
}

// ImpresaPorHuella devuelve la última IMPRESA de esa imagen.
func (r *Repositorio) ImpresaPorHuella(ctx context.Context, q db.Ejecutor, huella string) (servicio.FilaCartel, bool, error) {
	return r.uno(ctx, q, `huella = ? AND estado = 'IMPRESA' ORDER BY impresa_en DESC, id DESC LIMIT 1`, false, huella)
}

// LeerCartel devuelve una fila con su imagen (vacía si ya no está PENDIENTE).
func (r *Repositorio) LeerCartel(ctx context.Context, q db.Ejecutor, id int64) (servicio.FilaCartel, bool, error) {
	return r.uno(ctx, q, `id = ?`, true, id)
}

func uno(res sql.Result, err error, que string) error {
	if err != nil {
		return fmt.Errorf("%s: %w", que, err)
	}
	if n, e := res.RowsAffected(); e != nil || n != 1 {
		return dominio.NuevoError(dominio.CodigoCartelNoPendiente, "Ese cartel ya no está en la cola.")
	}
	return nil
}

// MarcarIntentoCartel anota que se va a mandar una copia (antes del Enviar).
func (*Repositorio) MarcarIntentoCartel(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error {
	t := db.Fecha(ahora)
	res, err := q.ExecContext(ctx, `UPDATE cola_cartel SET intento_en = ?, updated_at = ? WHERE id = ? AND estado = 'PENDIENTE'`, t, t, id)
	return uno(res, err, "marcar intento de cartel")
}

// MarcarImpresaCartel cierra el cartel como IMPRESA y vacía la imagen.
func (*Repositorio) MarcarImpresaCartel(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error {
	t := db.Fecha(ahora)
	res, err := q.ExecContext(ctx, `UPDATE cola_cartel SET estado = 'IMPRESA', impresa_en = ?, imagen_png = NULL, updated_at = ?
		WHERE id = ? AND estado = 'PENDIENTE'`, t, t, id)
	return uno(res, err, "marcar cartel impreso")
}

// DescartarCartel cierra el cartel como DESCARTADA y vacía la imagen.
func (*Repositorio) DescartarCartel(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error {
	res, err := q.ExecContext(ctx, `UPDATE cola_cartel SET estado = 'DESCARTADA', imagen_png = NULL, updated_at = ?
		WHERE id = ? AND estado = 'PENDIENTE'`, db.Fecha(ahora), id)
	return uno(res, err, "descartar cartel")
}

// ListarCartel devuelve los carteles del estado por orden de alta, sin imagen.
func (*Repositorio) ListarCartel(ctx context.Context, q db.Ejecutor, estado string) ([]servicio.FilaCartel, error) {
	rows, err := q.QueryContext(ctx, "SELECT "+columnasCartel+" FROM cola_cartel WHERE estado = ? ORDER BY created_at, id", estado)
	if err != nil {
		return nil, fmt.Errorf("listar carteles: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []servicio.FilaCartel
	for rows.Next() {
		f, err := leerCartel(rows, false)
		if err != nil {
			return nil, fmt.Errorf("leer cartel: %w", err)
		}
		out = append(out, f)
	}
	return out, rows.Err()
}
