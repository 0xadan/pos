package dominio

import (
	"strconv"
	"time"

	"pos/backend/internal/shared/dinero"
)

// FilaVistaInforme es un renglón de una vista del informe para imprimir
// (T-DIS-04). Detalle va debajo del rótulo, junto al importe.
type FilaVistaInforme struct {
	Rotulo        string
	Detalle       string
	MontoCentavos dinero.Centavos
}

// titulosVista son las vistas del informe (RF-64) con su título impreso.
var titulosVista = map[string]string{
	"dia":      "Por día",
	"medio":    "Por medio",
	"producto": "Por producto",
	"rubro":    "Por rubro",
}

// rotulosMedioInforme es el texto de cada medio en el CSV y en el impreso.
var rotulosMedioInforme = map[MedioPago]string{
	MedioEfectivo:     "Efectivo",
	"TRANSFERENCIA":   "Transferencia",
	"QR":              "QR",
	"TARJETA":         "Tarjeta",
	MedioFiado:        "Fiado",
	MedioSenasEnvases: "Señas y envases",
}

// RotuloMedioInforme devuelve el texto de un medio en el informe (RF-64).
func RotuloMedioInforme(m MedioPago) string {
	if r, ok := rotulosMedioInforme[m]; ok {
		return r
	}
	return string(m)
}

// TituloVistaInforme devuelve el título de la vista; false si no existe.
func TituloVistaInforme(vista string) (string, bool) {
	t, ok := titulosVista[vista]
	return t, ok
}

// FilasVistaInforme arma los renglones impresos de una vista, en el mismo
// orden que el JSON y el CSV (RF-64, T-DIS-04). Vista desconocida: nil.
func FilasVistaInforme(inf Informe, vista string) []FilaVistaInforme {
	var filas []FilaVistaInforme
	switch vista {
	case "dia":
		for _, f := range inf.Dias {
			rotulo := f.Fecha
			if t, err := time.Parse(time.DateOnly, f.Fecha); err == nil {
				rotulo = t.Format("02/01/2006")
			}
			detalle := strconv.Itoa(f.Tickets) + " ventas"
			if f.Tickets == 1 {
				detalle = "1 venta"
			}
			filas = append(filas, FilaVistaInforme{Rotulo: rotulo, Detalle: detalle, MontoCentavos: f.NetoCentavos})
		}
	case "medio":
		for _, f := range inf.Medios {
			filas = append(filas, FilaVistaInforme{Rotulo: RotuloMedioInforme(f.Medio), MontoCentavos: f.MontoCentavos})
		}
	case "producto":
		for _, f := range inf.Productos {
			fila := FilaVistaInforme{Rotulo: f.Nombre, MontoCentavos: f.MontoCentavos}
			if f.Unidad != "" {
				fila.Detalle = dinero.FormatearCantidadCSV(f.CantidadMilesimas) + " " + f.Unidad
			}
			filas = append(filas, fila)
		}
	case "rubro":
		for _, f := range inf.Rubros {
			filas = append(filas, FilaVistaInforme{Rotulo: f.Nombre, MontoCentavos: f.MontoCentavos})
		}
	}
	return filas
}
