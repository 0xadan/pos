package sqlite

// Sorteo con cupones (0151_sorteo.sql). Solo tablas sorteo* y usuario (nombre de quien eligió o entregó).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// RepositorioSorteos implementa servicio.RepositorioSorteos.
type RepositorioSorteos struct{}

var _ servicio.RepositorioSorteos = RepositorioSorteos{}

const columnasSorteo = `id, nombre, estado, compras_desde, compras_hasta, fecha_sorteo, monto_por_numero_centavos,
	tope_numeros_por_compra, plazo_retiro_dias, enlace_grupo, motivo_suspension, suspendido_en`

type fila interface{ Scan(...any) error }

// diaDe pasa una fecha guardada a su día de Buenos Aires ("" si es NULL).
func diaDe(s sql.NullString) (string, error) {
	if !s.Valid {
		return "", nil
	}
	t, err := db.LeerFecha(s.String)
	if err != nil {
		return "", err
	}
	return dominio.DiaAR(t), nil
}

// fechaDe pasa un día a la fecha que se guarda; «fin» es el último instante del día.
func fechaDe(dia string, fin bool) any {
	t, ok := dominio.LeerDia(dia)
	if !ok {
		return nil
	}
	if fin {
		t = t.AddDate(0, 0, 1).Add(-time.Millisecond)
	}
	return db.Fecha(t)
}

func momento(s sql.NullString) (time.Time, error) {
	if !s.Valid {
		return time.Time{}, nil
	}
	return db.LeerFecha(s.String)
}

func fechaONulo(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return db.Fecha(t)
}

func textoONulo(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func leerSorteo(f fila) (servicio.Sorteo, error) {
	var s servicio.Sorteo
	var estado string
	var desde, hasta, dia, enlace, motivo, suspendido sql.NullString
	var monto, tope, plazo sql.NullInt64
	if err := f.Scan(&s.ID, &s.Datos.Nombre, &estado, &desde, &hasta, &dia, &monto, &tope, &plazo, &enlace, &motivo, &suspendido); err != nil {
		return s, err
	}
	s.Estado = dominio.EstadoSorteo(estado)
	s.Datos.MontoPorNumero, s.Datos.Tope, s.Datos.PlazoDias = dinero.Centavos(monto.Int64), int(tope.Int64), int(plazo.Int64)
	s.Datos.Enlace, s.MotivoSuspension = enlace.String, motivo.String
	var err error
	if s.Datos.Desde, err = diaDe(desde); err != nil {
		return s, err
	}
	if s.Datos.Hasta, err = diaDe(hasta); err != nil {
		return s, err
	}
	if s.Datos.FechaSorteo, err = diaDe(dia); err != nil {
		return s, err
	}
	s.SuspendidoEn, err = momento(suspendido)
	return s, err
}

func unSorteo(f fila) (servicio.Sorteo, bool, error) {
	s, err := leerSorteo(f)
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.Sorteo{}, false, nil
	}
	return s, err == nil, err
}

// valores son las columnas de la condición, en el orden de INSERT y UPDATE.
func valores(s servicio.Sorteo) []any {
	d := s.Datos
	return []any{d.Nombre, string(s.Estado), fechaDe(d.Desde, false), fechaDe(d.Hasta, true), fechaDe(d.FechaSorteo, false),
		nulo(int64(d.MontoPorNumero)), nulo(int64(d.Tope)), nulo(int64(d.PlazoDias)), textoONulo(d.Enlace),
		textoONulo(s.MotivoSuspension), fechaONulo(s.SuspendidoEn)}
}

func insertar(ctx context.Context, q db.Ejecutor, consulta string, args ...any) (int64, error) {
	res, err := q.ExecContext(ctx, consulta, args...)
	if err != nil {
		return 0, fmt.Errorf("guardar en el sorteo: %w", err)
	}
	return res.LastInsertId()
}

// Insertar guarda un sorteo nuevo.
func (RepositorioSorteos) Insertar(ctx context.Context, q db.Ejecutor, s servicio.Sorteo, clave string, ahora time.Time) (int64, error) {
	return insertar(ctx, q, `INSERT INTO sorteo (nombre, estado, compras_desde, compras_hasta, fecha_sorteo,
		monto_por_numero_centavos, tope_numeros_por_compra, plazo_retiro_dias, enlace_grupo, motivo_suspension, suspendido_en,
		creado_en, clave_solicitud) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, append(valores(s), db.Fecha(ahora), clave)...)
}

// Actualizar reescribe el sorteo (no el premio).
func (RepositorioSorteos) Actualizar(ctx context.Context, q db.Ejecutor, s servicio.Sorteo) error {
	_, err := q.ExecContext(ctx, `UPDATE sorteo SET nombre = ?, estado = ?, compras_desde = ?, compras_hasta = ?,
		fecha_sorteo = ?, monto_por_numero_centavos = ?, tope_numeros_por_compra = ?, plazo_retiro_dias = ?, enlace_grupo = ?,
		motivo_suspension = ?, suspendido_en = ? WHERE id = ?`, append(valores(s), s.ID)...)
	return err
}

// ReemplazarPremio cambia los productos; la base lo rechaza con números entregados.
func (RepositorioSorteos) ReemplazarPremio(ctx context.Context, q db.Ejecutor, id int64, premio []dominio.PremioSorteo) error {
	if _, err := q.ExecContext(ctx, "DELETE FROM sorteo_premio WHERE sorteo_id = ?", id); err != nil {
		return err
	}
	for _, p := range premio {
		if _, err := q.ExecContext(ctx, `INSERT INTO sorteo_premio (sorteo_id, producto_id, cantidad_milesimas, costo_centavos)
			VALUES (?, ?, ?, ?)`, id, p.ProductoID, int64(p.CantidadMilesimas), int64(p.CostoCentavos)); err != nil {
			return err
		}
	}
	return nil
}

// listar junta las filas de una consulta.
func listar[T any](ctx context.Context, q db.Ejecutor, leer func(fila) (T, error), consulta string, args ...any) ([]T, error) {
	rows, err := q.QueryContext(ctx, consulta, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []T
	for rows.Next() {
		x, err := leer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// Premio son los productos guardados, sin nombres.
func (RepositorioSorteos) Premio(ctx context.Context, q db.Ejecutor, id int64) ([]dominio.PremioSorteo, error) {
	return listar(ctx, q, func(f fila) (p dominio.PremioSorteo, err error) {
		err = f.Scan(&p.ProductoID, &p.CantidadMilesimas, &p.CostoCentavos)
		return p, err
	}, `SELECT producto_id, cantidad_milesimas, costo_centavos FROM sorteo_premio WHERE sorteo_id = ? ORDER BY rowid`, id)
}

// Leer devuelve el sorteo por id.
func (RepositorioSorteos) Leer(ctx context.Context, q db.Ejecutor, id int64) (servicio.Sorteo, bool, error) {
	return unSorteo(q.QueryRowContext(ctx, "SELECT "+columnasSorteo+" FROM sorteo WHERE id = ?", id))
}

// IDDeClave busca el alta con esa clave.
func (RepositorioSorteos) IDDeClave(ctx context.Context, q db.Ejecutor, clave string) (int64, bool, error) {
	var id int64
	err := q.QueryRowContext(ctx, "SELECT id FROM sorteo WHERE clave_solicitud = ?", clave).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return id, err == nil, err
}

// Listar son todos, del último al primero.
func (RepositorioSorteos) Listar(ctx context.Context, q db.Ejecutor) ([]servicio.Sorteo, error) {
	return listar(ctx, q, leerSorteo, "SELECT "+columnasSorteo+" FROM sorteo ORDER BY id DESC")
}

// ActivosEn es el ACTIVO de ese momento, por el índice sorteo_activo.
func (RepositorioSorteos) ActivosEn(ctx context.Context, q db.Ejecutor, t time.Time) (servicio.Sorteo, bool, error) {
	f := db.Fecha(t)
	return unSorteo(q.QueryRowContext(ctx, "SELECT "+columnasSorteo+
		" FROM sorteo WHERE estado = 'ACTIVO' AND compras_desde <= ? AND compras_hasta >= ? LIMIT 1", f, f))
}

func existe(ctx context.Context, q db.Ejecutor, consulta string, args ...any) (bool, error) {
	var hay bool
	err := q.QueryRowContext(ctx, "SELECT EXISTS ("+consulta+")", args...).Scan(&hay)
	return hay, err
}

// HayOtroActivo: otro ACTIVO sin terminar o que pisa las fechas.
func (RepositorioSorteos) HayOtroActivo(ctx context.Context, q db.Ejecutor, excluirID int64, ahora time.Time, desde, hasta string) (bool, error) {
	return existe(ctx, q, `SELECT 1 FROM sorteo WHERE id <> ? AND estado = 'ACTIVO'
		AND (compras_hasta >= ? OR (compras_desde <= ? AND compras_hasta >= ?))`,
		excluirID, db.Fecha(ahora), fechaDe(hasta, true), fechaDe(desde, false))
}

// TieneNumeros: alguno entregado, aunque esté anulado.
func (RepositorioSorteos) TieneNumeros(ctx context.Context, q db.Ejecutor, id int64) (bool, error) {
	return existe(ctx, q, "SELECT 1 FROM sorteo_numero WHERE sorteo_id = ?", id)
}

// Conteos son las cuatro tarjetas.
func (RepositorioSorteos) Conteos(ctx context.Context, q db.Ejecutor, id int64) (c servicio.ConteosSorteo, err error) {
	err = q.QueryRowContext(ctx, `SELECT
		(SELECT count(*) FROM sorteo_numero n WHERE n.sorteo_id = ?1
			AND NOT EXISTS (SELECT 1 FROM sorteo_anulacion a WHERE a.sorteo_numero_id = n.id)),
		(SELECT count(*) FROM sorteo_numero n JOIN sorteo_anulacion a ON a.sorteo_numero_id = n.id WHERE n.sorteo_id = ?1),
		(SELECT count(*) FROM sorteo_cupon WHERE sorteo_id = ?1 AND venta_id IS NOT NULL),
		(SELECT count(*) FROM sorteo_cupon WHERE sorteo_id = ?1 AND venta_id IS NULL)`, id).
		Scan(&c.EnJuego, &c.Anulados, &c.Ventas, &c.Gratis)
	return c, err
}

const columnasCupon = `id, sorteo_id, venta_id, base_centavos, fiado_centavos, tope_aplicado, usuario_id, autorizado_por,
	clave_solicitud, creado_en`

func leerCupon(f fila) (c servicio.CuponSorteo, err error) {
	var venta sql.NullInt64
	var clave sql.NullString
	var creado string
	if err := f.Scan(&c.ID, &c.SorteoID, &venta, &c.Base, &c.Fiado, &c.TopeAplicado, &c.UsuarioID, &c.AutorizadoPor, &clave, &creado); err != nil {
		return c, err
	}
	c.VentaID, c.Clave = venta.Int64, clave.String
	c.CreadoEn, err = db.LeerFecha(creado)
	return c, err
}

func unCupon(ctx context.Context, q db.Ejecutor, donde string, arg any) (servicio.CuponSorteo, bool, error) {
	c, err := leerCupon(q.QueryRowContext(ctx, "SELECT "+columnasCupon+" FROM sorteo_cupon WHERE "+donde, arg))
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.CuponSorteo{}, false, nil
	}
	return c, err == nil, err
}

// InsertarCupon guarda el cupón.
func (RepositorioSorteos) InsertarCupon(ctx context.Context, q db.Ejecutor, c servicio.CuponSorteo) (int64, error) {
	return insertar(ctx, q, `INSERT INTO sorteo_cupon (sorteo_id, venta_id, base_centavos, fiado_centavos, tope_aplicado,
		usuario_id, autorizado_por, clave_solicitud, creado_en) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.SorteoID, nulo(c.VentaID), int64(c.Base), int64(c.Fiado), c.TopeAplicado, c.UsuarioID, c.AutorizadoPor,
		textoONulo(c.Clave), db.Fecha(c.CreadoEn))
}

// LeerCupon devuelve el cupón por id.
func (RepositorioSorteos) LeerCupon(ctx context.Context, q db.Ejecutor, id int64) (servicio.CuponSorteo, bool, error) {
	return unCupon(ctx, q, "id = ?", id)
}

// CuponDeVenta devuelve el cupón de una venta.
func (RepositorioSorteos) CuponDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (servicio.CuponSorteo, bool, error) {
	return unCupon(ctx, q, "venta_id = ?", ventaID)
}

// CuponDeClave devuelve el cupón gratis de esa clave.
func (RepositorioSorteos) CuponDeClave(ctx context.Context, q db.Ejecutor, clave string) (servicio.CuponSorteo, bool, error) {
	return unCupon(ctx, q, "clave_solicitud = ?", clave)
}

// Cupones es una página, del último al primero.
func (RepositorioSorteos) Cupones(ctx context.Context, q db.Ejecutor, sorteoID, antesDe int64, limite int) ([]servicio.CuponSorteo, error) {
	return listar(ctx, q, leerCupon, "SELECT "+columnasCupon+` FROM sorteo_cupon
		WHERE sorteo_id = ?1 AND (?2 = 0 OR id < ?2) ORDER BY id DESC LIMIT ?3`, sorteoID, antesDe, limite)
}

// TotalCupones cuenta los del sorteo.
func (RepositorioSorteos) TotalCupones(ctx context.Context, q db.Ejecutor, sorteoID int64) (n int, err error) {
	err = q.QueryRowContext(ctx, "SELECT count(*) FROM sorteo_cupon WHERE sorteo_id = ?", sorteoID).Scan(&n)
	return n, err
}

// GratisEntre cuenta los cupones gratis de ese tramo.
func (RepositorioSorteos) GratisEntre(ctx context.Context, q db.Ejecutor, ini, fin time.Time) (n int, err error) {
	err = q.QueryRowContext(ctx, "SELECT count(*) FROM sorteo_cupon WHERE venta_id IS NULL AND creado_en >= ? AND creado_en < ?",
		db.Fecha(ini), db.Fecha(fin)).Scan(&n)
	return n, err
}

// InsertarNumeros guarda los siguientes números del sorteo. Va en la transacción de escritura: dos ventas van en fila.
func (RepositorioSorteos) InsertarNumeros(ctx context.Context, q db.Ejecutor, c servicio.CuponSorteo, cantidad int) error {
	var ultimo int
	if err := q.QueryRowContext(ctx, "SELECT COALESCE(max(numero), 0) FROM sorteo_numero WHERE sorteo_id = ?",
		c.SorteoID).Scan(&ultimo); err != nil {
		return err
	}
	for i := 1; i <= cantidad; i++ {
		if _, err := q.ExecContext(ctx, "INSERT INTO sorteo_numero (sorteo_id, numero, venta_id, cupon_id) VALUES (?, ?, ?, ?)",
			c.SorteoID, ultimo+i, nulo(c.VentaID), c.ID); err != nil {
			return fmt.Errorf("guardar el número: %w", err)
		}
	}
	return nil
}

const selectNumero = `SELECT n.id, n.cupon_id, n.numero, n.venta_id IS NULL,
	EXISTS (SELECT 1 FROM sorteo_anulacion a WHERE a.sorteo_numero_id = n.id) FROM sorteo_numero n`

func leerNumero(f fila) (n servicio.NumeroSorteo, err error) {
	err = f.Scan(&n.ID, &n.CuponID, &n.Numero, &n.Gratis, &n.Anulado)
	return n, err
}

// NumerosDeCupon son los del cupón, por número.
func (RepositorioSorteos) NumerosDeCupon(ctx context.Context, q db.Ejecutor, cuponID int64) ([]servicio.NumeroSorteo, error) {
	return listar(ctx, q, leerNumero, selectNumero+" WHERE n.cupon_id = ? ORDER BY n.numero", cuponID)
}

// NumerosValidos son los que pueden ganar, por número.
func (RepositorioSorteos) NumerosValidos(ctx context.Context, q db.Ejecutor, sorteoID int64) ([]servicio.NumeroSorteo, error) {
	return listar(ctx, q, leerNumero, selectNumero+` WHERE n.sorteo_id = ?
		AND NOT EXISTS (SELECT 1 FROM sorteo_anulacion a WHERE a.sorteo_numero_id = n.id) ORDER BY n.numero`, sorteoID)
}

// AnularNumero agrega la anulación.
func (RepositorioSorteos) AnularNumero(ctx context.Context, q db.Ejecutor, numeroID, devolucionID int64, motivo string, ahora time.Time) error {
	_, err := q.ExecContext(ctx, "INSERT INTO sorteo_anulacion (sorteo_numero_id, devolucion_id, motivo, creado_en) VALUES (?, ?, ?, ?)",
		numeroID, nulo(devolucionID), motivo, db.Fecha(ahora))
	return err
}

const columnasImpresion = "id, cupon_id, reimpresion, clave_solicitud, usuario_id, autorizado_por, pedido_en, impreso_en"

func unaImpresion(ctx context.Context, q db.Ejecutor, donde string, arg any) (i servicio.ImpresionSorteo, ok bool, err error) {
	var clave, impreso sql.NullString
	var pedido string
	err = q.QueryRowContext(ctx, "SELECT "+columnasImpresion+" FROM sorteo_impresion WHERE "+donde, arg).
		Scan(&i.ID, &i.CuponID, &i.Reimpresion, &clave, &i.UsuarioID, &i.AutorizadoPor, &pedido, &impreso)
	if errors.Is(err, sql.ErrNoRows) {
		return i, false, nil
	}
	if err != nil {
		return i, false, err
	}
	i.Clave = clave.String
	if i.PedidoEn, err = db.LeerFecha(pedido); err != nil {
		return i, false, err
	}
	i.ImpresoEn, err = momento(impreso)
	return i, err == nil, err
}

// InsertarImpresion agrega un pedido de impresión.
func (RepositorioSorteos) InsertarImpresion(ctx context.Context, q db.Ejecutor, i servicio.ImpresionSorteo) (int64, error) {
	return insertar(ctx, q, `INSERT INTO sorteo_impresion (cupon_id, reimpresion, clave_solicitud, usuario_id, autorizado_por,
		pedido_en) VALUES (?, ?, ?, ?, ?, ?)`, i.CuponID, i.Reimpresion, textoONulo(i.Clave), i.UsuarioID, i.AutorizadoPor,
		db.Fecha(i.PedidoEn))
}

// LeerImpresion devuelve el pedido por id.
func (RepositorioSorteos) LeerImpresion(ctx context.Context, q db.Ejecutor, id int64) (servicio.ImpresionSorteo, bool, error) {
	return unaImpresion(ctx, q, "id = ?", id)
}

// ImpresionDeClave devuelve la reimpresión de esa clave.
func (RepositorioSorteos) ImpresionDeClave(ctx context.Context, q db.Ejecutor, clave string) (servicio.ImpresionSorteo, bool, error) {
	return unaImpresion(ctx, q, "clave_solicitud = ?", clave)
}

// UltimaImpresion es el pedido más nuevo del cupón.
func (RepositorioSorteos) UltimaImpresion(ctx context.Context, q db.Ejecutor, cuponID int64) (servicio.ImpresionSorteo, bool, error) {
	return unaImpresion(ctx, q, "cupon_id = ? ORDER BY id DESC LIMIT 1", cuponID)
}

// YaImpreso dice si algún pedido del cupón salió.
func (RepositorioSorteos) YaImpreso(ctx context.Context, q db.Ejecutor, cuponID int64) (ya bool, err error) {
	err = q.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM sorteo_impresion WHERE cupon_id = ? AND impreso_en IS NOT NULL)",
		cuponID).Scan(&ya)
	return ya, err
}

// MarcarImpresa pone impreso_en una vez.
func (RepositorioSorteos) MarcarImpresa(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error {
	_, err := q.ExecContext(ctx, "UPDATE sorteo_impresion SET impreso_en = ? WHERE id = ? AND impreso_en IS NULL", db.Fecha(ahora), id)
	return err
}

// Resultados son las elecciones del sorteo, con su número y su retiro.
func (RepositorioSorteos) Resultados(ctx context.Context, q db.Ejecutor, sorteoID int64) ([]servicio.ResultadoSorteo, error) {
	return listar(ctx, q, func(f fila) (r servicio.ResultadoSorteo, err error) {
		var venta sql.NullInt64
		var elegido string
		var anulado, retirado, claveRetiro, entrego sql.NullString
		var usuarioRetiro sql.NullInt64
		if err := f.Scan(&r.ID, &r.SorteoID, &r.NumeroID, &r.Orden, &r.Numero, &venta, &elegido, &r.RetiraHasta, &r.UsuarioID,
			&r.Usuario, &r.AutorizadoPor, &r.Clave, &r.EnJuego, &r.Gratis, &r.Anulados, &r.Indice, &r.ListaSHA256, &anulado,
			&retirado, &usuarioRetiro, &entrego, &claveRetiro); err != nil {
			return r, err
		}
		r.VentaID = venta.Int64
		if r.ElegidoEn, err = db.LeerFecha(elegido); err != nil {
			return r, err
		}
		if r.AnuladoEn, err = momento(anulado); err != nil {
			return r, err
		}
		if !retirado.Valid {
			return r, nil
		}
		t, err := db.LeerFecha(retirado.String)
		r.Retiro = &servicio.RetiroSorteo{ResultadoID: r.ID, RetiradoEn: t, UsuarioID: usuarioRetiro.Int64, Usuario: entrego.String,
			Clave: claveRetiro.String}
		return r, err
	}, `SELECT r.id, r.sorteo_id, r.sorteo_numero_id, r.orden, n.numero, n.venta_id, r.elegido_en, r.retira_hasta,
		r.usuario_id, u.nombre, r.autorizado_por, r.clave_solicitud, r.en_juego, r.gratis, r.anulados, r.indice,
		r.lista_sha256, a.creado_en, t.retirado_en, t.usuario_id, v.nombre, t.clave_solicitud
		FROM sorteo_resultado r
		JOIN sorteo_numero n ON n.id = r.sorteo_numero_id
		JOIN usuario u ON u.id = r.usuario_id
		LEFT JOIN sorteo_anulacion a ON a.sorteo_numero_id = n.id
		LEFT JOIN sorteo_retiro t ON t.sorteo_resultado_id = r.id
		LEFT JOIN usuario v ON v.id = t.usuario_id
		WHERE r.sorteo_id = ? ORDER BY r.orden`, sorteoID)
}

// InsertarResultado guarda una elección.
func (RepositorioSorteos) InsertarResultado(ctx context.Context, q db.Ejecutor, r servicio.ResultadoSorteo) (int64, error) {
	return insertar(ctx, q, `INSERT INTO sorteo_resultado (sorteo_id, sorteo_numero_id, orden, elegido_en, retira_hasta,
		usuario_id, autorizado_por, clave_solicitud, en_juego, gratis, anulados, indice, lista_sha256)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, r.SorteoID, r.NumeroID, r.Orden, db.Fecha(r.ElegidoEn), r.RetiraHasta,
		r.UsuarioID, r.AutorizadoPor, r.Clave, r.EnJuego, r.Gratis, r.Anulados, r.Indice, r.ListaSHA256)
}

// InsertarRetiro guarda la entrega.
func (RepositorioSorteos) InsertarRetiro(ctx context.Context, q db.Ejecutor, r servicio.RetiroSorteo) error {
	_, err := q.ExecContext(ctx, `INSERT INTO sorteo_retiro (sorteo_resultado_id, retirado_en, usuario_id, clave_solicitud)
		VALUES (?, ?, ?, ?)`, r.ResultadoID, db.Fecha(r.RetiradoEn), r.UsuarioID, r.Clave)
	return err
}
