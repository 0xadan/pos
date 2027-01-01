package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
)

// ProductoParaMerma lee el producto con su costo actual (RF-51).
func (*Repositorio) ProductoParaMerma(ctx context.Context, q db.Ejecutor, id int64) (dominio.ProductoMerma, error) {
	var (
		p     dominio.ProductoMerma
		activ int
		real  int
		marca int
	)
	err := q.QueryRowContext(ctx, `SELECT p.id, p.nombre, p.tipo, p.activo, p.costo_centavos, p.costo_real,
		p.controla_stock = 1 OR (c.controla_stock = 1 AND p.stock_excluido = 0), p.stock_milesimas
		FROM producto p JOIN categoria c ON c.id = p.categoria_id WHERE p.id = ?`, id).
		Scan(&p.ID, &p.Nombre, &p.Tipo, &activ, &p.Costo, &real, &marca, &p.Stock)
	if errors.Is(err, sql.ErrNoRows) {
		return p, dominio.ErrProductoNoExiste
	}
	p.Activo, p.CostoReal, p.ControlaStock = activ == 1, real == 1, marca == 1
	return p, err
}

// InsertarMerma agrega una baja con el costo del momento.
func (*Repositorio) InsertarMerma(ctx context.Context, q db.Ejecutor, m dominio.MermaConsumo, dispositivoID int64) (int64, error) {
	real := 0
	if m.CostoReal {
		real = 1
	}
	res, err := q.ExecContext(ctx, `INSERT INTO merma_consumo (producto_id, usuario_id, dispositivo_id, tipo,
		cantidad_milesimas, costo_unitario_centavos, costo_real, motivo, fecha_hora, clave_solicitud) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ProductoID, m.UsuarioID, dispositivoID, string(m.Tipo), int64(m.Cantidad), int64(m.CostoUnitario), real, m.Motivo, db.Fecha(m.FechaHora), m.ClaveSolicitud)
	if err != nil {
		return 0, fmt.Errorf("guardar la baja: %w", err)
	}
	return res.LastInsertId()
}

const selectMerma = `SELECT m.id, m.producto_id, p.nombre, m.usuario_id, u.nombre, m.tipo, m.cantidad_milesimas,
	m.costo_unitario_centavos, m.costo_real, m.motivo, m.fecha_hora, p.tipo = 'PESABLE'
	FROM merma_consumo m JOIN producto p ON p.id = m.producto_id JOIN usuario u ON u.id = m.usuario_id`

func leerMerma(sc interface{ Scan(...any) error }) (dominio.MermaConsumo, error) {
	var (
		m           dominio.MermaConsumo
		tipo, fecha string
		real        int
		pesable     bool
	)
	if err := sc.Scan(&m.ID, &m.ProductoID, &m.Producto, &m.UsuarioID, &m.Usuario, &tipo, &m.Cantidad,
		&m.CostoUnitario, &real, &m.Motivo, &fecha, &pesable); err != nil {
		return m, err
	}
	m.Pesable = pesable
	m.Tipo, m.CostoReal = dominio.TipoMerma(tipo), real == 1
	var err error
	if m.FechaHora, err = db.LeerFecha(fecha); err != nil {
		return m, fmt.Errorf("fecha de la baja %d: %w", m.ID, err)
	}
	return m, nil
}

// MermaPorClave lee la baja guardada con esa clave de envío; false si no hay.
func (*Repositorio) MermaPorClave(ctx context.Context, q db.Ejecutor, clave string) (dominio.MermaConsumo, bool, error) {
	m, err := leerMerma(q.QueryRowContext(ctx, selectMerma+` WHERE m.clave_solicitud = ?`, clave))
	if errors.Is(err, sql.ErrNoRows) {
		return m, false, nil
	}
	if err != nil {
		return m, false, fmt.Errorf("leer la baja por clave: %w", err)
	}
	return m, true, nil
}

// ObtenerMerma lee una baja por id.
func (*Repositorio) ObtenerMerma(ctx context.Context, q db.Ejecutor, id int64) (dominio.MermaConsumo, error) {
	m, err := leerMerma(q.QueryRowContext(ctx, selectMerma+` WHERE m.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return m, dominio.ErrMermaNoExiste
	}
	return m, err
}

// ListarMermas devuelve las bajas con fecha en [desde, hasta), la más nueva primero.
func (*Repositorio) ListarMermas(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.MermaConsumo, error) {
	filas, err := q.QueryContext(ctx, selectMerma+` WHERE m.fecha_hora >= ? AND m.fecha_hora < ? ORDER BY m.fecha_hora DESC, m.id DESC`,
		db.Fecha(desde), db.Fecha(hasta))
	if err != nil {
		return nil, fmt.Errorf("listar las bajas: %w", err)
	}
	defer filas.Close()
	out := []dominio.MermaConsumo{}
	for filas.Next() {
		m, err := leerMerma(filas)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, filas.Err()
}
