// Package sqlite implementa pos/servicio.Repositorio sobre SQLite (0006_ventas.sql).
// Las consultas corren sobre el db.Ejecutor pasado por el servicio.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

// Repositorio es el adaptador SQLite del módulo pos.
type Repositorio struct{}

var _ servicio.Repositorio = (*Repositorio)(nil)

// NuevoRepositorio arma el repositorio de ventas.
func NuevoRepositorio(*db.Base) *Repositorio { return &Repositorio{} }

func bit(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func entero(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}

func texto(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func enteroNulo(n sql.NullInt64) *int64 {
	if !n.Valid {
		return nil
	}
	v := n.Int64
	return &v
}

func textoNulo(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	v := s.String
	return &v
}

// DuenoConPIN devuelve el Dueño activo, sin baja y con PIN.
func (*Repositorio) DuenoConPIN(ctx context.Context, q db.Ejecutor) (int64, error) {
	id, err := usuarios.DuenoConPIN(ctx, q)
	if errors.Is(err, usuarios.ErrPINSinConfigurar) {
		return 0, dominio.ErrFaltaDueno
	}
	if err != nil {
		return 0, fmt.Errorf("buscar el Dueño: %w", err)
	}
	return id, nil
}

const columnasVenta = `id, numero_ticket, turno_id, usuario_id, dispositivo_id, cliente_id,
	fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos,
	estado, facturar_manual, motivo_cancelacion, created_at, nota, sena`

const columnasItem = `iv.id, iv.venta_id, iv.producto_id, iv.rubro_id, iv.oferta_id, iv.item_ajustado_id,
	iv.tipo, iv.descripcion, iv.cantidad_milesimas, iv.unidades_por_pack,
	iv.precio_unitario_centavos, iv.importe_centavos, iv.costo_unitario_centavos,
	iv.costo_estimado, iv.devuelto_milesimas, iv.created_at,
	EXISTS (SELECT 1 FROM item_venta aj WHERE aj.item_ajustado_id = iv.id AND aj.cantidad_milesimas > 0 AND aj.oferta_id IS NULL),
	COALESCE((SELECT r.nombre FROM rubro r WHERE r.id = iv.rubro_id), ''), iv.por_importe,
	COALESCE((SELECT o.tipo FROM oferta o WHERE o.id = iv.oferta_id), ''),
	CASE WHEN iv.tipo = 'AJUSTE' THEN COALESCE((SELECT o.precio_centavos FROM oferta o WHERE o.id = iv.oferta_id), 0) ELSE 0 END,
	CASE WHEN iv.tipo = 'AJUSTE' THEN COALESCE((SELECT CASE o.tipo WHEN 'CANTIDAD' THEN o.cantidad_minima * 1000 WHEN 'COMBO' THEN
		(SELECT oi.cantidad_milesimas FROM oferta_item oi JOIN item_venta l ON l.id = iv.item_ajustado_id
		 WHERE oi.oferta_id = o.id AND oi.producto_id = l.producto_id) END FROM oferta o WHERE o.id = iv.oferta_id), 0) ELSE 0 END,
	COALESCE((SELECT p.vence_el FROM producto p WHERE p.id = iv.producto_id), ''),
	COALESCE(iv.monto_minimo_centavos, 0), COALESCE(iv.monto_descuento_pb, 0), iv.en_pausa,
	COALESCE((SELECT group_concat(oferta_id) FROM (SELECT oferta_id FROM item_venta_monto
		WHERE item_venta_id = iv.id ORDER BY oferta_id)), '')`

type escaner interface {
	Scan(dest ...any) error
}

func escanearVenta(s escaner) (dominio.Venta, error) {
	var (
		v                     dominio.Venta
		cliente               sql.NullInt64
		fechaHora, creado     string
		bruto, ajustes, final int64
		estado                string
		facturarManual        int64
		motivo, nota, sena    sql.NullString
	)
	if err := s.Scan(&v.ID, &v.NumeroTicket, &v.TurnoID, &v.UsuarioID, &v.DispositivoID, &cliente,
		&fechaHora, &bruto, &ajustes, &final,
		&estado, &facturarManual, &motivo, &creado, &nota, &sena); err != nil {
		return dominio.Venta{}, err
	}
	var err error
	v.ClienteID = enteroNulo(cliente)
	if v.FechaHora, err = db.LeerFecha(fechaHora); err != nil {
		return dominio.Venta{}, fmt.Errorf("venta %d fecha_hora: %w", v.ID, err)
	}
	if v.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return dominio.Venta{}, fmt.Errorf("venta %d created_at: %w", v.ID, err)
	}
	v.TotalBrutoCentavos = dinero.Centavos(bruto)
	v.AjustesCentavos = dinero.Centavos(ajustes)
	v.TotalFinalCentavos = dinero.Centavos(final)
	v.Estado = dominio.EstadoVenta(estado)
	v.FacturarManual = facturarManual == 1
	v.MotivoCancelacion = textoNulo(motivo)
	v.Nota = textoNulo(nota)
	v.Sena = textoNulo(sena)
	v.Items = []dominio.ItemVenta{}
	return v, nil
}

func escanearItem(s escaner) (dominio.ItemVenta, error) {
	var (
		it                        dominio.ItemVenta
		prod, rubro, oferta, ajID sql.NullInt64
		tipo                      string
		cant, precio, imp, costo  int64
		costoEst, devuelto        int64
		porImporte, enPausa       int64
		creado, marcas            string
	)
	if err := s.Scan(&it.ID, &it.VentaID, &prod, &rubro, &oferta, &ajID,
		&tipo, &it.Descripcion, &cant, &it.UnidadesPorPack,
		&precio, &imp, &costo, &costoEst, &devuelto, &creado, &it.TieneAjuste, &it.RubroNombre, &porImporte, &it.OfertaTipo,
		&it.OfertaPrecioCentavos, &it.OfertaPideMilesimas, &it.VenceEl,
		&it.MontoMinimoCentavos, &it.MontoDescuentoPB, &enPausa, &marcas); err != nil {
		return dominio.ItemVenta{}, err
	}
	it.EnPausa, it.MontoOfertas = enPausa == 1, dominio.MarcasMonto(marcas)
	it.ProductoID = enteroNulo(prod)
	it.RubroID = enteroNulo(rubro)
	it.OfertaID = enteroNulo(oferta)
	it.ItemAjustadoID = enteroNulo(ajID)
	it.Tipo = dominio.TipoItem(tipo)
	it.CantidadMilesimas = dinero.Milesimas(cant)
	it.PrecioUnitarioCentavos = dinero.Centavos(precio)
	it.ImporteCentavos = dinero.Centavos(imp)
	it.CostoUnitarioCentavos = dinero.Centavos(costo)
	it.CostoEstimado, it.PorImporte = costoEst == 1, porImporte == 1
	it.DevueltoMilesimas = dinero.Milesimas(devuelto)
	var err error
	if it.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return dominio.ItemVenta{}, fmt.Errorf("ítem %d created_at: %w", it.ID, err)
	}
	return it, nil
}

func (r *Repositorio) leerVenta(ctx context.Context, q db.Ejecutor, query string, args ...any) (*dominio.Venta, error) {
	v, err := escanearVenta(q.QueryRowContext(ctx, query, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("leer venta: %w", err)
	}
	items, err := r.leerItemsActivos(ctx, q, v.ID)
	if err != nil {
		return nil, err
	}
	v.Items = items
	if len(v.Items) > 0 {
		ult := v.Items[len(v.Items)-1].ID
		v.UltimoItemID = &ult
	}
	return &v, nil
}

// LeerEnCurso devuelve el ticket EnCurso del dispositivo con sus ítems activos
// (cantidad_milesimas > 0) en orden de creación, o nil si no hay ninguno.
func (r *Repositorio) LeerEnCurso(ctx context.Context, q db.Ejecutor, dispositivoID int64) (*dominio.Venta, error) {
	return r.leerVenta(ctx, q,
		`SELECT `+columnasVenta+` FROM venta WHERE dispositivo_id = ? AND estado = 'EnCurso'`,
		dispositivoID)
}

// CelularDeVenta dice si la venta es de un celular y cómo se llama; false si la venta no existe.
func (*Repositorio) CelularDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (string, bool, error) {
	var dispositivo sql.NullInt64
	err := q.QueryRowContext(ctx, `SELECT dispositivo_id FROM venta WHERE id = ?`, ventaID).Scan(&dispositivo)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !dispositivo.Valid) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("leer el dispositivo de la venta %d: %w", ventaID, err)
	}
	return sesion.NombreDeCelular(ctx, q, dispositivo.Int64)
}

// LeerEsperandoPago devuelve la venta del dispositivo con un cobro abierto,
// o nil.
func (r *Repositorio) LeerEsperandoPago(ctx context.Context, q db.Ejecutor, dispositivoID int64) (*dominio.Venta, error) {
	return r.leerVenta(ctx, q,
		`SELECT `+columnasVenta+` FROM venta WHERE dispositivo_id = ? AND estado = 'EsperandoPago'`,
		dispositivoID)
}

// LeerPorID devuelve una venta del dispositivo por ID con sus ítems activos,
// o nil si no existe o pertenece a otro dispositivo.
func (r *Repositorio) LeerPorID(ctx context.Context, q db.Ejecutor, dispositivoID, ventaID int64) (*dominio.Venta, error) {
	return r.leerVenta(ctx, q,
		`SELECT `+columnasVenta+` FROM venta WHERE id = ? AND dispositivo_id = ?`,
		ventaID, dispositivoID)
}

// ListarPausadas devuelve las ventas Pausada del dispositivo ordenadas por
// fecha_hora DESC, id DESC con sus ítems activos cargados en batch.
func (r *Repositorio) ListarPausadas(ctx context.Context, q db.Ejecutor, dispositivoID int64) ([]dominio.Venta, error) {
	filas, err := q.QueryContext(ctx,
		`SELECT `+columnasVenta+` FROM venta
		WHERE dispositivo_id = ? AND estado = 'Pausada'
		ORDER BY fecha_hora DESC, id DESC`, dispositivoID)
	if err != nil {
		return nil, fmt.Errorf("listar ventas pausadas: %w", err)
	}
	ventas := []dominio.Venta{}
	porID := make(map[int64]int)
	for filas.Next() {
		v, err := escanearVenta(filas)
		if err != nil {
			filas.Close()
			return nil, fmt.Errorf("leer venta pausada: %w", err)
		}
		porID[v.ID] = len(ventas)
		ventas = append(ventas, v)
	}
	if err := filas.Err(); err != nil {
		filas.Close()
		return nil, fmt.Errorf("listar ventas pausadas: %w", err)
	}
	filas.Close()

	if len(ventas) == 0 {
		return ventas, nil
	}
	if err := r.cargarItemsPausadas(ctx, q, dispositivoID, ventas, porID); err != nil {
		return nil, err
	}
	return ventas, nil
}

func (*Repositorio) cargarItemsPausadas(ctx context.Context, q db.Ejecutor, dispositivoID int64, ventas []dominio.Venta, porID map[int64]int) error {
	filas, err := q.QueryContext(ctx, `SELECT `+columnasItem+`
		FROM item_venta iv
		JOIN venta v ON v.id = iv.venta_id
		WHERE v.dispositivo_id = ? AND v.estado = 'Pausada' AND (iv.cantidad_milesimas > 0 OR iv.en_pausa = 1)
		ORDER BY iv.venta_id, iv.id`, dispositivoID)
	if err != nil {
		return fmt.Errorf("leer ítems de ventas pausadas: %w", err)
	}
	defer filas.Close()

	for filas.Next() {
		it, err := escanearItem(filas)
		if err != nil {
			return fmt.Errorf("leer ítem de venta pausada: %w", err)
		}
		if idx, ok := porID[it.VentaID]; ok {
			ventas[idx].Items = append(ventas[idx].Items, it)
		}
	}
	if err := filas.Err(); err != nil {
		return fmt.Errorf("leer ítems de ventas pausadas: %w", err)
	}
	for i := range ventas {
		if len(ventas[i].Items) > 0 {
			ult := ventas[i].Items[len(ventas[i].Items)-1].ID
			ventas[i].UltimoItemID = &ult
		}
	}
	return nil
}

// ContarPausadas devuelve la cantidad de ventas Pausada del dispositivo.
func (*Repositorio) ContarPausadas(ctx context.Context, q db.Ejecutor, dispositivoID int64) (int, error) {
	var n int
	if err := q.QueryRowContext(ctx,
		`SELECT count(*) FROM venta WHERE dispositivo_id = ? AND estado = 'Pausada'`,
		dispositivoID).Scan(&n); err != nil {
		return 0, fmt.Errorf("contar ventas pausadas: %w", err)
	}
	return n, nil
}

// ListarClavesPausadas devuelve las ventas en espera de todos los dispositivos, por id.
func (*Repositorio) ListarClavesPausadas(ctx context.Context, q db.Ejecutor) ([]servicio.ClaveVenta, error) {
	filas, err := q.QueryContext(ctx, `SELECT id, dispositivo_id FROM venta WHERE estado = 'Pausada' ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("listar ventas en espera: %w", err)
	}
	defer filas.Close()
	var out []servicio.ClaveVenta
	for filas.Next() {
		var c servicio.ClaveVenta
		if err := filas.Scan(&c.VentaID, &c.DispositivoID); err != nil {
			return nil, fmt.Errorf("leer venta en espera: %w", err)
		}
		out = append(out, c)
	}
	return out, filas.Err()
}

func (*Repositorio) leerItemsActivos(ctx context.Context, q db.Ejecutor, ventaID int64) ([]dominio.ItemVenta, error) {
	filas, err := q.QueryContext(ctx, `SELECT `+columnasItem+`
		FROM item_venta iv
		WHERE iv.venta_id = ? AND (iv.cantidad_milesimas > 0 OR iv.en_pausa = 1 AND
			(SELECT v.estado FROM venta v WHERE v.id = iv.venta_id) IN ('EnCurso', 'Pausada'))
		ORDER BY iv.id`, ventaID)
	if err != nil {
		return nil, fmt.Errorf("leer ítems de venta %d: %w", ventaID, err)
	}
	defer filas.Close()

	items := []dominio.ItemVenta{}
	for filas.Next() {
		it, err := escanearItem(filas)
		if err != nil {
			return nil, fmt.Errorf("leer ítem de venta %d: %w", ventaID, err)
		}
		items = append(items, it)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("leer ítems de venta %d: %w", ventaID, err)
	}
	return items, nil
}

// SiguienteNumeroTicket devuelve el próximo número de ticket correlativo.
func (*Repositorio) SiguienteNumeroTicket(ctx context.Context, q db.Ejecutor) (int64, error) {
	var siguiente int64
	if err := q.QueryRowContext(ctx, "SELECT COALESCE(MAX(numero_ticket), 0) + 1 FROM venta").Scan(&siguiente); err != nil {
		return 0, fmt.Errorf("calcular número de ticket: %w", err)
	}
	return siguiente, nil
}

// InsertarVenta guarda una venta nueva y devuelve su id.
func (*Repositorio) InsertarVenta(ctx context.Context, tx db.Ejecutor, v dominio.Venta) (int64, error) {
	res, err := tx.ExecContext(ctx, `INSERT INTO venta
		(numero_ticket, turno_id, usuario_id, dispositivo_id, cliente_id, fecha_hora,
		 total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, motivo_cancelacion, created_at, nota, sena)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		v.NumeroTicket, v.TurnoID, v.UsuarioID, v.DispositivoID, entero(v.ClienteID), db.Fecha(v.FechaHora),
		int64(v.TotalBrutoCentavos), int64(v.AjustesCentavos), int64(v.TotalFinalCentavos),
		string(v.Estado), bit(v.FacturarManual), texto(v.MotivoCancelacion), db.Fecha(v.CreatedAt), texto(v.Nota), texto(v.Sena))
	if err != nil {
		return 0, fmt.Errorf("guardar venta: %w", err)
	}
	return res.LastInsertId()
}

func exigirUnaFila(res sql.Result, err error, contexto string, noEncontrada error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", contexto, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", contexto, err)
	}
	if n != 1 {
		return noEncontrada
	}
	return nil
}

// ActualizarTotalesVenta actualiza los importes de una venta EnCurso.
func (*Repositorio) ActualizarTotalesVenta(ctx context.Context, tx db.Ejecutor, v dominio.Venta) error {
	res, err := tx.ExecContext(ctx, `UPDATE venta
		SET total_bruto_centavos = ?, ajustes_centavos = ?, total_final_centavos = ?
		WHERE id = ? AND estado = 'EnCurso'`,
		int64(v.TotalBrutoCentavos), int64(v.AjustesCentavos), int64(v.TotalFinalCentavos), v.ID)
	return exigirUnaFila(res, err, fmt.Sprintf("actualizar totales de venta %d", v.ID), dominio.ErrTransicionInvalida)
}

// ActualizarTotalesEnCobro actualiza los importes de una venta EsperandoPago al
// confirmar un cobro integrado con recargo por cuotas (RF-53, RN-08).
func (*Repositorio) ActualizarTotalesEnCobro(ctx context.Context, tx db.Ejecutor, v dominio.Venta) error {
	res, err := tx.ExecContext(ctx, `UPDATE venta
		SET total_bruto_centavos = ?, ajustes_centavos = ?, total_final_centavos = ?
		WHERE id = ? AND estado = 'EsperandoPago'`,
		int64(v.TotalBrutoCentavos), int64(v.AjustesCentavos), int64(v.TotalFinalCentavos), v.ID)
	return exigirUnaFila(res, err, fmt.Sprintf("actualizar totales en cobro de venta %d", v.ID), dominio.ErrTransicionInvalida)
}

// ActualizarEstadoVenta persiste una transición de estado de venta verificando
// concurrencia optimista sobre el estado esperado (7.4, RNF-14).
func (*Repositorio) ActualizarEstadoVenta(ctx context.Context, tx db.Ejecutor, v dominio.Venta, estadoEsperado dominio.EstadoVenta) error {
	res, err := tx.ExecContext(ctx, `UPDATE venta
		SET estado = ?, fecha_hora = ?, motivo_cancelacion = ?
		WHERE id = ? AND estado = ?`,
		string(v.Estado), db.Fecha(v.FechaHora), texto(v.MotivoCancelacion),
		v.ID, string(estadoEsperado))
	return exigirUnaFila(res, err, fmt.Sprintf("actualizar estado de venta %d", v.ID), dominio.ErrTransicionInvalida)
}

// ActualizarNotaVenta guarda o borra la nota solo si la venta está EnCurso (11.1).
func (*Repositorio) ActualizarNotaVenta(ctx context.Context, tx db.Ejecutor, ventaID int64, nota *string) error {
	res, err := tx.ExecContext(ctx, `UPDATE venta SET nota = ? WHERE id = ? AND estado = 'EnCurso'`, texto(nota), ventaID)
	return exigirUnaFila(res, err, fmt.Sprintf("actualizar nota de venta %d", ventaID), dominio.ErrTransicionInvalida)
}

// ActualizarSenaVenta guarda o borra la seña de un ticket abierto o en espera (RF-02).
func (*Repositorio) ActualizarSenaVenta(ctx context.Context, tx db.Ejecutor, ventaID int64, sena *string) error {
	res, err := tx.ExecContext(ctx, `UPDATE venta SET sena = ? WHERE id = ? AND estado IN ('EnCurso', 'Pausada')`, texto(sena), ventaID)
	return exigirUnaFila(res, err, fmt.Sprintf("actualizar seña de venta %d", ventaID), dominio.ErrTransicionInvalida)
}

// ActualizarClienteVenta asigna o quita cliente_id solo si la venta está EnCurso (7.4, RNF-14).
func (*Repositorio) ActualizarClienteVenta(ctx context.Context, tx db.Ejecutor, ventaID int64, clienteID *int64) error {
	res, err := tx.ExecContext(ctx, `UPDATE venta
		SET cliente_id = ?
		WHERE id = ? AND estado = 'EnCurso'`,
		entero(clienteID), ventaID)
	return exigirUnaFila(res, err, fmt.Sprintf("actualizar cliente de venta %d", ventaID), dominio.ErrTransicionInvalida)
}

// ActualizarFacturaVenta enciende o apaga facturar_manual solo si la venta está EnCurso (tecla C, RF-10).
func (*Repositorio) ActualizarFacturaVenta(ctx context.Context, tx db.Ejecutor, ventaID int64, facturar bool) error {
	res, err := tx.ExecContext(ctx, `UPDATE venta SET facturar_manual = ? WHERE id = ? AND estado = 'EnCurso'`,
		bit(facturar), ventaID)
	return exigirUnaFila(res, err, fmt.Sprintf("actualizar marca de factura de venta %d", ventaID), dominio.ErrFacturaTrasCobro)
}

// ActualizarClienteVentaEsperando asigna o quita cliente_id de una venta EsperandoPago con una
// parte ya cobrada, para cerrar el resto con Fiado (T-PC2-07, Nota 3).
func (*Repositorio) ActualizarClienteVentaEsperando(ctx context.Context, tx db.Ejecutor, ventaID int64, clienteID *int64) error {
	res, err := tx.ExecContext(ctx, `UPDATE venta
		SET cliente_id = ?
		WHERE id = ? AND estado = 'EsperandoPago'`,
		entero(clienteID), ventaID)
	return exigirUnaFila(res, err, fmt.Sprintf("actualizar cliente de venta %d", ventaID), dominio.ErrTransicionInvalida)
}

// InsertarItem guarda una línea nueva de item_venta y devuelve su id.
func (*Repositorio) InsertarItem(ctx context.Context, tx db.Ejecutor, item dominio.ItemVenta) (int64, error) {
	res, err := tx.ExecContext(ctx, `INSERT INTO item_venta
		(venta_id, producto_id, rubro_id, oferta_id, item_ajustado_id, tipo, descripcion,
		 cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
		 costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at, por_importe,
		 monto_minimo_centavos, monto_descuento_pb, en_pausa)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, 0), NULLIF(?, 0), ?)`,
		item.VentaID, entero(item.ProductoID), entero(item.RubroID), entero(item.OfertaID), entero(item.ItemAjustadoID),
		string(item.Tipo), item.Descripcion, int64(item.CantidadMilesimas), item.UnidadesPorPack,
		int64(item.PrecioUnitarioCentavos), int64(item.ImporteCentavos), int64(item.CostoUnitarioCentavos),
		bit(item.CostoEstimado), int64(item.DevueltoMilesimas), db.Fecha(item.CreatedAt), bit(item.PorImporte),
		int64(item.MontoMinimoCentavos), int64(item.MontoDescuentoPB), bit(item.EnPausa))
	if err != nil {
		return 0, fmt.Errorf("guardar ítem de venta %d: %w", item.VentaID, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	for _, ofertaID := range item.MontoOfertas.IDs() {
		// Al copiar un ticket, la oferta de la marca puede ya no ser por monto: el renglón queda sin ella.
		if _, err := tx.ExecContext(ctx, `INSERT INTO item_venta_monto (item_venta_id, oferta_id, created_at)
			SELECT ?, ?, ? WHERE EXISTS (SELECT 1 FROM oferta WHERE id = ? AND tipo = 'MONTO')`,
			id, ofertaID, db.Fecha(item.CreatedAt), ofertaID); err != nil {
			return 0, fmt.Errorf("marcar ítem %d en la oferta %d: %w", id, ofertaID, err)
		}
	}
	return id, nil
}

// AjustesMontoAnulados son los AJUSTE del descuento por monto que la venta tuvo y hoy están en 0.
func (r *Repositorio) AjustesMontoAnulados(ctx context.Context, q db.Ejecutor, ventaID int64) ([]dominio.ItemVenta, error) {
	return leerAjustes(ctx, q, `iv.tipo = 'AJUSTE' AND iv.cantidad_milesimas = 0 AND iv.monto_minimo_centavos IS NOT NULL`, ventaID)
}

// DescuentosEnPausa son los descuentos a mano en pausa de la venta, en cualquier estado.
func (r *Repositorio) DescuentosEnPausa(ctx context.Context, q db.Ejecutor, ventaID int64) ([]dominio.ItemVenta, error) {
	return leerAjustes(ctx, q, `iv.en_pausa = 1`, ventaID)
}

// HuboDescuentoPorMonto dice si algún renglón quedó marcado para una oferta por monto.
func (r *Repositorio) HuboDescuentoPorMonto(ctx context.Context, q db.Ejecutor) (bool, error) {
	var hubo bool
	err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM item_venta_monto)`).Scan(&hubo)
	return hubo, err
}

func leerAjustes(ctx context.Context, q db.Ejecutor, cuales string, ventaID int64) ([]dominio.ItemVenta, error) {
	filas, err := q.QueryContext(ctx, `SELECT `+columnasItem+` FROM item_venta iv
		WHERE iv.venta_id = ? AND `+cuales+` ORDER BY iv.id`, ventaID)
	if err != nil {
		return nil, fmt.Errorf("leer ajustes de venta %d: %w", ventaID, err)
	}
	defer filas.Close()
	var out []dominio.ItemVenta
	for filas.Next() {
		it, err := escanearItem(filas)
		if err != nil {
			return nil, fmt.Errorf("leer ajuste de venta %d: %w", ventaID, err)
		}
		out = append(out, it)
	}
	return out, filas.Err()
}

// ActualizarCantidadItem actualiza cantidad e importe de una línea de venta EnCurso.
func (*Repositorio) ActualizarCantidadItem(ctx context.Context, tx db.Ejecutor, item dominio.ItemVenta) error {
	res, err := tx.ExecContext(ctx, `UPDATE item_venta
		SET cantidad_milesimas = ?, importe_centavos = ?, en_pausa = ?
		WHERE id = ? AND venta_id = ?
		  AND EXISTS (SELECT 1 FROM venta v WHERE v.id = item_venta.venta_id AND v.estado = 'EnCurso')`,
		int64(item.CantidadMilesimas), int64(item.ImporteCentavos), bit(item.EnPausa), item.ID, item.VentaID)
	return exigirUnaFila(res, err, fmt.Sprintf("actualizar ítem %d", item.ID), dominio.ErrNoExiste)
}

// LeerReceptorVenta lee el receptor y el tope congelado de la venta (T-PC3-05, dec. 9 y 12).
func (*Repositorio) LeerReceptorVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (servicio.ReceptorGuardado, error) {
	var tipo, cond, tope sql.NullInt64
	var nro sql.NullString
	err := q.QueryRowContext(ctx, `SELECT receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva, receptor_tope_centavos
		FROM venta WHERE id = ?`, ventaID).Scan(&tipo, &nro, &cond, &tope)
	if err != nil {
		return servicio.ReceptorGuardado{}, fmt.Errorf("leer receptor de venta %d: %w", ventaID, err)
	}
	var g servicio.ReceptorGuardado
	if tipo.Valid && nro.Valid && cond.Valid {
		g.Receptor = &servicio.ReceptorPedido{DocTipo: int(tipo.Int64), DocNro: nro.String, CondicionIVA: int(cond.Int64)}
	}
	if tope.Valid {
		g.Tope = &tope.Int64
	}
	return g, nil
}

// GuardarReceptorVenta congela el tope (solo si todavía no está) y escribe el receptor (nil lo borra). Los triggers
// de la 0021 hacen cumplir cuándo se puede cambiar.
func (*Repositorio) GuardarReceptorVenta(ctx context.Context, tx db.Ejecutor, ventaID int64, escribirReceptor bool, r *servicio.ReceptorPedido, tope *int64) error {
	if tope != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE venta SET receptor_tope_centavos = ? WHERE id = ? AND receptor_tope_centavos IS NULL`,
			*tope, ventaID); err != nil {
			return fmt.Errorf("congelar tope de venta %d: %w", ventaID, err)
		}
	}
	if !escribirReceptor {
		return nil
	}
	var tipo, cond, nro any
	if r != nil {
		tipo, nro, cond = r.DocTipo, r.DocNro, r.CondicionIVA
	}
	if _, err := tx.ExecContext(ctx, `UPDATE venta SET receptor_doc_tipo = ?, receptor_doc_nro = ?, receptor_condicion_iva = ? WHERE id = ?`,
		tipo, nro, cond, ventaID); err != nil {
		return fmt.Errorf("guardar receptor de venta %d: %w", ventaID, err)
	}
	return nil
}

// ListarCuentasCobroActivas devuelve id y CUIT de las cuentas de cobro activas (T-PC3-05, aptitud de rubros).
func (*Repositorio) ListarCuentasCobroActivas(ctx context.Context, q db.Ejecutor) ([]dominio.CuentaCobro, error) {
	filas, err := q.QueryContext(ctx, `SELECT id, cuit FROM cuenta_cobro WHERE activo = 1 ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("listar cuentas de cobro activas: %w", err)
	}
	defer filas.Close()
	var out []dominio.CuentaCobro
	for filas.Next() {
		c := dominio.CuentaCobro{Activo: true}
		if err := filas.Scan(&c.ID, &c.CUIT); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, filas.Err()
}

// LeerDocumentoCliente devuelve el doc_nro del cliente, vacío si no tiene (T-PC3-05, precarga del receptor).
func (*Repositorio) LeerDocumentoCliente(ctx context.Context, q db.Ejecutor, clienteID int64) (string, error) {
	var nro sql.NullString
	if err := q.QueryRowContext(ctx, `SELECT doc_nro FROM cliente WHERE id = ?`, clienteID).Scan(&nro); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("leer documento del cliente %d: %w", clienteID, err)
	}
	return nro.String, nil
}
