package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// Medios con comisión de cobro (RN-26). Efectivo y Fiado no tienen.
const (
	MedioComisionTransferencia = "TRANSFERENCIA"
	MedioComisionQR            = "QR"
	MedioComisionTarjeta       = "TARJETA"
)

// ComisionCobro es una fila de la tarifa de una cuenta de cobro: un cambio es
// una fila nueva con vigencia, nunca se edita (RN-26, 7.2).
type ComisionCobro struct {
	ID            int64
	CuentaCobroID int64
	Medio         string
	Cuotas        *int // solo Tarjeta; nil en Tarjeta = 1 pago
	ComisionPB    dinero.PuntosBasicos
	VigenteDesde  time.Time
	UsuarioID     int64
	CreatedAt     time.Time
}

// DatosComision es el alta de una comisión. VigenteDesde nil = desde ahora.
type DatosComision struct {
	Medio        string
	Cuotas       *int
	ComisionPB   int64
	VigenteDesde *time.Time
}

// MaxCuotasComision es el tope de cuotas que admite una fila de comisión.
const MaxCuotasComision = 99

// ValidarComision revisa medio, cuotas y puntos básicos del alta (RN-26).
func ValidarComision(d DatosComision) (DatosComision, error) {
	switch d.Medio {
	case MedioComisionTransferencia, MedioComisionQR, MedioComisionTarjeta:
	default:
		return d, DatosInvalidos("Elegí Transferencia, QR o Tarjeta.")
	}
	if d.Cuotas != nil {
		if d.Medio != MedioComisionTarjeta {
			return d, DatosInvalidos("Las cuotas solo van con Tarjeta.")
		}
		if *d.Cuotas < 1 || *d.Cuotas > MaxCuotasComision {
			return d, DatosInvalidos("Las cuotas van de 1 a 99.")
		}
	}
	if d.ComisionPB < 0 || d.ComisionPB > 10_000 {
		return d, DatosInvalidos("La comisión va de 0 a 10.000 puntos básicos (0 % a 100 %).")
	}
	return d, nil
}

// CuotasEfectivas devuelve las cuotas con que se busca la tarifa: nil en
// Tarjeta es 1 pago; en los demás medios no hay cuotas.
func CuotasEfectivas(medio string, cuotas *int) int {
	if medio != MedioComisionTarjeta || cuotas == nil || *cuotas < 1 {
		return 1
	}
	return *cuotas
}

// TarifaVigente devuelve la fila vigente en fecha para cuenta, medio y cuotas
// (RN-26): la de vigente_desde más reciente ≤ fecha, empate por id mayor. En
// Tarjeta, sin fila para esas cuotas se usa la de 1 pago. El bool es false si
// no hay tarifa cargada vigente para esa fecha.
func TarifaVigente(filas []ComisionCobro, cuenta int64, medio string, cuotas *int, fecha time.Time) (ComisionCobro, bool) {
	c := CuotasEfectivas(medio, cuotas)
	if t, ok := vigenteExacta(filas, cuenta, medio, c, fecha); ok {
		return t, true
	}
	if medio == MedioComisionTarjeta && c != 1 {
		return vigenteExacta(filas, cuenta, medio, 1, fecha)
	}
	return ComisionCobro{}, false
}

func vigenteExacta(filas []ComisionCobro, cuenta int64, medio string, cuotas int, fecha time.Time) (ComisionCobro, bool) {
	var mejor ComisionCobro
	hay := false
	for _, f := range filas {
		if f.CuentaCobroID != cuenta || f.Medio != medio || CuotasEfectivas(f.Medio, f.Cuotas) != cuotas || f.VigenteDesde.After(fecha) {
			continue
		}
		if !hay || f.VigenteDesde.After(mejor.VigenteDesde) || (f.VigenteDesde.Equal(mejor.VigenteDesde) && f.ID > mejor.ID) {
			mejor, hay = f, true
		}
	}
	return mejor, hay
}

// ZonaBuenosAires es America/Argentina/Buenos_Aires (sin horario de verano).
var ZonaBuenosAires = time.FixedZone("America/Argentina/Buenos_Aires", -3*60*60)

// ParsearDiaLocal convierte «AAAA-MM-DD» en el inicio de ese día en Buenos
// Aires, en UTC. El bool es false si no es una fecha válida.
func ParsearDiaLocal(s string) (time.Time, bool) {
	t, err := time.ParseInLocation("2006-01-02", s, ZonaBuenosAires)
	if err != nil {
		return time.Time{}, false
	}
	return t.UTC(), true
}
