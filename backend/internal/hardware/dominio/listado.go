package dominio

import (
	"fmt"
	"time"
)

// FilaListado es un renglón de un informe impreso: el rótulo y, a la derecha, el valor ya formateado. Con Detalle, el
// rótulo va en su propio renglón y el detalle a la izquierda del valor.
type FilaListado struct {
	Rotulo, Detalle, Valor string
}

// DatosListado es un informe impreso a pedido (ganancia, mermas, movimientos): resumen y renglones. Desde y Hasta son
// días locales; Impreso va en UTC y se imprime en Buenos Aires.
type DatosListado struct {
	Titulo                string
	Desde, Hasta, Impreso time.Time
	Resumen, Filas        []FilaListado
	Vacio                 string // texto si no hay renglones
}

// ImpresoListado compone y codifica el informe (un corte, sin pulso).
func ImpresoListado(d DatosListado, columnas int) ([]byte, error) {
	ls, err := ComponerListado(d, columnas)
	if err != nil {
		return nil, err
	}
	return CodificarLineas(ls), nil
}

// ComponerListado arma el informe a 42 o 48 columnas.
func ComponerListado(d DatosListado, columnas int) ([]Linea, error) {
	if err := validarColumnas(columnas); err != nil {
		return nil, fmt.Errorf("componer informe: %w", err)
	}
	n := columnas
	dia := func(t time.Time) string { return t.Format("02/01/2006") }
	l := []Linea{
		{Texto: recortar(normalizar(d.Titulo), n), Alineacion: AlinearCentro, Negrita: true},
		separadorLinea(n),
		izquierda(dosColumnas("Desde", dia(d.Desde), n)),
		izquierda(dosColumnas("Hasta", dia(d.Hasta), n)),
		izquierda(dosColumnas("Impreso", fechaImpresa(d.Impreso), n)),
		separadorLinea(n),
	}
	agregar := func(filas []FilaListado) {
		for _, f := range filas {
			if f.Detalle == "" {
				l = append(l, izquierda(dosColumnas(normalizar(f.Rotulo), f.Valor, n)))
				continue
			}
			l = append(l, izquierda(recortar(normalizar(f.Rotulo), n)),
				izquierda(dosColumnas("  "+normalizar(f.Detalle), f.Valor, n)))
		}
	}
	if len(d.Resumen) > 0 {
		agregar(d.Resumen)
		l = append(l, separadorLinea(n))
	}
	if len(d.Filas) == 0 {
		l = append(l, izquierda(recortar(d.Vacio, n)))
	}
	agregar(d.Filas)
	return append(l, separadorLinea(n)), nil
}
