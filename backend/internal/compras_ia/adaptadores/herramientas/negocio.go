package herramientas

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	catservicio "pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/compras_ia/dominio"
	condominio "pos/backend/internal/contabilidad/dominio"
	fisservicio "pos/backend/internal/fiscal/servicio"
	pagdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/dinero"
)

// Ventas por hora y día, pagos a proveedores, fiado en totales y facturado contra el tope (T-NUE-156).

const maxFilasPagos = 100

// Agenda es la lectura de catalogo/servicio de los pagos anotados.
type Agenda interface {
	Pagos(ctx context.Context, f catservicio.FiltroPagos) ([]catservicio.PagoVista, error)
}

// Deudores es la lectura de contabilidad/servicio de quién debe; de acá solo salen sumas.
type Deudores interface {
	ListarDeudores(ctx context.Context, minDias int, orden string) ([]condominio.Deudor, error)
}

// Topes es la lectura de fiscal/servicio del tope anual.
type Topes interface {
	ResumenTopes(ctx context.Context) (fisservicio.ResumenTope, error)
}

// Cuentas es la lectura de pagos/servicio de las cuentas de cobro.
type Cuentas interface {
	ListarCuentas(ctx context.Context, incluirBajas bool, medio string) ([]pagdominio.CuentaCobro, error)
}

// --- ventas_por_hora_y_dia ---

type dtoDiaSemana struct {
	Dia              string `json:"dia"`
	DiasEnElPeriodo  int    `json:"dias_en_el_periodo"`
	Ventas           int    `json:"ventas"`
	NetoCentavos     int64  `json:"neto_centavos"`
	Neto             string `json:"neto"`
	PromedioCentavos int64  `json:"neto_promedio_por_dia_centavos"`
	Promedio         string `json:"neto_promedio_por_dia"`
}

type dtoHora struct {
	Hora         string `json:"hora"`
	Ventas       int    `json:"ventas"`
	NetoCentavos int64  `json:"neto_centavos"`
	Neto         string `json:"neto"`
}

type dtoHoraYDia struct {
	Desde      string         `json:"desde"`
	Hasta      string         `json:"hasta"`
	PorDiaSema []dtoDiaSemana `json:"por_dia_de_la_semana"`
	PorHora    []dtoHora      `json:"por_hora"`
}

var nombresDias = [7]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}

func ventasHoraYDia(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrVentasHoraYDia,
		"En qué horas y qué días de la semana se vende más en un período (hasta 92 días): cantidad de ventas e importe neto por hora del día y por día de la semana.",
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
			var cuantos, ventas [7]int
			var neto [7]int64
			ini, e1 := time.Parse(time.DateOnly, desde)
			fin, e2 := time.Parse(time.DateOnly, hasta)
			if e1 != nil || e2 != nil {
				return dominio.Resultado{}, args("fechas")
			}
			// Los días que todavía no llegaron no cuentan para el promedio.
			if hoy := hoyLocal(d.Reloj); fin.After(hoy) {
				fin = hoy
			}
			for x := ini; !x.After(fin); x = x.AddDate(0, 0, 1) {
				cuantos[x.Weekday()]++
			}
			for _, f := range inf.Dias {
				x, err := time.Parse(time.DateOnly, f.Fecha)
				if err != nil {
					continue
				}
				ventas[x.Weekday()] += f.Tickets
				neto[x.Weekday()] += int64(f.NetoCentavos)
			}
			out := dtoHoraYDia{Desde: desde, Hasta: hasta, PorDiaSema: []dtoDiaSemana{}, PorHora: []dtoHora{}}
			for _, w := range []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday, time.Saturday, time.Sunday} {
				if cuantos[w] == 0 {
					continue
				}
				prom, err := dinero.MultiplicarDividir(neto[w], 1, int64(cuantos[w]))
				if err != nil {
					return dominio.Resultado{}, err
				}
				out.PorDiaSema = append(out.PorDiaSema, dtoDiaSemana{Dia: nombresDias[w], DiasEnElPeriodo: cuantos[w], Ventas: ventas[w],
					NetoCentavos: neto[w], Neto: texto(dinero.Centavos(neto[w])), PromedioCentavos: prom, Promedio: texto(dinero.Centavos(prom))})
			}
			for h, n := range inf.NetoPorHora {
				if n == 0 && inf.TicketsPorHora[h] == 0 {
					continue
				}
				out.PorHora = append(out.PorHora, dtoHora{Hora: fmt.Sprintf("%02d a %02d", h, h+1), Ventas: inf.TicketsPorHora[h],
					NetoCentavos: int64(n), Neto: texto(n)})
			}
			return dominio.Resultado{Datos: out, Filas: len(out.PorDiaSema) + len(out.PorHora)}, nil
		})
}

// --- pagos_pendientes ---

type dtoPagoProveedor struct {
	Proveedor     string `json:"proveedor"`
	MontoCentavos int64  `json:"monto_centavos"`
	Monto         string `json:"monto"`
	Vence         string `json:"vence"`
	Dias          int    `json:"dias_para_vencer"`
	Mensual       bool   `json:"mensual"`
}

type dtoPagos struct {
	Cantidad        int                `json:"cantidad"`
	TotalCentavos   int64              `json:"total_centavos"`
	Total           string             `json:"total"`
	Vencidos        int                `json:"vencidos"`
	VencidoCentavos int64              `json:"total_vencido_centavos"`
	Vencido         string             `json:"total_vencido"`
	Pagos           []dtoPagoProveedor `json:"pagos"`
}

const topeAgenda = 500

// pagosPendientes no manda el concepto: es texto libre.
func pagosPendientes(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrPagosPendientes,
		"Pagos pendientes a proveedores, del que vence primero al último: cuánto, cuándo vence y cuánto hay vencido.",
		nil,
		func(ctx context.Context, _ dominio.Argumentos) (dominio.Resultado, error) {
			ps, err := d.Agenda.Pagos(ctx, catservicio.FiltroPagos{Estado: "PENDIENTE", Limite: topeAgenda})
			if err != nil {
				return dominio.Resultado{}, err
			}
			hoy := hoyLocal(d.Reloj)
			out := dtoPagos{Cantidad: len(ps), Pagos: []dtoPagoProveedor{}}
			for _, p := range ps {
				dias := 0
				if f, err := time.Parse(time.DateOnly, p.Vence); err == nil {
					dias = int(f.Sub(hoy).Hours() / 24)
				}
				out.TotalCentavos += int64(p.Monto)
				if dias < 0 {
					out.Vencidos++
					out.VencidoCentavos += int64(p.Monto)
				}
				out.Pagos = append(out.Pagos, dtoPagoProveedor{Proveedor: sinNumerosLargos(p.ProveedorNombre), MontoCentavos: int64(p.Monto),
					Monto: texto(p.Monto), Vence: p.Vence, Dias: dias, Mensual: p.RepiteDia > 0})
			}
			out.Total, out.Vencido = texto(dinero.Centavos(out.TotalCentavos)), texto(dinero.Centavos(out.VencidoCentavos))
			slices.SortStableFunc(out.Pagos, func(x, y dtoPagoProveedor) int { return cmp.Compare(x.Vence, y.Vence) })
			var rec bool
			out.Pagos, rec = recortar(out.Pagos, maxFilasPagos)
			return dominio.Resultado{Datos: out, Filas: len(out.Pagos), Recortado: rec || len(ps) == topeAgenda}, nil
		})
}

// --- fiado_totales ---

type dtoImporte struct {
	Centavos int64  `json:"centavos"`
	Texto    string `json:"texto"`
}

func importe(c dinero.Centavos) dtoImporte { return dtoImporte{int64(c), texto(c)} }

// minimoDeClientes: un importe que componen menos clientes que estos es casi el saldo de una persona (RN-24).
const minimoDeClientes = 3

const (
	avisoMuyPocos = "Hay menos de 3 clientes con deuda: son muy pocos para dar totales."
	avisoOmitidos = "Algunos importes no se informan porque los componen menos de 3 clientes. No los calcules ni los estimes."
)

// dtoFiado: un campo ausente es uno que no se informa.
type dtoFiado struct {
	MuyPocos           bool        `json:"muy_pocos_clientes,omitempty"`
	Clientes           *int        `json:"clientes_con_deuda,omitempty"`
	Total              *dtoImporte `json:"deuda_total,omitempty"`
	ClientesConVencido *int        `json:"clientes_con_deuda_vencida,omitempty"`
	Vencido            *dtoImporte `json:"deuda_vencida,omitempty"`
	Hasta30            *dtoImporte `json:"de_0_a_30_dias,omitempty"`
	De31a60            *dtoImporte `json:"de_31_a_60_dias,omitempty"`
	Mas60              *dtoImporte `json:"mas_de_60_dias,omitempty"`
	Aviso              string      `json:"aviso,omitempty"`
}

// reservado dice si un importe compuesto por n clientes no se puede informar.
func reservado(n int) bool { return n > 0 && n < minimoDeClientes }

// resumenFiado suma sin dejar deducir lo de pocos: tampoco restando del total ni entre vencido y tramos.
func resumenFiado(ds []condominio.Deudor) dtoFiado {
	if len(ds) < minimoDeClientes {
		return dtoFiado{MuyPocos: true, Aviso: avisoMuyPocos}
	}
	var total, vencido dinero.Centavos
	var tramos [3]dinero.Centavos
	var deTramo [3]int
	// Partes de cada tramo, vencida y sin vencer: lo que se podría sacar restando vencido y tramos.
	var deParte [3][2]int
	conVencido, sinVencer := 0, 0
	for _, x := range ds {
		a := x.Cliente.Antiguedad
		total += x.Cliente.SaldoCentavos
		vencido += a.VencidoCentavos
		if a.VencidoCentavos > 0 {
			conVencido++
		}
		if x.Cliente.SaldoCentavos > a.VencidoCentavos {
			sinVencer++
		}
		// Lo vencido es lo más viejo: se reparte desde el tramo de más de 60 días.
		resto := a.VencidoCentavos
		for i, t := range [3]dinero.Centavos{a.TramoMas60Centavos, a.Tramo31a60Centavos, a.Tramo0a30Centavos} {
			tramos[i] += t
			v := max(min(resto, t), 0)
			resto -= v
			if t > 0 {
				deTramo[i]++
			}
			if v > 0 {
				deParte[i][0]++
			}
			if t > v {
				deParte[i][1]++
			}
		}
	}
	cuantos, totalDTO := len(ds), importe(total)
	out := dtoFiado{Clientes: &cuantos, Total: &totalDTO, ClientesConVencido: &conVencido}
	if !reservado(conVencido) && !reservado(sinVencer) {
		v := importe(vencido)
		out.Vencido = &v
	}
	dar := true
	for i := range tramos {
		dar = dar && !reservado(deTramo[i])
		if out.Vencido != nil {
			dar = dar && !reservado(deParte[i][0]) && !reservado(deParte[i][1])
		}
	}
	if dar {
		mas, medio, nuevo := importe(tramos[0]), importe(tramos[1]), importe(tramos[2])
		out.Mas60, out.De31a60, out.Hasta30 = &mas, &medio, &nuevo
	}
	if out.Vencido == nil || !dar {
		out.Aviso = avisoOmitidos
	}
	return out
}

// fiadoTotales solo suma: ni un nombre, ni un id, ni el saldo de una persona.
func fiadoTotales(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrFiadoTotales,
		"Fiado en totales: cuánto se debe en total, cuántos clientes deben, cuánto está vencido y cuánto por antigüedad. No dice quién debe. Con pocos clientes algunos importes no se informan.",
		nil,
		func(ctx context.Context, _ dominio.Argumentos) (dominio.Resultado, error) {
			ds, err := d.Deudores.ListarDeudores(ctx, 0, "")
			if err != nil {
				return dominio.Resultado{}, err
			}
			return dominio.Resultado{Datos: resumenFiado(ds), Filas: 1}, nil
		})
}

// --- facturado_vs_tope ---

type dtoTope struct {
	Cuentas      []string    `json:"cuentas"`
	Categoria    string      `json:"categoria,omitempty"`
	Facturado    dtoImporte  `json:"facturado"`
	EnTramite    dtoImporte  `json:"en_tramite"`
	Tope         *dtoImporte `json:"tope,omitempty"`
	Disponible   *dtoImporte `json:"disponible,omitempty"`
	PorcentajePB int64       `json:"porcentaje_usado_pb"`
	Nivel        string      `json:"nivel"`
}

type dtoTopes struct {
	Desde string    `json:"desde"`
	Hasta string    `json:"hasta"`
	Topes []dtoTope `json:"monotributos"`
}

// facturadoVsTope nombra cada monotributo por sus cuentas de cobro: sin CUIT ni razón social.
func facturadoVsTope(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrFacturadoVsElTope,
		"Lo facturado en los últimos 12 meses contra el tope anual del monotributo, por cada monotributo (identificado por sus cuentas de cobro). El porcentaje viene en puntos básicos (10000 = 100%).",
		nil,
		func(ctx context.Context, _ dominio.Argumentos) (dominio.Resultado, error) {
			res, err := d.Topes.ResumenTopes(ctx)
			if err != nil {
				return dominio.Resultado{}, err
			}
			cs, err := d.Cuentas.ListarCuentas(ctx, false, "")
			if err != nil {
				return dominio.Resultado{}, err
			}
			nombres := map[string][]string{}
			for _, c := range cs {
				nombres[c.CUIT] = append(nombres[c.CUIT], sinNumerosLargos(c.Nombre))
			}
			out := dtoTopes{Desde: res.Desde, Hasta: res.Hasta, Topes: []dtoTope{}}
			for i, c := range res.Cuits {
				t := dtoTope{Cuentas: nombres[c.CUIT], Categoria: c.Categoria, Facturado: importe(c.Facturado),
					EnTramite: importe(c.EnTramite), PorcentajePB: int64(c.Estado.PorcentajePB), Nivel: string(c.Estado.Nivel)}
				if len(t.Cuentas) == 0 {
					t.Cuentas = []string{fmt.Sprintf("Monotributo %d, sin cuenta de cobro", i+1)}
				}
				if c.TopeAnualCentavos != nil {
					tope, libre := importe(*c.TopeAnualCentavos), importe(c.Estado.MargenCentavos)
					t.Tope, t.Disponible = &tope, &libre
				}
				out.Topes = append(out.Topes, t)
			}
			return dominio.Resultado{Datos: out, Filas: len(out.Topes)}, nil
		})
}
