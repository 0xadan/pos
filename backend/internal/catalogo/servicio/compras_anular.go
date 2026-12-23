package servicio

import (
	"context"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// detalleCompraAnulada es el detalle_json de COMPRA_ANULADA.
type detalleCompraAnulada struct {
	ProveedorID   int64           `json:"proveedor_id"`
	TotalCentavos dinero.Centavos `json:"total_centavos"`
	Costos        int             `json:"costos_repuestos"`
	PagoAnulado   bool            `json:"pago_anulado"`
}

// AnularCompra anula una compra mal cargada (RF-65, propuesta 0067), todo en una transacción:
//   - la compra queda guardada y marcada: deja de contar en totales, pedidos y «Lo que le comprás»;
//   - el costo vuelve al que tendría sin esta compra: si después hubo otra compra o un cambio a mano, queda
//     ese; pasa por cambiarPreciosTx, así que propaga al grupo y deja historial;
//   - el stock que sumó se descuenta con un AJUSTE;
//   - su pago de la agenda, si sigue pendiente, se anula. Uno ya pagado no se toca.
//
// Los precios de venta no se tocan.
func (s *Servicio) AnularCompra(ctx context.Context, id int64) (dominio.Compra, error) {
	var c dominio.Compra
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		quien, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		c, err = s.repo.LeerCompra(ctx, tx, id)
		if err != nil {
			return err
		}
		if c.Anulada {
			return dominio.ErrCompraAnulada
		}
		ahora := s.ahora()
		if err := s.repo.InsertarAnulacionCompra(ctx, tx, id, quien.UsuarioID, ahora); err != nil {
			return err
		}
		det := detalleCompraAnulada{ProveedorID: c.ProveedorID, TotalCentavos: c.TotalCentavos}
		if det.PagoAnulado, err = s.repo.AnularPagoDeCompra(ctx, tx, id, quien.UsuarioID, ahora); err != nil {
			return err
		}
		// Se leen todos los costos antes de reponer: dos productos de un mismo grupo comparten el costo.
		previos := make([]*dinero.Centavos, len(c.Items))
		for i, it := range c.Items {
			if previos[i], err = s.repo.CostoPrevioACompra(ctx, tx, it.ProductoID, c.CreatedAt); err != nil {
				return err
			}
		}
		lote := fmt.Sprintf("compra-%d-anulada", id)
		for i, it := range c.Items {
			if previos[i] != nil {
				_, n, err := s.cambiarPreciosContandoTx(ctx, tx, it.ProductoID,
					dominio.PreciosACambiar{CostoCentavos: previos[i]}, dominio.OrigenCompra, lote)
				if err != nil {
					return err
				}
				det.Costos += n
			}
			if err := s.descontarCompraStockTx(ctx, tx, quien, id, it); err != nil {
				return err
			}
		}
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: quien.UsuarioID, DispositivoID: quien.DispositivoID,
			Accion: AccionCompraAnulada, Entidad: "compra", EntidadID: &id, Detalle: det}); err != nil {
			return err
		}
		c, err = s.repo.LeerCompra(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.Compra{}, fmt.Errorf("anular la compra %d: %w", id, err)
	}
	return c, nil
}

// descontarCompraStockTx saca lo que la compra había sumado, solo si lo sumó (aunque hoy el control esté apagado).
func (s *Servicio) descontarCompraStockTx(ctx context.Context, tx db.Ejecutor, quien Actor, compraID int64, it dominio.ItemCompra) error {
	hubo, err := s.repo.ExisteMovimientoCompra(ctx, tx, compraID, it.ProductoID)
	if err != nil || !hubo {
		return err
	}
	ctl, ok, err := s.leerControl(ctx, tx, it.ProductoID)
	if err != nil || !ok {
		return err
	}
	return s.mover(ctx, tx, quien, dominio.MovStockAjuste, ctl, dominio.MovimientoStock{
		ProductoID: it.ProductoID, DeltaMilesimas: -it.Cantidad,
		Motivo:         fmt.Sprintf("Compra %d anulada", compraID),
		ClaveSolicitud: fmt.Sprintf("compra-anulada:%d:%d", compraID, it.ProductoID),
	})
}

// AsignarProveedor le pone proveedor a un producto que no tiene (Reposición, «Sin proveedor»). Si ya tiene, no cambia nada.
func (s *Servicio) AsignarProveedor(ctx context.Context, productoID, proveedorID int64) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.actor(ctx, tx); err != nil {
			return err
		}
		if err := s.proveedorActivo(ctx, tx, proveedorID); err != nil {
			return err
		}
		if _, err := s.repo.LeerProducto(ctx, tx, productoID); err != nil {
			return err
		}
		return s.repo.AsignarProveedorSiFalta(ctx, tx, productoID, proveedorID, s.ahora())
	})
}
