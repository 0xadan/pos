package servicio

import (
	"context"
	"errors"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// Borradores del asistente IA (T-PC6-09, RF-83, RN-24). Cada método crea un borrador y recibe un
// gancho que guarda el paso del asistente DENTRO de la misma transacción: este módulo no importa
// compras_ia. Ninguno imprime, envía ni cambia precios, costos o stock.

// EtiquetaAsistente es una etiqueta de la cola nombrada por producto.
type EtiquetaAsistente struct {
	ID         int64
	ProductoID int64
	Nombre     string
}

// OmitidaAsistente es un producto que no llevó etiqueta, con el motivo.
type OmitidaAsistente struct {
	ProductoID int64
	Motivo     string
}

// ResultadoEtiquetasAsistente es lo que quedó en la cola: las nuevas, las que ya estaban PENDIENTES
// (no se tocan) y los omitidos.
type ResultadoEtiquetasAsistente struct {
	Encoladas []EtiquetaAsistente
	YaEstaban []EtiquetaAsistente
	Omitidos  []OmitidaAsistente
}

// RegistrarEtiquetasAsistente guarda el paso en la transacción y devuelve su id.
type RegistrarEtiquetasAsistente func(ctx context.Context, tx db.Ejecutor, r ResultadoEtiquetasAsistente) (pasoID int64, err error)

// EncolarEtiquetasAsistente deja PENDIENTES las etiquetas de los productos con origen ASISTENTE. La que
// ya estaba PENDIENTE queda como estaba; un producto dado de baja, inexistente o de precio libre va en
// Omitidos. Si no encoló ninguna no llama al gancho (el asistente registra el paso por su cuenta).
func (s *Servicio) EncolarEtiquetasAsistente(ctx context.Context, productoIDs []int64, registrar RegistrarEtiquetasAsistente) (ResultadoEtiquetasAsistente, error) {
	var res ResultadoEtiquetasAsistente
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		res = ResultadoEtiquetasAsistente{}
		for _, pid := range productoIDs {
			p, err := s.repo.LeerProducto(ctx, tx, pid)
			switch {
			case errors.Is(err, dominio.ErrNoExiste):
				res.Omitidos = append(res.Omitidos, OmitidaAsistente{ProductoID: pid, Motivo: "no existe"})
				continue
			case err != nil:
				return err
			case !p.Activo:
				res.Omitidos = append(res.Omitidos, OmitidaAsistente{ProductoID: pid, Motivo: "está dado de baja"})
				continue
			case p.Tipo == dominio.TipoPrecioLibre:
				res.Omitidos = append(res.Omitidos, OmitidaAsistente{ProductoID: pid, Motivo: "no tiene precio fijo"})
				continue
			}
			et, hay, err := s.repo.LeerEtiquetaPendiente(ctx, tx, pid)
			if err != nil {
				return err
			}
			if hay {
				res.YaEstaban = append(res.YaEstaban, EtiquetaAsistente{ID: et.ID, ProductoID: pid, Nombre: p.Nombre})
				continue
			}
			id, err := s.repo.InsertarEtiqueta(ctx, tx, pid, dominio.MotivoManual, s.ahora())
			if err != nil {
				return err
			}
			res.Encoladas = append(res.Encoladas, EtiquetaAsistente{ID: id, ProductoID: pid, Nombre: p.Nombre})
		}
		if len(res.Encoladas) == 0 || registrar == nil {
			return nil
		}
		paso, err := registrar(ctx, tx, res)
		if err != nil {
			return err
		}
		for _, e := range res.Encoladas {
			if err := s.repo.MarcarEtiquetaAsistente(ctx, tx, e.ID, paso); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return ResultadoEtiquetasAsistente{}, fmt.Errorf("encolar etiquetas del asistente: %w", err)
	}
	return res, nil
}

// RegistrarPedidoAsistente guarda el paso en la transacción del pedido nuevo.
type RegistrarPedidoAsistente func(ctx context.Context, tx db.Ejecutor, v PedidoVista) (pasoID int64, err error)

// CrearPedidoAsistente guarda un pedido en BORRADOR al proveedor, sin costos. Si ya hay un BORRADOR de ese
// proveedor lo devuelve (yaHabia) sin crear otro ni llamar al gancho; la búsqueda corre dentro de la
// transacción de escritura. Nunca lo envía.
func (s *Servicio) CrearPedidoAsistente(ctx context.Context, d dominio.DatosPedido, registrar RegistrarPedidoAsistente) (v PedidoVista, yaHabia bool, err error) {
	d.IncluyeCostos = false
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		yaHabia = false
		act, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		items, err := s.armarItemsPedido(ctx, tx, d)
		if err != nil {
			return err
		}
		previos, err := s.repo.ListarPedidos(ctx, tx, FiltroPedidos{Estado: dominio.PedidoBorrador, ProveedorID: d.ProveedorID, Limite: 1})
		if err != nil {
			return err
		}
		if len(previos) > 0 {
			yaHabia = true
			v, err = s.leerVistaEstricta(ctx, tx, previos[0].ID)
			return err
		}
		id, err := s.repo.InsertarPedido(ctx, tx, d.ProveedorID, act.UsuarioID, false, items, s.ahora())
		if err != nil {
			return err
		}
		if v, err = s.leerVistaEstricta(ctx, tx, id); err != nil {
			return err
		}
		if registrar == nil {
			return nil
		}
		_, err = registrar(ctx, tx, v)
		return err
	})
	if err != nil {
		return PedidoVista{}, false, err
	}
	return v, yaHabia, nil
}
