package herramientas

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	catdominio "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/compras_ia/dominio"
	condominio "pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
)

// Lo que falta, lo que vence y lo que se tiró (T-NUE-156).

const (
	maxFilasFalta  = 60
	maxFilasVence  = 80
	maxFilasMerma  = 60
	maxDiasVence   = maxDiasRango
	diasVenceComun = 7
	motivoOtro     = "Otro"
)

// Vencimientos es la lectura de catalogo/servicio de lo que vence.
type Vencimientos interface {
	ProductosQueVencen(ctx context.Context, dias int) ([]catdominio.Producto, error)
}

// Mermas es la lectura de contabilidad/servicio de las bajas.
type Mermas interface {
	ListarMermas(ctx context.Context, desde, hasta string) ([]condominio.MermaConsumo, condominio.ResumenMermas, error)
}

// --- que_falta ---

type dtoFalta struct {
	ProductoID int64  `json:"producto_id"`
	Producto   string `json:"producto"`
	Proveedor  string `json:"proveedor,omitempty"`
	Anotado    string `json:"anotado,omitempty"`
	Stock      string `json:"stock,omitempty"`
	AvisarCon  string `json:"avisar_con,omitempty"`
	Sugerido   string `json:"pedir_sugerido"`
}

type dtoQueFalta struct {
	DiasMirados    int        `json:"dias_de_ventas_mirados"`
	AnotadosTotal  int        `json:"anotados_total"`
	BajoMinimoTot  int        `json:"bajo_minimo_total"`
	PorVentasTotal int        `json:"por_ventas_total"`
	Anotados       []dtoFalta `json:"anotados"`
	BajoMinimo     []dtoFalta `json:"bajo_minimo"`
	// PorVentas va al final: es lo primero que se corta si el resultado pasa del tope.
	PorVentas []dtoFalta `json:"para_reponer_por_ventas"`
}

func unidadDe(t catdominio.Tipo) string {
	if t == catdominio.TipoPesable {
		return "kg"
	}
	return "u"
}

func queFalta(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrQueFalta,
		"Qué falta o queda poco y hay que reponer, con su proveedor: lo que alguien anotó como «Se acabó» o «Queda poco», lo que está en el stock mínimo o por debajo, y lo que conviene pedir según lo vendido.",
		nil,
		func(ctx context.Context, _ dominio.Argumentos) (dominio.Resultado, error) {
			rep, err := d.Reposiciones.Reposicion(ctx, 0, 0)
			if err != nil {
				return dominio.Resultado{}, err
			}
			out := dtoQueFalta{DiasMirados: rep.Dias, Anotados: []dtoFalta{}, BajoMinimo: []dtoFalta{}, PorVentas: []dtoFalta{}}
			sumar := func(proveedor string, items []catdominio.ItemReposicion) {
				for _, it := range items {
					u := unidadDe(it.Tipo)
					f := dtoFalta{ProductoID: it.ProductoID, Producto: it.Nombre, Proveedor: proveedor, Sugerido: cantidadTexto(it.CantidadSugerida, u)}
					if it.StockMilesimas != nil {
						f.Stock = cantidadTexto(*it.StockMilesimas, u)
					}
					if it.StockMinimoMilesimas != nil {
						f.AvisarCon = cantidadTexto(*it.StockMinimoMilesimas, u)
					}
					switch {
					case it.Anotado != nil:
						f.Anotado = "Queda poco"
						if it.Anotado.Nivel == catdominio.NivelAcabado {
							f.Anotado = "Se acabó"
						}
						out.Anotados = append(out.Anotados, f)
					case it.StockMilesimas != nil && it.StockMinimoMilesimas != nil && *it.StockMilesimas <= *it.StockMinimoMilesimas:
						out.BajoMinimo = append(out.BajoMinimo, f)
					case it.CantidadSugerida > 0:
						out.PorVentas = append(out.PorVentas, f)
					}
				}
			}
			for _, g := range rep.Grupos {
				sumar(sinNumerosLargos(g.ProveedorNombre), g.Items)
			}
			sumar("", rep.SinProveedor)
			out.AnotadosTotal, out.BajoMinimoTot, out.PorVentasTotal = len(out.Anotados), len(out.BajoMinimo), len(out.PorVentas)
			var r1, r2, r3 bool
			out.Anotados, r1 = recortar(out.Anotados, maxFilasFalta)
			out.BajoMinimo, r2 = recortar(out.BajoMinimo, maxFilasFalta)
			out.PorVentas, r3 = recortar(out.PorVentas, maxFilasFalta)
			return dominio.Resultado{Datos: out, Filas: len(out.Anotados) + len(out.BajoMinimo) + len(out.PorVentas), Recortado: r1 || r2 || r3}, nil
		})
}

// --- vencimientos ---

type dtoVence struct {
	ProductoID int64  `json:"producto_id"`
	Producto   string `json:"producto"`
	Vence      string `json:"vence"`
	Dias       int    `json:"dias_para_vencer"`
	Stock      string `json:"stock,omitempty"`
}

type dtoVencimientos struct {
	Dias          int        `json:"dias_mirados"`
	VencidosTotal int        `json:"vencidos_total"`
	PorVencer     int        `json:"por_vencer_total"`
	Vencidos      []dtoVence `json:"vencidos"`
	Proximos      []dtoVence `json:"por_vencer"`
}

func vencimientos(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrVencimientos,
		"Productos vencidos y los que vencen en los próximos días (dias de 1 a 92, por defecto 7), según la fecha cargada en cada producto.",
		[]dominio.Parametro{{Nombre: "dias", Descripcion: "cuántos días hacia adelante", Tipo: dominio.TipoEntero, Min: 1, Max: maxDiasVence}},
		func(ctx context.Context, a dominio.Argumentos) (dominio.Resultado, error) {
			dias := int(entero(a, "dias", diasVenceComun))
			ps, err := d.Vencimientos.ProductosQueVencen(ctx, dias)
			if err != nil {
				return dominio.Resultado{}, err
			}
			hoy := hoyLocal(d.Reloj)
			out := dtoVencimientos{Dias: dias, Vencidos: []dtoVence{}, Proximos: []dtoVence{}}
			for _, p := range ps {
				if p.VenceEl == nil {
					continue
				}
				f, err := time.Parse(time.DateOnly, *p.VenceEl)
				if err != nil {
					continue
				}
				v := dtoVence{ProductoID: p.ID, Producto: p.Nombre, Vence: *p.VenceEl, Dias: int(f.Sub(hoy).Hours() / 24)}
				if p.ControlaStockEfectivo {
					v.Stock = cantidadTexto(p.StockMilesimas, unidadDe(p.Tipo))
				}
				if v.Dias < 0 {
					out.Vencidos = append(out.Vencidos, v)
				} else {
					out.Proximos = append(out.Proximos, v)
				}
			}
			orden := func(x, y dtoVence) int {
				return cmp.Or(cmp.Compare(x.Vence, y.Vence), cmp.Compare(x.Producto, y.Producto))
			}
			slices.SortFunc(out.Vencidos, orden)
			slices.SortFunc(out.Proximos, orden)
			out.VencidosTotal, out.PorVencer = len(out.Vencidos), len(out.Proximos)
			var r1, r2 bool
			out.Vencidos, r1 = recortar(out.Vencidos, maxFilasVence)
			out.Proximos, r2 = recortar(out.Proximos, maxFilasVence)
			return dominio.Resultado{Datos: out, Filas: len(out.Vencidos) + len(out.Proximos), Recortado: r1 || r2}, nil
		})
}

// --- mermas ---

// motivosFijos son los botones de la pantalla. Lo escrito a mano no viaja: puede traer nombres o instrucciones.
var motivosFijos = []string{"Vencido", "Roto", "En mal estado", "Uso del local"}

func motivoSeguro(m string) string {
	for _, f := range motivosFijos {
		if strings.EqualFold(strings.TrimSpace(m), f) {
			return f
		}
	}
	return motivoOtro
}

type dtoMotivo struct {
	Motivo        string `json:"motivo"`
	Bajas         int    `json:"bajas"`
	CostoCentavos int64  `json:"costo_centavos"`
	Costo         string `json:"costo"`
}

type dtoMermaProducto struct {
	ProductoID    int64  `json:"producto_id"`
	Producto      string `json:"producto"`
	Motivo        string `json:"motivo"`
	Cantidad      string `json:"cantidad"`
	CostoCentavos int64  `json:"costo_centavos"`
	Costo         string `json:"costo"`
}

type dtoMermas struct {
	Desde                 string             `json:"desde"`
	Hasta                 string             `json:"hasta"`
	CostoTotalCentavos    int64              `json:"costo_total_centavos"`
	CostoTotal            string             `json:"costo_total"`
	MermaCentavos         int64              `json:"perdida_centavos"`
	Merma                 string             `json:"perdida"`
	ConsumoCentavos       int64              `json:"consumo_interno_centavos"`
	Consumo               string             `json:"consumo_interno"`
	Estimado              bool               `json:"estimada"`
	PorMotivo             []dtoMotivo        `json:"por_motivo"`
	PorProductoYSuMotivos []dtoMermaProducto `json:"por_producto"`
}

func mermas(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrMermas,
		"Mermas y consumo interno de un período (hasta 92 días): lo que se tiró o se usó en el local, con su costo, por motivo y por producto.",
		[]dominio.Parametro{pDesde, pHasta},
		func(ctx context.Context, a dominio.Argumentos) (dominio.Resultado, error) {
			desde, hasta, err := rango(a)
			if err != nil {
				return dominio.Resultado{}, err
			}
			lista, res, err := d.Mermas.ListarMermas(ctx, desde, hasta)
			if err != nil {
				return dominio.Resultado{}, err
			}
			type clave struct {
				producto int64
				motivo   string
			}
			porMotivo := map[string]*dtoMotivo{}
			porProducto := map[clave]*dtoMermaProducto{}
			cantidades := map[clave]dinero.Milesimas{}
			unidades := map[clave]string{}
			for _, m := range lista {
				costo, err := m.Costo()
				if err != nil {
					return dominio.Resultado{}, err
				}
				motivo := motivoSeguro(m.Motivo)
				pm := porMotivo[motivo]
				if pm == nil {
					pm = &dtoMotivo{Motivo: motivo}
					porMotivo[motivo] = pm
				}
				pm.Bajas++
				pm.CostoCentavos += int64(costo)
				k := clave{m.ProductoID, motivo}
				pp := porProducto[k]
				if pp == nil {
					pp = &dtoMermaProducto{ProductoID: m.ProductoID, Producto: m.Producto, Motivo: motivo}
					porProducto[k] = pp
					unidades[k] = "u"
					if m.Pesable {
						unidades[k] = "kg"
					}
				}
				pp.CostoCentavos += int64(costo)
				cantidades[k] += m.Cantidad
			}
			out := dtoMermas{Desde: desde, Hasta: hasta,
				CostoTotalCentavos: int64(res.CostoTotal), CostoTotal: texto(res.CostoTotal),
				MermaCentavos: int64(res.CostoMerma), Merma: texto(res.CostoMerma),
				ConsumoCentavos: int64(res.CostoConsumo), Consumo: texto(res.CostoConsumo), Estimado: res.CostoEstimado,
				PorMotivo: []dtoMotivo{}, PorProductoYSuMotivos: []dtoMermaProducto{}}
			for _, p := range porMotivo {
				p.Costo = texto(dinero.Centavos(p.CostoCentavos))
				out.PorMotivo = append(out.PorMotivo, *p)
			}
			slices.SortFunc(out.PorMotivo, func(x, y dtoMotivo) int {
				return cmp.Or(cmp.Compare(y.CostoCentavos, x.CostoCentavos), cmp.Compare(x.Motivo, y.Motivo))
			})
			for k, p := range porProducto {
				p.Cantidad = cantidadTexto(cantidades[k], unidades[k])
				p.Costo = texto(dinero.Centavos(p.CostoCentavos))
				out.PorProductoYSuMotivos = append(out.PorProductoYSuMotivos, *p)
			}
			slices.SortFunc(out.PorProductoYSuMotivos, func(x, y dtoMermaProducto) int {
				return cmp.Or(cmp.Compare(y.CostoCentavos, x.CostoCentavos), cmp.Compare(x.Producto, y.Producto), cmp.Compare(x.Motivo, y.Motivo))
			})
			var rec bool
			out.PorProductoYSuMotivos, rec = recortar(out.PorProductoYSuMotivos, maxFilasMerma)
			return dominio.Resultado{Datos: out, Filas: len(out.PorProductoYSuMotivos), Recortado: rec}, nil
		})
}
