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

func aProductoTicket(pv catservicio.ProductoParaVenta, stockGlobal bool) dominio.ProductoTicket {
	efectivo := catdominio.ControlaStockEfectivo(stockGlobal, pv.Producto.ControlaStock, pv.Producto.CategoriaControlaStock && !pv.Producto.StockExcluido, pv.Producto.Tipo)
	var saldo dinero.Milesimas
	if efectivo {
		saldo = pv.Producto.StockMilesimas
	}
	venceEl := ""
	if pv.Producto.VenceEl != nil {
		venceEl = *pv.Producto.VenceEl
	}
	return dominio.ProductoTicket{
		VenceEl:               venceEl,
		ControlaStockEfectivo: efectivo,
		StockMilesimas:        saldo,
		ProductoID:            pv.Producto.ID,
		RubroID:               pv.RubroID,
		RubroNombre:           pv.RubroNombre,
		CategoriaNombre:       pv.CategoriaNombre,
		Nombre:                pv.Producto.Nombre,
		Tipo:                  string(pv.Producto.Tipo),
		CodigoGenerico:        pv.Producto.CodigoGenerico,
		PLU:                   pv.Producto.PLU,
		PrecioVentaCentavos:   pv.Producto.PrecioVentaCentavos,
		PrecioKgCentavos:      pv.Producto.PrecioKgCentavos,
		CostoCentavos:         pv.Producto.CostoCentavos,
		CostoReal:             pv.Producto.CostoReal,
		UnidadesPorPack:       pv.UnidadesPorPack,
		PrecioPackCentavos:    pv.PrecioPackCentavos,
	}
}

func aProductoPanel(p catservicio.ProductoPanel) dominio.ProductoPanel {
	return dominio.ProductoPanel{
		ProductoID:          p.ProductoID,
		Nombre:              p.Nombre,
		Tipo:                string(p.Tipo),
		CodigoGenerico:      p.CodigoGenerico,
		PLU:                 p.PLU,
		PrecioVentaCentavos: p.PrecioVentaCentavos,
		PrecioKgCentavos:    p.PrecioKgCentavos,
		CategoriaID:         p.CategoriaID,
		CategoriaNombre:     p.CategoriaNombre,
		RubroID:             p.RubroID,
		RubroNombre:         p.RubroNombre,
		Activo:              p.Activo,
		FotoURL:             catdominio.URLFoto(p.ProductoID, p.FotoPath),
		SinBotonEnCaja:      p.SinBotonEnCaja,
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
	return aProductoTicket(pv, a.svc.StockGlobal()), true, nil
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
	return aProductoTicket(pv, a.svc.StockGlobal()), true, nil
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
	return aProductoTicket(pv, a.svc.StockGlobal()), true, nil
}

// BuscarActivoPorPLU busca un producto activo por PLU (100–399).
func (a *Adaptador) BuscarActivoPorPLU(ctx context.Context, q db.Ejecutor, plu int64) (dominio.ProductoTicket, bool, error) {
	pv, ok, err := a.svc.BuscarActivoPorPLU(ctx, q, plu)
	if err != nil {
		return dominio.ProductoTicket{}, false, traducirError(err)
	}
	if !ok {
		return dominio.ProductoTicket{}, false, nil
	}
	return aProductoTicket(pv, a.svc.StockGlobal()), true, nil
}

// BuscarActivoPorID busca un producto activo por ID.
func (a *Adaptador) BuscarActivoPorID(ctx context.Context, q db.Ejecutor, id int64) (dominio.ProductoTicket, bool, error) {
	pv, ok, err := a.svc.BuscarActivoPorID(ctx, q, id)
	if err != nil {
		return dominio.ProductoTicket{}, false, traducirError(err)
	}
	if !ok {
		return dominio.ProductoTicket{}, false, nil
	}
	return aProductoTicket(pv, a.svc.StockGlobal()), true, nil
}

// PacksDeProducto lista los códigos del producto con precio de pack y esas unidades.
func (a *Adaptador) PacksDeProducto(ctx context.Context, q db.Ejecutor, id, unidadesPorPack int64) ([]dominio.PackTicket, error) {
	codigos, err := a.svc.CodigosProductoEn(ctx, q, id)
	if err != nil {
		return nil, traducirError(err)
	}
	var packs []dominio.PackTicket
	for _, c := range codigos {
		if c.UnidadesPorPack == unidadesPorPack && c.PrecioPackCentavos != nil {
			packs = append(packs, dominio.PackTicket{Codigo: c.Codigo, PrecioCentavos: *c.PrecioPackCentavos})
		}
	}
	return packs, nil
}

// ListarProductosPanel lista los genéricos y pesables activos del catálogo para armar el panel lateral.
func (a *Adaptador) ListarProductosPanel(ctx context.Context, q db.Ejecutor) ([]dominio.ProductoPanel, error) {
	lista, err := a.svc.ListarProductosPanel(ctx, q)
	if err != nil {
		return nil, traducirError(err)
	}
	out := make([]dominio.ProductoPanel, 0, len(lista))
	for _, p := range lista {
		out = append(out, aProductoPanel(p))
	}
	return out, nil
}

// LeerProductosPanelPorIDs lee la ficha de panel para los productos indicados (conserva dados de baja).
func (a *Adaptador) LeerProductosPanelPorIDs(ctx context.Context, q db.Ejecutor, ids []int64) ([]dominio.ProductoPanel, error) {
	lista, err := a.svc.LeerProductosPanelPorIDs(ctx, q, ids)
	if err != nil {
		return nil, traducirError(err)
	}
	out := make([]dominio.ProductoPanel, 0, len(lista))
	for _, p := range lista {
		out = append(out, aProductoPanel(p))
	}
	return out, nil
}

// NombreGrupo devuelve el nombre del grupo de precio del producto.
func (a *Adaptador) NombreGrupo(ctx context.Context, q db.Ejecutor, productoID int64) (string, error) {
	n, err := a.svc.NombreGrupoEn(ctx, q, productoID)
	return n, traducirError(err)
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
		IVAPB:               d.IVAPB,
		GrupoPrecioID:       d.GrupoPrecioID,
		ConfirmarDiferencia: d.ConfirmarDiferencia,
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

// BuscarProductos busca en el catálogo por texto (A, M, B; RF-01).
func (a *Adaptador) BuscarProductos(ctx context.Context, q db.Ejecutor, f dominio.FiltroBusqueda) (dominio.ResultadoBusqueda, error) {
	r, err := a.svc.BuscarProductos(ctx, q, catservicio.FiltroBusqueda{
		Tipo:    catdominio.TipoBusqueda(f.Tipo),
		Texto:   f.Texto,
		TurnoID: f.TurnoID,
	})
	if err != nil {
		return dominio.ResultadoBusqueda{}, traducirError(err)
	}
	out := dominio.ResultadoBusqueda{Filas: make([]dominio.FilaBusqueda, 0, len(r.Filas)), HayMas: r.HayMas}
	for _, fl := range r.Filas {
		out.Filas = append(out.Filas, dominio.FilaBusqueda{
			ControlaStockEfectivo: fl.ControlaStockEfectivo,
			StockMilesimas:        fl.StockMilesimas,
			ProductoID:            fl.ProductoID,
			Nombre:                fl.Nombre,
			Marca:                 fl.Marca,
			Tipo:                  string(fl.Tipo),
			PrecioVentaCentavos:   fl.PrecioVentaCentavos,
			PrecioKgCentavos:      fl.PrecioKgCentavos,
			CodigoGenerico:        fl.CodigoGenerico,
			PLU:                   fl.PLU,
			Referencia:            fl.Referencia,
			Codigo:                fl.Codigo,
			CodigoExacto:          fl.CodigoExacto,
			UnidadesPorPack:       fl.UnidadesPorPack,
			PrecioPackCentavos:    fl.PrecioPackCentavos,
			RubroNombre:           fl.RubroNombre,
			CategoriaNombre:       fl.CategoriaNombre,
		})
	}
	return out, nil
}
