package servicio

import (
	"context"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
)

// CambioPedidoCompra es lo que quedó después de cambiar el pedido de una compra (RF-90, ADR 0129).
type CambioPedidoCompra struct {
	Compra dominio.Compra
	// Cambiado es false si la compra ya estaba en ese pedido: no se escribió nada.
	Cambiado bool
	// Anterior y Nuevo son los pedidos con el estado en que quedaron; nil = sin pedido. Sin cambio, Anterior es nil.
	Anterior, Nuevo *dominio.Pedido
	// Reabierto: el anterior estaba recibido y volvió a «Enviado» porque le faltan productos.
	Reabierto bool
}

// detallePedidoCambiado es el detalle_json de COMPRA_PEDIDO_CAMBIADO.
type detallePedidoCambiado struct {
	ProveedorID int64  `json:"proveedor_id"`
	Compra      string `json:"compra"`
	Antes       string `json:"antes"`
	Despues     string `json:"despues"`
	AnteriorID  *int64 `json:"pedido_anterior_id"`
	NuevoID     *int64 `json:"pedido_nuevo_id"`
}

// CambiarPedidoCompra une una compra ya guardada a otro pedido ENVIADO del mismo proveedor, o a ninguno (nil), todo en
// una transacción. La compra no se toca: el cambio se anota aparte y vale el último. El pedido que deja vuelve a
// «Enviado» si estaba recibido y le faltan productos; el nuevo queda «Recibido» si no le falta nada. No cambia costos,
// precios, stock, total ni pagos.
func (s *Servicio) CambiarPedidoCompra(ctx context.Context, id int64, pedidoID *int64) (CambioPedidoCompra, error) {
	var r CambioPedidoCompra
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		quien, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		c, err := s.repo.LeerCompra(ctx, tx, id)
		if err != nil {
			return err
		}
		if c.Anulada {
			return dominio.ErrCompraAnulada
		}
		// Repetir el mismo cambio no lo anota de nuevo; va antes de validar, porque el pedido ya puede estar recibido.
		if mismoPedido(c.PedidoID, pedidoID) {
			r.Compra = c
			r.Nuevo, _, err = s.pedidoConFaltantes(ctx, tx, pedidoID)
			return err
		}
		if pedidoID != nil {
			if err := s.validarPedidoDeCompra(ctx, tx, *pedidoID, c.ProveedorID); err != nil {
				return err
			}
		}
		ahora := s.ahora()
		if err := s.repo.InsertarCambioPedidoCompra(ctx, tx, id, pedidoID, quien.UsuarioID, ahora); err != nil {
			return err
		}
		anterior, falta, err := s.pedidoConFaltantes(ctx, tx, c.PedidoID)
		if err != nil {
			return err
		}
		if anterior != nil && anterior.Estado == dominio.PedidoRecibido && falta {
			if err := s.repo.ReabrirPedido(ctx, tx, anterior.ID, ahora); err != nil {
				return err
			}
			anterior.Estado, anterior.CerradoEn, r.Reabierto = dominio.PedidoEnviado, nil, true
		}
		nuevo, falta, err := s.pedidoConFaltantes(ctx, tx, pedidoID)
		if err != nil {
			return err
		}
		if nuevo != nil && !falta {
			ok, err := s.repo.CerrarPedido(ctx, tx, nuevo.ID, dominio.PedidoRecibido, ahora)
			if err != nil {
				return err
			}
			if !ok {
				return dominio.ErrPedidoCerrado
			}
			nuevo.Estado, nuevo.CerradoEn = dominio.PedidoRecibido, &ahora
		}
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: quien.UsuarioID, DispositivoID: quien.DispositivoID,
			Accion: AccionCompraPedidoCambiado, Entidad: "compra", EntidadID: &id,
			Detalle: detallePedidoCambiado{ProveedorID: c.ProveedorID, Compra: dominio.ConceptoPagoCompra(c.Fecha, c.NumeroComprobante),
				Antes: nombrePedido(anterior), Despues: nombrePedido(nuevo), AnteriorID: c.PedidoID, NuevoID: pedidoID}}); err != nil {
			return err
		}
		r.Cambiado, r.Anterior, r.Nuevo = true, anterior, nuevo
		r.Compra, err = s.repo.LeerCompra(ctx, tx, id)
		return err
	})
	if err != nil {
		return CambioPedidoCompra{}, fmt.Errorf("cambiar el pedido de la compra %d: %w", id, err)
	}
	return r, nil
}

// pedidoConFaltantes lee un pedido y dice si le faltan productos con las compras que tiene hoy; nil si no hay pedido.
func (s *Servicio) pedidoConFaltantes(ctx context.Context, q db.Ejecutor, id *int64) (*dominio.Pedido, bool, error) {
	if id == nil {
		return nil, false, nil
	}
	p, err := s.repo.LeerPedido(ctx, q, *id)
	if err != nil {
		return nil, false, err
	}
	_, resumen, err := s.compararConRecibido(ctx, q, p)
	if err != nil {
		return nil, false, err
	}
	return &p, resumen.Faltan+resumen.DeMenos > 0, nil
}

// nombrePedido es cómo lo nombra la pantalla: por el día en que se envió.
func nombrePedido(p *dominio.Pedido) string {
	if p == nil || p.EnviadoEn == nil {
		return "Sin pedido"
	}
	return "Pedido del " + p.EnviadoEn.In(zonaCompras).Format("02/01")
}
