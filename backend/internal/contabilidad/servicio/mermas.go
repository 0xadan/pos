package servicio

import (
	"context"
	"sort"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/sesion"
)

// RegistrarMerma da de baja mercadería por pérdida o por consumo del local (RF-51, CP-15). Guarda el costo
// unitario del momento, el operador y la hora, y descuenta el stock si el producto lo controla (RF-19). No toca la caja
// ni el arqueo, no pide PIN ni internet. Con ClaveSolicitud, repetir el envío devuelve la primera baja sin escribir
// nada; con otros datos, ErrClaveMermaRepetida.
func (s *Servicio) RegistrarMerma(ctx context.Context, p dominio.PedidoMerma) (dominio.MermaConsumo, error) {
	tipo, err := dominio.ParsearTipoMerma(string(p.Tipo))
	if err != nil {
		return dominio.MermaConsumo{}, err
	}
	motivo, err := dominio.ValidarMotivoMerma(p.Motivo)
	if err != nil {
		return dominio.MermaConsumo{}, err
	}
	if p.ProductoID <= 0 {
		return dominio.MermaConsumo{}, dominio.ErrProductoMerma
	}
	if err := dominio.ValidarClaveSolicitud(p.ClaveSolicitud); err != nil {
		return dominio.MermaConsumo{}, err
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return dominio.MermaConsumo{}, ErrSinDispositivo
	}
	var out dominio.MermaConsumo
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if p.ClaveSolicitud != nil {
			previa, hay, err := s.repo.MermaPorClave(ctx, tx, *p.ClaveSolicitud)
			if err != nil {
				return err
			}
			if hay {
				if previa.ProductoID != p.ProductoID || previa.Tipo != tipo || previa.Cantidad != p.Cantidad || previa.Motivo != motivo {
					return dominio.ErrClaveMermaRepetida
				}
				out = previa
				return nil
			}
		}
		prod, err := s.repo.ProductoParaMerma(ctx, tx, p.ProductoID)
		if err != nil {
			return err
		}
		if !prod.Activo {
			return dominio.ErrProductoInactivo
		}
		if prod.Tipo == "PRECIO_LIBRE" {
			return dominio.ErrProductoSinStock
		}
		if err := dominio.ValidarCantidadMerma(p.Cantidad, prod.Tipo == "NORMAL"); err != nil {
			return err
		}
		usuario, err := s.usuarioDeNota(ctx, tx)
		if err != nil {
			return err
		}
		id, err := s.repo.InsertarMerma(ctx, tx, dominio.MermaConsumo{
			ProductoID: prod.ID, UsuarioID: usuario, Tipo: tipo, Cantidad: p.Cantidad,
			CostoUnitario: prod.Costo, CostoReal: prod.CostoReal, Motivo: motivo,
			FechaHora: s.reloj.Ahora().UTC().Truncate(time.Millisecond), ClaveSolicitud: p.ClaveSolicitud,
		}, disp.ID)
		if err != nil {
			return err
		}
		if s.descontarMerma != nil {
			if err := s.descontarMerma(ctx, tx, id, prod.ID, tipo, p.Cantidad); err != nil {
				return err
			}
		}
		out, err = s.repo.ObtenerMerma(ctx, tx, id)
		return err
	})
	return out, err
}

// RegistrarConsumoTx anota un consumo interno en la transacción del llamador, al costo de este momento (premio de un
// sorteo, RF-51, RN-32). A diferencia de RegistrarMerma, un producto inactivo o sin stock no la traba: el premio ya
// se entregó.
func (s *Servicio) RegistrarConsumoTx(ctx context.Context, tx db.Ejecutor, productoID int64, cantidad dinero.Milesimas, motivo string) error {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return ErrSinDispositivo
	}
	prod, err := s.repo.ProductoParaMerma(ctx, tx, productoID)
	if err != nil {
		return err
	}
	usuario, err := s.usuarioDeNota(ctx, tx)
	if err != nil {
		return err
	}
	id, err := s.repo.InsertarMerma(ctx, tx, dominio.MermaConsumo{
		ProductoID: prod.ID, UsuarioID: usuario, Tipo: dominio.TipoConsumoInterno, Cantidad: cantidad,
		CostoUnitario: prod.Costo, CostoReal: prod.CostoReal, Motivo: motivo,
		FechaHora: s.reloj.Ahora().UTC().Truncate(time.Millisecond),
	}, disp.ID)
	if err != nil || s.descontarMerma == nil {
		return err
	}
	return s.descontarMerma(ctx, tx, id, prod.ID, dominio.TipoConsumoInterno, cantidad)
}

// ConStockGlobal conecta el interruptor general de stock; sin él la vista previa no informa stock.
func (s *Servicio) ConStockGlobal(f func() bool) { s.stockGlobal = f }

// ConDescuentoMerma conecta el descuento de stock de una baja, en su misma transacción (RF-19, ADR 0071). Quien lo
// implementa decide si el producto controla stock; sin él, la baja no mueve stock.
func (s *Servicio) ConDescuentoMerma(f func(ctx context.Context, tx db.Ejecutor, mermaID, productoID int64, tipo dominio.TipoMerma, cantidad dinero.Milesimas) error) {
	s.descontarMerma = f
}

// VistaPreviaMerma dice el stock de hoy, cuánto quedaría y cuánto se perdería al costo, sin guardar nada. La cantidad
// es opcional (nil). El costo usa la misma cuenta que la baja.
func (s *Servicio) VistaPreviaMerma(ctx context.Context, productoID int64, cantidad *dinero.Milesimas) (dominio.VistaPreviaMerma, error) {
	var out dominio.VistaPreviaMerma
	if productoID <= 0 {
		return out, dominio.ErrProductoMerma
	}
	prod, err := s.repo.ProductoParaMerma(ctx, s.base.Lector(), productoID)
	if err != nil {
		return out, err
	}
	if prod.Tipo == "PRECIO_LIBRE" {
		return out, dominio.ErrProductoSinStock
	}
	if prod.ControlaStock && s.stockGlobal != nil && s.stockGlobal() {
		stock := prod.Stock
		out.Stock = &stock
	}
	if cantidad == nil {
		return out, nil
	}
	if err := dominio.ValidarCantidadMerma(*cantidad, prod.Tipo == "NORMAL"); err != nil {
		return out, err
	}
	if out.Stock != nil {
		queda := *out.Stock - *cantidad
		out.Queda = &queda
	}
	perdida, err := dominio.MermaConsumo{Cantidad: *cantidad, CostoUnitario: prod.Costo}.Costo()
	if err != nil {
		return out, err
	}
	out.Perdida = &perdida
	return out, nil
}

// ListarMermas devuelve las bajas del período (AAAA-MM-DD, hora de Buenos Aires, inclusivo; vacío = mes en curso)
// con el resumen: costo de la merma y del consumo interno, que es lo que resta de la ganancia (CP-15).
func (s *Servicio) ListarMermas(ctx context.Context, desde, hasta string) ([]dominio.MermaConsumo, dominio.ResumenMermas, error) {
	d, h, ed, eh, err := dominio.ParsearPeriodoMerma(desde, hasta, s.reloj.Ahora())
	if err != nil {
		return nil, dominio.ResumenMermas{}, err
	}
	lista, err := s.repo.ListarMermas(ctx, s.base.Lector(), d, h)
	if err != nil {
		return nil, dominio.ResumenMermas{}, err
	}
	res := dominio.ResumenMermas{Desde: ed, Hasta: eh, PorProducto: []dominio.MermaProducto{}}
	type clave struct {
		prod int64
		tipo dominio.TipoMerma
	}
	acum := map[clave]*dominio.MermaProducto{}
	for _, m := range lista {
		c, err := m.Costo()
		if err != nil {
			return nil, res, err
		}
		if m.Tipo == dominio.TipoMermaPerdida {
			res.CostoMerma += c
		} else {
			res.CostoConsumo += c
		}
		if !m.CostoReal {
			res.CostoEstimado = true
		}
		k := clave{m.ProductoID, m.Tipo}
		a := acum[k]
		if a == nil {
			a = &dominio.MermaProducto{ProductoID: m.ProductoID, Producto: m.Producto, Pesable: m.Pesable, Tipo: m.Tipo}
			acum[k] = a
		}
		a.Cantidad += m.Cantidad
		a.Costo += c
	}
	res.CostoTotal = res.CostoMerma + res.CostoConsumo
	for _, a := range acum {
		res.PorProducto = append(res.PorProducto, *a)
	}
	sort.Slice(res.PorProducto, func(i, j int) bool {
		a, b := res.PorProducto[i], res.PorProducto[j]
		if a.Costo != b.Costo {
			return a.Costo > b.Costo
		}
		if a.ProductoID != b.ProductoID {
			return a.ProductoID < b.ProductoID
		}
		return a.Tipo < b.Tipo
	})
	return lista, res, nil
}
