package dominio

import (
	"fmt"
	"time"

	"pos/backend/internal/shared/dinero"
)

// renglonesTextoLibre es el máximo de renglones de un concepto o un nombre de
// proveedor (80 a 100 caracteres entran en 3 renglones de 42).
const renglonesTextoLibre = 4

// titulosMovimiento son los títulos del ticket interno por MOVIMIENTO_CAJA.tipo.
var titulosMovimiento = map[string]string{
	"RETIRO":         "RETIRO DE CAJA",
	"INGRESO":        "INGRESO A CAJA",
	"PAGO_PROVEEDOR": "PAGO A PROVEEDOR",
}

// DatosMovimiento es lo que lleva el ticket interno de un retiro (R), un
// ingreso (Alt+I) o un pago a proveedor (Y). 11.1, RF-50, RF-69, HU-20.
type DatosMovimiento struct {
	Comercio      Comercio
	Tipo          string // MOVIMIENTO_CAJA.tipo: RETIRO, INGRESO o PAGO_PROVEEDOR
	MontoCentavos dinero.Centavos
	Concepto      string // vacío: sin línea
	Proveedor     string // solo en PAGO_PROVEEDOR
	Operador      string
	FechaHora     time.Time // UTC; se imprime en Buenos Aires
}

// ImpresoMovimiento compone y codifica el ticket interno.
func ImpresoMovimiento(d DatosMovimiento, columnas int) ([]byte, error) {
	lineas, err := ComponerMovimiento(d, columnas)
	if err != nil {
		return nil, err
	}
	return CodificarLineas(lineas), nil
}

// ComponerMovimiento arma las líneas del ticket interno a columnas (42 o
// 48). No es un ticket de venta: sin número ni leyenda fiscal. 11.1.
func ComponerMovimiento(d DatosMovimiento, columnas int) ([]Linea, error) {
	if err := validarColumnas(columnas); err != nil {
		return nil, fmt.Errorf("componer movimiento: %w", err)
	}
	titulo, ok := titulosMovimiento[d.Tipo]
	if !ok {
		return nil, fmt.Errorf("componer movimiento: tipo %q desconocido", d.Tipo)
	}
	n := columnas
	l := encabezadoComercio(d.Comercio, n)
	l = append(l,
		separadorLinea(n),
		Linea{Texto: titulo, Alineacion: AlinearCentro, Negrita: true},
		izquierda(fechaImpresa(d.FechaHora)),
	)
	if op := normalizar(d.Operador); op != "" {
		l = append(l, izquierda(recortar("Operador: "+op, n)))
	}
	l = append(l,
		separadorLinea(n),
		Linea{Texto: dosColumnas("Monto", dinero.FormatearImpreso(d.MontoCentavos), n), Negrita: true},
	)
	if d.Tipo == "PAGO_PROVEEDOR" {
		l = append(l, textoLibre("Proveedor: ", d.Proveedor, n)...)
	}
	l = append(l, textoLibre("Concepto: ", d.Concepto, n)...)
	return append(l, separadorLinea(n)), nil
}

// textoLibre parte "<rotulo><texto>" por palabra; texto vacío: sin líneas.
func textoLibre(rotulo, texto string, n int) []Linea {
	t := normalizar(texto)
	if t == "" {
		return nil
	}
	var l []Linea
	for _, r := range partirPorPalabra(rotulo+t, n, renglonesTextoLibre) {
		l = append(l, izquierda(r))
	}
	return l
}

// fechaImpresa es dd/mm/aaaa hh:mm en Buenos Aires.
func fechaImpresa(t time.Time) string {
	return t.In(locBuenosAires).Format("02/01/2006 15:04")
}
