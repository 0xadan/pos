// Package sqlite implementa servicio.Repositorio de contabilidad sobre la base
// SQLite (0005_caja_turno.sql). Lee producto y codigo_barra solo para Más
// usados, sin depender del módulo catálogo (RNF-07). Las consultas corren
// sobre el db.Ejecutor que pasa el servicio.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Repositorio es el adaptador SQLite de contabilidad.
type Repositorio struct{}

// El adaptador cumple el puerto del servicio.
var _ servicio.Repositorio = (*Repositorio)(nil)

// NuevoRepositorio arma el repositorio. No guarda la base: cada método usa
// el ejecutor que le pasa el servicio.
func NuevoRepositorio(*db.Base) *Repositorio { return &Repositorio{} }

// DuenoConPIN devuelve el Dueño activo, sin baja y con PIN (decisión 10).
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

// TurnoAbierto devuelve el turno ABIERTO con usuario y dispositivo, o nil.
func (*Repositorio) TurnoAbierto(ctx context.Context, q db.Ejecutor) (*dominio.Turno, error) {
	var (
		t        dominio.Turno
		estado   string
		fondo    int64
		apertura string
	)
	err := q.QueryRowContext(ctx, `SELECT t.id, t.estado, t.fondo_fijo_centavos, t.apertura,
		u.id, u.nombre, d.id, d.nombre
		FROM caja_turno t
		JOIN usuario u ON u.id = t.usuario_id
		JOIN dispositivo d ON d.id = t.dispositivo_id
		WHERE t.estado = 'ABIERTO'`).
		Scan(&t.ID, &estado, &fondo, &apertura, &t.UsuarioID, &t.UsuarioNombre, &t.DispositivoID, &t.DispositivoNombre)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("leer el turno abierto: %w", err)
	}
	if t.Apertura, err = db.LeerFecha(apertura); err != nil {
		return nil, fmt.Errorf("turno %d: %w", t.ID, err)
	}
	t.Estado = dominio.EstadoTurno(estado)
	t.FondoFijoCentavos = dinero.Centavos(fondo)
	return &t, nil
}

// UltimoRegistro devuelve la fecha más nueva entre las ventas confirmadas, los turnos y la auditoría; cero = no hay nada.
func (*Repositorio) UltimoRegistro(ctx context.Context, q db.Ejecutor) (time.Time, error) {
	var f string
	err := q.QueryRowContext(ctx, `SELECT MAX(
		COALESCE((SELECT MAX(fecha_hora) FROM venta WHERE estado = 'Confirmada'), ''),
		COALESCE((SELECT MAX(MAX(apertura, COALESCE(cierre, ''))) FROM caja_turno), ''),
		COALESCE((SELECT MAX(fecha_hora) FROM log_auditoria), ''))`).Scan(&f)
	if err != nil {
		return time.Time{}, fmt.Errorf("leer lo último registrado: %w", err)
	}
	if f == "" {
		return time.Time{}, nil
	}
	return db.LeerFecha(f)
}

// BloqueosDePIN cuenta los bloqueos de PIN por intentos fallidos desde esa hora y dice de quiénes fueron, del más
// reciente al más viejo. Salen de la auditoría (USUARIO_BLOQUEADO, la escribe shared/usuarios), por el índice de fecha.
func (*Repositorio) BloqueosDePIN(ctx context.Context, q db.Ejecutor, desde time.Time) (int, []string, error) {
	filas, err := q.QueryContext(ctx, `SELECT u.nombre, count(*) FROM log_auditoria a JOIN usuario u ON u.id = a.entidad_id
		WHERE a.fecha_hora >= ? AND a.accion = 'USUARIO_BLOQUEADO' AND a.entidad = 'usuario'
		GROUP BY u.id ORDER BY max(a.id) DESC`, db.Fecha(desde))
	if err != nil {
		return 0, nil, fmt.Errorf("leer los bloqueos de PIN: %w", err)
	}
	defer filas.Close()
	total := 0
	var nombres []string
	for filas.Next() {
		var nombre string
		var n int
		if err := filas.Scan(&nombre, &n); err != nil {
			return 0, nil, fmt.Errorf("leer los bloqueos de PIN: %w", err)
		}
		total += n
		nombres = append(nombres, nombre)
	}
	return total, nombres, filas.Err()
}

// UltimoRegistroTurno devuelve la fecha más nueva entre los pagos, los movimientos de caja y las anulaciones de cobros
// de cuenta del turno; cero = no hay nada. Cada tabla tiene su índice por turno.
func (*Repositorio) UltimoRegistroTurno(ctx context.Context, q db.Ejecutor, turnoID int64) (time.Time, error) {
	var f string
	err := q.QueryRowContext(ctx, `SELECT MAX(
		COALESCE((SELECT MAX(created_at) FROM pago WHERE turno_id = ?1), ''),
		COALESCE((SELECT MAX(fecha_hora) FROM movimiento_caja WHERE turno_id = ?1), ''),
		COALESCE((SELECT MAX(created_at) FROM anulacion_cobro_cc WHERE turno_id = ?1), ''))`, turnoID).Scan(&f)
	if err != nil {
		return time.Time{}, fmt.Errorf("leer lo último registrado del turno %d: %w", turnoID, err)
	}
	if f == "" {
		return time.Time{}, nil
	}
	return db.LeerFecha(f)
}

// msgYaHayAbierto es el RAISE de caja_turno_sin_reemplazo (0005) cuando ya
// hay un turno ABIERTO. Salta antes que el índice caja_turno_un_abierto.
const msgYaHayAbierto = "caja_turno: ya hay un turno ABIERTO"

// InsertarTurno crea el turno ABIERTO; created_at es la apertura.
func (*Repositorio) InsertarTurno(ctx context.Context, q db.Ejecutor, usuarioID, dispositivoID int64, t dominio.Turno) (int64, error) {
	f := db.Fecha(t.Apertura)
	r, err := q.ExecContext(ctx, `INSERT INTO caja_turno
		(usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`, usuarioID, dispositivoID, string(dominio.EstadoAbierto), int64(t.FondoFijoCentavos), f, f)
	if err != nil {
		// Defensa: el servicio ya revisó en la misma transacción IMMEDIATE.
		if strings.Contains(err.Error(), msgYaHayAbierto) {
			return 0, dominio.ErrTurnoAbierto
		}
		return 0, fmt.Errorf("guardar el turno: %w", err)
	}
	return r.LastInsertId()
}

// Candidatos lee los productos activos que pueden entrar en Más usados
// (opción C: genéricos, pesables y NORMAL sin código de barras). El dominio
// vuelve a filtrar.
func (*Repositorio) Candidatos(ctx context.Context, q db.Ejecutor) ([]dominio.Candidato, error) {
	filas, err := q.QueryContext(ctx, `SELECT p.id, p.tipo, p.codigo_generico, p.plu,
		EXISTS (SELECT 1 FROM codigo_barra c WHERE c.producto_id = p.id)
		FROM producto p
		WHERE p.activo = 1 AND p.deleted_at IS NULL
		  AND (p.tipo IN ('PRECIO_LIBRE', 'PESABLE')
		       OR (p.tipo = 'NORMAL' AND NOT EXISTS (SELECT 1 FROM codigo_barra c WHERE c.producto_id = p.id)))
		ORDER BY p.id`)
	if err != nil {
		return nil, fmt.Errorf("leer candidatos de Más usados: %w", err)
	}
	defer filas.Close()
	var out []dominio.Candidato
	for filas.Next() {
		var (
			c    dominio.Candidato
			tipo string
			gen  sql.NullString
			plu  sql.NullInt64
		)
		if err := filas.Scan(&c.ProductoID, &tipo, &gen, &plu, &c.ConCodigoBarra); err != nil {
			return nil, fmt.Errorf("leer candidato de Más usados: %w", err)
		}
		c.Tipo = dominio.TipoProducto(tipo)
		c.Activo = true
		if gen.Valid {
			c.CodigoGenerico = &gen.String
		}
		if plu.Valid {
			c.PLU = &plu.Int64
		}
		out = append(out, c)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("leer candidatos de Más usados: %w", err)
	}
	return out, nil
}

// InsertarMasUsados guarda la lista del turno con created_at = apertura.
func (*Repositorio) InsertarMasUsados(ctx context.Context, q db.Ejecutor, turnoID int64, l []dominio.MasUsado, ahora time.Time) error {
	f := db.Fecha(ahora)
	for _, m := range l {
		if _, err := q.ExecContext(ctx, `INSERT INTO caja_turno_mas_usado
			(turno_id, posicion, producto_id, created_at) VALUES (?, ?, ?, ?)`,
			turnoID, m.Posicion, m.ProductoID, f); err != nil {
			return fmt.Errorf("guardar Más usados del turno %d: %w", turnoID, err)
		}
	}
	return nil
}

// MasUsados lee la lista del turno en orden, con nombre, tipo y estado de hoy.
func (*Repositorio) MasUsados(ctx context.Context, q db.Ejecutor, turnoID int64) ([]dominio.ProductoMasUsado, error) {
	filas, err := q.QueryContext(ctx, `SELECT m.posicion, p.id, p.nombre, p.tipo, p.codigo_generico, p.plu,
		p.activo = 1 AND p.deleted_at IS NULL
		FROM caja_turno_mas_usado m
		JOIN producto p ON p.id = m.producto_id
		WHERE m.turno_id = ?
		ORDER BY m.posicion`, turnoID)
	if err != nil {
		return nil, fmt.Errorf("leer Más usados del turno %d: %w", turnoID, err)
	}
	defer filas.Close()
	out := []dominio.ProductoMasUsado{}
	for filas.Next() {
		var (
			p    dominio.ProductoMasUsado
			tipo string
			gen  sql.NullString
			plu  sql.NullInt64
		)
		if err := filas.Scan(&p.Posicion, &p.ProductoID, &p.Nombre, &tipo, &gen, &plu, &p.Activo); err != nil {
			return nil, fmt.Errorf("leer Más usados del turno %d: %w", turnoID, err)
		}
		p.Tipo = dominio.TipoProducto(tipo)
		if gen.Valid {
			p.CodigoGenerico = &gen.String
		}
		if plu.Valid {
			p.PLU = &plu.Int64
		}
		out = append(out, p)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("leer Más usados del turno %d: %w", turnoID, err)
	}
	return out, nil
}
