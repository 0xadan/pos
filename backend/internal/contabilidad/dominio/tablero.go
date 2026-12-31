package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// MedioDelDia es lo vendido con un medio hoy y ayer hasta esta misma hora.
type MedioDelDia struct {
	Medio                     string
	HoyCentavos, AyerCentavos dinero.Centavos
}

// TurnoDelTablero es el turno abierto. Lo vendido es lo mismo que dice su Cierre X.
type TurnoDelTablero struct {
	Operador        string // quien lo abrió
	Apertura        time.Time
	VendidoCentavos dinero.Centavos
}

// Tablero es el día del negocio para el celular del Dueño (RF-79). No trae el efectivo esperado: el arqueo es ciego.
type Tablero struct {
	Hasta                     time.Time
	HoyCentavos, AyerCentavos dinero.Centavos
	Ventas                    int // las de hoy
	Medios                    []MedioDelDia
	Turno                     *TurnoDelTablero // nil: no hay turno abierto
	UltimoCierre              *CierreTurno     // nil: todavía no hubo ninguno
	Topes                     []TopeCUIT
}

// ArmarMedios junta los dos días en el orden en que se muestran los medios.
func ArmarMedios(hoy, ayer []VentasMedio) []MedioDelDia {
	out := []MedioDelDia{}
	for _, medio := range []string{"EFECTIVO", "TRANSFERENCIA", "QR", "TARJETA", "FIADO"} {
		m := MedioDelDia{Medio: medio, HoyCentavos: montoDe(hoy, medio), AyerCentavos: montoDe(ayer, medio)}
		if m.HoyCentavos != 0 || m.AyerCentavos != 0 {
			out = append(out, m)
		}
	}
	return out
}

func montoDe(l []VentasMedio, medio string) dinero.Centavos {
	for _, v := range l {
		if v.Medio == medio {
			return v.MontoCentavos
		}
	}
	return 0
}

// SumarMedios es el total vendido.
func SumarMedios(l []VentasMedio) dinero.Centavos {
	var total dinero.Centavos
	for _, v := range l {
		total += v.MontoCentavos
	}
	return total
}
