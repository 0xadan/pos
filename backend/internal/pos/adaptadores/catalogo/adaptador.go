// Package catalogo conecta pos/servicio.Catalogo con el módulo catálogo sin
// acoplar pos/dominio ni pos/servicio a catálogo (RNF-07, RNF-08).
package catalogo

import (
	"context"
	"errors"

	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Adaptador implementa pos/servicio.Catalogo sobre *catservicio.Servicio.
type Adaptador struct {
	svc *catservicio.Servicio
}

var _ servicio.Catalogo = (*Adaptador)(nil)

// Nuevo arma el adaptador de catálogo para pos.
func Nuevo(svc *catservicio.Servicio) *Adaptador {
	return &Adaptador{svc: svc}
}

func aProductoTicket(pv catservicio.ProductoParaVenta) dominio.ProductoTicket {
	return dominio.ProductoTicket{
		ProductoID:          pv.Producto.ID,
		RubroID:             pv.RubroID,
		Nombre:              pv.Producto.Nombre,
		Tipo:                string(pv.Producto.Tipo),
		PrecioVentaCentavos: pv.Producto.PrecioVentaCentavos,
		CostoCentavos:       pv.Producto.CostoCentavos,
		CostoReal:           pv.Producto.CostoReal,
		UnidadesPorPack:     pv.UnidadesPorPack,
		PrecioPackCentavos:  pv.PrecioPackCentavos,
	}
}

func traducirError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, catdominio.ErrCodigoBarraRepetido):
		return dominio.ErrCodigoBarraRepetido
	case errors.Is(err, catdominio.ErrFaltaDueno):
		return dominio.ErrFaltaDueno
	case errors.Is(err, catdominio.ErrNoExiste):
		return dominio.ErrNoExiste
	}
	if e, ok := errors.AsType[*catdominio.Error](err); ok {
		return &dominio.Error{Codigo: e.Codigo, Mensaje: e.Mensaje}
	}
	return err
}

// BuscarActivoPorCodigoBarra busca un producto activo por código de barras.
func (a *Adaptador) BuscarActivoPorCodigoBarra(ctx context.Context, q db.Ejecutor, codigo string) (dominio.ProductoTicket, bool, error) {
	pv, ok, err := a.svc.BuscarActivoPorCodigoBarra(ctx, q, codigo)
	if err != nil {
		return dominio.ProductoTicket{}, false, traducirError(err)
	}
	if !ok {
		return dominio.ProductoTicket{}, false, nil
	}
	return aProductoTicket(pv), true, nil
}

// BuscarActivoPorReferencia busca un producto activo por referencia.
func (a *Adaptador) BuscarActivoPorReferencia(ctx context.Context, q db.Ejecutor, ref string) (dominio.ProductoTicket, bool, error) {
	pv, ok, err := a.svc.BuscarActivoPorReferencia(ctx, q, ref)
	if err != nil {
		return dominio.ProductoTicket{}, false, traducirError(err)
	}
	if !ok {
		return dominio.ProductoTicket{}, false, nil
	}
	return aProductoTicket(pv), true, nil
}

// BuscarActivoPorGenerico busca un producto activo por código genérico (01–09).
func (a *Adaptador) BuscarActivoPorGenerico(ctx context.Context, q db.Ejecutor, codigo string) (dominio.ProductoTicket, bool, error) {
	pv, ok, err := a.svc.BuscarActivoPorGenerico(ctx, q, codigo)
	if err != nil {
		return dominio.ProductoTicket{}, false, traducirError(err)
	}
	if !ok {
		return dominio.ProductoTicket{}, false, nil
	}
	return aProductoTicket(pv), true, nil
}

// CrearProductoConCodigoTx crea producto y código en la misma transacción.
func (a *Adaptador) CrearProductoConCodigoTx(ctx context.Context, tx db.Ejecutor, d servicio.AltaProductoRapido) (servicio.ProductoRapidoCreado, error) {
	res, err := a.svc.CrearProductoConCodigoTx(ctx, tx, catservicio.DatosProductoRapido{
		Codigo:              d.Codigo,
		Nombre:              d.Nombre,
		PrecioVentaCentavos: d.PrecioVentaCentavos,
		CategoriaID:         d.CategoriaID,
		Marca:               d.Marca,
		CostoCentavos:       d.CostoCentavos,
	})
	if err != nil {
		return servicio.ProductoRapidoCreado{}, traducirError(err)
	}
	var precio int64
	if res.Producto.PrecioVentaCentavos != nil {
		precio = int64(*res.Producto.PrecioVentaCentavos)
	}
	return servicio.ProductoRapidoCreado{
		ID:                  res.Producto.ID,
		RubroID:             res.RubroID,
		Nombre:              res.Producto.Nombre,
		Marca:               res.Producto.Marca,
		CategoriaID:         res.Producto.CategoriaID,
		PrecioVentaCentavos: dinero.Centavos(precio),
		CostoCentavos:       res.Producto.CostoCentavos,
		CostoReal:           res.Producto.CostoReal,
		Codigo:              res.Codigo.Codigo,
	}, nil
}
