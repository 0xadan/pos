package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Reposición y pedidos al proveedor (T-PC6-02, RF-18, RF-90; migración 0047).

// ListarReposicion suma por producto (cantidad - devuelto) × pack de las líneas de ventas Confirmada o
// DevueltaParcial confirmadas en [Desde, Hasta). Las devoluciones restan; solo entran productos activos
// NORMAL o PESABLE con suma positiva. El pack sugerido es el de la última compra (si es > 1) o el único
// pack > 1 de CODIGO_BARRA, y si no 1.
func (*Repositorio) ListarReposicion(ctx context.Context, q db.Ejecutor, f servicio.FiltroReposicion) ([]servicio.FilaReposicion, error) {
	// Con fechas propias, la ventana arranca en la más vieja y cada proveedor corta en la suya.
	primera := f.Desde
	corte := ""
	var cortes []any
	if len(f.DesdeDe) > 0 {
		corte = " AND ve.fecha_hora >= (SELECT CASE x.proveedor_id" + strings.Repeat(" WHEN ? THEN ?", len(f.DesdeDe)) +
			" ELSE ? END FROM producto x WHERE x.id = iv.producto_id)"
		for id, d := range f.DesdeDe {
			cortes = append(cortes, id, db.Fecha(d))
			if d.Before(primera) {
				primera = d
			}
		}
		cortes = append(cortes, db.Fecha(f.Desde))
	}
	args := append([]any{db.Fecha(primera), db.Fecha(f.Hasta)}, cortes...)
	out, err := listarReposicion(ctx, q, f.ProveedorID, corte, `JOIN producto p ON p.id = v.producto_id`, "", args)
	if err != nil {
		return nil, err
	}
	// Lo que entra aunque no se haya vendido en la ventana.
	var entran []string
	if f.ConMinimo { // «Avisar con» (ADR 0086): los que están en el mínimo o abajo.
		entran = append(entran, `(p.stock_minimo_milesimas IS NOT NULL AND p.stock_milesimas <= p.stock_minimo_milesimas
			AND (p.controla_stock = 1 OR (c.controla_stock = 1 AND p.stock_excluido = 0)))`)
	}
	if len(f.Anotados) > 0 { // «Se acabó» (ADR 0118).
		entran = append(entran, "p.id IN ("+strings.Repeat("?,", len(f.Anotados)-1)+"?)")
		for _, id := range f.Anotados {
			args = append(args, id)
		}
	}
	if len(entran) == 0 {
		return out, nil
	}
	sinVentas, err := listarReposicion(ctx, q, f.ProveedorID, corte, `RIGHT JOIN producto p ON p.id = v.producto_id`,
		" AND v.producto_id IS NULL AND ("+strings.Join(entran, " OR ")+")", args)
	return append(out, sinVentas...), err
}

// listarReposicion arma las filas; unionProducto y extra eligen entre lo vendido y lo que entra sin ventas;
// args son la ventana y los parámetros de corte y de extra. corte achica la ventana de algunos proveedores.
func listarReposicion(ctx context.Context, q db.Ejecutor, proveedorID int64, corte, unionProducto, extra string, base []any) ([]servicio.FilaReposicion, error) {
	consulta := `
SELECT p.id, p.nombre, p.marca, p.tipo, r.id, r.nombre, c.id, c.nombre, p.costo_centavos, p.costo_real,
       p.proveedor_id, pr.nombre, pr.activo, pr.telefono, COALESCE(v.vendido, 0), COALESCE(v.tickets, 0),
       p.controla_stock, c.controla_stock AND p.stock_excluido = 0, p.stock_milesimas, p.stock_minimo_milesimas,
       COALESCE(
         (SELECT NULLIF(ci.unidades_por_pack, 1) FROM compra_item ci WHERE ci.producto_id = p.id
            AND NOT EXISTS (SELECT 1 FROM compra_anulacion ca WHERE ca.compra_id = ci.compra_id) ORDER BY ci.id DESC LIMIT 1),
         (SELECT MAX(cb.unidades_por_pack) FROM codigo_barra cb WHERE cb.producto_id = p.id AND cb.unidades_por_pack > 1
            HAVING COUNT(DISTINCT cb.unidades_por_pack) = 1),
         1)
FROM (
  SELECT iv.producto_id AS producto_id,
         SUM((iv.cantidad_milesimas - iv.devuelto_milesimas) * iv.unidades_por_pack) AS vendido,
         COUNT(DISTINCT CASE WHEN iv.cantidad_milesimas > iv.devuelto_milesimas THEN iv.venta_id END) AS tickets
  FROM venta ve
  JOIN item_venta iv ON iv.venta_id = ve.id
  WHERE ve.estado IN ('Confirmada', 'DevueltaParcial')
    AND ve.fecha_hora >= ? AND ve.fecha_hora < ?` + corte + `
    AND iv.producto_id IS NOT NULL AND iv.tipo IN ('PRODUCTO', 'PESABLE')
  GROUP BY iv.producto_id
  HAVING SUM((iv.cantidad_milesimas - iv.devuelto_milesimas) * iv.unidades_por_pack) > 0
) v
` + unionProducto + `
JOIN categoria c ON c.id = p.categoria_id
JOIN rubro r ON r.id = c.rubro_id
LEFT JOIN proveedor pr ON pr.id = p.proveedor_id
WHERE p.activo = 1 AND p.tipo IN ('NORMAL', 'PESABLE')` + extra
	args := slices.Clone(base)
	if proveedorID > 0 {
		consulta += " AND p.proveedor_id = ?"
		args = append(args, proveedorID)
	}
	consulta += " ORDER BY v.vendido DESC, v.tickets DESC, p.nombre COLLATE NOCASE ASC, p.id ASC"
	filas, err := q.QueryContext(ctx, consulta, args...)
	if err != nil {
		return nil, fmt.Errorf("listar reposición: %w", err)
	}
	defer filas.Close()
	var out []servicio.FilaReposicion
	for filas.Next() {
		var (
			fr                    servicio.FilaReposicion
			marca, pnom           sql.NullString
			ptel                  sql.NullString
			tipo                  string
			costoReal             int64
			prov                  sql.NullInt64
			pactivo               sql.NullInt64
			vendido               int64
			pStock, cStock, saldo int64
			costo                 int64
			minimo                sql.NullInt64
		)
		it := &fr.ItemReposicion
		if err := filas.Scan(&it.ProductoID, &it.Nombre, &marca, &tipo, &it.RubroID, &it.RubroNombre,
			&it.CategoriaID, &it.CategoriaNombre, &costo, &costoReal, &prov, &pnom, &pactivo, &ptel,
			&vendido, &it.Tickets, &pStock, &cStock, &saldo, &minimo, &it.UnidadesPorPack); err != nil {
			return nil, fmt.Errorf("leer reposición: %w", err)
		}
		it.Marca = textoNulo(marca)
		it.Tipo = dominio.Tipo(tipo)
		it.UltimoCosto = dinero.Centavos(costo)
		it.CostoReal = costoReal == 1
		it.Vendido = dinero.Milesimas(vendido)
		fr.Minimo = enteroNulo[dinero.Milesimas](minimo)
		fr.ProductoControlaStock, fr.CategoriaControlaStock, fr.Saldo = pStock == 1, cStock == 1, dinero.Milesimas(saldo)
		if prov.Valid {
			id := prov.Int64
			fr.ProveedorID = &id
			fr.ProveedorNombre = pnom.String
			fr.ProveedorActivo = pactivo.Int64 == 1
			fr.ProveedorTelefono = textoNulo(ptel)
		}
		out = append(out, fr)
	}
	return out, filas.Err()
}

const columnasPedido = `pe.id, pe.proveedor_id, pr.nombre, pr.telefono, pe.usuario_id, u.nombre, pe.estado, pe.incluye_costos,
	pe.texto_enviado, pe.enviado_en, pe.cerrado_en, pe.created_at, pe.updated_at,
	pr.contacto, pr.dias_visita, pe.total_estimado_centavos, pe.contacto_envio, pe.medio_envio, pe.llega,
	EXISTS (SELECT 1 FROM pedido_encargo en WHERE en.pedido_id = pe.id)`

const joinsPedido = ` FROM pedido_proveedor pe JOIN proveedor pr ON pr.id = pe.proveedor_id JOIN usuario u ON u.id = pe.usuario_id`

// LeerPedido devuelve el pedido con sus renglones en el orden de carga.
func (*Repositorio) LeerPedido(ctx context.Context, q db.Ejecutor, id int64) (dominio.Pedido, error) {
	var (
		p                  dominio.Pedido
		tel, texto         sql.NullString
		estado             string
		costos             int64
		enviado, cerrado   sql.NullString
		creado, modificado string
		contacto, visita   sql.NullString
		total              sql.NullInt64
		envio, medio       sql.NullString
		llega              sql.NullString
	)
	err := q.QueryRowContext(ctx, "SELECT "+columnasPedido+joinsPedido+" WHERE pe.id = ?", id).Scan(
		&p.ID, &p.ProveedorID, &p.ProveedorNombre, &tel, &p.UsuarioID, &p.UsuarioNombre, &estado, &costos,
		&texto, &enviado, &cerrado, &creado, &modificado, &contacto, &visita, &total, &envio, &medio, &llega, &p.Encargado)
	if err != nil {
		return p, noExiste(err)
	}
	p.ProveedorTelefono = textoNulo(tel)
	p.Estado = dominio.EstadoPedido(estado)
	p.IncluyeCostos = costos == 1
	p.TextoEnviado = textoNulo(texto)
	p.ProveedorContacto, p.ProveedorDiasVisita = textoNulo(contacto), textoNulo(visita)
	p.TotalEnviado = enteroNulo[dinero.Centavos](total)
	p.ContactoEnvio, p.MedioEnvio, p.Llega = textoNulo(envio), textoNulo(medio), textoNulo(llega)
	if p.EnviadoEn, err = leerFechaNula(enviado); err != nil {
		return p, err
	}
	if p.CerradoEn, err = leerFechaNula(cerrado); err != nil {
		return p, err
	}
	if p.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return p, err
	}
	if p.UpdatedAt, err = db.LeerFecha(modificado); err != nil {
		return p, err
	}
	filas, err := q.QueryContext(ctx, `SELECT i.id, i.producto_id, pd.tipo, i.descripcion, i.cantidad_milesimas,
		i.unidades_por_pack, i.cantidad_sugerida_milesimas, pd.costo_centavos,
		i.ultimo_costo_centavos, i.piezas, COALESCE(i.motivo, '')
		FROM pedido_proveedor_item i JOIN producto pd ON pd.id = i.producto_id WHERE i.pedido_id = ? ORDER BY i.id`, id)
	if err != nil {
		return p, fmt.Errorf("listar renglones del pedido: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var (
			it       dominio.ItemPedido
			tipo     string
			sugerida sql.NullInt64
			costo    int64
			fijado   sql.NullInt64
			piezas   sql.NullInt64
		)
		if err := filas.Scan(&it.ID, &it.ProductoID, &tipo, &it.Descripcion, &it.Cantidad, &it.UnidadesPorPack, &sugerida, &costo, &fijado, &piezas, &it.Motivo); err != nil {
			return p, fmt.Errorf("leer renglón del pedido: %w", err)
		}
		it.Tipo = dominio.Tipo(tipo)
		it.Sugerida = enteroNulo[dinero.Milesimas](sugerida)
		it.Piezas = enteroNulo[int64](piezas)
		// Desde ENVIADO vale el costo que quedó al enviar.
		if p.Estado == dominio.PedidoBorrador {
			c := dinero.Centavos(costo)
			it.UltimoCosto = &c
		} else {
			it.UltimoCosto = enteroNulo[dinero.Centavos](fijado)
		}
		p.Items = append(p.Items, it)
	}
	return p, filas.Err()
}

// ListarPedidos devuelve el historial de pedidos de id mayor a menor, sin renglones.
func (*Repositorio) ListarPedidos(ctx context.Context, q db.Ejecutor, f servicio.FiltroPedidos) ([]dominio.ResumenPedido, error) {
	consulta := `SELECT pe.id, pe.proveedor_id, pr.nombre, pr.telefono, pe.usuario_id, u.nombre, pe.estado, pe.incluye_costos,
		(SELECT count(*) FROM pedido_proveedor_item i WHERE i.pedido_id = pe.id), pe.enviado_en, pe.cerrado_en, pe.created_at, pe.updated_at,
		pe.total_estimado_centavos, pe.llega, ue.nombre,
		(SELECT count(DISTINCT r.item_id) FROM pedido_encargo_respuesta r WHERE r.pedido_id = en.pedido_id),
		EXISTS (SELECT 1 FROM pedido_encargo_cierre c WHERE c.pedido_id = en.pedido_id),
		CASE WHEN en.pedido_id IS NULL THEN 0 ELSE EXISTS (SELECT 1 FROM compra_pedido_vigente v WHERE v.pedido_id = en.pedido_id
			AND NOT EXISTS (SELECT 1 FROM compra_anulacion a WHERE a.compra_id = v.compra_id)) END,
		re.created_at, (SELECT count(*) FROM pedido_recepcion_item ri WHERE ri.recepcion_id = re.id AND ri.recibida_milesimas < ri.esperada_milesimas)` +
		joinsPedido + " LEFT JOIN pedido_encargo en ON en.pedido_id = pe.id LEFT JOIN usuario ue ON ue.id = en.comprador_id" +
		" LEFT JOIN pedido_recepcion re ON pe.estado = 'ENVIADO' AND " + recepcionSinCargar + " WHERE 1 = 1"
	var args []any
	if f.Estado != "" {
		consulta += " AND pe.estado = ?"
		args = append(args, string(f.Estado))
	}
	if f.ProveedorID > 0 {
		consulta += " AND pe.proveedor_id = ?"
		args = append(args, f.ProveedorID)
	}
	if f.UsuarioID > 0 {
		consulta += " AND pe.usuario_id = ?"
		args = append(args, f.UsuarioID)
	}
	if f.DesdeID > 0 {
		consulta += " AND pe.id < ?"
		args = append(args, f.DesdeID)
	}
	consulta += " ORDER BY pe.id DESC LIMIT ?"
	args = append(args, f.Limite)
	filas, err := q.QueryContext(ctx, consulta, args...)
	if err != nil {
		return nil, fmt.Errorf("listar pedidos: %w", err)
	}
	defer filas.Close()
	out := []dominio.ResumenPedido{}
	for filas.Next() {
		var (
			r                  dominio.ResumenPedido
			tel                sql.NullString
			estado             string
			costos             int64
			enviado, cerrado   sql.NullString
			creado, modificado string
			total              sql.NullInt64
			llega              sql.NullString
			comprador          sql.NullString
			e                  dominio.ResumenEncargo
			recibido           sql.NullString
			faltaron           int64
		)
		if err := filas.Scan(&r.ID, &r.ProveedorID, &r.ProveedorNombre, &tel, &r.UsuarioID, &r.UsuarioNombre, &estado,
			&costos, &r.CantidadItems, &enviado, &cerrado, &creado, &modificado, &total, &llega,
			&comprador, &e.Respondidos, &e.Terminada, &e.ConCompra, &recibido, &faltaron); err != nil {
			return nil, fmt.Errorf("leer pedido: %w", err)
		}
		r.Telefono = textoNulo(tel)
		r.TotalEstimado, r.Llega = enteroNulo[dinero.Centavos](total), textoNulo(llega)
		r.Estado = dominio.EstadoPedido(estado)
		r.IncluyeCostos = costos == 1
		if comprador.Valid {
			e.CompradorNombre = comprador.String
			r.Encargo = &e
		}
		if recibido.Valid {
			cuando, err := db.LeerFecha(recibido.String)
			if err != nil {
				return nil, err
			}
			r.Recepcion = &dominio.ResumenRecepcion{RecibidaEn: cuando, Faltaron: faltaron}
		}
		if r.EnviadoEn, err = leerFechaNula(enviado); err != nil {
			return nil, err
		}
		if r.CerradoEn, err = leerFechaNula(cerrado); err != nil {
			return nil, err
		}
		if r.CreatedAt, err = db.LeerFecha(creado); err != nil {
			return nil, err
		}
		if r.UpdatedAt, err = db.LeerFecha(modificado); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, filas.Err()
}

func bool01(b bool) int {
	if b {
		return 1
	}
	return 0
}

func insertarRenglones(ctx context.Context, q db.Ejecutor, pedidoID int64, items []servicio.ItemPedidoNuevo, ahora time.Time) error {
	for _, it := range items {
		var sug any
		if it.Sugerida != nil {
			sug = int64(*it.Sugerida)
		}
		if _, err := q.ExecContext(ctx, `INSERT INTO pedido_proveedor_item
			(pedido_id, producto_id, descripcion, cantidad_milesimas, unidades_por_pack, cantidad_sugerida_milesimas, created_at, piezas, motivo)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, nullif(?, ''))`, pedidoID, it.ProductoID, it.Descripcion, int64(it.Cantidad), it.UnidadesPorPack, sug, db.Fecha(ahora), it.Piezas, string(it.Motivo)); err != nil {
			return fmt.Errorf("insertar renglón del pedido: %w", err)
		}
	}
	return nil
}

// InsertarPedido crea un BORRADOR con sus renglones.
func (*Repositorio) InsertarPedido(ctx context.Context, q db.Ejecutor, proveedorID, usuarioID int64, incluyeCostos bool, items []servicio.ItemPedidoNuevo, ahora time.Time) (int64, error) {
	r, err := q.ExecContext(ctx, `INSERT INTO pedido_proveedor (proveedor_id, usuario_id, estado, incluye_costos, created_at, updated_at)
		VALUES (?, ?, 'BORRADOR', ?, ?, ?)`, proveedorID, usuarioID, bool01(incluyeCostos), db.Fecha(ahora), db.Fecha(ahora))
	if err != nil {
		return 0, fmt.Errorf("insertar pedido: %w", err)
	}
	id, err := r.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, insertarRenglones(ctx, q, id, items, ahora)
}

// SolicitudPedidoDeClave busca el pedido que dejó esa clave de solicitud y la huella de su pedido.
func (*Repositorio) SolicitudPedidoDeClave(ctx context.Context, q db.Ejecutor, clave string) (int64, string, bool, error) {
	var id int64
	var huella string
	err := q.QueryRowContext(ctx, "SELECT id, huella_solicitud FROM pedido_proveedor WHERE clave_solicitud = ?", clave).Scan(&id, &huella)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", false, nil
	}
	return id, huella, err == nil, err
}

// FijarSolicitudPedido guarda la clave y la huella del pedido del celular que creó el borrador.
func (*Repositorio) FijarSolicitudPedido(ctx context.Context, q db.Ejecutor, id int64, clave, huella string) error {
	if _, err := q.ExecContext(ctx, "UPDATE pedido_proveedor SET clave_solicitud = ?, huella_solicitud = ? WHERE id = ?",
		clave, huella, id); err != nil {
		return fmt.Errorf("guardar la clave del pedido: %w", err)
	}
	return nil
}

// UltimaCompraDe devuelve la compra sin anular más nueva del producto; nil si nunca se compró.
func (*Repositorio) UltimaCompraDe(ctx context.Context, q db.Ejecutor, productoID int64) (*dominio.UltimaCompra, error) {
	var u dominio.UltimaCompra
	var costo int64
	err := q.QueryRowContext(ctx, `SELECT pr.nombre, c.fecha, ci.costo_unitario_centavos
		FROM compra_item ci JOIN compra c ON c.id = ci.compra_id JOIN proveedor pr ON pr.id = c.proveedor_id
		WHERE ci.producto_id = ? AND NOT EXISTS (SELECT 1 FROM compra_anulacion a WHERE a.compra_id = c.id)
		ORDER BY c.fecha DESC, c.id DESC LIMIT 1`, productoID).Scan(&u.ProveedorNombre, &u.Fecha, &costo)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("leer la última compra: %w", err)
	}
	u.CostoUnitarioCentavos = dinero.Centavos(costo)
	return &u, nil
}

// ReemplazarBorrador cambia la marca de costos y todos los renglones de un BORRADOR.
func (*Repositorio) ReemplazarBorrador(ctx context.Context, q db.Ejecutor, id int64, incluyeCostos bool, items []servicio.ItemPedidoNuevo, ahora time.Time) (bool, error) {
	r, err := q.ExecContext(ctx, `UPDATE pedido_proveedor SET incluye_costos = ?, updated_at = ? WHERE id = ? AND estado = 'BORRADOR'`,
		bool01(incluyeCostos), db.Fecha(ahora), id)
	if err != nil {
		return false, fmt.Errorf("actualizar pedido: %w", err)
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return false, nil
	}
	if _, err := q.ExecContext(ctx, "DELETE FROM pedido_proveedor_item WHERE pedido_id = ?", id); err != nil {
		return false, fmt.Errorf("borrar renglones del pedido: %w", err)
	}
	return true, insertarRenglones(ctx, q, id, items, ahora)
}

// DescartarBorrador borra un BORRADOR y sus renglones.
func (*Repositorio) DescartarBorrador(ctx context.Context, q db.Ejecutor, id int64) (bool, error) {
	var estado string
	if err := q.QueryRowContext(ctx, "SELECT estado FROM pedido_proveedor WHERE id = ?", id).Scan(&estado); err != nil {
		return false, noExiste(err)
	}
	if estado != string(dominio.PedidoBorrador) {
		return false, nil
	}
	if _, err := q.ExecContext(ctx, "DELETE FROM pedido_proveedor_item WHERE pedido_id = ?", id); err != nil {
		return false, fmt.Errorf("borrar renglones del pedido: %w", err)
	}
	if _, err := q.ExecContext(ctx, "DELETE FROM pedido_proveedor WHERE id = ?", id); err != nil {
		return false, fmt.Errorf("descartar pedido: %w", err)
	}
	return true, nil
}

// MarcarEnviado pasa un BORRADOR a ENVIADO de una vez (comparar y cambiar).
func (*Repositorio) MarcarEnviado(ctx context.Context, q db.Ejecutor, id, usuarioID int64, incluyeCostos bool, texto string, envio servicio.DatosEnvio, ahora time.Time) (bool, error) {
	// Con el pedido todavía en borrador, el último costo queda fijado en cada renglón.
	if _, err := q.ExecContext(ctx, `UPDATE pedido_proveedor_item SET ultimo_costo_centavos =
		(SELECT costo_centavos FROM producto WHERE producto.id = pedido_proveedor_item.producto_id)
		WHERE pedido_id = ? AND (SELECT estado FROM pedido_proveedor WHERE id = ?) = 'BORRADOR'`, id, id); err != nil {
		return false, fmt.Errorf("fijar los costos del pedido: %w", err)
	}
	r, err := q.ExecContext(ctx, `UPDATE pedido_proveedor SET estado = 'ENVIADO', usuario_id = ?, incluye_costos = ?,
		texto_enviado = ?, enviado_en = ?, updated_at = ?,
		total_estimado_centavos = ?, contacto_envio = ?, medio_envio = nullif(?, ''), llega = ? WHERE id = ? AND estado = 'BORRADOR'`,
		usuarioID, bool01(incluyeCostos), texto, db.Fecha(ahora), db.Fecha(ahora), entero(envio.Total), envio.Contacto, envio.Medio, envio.Llega, id)
	if err != nil {
		return false, fmt.Errorf("enviar pedido: %w", err)
	}
	n, _ := r.RowsAffected()
	return n == 1, nil
}
