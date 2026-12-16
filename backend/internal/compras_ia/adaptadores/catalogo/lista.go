package catalogo

import (
	"context"

	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/compras_ia/servicio"
)

// tandaRevision es el tope de líneas por RevisarCostos del catálogo.
const tandaRevision = 200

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
	out := make([]servicio.RevisionLista, len(consultas))
	for desde := 0; desde < len(consultas); desde += tandaRevision {
		hasta := min(desde+tandaRevision, len(consultas))
		lineas := make([]catservicio.LineaRevisionCosto, 0, hasta-desde)
		for _, c := range consultas[desde:hasta] {
			lineas = append(lineas, catservicio.LineaRevisionCosto{ProductoID: c.ProductoID, CostoUnitario: c.CostoUnitario})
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
	mejores := map[int64]*servicio.MejorCotizacion{}
	for i, c := range consultas {
		m, visto := mejores[c.ProductoID]
		if !visto {
			var err error
			if m, err = l.mejorOtra(ctx, proveedorID, c.ProductoID); err != nil {
				return nil, err
			}
			mejores[c.ProductoID] = m
		}
		out[i].MejorOtra = m
	}
	return out, nil
}

// mejorOtra es la cotización más barata por unidad de un proveedor distinto al dado, o nil.
func (l *Lista) mejorOtra(ctx context.Context, proveedorID, productoID int64) (*servicio.MejorCotizacion, error) {
	cmps, err := l.svc.CompararListas(ctx, catservicio.FiltroComparacion{ProductoID: productoID})
	if err != nil {
		return nil, traducirCompra(err)
	}
	for _, c := range cmps {
		for _, k := range c.Cotizaciones { // de la más barata a la más cara
			if k.ProveedorID != proveedorID {
				return &servicio.MejorCotizacion{ProveedorID: k.ProveedorID, ProveedorNombre: k.ProveedorNombre,
					CostoUnitarioCentavos: k.CostoUnitarioCentavos, VigenciaDesde: k.VigenciaDesde}, nil
			}
		}
	}
	return nil, nil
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
		VigenciaDesde: p.VigenciaDesde, Items: items,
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
