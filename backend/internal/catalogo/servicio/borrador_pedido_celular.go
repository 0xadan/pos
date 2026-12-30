package servicio

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
)

// Pedidos en borrador y comparación de costos desde el celular (RF-99, RF-90, RN-30). El Encargado ve y toca solo sus
// pedidos; el Dueño, todos los borradores. Nunca se mandan desde acá.

// ListaVieja es desde cuándo una lista de proveedor se muestra como vieja.
const listaVieja = 30 * 24 * time.Hour

// alcanzaPedido dice si quien opera puede ver ese pedido: el Dueño cualquiera, el resto solo el suyo.
func alcanzaPedido(ctx context.Context, usuarioID int64) bool {
	op, ok := operador.De(ctx)
	return ok && (op.Rol == operador.RolDueno || (op.UsuarioID != 0 && op.UsuarioID == usuarioID))
}

// ProveedoresCelular son los proveedores activos, por nombre.
func (s *Servicio) ProveedoresCelular(ctx context.Context) ([]dominio.Proveedor, error) {
	ps, err := s.Proveedores(ctx, false)
	slices.SortStableFunc(ps, func(a, b dominio.Proveedor) int {
		return strings.Compare(strings.ToLower(a.Nombre), strings.ToLower(b.Nombre))
	})
	return ps, err
}

// PedidosCelular lista los borradores que alcanza quien opera.
func (s *Servicio) PedidosCelular(ctx context.Context) ([]dominio.ResumenPedido, error) {
	f := FiltroPedidos{Estado: dominio.PedidoBorrador, Limite: 500}
	op, ok := operador.De(ctx)
	if !ok || op.UsuarioID == 0 {
		return []dominio.ResumenPedido{}, nil
	}
	if op.Rol != operador.RolDueno {
		f.UsuarioID = op.UsuarioID
	}
	return s.Pedidos(ctx, f)
}

// leerPedidoPropio lee un borrador que alcance quien opera; lo ajeno no existe. El estado se mira antes que el autor:
// al enviar, el pedido pasa a nombre de quien lo envió y el que lo armó tiene que saber que ya salió.
func (s *Servicio) leerPedidoPropio(ctx context.Context, q db.Ejecutor, id int64) (dominio.Pedido, error) {
	p, err := s.repo.LeerPedido(ctx, q, id)
	switch {
	case errors.Is(err, dominio.ErrNoExiste):
		return dominio.Pedido{}, dominio.ErrPedidoNoExiste
	case err != nil:
		return dominio.Pedido{}, err
	case p.Estado != dominio.PedidoBorrador:
		return dominio.Pedido{}, dominio.ErrPedidoNoEditable
	case !alcanzaPedido(ctx, p.UsuarioID):
		return dominio.Pedido{}, dominio.ErrPedidoNoExiste
	}
	return p, nil
}

// PedidoCelular devuelve un borrador.
func (s *Servicio) PedidoCelular(ctx context.Context, id int64) (PedidoVista, error) {
	p, err := s.leerPedidoPropio(ctx, s.base.Lector(), id)
	if errors.Is(err, dominio.ErrPedidoNoEditable) {
		err = dominio.ErrPedidoNoExiste
	}
	if err != nil {
		return PedidoVista{}, err
	}
	return s.vistaPedido(p, false)
}

// auditarPedidoBorrador anota en la transacción lo que hace un Encargado (RN-21).
func (s *Servicio) auditarPedidoBorrador(ctx context.Context, tx db.Ejecutor, quien Actor, accion string, id, proveedorID int64,
	renglones int) error {
	if op, ok := operador.De(ctx); !ok || op.Rol != operador.RolEncargado {
		return nil
	}
	_, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID: quien.UsuarioID, DispositivoID: quien.DispositivoID, Accion: AccionPedidoBorrador,
		Entidad: "pedido_proveedor", EntidadID: &id,
		Detalle: map[string]any{"accion": accion, "proveedor_id": proveedorID, "renglones": renglones},
	})
	return err
}

// CrearPedidoCelular guarda un borrador una sola vez por clave; repetido = ya estaba y no se escribió nada.
func (s *Servicio) CrearPedidoCelular(ctx context.Context, d dominio.DatosPedido, clave string) (PedidoVista, bool, error) {
	var v PedidoVista
	var repetido bool
	if err := claveCelularValida(clave); err != nil {
		return v, false, err
	}
	d.IncluyeCostos = false
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		quien, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		// La huella incluye a quien pide: la misma clave de otra persona es otro pedido.
		huella, err := huellaCelular(quien.UsuarioID, d.ProveedorID, d.Items)
		if err != nil {
			return err
		}
		id, previa, hay, err := s.repo.SolicitudPedidoDeClave(ctx, tx, clave)
		if err != nil {
			return err
		}
		if hay {
			if previa != huella {
				return dominio.ErrPedidoRepetido
			}
			repetido = true
			p, err := s.repo.LeerPedido(ctx, tx, id)
			if err != nil {
				return err
			}
			v, err = s.vistaPedido(p, false)
			return err
		}
		items, err := s.armarItemsPedido(ctx, tx, d)
		if err != nil {
			return err
		}
		if id, err = s.repo.InsertarPedido(ctx, tx, d.ProveedorID, quien.UsuarioID, false, items, s.ahora()); err != nil {
			return err
		}
		if err := s.repo.FijarSolicitudPedido(ctx, tx, id, clave, huella); err != nil {
			return err
		}
		if err := s.auditarPedidoBorrador(ctx, tx, quien, "alta", id, d.ProveedorID, len(items)); err != nil {
			return err
		}
		v, err = s.leerVistaEstricta(ctx, tx, id)
		return err
	})
	return v, repetido, err
}

// ModificarPedidoCelular reemplaza los renglones de un borrador sin perder lo que se cargó en la PC: si lleva costos
// y la cantidad sugerida de cada producto.
func (s *Servicio) ModificarPedidoCelular(ctx context.Context, id int64, d dominio.DatosPedido) (PedidoVista, error) {
	var v PedidoVista
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		quien, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		actual, err := s.leerPedidoPropio(ctx, tx, id)
		if err != nil {
			return err
		}
		if d.ProveedorID != actual.ProveedorID {
			return dominio.DatosInvalidos("El proveedor del pedido no se puede cambiar.")
		}
		d.IncluyeCostos = actual.IncluyeCostos
		for i := range d.Items {
			for _, it := range actual.Items {
				if it.ProductoID == d.Items[i].ProductoID && d.Items[i].Sugerida == nil {
					d.Items[i].Sugerida = it.Sugerida
				}
			}
		}
		conservarMotivos(d.Items, actual.Items)
		items, err := s.armarItemsPedido(ctx, tx, d)
		if err != nil {
			return err
		}
		ok, err := s.repo.ReemplazarBorrador(ctx, tx, id, d.IncluyeCostos, items, s.ahora())
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrPedidoNoEditable
		}
		if err := s.auditarPedidoBorrador(ctx, tx, quien, "edicion", id, actual.ProveedorID, len(items)); err != nil {
			return err
		}
		v, err = s.leerVistaEstricta(ctx, tx, id)
		return err
	})
	return v, err
}

// DescartarPedidoCelular borra un borrador que alcance quien opera.
func (s *Servicio) DescartarPedidoCelular(ctx context.Context, id int64) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		quien, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		actual, err := s.leerPedidoPropio(ctx, tx, id)
		if err != nil {
			return err
		}
		ok, err := s.repo.DescartarBorrador(ctx, tx, id)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrPedidoNoEditable
		}
		return s.auditarPedidoBorrador(ctx, tx, quien, "descarte", id, actual.ProveedorID, len(actual.Items))
	})
}

// CotizacionCelular es la última lista de un proveedor para un producto.
type CotizacionCelular struct {
	dominio.CotizacionLista
	Vieja bool // de más de 30 días
}

// CostosDeProducto es la comparación de costos de un producto.
type CostosDeProducto struct {
	Producto     dominio.Producto
	Cotizaciones []CotizacionCelular
	UltimaCompra *dominio.UltimaCompra
}

// CostosCelular compara lo que cobra cada proveedor por un producto (RF-99).
func (s *Servicio) CostosCelular(ctx context.Context, productoID int64) (CostosDeProducto, error) {
	out := CostosDeProducto{Cotizaciones: []CotizacionCelular{}}
	var err error
	if out.Producto, err = s.repo.LeerProducto(ctx, s.base.Lector(), productoID); err != nil {
		return out, err
	}
	comparado, err := s.CompararListas(ctx, FiltroComparacion{ProductoID: productoID})
	if err != nil {
		return out, err
	}
	corte := s.ahora().In(zonaCompras).Add(-listaVieja).Format(time.DateOnly)
	for _, c := range comparado {
		for _, cot := range c.Cotizaciones {
			out.Cotizaciones = append(out.Cotizaciones, CotizacionCelular{cot, cot.VigenciaDesde < corte})
		}
	}
	out.UltimaCompra, err = s.repo.UltimaCompraDe(ctx, s.base.Lector(), productoID)
	return out, err
}
