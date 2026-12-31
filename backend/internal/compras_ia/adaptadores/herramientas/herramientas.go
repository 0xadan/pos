// Package herramientas son las 19 funciones de lectura y las 4 de borrador del asistente IA
// (RF-82, RN-24). Cada una habla con un servicio de otro módulo a través de una
// interfaz angosta con métodos de solo lectura y devuelve un DTO de lista
// blanca: nunca el tipo del dominio, así un campo nuevo del servicio no llega
// al modelo sin que alguien lo agregue acá. Los importes viajan como
// `*_centavos` (entero) y como texto ya formateado con shared/dinero.
package herramientas

import (
	"context"
	"errors"
	"fmt"
	"time"
	_ "time/tzdata" // la zona de Argentina va dentro del binario

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/reloj"
)

// Topes de filas que ve el modelo.
const (
	maxDiasRango   = 92
	maxFilasBuscar = 20
	maxFilasHist   = 50
	maxFilasEtiq   = 100
	maxFilasOfer   = 50
	maxFilasCompra = 100
	maxFilasRank   = 20
	maxComparar    = 50
	diasComparar   = 90
	sinProducto    = "Sin producto / varios"
)

var zona = reloj.ZonaAR()

// herramienta es una función de lectura declarada con una función.
type herramienta struct {
	decl dominio.Declaracion
	fn   func(context.Context, dominio.Argumentos) (dominio.Resultado, error)
}

func (h herramienta) Declaracion() dominio.Declaracion { return h.decl }

func (h herramienta) Ejecutar(ctx context.Context, a dominio.Argumentos) (dominio.Resultado, error) {
	return h.fn(ctx, a)
}

func nueva(nombre, desc string, ps []dominio.Parametro, fn func(context.Context, dominio.Argumentos) (dominio.Resultado, error)) dominio.Herramienta {
	return herramienta{decl: dominio.Declaracion{Nombre: nombre, Descripcion: desc, Clase: dominio.ClaseLectura, Parametros: ps}, fn: fn}
}

// Dependencias son las interfaces angostas (solo lectura) de cada servicio.
type Dependencias struct {
	Informes Informes
	Buscador Buscador
	Catalogo Catalogo
	Compras  Compras
	Ofertas  Ofertas
	Cobros   Cobros
	Turnos   Turnos
	Reloj    reloj.Reloj
	// Borradores del asistente (RF-83, T-PC6-09).
	Etiquetas       Etiquetador
	OfertasBorrador OfertasBorrador
	Reposiciones    Reposiciones
	Boletas         LectorBoletas
	// Lecturas de T-NUE-156.
	Vencimientos Vencimientos
	Agenda       Agenda
	Mermas       Mermas
	Deudores     Deudores
	Topes        Topes
	Cuentas      Cuentas
}

// Todas devuelve las 23 funciones (19 de lectura y 4 de borrador), siempre declaradas, en orden estable.
func Todas(d Dependencias) []dominio.Herramienta {
	return []dominio.Herramienta{
		ventasResumen(d), productosMasVendidos(d), buscarProducto(d), historialPrecioCosto(d),
		etiquetasPendientes(d), ofertasVigentes(d), cobrosRecibidos(d), cajaTurnoActual(d),
		rentabilidad(d), comprasResumen(d), compararCostos(d), armarCartel(d),
		queFalta(d), vencimientos(d), ventasHoraYDia(d), mermas(d), pagosPendientes(d), fiadoTotales(d), facturadoVsTope(d),
		encolarEtiquetas(d), proponerOferta(d), cargarBoleta(d), armarReposicion(d),
	}
}

func fechaP(nombre, desc string) dominio.Parametro {
	return dominio.Parametro{Nombre: nombre, Descripcion: desc, Tipo: dominio.TipoFecha, Obligatorio: true}
}

var (
	pDesde = fechaP("desde", "primer día, AAAA-MM-DD (hora de Argentina)")
	pHasta = fechaP("hasta", "último día incluido, AAAA-MM-DD")
)

func args(f string, a ...any) error {
	return fmt.Errorf("%w: %s", dominio.ErrArgumentosInvalidos, fmt.Sprintf(f, a...))
}

// rango valida desde ≤ hasta y a lo sumo 92 días.
func rango(a dominio.Argumentos) (desde, hasta string, err error) {
	desde, hasta = a.Fecha("desde"), a.Fecha("hasta")
	d, e1 := time.Parse(time.DateOnly, desde)
	h, e2 := time.Parse(time.DateOnly, hasta)
	if err := errors.Join(e1, e2); err != nil {
		return "", "", args("fechas")
	}
	if h.Before(d) {
		return "", "", args("hasta es anterior a desde")
	}
	if h.Sub(d) > (maxDiasRango-1)*24*time.Hour {
		return "", "", args("el período no puede pasar de %d días", maxDiasRango)
	}
	return desde, hasta, nil
}

func hoyLocal(r reloj.Reloj) time.Time {
	n := r.Ahora().In(zona)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

func entero(a dominio.Argumentos, n string, porDefecto int64) int64 {
	if v, ok := a.Entero(n); ok {
		return v
	}
	return porDefecto
}

func fechaHora(t time.Time) string { return t.In(zona).Format("2006-01-02 15:04") }

func dia(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(zona).Format(time.DateOnly)
}

func texto(c dinero.Centavos) string { return dinero.FormatearPantalla(c) }

func cantidadTexto(m dinero.Milesimas, unidad string) string {
	s := dinero.FormatearCantidadCSV(m)
	if unidad != "" {
		s += " " + unidad
	}
	return s
}

func recortar[T any](xs []T, max int) ([]T, bool) {
	if len(xs) > max {
		return xs[:max], true
	}
	return xs, false
}
