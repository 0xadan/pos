package servicio

import (
	"context"
	"sort"
	"strings"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// ProductoComprado es lo que lee el repositorio de un producto comprado a un proveedor: sus compras (de la
// más vieja a la más nueva), las marcas de stock y lo vendido en la ventana de referencia.
type ProductoComprado struct {
	ProductoID             int64
	Nombre                 string
	Tipo                   dominio.Tipo
	Compras                []dominio.CompraDeProducto
	ProductoControlaStock  bool
	CategoriaControlaStock bool
	Saldo                  dinero.Milesimas
	Vendido                dinero.Milesimas
}

// ProductosDeProveedor lista los productos activos que se le compraron al proveedor (RF-66, RF-31, RF-19):
// cada cuántos días, la última compra, el último costo y el stock. Solo lee; ordenados por nombre. Sin
// compras, la lista vacía.
func (s *Servicio) ProductosDeProveedor(ctx context.Context, id int64) ([]dominio.ProductoDeProveedor, error) {
	q := s.base.Lector()
	if _, err := s.repo.LeerProveedor(ctx, q, id); err != nil {
		return nil, err
	}
	desde, hasta, _, _ := ventanaReposicion(s.ahora(), dominio.DiasReposicionPorDefecto)
	filas, err := s.repo.ListarProductosComprados(ctx, q, id, desde, hasta)
	if err != nil {
		return nil, err
	}
	out := make([]dominio.ProductoDeProveedor, 0, len(filas))
	for _, f := range filas {
		if len(f.Compras) == 0 {
			continue
		}
		fechas := make([]string, len(f.Compras))
		for i, c := range f.Compras {
			fechas[i] = c.Fecha
		}
		ultima := f.Compras[len(f.Compras)-1]
		p := dominio.ProductoDeProveedor{ID: f.ProductoID, Nombre: f.Nombre, CadaDias: dominio.CadaDias(fechas),
			UltimaCompra: ultima.Fecha, Costo: ultima.CostoUnitario}
		if dominio.ControlaStockEfectivo(s.StockGlobal(), f.ProductoControlaStock, f.CategoriaControlaStock, f.Tipo) {
			saldo := f.Saldo
			p.Stock = &saldo
			p.PorTerminar = dominio.PorTerminar(p.Stock, f.Vendido)
		}
		out = append(out, p)
	}
	sort.SliceStable(out, func(a, b int) bool {
		x, y := strings.ToLower(out[a].Nombre), strings.ToLower(out[b].Nombre)
		if x != y {
			return x < y
		}
		return out[a].ID < out[b].ID
	})
	return out, nil
}
