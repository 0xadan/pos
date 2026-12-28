package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// DatosEtiqueta es lo que lleva la etiqueta de góndola (RF-15). En PESABLE,
// PrecioCentavos es el precio por kg. CodigoBarras es el EAN ya elegido por
// el catálogo ("" = sin barra).
type DatosEtiqueta struct {
	Nombre              string
	Pesable             bool
	PrecioCentavos      dinero.Centavos
	CodigoBarras        string
	PrecioActualizadoEn time.Time
	// Precio por kilo o litro («kilo», «litro»; "" = no lleva).
	PorMedidaCentavos dinero.Centavos
	Medida            string
}

// renglonesNombreEtiqueta es el máximo de renglones del nombre (hueco 12).
const renglonesNombreEtiqueta = 2

// ImpresoEtiqueta devuelve los bytes ESC/POS de una etiqueta (un corte). RF-15.
func ImpresoEtiqueta(d DatosEtiqueta, columnas int) ([]byte, error) {
	ls, err := ComponerEtiqueta(d, columnas)
	if err != nil {
		return nil, err
	}
	return CodificarLineas(ls), nil
}

// ComponerEtiqueta arma la etiqueta centrada: nombre en negrita (2 renglones
// como máximo), precio con doble alto y ancho (en PESABLE "$x/kg" y debajo
// "$y/100 g", mitad lejos de cero), "Precio al dd/mm/aaaa" en Buenos Aires y
// el código de barras al final si hay. RF-15.
func ComponerEtiqueta(d DatosEtiqueta, columnas int) ([]Linea, error) {
	if err := validarColumnas(columnas); err != nil {
		return nil, err
	}
	centro := func(l Linea) Linea { l.Alineacion = AlinearCentro; return l }
	var ls []Linea
	for _, r := range partirPorPalabra(normalizar(d.Nombre), columnas, renglonesNombreEtiqueta) {
		ls = append(ls, centro(Linea{Texto: r, Negrita: true}))
	}
	grande := func(s string) Linea {
		return centro(Linea{Texto: recortar(s, columnas/2), DobleAlto: true, DobleAncho: true})
	}
	if d.Pesable {
		ls = append(ls, grande(dinero.FormatearImpreso(d.PrecioCentavos)+"/kg"))
		por100, err := dinero.MultiplicarDividir(int64(d.PrecioCentavos), 1, 10)
		if err != nil {
			return nil, err
		}
		ls = append(ls, centro(Linea{Texto: recortar(dinero.FormatearImpreso(dinero.Centavos(por100))+"/100 g", columnas)}))
	} else {
		ls = append(ls, grande(dinero.FormatearImpreso(d.PrecioCentavos)))
		if d.Medida != "" {
			ls = append(ls, centro(Linea{Texto: recortar(dinero.FormatearImpreso(d.PorMedidaCentavos)+" por "+d.Medida, columnas)}))
		}
	}
	ls = append(ls, centro(Linea{Texto: "Precio al " + d.PrecioActualizadoEn.In(locBuenosAires).Format("02/01/2006")}))
	if d.CodigoBarras != "" {
		ls = append(ls, centro(Linea{Barras: d.CodigoBarras}))
	}
	return ls, nil
}
