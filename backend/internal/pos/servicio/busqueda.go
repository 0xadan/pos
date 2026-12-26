package servicio

import (
	"context"
	"errors"
	"strconv"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
)

// BuscarProductos busca en el catálogo por texto (A, M, B; RF-01), con o sin
// turno abierto. No escribe.
func (s *Servicio) BuscarProductos(ctx context.Context, f dominio.FiltroBusqueda) (dominio.ResultadoBusqueda, error) {
	var out dominio.ResultadoBusqueda
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		// Es de solo lectura: sin turno también busca (0 = los más vendidos no salen de ningún turno).
		turno, err := s.turno.ExigirTurnoAbierto(ctx, q)
		if errors.Is(err, dominio.ErrSinTurno) {
			turno, err = 0, nil
		}
		if err != nil {
			return err
		}
		f.TurnoID = turno
		r, err := s.buscarConOferta(ctx, q, f)
		if err != nil {
			return err
		}
		out = r
		return nil
	})
	if err != nil {
		return dominio.ResultadoBusqueda{}, err
	}
	if out.Filas == nil {
		out.Filas = []dominio.FilaBusqueda{}
	}
	return out, nil
}

// BuscarParaConsultor es el consultor de precios por nombre (V, T-DIS-04):
// la búsqueda de artículo (nombre, marca o código) sin exigir turno, como
// ConsultarPrecio. Solo lectura. RF-30.
func (s *Servicio) BuscarParaConsultor(ctx context.Context, texto string) (dominio.ResultadoBusqueda, error) {
	var out dominio.ResultadoBusqueda
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		r, err := s.buscarConOferta(ctx, q, dominio.FiltroBusqueda{Tipo: dominio.BusquedaArticulo, Texto: texto})
		out = r
		return err
	})
	if err != nil {
		return dominio.ResultadoBusqueda{}, err
	}
	if out.Filas == nil {
		out.Filas = []dominio.FilaBusqueda{}
	}
	return out, nil
}

// ConsultarPrecio es el consultor de precios V (RF-30): resuelve el código
// según RN-20 sin turno, sin tocar el ticket y sin escribir nada. Un pesable
// sin precio por kilo se devuelve igual (la pantalla dice «Sin precio por kilo»).
func (s *Servicio) ConsultarPrecio(ctx context.Context, codigo string, origen dominio.OrigenCodigo) (dominio.ProductoTicket, error) {
	var out dominio.ProductoTicket
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		destino, err := dominio.ClasificarCodigo(codigo, origen)
		if err != nil {
			return err
		}
		var (
			prod dominio.ProductoTicket
			ok   bool
		)
		if destino == dominio.BuscarCodigoBarra {
			etq, esEtiqueta, err := s.resolverEtiqueta(ctx, q, codigo, origen, true)
			if err != nil {
				return err
			}
			if esEtiqueta {
				prod = etq.prod
				prod.ImporteEtiquetaCentavos, prod.GramosEtiquetaMilesimas = etq.importe, etq.gramos
				out = prod
				return nil
			}
		}
		switch destino {
		case dominio.BuscarGenerico:
			if prod, ok, err = s.cat.BuscarActivoPorGenerico(ctx, q, codigo); err != nil {
				return err
			}
			if !ok {
				return dominio.GenericoNoCargado(codigo)
			}
		case dominio.BuscarPLUReservado:
			plu, err := strconv.ParseInt(codigo, 10, 64)
			if err != nil {
				return dominio.DatosInvalidos("El PLU no es válido.")
			}
			if prod, ok, err = s.cat.BuscarActivoPorPLU(ctx, q, plu); err != nil {
				return err
			}
			if !ok {
				return dominio.PLUNoCargado(codigo)
			}
		case dominio.BuscarCodigoBarra, dominio.BuscarCodigoBarraOReferencia:
			if prod, ok, err = s.cat.BuscarActivoPorCodigoBarra(ctx, q, codigo); err != nil {
				return err
			}
			if !ok && destino == dominio.BuscarCodigoBarraOReferencia {
				if prod, ok, err = s.cat.BuscarActivoPorReferencia(ctx, q, codigo); err != nil {
					return err
				}
			}
			if !ok {
				return dominio.ErrCodigoInexistente
			}
		default:
			return dominio.DatosInvalidos("El código no es válido.")
		}
		out = prod
		return s.conPrecioDeOferta(ctx, q, &out)
	})
	if err != nil {
		return dominio.ProductoTicket{}, err
	}
	return out, nil
}
