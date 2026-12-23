package herramientas

import (
	"cmp"
	"context"
	"slices"
	"time"

	"pos/backend/internal/compras_ia/dominio"
	posdominio "pos/backend/internal/pos/dominio"
	posservicio "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
)

// Informes es la lectura de pos/servicio que usa el asistente.
type Informes interface {
	InformeVentas(ctx context.Context, desde, hasta string) (posdominio.Informe, error)
	Rentabilidad(ctx context.Context, desde, hasta string) (posservicio.ResultadoRentabilidad, error)
}

// Buscador es la búsqueda por nombre del consultor de precios (RF-30); no exige turno.
type Buscador interface {
	BuscarParaConsultor(ctx context.Context, texto string) (posdominio.ResultadoBusqueda, error)
}

type dtoDiaVentas struct {
	Fecha                string `json:"fecha"`
	Tickets              int    `json:"tickets"`
	VentasCentavos       int64  `json:"ventas_centavos"`
	Ventas               string `json:"ventas"`
	DevolucionesCentavos int64  `json:"devoluciones_centavos"`
	Devoluciones         string `json:"devoluciones"`
	NetoCentavos         int64  `json:"neto_centavos"`
	Neto                 string `json:"neto"`
}

type dtoMonto struct {
	Nombre        string `json:"nombre"`
	MontoCentavos int64  `json:"monto_centavos"`
	Monto         string `json:"monto"`
}

type dtoVentas struct {
	Desde                  string     `json:"desde"`
	Hasta                  string     `json:"hasta"`
	Tickets                int        `json:"tickets"`
	VentasCentavos         int64      `json:"ventas_centavos"`
	Ventas                 string     `json:"ventas"`
	DevolucionesCentavos   int64      `json:"devoluciones_centavos"`
	Devoluciones           string     `json:"devoluciones"`
	NetoCentavos           int64      `json:"neto_centavos"`
	Neto                   string     `json:"neto"`
	TicketPromedioCentavos int64      `json:"ticket_promedio_centavos"`
	TicketPromedio         string     `json:"ticket_promedio"`
	Medios                 []dtoMonto `json:"medios"`
	Rubros                 []dtoMonto `json:"rubros"`
	// Dias va al final: en períodos largos el resultado se corta por el final (MaxResultadoBytes) y los
	// totales por medio y por rubro no se pueden perder.
	Dias []dtoDiaVentas `json:"dias"`
}

func ventasResumen(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrVentasResumen,
		"Resumen de ventas de un período (hasta 92 días): totales, por día, por medio de cobro y por rubro. Importes en centavos y en texto.",
		[]dominio.Parametro{pDesde, pHasta},
		func(ctx context.Context, a dominio.Argumentos) (dominio.Resultado, error) {
			desde, hasta, err := rango(a)
			if err != nil {
				return dominio.Resultado{}, err
			}
			inf, err := d.Informes.InformeVentas(ctx, desde, hasta)
			if err != nil {
				return dominio.Resultado{}, err
			}
			out := dtoVentas{
				Desde: desde, Hasta: hasta, Tickets: inf.Tickets,
				VentasCentavos: int64(inf.VentasCentavos), Ventas: texto(inf.VentasCentavos),
				DevolucionesCentavos: int64(inf.DevolucionesCentavos), Devoluciones: texto(inf.DevolucionesCentavos),
				NetoCentavos: int64(inf.NetoCentavos), Neto: texto(inf.NetoCentavos),
				TicketPromedioCentavos: int64(inf.TicketPromedioCentavos), TicketPromedio: texto(inf.TicketPromedioCentavos),
				Dias: []dtoDiaVentas{}, Medios: []dtoMonto{}, Rubros: []dtoMonto{},
			}
			for _, f := range inf.Dias {
				out.Dias = append(out.Dias, dtoDiaVentas{
					Fecha: f.Fecha, Tickets: f.Tickets,
					VentasCentavos: int64(f.VentasCentavos), Ventas: texto(f.VentasCentavos),
					DevolucionesCentavos: int64(f.DevolucionesCentavos), Devoluciones: texto(f.DevolucionesCentavos),
					NetoCentavos: int64(f.NetoCentavos), Neto: texto(f.NetoCentavos),
				})
			}
			for _, m := range inf.Medios {
				// El fiado (deuda de clientes) y las señas de envases no salen (RN-24).
				if m.Medio == posdominio.MedioFiado || m.Medio == posdominio.MedioSenasEnvases {
					continue
				}
				out.Medios = append(out.Medios, dtoMonto{Nombre: string(m.Medio), MontoCentavos: int64(m.MontoCentavos), Monto: texto(m.MontoCentavos)})
			}
			for _, r := range inf.Rubros {
				out.Rubros = append(out.Rubros, dtoMonto{Nombre: r.Nombre, MontoCentavos: int64(r.MontoCentavos), Monto: texto(r.MontoCentavos)})
			}
			return dominio.Resultado{Datos: out, Filas: len(out.Dias)}, nil
		})
}

// --- productos_mas_vendidos (el ranking de RF-22, sin recalcular) ---

type dtoProductoVendido struct {
	ProductoID        *int64 `json:"producto_id,omitempty"`
	Producto          string `json:"producto"`
	Unidad            string `json:"unidad,omitempty"`
	CantidadMilesimas int64  `json:"cantidad_milesimas,omitempty"`
	Cantidad          string `json:"cantidad,omitempty"`
	MontoCentavos     int64  `json:"monto_centavos"`
	Monto             string `json:"monto"`
}

type dtoMasVendidos struct {
	Desde     string               `json:"desde"`
	Hasta     string               `json:"hasta"`
	Productos []dtoProductoVendido `json:"productos"`
}

func productosMasVendidos(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrProductosMasVendidos,
		"Productos más vendidos de los últimos días, ordenados por monto vendido (unidades y monto). dias de 1 a 31 (por defecto 7), limite de 1 a 50 (por defecto 10).",
		[]dominio.Parametro{
			{Nombre: "dias", Descripcion: "cuántos días hacia atrás contando hoy", Tipo: dominio.TipoEntero, Min: 1, Max: 31},
			{Nombre: "limite", Descripcion: "cuántos productos", Tipo: dominio.TipoEntero, Min: 1, Max: 50},
		},
		func(ctx context.Context, a dominio.Argumentos) (dominio.Resultado, error) {
			dias, limite := entero(a, "dias", 7), int(entero(a, "limite", 10))
			hoy := hoyLocal(d.Reloj)
			desde, hasta := hoy.AddDate(0, 0, -int(dias)+1).Format(time.DateOnly), hoy.Format(time.DateOnly)
			r, err := d.Informes.Rentabilidad(ctx, desde, hasta)
			if err != nil {
				return dominio.Resultado{}, err
			}
			filas := unirSinProducto(r.Productos)
			slices.SortStableFunc(filas, func(x, y dtoProductoVendido) int {
				return cmp.Or(cmp.Compare(y.MontoCentavos, x.MontoCentavos), cmp.Compare(x.Producto, y.Producto))
			})
			filas, recortado := recortar(filas, limite)
			return dominio.Resultado{Datos: dtoMasVendidos{Desde: desde, Hasta: hasta, Productos: filas}, Filas: len(filas), Recortado: recortado}, nil
		})
}

// unirSinProducto proyecta las filas y junta las que no tienen producto (texto
// libre del cajero, devoluciones sin detalle) en una sola: su nombre no sale.
func unirSinProducto(ps []posdominio.FilaProductoRentabilidad) []dtoProductoVendido {
	out := make([]dtoProductoVendido, 0, len(ps))
	var varios *dtoProductoVendido
	for _, p := range ps {
		if p.ProductoID == nil {
			if varios == nil {
				varios = &dtoProductoVendido{Producto: sinProducto}
			}
			varios.MontoCentavos += int64(p.MontoCentavos)
			continue
		}
		id := *p.ProductoID
		out = append(out, dtoProductoVendido{
			ProductoID: &id, Producto: p.Nombre, Unidad: p.Unidad,
			CantidadMilesimas: int64(p.CantidadMilesimas), Cantidad: cantidadTexto(p.CantidadMilesimas, p.Unidad),
			MontoCentavos: int64(p.MontoCentavos), Monto: texto(p.MontoCentavos),
		})
	}
	if varios != nil {
		varios.Monto = texto(dinero.Centavos(varios.MontoCentavos))
		out = append(out, *varios)
	}
	return out
}

// --- rentabilidad ---

type dtoImportesRent struct {
	MontoCentavos    int64  `json:"monto_centavos"`
	Monto            string `json:"monto"`
	CostoCentavos    int64  `json:"costo_centavos"`
	Costo            string `json:"costo"`
	GananciaCentavos int64  `json:"ganancia_centavos"`
	Ganancia         string `json:"ganancia"`
	ComisionCentavos int64  `json:"comision_centavos"`
	Comision         string `json:"comision"`
	NetaCentavos     int64  `json:"neta_centavos"`
	Neta             string `json:"neta"`
	Estimada         bool   `json:"estimada"`
}

func importesRent(i posdominio.ImportesRentabilidad) dtoImportesRent {
	return dtoImportesRent{
		MontoCentavos: int64(i.MontoCentavos), Monto: texto(i.MontoCentavos),
		CostoCentavos: int64(i.CostoCentavos), Costo: texto(i.CostoCentavos),
		GananciaCentavos: int64(i.GananciaCentavos), Ganancia: texto(i.GananciaCentavos),
		ComisionCentavos: int64(i.ComisionCentavos), Comision: texto(i.ComisionCentavos),
		NetaCentavos: int64(i.NetaCentavos), Neta: texto(i.NetaCentavos),
		Estimada: i.GananciaEstimada || i.ComisionEstimada,
	}
}

type dtoFilaRent struct {
	ProductoID *int64 `json:"producto_id,omitempty"`
	Nombre     string `json:"nombre"`
	dtoImportesRent
}

type dtoRentabilidad struct {
	Desde     string          `json:"desde"`
	Hasta     string          `json:"hasta"`
	Totales   dtoImportesRent `json:"totales"`
	Rubros    []dtoFilaRent   `json:"rubros"`
	Productos []dtoFilaRent   `json:"productos"`
}

func rentabilidad(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrRentabilidad,
		"Rentabilidad neta de un período (hasta 92 días): venta, costo, ganancia, comisión de cobro y ganancia neta; por rubro y por producto (los 20 mejores por ganancia neta).",
		[]dominio.Parametro{pDesde, pHasta},
		func(ctx context.Context, a dominio.Argumentos) (dominio.Resultado, error) {
			desde, hasta, err := rango(a)
			if err != nil {
				return dominio.Resultado{}, err
			}
			r, err := d.Informes.Rentabilidad(ctx, desde, hasta)
			if err != nil {
				return dominio.Resultado{}, err
			}
			out := dtoRentabilidad{Desde: desde, Hasta: hasta, Totales: importesRent(r.Totales), Rubros: []dtoFilaRent{}, Productos: []dtoFilaRent{}}
			for _, f := range r.Rubros {
				out.Rubros = append(out.Rubros, dtoFilaRent{Nombre: f.Nombre, dtoImportesRent: importesRent(f.ImportesRentabilidad)})
			}
			var varios *posdominio.ImportesRentabilidad
			for _, f := range r.Productos {
				if f.ProductoID == nil {
					if varios == nil {
						varios = &posdominio.ImportesRentabilidad{}
					}
					sumarRent(varios, f.ImportesRentabilidad)
					continue
				}
				id := *f.ProductoID
				out.Productos = append(out.Productos, dtoFilaRent{ProductoID: &id, Nombre: f.Nombre, dtoImportesRent: importesRent(f.ImportesRentabilidad)})
			}
			if varios != nil {
				out.Productos = append(out.Productos, dtoFilaRent{Nombre: sinProducto, dtoImportesRent: importesRent(*varios)})
				// Se reubica por su ganancia neta (el orden del ranking) antes de recortar.
				slices.SortStableFunc(out.Productos, func(x, y dtoFilaRent) int { return cmp.Compare(y.NetaCentavos, x.NetaCentavos) })
			}
			out.Rubros, _ = recortar(out.Rubros, maxFilasRank)
			var rec bool
			out.Productos, rec = recortar(out.Productos, maxFilasRank)
			return dominio.Resultado{Datos: out, Filas: len(out.Productos), Recortado: rec}, nil
		})
}

func sumarRent(dst *posdominio.ImportesRentabilidad, o posdominio.ImportesRentabilidad) {
	dst.MontoCentavos += o.MontoCentavos
	dst.CostoCentavos += o.CostoCentavos
	dst.GananciaCentavos += o.GananciaCentavos
	dst.ComisionCentavos += o.ComisionCentavos
	dst.NetaCentavos += o.NetaCentavos
	dst.GananciaEstimada = dst.GananciaEstimada || o.GananciaEstimada
	dst.ComisionEstimada = dst.ComisionEstimada || o.ComisionEstimada
}
