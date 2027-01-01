// T-NUE-161 (tanda 1): lo que se muestra de un sorteo y los plazos del premio. RN-32, CP-142.
//
// Contrato (ofertas/dominio/sorteo_situacion.go):
//
//	type EstadoSorteo string:   SorteoBorrador = "BORRADOR", SorteoActivo = "ACTIVO", SorteoSuspendido = "SUSPENDIDO"
//	type SituacionSorteo string: SorteoEnBorrador = "BORRADOR", SorteoProgramado = "PROGRAMADO", SorteoEnMarcha = "EN_MARCHA",
//	    SorteoListoParaSortear = "LISTO_PARA_SORTEAR", SorteoEnSuspenso = "SUSPENDIDO", SorteoSorteado = "SORTEADO",
//	    SorteoRetirado = "RETIRADO"
//	type GanadorSorteo struct { RetiraHasta string; Anulado, Retirado bool }   // el resultado vigente
//	func SituacionDelSorteo(estado EstadoSorteo, desde, hasta string, g *GanadorSorteo, ahora time.Time) SituacionSorteo
//	func RetiraHasta(fechaSorteo string, elegido time.Time, plazoDias int) string   // máx(fechaSorteo, día AR de elegido) + plazo
//	func PuedeElegirOtro(g GanadorSorteo, ahora time.Time) bool
//
// Los días son los de Buenos Aires.
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
)

// soAR es una hora de enero de 2027 en Buenos Aires (UTC-3).
func soAR(dia, hora, min, seg int) time.Time {
	return time.Date(2027, 1, dia, hora+3, min, seg, 0, time.UTC)
}

// RN-32: compras del 02/01 al 05/01.
func TestSituacionSorteo(t *testing.T) {
	vigente := &dominio.GanadorSorteo{RetiraHasta: "2027-01-13"}
	for _, c := range []struct {
		nombre string
		estado dominio.EstadoSorteo
		g      *dominio.GanadorSorteo
		ahora  time.Time
		quiero dominio.SituacionSorteo
	}{
		{"borrador", dominio.SorteoBorrador, nil, soAR(3, 12, 0, 0), dominio.SorteoEnBorrador},
		{"un segundo antes", dominio.SorteoActivo, nil, soAR(1, 23, 59, 59), dominio.SorteoProgramado},
		{"empieza", dominio.SorteoActivo, nil, soAR(2, 0, 0, 0), dominio.SorteoEnMarcha},
		{"último segundo", dominio.SorteoActivo, nil, soAR(5, 23, 59, 59), dominio.SorteoEnMarcha},
		{"terminaron las compras", dominio.SorteoActivo, nil, soAR(6, 0, 0, 0), dominio.SorteoListoParaSortear},
		{"suspendido", dominio.SorteoSuspendido, nil, soAR(3, 12, 0, 0), dominio.SorteoEnSuspenso},
		{"suspendido y vencido", dominio.SorteoSuspendido, nil, soAR(20, 12, 0, 0), dominio.SorteoEnSuspenso},
		{"sorteado", dominio.SorteoActivo, vigente, soAR(8, 12, 0, 0), dominio.SorteoSorteado},
		{"sorteado con plazo vencido", dominio.SorteoActivo, vigente, soAR(20, 12, 0, 0), dominio.SorteoSorteado},
		{"retirado", dominio.SorteoActivo, &dominio.GanadorSorteo{RetiraHasta: "2027-01-13", Retirado: true}, soAR(9, 12, 0, 0), dominio.SorteoRetirado},
	} {
		if s := dominio.SituacionDelSorteo(c.estado, "2027-01-02", "2027-01-05", c.g, c.ahora); s != c.quiero {
			t.Errorf("%s: %q; quiero %q", c.nombre, s, c.quiero)
		}
	}
}

// RN-32 CP-142 (D3): el plazo corre desde cada elección y nunca vence antes de lo impreso.
func TestSorteoPlazoDeRetiro_CP142(t *testing.T) {
	for _, c := range []struct {
		elegido time.Time
		quiero  string
	}{
		{soAR(6, 0, 0, 0), "2027-01-13"},
		{soAR(6, 23, 59, 59), "2027-01-13"},
		{soAR(14, 10, 0, 0), "2027-01-21"},
	} {
		if r := dominio.RetiraHasta("2027-01-06", c.elegido, 7); r != c.quiero {
			t.Errorf("elegido %s: retira hasta %q; quiero %q", c.elegido, r, c.quiero)
		}
	}
	g := dominio.GanadorSorteo{RetiraHasta: "2027-01-13"}
	if dominio.PuedeElegirOtro(g, soAR(13, 23, 59, 59)) {
		t.Error("el último día del plazo ya deja elegir otro")
	}
	if !dominio.PuedeElegirOtro(g, soAR(14, 0, 0, 0)) {
		t.Error("vencido el plazo no deja elegir otro")
	}
	segundo := dominio.GanadorSorteo{RetiraHasta: "2027-01-21"}
	if dominio.PuedeElegirOtro(segundo, soAR(21, 23, 0, 0)) || !dominio.PuedeElegirOtro(segundo, soAR(22, 0, 0, 0)) {
		t.Error("el segundo plazo va hasta el 21/01 y deja elegir desde el 22/01")
	}
	if !dominio.PuedeElegirOtro(dominio.GanadorSorteo{RetiraHasta: "2027-01-13", Anulado: true}, soAR(8, 12, 0, 0)) {
		t.Error("con el número anulado no hace falta esperar")
	}
	if dominio.PuedeElegirOtro(dominio.GanadorSorteo{RetiraHasta: "2027-01-13", Retirado: true, Anulado: true}, soAR(20, 12, 0, 0)) {
		t.Error("con el premio retirado no se elige otro")
	}
}
