package servicio

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

// Informes de Ganancia y de Movimientos de caja impresos a pedido (RF-22, RF-76): misma impresora que el de ventas, sin
// outbox ni pulso de cajón.

// FilaImpresa es un renglón ya formateado.
type FilaImpresa struct{ Rotulo, Detalle, Valor string }

// ListadoImpreso es un informe de resumen y renglones. Desde y Hasta son los días locales pedidos.
type ListadoImpreso struct {
	Titulo                string
	Desde, Hasta, Impreso time.Time
	Resumen, Filas        []FilaImpresa
	Vacio                 string
}

// ImpresoraListados la cumple la impresora de informes que sabe imprimir listados.
type ImpresoraListados interface {
	ImprimirListado(ctx context.Context, d ListadoImpreso) error
}

func (s *Servicio) imprimirListado(ctx context.Context, desde, hasta string, d ListadoImpreso) error {
	imp, ok := s.impInforme.(ImpresoraListados)
	if !ok {
		return &dominio.Error{Codigo: dominio.CodigoNoDisponible, Mensaje: "No hay impresora para el informe."}
	}
	ini, fin, err := rangoDias(desde, hasta)
	if err != nil {
		return err
	}
	if ini == nil || fin == nil {
		return dominio.DatosInvalidos("Elegí desde y hasta qué fecha.")
	}
	d.Desde, d.Hasta, d.Impreso = *ini, fin.AddDate(0, 0, -1), s.ahora()
	if err := imp.ImprimirListado(ctx, d); err != nil {
		slog.Warn("informe: falló la impresión", "error", err)
		return &dominio.Error{Codigo: dominio.CodigoNoDisponible,
			Mensaje: "No se pudo imprimir el informe. Revisá la impresora y probá de nuevo."}
	}
	return nil
}

// PorcentajeTexto escribe puntos básicos con un decimal y coma ("27,2"), truncado.
func PorcentajeTexto(pb dinero.PuntosBasicos) string {
	signo := ""
	if pb < 0 {
		signo, pb = "-", -pb
	}
	return fmt.Sprintf("%s%d,%d", signo, pb/100, pb%100/10)
}

// MargenNetoTexto es la ganancia neta sobre lo vendido; "" si no se vendió.
func MargenNetoTexto(i dominio.ImportesRentabilidad) string {
	if i.MontoCentavos <= 0 {
		return ""
	}
	pb, err := dinero.ProporcionPB(i.NetaCentavos, i.MontoCentavos)
	if err != nil {
		return ""
	}
	return PorcentajeTexto(pb)
}

// cantidadTexto es la cantidad vendida con su unidad ("1,25 kg").
func cantidadTexto(m dinero.Milesimas, unidad string) string {
	return strings.TrimSpace(dinero.FormatearCantidadCSV(m) + " " + unidad)
}

// ImprimirRentabilidad imprime la ganancia del período: totales y la neta de cada producto. RF-22.
func (s *Servicio) ImprimirRentabilidad(ctx context.Context, desde, hasta string) error {
	res, err := s.Rentabilidad(ctx, desde, hasta)
	if err != nil {
		return err
	}
	t := res.Totales
	ganancia := "Ganancia"
	if t.GananciaEstimada || t.ComisionEstimada {
		ganancia = "Ganancia (estimada)"
	}
	d := ListadoImpreso{Titulo: "GANANCIA", Vacio: "Sin ventas en el período", Resumen: []FilaImpresa{
		{Rotulo: "Vendido", Valor: dinero.FormatearImpreso(t.MontoCentavos)},
		{Rotulo: "Costo", Valor: dinero.FormatearImpreso(t.CostoCentavos)},
		{Rotulo: "Comisiones", Valor: dinero.FormatearImpreso(t.ComisionCentavos)},
		{Rotulo: ganancia, Valor: dinero.FormatearImpreso(t.NetaCentavos)},
	}}
	if m := MargenNetoTexto(t); m != "" {
		d.Resumen = append(d.Resumen, FilaImpresa{Rotulo: "Margen", Valor: m + " %"})
	}
	for _, p := range res.Productos {
		d.Filas = append(d.Filas, FilaImpresa{Rotulo: p.Nombre, Detalle: cantidadTexto(p.CantidadMilesimas, p.Unidad),
			Valor: dinero.FormatearImpreso(p.NetaCentavos)})
	}
	return s.imprimirListado(ctx, desde, hasta, d)
}

// ImprimirControl imprime los movimientos de caja del período. RF-76.
func (s *Servicio) ImprimirControl(ctx context.Context, desde, hasta string) error {
	inf, err := s.InformeControl(ctx, desde, hasta)
	if err != nil {
		return err
	}
	d := ListadoImpreso{Titulo: "MOVIMIENTOS DE CAJA", Vacio: "Sin movimientos en el período", Resumen: resumenControl(inf)}
	for _, e := range inf.Eventos {
		detalle := e.Usuario
		if e.Motivo != "" {
			detalle += " - " + e.Motivo
		}
		valor := ""
		if e.MontoCentavos != 0 {
			valor = dinero.FormatearImpreso(e.MontoCentavos)
		}
		d.Filas = append(d.Filas, FilaImpresa{Rotulo: e.FechaHora.In(zonaInformes).Format("02/01 15:04") + " " + dominio.RotuloControl(e.Tipo),
			Detalle: detalle, Valor: valor})
	}
	return s.imprimirListado(ctx, desde, hasta, d)
}

func resumenControl(inf dominio.InformeControl) []FilaImpresa {
	return []FilaImpresa{
		{Rotulo: "Cajón sin venta", Valor: strconv.Itoa(inf.Cajones)},
		{Rotulo: "Tickets cancelados", Valor: strconv.Itoa(inf.Cancelados) + " - " + dinero.FormatearImpreso(inf.CanceladoCentavos)},
		{Rotulo: "Devoluciones", Valor: strconv.Itoa(inf.Anulaciones) + " - " + dinero.FormatearImpreso(inf.AnuladoCentavos)},
		{Rotulo: "Descuentos", Valor: strconv.Itoa(inf.Descuentos) + " - " + dinero.FormatearImpreso(inf.DescontadoCentavos)},
	}
}
