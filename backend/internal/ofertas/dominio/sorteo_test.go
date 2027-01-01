// T-NUE-161 (tanda 1): validación de los datos del sorteo, con los textos de las láminas (16) y de la decisión 72.
// RF-100, RN-32.
//
// Contrato (ofertas/dominio/sorteo.go):
//
//	type PremioSorteo struct { ProductoID int64; Nombre string; CantidadMilesimas dinero.Milesimas; CostoCentavos dinero.Centavos }
//	    // CostoCentavos es el costo UNITARIO del producto; 0 = sin costo cargado.
//	type DatosSorteo struct { Nombre string; Premio []PremioSorteo; Desde, Hasta, FechaSorteo string // "AAAA-MM-DD", "" = sin cargar
//	    MontoPorNumero dinero.Centavos; Tope, PlazoDias int; Enlace string }
//	type ErrorSorteo struct { Campo, Mensaje string }
//	func ValidarSorteo(d DatosSorteo, activar bool, ahora time.Time) []ErrorSorteo   // en el orden del formulario
//
// «Campo» es el nombre del campo en la API: nombre, premio, desde, hasta, fecha_sorteo, monto_por_numero_centavos,
// tope, plazo_dias, enlace. Con activar=false (borrador) los datos incompletos no son un error. «ahora» se compara
// con el día de Buenos Aires.
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
)

// soAhora es el 01/01/2027 a las 12:00 en Buenos Aires.
var soAhora = time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC)

func soValido() dominio.DatosSorteo {
	return dominio.DatosSorteo{
		Nombre: "Canasta de Reyes",
		Premio: []dominio.PremioSorteo{{ProductoID: 1, Nombre: "Fernet Branca 750 ml", CantidadMilesimas: 1000, CostoCentavos: 900_000}},
		Desde:  "2027-01-02", Hasta: "2027-01-05", FechaSorteo: "2027-01-06",
		MontoPorNumero: 1_000_000, Tope: 5, PlazoDias: 7,
		Enlace: "https://chat.whatsapp.com/Ab12Cd34",
	}
}

// RF-100: cada campo mal da su texto, en su campo.
func TestSorteoValido_TextosPorCampo(t *testing.T) {
	if e := dominio.ValidarSorteo(soValido(), true, soAhora); len(e) != 0 {
		t.Fatalf("el sorteo bueno dio errores: %+v", e)
	}
	for _, c := range []struct {
		nombre, campo, mensaje string
		romper                 func(*dominio.DatosSorteo)
	}{
		{"sin nombre", "nombre", "Escribí el nombre.", func(d *dominio.DatosSorteo) { d.Nombre = "  " }},
		{"sin premio", "premio", "Sumá al menos un producto al premio.", func(d *dominio.DatosSorteo) { d.Premio = nil }},
		{"premio sin costo", "premio", "Ese producto no tiene costo cargado.", func(d *dominio.DatosSorteo) { d.Premio[0].CostoCentavos = 0 }},
		{"sin primer día", "desde", "Completá las fechas.", func(d *dominio.DatosSorteo) { d.Desde = "" }},
		{"último antes del primero", "hasta", "El último día va después del primero.", func(d *dominio.DatosSorteo) { d.Hasta = "2027-01-01" }},
		{"sorteo el último día", "fecha_sorteo", "El sorteo va después del último día de compras.", func(d *dominio.DatosSorteo) { d.FechaSorteo = "2027-01-05" }},
		{"monto en cero", "monto_por_numero_centavos", "Poné un monto mayor que cero.", func(d *dominio.DatosSorteo) { d.MontoPorNumero = 0 }},
		{"tope en cero", "tope", "Poné un número mayor que cero.", func(d *dominio.DatosSorteo) { d.Tope = 0 }},
		{"plazo en cero", "plazo_dias", "Poné un número mayor que cero.", func(d *dominio.DatosSorteo) { d.PlazoDias = 0 }},
		{"enlace de otro sitio", "enlace", "El enlace tiene que empezar con https://chat.whatsapp.com/ o https://whatsapp.com/channel/.",
			func(d *dominio.DatosSorteo) { d.Enlace = "https://wa.me/5491144445555" }},
	} {
		d := soValido()
		c.romper(&d)
		errs := dominio.ValidarSorteo(d, true, soAhora)
		if len(errs) != 1 || errs[0].Campo != c.campo || errs[0].Mensaje != c.mensaje {
			t.Errorf("%s: %+v; quiero un error en %q: %q", c.nombre, errs, c.campo, c.mensaje)
		}
	}
}

// RF-100: el sin enlace vale, el borrador incompleto se guarda y no se activa un sorteo cuyas compras ya terminaron.
func TestSorteoValido_BorradorYUltimoDia(t *testing.T) {
	d := soValido()
	d.Enlace = ""
	if e := dominio.ValidarSorteo(d, true, soAhora); len(e) != 0 {
		t.Errorf("sin enlace: %+v", e)
	}
	if e := dominio.ValidarSorteo(dominio.DatosSorteo{Nombre: "Reyes"}, false, soAhora); len(e) != 0 {
		t.Errorf("borrador incompleto: %+v", e)
	}
	if e := dominio.ValidarSorteo(dominio.DatosSorteo{Nombre: "Reyes"}, true, soAhora); len(e) == 0 {
		t.Error("se pudo activar un sorteo sin datos")
	}
	// El último día (05/01) todavía se activa a las 23:59 AR; el 06/01 a las 00:00 ya no.
	ultimo := time.Date(2027, 1, 6, 2, 59, 0, 0, time.UTC)
	if e := dominio.ValidarSorteo(soValido(), true, ultimo); len(e) != 0 {
		t.Errorf("activar el último día: %+v", e)
	}
	e := dominio.ValidarSorteo(soValido(), true, ultimo.Add(time.Minute))
	if len(e) != 1 || e[0].Campo != "hasta" {
		t.Errorf("activar con las compras terminadas: %+v; quiero un error en hasta", e)
	}
}
