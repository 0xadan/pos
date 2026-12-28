package dominio

import (
	"fmt"
	"strconv"
	"time"

	"pos/backend/internal/shared/dinero"
)

// FilaDeudor es un cliente en la lista impresa de deudores.
type FilaDeudor struct {
	Nombre     string
	Debe       dinero.Centavos
	Hasta30    dinero.Centavos
	De31a60    dinero.Centavos
	Mas60      dinero.Centavos
	Vencido    dinero.Centavos
	PasoLimite bool
}

// DatosDeudores es la lista impresa (T-NUE-47, RF-71, RF-86).
type DatosDeudores struct {
	Titulo  string // «Todos», «Vencidos» o «Pasaron el límite»
	Impreso time.Time
	Filas   []FilaDeudor
}

// ImpresoDeudores compone y codifica la lista (un corte, sin pulso).
func ImpresoDeudores(d DatosDeudores, columnas int) ([]byte, error) {
	ls, err := ComponerDeudores(d, columnas)
	if err != nil {
		return nil, err
	}
	return CodificarLineas(ls), nil
}

// ComponerDeudores arma la lista a 42 o 48 columnas: por cliente lo que debe, su antigüedad y lo que tiene vencido, y
// los totales.
func ComponerDeudores(d DatosDeudores, columnas int) ([]Linea, error) {
	if err := validarColumnas(columnas); err != nil {
		return nil, fmt.Errorf("componer deudores: %w", err)
	}
	n := columnas
	monto := func(izq string, c dinero.Centavos) Linea {
		return izquierda(dosColumnas(izq, dinero.FormatearImpreso(c), n))
	}
	l := []Linea{
		{Texto: "DEUDORES", Alineacion: AlinearCentro, Negrita: true},
		{Texto: recortar(normalizar(d.Titulo), n), Alineacion: AlinearCentro},
		izquierda(dosColumnas("Impreso", fechaImpresa(d.Impreso), n)),
		separadorLinea(n),
	}
	if len(d.Filas) == 0 {
		return append(l, izquierda("Nadie te debe nada."), separadorLinea(n)), nil
	}
	var total FilaDeudor
	tramos := func(f FilaDeudor) {
		for _, t := range []struct {
			rotulo string
			monto  dinero.Centavos
		}{{"  Hasta 30 días", f.Hasta30}, {"  31 a 60 días", f.De31a60}, {"  Más de 60 días", f.Mas60}} {
			if t.monto > 0 {
				l = append(l, monto(t.rotulo, t.monto))
			}
		}
	}
	for _, f := range d.Filas {
		l = append(l, Linea{Texto: dosColumnas(normalizar(f.Nombre), dinero.FormatearImpreso(f.Debe), n), Negrita: true})
		tramos(f)
		if f.Vencido > 0 {
			l = append(l, monto("  Vencido", f.Vencido))
		}
		if f.PasoLimite {
			l = append(l, izquierda("  Pasó su límite"))
		}
		total.Debe += f.Debe
		total.Hasta30 += f.Hasta30
		total.De31a60 += f.De31a60
		total.Mas60 += f.Mas60
	}
	rotulo := "Total · " + strconv.Itoa(len(d.Filas)) + " clientes"
	if len(d.Filas) == 1 {
		rotulo = "Total · 1 cliente"
	}
	l = append(l, separadorLinea(n), Linea{Texto: dosColumnas(rotulo, dinero.FormatearImpreso(total.Debe), n), Negrita: true})
	tramos(total)
	return append(l, separadorLinea(n)), nil
}
