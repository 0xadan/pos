package servicio

import (
	"context"
	"sort"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/sesion"
)

// RegistrarMerma da de baja mercadería por pérdida o por consumo del local (RF-51, CP-15). Guarda el costo
// unitario del momento, el operador y la hora. No toca la caja ni el arqueo, no pide PIN ni internet.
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
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return dominio.MermaConsumo{}, ErrSinDispositivo
	}
	var out dominio.MermaConsumo
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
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
			FechaHora: s.reloj.Ahora().UTC().Truncate(time.Millisecond),
		}, disp.ID)
		if err != nil {
			return err
		}
		out, err = s.repo.ObtenerMerma(ctx, tx, id)
		return err
	})
	return out, err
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
