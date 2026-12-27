package catalogo

import (
	"context"
	"errors"

	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
)

// Boleta implementa servicio.CatalogoBoleta sobre el servicio del catálogo (T-PC5-09) y traduce
// sus errores a *dominio.ErrorCompra.
type Boleta struct{ svc *catservicio.Servicio }

var _ servicio.CatalogoBoleta = (*Boleta)(nil)

// NuevoBoleta arma el puente de boletas.
func NuevoBoleta(svc *catservicio.Servicio) *Boleta { return &Boleta{svc: svc} }

// ProveedorActivo revisa que el proveedor exista y no esté de baja.
func (b *Boleta) ProveedorActivo(ctx context.Context, id int64) error {
	if id <= 0 {
		return &dominio.ErrorCompra{Codigo: catdominio.CodigoDatosInvalidos, Mensaje: "Elegí el proveedor."}
	}
	p, err := b.svc.Proveedor(ctx, id)
	if err != nil {
		if errors.Is(err, catdominio.ErrNoExiste) {
			return &dominio.ErrorCompra{Codigo: catdominio.CodigoDatosInvalidos, Mensaje: "Ese proveedor no existe."}
		}
		return traducirCompra(err)
	}
	if !p.Activo {
		return traducirCompra(catdominio.ErrProveedorDeBaja)
	}
	return nil
}

// Cruzar cruza las líneas con el catálogo.
func (b *Boleta) Cruzar(ctx context.Context, entradas []servicio.EntradaCruceBoleta) ([]servicio.CruceBoleta, error) {
	ent := make([]catservicio.EntradaCruce, len(entradas))
	for i, e := range entradas {
		ent[i] = catservicio.EntradaCruce{Codigo: e.Codigo, Descripcion: e.Descripcion}
	}
	res, err := b.svc.CruzarBoleta(ctx, ent)
	if err != nil {
		return nil, traducirCompra(err)
	}
	out := make([]servicio.CruceBoleta, len(res))
	for i, r := range res {
		out[i] = servicio.CruceBoleta{Motivo: r.Motivo}
		if r.Producto != nil {
			out[i].Producto = &servicio.ProductoBoleta{ID: r.Producto.ID, Nombre: r.Producto.Nombre,
				Tipo: string(r.Producto.Tipo), CategoriaID: r.Producto.CategoriaID}
		}
		for _, c := range r.Candidatos {
			out[i].Candidatos = append(out[i].Candidatos, servicio.CandidatoBoleta{ID: c.ID, Nombre: c.Nombre})
		}
	}
	return out, nil
}

// Proponer normaliza cada línea como la compra manual y revisa su costo unitario contra el vigente.
func (b *Boleta) Proponer(ctx context.Context, lineas []servicio.LineaPropuesta) ([]servicio.ResultadoPropuesta, error) {
	out := make([]servicio.ResultadoPropuesta, len(lineas))
	var revisar []catservicio.LineaRevisionCosto
	var cuales []int
	for i, l := range lineas {
		it, err := catdominio.NormalizarLinea(aLineaCompra(servicio.LineaConfirmada{ProductoID: l.ProductoID, Modo: l.Modo,
			CantidadMilesimas: l.CantidadMilesimas, CostoUnitario: l.CostoUnitario, Packs: l.Packs,
			UnidadesPorPack: l.UnidadesPorPack, CostoPack: l.CostoPack}), catdominio.TipoNormal)
		if err != nil {
			continue // sin propuesta; la línea queda dudosa
		}
		out[i].Propuesta = &servicio.PropuestaBoleta{
			Modo: l.Modo, CantidadMilesimas: it.Cantidad, CostoUnitario: it.CostoUnitario,
			Packs: l.Packs, UnidadesPorPack: it.UnidadesPorPack, CostoPack: l.CostoPack,
		}
		if it.CostoUnitario > 0 {
			revisar = append(revisar, catservicio.LineaRevisionCosto{ProductoID: l.ProductoID, CostoUnitario: it.CostoUnitario})
			cuales = append(cuales, i)
		}
	}
	if len(revisar) == 0 {
		return out, nil
	}
	res, err := b.svc.RevisarCostos(ctx, revisar)
	if err != nil {
		return nil, traducirCompra(err)
	}
	for k, i := range cuales {
		r := aRevision(res.Revisiones[k])
		out[i].Revision = &r
	}
	return out, nil
}

// RegistrarCompra guarda la compra BOLETA_IA por el mismo camino que la manual.
func (b *Boleta) RegistrarCompra(ctx context.Context, p servicio.PedidoCompraBoleta) (servicio.CompraBoleta, bool, []servicio.RevisionCosto, error) {
	lineas := make([]catdominio.LineaCompra, len(p.Lineas))
	for i, l := range p.Lineas {
		lineas[i] = aLineaCompra(l)
	}
	archivo := p.ArchivoPath
	var pago *catservicio.PagoDeCompra
	if p.Pago != nil {
		pago = &catservicio.PagoDeCompra{Estado: p.Pago.Estado, Vence: p.Pago.Vence}
	}
	c, nueva, alertas, err := b.svc.RegistrarCompraConAlertas(ctx, catservicio.PedidoCompra{
		ClaveSolicitud: p.ClaveSolicitud, ProveedorID: p.ProveedorID, Fecha: p.Fecha,
		NumeroComprobante: p.NumeroComprobante, AceptarNumeroRepetido: p.AceptarNumeroRepetido,
		Lineas: lineas, Origen: catdominio.OrigenCompraBoletaIA, ArchivoPath: &archivo, PedidoID: p.PedidoID, Pago: pago,
		IVACentavos: p.IVACentavos, PercepcionesCentavos: p.PercepcionesCentavos, DescuentoCentavos: p.DescuentoCentavos,
	})
	if err != nil {
		return servicio.CompraBoleta{}, false, nil, traducirCompra(err)
	}
	out := servicio.CompraBoleta{
		ID: c.ID, ProveedorID: c.ProveedorID, UsuarioID: c.UsuarioID, Fecha: c.Fecha,
		NumeroComprobante: c.NumeroComprobante, TotalCentavos: c.TotalCentavos, Origen: c.Origen,
		ArchivoPath: c.ArchivoPath, PedidoID: c.PedidoID, CreatedAt: c.CreatedAt,
	}
	if c.Pago != nil {
		out.PagoEstado, out.PagoVence = c.Pago.Estado, c.Pago.Vence
	}
	for _, it := range c.Items {
		out.Items = append(out.Items, servicio.ItemCompraBoleta{ProductoID: it.ProductoID, Descripcion: it.Descripcion,
			CantidadMilesimas: it.Cantidad, UnidadesPorPack: it.UnidadesPorPack, CostoUnitario: it.CostoUnitario})
	}
	rs := make([]servicio.RevisionCosto, len(alertas))
	for i, a := range alertas {
		rs[i] = aRevision(a)
	}
	return out, nueva, rs, nil
}

// CompraPorArchivo busca la compra cargada con esa foto; anulada dice que ya no vale.
func (b *Boleta) CompraPorArchivo(ctx context.Context, archivoPath string) (id int64, anulada, ok bool, err error) {
	c, ok, err := b.svc.CompraPorArchivo(ctx, archivoPath)
	if err != nil {
		return 0, false, false, err
	}
	return c.ID, c.Anulada, ok, nil
}

func aLineaCompra(l servicio.LineaConfirmada) catdominio.LineaCompra {
	return catdominio.LineaCompra{
		ProductoID: l.ProductoID, Modo: catdominio.ModoCompra(l.Modo), Cantidad: l.CantidadMilesimas,
		CostoUnitario: l.CostoUnitario, Packs: l.Packs, UnidadesPorPack: l.UnidadesPorPack, CostoPack: l.CostoPack,
		Neto: l.Neto,
	}
}

func aRevision(r catdominio.RevisionCosto) servicio.RevisionCosto {
	return servicio.RevisionCosto{
		ProductoID: r.ProductoID, CostoAnterior: r.CostoAnterior, CostoNuevo: r.CostoNuevo, SubaPB: r.SubaPB, VariacionPB: r.VariacionPB,
		VariacionGrande: r.VariacionGrande, FactorSospechoso: r.FactorSospechoso, AlertaCosto: r.AlertaCosto,
		MargenActualPB: r.MargenActualPB, MargenObjetivoPB: r.MargenObjetivoPB, MargenBajo: r.MargenBajo,
		PrecioVigente: r.PrecioVigente, PrecioSugerido: r.PrecioSugerido,
	}
}

// traducirCompra pasa un error del catálogo a *dominio.ErrorCompra; lo demás sale igual.
func traducirCompra(err error) error {
	if e, ok := errors.AsType[*catdominio.Error](err); ok {
		return &dominio.ErrorCompra{Codigo: e.Codigo, Mensaje: e.Mensaje}
	}
	return err
}
