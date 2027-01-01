// Package sqlite persiste ofertas y avisos en SQLite (0039_ofertas.sql).
// Fechas en UTC con db.Fecha; importes en centavos.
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
	"pos/backend/internal/shared/dinero"
)

// Repositorio implementa servicio.Repositorio.
type Repositorio struct{ base *db.Base }

var _ servicio.Repositorio = (*Repositorio)(nil)

// NuevoRepositorio arma el repositorio sobre la base.
func NuevoRepositorio(base *db.Base) *Repositorio { return &Repositorio{base: base} }

const columnas = `id, titulo, tipo, estado, origen, precio_centavos, cantidad_minima, descuento_centavos,
	descuento_pb, margen_minimo_pb, vigencia_desde, vigencia_hasta, created_at, updated_at, asistente_paso_id, dias_semana, grupo_precio_id,
	COALESCE((SELECT gp.nombre FROM grupo_precio gp WHERE gp.id = grupo_precio_id), ''), COALESCE(armada_por_usuario_id, 0),
	COALESCE((SELECT u.nombre FROM usuario u WHERE u.id = armada_por_usuario_id), ''), bajo_piso_autorizada,
	COALESCE(categoria_id, 0), salidas_vistas_id, COALESCE(monto_minimo_centavos, 0)`

func nulo(n int64) any {
	if n == 0 {
		return nil
	}
	return n
}

// Insertar guarda la oferta y sus ítems.
func (r *Repositorio) Insertar(ctx context.Context, q db.Ejecutor, g servicio.Guardada, ahora time.Time) (int64, error) {
	f := db.Fecha(ahora)
	origen := g.Origen
	if origen == "" {
		origen = "MANUAL"
	}
	res, err := q.ExecContext(ctx, `INSERT INTO oferta (titulo, tipo, estado, origen, precio_centavos, cantidad_minima,
		descuento_centavos, descuento_pb, margen_minimo_pb, vigencia_desde, vigencia_hasta, created_at, updated_at, dias_semana, grupo_precio_id,
		armada_por_usuario_id, categoria_id, monto_minimo_centavos)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		g.Titulo, string(g.Tipo), string(g.Estado), origen, nulo(int64(g.PrecioCentavos)), nulo(g.CantidadMinima),
		nulo(int64(g.DescuentoCentavos)), nulo(int64(g.DescuentoPB)), int64(g.MargenMinimoPB),
		db.Fecha(g.VigenciaDesde), db.Fecha(g.VigenciaHasta), f, f, int64(g.DiasSemana), nulo(g.Grupo.ID), nulo(g.ArmadaPorID), nulo(g.CategoriaID),
		nulo(int64(g.MontoMinimoCentavos)))
	if err != nil {
		return 0, fmt.Errorf("insertar oferta: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := r.insertarItems(ctx, q, id, g.Items); err != nil {
		return 0, err
	}
	return id, r.insertarEscalones(ctx, q, id, g.Escalones)
}

func (r *Repositorio) insertarItems(ctx context.Context, q db.Ejecutor, id int64, items []dominio.ItemOferta) error {
	for _, it := range items {
		if _, err := q.ExecContext(ctx, `INSERT INTO oferta_item (oferta_id, producto_id, cantidad_milesimas, rol)
			VALUES (?, ?, ?, ?)`, id, it.ProductoID, int64(it.CantidadMilesimas), string(it.Rol)); err != nil {
			return fmt.Errorf("insertar ítem de oferta: %w", err)
		}
	}
	return nil
}

func (r *Repositorio) insertarEscalones(ctx context.Context, q db.Ejecutor, id int64, escalones []dominio.Escalon) error {
	for _, e := range escalones {
		if _, err := q.ExecContext(ctx, `INSERT INTO oferta_escalon (oferta_id, cantidad_desde, precio_centavos)
			VALUES (?, ?, ?)`, id, e.CantidadDesde, int64(e.PrecioCentavos)); err != nil {
			return fmt.Errorf("insertar escalón de oferta: %w", err)
		}
	}
	return nil
}

// cargarEscalones completa, con una sola consulta, los escalones de las escaleras de gs.
func (r *Repositorio) cargarEscalones(ctx context.Context, q db.Ejecutor, gs []servicio.Guardada) error {
	pos := map[int64]int{}
	var args []any
	for i, g := range gs {
		if g.Tipo == dominio.TipoEscalera {
			pos[g.ID] = i
			args = append(args, g.ID)
		}
	}
	if len(args) == 0 {
		return nil
	}
	marcas := strings.TrimSuffix(strings.Repeat("?,", len(args)), ",")
	rows, err := q.QueryContext(ctx, `SELECT oferta_id, cantidad_desde, precio_centavos FROM oferta_escalon
		WHERE oferta_id IN (`+marcas+`) ORDER BY oferta_id, cantidad_desde`, args...)
	if err != nil {
		return fmt.Errorf("leer escalones de oferta: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, desde, precio int64
		if err := rows.Scan(&id, &desde, &precio); err != nil {
			return fmt.Errorf("leer escalones de oferta: %w", err)
		}
		i := pos[id]
		gs[i].Escalones = append(gs[i].Escalones, dominio.Escalon{CantidadDesde: desde, PrecioCentavos: dinero.Centavos(precio)})
	}
	return rows.Err()
}

// SolicitudDeClave busca la oferta que dejó esa clave de solicitud.
func (r *Repositorio) SolicitudDeClave(ctx context.Context, q db.Ejecutor, clave string) (int64, string, bool, error) {
	var id int64
	var huella string
	err := q.QueryRowContext(ctx, `SELECT id, huella_solicitud FROM oferta WHERE clave_solicitud = ?`, clave).Scan(&id, &huella)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", false, nil
	}
	return id, huella, err == nil, err
}

// FijarSolicitud guarda la clave y la huella del pedido que dio de alta la oferta.
func (r *Repositorio) FijarSolicitud(ctx context.Context, q db.Ejecutor, id int64, clave, huella string) error {
	if _, err := q.ExecContext(ctx, `UPDATE oferta SET clave_solicitud = ?, huella_solicitud = ? WHERE id = ?`, clave, huella, id); err != nil {
		return fmt.Errorf("guardar la clave de la oferta: %w", err)
	}
	return nil
}

// Actualizar reescribe los campos de la oferta y reemplaza sus ítems y escalones.
func (r *Repositorio) Actualizar(ctx context.Context, q db.Ejecutor, g servicio.Guardada, ahora time.Time) error {
	// Antes del UPDATE: la oferta puede dejar de ser una escalera.
	if _, err := q.ExecContext(ctx, `DELETE FROM oferta_escalon WHERE oferta_id = ?`, g.ID); err != nil {
		return fmt.Errorf("reemplazar escalones de oferta: %w", err)
	}
	res, err := q.ExecContext(ctx, `UPDATE oferta SET titulo = ?, tipo = ?, precio_centavos = ?, cantidad_minima = ?,
		descuento_centavos = ?, descuento_pb = ?, margen_minimo_pb = ?, vigencia_desde = ?, vigencia_hasta = ?, updated_at = ?, dias_semana = ?,
		grupo_precio_id = ?, categoria_id = ?, monto_minimo_centavos = ?
		WHERE id = ?`,
		g.Titulo, string(g.Tipo), nulo(int64(g.PrecioCentavos)), nulo(g.CantidadMinima), nulo(int64(g.DescuentoCentavos)),
		nulo(int64(g.DescuentoPB)), int64(g.MargenMinimoPB), db.Fecha(g.VigenciaDesde), db.Fecha(g.VigenciaHasta),
		db.Fecha(ahora), int64(g.DiasSemana), nulo(g.Grupo.ID), nulo(g.CategoriaID), nulo(int64(g.MontoMinimoCentavos)), g.ID)
	if err != nil {
		return fmt.Errorf("actualizar oferta: %w", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return sql.ErrNoRows
	}
	if _, err := q.ExecContext(ctx, `DELETE FROM oferta_item WHERE oferta_id = ?`, g.ID); err != nil {
		return fmt.Errorf("reemplazar ítems de oferta: %w", err)
	}
	if err := r.insertarItems(ctx, q, g.ID, g.Items); err != nil {
		return err
	}
	return r.insertarEscalones(ctx, q, g.ID, g.Escalones)
}

// ActualizarTituloYHasta cambia solo el título y el fin de la vigencia.
func (r *Repositorio) ActualizarTituloYHasta(ctx context.Context, q db.Ejecutor, id int64, titulo string, hasta, ahora time.Time) error {
	res, err := q.ExecContext(ctx, `UPDATE oferta SET titulo = ?, vigencia_hasta = ?, updated_at = ?
		WHERE id = ? AND estado <> 'FINALIZADA'`, titulo, db.Fecha(hasta), db.Fecha(ahora), id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return fmt.Errorf("actualizar oferta %d: no existe o ya terminó", id)
	}
	return nil
}

// CambiarEstado pasa la oferta de desde a hacia (los triggers cuidan las transiciones).
// Si ya no está en desde, no toca nada y devuelve transicion_invalida (PC-5 H10).
func (r *Repositorio) CambiarEstado(ctx context.Context, q db.Ejecutor, id int64, desde, hacia servicio.Estado, ahora time.Time) error {
	res, err := q.ExecContext(ctx, `UPDATE oferta SET estado = ?, updated_at = ? WHERE id = ? AND estado = ?`,
		string(hacia), db.Fecha(ahora), id, string(desde))
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return dominio.NuevoError(dominio.CodigoTransicionInvalida, "Esa oferta ya cambió de estado.")
	}
	return nil
}

type escaneable interface{ Scan(dest ...any) error }

func leer(f escaneable) (servicio.Guardada, error) {
	var (
		g                           servicio.Guardada
		tipo, estado                string
		precio, cant, descC, descPB sql.NullInt64
		margen                      int64
		desde, hasta, creada, modif string
		paso, grupo                 sql.NullInt64
		dias                        int64
	)
	if err := f.Scan(&g.ID, &g.Titulo, &tipo, &estado, &g.Origen, &precio, &cant, &descC, &descPB, &margen,
		&desde, &hasta, &creada, &modif, &paso, &dias, &grupo, &g.Grupo.Nombre, &g.ArmadaPorID, &g.ArmadaPor, &g.BajoPisoAutorizada,
		&g.CategoriaID, &g.SalidasVistasID, &g.MontoMinimoCentavos); err != nil {
		return g, err
	}
	g.Tipo, g.Estado = dominio.TipoOferta(tipo), servicio.Estado(estado)
	g.PrecioCentavos, g.CantidadMinima = dinero.Centavos(precio.Int64), cant.Int64
	g.DescuentoCentavos, g.DescuentoPB = dinero.Centavos(descC.Int64), dinero.PuntosBasicos(descPB.Int64)
	g.MargenMinimoPB = dinero.PuntosBasicos(margen)
	g.DiasSemana = uint8(dias)
	g.Grupo.ID = grupo.Int64
	if paso.Valid {
		v := paso.Int64
		g.AsistentePasoID = &v
	}
	var err error
	for _, c := range []struct {
		texto string
		dest  *time.Time
	}{{desde, &g.VigenciaDesde}, {hasta, &g.VigenciaHasta}, {creada, &g.CreatedAt}, {modif, &g.UpdatedAt}} {
		if *c.dest, err = db.LeerFecha(c.texto); err != nil {
			return g, err
		}
	}
	return g, nil
}

func (r *Repositorio) items(ctx context.Context, q db.Ejecutor, id int64) ([]dominio.ItemOferta, error) {
	rows, err := q.QueryContext(ctx, `SELECT producto_id, cantidad_milesimas, rol FROM oferta_item
		WHERE oferta_id = ? ORDER BY rowid`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []dominio.ItemOferta
	for rows.Next() {
		var it dominio.ItemOferta
		var cant int64
		var rol string
		if err := rows.Scan(&it.ProductoID, &cant, &rol); err != nil {
			return nil, err
		}
		it.CantidadMilesimas, it.Rol = dinero.Milesimas(cant), dominio.Rol(rol)
		out = append(out, it)
	}
	return out, rows.Err()
}

// Leer devuelve la oferta con sus ítems (sin datos del catálogo).
func (r *Repositorio) Leer(ctx context.Context, q db.Ejecutor, id int64) (servicio.Guardada, bool, error) {
	g, err := leer(q.QueryRowContext(ctx, `SELECT `+columnas+` FROM oferta WHERE id = ? AND deleted_at IS NULL`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.Guardada{}, false, nil
	}
	if err != nil {
		return servicio.Guardada{}, false, err
	}
	if g.Items, err = r.items(ctx, q, id); err != nil {
		return servicio.Guardada{}, false, err
	}
	una := []servicio.Guardada{g}
	if err := r.cargarEscalones(ctx, q, una); err != nil {
		return servicio.Guardada{}, false, err
	}
	if err := r.cargarCostosAutorizados(ctx, q, una); err != nil {
		return servicio.Guardada{}, false, err
	}
	g = una[0]
	if g.Apagada, g.ApagadaSacada, err = r.apagadaAbierta(ctx, q, id); err != nil {
		return servicio.Guardada{}, false, err
	}
	return g, true, nil
}

// Listar devuelve las ofertas, la más nueva primero; estado "" = todas.
func (r *Repositorio) Listar(ctx context.Context, q db.Ejecutor, estado servicio.Estado) ([]servicio.Guardada, error) {
	consulta := `SELECT ` + columnas + ` FROM oferta WHERE deleted_at IS NULL`
	var args []any
	if estado != "" {
		consulta += ` AND estado = ?`
		args = append(args, string(estado))
	}
	return r.listar(ctx, q, consulta+` ORDER BY id DESC`, args...)
}

// ActivasEn lista las ofertas ACTIVA cuya vigencia incluye el momento (índice oferta_estado): la caja no relee las vencidas.
func (r *Repositorio) ActivasEn(ctx context.Context, q db.Ejecutor, momento time.Time) ([]servicio.Guardada, error) {
	f := db.Fecha(momento)
	return r.listar(ctx, q, `SELECT `+columnas+` FROM oferta WHERE deleted_at IS NULL AND estado = ? AND vigencia_desde <= ? AND vigencia_hasta >= ?
		ORDER BY id DESC`, string(servicio.EstadoActiva), f, f)
}

func (r *Repositorio) listar(ctx context.Context, q db.Ejecutor, consulta string, args ...any) ([]servicio.Guardada, error) {
	rows, err := q.QueryContext(ctx, consulta, args...)
	if err != nil {
		return nil, err
	}
	var out []servicio.Guardada
	for rows.Next() {
		g, err := leer(rows)
		if err != nil {
			_ = rows.Close()
			return nil, err
		}
		out = append(out, g)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()
	if len(out) == 0 {
		return out, nil
	}
	if err := r.cargarEscalones(ctx, q, out); err != nil {
		return nil, err
	}
	if err := r.cargarCostosAutorizados(ctx, q, out); err != nil {
		return nil, err
	}
	apagadas, err := r.apagadasAbiertas(ctx, q)
	if err != nil {
		return nil, err
	}
	for i := range out {
		if out[i].Items, err = r.items(ctx, q, out[i].ID); err != nil {
			return nil, err
		}
		a := apagadas[out[i].ID]
		out[i].Apagada, out[i].ApagadaSacada = a.apagada, a.sacado
	}
	return out, nil
}

// Solapadas busca productos en otra oferta ACTIVA con vigencia superpuesta (AD-4).
func (r *Repositorio) Solapadas(ctx context.Context, q db.Ejecutor, productoIDs []int64, desde, hasta time.Time, excluirID int64, incluirBorradores bool) ([]servicio.Conflicto, error) {
	if len(productoIDs) == 0 {
		return nil, nil
	}
	estados := `o.estado = 'ACTIVA'`
	if incluirBorradores {
		estados = `o.estado IN ('ACTIVA', 'BORRADOR')`
	}
	marcas := strings.TrimSuffix(strings.Repeat("?,", len(productoIDs)), ",")
	args := []any{db.Fecha(hasta), db.Fecha(desde), excluirID}
	for _, id := range productoIDs {
		args = append(args, id)
	}
	// Los productos de una oferta por categoría son sus participantes. La de monto se calcula al final: no se pisa.
	rows, err := q.QueryContext(ctx, `SELECT oi.producto_id, o.id, o.titulo, o.vigencia_desde, o.vigencia_hasta FROM oferta o
		JOIN (SELECT oferta_id, producto_id FROM oferta_item
			UNION SELECT oferta_id, producto_id FROM oferta_participante_vigente WHERE participa = 1) oi ON oi.oferta_id = o.id
		WHERE `+estados+` AND o.tipo <> 'MONTO' AND o.deleted_at IS NULL AND o.vigencia_desde <= ? AND o.vigencia_hasta >= ?
		AND o.id <> ? AND oi.producto_id IN (`+marcas+`) ORDER BY o.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []servicio.Conflicto
	for rows.Next() {
		var c servicio.Conflicto
		var desde, hasta string
		if err := rows.Scan(&c.ProductoID, &c.OfertaID, &c.Titulo, &desde, &hasta); err != nil {
			return nil, err
		}
		if c.Desde, err = db.LeerFecha(desde); err != nil {
			return nil, err
		}
		if c.Hasta, err = db.LeerFecha(hasta); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// TieneVentas dice si alguna línea de venta se hizo con la oferta (AD-5).
func (r *Repositorio) TieneVentas(ctx context.Context, q db.Ejecutor, id int64) (bool, error) {
	var hay int
	err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM item_venta WHERE oferta_id = ?)`, id).Scan(&hay)
	return hay == 1, err
}

// LeerAviso devuelve el aviso de la oferta en la venta, si existe.
func (r *Repositorio) LeerAviso(ctx context.Context, q db.Ejecutor, ventaID, ofertaID int64) (servicio.Aviso, bool, error) {
	var a servicio.Aviso
	var mostrado string
	var acept int
	err := q.QueryRowContext(ctx, `SELECT id, oferta_id, venta_id, usuario_id, mostrado_en, aceptado FROM oferta_aviso
		WHERE venta_id = ? AND oferta_id = ?`, ventaID, ofertaID).Scan(&a.ID, &a.OfertaID, &a.VentaID, &a.UsuarioID, &mostrado, &acept)
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.Aviso{}, false, nil
	}
	if err != nil {
		return servicio.Aviso{}, false, err
	}
	if a.MostradoEn, err = db.LeerFecha(mostrado); err != nil {
		return servicio.Aviso{}, false, err
	}
	a.Aceptado = acept == 1
	return a, true, nil
}

// InsertarAviso agrega el aviso (solo agregado).
func (r *Repositorio) InsertarAviso(ctx context.Context, q db.Ejecutor, a servicio.Aviso, ahora time.Time) (int64, error) {
	acept := 0
	if a.Aceptado {
		acept = 1
	}
	res, err := q.ExecContext(ctx, `INSERT INTO oferta_aviso (oferta_id, venta_id, mostrado_en, aceptado, usuario_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`, a.OfertaID, a.VentaID, db.Fecha(a.MostradoEn), acept, a.UsuarioID, db.Fecha(ahora))
	if err != nil {
		return 0, fmt.Errorf("insertar aviso de oferta: %w", err)
	}
	return res.LastInsertId()
}

// AceptarAviso pasa «aceptado» de 0 a 1.
func (r *Repositorio) AceptarAviso(ctx context.Context, q db.Ejecutor, id int64) error {
	_, err := q.ExecContext(ctx, `UPDATE oferta_aviso SET aceptado = 1 WHERE id = ?`, id)
	return err
}

// Duplicada busca una CRUZADA en BORRADOR o ACTIVA con exactamente esos disparadores y ese complemento.
func (r *Repositorio) Duplicada(ctx context.Context, q db.Ejecutor, disparadores []int64, complemento int64) (servicio.Conflicto, bool, error) {
	if len(disparadores) == 0 {
		return servicio.Conflicto{}, false, nil
	}
	marcas := strings.TrimSuffix(strings.Repeat("?,", len(disparadores)), ",")
	args := []any{len(disparadores) + 1}
	for _, id := range disparadores {
		args = append(args, id)
	}
	args = append(args, complemento, len(disparadores)+1)
	var c servicio.Conflicto
	err := q.QueryRowContext(ctx, `SELECT o.id, o.titulo FROM oferta o
		WHERE o.tipo IN ('CRUZADA', 'COMBO') AND o.estado IN ('BORRADOR', 'ACTIVA') AND o.deleted_at IS NULL
		AND (SELECT COUNT(*) FROM oferta_item oi WHERE oi.oferta_id = o.id) = ?
		AND (SELECT COUNT(*) FROM oferta_item oi WHERE oi.oferta_id = o.id AND
			((oi.rol IN ('DISPARADOR', 'ITEM') AND oi.producto_id IN (`+marcas+`)) OR
			 (oi.rol IN ('COMPLEMENTO', 'ITEM') AND oi.producto_id = ?))) = ?
		ORDER BY o.id LIMIT 1`, args...).Scan(&c.OfertaID, &c.Titulo)
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.Conflicto{}, false, nil
	}
	return c, err == nil, err
}

// ContarAvisos devuelve los avisos mostrados y aceptados de la oferta.
func (r *Repositorio) ContarAvisos(ctx context.Context, q db.Ejecutor, ofertaID int64) (int, int, error) {
	var mostrados, aceptados int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(aceptado), 0) FROM oferta_aviso WHERE oferta_id = ?`, ofertaID).Scan(&mostrados, &aceptados)
	return mostrados, aceptados, err
}

// FijarPasoAsistente guarda el paso del asistente (una sola vez; lo exige un trigger).
func (r *Repositorio) FijarPasoAsistente(ctx context.Context, q db.Ejecutor, id, pasoID int64) error {
	res, err := q.ExecContext(ctx, `UPDATE oferta SET asistente_paso_id = ? WHERE id = ? AND origen = 'ASISTENTE'`, pasoID, id)
	if err != nil {
		return fmt.Errorf("guardar el paso del asistente en la oferta %d: %w", id, err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return fmt.Errorf("guardar el paso del asistente en la oferta %d: filas afectadas %d, error %v", id, n, err)
	}
	return nil
}
