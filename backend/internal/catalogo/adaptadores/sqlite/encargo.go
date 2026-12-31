package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Compra encargada (T-AND2-03, RF-78, ADR 0152; migración 0142). Todas sus tablas son de solo agregado.

// Compradores trae al Dueño y a los Cajeros con «Hace las compras», por nombre.
func (*Repositorio) Compradores(ctx context.Context, q db.Ejecutor) ([]servicio.Comprador, error) {
	filas, err := q.QueryContext(ctx, `SELECT id, nombre, rol FROM usuario WHERE activo = 1 AND deleted_at IS NULL
		AND (rol = 'DUENO' OR (rol = 'CAJERO' AND puede_comprar = 1)) ORDER BY rol, nombre COLLATE NOCASE, id`)
	if err != nil {
		return nil, fmt.Errorf("listar quién compra: %w", err)
	}
	defer filas.Close()
	out := []servicio.Comprador{}
	for filas.Next() {
		var c servicio.Comprador
		if err := filas.Scan(&c.ID, &c.Nombre, &c.Rol); err != nil {
			return nil, fmt.Errorf("leer quién compra: %w", err)
		}
		out = append(out, c)
	}
	return out, filas.Err()
}

// UltimoEncargo trae los valores del último pedido mandado.
func (*Repositorio) UltimoEncargo(ctx context.Context, q db.Ejecutor) (dominio.DatosEncargo, bool, error) {
	var d dominio.DatosEncargo
	err := q.QueryRowContext(ctx, `SELECT e.comprador_id, e.tope_centavos, e.efectivo_centavos, e.consultar_desde_pb, p.incluye_costos
		FROM pedido_encargo e JOIN pedido_proveedor p ON p.id = e.pedido_id ORDER BY e.created_at DESC, e.pedido_id DESC LIMIT 1`).
		Scan(&d.CompradorID, &d.Tope, &d.Efectivo, &d.ConsultarDesde, &d.ConCostos)
	if errors.Is(err, sql.ErrNoRows) {
		return d, false, nil
	}
	if err != nil {
		return d, false, fmt.Errorf("leer la última compra mandada: %w", err)
	}
	return d, true, nil
}

// EncargoDeClave busca el pedido que se mandó con esa clave.
func (*Repositorio) EncargoDeClave(ctx context.Context, q db.Ejecutor, clave string) (id int64, huella string, hay bool, err error) {
	err = q.QueryRowContext(ctx, "SELECT pedido_id, huella_solicitud FROM pedido_encargo WHERE clave_solicitud = ?", clave).Scan(&id, &huella)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", false, nil
	}
	if err != nil {
		return 0, "", false, fmt.Errorf("buscar la clave de la compra: %w", err)
	}
	return id, huella, true, nil
}

// InsertarEncargo guarda a quién se le mandó el pedido.
func (*Repositorio) InsertarEncargo(ctx context.Context, q db.Ejecutor, f servicio.FilaEncargo) error {
	if _, err := q.ExecContext(ctx, `INSERT INTO pedido_encargo (pedido_id, comprador_id, tope_centavos, efectivo_centavos, consultar_desde_pb,
		mandado_por, dispositivo_id, clave_solicitud, huella_solicitud, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		f.PedidoID, f.CompradorID, int64(f.Tope), int64(f.Efectivo), int64(f.ConsultarDesde), f.MandadoPor, f.DispositivoID,
		f.Clave, f.Huella, db.Fecha(f.CreatedAt)); err != nil {
		return fmt.Errorf("guardar a quién se le mandó: %w", err)
	}
	return nil
}

// FijarMotivo completa el motivo de un renglón que no lo tiene.
func (*Repositorio) FijarMotivo(ctx context.Context, q db.Ejecutor, itemID int64, m dominio.MotivoPedido) error {
	if _, err := q.ExecContext(ctx, "UPDATE pedido_proveedor_item SET motivo = ? WHERE id = ? AND motivo IS NULL", string(m), itemID); err != nil {
		return fmt.Errorf("guardar el motivo: %w", err)
	}
	return nil
}

// LeerEncargo arma la compra. De cada renglón vale la respuesta anotada última.
func (*Repositorio) LeerEncargo(ctx context.Context, q db.Ejecutor, pedidoID int64) (dominio.Encargo, error) {
	e := dominio.Encargo{PedidoID: pedidoID, Renglones: []dominio.RenglonEncargo{}, Fotos: []dominio.FotoEncargo{}}
	var (
		creado, estado string
		gastado        sql.NullInt64
		cerrado        sql.NullString
	)
	err := q.QueryRowContext(ctx, `SELECT pr.nombre, p.estado, p.incluye_costos, e.comprador_id, u.nombre, e.tope_centavos, e.efectivo_centavos,
			e.consultar_desde_pb, m.nombre, e.created_at, c.gastado_centavos, c.anotada_en
		FROM pedido_encargo e JOIN pedido_proveedor p ON p.id = e.pedido_id JOIN proveedor pr ON pr.id = p.proveedor_id
		JOIN usuario u ON u.id = e.comprador_id JOIN usuario m ON m.id = e.mandado_por
		LEFT JOIN pedido_encargo_cierre c ON c.pedido_id = e.pedido_id WHERE e.pedido_id = ?`, pedidoID).
		Scan(&e.ProveedorNombre, &estado, &e.ConCostos, &e.CompradorID, &e.CompradorNombre, &e.Tope, &e.Efectivo, &e.ConsultarDesde,
			&e.MandadoPor, &creado, &gastado, &cerrado)
	if errors.Is(err, sql.ErrNoRows) {
		return e, dominio.ErrCompraNoExiste
	}
	if err != nil {
		return e, fmt.Errorf("leer la compra encargada: %w", err)
	}
	e.Estado = dominio.EstadoPedido(estado)
	if e.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return e, err
	}
	if cerrado.Valid {
		c := dominio.CierreEncargo{Gastado: dinero.Centavos(gastado.Int64)}
		if c.AnotadaEn, err = db.LeerFecha(cerrado.String); err != nil {
			return e, err
		}
		e.Cierre = &c
	}
	if e.Renglones, err = renglonesEncargo(ctx, q, pedidoID); err != nil {
		return e, err
	}
	e.Fotos, err = fotosDePedido(ctx, q, tablaFotosBoleta, pedidoID, 0)
	return e, err
}

func renglonesEncargo(ctx context.Context, q db.Ejecutor, pedidoID int64) ([]dominio.RenglonEncargo, error) {
	filas, err := q.QueryContext(ctx, `SELECT i.id, i.producto_id, pd.tipo, i.descripcion, i.cantidad_milesimas, i.unidades_por_pack,
			i.ultimo_costo_centavos, i.piezas, COALESCE(i.motivo, ''), ru.nombre,
			r.resultado, r.cantidad_milesimas, r.unidades_por_bulto, r.precio_bulto_centavos, r.reemplazo_producto_id, ot.nombre, r.anotada_en
		FROM pedido_proveedor_item i JOIN producto pd ON pd.id = i.producto_id JOIN categoria ca ON ca.id = pd.categoria_id
		JOIN rubro ru ON ru.id = ca.rubro_id
		LEFT JOIN pedido_encargo_respuesta r ON r.id = (SELECT x.id FROM pedido_encargo_respuesta x
			WHERE x.pedido_id = i.pedido_id AND x.item_id = i.id ORDER BY x.anotada_en DESC, x.id DESC LIMIT 1)
		LEFT JOIN producto ot ON ot.id = r.reemplazo_producto_id
		WHERE i.pedido_id = ? ORDER BY ru.nombre COLLATE NOCASE, i.id`, pedidoID)
	if err != nil {
		return nil, fmt.Errorf("listar los renglones de la compra: %w", err)
	}
	defer filas.Close()
	out := []dominio.RenglonEncargo{}
	for filas.Next() {
		var (
			r                                      dominio.RenglonEncargo
			tipo, motivo                           string
			costo, piezas, cant, uni, precio, otro sql.NullInt64
			resultado, otroNombre, anotada         sql.NullString
		)
		if err := filas.Scan(&r.ID, &r.ProductoID, &tipo, &r.Descripcion, &r.Cantidad, &r.UnidadesPorPack, &costo, &piezas, &motivo, &r.RubroNombre,
			&resultado, &cant, &uni, &precio, &otro, &otroNombre, &anotada); err != nil {
			return nil, fmt.Errorf("leer un renglón de la compra: %w", err)
		}
		r.Tipo, r.Motivo = dominio.Tipo(tipo), dominio.MotivoPedido(motivo)
		r.UltimoCosto, r.Piezas = enteroNulo[dinero.Centavos](costo), enteroNulo[int64](piezas)
		if resultado.Valid {
			x := dominio.RespuestaCompra{Resultado: dominio.ResultadoCompra(resultado.String), Cantidad: dinero.Milesimas(cant.Int64),
				UnidadesPorBulto: uni.Int64, PrecioBulto: dinero.Centavos(precio.Int64), ReemplazoID: otro.Int64, ReemplazoNombre: otroNombre.String}
			if x.AnotadaEn, err = db.LeerFecha(anotada.String); err != nil {
				return nil, err
			}
			r.Respuesta = &x
		}
		out = append(out, r)
	}
	return out, filas.Err()
}

const tablaFotosBoleta = "pedido_encargo_foto"

// fotosDePedido lista las fotos de un pedido (fotoID 0 = todas). tabla es siempre una constante.
func fotosDePedido(ctx context.Context, q db.Ejecutor, tabla string, pedidoID, fotoID int64) ([]dominio.FotoEncargo, error) {
	filas, err := q.QueryContext(ctx, `SELECT id, sha256, extension, created_at FROM `+tabla+`
		WHERE pedido_id = ? AND (? = 0 OR id = ?) ORDER BY id`, pedidoID, fotoID, fotoID)
	if err != nil {
		return nil, fmt.Errorf("listar las fotos de la compra: %w", err)
	}
	defer filas.Close()
	out := []dominio.FotoEncargo{}
	for filas.Next() {
		f := dominio.FotoEncargo{PedidoID: pedidoID}
		var creada string
		if err := filas.Scan(&f.ID, &f.SHA256, &f.Extension, &creada); err != nil {
			return nil, fmt.Errorf("leer una foto de la compra: %w", err)
		}
		if f.CreatedAt, err = db.LeerFecha(creada); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, filas.Err()
}

// LeerFotoEncargo trae una hoja; dominio.ErrCompraNoExiste si no es de ese pedido.
func (*Repositorio) LeerFotoEncargo(ctx context.Context, q db.Ejecutor, pedidoID, fotoID int64) (dominio.FotoEncargo, error) {
	fs, err := fotosDePedido(ctx, q, tablaFotosBoleta, pedidoID, fotoID)
	if err != nil {
		return dominio.FotoEncargo{}, err
	}
	if len(fs) != 1 {
		return dominio.FotoEncargo{}, dominio.ErrCompraNoExiste
	}
	return fs[0], nil
}

// EncargosPendientes lista los enviados y sin terminar de esa persona.
func (*Repositorio) EncargosPendientes(ctx context.Context, q db.Ejecutor, compradorID int64) ([]int64, error) {
	filas, err := q.QueryContext(ctx, `SELECT e.pedido_id FROM pedido_encargo e JOIN pedido_proveedor p ON p.id = e.pedido_id
		WHERE e.comprador_id = ? AND p.estado = 'ENVIADO'
			AND NOT EXISTS (SELECT 1 FROM pedido_encargo_cierre c WHERE c.pedido_id = e.pedido_id)
		ORDER BY e.created_at, e.pedido_id`, compradorID)
	if err != nil {
		return nil, fmt.Errorf("listar compras pendientes: %w", err)
	}
	defer filas.Close()
	var out []int64
	for filas.Next() {
		var id int64
		if err := filas.Scan(&id); err != nil {
			return nil, fmt.Errorf("leer una compra pendiente: %w", err)
		}
		out = append(out, id)
	}
	return out, filas.Err()
}

// InsertarRespuesta agrega la respuesta de un renglón.
func (*Repositorio) InsertarRespuesta(ctx context.Context, q db.Ejecutor, pedidoID, itemID, usuarioID int64, r dominio.RespuestaCompra, ahora time.Time) error {
	if _, err := q.ExecContext(ctx, `INSERT INTO pedido_encargo_respuesta (pedido_id, item_id, resultado, cantidad_milesimas, unidades_por_bulto,
		precio_bulto_centavos, reemplazo_producto_id, usuario_id, anotada_en, created_at)
		VALUES (?, ?, ?, ?, ?, nullif(?, 0), nullif(?, 0), ?, ?, ?)`, pedidoID, itemID, string(r.Resultado), int64(r.Cantidad), r.UnidadesPorBulto,
		int64(r.PrecioBulto), r.ReemplazoID, usuarioID, db.Fecha(r.AnotadaEn), db.Fecha(ahora)); err != nil {
		return fmt.Errorf("guardar la respuesta: %w", err)
	}
	return nil
}

// InsertarCierreEncargo guarda «Terminé la compra».
func (*Repositorio) InsertarCierreEncargo(ctx context.Context, q db.Ejecutor, pedidoID, usuarioID int64, c dominio.CierreEncargo, ahora time.Time) error {
	if _, err := q.ExecContext(ctx, `INSERT INTO pedido_encargo_cierre (pedido_id, gastado_centavos, usuario_id, anotada_en, created_at)
		VALUES (?, ?, ?, ?, ?)`, pedidoID, int64(c.Gastado), usuarioID, db.Fecha(c.AnotadaEn), db.Fecha(ahora)); err != nil {
		return fmt.Errorf("terminar la compra: %w", err)
	}
	return nil
}

// InsertarFotoEncargo agrega una hoja de la boleta.
func (*Repositorio) InsertarFotoEncargo(ctx context.Context, q db.Ejecutor, f dominio.FotoEncargo, usuarioID int64) error {
	return insertarFotoPedido(ctx, q, tablaFotosBoleta, f, usuarioID)
}

func insertarFotoPedido(ctx context.Context, q db.Ejecutor, tabla string, f dominio.FotoEncargo, usuarioID int64) error {
	if _, err := q.ExecContext(ctx, `INSERT INTO `+tabla+` (pedido_id, sha256, extension, usuario_id, created_at) VALUES (?, ?, ?, ?, ?)`,
		f.PedidoID, f.SHA256, f.Extension, usuarioID, db.Fecha(f.CreatedAt)); err != nil {
		return fmt.Errorf("guardar la foto del pedido: %w", err)
	}
	return nil
}

// UltimaCompraAProveedor devuelve la fecha de su última compra sin anular; vacía si no hay.
func (*Repositorio) UltimaCompraAProveedor(ctx context.Context, q db.Ejecutor, proveedorID int64) (string, error) {
	var fecha string
	if err := q.QueryRowContext(ctx, `SELECT COALESCE(MAX(c.fecha), '') FROM compra c WHERE c.proveedor_id = ?
		AND NOT EXISTS (SELECT 1 FROM compra_anulacion a WHERE a.compra_id = c.id)`, proveedorID).Scan(&fecha); err != nil {
		return "", fmt.Errorf("buscar la última compra al proveedor: %w", err)
	}
	return fecha, nil
}

// UltimasCompras devuelve la fecha de la última compra sin anular a cada proveedor.
func (*Repositorio) UltimasCompras(ctx context.Context, q db.Ejecutor) (map[int64]string, error) {
	filas, err := q.QueryContext(ctx, `SELECT c.proveedor_id, MAX(c.fecha) FROM compra c
		WHERE NOT EXISTS (SELECT 1 FROM compra_anulacion a WHERE a.compra_id = c.id) GROUP BY c.proveedor_id`)
	if err != nil {
		return nil, fmt.Errorf("buscar las últimas compras: %w", err)
	}
	defer filas.Close()
	out := map[int64]string{}
	for filas.Next() {
		var (
			id    int64
			fecha string
		)
		if err := filas.Scan(&id, &fecha); err != nil {
			return nil, fmt.Errorf("leer una última compra: %w", err)
		}
		out[id] = fecha
	}
	return out, filas.Err()
}
