package dominio

import (
	"fmt"
	"strconv"
	"time"

	"pos/backend/internal/shared/dinero"
)

// FilaInformeVentas es un renglón de la vista impresa. Con Detalle, el rótulo
// va en su propio renglón y el detalle a la izquierda del importe.
type FilaInformeVentas struct {
	Rotulo        string
	Detalle       string
	MontoCentavos dinero.Centavos
}

// DatosInformeVentas es el informe de ventas impreso (RF-64, T-DIS-04): los
// totales del período y una vista. Desde y Hasta son días locales; Impreso va
// en UTC y se imprime en Buenos Aires.
type DatosInformeVentas struct {
	Vista                  string // título de la vista ("Por medio")
	Desde, Hasta           time.Time
	Impreso                time.Time
	Tickets                int
	VentasCentavos         dinero.Centavos
	DevolucionesCentavos   dinero.Centavos
	NetoCentavos           dinero.Centavos
	TicketPromedioCentavos dinero.Centavos
	Filas                  []FilaInformeVentas
}

// ImpresoInformeVentas compone y codifica el informe (un corte, sin pulso).
func ImpresoInformeVentas(d DatosInformeVentas, columnas int) ([]byte, error) {
	ls, err := ComponerInformeVentas(d, columnas)
	if err != nil {
		return nil, err
	}
	return CodificarLineas(ls), nil
}

// ComponerInformeVentas arma el informe a 42 o 48 columnas: título, vista,
// período, totales y las filas de la vista. RF-64, T-DIS-04.
func ComponerInformeVentas(d DatosInformeVentas, columnas int) ([]Linea, error) {
	if err := validarColumnas(columnas); err != nil {
		return nil, fmt.Errorf("componer informe: %w", err)
	}
	n := columnas
	dia := func(t time.Time) string { return t.Format("02/01/2006") }
	fila := func(izq string, c dinero.Centavos) Linea {
		return izquierda(dosColumnas(izq, dinero.FormatearImpreso(c), n))
	}
	l := []Linea{
		{Texto: "INFORME DE VENTAS", Alineacion: AlinearCentro, Negrita: true},
	}
	if v := normalizar(d.Vista); v != "" {
		l = append(l, Linea{Texto: recortar(v, n), Alineacion: AlinearCentro})
	}
	l = append(l,
		separadorLinea(n),
		izquierda(dosColumnas("Desde", dia(d.Desde), n)),
		izquierda(dosColumnas("Hasta", dia(d.Hasta), n)),
		izquierda(dosColumnas("Impreso", fechaImpresa(d.Impreso), n)),
		separadorLinea(n),
		izquierda(dosColumnas("Ventas", strconv.Itoa(d.Tickets), n)),
		fila("Vendido", d.VentasCentavos),
		fila("Devoluciones", d.DevolucionesCentavos),
		Linea{Texto: dosColumnas("Neto", dinero.FormatearImpreso(d.NetoCentavos), n), Negrita: true},
		fila("Ticket promedio", d.TicketPromedioCentavos),
		separadorLinea(n),
	)
	if len(d.Filas) == 0 {
		l = append(l, izquierda("Sin ventas en el período"))
	}
	for _, f := range d.Filas {
		if f.Detalle == "" {
			l = append(l, fila(normalizar(f.Rotulo), f.MontoCentavos))
			continue
		}
		l = append(l,
			izquierda(recortar(normalizar(f.Rotulo), n)),
			fila("  "+normalizar(f.Detalle), f.MontoCentavos),
		)
	}
	return append(l, separadorLinea(n)), nil
}
