package servicio

import (
	"context"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// Recepción por renglón (T-AND3-06, RF-98, CP-117). El Dueño anota con el celular lo que llegó de un pedido enviado; la
// compra se carga en la PC con «Llegó», que toma la última recepción. Acá no cambian el stock, los costos ni el pedido.

// FilaRecepcion es una fila de PEDIDO_RECEPCION con sus renglones.
type FilaRecepcion struct {
	PedidoID      int64
	UsuarioID     int64
	DispositivoID int64
	Clave         string
	Huella        string
	CreatedAt     time.Time
	Renglones     []dominio.RenglonRecibido
}

// RepositorioRecepcion es la parte del repositorio que usa la recepción.
type RepositorioRecepcion interface {
	RecepcionDeClave(ctx context.Context, q db.Ejecutor, clave string) (huella string, hay bool, err error)
	InsertarRecepcion(ctx context.Context, q db.Ejecutor, f FilaRecepcion) error
	// UltimaRecepcion da la última del pedido, nil si no hay. sinCargar: después no se cargó ni se unió ninguna compra al pedido.
	UltimaRecepcion(ctx context.Context, q db.Ejecutor, pedidoID int64) (r *dominio.Recepcion, sinCargar bool, err error)
	FotosRemito(ctx context.Context, q db.Ejecutor, pedidoID int64) ([]dominio.FotoEncargo, error)
	InsertarFotoRemito(ctx context.Context, q db.Ejecutor, f dominio.FotoEncargo, usuarioID int64) error
}

// VistaRecepcion es un pedido para recibir, o lo que se recibió.
type VistaRecepcion struct {
	Pedido     dominio.Pedido
	PorRecibir []dominio.ItemPorRecibir
	Ultima     *dominio.Recepcion
	// SinCargar: Ultima vale para la próxima compra.
	SinCargar bool
	Fotos     []dominio.FotoEncargo
}

// PedidosPorRecibir son los enviados al proveedor; los que se mandaron a comprar tienen sus propias respuestas (RF-78).
func (s *Servicio) PedidosPorRecibir(ctx context.Context) ([]dominio.ResumenPedido, error) {
	ps, err := s.Pedidos(ctx, FiltroPedidos{Estado: dominio.PedidoEnviado, Limite: 500})
	if err != nil {
		return nil, err
	}
	out := make([]dominio.ResumenPedido, 0, len(ps))
	for _, p := range ps {
		if p.Encargo == nil {
			out = append(out, p)
		}
	}
	return out, nil
}

// RecepcionDePedido da lo que falta recibir y lo último que se anotó, en cualquier estado del pedido.
func (s *Servicio) RecepcionDePedido(ctx context.Context, pedidoID int64) (v VistaRecepcion, err error) {
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		v, err = s.vistaRecepcion(ctx, q, pedidoID)
		return err
	})
	return v, err
}

func (s *Servicio) vistaRecepcion(ctx context.Context, q db.Ejecutor, pedidoID int64) (v VistaRecepcion, err error) {
	if v.Pedido, err = s.repo.LeerPedido(ctx, q, pedidoID); errors.Is(err, dominio.ErrNoExiste) {
		return v, dominio.ErrPedidoNoExiste
	} else if err != nil {
		return v, err
	}
	comprado, err := s.repo.RecibidoDePedido(ctx, q, pedidoID)
	if err != nil {
		return v, err
	}
	v.PorRecibir = dominio.PorRecibir(v.Pedido.Items, comprado)
	if v.Ultima, v.SinCargar, err = s.repo.UltimaRecepcion(ctx, q, pedidoID); err != nil {
		return v, err
	}
	v.Fotos, err = s.repo.FotosRemito(ctx, q, pedidoID)
	return v, err
}

// sePuedeRecibir: enviado al proveedor y sin cerrar.
func sePuedeRecibir(p dominio.Pedido) error {
	switch {
	case p.Estado == dominio.PedidoBorrador:
		return dominio.ErrPedidoNoEnviado
	case p.Estado != dominio.PedidoEnviado:
		return dominio.ErrPedidoCerrado
	case p.Encargado:
		return dominio.ErrRecepcionEncargada
	}
	return nil
}

// RecibirPedido anota lo que llegó. La misma clave con los mismos datos no anota de nuevo (nueva = false), aunque el
// pedido ya haya seguido.
func (s *Servicio) RecibirPedido(ctx context.Context, pedidoID int64, clave string, rs []dominio.RenglonRecibido) (nueva bool, err error) {
	if err := claveCelularValida(clave); err != nil {
		return false, err
	}
	huella, err := huellaCelular("recepcion", pedidoID, rs)
	if err != nil {
		return false, err
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		nueva = false
		act, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		previa, hay, err := s.repo.RecepcionDeClave(ctx, tx, clave)
		if err != nil {
			return err
		}
		if hay {
			if previa != huella {
				return dominio.ErrClaveRepetida
			}
			return nil
		}
		v, err := s.vistaRecepcion(ctx, tx, pedidoID)
		if err != nil {
			return err
		}
		if err := sePuedeRecibir(v.Pedido); err != nil {
			return err
		}
		if err := dominio.ValidarRecepcion(v.PorRecibir, rs); err != nil {
			return err
		}
		nueva = true
		return s.repo.InsertarRecepcion(ctx, tx, FilaRecepcion{PedidoID: pedidoID, UsuarioID: act.UsuarioID, DispositivoID: act.DispositivoID,
			Clave: clave, Huella: huella, CreatedAt: s.ahora(), Renglones: rs})
	})
	if err != nil {
		return false, fmt.Errorf("recibir el pedido %d: %w", pedidoID, err)
	}
	return nueva, nil
}

// GuardarFotoRemito guarda una foto del remito, antes o después de terminar de recibir. La misma dos veces queda una sola.
func (s *Servicio) GuardarFotoRemito(ctx context.Context, pedidoID int64, datos []byte) (nueva bool, err error) {
	return s.guardarFotoPedido(ctx, pedidoID, datos, func(q db.Ejecutor) ([]dominio.FotoEncargo, int64, error) {
		act, err := s.actor(ctx, q)
		if err != nil {
			return nil, 0, err
		}
		v, err := s.vistaRecepcion(ctx, q, pedidoID)
		if err != nil {
			return nil, 0, err
		}
		return v.Fotos, act.UsuarioID, sePuedeRecibir(v.Pedido)
	}, s.repo.InsertarFotoRemito)
}

// FotoRemito devuelve una foto; ErrSinFoto si el archivo no está en esta PC.
func (s *Servicio) FotoRemito(ctx context.Context, pedidoID, fotoID int64) (dominio.FotoEncargo, []byte, error) {
	fs, err := s.repo.FotosRemito(ctx, s.base.Lector(), pedidoID)
	if err != nil {
		return dominio.FotoEncargo{}, nil, err
	}
	for _, f := range fs {
		if f.ID == fotoID {
			return s.leerFotoPedido(ctx, f)
		}
	}
	return dominio.FotoEncargo{}, nil, dominio.ErrPedidoNoExiste
}
