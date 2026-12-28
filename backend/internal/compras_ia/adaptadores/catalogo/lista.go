package catalogo

import (
	"context"

	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/compras_ia/servicio"
)

// tandaRevision es el tope de líneas por RevisarCostos del catálogo.
const tandaRevision = 200

// tandaComparacion es el tope de productos por consulta de comparación (el catálogo corta en 500).
const tandaComparacion = 400

// Lista implementa servicio.CatalogoLista sobre el servicio del catálogo (T-PC6-01) y traduce sus
// errores a *dominio.ErrorCompra.
type Lista struct {
	svc    *catservicio.Servicio
	boleta *Boleta
}

var _ servicio.CatalogoLista = (*Lista)(nil)

// NuevoLista arma el puente de listas de corredores.
func NuevoLista(svc *catservicio.Servicio) *Lista { return &Lista{svc: svc, boleta: NuevoBoleta(svc)} }

// ProveedorActivo revisa que el proveedor exista y no esté de baja.
func (l *Lista) ProveedorActivo(ctx context.Context, id int64) error {
	return l.boleta.ProveedorActivo(ctx, id)
}

// Cruzar cruza las líneas con el catálogo (mismo criterio que las boletas).
func (l *Lista) Cruzar(ctx context.Context, entradas []servicio.EntradaCruceBoleta) ([]servicio.CruceBoleta, error) {
	return l.boleta.Cruzar(ctx, entradas)
}

// Revisar compara cada costo unitario con el costo vigente (RF-72) y busca la mejor cotización de otro
// proveedor. Solo lectura.
func (l *Lista) Revisar(ctx context.Context, proveedorID int64, consultas []servicio.ConsultaLista) ([]servicio.RevisionLista, error) {
	// RF-17: la comparación usa el precio final. Si el proveedor pasa sus precios sin IVA, se le suman sus
	// impuestos antes de comparar (lo mismo que CompararCotizaciones con una lista que no lo aclara).
	prov, err := l.svc.Proveedor(ctx, proveedorID)
	if err != nil {
		return nil, traducirCompra(err)
	}
	out := make([]servicio.RevisionLista, len(consultas))
	for desde := 0; desde < len(consultas); desde += tandaRevision {
		hasta := min(desde+tandaRevision, len(consultas))
		lineas := make([]catservicio.LineaRevisionCosto, 0, hasta-desde)
		for _, c := range consultas[desde:hasta] {
			costo := c.CostoUnitario
			if imp := prov.Impuestos; imp != nil && imp.CostoSinImpuestos {
				d, err := catdominio.CalcularCostoConImpuestos(costo, imp.IVAPB, imp.OtrosPB)
				if err != nil {
					return nil, traducirCompra(err)
				}
				costo = d.Final
			}
			lineas = append(lineas, catservicio.LineaRevisionCosto{ProductoID: c.ProductoID, CostoUnitario: costo})
		}
		res, err := l.svc.RevisarCostos(ctx, lineas)
		if err != nil {
			return nil, traducirCompra(err)
		}
		for k, r := range res.Revisiones {
			out[desde+k] = servicio.RevisionLista{
				CostoVigenteCentavos: r.CostoAnterior, VariacionGrande: r.VariacionGrande, FactorSospechoso: r.FactorSospechoso,
			}
		}
	}
	ids := make([]int64, 0, len(consultas))
	visto := map[int64]bool{}
	for _, c := range consultas {
		if !visto[c.ProductoID] {
			visto[c.ProductoID] = true
			ids = append(ids, c.ProductoID)
		}
	}
	mejores, err := l.mejoresOtras(ctx, proveedorID, ids)
	if err != nil {
		return nil, err
	}
	for i, c := range consultas {
		out[i].MejorOtra = mejores[c.ProductoID]
	}
	return out, nil
}

// mejoresOtras trae, en tandas por lote de productos (una consulta por tanda, por el índice), la
// cotización más barata por unidad de un proveedor distinto al dado.
func (l *Lista) mejoresOtras(ctx context.Context, proveedorID int64, ids []int64) (map[int64]*servicio.MejorCotizacion, error) {
	out := make(map[int64]*servicio.MejorCotizacion, len(ids))
	for desde := 0; desde < len(ids); desde += tandaComparacion {
		lote := ids[desde:min(desde+tandaComparacion, len(ids))]
		cmps, err := l.svc.CompararListas(ctx, catservicio.FiltroComparacion{ProductoIDs: lote})
		if err != nil {
			return nil, traducirCompra(err)
		}
		for _, c := range cmps {
			for _, k := range c.Cotizaciones { // de la más barata a la más cara
				if k.ProveedorID != proveedorID {
					out[c.ProductoID] = &servicio.MejorCotizacion{ProveedorID: k.ProveedorID, ProveedorNombre: k.ProveedorNombre,
						CostoUnitarioCentavos: k.CostoUnitarioCentavos, VigenciaDesde: k.VigenciaDesde}
					break
				}
			}
		}
	}
	return out, nil
}

// CargaPorToken devuelve la carga de esa lectura, si ya se guardó.
func (l *Lista) CargaPorToken(ctx context.Context, token string) (servicio.CargaGuardada, bool, error) {
	c, ok, err := l.svc.CargaListaPorToken(ctx, token)
	if err != nil || !ok {
		return servicio.CargaGuardada{}, false, traducirCompra(err)
	}
	return aCargaGuardada(c), true, nil
}

// Guardar guarda la carga por el servicio del catálogo (idempotente por clave y hash).
func (l *Lista) Guardar(ctx context.Context, p servicio.PedidoGuardarLista) (servicio.CargaGuardada, bool, error) {
	items := make([]catservicio.ItemListaNuevo, len(p.Lineas))
	for i, x := range p.Lineas {
		items[i] = catservicio.ItemListaNuevo{ProductoID: x.ProductoID, CodigoProveedor: x.CodigoProveedor, Descripcion: x.Descripcion,
			UnidadesPorPack: x.UnidadesPorPack, PrecioCostoCentavos: x.PrecioCostoCentavos, ConfianzaPB: x.ConfianzaPB}
	}
	c, nueva, err := l.svc.GuardarListaProveedor(ctx, catservicio.PedidoLista{
		ClaveSolicitud: p.ClaveSolicitud, ListaToken: p.ListaToken, ProveedorID: p.ProveedorID,
		VigenciaDesde: p.VigenciaDesde, Items: items, PreciosConIVA: p.PreciosConIVA,
	})
	if err != nil {
		return servicio.CargaGuardada{}, false, traducirCompra(err)
	}
	return aCargaGuardada(c), nueva, nil
}

func aCargaGuardada(c catdominio.CargaLista) servicio.CargaGuardada {
	out := servicio.CargaGuardada{
		ID: c.ID, ListaToken: c.ListaToken, ProveedorID: c.ProveedorID, ProveedorNombre: c.ProveedorNombre,
		UsuarioID: c.UsuarioID, VigenciaDesde: c.VigenciaDesde, ItemsGuardados: c.ItemsGuardados, CreatedAt: c.CreatedAt,
	}
	for _, it := range c.Items {
		out.Items = append(out.Items, servicio.ItemGuardado{
			ID: it.ID, ProductoID: it.ProductoID, ProductoNombre: it.ProductoNombre, ProductoTipo: string(it.ProductoTipo),
			CodigoProveedor: it.CodigoProveedor, Descripcion: it.Descripcion, UnidadesPorPack: it.UnidadesPorPack,
			PrecioCostoCentavos: it.PrecioCostoCentavos, CostoUnitarioCentavos: it.CostoUnitarioCentavos,
			VigenciaDesde: it.VigenciaDesde, ConfianzaPB: it.ConfianzaPB,
		})
	}
	return out
}
