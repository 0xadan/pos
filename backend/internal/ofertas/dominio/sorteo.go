package dominio

// Sorteo con cupones (T-NUE-161, RF-100, RN-32): datos y validación del formulario.

import (
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/reloj"
)

// PremioSorteo es un producto del premio. CostoCentavos es el costo unitario (por kilo si es pesable); 0 = sin costo.
type PremioSorteo struct {
	ProductoID        int64
	Nombre            string
	CantidadMilesimas dinero.Milesimas
	CostoCentavos     dinero.Centavos
}

// DatosSorteo es lo que se carga en el formulario. Los días son "AAAA-MM-DD" de Buenos Aires; "" = sin cargar.
type DatosSorteo struct {
	Nombre         string
	Premio         []PremioSorteo
	Desde          string
	Hasta          string
	FechaSorteo    string
	MontoPorNumero dinero.Centavos
	Tope           int
	PlazoDias      int
	Enlace         string
}

// ErrorSorteo es un campo mal, con el nombre del campo en la API.
type ErrorSorteo struct{ Campo, Mensaje string }

// MaxTopeSorteo es el tope más alto de números por compra: acota lo que escribe una venta.
const MaxTopeSorteo = 100

const (
	maxPlazoSorteo = 365
	formatoDia     = "2006-01-02"

	msjFaltanFechas = "Completá las fechas."
	msjMayorQueCero = "Poné un número mayor que cero."
	msjEnlace       = "El enlace tiene que empezar con https://chat.whatsapp.com/ o https://whatsapp.com/channel/."
)

// DiaAR es el día de Buenos Aires de ese momento.
func DiaAR(t time.Time) string { return t.In(reloj.ZonaAR()).Format(formatoDia) }

// LeerDia da las 00:00 de Buenos Aires de un día "AAAA-MM-DD".
func LeerDia(dia string) (time.Time, bool) {
	t, err := time.ParseInLocation(formatoDia, dia, reloj.ZonaAR())
	return t, err == nil
}

// ValidarSorteo devuelve los campos mal, en el orden del formulario. Con activar=false (borrador) los datos
// incompletos no son un error: solo se rechaza un enlace que no se puede guardar.
func ValidarSorteo(d DatosSorteo, activar bool, ahora time.Time) []ErrorSorteo {
	var errs []ErrorSorteo
	mal := func(campo, mensaje string) { errs = append(errs, ErrorSorteo{campo, mensaje}) }
	_, enlaceOK := NormalizarEnlaceGrupo(d.Enlace)
	if !activar {
		if !enlaceOK {
			mal("enlace", msjEnlace)
		}
		return errs
	}
	if strings.TrimSpace(d.Nombre) == "" {
		mal("nombre", "Escribí el nombre.")
	}
	if len(d.Premio) == 0 {
		mal("premio", "Sumá al menos un producto al premio.")
	}
	for _, p := range d.Premio {
		if p.CostoCentavos <= 0 {
			mal("premio", "Ese producto no tiene costo cargado.")
			break
		}
		if p.CantidadMilesimas <= 0 {
			mal("premio", msjMayorQueCero)
			break
		}
	}
	_, hayDesde := LeerDia(d.Desde)
	_, hayHasta := LeerDia(d.Hasta)
	_, haySorteo := LeerDia(d.FechaSorteo)
	if !hayDesde {
		mal("desde", msjFaltanFechas)
	}
	switch {
	case !hayHasta:
		mal("hasta", msjFaltanFechas)
	case hayDesde && d.Hasta < d.Desde:
		mal("hasta", "El último día va después del primero.")
	case d.Hasta < DiaAR(ahora):
		mal("hasta", "El último día ya pasó.")
	}
	switch {
	case !haySorteo:
		mal("fecha_sorteo", msjFaltanFechas)
	case hayHasta && d.FechaSorteo <= d.Hasta:
		mal("fecha_sorteo", "El sorteo va después del último día de compras.")
	}
	switch {
	case d.MontoPorNumero <= 0:
		mal("monto_por_numero_centavos", "Poné un monto mayor que cero.")
	case d.MontoPorNumero > dinero.MaxImporteCentavos:
		mal("monto_por_numero_centavos", "Ese monto es demasiado grande.")
	}
	switch {
	case d.Tope <= 0:
		mal("tope", msjMayorQueCero)
	case d.Tope > MaxTopeSorteo:
		mal("tope", "Poné hasta 100.")
	}
	switch {
	case d.PlazoDias <= 0:
		mal("plazo_dias", msjMayorQueCero)
	case d.PlazoDias > maxPlazoSorteo:
		mal("plazo_dias", "Poné hasta 365.")
	}
	if !enlaceOK {
		mal("enlace", msjEnlace)
	}
	return errs
}
