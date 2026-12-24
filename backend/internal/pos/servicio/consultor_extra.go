package servicio

import (
	"context"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/reloj"
)

// ExtraConsultor son los datos que suman a la ficha del consultor (RF-30, ADR 0086). Resuelve el código como
// ConsultarPrecio: sin turno y sin escribir nada.
func (s *Servicio) ExtraConsultor(ctx context.Context, codigo string, origen dominio.OrigenCodigo) (dominio.ExtraConsultor, error) {
	prod, err := s.ConsultarPrecio(ctx, codigo, origen)
	if err != nil {
		return dominio.ExtraConsultor{}, err
	}
	var out dominio.ExtraConsultor
	if prod.ControlaStockEfectivo {
		saldo := prod.StockMilesimas
		out.Stock, out.StockMilesimas = dominio.TextoStock(prod.Tipo, saldo), &saldo
	}
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if out.Grupo, err = s.cat.NombreGrupo(ctx, q, prod.ProductoID); err != nil || s.ofertas == nil {
			return err
		}
		ofertas, err := s.ofertas.Aplicables(ctx, q, nil)
		if err != nil {
			return err
		}
		if o, ok := dominio.OfertaDelProducto(vigentesDe(ofertas), prod.ProductoID); ok {
			con := ""
			if o.Tipo == dominio.OfertaCruzada {
				if con, err = s.listaConCantidad(ctx, q, dominio.OtrosItemsCruzada(o, prod.ProductoID)); err != nil {
					return err
				}
			}
			out.Oferta = dominio.TextoOfertaConsultor(o, con, reloj.ZonaAR())
		}
		return nil
	})
	if err != nil {
		return dominio.ExtraConsultor{}, err
	}
	return out, nil
}
