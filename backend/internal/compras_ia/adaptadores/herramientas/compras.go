package herramientas

import (
	"cmp"
	"context"
	"slices"
	"time"

	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/dinero"
)

// Compras es la lectura de catalogo/servicio de compras y proveedores.
type Compras interface {
	Compras(ctx context.Context, f catservicio.FiltroCompras) ([]catdominio.Compra, error)
	Compra(ctx context.Context, id int64) (catdominio.Compra, error)
	Proveedores(ctx context.Context, incluirBajas bool) ([]catdominio.Proveedor, error)
}

func nombresProveedores(ctx context.Context, c Compras) (map[int64]string, error) {
	ps, err := c.Proveedores(ctx, true)
	if err != nil {
		return nil, err
	}
	m := make(map[int64]string, len(ps))
	for _, p := range ps {
		m[p.ID] = p.Nombre
	}
	return m, nil
}

// comprasVigentes trae las compras del filtro sin las anuladas, que siguen guardadas pero no cuentan (RF-65). Se sacan
// acá, antes de contar, sumar y recortar.
func comprasVigentes(ctx context.Context, c Compras, f catservicio.FiltroCompras) ([]catdominio.Compra, error) {
	cs, err := c.Compras(ctx, f)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(slices.Clone(cs), func(x catdominio.Compra) bool { return x.Anulada }), nil
}

type dtoCompra struct {
	ID            int64  `json:"id"`
	Fecha         string `json:"fecha"`
	Proveedor     string `json:"proveedor"`
	TotalCentavos int64  `json:"total_centavos"`
	Total         string `json:"total"`
}

type dtoPorProveedor struct {
	Proveedor     string `json:"proveedor"`
	Compras       int    `json:"compras"`
	TotalCentavos int64  `json:"total_centavos"`
	Total         string `json:"total"`
}

// dtoComprasResumen: los totales y el resumen van antes que el detalle, que es lo que se corta si el resultado pasa
// del tope que ve el modelo.
type dtoComprasResumen struct {
	Desde         string            `json:"desde"`
	Hasta         string            `json:"hasta"`
	Cantidad      int               `json:"cantidad"`
	TotalCentavos int64             `json:"total_centavos"`
	Total         string            `json:"total"`
	PorProveedor  []dtoPorProveedor `json:"por_proveedor"`
	Compras       []dtoCompra       `json:"compras"`
}

func comprasResumen(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrComprasResumen,
		"Compras a proveedores de un período (hasta 92 días): cada compra (fecha, proveedor, total) y el total por proveedor.",
		[]dominio.Parametro{pDesde, pHasta},
		func(ctx context.Context, a dominio.Argumentos) (dominio.Resultado, error) {
			desde, hasta, err := rango(a)
			if err != nil {
				return dominio.Resultado{}, err
			}
			cs, err := comprasVigentes(ctx, d.Compras, catservicio.FiltroCompras{Desde: desde, Hasta: hasta})
			if err != nil {
				return dominio.Resultado{}, err
			}
			nombres, err := nombresProveedores(ctx, d.Compras)
			if err != nil {
				return dominio.Resultado{}, err
			}
			porProv := map[string]*dtoPorProveedor{}
			var total int64
			filas := make([]dtoCompra, 0, len(cs))
			for _, c := range cs {
				n := nombres[c.ProveedorID]
				if n == "" {
					n = "Proveedor sin nombre"
				}
				total += int64(c.TotalCentavos)
				p := porProv[n]
				if p == nil {
					p = &dtoPorProveedor{Proveedor: n}
					porProv[n] = p
				}
				p.Compras++
				p.TotalCentavos += int64(c.TotalCentavos)
				filas = append(filas, dtoCompra{ID: c.ID, Fecha: c.Fecha, Proveedor: sinNumerosLargos(n), TotalCentavos: int64(c.TotalCentavos), Total: texto(c.TotalCentavos)})
			}
			resumen := make([]dtoPorProveedor, 0, len(porProv))
			for _, p := range porProv {
				p.Proveedor = sinNumerosLargos(p.Proveedor) // recién acá: se agrupa por el nombre entero
				p.Total = texto(dinero.Centavos(p.TotalCentavos))
				resumen = append(resumen, *p)
			}
			slices.SortFunc(resumen, func(x, y dtoPorProveedor) int {
				return cmp.Or(cmp.Compare(y.TotalCentavos, x.TotalCentavos), cmp.Compare(x.Proveedor, y.Proveedor))
			})
			filas, rec := recortar(filas, maxFilasCompra)
			return dominio.Resultado{Datos: dtoComprasResumen{
				Desde: desde, Hasta: hasta, Cantidad: len(cs),
				TotalCentavos: total, Total: texto(dinero.Centavos(total)),
				PorProveedor: resumen, Compras: filas,
			}, Filas: len(filas), Recortado: rec}, nil
		})
}

type dtoCostoProveedor struct {
	Proveedor             string `json:"proveedor"`
	Fecha                 string `json:"fecha"`
	CostoUnitarioCentavos int64  `json:"costo_unitario_centavos"`
	CostoUnitario         string `json:"costo_unitario"`
}

func compararCostos(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrCompararCostos,
		"Último costo unitario de un producto en cada proveedor, mirando las compras de los últimos 90 días (hasta las 50 más nuevas), del más barato al más caro.",
		[]dominio.Parametro{{Nombre: "producto_id", Descripcion: "id del producto", Tipo: dominio.TipoEntero, Obligatorio: true, Min: 1, Max: 1 << 53}},
		func(ctx context.Context, a dominio.Argumentos) (dominio.Resultado, error) {
			pid, _ := a.Entero("producto_id")
			hoy := hoyLocal(d.Reloj)
			desde, hasta := hoy.AddDate(0, 0, -diasComparar+1).Format(time.DateOnly), hoy.Format(time.DateOnly)
			cs, err := comprasVigentes(ctx, d.Compras, catservicio.FiltroCompras{Desde: desde, Hasta: hasta})
			if err != nil {
				return dominio.Resultado{}, err
			}
			cs, rec := recortar(cs, maxComparar) // de la más nueva a la más vieja
			nombres, err := nombresProveedores(ctx, d.Compras)
			if err != nil {
				return dominio.Resultado{}, err
			}
			visto := map[int64]bool{}
			out := []dtoCostoProveedor{}
			for _, c := range cs {
				if visto[c.ProveedorID] {
					continue
				}
				comp, err := d.Compras.Compra(ctx, c.ID)
				if err != nil {
					return dominio.Resultado{}, err
				}
				for _, it := range comp.Items {
					if it.ProductoID != pid {
						continue
					}
					visto[c.ProveedorID] = true
					n := nombres[c.ProveedorID]
					if n == "" {
						n = "Proveedor sin nombre"
					}
					out = append(out, dtoCostoProveedor{Proveedor: sinNumerosLargos(n), Fecha: c.Fecha, CostoUnitarioCentavos: int64(it.CostoUnitario), CostoUnitario: texto(it.CostoUnitario)})
					break
				}
			}
			slices.SortStableFunc(out, func(x, y dtoCostoProveedor) int { return cmp.Compare(x.CostoUnitarioCentavos, y.CostoUnitarioCentavos) })
			return dominio.Resultado{Datos: map[string]any{"producto_id": pid, "desde": desde, "hasta": hasta, "proveedores": out}, Filas: len(out), Recortado: rec}, nil
		})
}
