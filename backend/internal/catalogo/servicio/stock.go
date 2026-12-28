package servicio

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/solicitud"
)

// Stock opcional (RF-19, RN-05, T-PC6-04). El saldo vive en producto.stock_milesimas y solo lo mueve un movimiento
// de movimiento_stock (de solo agregado); nada de esto bloquea una venta, una devolución ni una compra.

// ControlStock es lo que hace falta para decidir y encadenar un movimiento de un producto.
type ControlStock struct {
	Activo         bool
	Tipo           dominio.Tipo
	Marca          bool
	MarcaCategoria bool
	Saldo          dinero.Milesimas
}

// ConStockGlobal fija cómo se lee el interruptor stock_control_global en cada movimiento y lectura (sin reinicio).
// Sin función, el control global está apagado. Se llama al armar.
func (s *Servicio) ConStockGlobal(f func() bool) { s.stockGlobalFn.Store(&f) }

// StockGlobal dice si el interruptor global del control de stock está prendido.
func (s *Servicio) StockGlobal() bool {
	if f := s.stockGlobalFn.Load(); f != nil && *f != nil {
		return (*f)()
	}
	return false
}

// completarStock calcula si el control del producto es efectivo; el saldo se informa solo en ese caso.
func (s *Servicio) completarStock(p dominio.Producto) dominio.Producto {
	p.ControlaStockEfectivo = dominio.ControlaStockEfectivo(s.StockGlobal(), p.ControlaStock, p.CategoriaControlaStock && !p.StockExcluido, p.Tipo)
	return p
}

// resolverMarca decide el valor de controla_stock de un producto o categoría: nil o igual al actual lo conserva; un
// valor distinto lo cambia solo el Dueño verificado (sin PIN). Sin operador en el contexto (workers, importador) pasa.
func resolverMarca(ctx context.Context, actual bool, pedido *bool) (bool, error) {
	if pedido == nil || *pedido == actual {
		return actual, nil
	}
	if op, ok := operador.De(ctx); ok {
		if op.Rol != operador.RolDueno {
			return actual, dominio.ErrControlStockSoloDueno
		}
		if !op.DuenoVerificado {
			return actual, dominio.ErrControlStockSinVerificar
		}
	}
	return *pedido, nil
}

// LineaMovimientoStock es una línea de venta, devolución o compra que mueve stock de un producto.
type LineaMovimientoStock struct {
	ProductoID  int64
	ItemVentaID int64
	// Delta es negativo al vender y positivo al devolver o comprar.
	Delta dinero.Milesimas
}

// quienMueve es el usuario y el dispositivo que quedan en el movimiento: el operador (o el Dueño si no hay) y la
// sesión (nil si no hay). No falla por falta de sesión ni de Dueño: un movimiento nunca frena una operación; sin
// usuario a quien atribuirlo (ok=false), las líneas se saltean con un aviso.
func (s *Servicio) quienMueve(ctx context.Context, tx db.Ejecutor) (a Actor, ok bool, err error) {
	if d, hay := sesion.DispositivoDe(ctx); hay {
		a.DispositivoID = d.ID
	}
	if a.UsuarioID = operador.ID(ctx, 0); a.UsuarioID != 0 {
		return a, true, nil
	}
	u, _, err := s.repo.Dueno(ctx, tx)
	if errors.Is(err, ErrSinDueno) {
		slog.Warn("stock: no hay usuario a quien atribuir el movimiento; se saltea")
		return a, false, nil
	}
	if err != nil {
		return a, false, fmt.Errorf("stock: usuario del movimiento: %w", err)
	}
	a.UsuarioID = u
	return a, true, nil
}

// mover inserta un movimiento (el saldo anterior es el vigente, que el trigger de la base verifica). Si el saldo
// nuevo no se puede calcular o sale del tope de la base, la línea se saltea con un aviso (nunca aborta).
func (s *Servicio) mover(ctx context.Context, tx db.Ejecutor, quien Actor, tipo string, ctl ControlStock,
	m dominio.MovimientoStock) error {
	if m.DeltaMilesimas == 0 {
		return nil
	}
	nuevo, ok := dominio.NuevoSaldo(ctl.Saldo, m.DeltaMilesimas)
	if !ok {
		slog.Warn("stock: la línea sale del tope y se saltea", "tipo", tipo, "producto_id", m.ProductoID,
			"saldo_milesimas", int64(ctl.Saldo), "delta_milesimas", int64(m.DeltaMilesimas))
		return nil
	}
	m.Tipo, m.StockAnteriorMilesimas, m.StockNuevoMilesimas = tipo, ctl.Saldo, nuevo
	m.UsuarioID = quien.UsuarioID
	if quien.DispositivoID != 0 {
		d := quien.DispositivoID
		m.DispositivoID = &d
	}
	m.CreatedAt = s.ahora()
	if _, err := s.repo.InsertarMovimientoStock(ctx, tx, m); err != nil {
		return fmt.Errorf("stock: insertar movimiento: %w", err)
	}
	return nil
}

// leerControl lee el control del producto; ok=false si no existe (la línea se saltea).
func (s *Servicio) leerControl(ctx context.Context, tx db.Ejecutor, productoID int64) (ControlStock, bool, error) {
	ctl, err := s.repo.LeerControlStock(ctx, tx, productoID)
	if errors.Is(err, dominio.ErrNoExiste) {
		slog.Warn("stock: producto inexistente, se saltea", "producto_id", productoID)
		return ctl, false, nil
	}
	return ctl, err == nil, err
}

// MoverStockTx descuenta la venta: un movimiento VENTA por línea (idempotente por ítem), solo de los productos con
// control efectivo, dentro de la transacción de quien llama. Nunca falla por stock.
func (s *Servicio) MoverStockTx(ctx context.Context, tx db.Ejecutor, lineas []LineaMovimientoStock) error {
	if !s.StockGlobal() || len(lineas) == 0 {
		return nil
	}
	var (
		quien    Actor
		resuelto bool
	)
	for _, l := range lineas {
		ya, err := s.repo.ExisteMovimientoVenta(ctx, tx, l.ItemVentaID)
		if err != nil {
			return err
		}
		if ya {
			continue
		}
		ctl, ok, err := s.leerControl(ctx, tx, l.ProductoID)
		if err != nil {
			return err
		}
		if !ok || !dominio.ControlaStockEfectivo(true, ctl.Marca, ctl.MarcaCategoria, ctl.Tipo) {
			continue
		}
		if !resuelto {
			var hay bool
			if quien, hay, err = s.quienMueve(ctx, tx); err != nil || !hay {
				return err
			}
			resuelto = true
		}
		item := l.ItemVentaID
		if err := s.mover(ctx, tx, quien, dominio.MovStockVenta, ctl,
			dominio.MovimientoStock{ProductoID: l.ProductoID, ItemVentaID: &item, DeltaMilesimas: l.Delta}); err != nil {
			return err
		}
	}
	return nil
}

// ReponerDevolucionTx repone lo devuelto: un movimiento DEVOLUCION por ítem (idempotente por devolución e ítem),
// solo si ese ítem tuvo su movimiento VENTA, aunque hoy el control esté apagado. Nunca falla por stock.
func (s *Servicio) ReponerDevolucionTx(ctx context.Context, tx db.Ejecutor, devolucionID int64, lineas []LineaMovimientoStock) error {
	var (
		quien    Actor
		resuelto bool
	)
	for _, l := range lineas {
		hubo, err := s.repo.ExisteMovimientoVenta(ctx, tx, l.ItemVentaID)
		if err != nil {
			return err
		}
		if !hubo {
			continue
		}
		ya, err := s.repo.ExisteMovimientoDevolucion(ctx, tx, devolucionID, l.ItemVentaID)
		if err != nil {
			return err
		}
		if ya {
			continue
		}
		ctl, ok, err := s.leerControl(ctx, tx, l.ProductoID)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		if !resuelto {
			var hay bool
			if quien, hay, err = s.quienMueve(ctx, tx); err != nil || !hay {
				return err
			}
			resuelto = true
		}
		item, dev := l.ItemVentaID, devolucionID
		if err := s.mover(ctx, tx, quien, dominio.MovStockDevolucion, ctl,
			dominio.MovimientoStock{ProductoID: l.ProductoID, ItemVentaID: &item, DevolucionID: &dev, DeltaMilesimas: l.Delta}); err != nil {
			return err
		}
	}
	return nil
}

// sumarCompraStockTx suma lo comprado: un movimiento COMPRA por producto (las líneas repetidas se juntan), solo con
// control efectivo. La cantidad ya viene en unidades (packs × unidades por pack): no se multiplica de nuevo.
func (s *Servicio) sumarCompraStockTx(ctx context.Context, tx db.Ejecutor, quien Actor, compraID int64, items []dominio.ItemCompra) error {
	if !s.StockGlobal() {
		return nil
	}
	var orden []int64
	total := map[int64]dinero.Milesimas{}
	descartado := map[int64]bool{}
	for _, it := range items {
		if _, ok := total[it.ProductoID]; !ok {
			orden = append(orden, it.ProductoID)
		}
		if descartado[it.ProductoID] {
			continue
		}
		suma, ok := dominio.NuevoSaldo(total[it.ProductoID], it.Cantidad)
		if !ok {
			// El producto entero se saltea (nunca se suma una compra a medias).
			slog.Warn("stock: la compra de un producto sale del tope y se saltea", "producto_id", it.ProductoID)
			descartado[it.ProductoID] = true
			continue
		}
		total[it.ProductoID] = suma
	}
	for _, id := range orden {
		if descartado[id] {
			continue
		}
		ya, err := s.repo.ExisteMovimientoCompra(ctx, tx, compraID, id)
		if err != nil {
			return err
		}
		if ya {
			continue
		}
		ctl, ok, err := s.leerControl(ctx, tx, id)
		if err != nil {
			return err
		}
		if !ok || !dominio.ControlaStockEfectivo(true, ctl.Marca, ctl.MarcaCategoria, ctl.Tipo) {
			continue
		}
		c := compraID
		if err := s.mover(ctx, tx, quien, dominio.MovStockCompra, ctl,
			dominio.MovimientoStock{ProductoID: id, CompraID: &c, DeltaMilesimas: total[id]}); err != nil {
			return err
		}
	}
	return nil
}

// DescontarMermaTx baja lo que se dio de baja por merma o consumo interno (RF-51), dentro de la transacción de quien
// llama: un AJUSTE con el motivo dado, solo con control efectivo. La clave «merma:<id>» impide descontarla dos veces.
func (s *Servicio) DescontarMermaTx(ctx context.Context, tx db.Ejecutor, mermaID, productoID int64, motivo string, cantidad dinero.Milesimas) error {
	if !s.StockGlobal() {
		return nil
	}
	ctl, ok, err := s.leerControl(ctx, tx, productoID)
	if err != nil || !ok || !dominio.ControlaStockEfectivo(true, ctl.Marca, ctl.MarcaCategoria, ctl.Tipo) {
		return err
	}
	quien, hay, err := s.quienMueve(ctx, tx)
	if err != nil || !hay {
		return err
	}
	return s.mover(ctx, tx, quien, dominio.MovStockAjuste, ctl, dominio.MovimientoStock{
		ProductoID: productoID, DeltaMilesimas: -cantidad,
		Motivo: motivo, ClaveSolicitud: fmt.Sprintf("merma:%d", mermaID),
	})
}

// PedidoAjusteStock es la corrección manual del stock de un producto (solo el Dueño verificado).
type PedidoAjusteStock struct {
	ClaveSolicitud         string
	StockAnteriorMilesimas dinero.Milesimas
	StockNuevoMilesimas    dinero.Milesimas
	Motivo                 string
}

// detalleAjusteStock es el detalle_json de AJUSTE_STOCK; los números exactos quedan en el movimiento.
type detalleAjusteStock struct {
	ProductoID   int64  `json:"producto_id"`
	Nombre       string `json:"nombre"`
	MovimientoID int64  `json:"movimiento_id"`
	Antes        string `json:"antes"`
	Despues      string `json:"despues"`
	Motivo       string `json:"motivo"`
}

// AjustarStock corrige el saldo con un movimiento AJUSTE (usuario, dispositivo, motivo, anterior y nuevo quedan en
// el registro) y lo deja en LOG_AUDITORIA, sin PIN (RN-21, propuesta 0133). nuevo es false si la clave ya se había
// usado con los mismos datos (devuelve el primero, sin auditar de nuevo).
func (s *Servicio) AjustarStock(ctx context.Context, productoID int64, p PedidoAjusteStock) (m dominio.MovimientoStock, nuevo bool, err error) {
	if op, ok := operador.De(ctx); !ok || op.Rol != operador.RolDueno || !op.DuenoVerificado {
		return m, false, dominio.ErrDuenoSinVerificar
	}
	p.Motivo = strings.TrimSpace(p.Motivo)
	if p.ClaveSolicitud == "" {
		return m, false, dominio.DatosInvalidos("Falta la clave de la solicitud.")
	}
	// Las claves con «:» las pone el sistema (merma, stock inicial, compra anulada) y dicen qué AJUSTE es (ADR 0071,
	// punto 17): una de afuera haría pasar el ajuste a mano por otra cosa.
	if !solicitud.ClaveValida(p.ClaveSolicitud) || strings.Contains(p.ClaveSolicitud, ":") {
		return m, false, dominio.DatosInvalidos("La clave de la solicitud no es válida.")
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		quien, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		previo, ok, err := s.repo.LeerAjusteStock(ctx, tx, p.ClaveSolicitud)
		if err != nil {
			return err
		}
		if ok {
			if previo.ProductoID != productoID || previo.StockAnteriorMilesimas != p.StockAnteriorMilesimas ||
				previo.StockNuevoMilesimas != p.StockNuevoMilesimas || previo.Motivo != p.Motivo {
				return dominio.ErrSolicitudRepetida
			}
			m = previo
			return nil
		}
		ctl, err := s.repo.LeerControlStock(ctx, tx, productoID)
		if err != nil {
			return err
		}
		switch {
		case !ctl.Activo:
			return dominio.ErrProductoDeBaja
		case !dominio.ControlaStockEfectivo(s.StockGlobal(), ctl.Marca, ctl.MarcaCategoria, ctl.Tipo):
			return dominio.ErrStockNoControlado
		case ctl.Saldo != p.StockAnteriorMilesimas:
			return dominio.ErrStockCambio
		}
		if err := dominio.ValidarAjusteStock(ctl.Saldo, p.StockNuevoMilesimas, p.Motivo); err != nil {
			return err
		}
		disp := quien.DispositivoID
		m = dominio.MovimientoStock{
			ProductoID: productoID, Tipo: dominio.MovStockAjuste,
			DeltaMilesimas:         p.StockNuevoMilesimas - ctl.Saldo,
			StockAnteriorMilesimas: ctl.Saldo, StockNuevoMilesimas: p.StockNuevoMilesimas,
			UsuarioID: quien.UsuarioID, DispositivoID: &disp,
			Motivo: p.Motivo, ClaveSolicitud: p.ClaveSolicitud, CreatedAt: s.ahora(),
		}
		if m.ID, err = s.repo.InsertarMovimientoStock(ctx, tx, m); err != nil {
			return err
		}
		prod, err := s.repo.LeerProducto(ctx, tx, productoID)
		if err != nil {
			return err
		}
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: quien.UsuarioID, DispositivoID: quien.DispositivoID,
			Accion: AccionAjusteStock, Entidad: entidadProducto, EntidadID: &productoID,
			Detalle: detalleAjusteStock{ProductoID: productoID, Nombre: prod.Nombre, MovimientoID: m.ID,
				Antes: dominio.TextoStock(prod.Tipo, ctl.Saldo), Despues: dominio.TextoStock(prod.Tipo, m.StockNuevoMilesimas),
				Motivo: m.Motivo}}); err != nil {
			return err
		}
		nuevo = true
		return nil
	})
	if err != nil {
		return dominio.MovimientoStock{}, false, fmt.Errorf("ajustar stock del producto %d: %w", productoID, err)
	}
	return m, nuevo, nil
}
