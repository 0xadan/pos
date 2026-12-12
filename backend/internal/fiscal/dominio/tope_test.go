// RF-11 RF-70 RN-02 CP-09 @PC-3 HU-21 (T-PC3-09, tanda 1): tope anual del monotributo. Puro, sin float:
// el reloj entra como parámetro y las fechas son "AAAA-MM-DD" en America/Argentina/Buenos_Aires.
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/dinero"
)

const (
	tope  = dinero.Centavos(100_000_000) // $1.000.000,00
	pesos = dinero.Centavos(100)
)

func baT(t *testing.T, s string) time.Time {
	t.Helper()
	loc, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		t.Fatal(err)
	}
	v, err := time.ParseInLocation("2006-01-02 15:04", s, loc)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// RN-02 RF-11 CP-09. Firmas a implementar en fiscal/dominio/tope.go:
//
//	type NivelTope string // "sin_tope" "normal" "amarilla" "roja" "superado"
//	const NivelSinTope, NivelNormal, NivelAmarilla, NivelRoja, NivelSuperado NivelTope = ...
//	type TipoProyeccion string // "meses" "sin_datos" "superado" "sin_tope"
//	const ProyeccionMeses, ProyeccionSinDatos, ProyeccionSuperado, ProyeccionSinTope TipoProyeccion = ...
//	type Proyeccion struct { Tipo TipoProyeccion; Meses int64 }
//	type EstadoTopeCuit struct {
//	    Nivel NivelTope
//	    PorcentajePB dinero.PuntosBasicos // de A = F+P, truncado; 0 si sin tope
//	    MargenCentavos dinero.Centavos     // T − A (sin recortar); 0 si sin tope
//	    Proyeccion Proyeccion
//	}
//	func EstadoTope(facturado, enTramite, tope dinero.Centavos, dias int) (EstadoTopeCuit, error)
//
// A = F+P. Amarilla A·100 ≥ T·80, roja A·100 ≥ T·95, superado A ≥ T (enteros exactos). tope <= 0 = sin tope.
func TestEstadoTope(t *testing.T) {
	casos := []struct {
		nombre  string
		f, p, t dinero.Centavos
		nivel   dominio.NivelTope
		pb      dinero.PuntosBasicos
		margen  dinero.Centavos
	}{
		{"79,99% es normal", 7_999, 0, 10_000, dominio.NivelNormal, 7_999, 2_001},
		{"CP-09: 80% es amarilla", 80_000_000, 0, tope, dominio.NivelAmarilla, 8_000, 20_000_000},
		{"94,99% sigue amarilla", 9_499, 0, 10_000, dominio.NivelAmarilla, 9_499, 501},
		{"95% es roja", 95_000_000, 0, tope, dominio.NivelRoja, 9_500, 5_000_000},
		{"99,99% roja", 9_999, 0, 10_000, dominio.NivelRoja, 9_999, 1},
		{"100% superado", tope, 0, tope, dominio.NivelSuperado, 10_000, 0},
		{"mas del 100% superado, margen negativo", 110_000_000, 0, tope, dominio.NivelSuperado, 11_000, -10_000_000},
		{"en trámite suma al nivel: 70 + 10 = 80%", 70_000_000, 10_000_000, tope, dominio.NivelAmarilla, 8_000, 20_000_000},
		{"en trámite lleva a superado", 90_000_000, 10_000_000, tope, dominio.NivelSuperado, 10_000, 0},
		{"sin facturar: normal 0%", 0, 0, tope, dominio.NivelNormal, 0, tope},
		{"sin tope cargado", 50_000_000, 0, 0, dominio.NivelSinTope, 0, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e, err := dominio.EstadoTope(c.f, c.p, c.t, 100)
			if err != nil {
				t.Fatal(err)
			}
			if e.Nivel != c.nivel || e.PorcentajePB != c.pb || e.MargenCentavos != c.margen {
				t.Fatalf("= %+v, quiere nivel %s pb %d margen %d", e, c.nivel, c.pb, c.margen)
			}
		})
	}
}

// RF-70 @PC-3 HU-21 "Proyección de tope". Firma (la usa EstadoTope):
//
//	func ProyeccionTope(acumulado, tope dinero.Centavos, dias int) (Proyeccion, error)
//
// meses = ⌈(T−A)·días / (A·30)⌉ (mes = 30 días, techo exacto con dinero.MultiplicarDividirHaciaArriba).
// tope <= 0 → sin_tope; A <= 0 o días <= 0 → sin_datos; A >= T → superado. EstadoTope.Proyeccion debe coincidir.
func TestProyeccionTope(t *testing.T) {
	casos := []struct {
		nombre string
		a      dinero.Centavos
		dias   int
		tipo   dominio.TipoProyeccion
		meses  int64
	}{
		{"HU-21: 60% en 225 días = 8%/mes → 5 meses", 60_000_000, 225, dominio.ProyeccionMeses, 5},
		{"techo: 226 días → 6", 60_000_000, 226, dominio.ProyeccionMeses, 6},
		{"un mes", 50_000_000, 30, dominio.ProyeccionMeses, 1},
		{"90% en 30 días → 1 mes (techo de 0,11)", 90_000_000, 30, dominio.ProyeccionMeses, 1},
		{"1% en 365 días → muchos meses", 1_000_000, 365, dominio.ProyeccionMeses, 1_205},
		{"sin facturado", 0, 100, dominio.ProyeccionSinDatos, 0},
		{"facturado negativo", -1, 100, dominio.ProyeccionSinDatos, 0},
		{"sin días", 60_000_000, 0, dominio.ProyeccionSinDatos, 0},
		{"justo en el tope", tope, 100, dominio.ProyeccionSuperado, 0},
		{"pasado del tope", 120_000_000, 100, dominio.ProyeccionSuperado, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p, err := dominio.ProyeccionTope(c.a, tope, c.dias)
			if err != nil {
				t.Fatal(err)
			}
			if p.Tipo != c.tipo || p.Meses != c.meses {
				t.Fatalf("= %+v, quiere %s/%d", p, c.tipo, c.meses)
			}
			e, err := dominio.EstadoTope(c.a, 0, tope, c.dias)
			if err != nil || e.Proyeccion != p {
				t.Fatalf("EstadoTope.Proyeccion = %+v (%v), quiere %+v", e.Proyeccion, err, p)
			}
		})
	}
	if p, err := dominio.ProyeccionTope(60_000_000, 0, 225); err != nil || p.Tipo != dominio.ProyeccionSinTope {
		t.Fatalf("sin tope = %+v (%v)", p, err)
	}
}

// RF-11 RN-02 RN-16 CP-09. Firmas:
//
//	type CandidatoTope struct {
//	    CUIT string
//	    Facturado, EnTramite, Tope dinero.Centavos // Tope 0 = sin tope vigente
//	    CertificadoVencido bool
//	}
//	func ElegirSugerido(cands []CandidatoTope) (cuit string, ok bool)
//
// Excluye sin tope, certificado vencido y A >= T. Primero los debajo del 80 % por mayor uso (A/T: se sigue
// llenando el que está en uso, 10.6 #4); después los amarillos y al final los rojos, cada grupo por mayor margen
// T−A en centavos. Empate → menor CUIT (orden de string). Ninguno → ("", false).
func TestElegirSugerido(t *testing.T) {
	c := func(cuit string, f, p, tp dinero.Centavos) dominio.CandidatoTope {
		return dominio.CandidatoTope{CUIT: cuit, Facturado: f, EnTramite: p, Tope: tp}
	}
	casos := []struct {
		nombre string
		cands  []dominio.CandidatoTope
		quiere string
		ok     bool
	}{
		{"CP-09: A al 80%, B al 30% → B", []dominio.CandidatoTope{
			c("20111111112", 80_000_000, 0, tope), c("27222222223", 30_000_000, 0, tope)}, "27222222223", true},
		{"10.6 #4: debajo del 80% se sigue con el más usado", []dominio.CandidatoTope{
			c("20111111112", 10_000_000, 0, tope), c("27222222223", 5_000_000, 0, tope)}, "20111111112", true},
		{"10.6 #4: el uso se mide en % del tope, no en centavos", []dominio.CandidatoTope{
			c("20111111112", 30_000_000, 0, 2*tope), c("27222222223", 20_000_000, 0, tope)}, "27222222223", true},
		{"79% sigue en uso frente a uno vacío", []dominio.CandidatoTope{
			c("20111111112", 79_000_000, 0, tope), c("27222222223", 0, 0, tope)}, "20111111112", true},
		{"debajo del 80% gana a un amarillo aunque tenga menos margen", []dominio.CandidatoTope{
			c("20111111112", 850_000_000, 0, 10*tope), c("27222222223", 50_000_000, 0, tope)}, "27222222223", true},
		{"empate de uso → menor CUIT", []dominio.CandidatoTope{
			c("27222222223", 10_000_000, 0, tope), c("20111111112", 10_000_000, 0, tope)}, "20111111112", true},
		{"en trámite cuenta para el uso", []dominio.CandidatoTope{
			c("20111111112", 10_000_000, 75_000_000, tope), c("27222222223", 40_000_000, 0, tope)}, "27222222223", true},
		{"entre amarillos, más margen en centavos", []dominio.CandidatoTope{
			c("20111111112", 85_000_000, 0, tope), c("27222222223", 170_000_000, 0, 2*tope)}, "27222222223", true},
		{"excluye el que llegó al tope", []dominio.CandidatoTope{
			c("20111111112", tope, 0, tope), c("27222222223", 90_000_000, 0, tope)}, "27222222223", true},
		{"excluye sin tope vigente", []dominio.CandidatoTope{
			c("20111111112", 0, 0, 0), c("27222222223", 90_000_000, 0, tope)}, "27222222223", true},
		{"excluye certificado vencido", []dominio.CandidatoTope{
			{CUIT: "20111111112", Tope: tope, CertificadoVencido: true}, c("27222222223", 90_000_000, 0, tope)}, "27222222223", true},
		{"no rojo antes que rojo aunque tenga menos margen en centavos", []dominio.CandidatoTope{
			c("20111111112", 960_000_000, 0, 10*tope),                    // rojo (96%), margen 40.000.000 por topes distintos
			c("27222222223", 90_000_000, 0, tope)}, "27222222223", true}, // no rojo, margen 10.000.000
		{"95% exacto ya es rojo", []dominio.CandidatoTope{
			c("20111111112", 95_000_000, 0, tope), c("27222222223", 90_000_000, 0, tope)}, "27222222223", true},
		{"rojo solo si no hay otro", []dominio.CandidatoTope{
			c("20111111112", 96_000_000, 0, tope)}, "20111111112", true},
		{"entre rojos, más margen", []dominio.CandidatoTope{
			c("20111111112", 99_000_000, 0, tope), c("27222222223", 96_000_000, 0, tope)}, "27222222223", true},
		{"ninguno elegible", []dominio.CandidatoTope{
			c("20111111112", tope, 0, tope), c("27222222223", 0, 0, 0)}, "", false},
		{"sin candidatos", nil, "", false},
	}
	for _, k := range casos {
		t.Run(k.nombre, func(t *testing.T) {
			got, ok := dominio.ElegirSugerido(k.cands)
			if got != k.quiere || ok != k.ok {
				t.Fatalf("= %q,%v, quiere %q,%v", got, ok, k.quiere, k.ok)
			}
		})
	}
}

// RF-11 RN-02. Firma:
//
//	func VentanaTope(ahora time.Time) (desdeExclusivo, hasta string) // "AAAA-MM-DD", fecha de BA
//
// Ventana (desdeExclusivo, hasta]: hasta = hoy en BA; desde = mismo día de hace 12 meses; si no existe
// (29/2) el último día del mes (sin AddDate, que normaliza a 1/3).
func TestVentanaTope(t *testing.T) {
	casos := []struct {
		nombre, ahora, desde, hasta string
		utc                         bool
	}{
		{"día común", "2026-12-12 10:00", "2025-12-12", "2026-12-12", false},
		{"29/2 bisiesto → 28/2 del año anterior", "2028-02-29 09:00", "2027-02-28", "2028-02-29", false},
		{"1/3 de un año bisiesto", "2028-03-01 09:00", "2027-03-01", "2028-03-01", false},
		{"31/12 a las 23:59 BA", "2026-12-31 23:59", "2025-12-31", "2026-12-31", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d, h := dominio.VentanaTope(baT(t, c.ahora))
			if d != c.desde || h != c.hasta {
				t.Fatalf("= (%s, %s], quiere (%s, %s]", d, h, c.desde, c.hasta)
			}
		})
	}
	t.Run("medianoche: 02:30 UTC del 1/3 es 23:30 BA del 28/2", func(t *testing.T) {
		d, h := dominio.VentanaTope(time.Date(2026, 3, 1, 2, 30, 0, 0, time.UTC))
		if d != "2025-02-28" || h != "2026-02-28" {
			t.Fatalf("= (%s, %s]", d, h)
		}
	})
}

// RF-11 RN-02. Firmas:
//
//	type TopeMonotributo struct {
//	    ID int64; Categoria string; TopeAnualCentavos dinero.Centavos; VigenciaDesde string // "AAAA-MM-DD"
//	}
//	func TopeVigente(topes []TopeMonotributo, categoria, hoy string) (TopeMonotributo, bool)
//
// La fila de esa categoría (ya normalizada) con mayor VigenciaDesde <= hoy; las futuras se ignoran.
func TestTopeVigente(t *testing.T) {
	topes := []dominio.TopeMonotributo{
		{ID: 1, Categoria: "A", TopeAnualCentavos: 1_000, VigenciaDesde: "2025-08-01"},
		{ID: 2, Categoria: "A", TopeAnualCentavos: 1_200, VigenciaDesde: "2026-02-01"},
		{ID: 3, Categoria: "A", TopeAnualCentavos: 1_500, VigenciaDesde: "2027-02-01"}, // futura
		{ID: 4, Categoria: "B", TopeAnualCentavos: 2_000, VigenciaDesde: "2025-08-01"},
	}
	casos := []struct {
		nombre, cat, hoy string
		id               int64
		ok               bool
	}{
		{"la más nueva vigente", "A", "2026-12-12", 2, true},
		{"la futura se ignora", "A", "2027-01-31", 2, true},
		{"el día de la vigencia ya rige", "A", "2027-02-01", 3, true},
		{"antes de la primera", "A", "2025-07-31", 0, false},
		{"otra categoría", "B", "2026-12-12", 4, true},
		{"categoría sin topes", "C", "2026-12-12", 0, false},
		{"sin topes", "A", "", 0, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, ok := dominio.TopeVigente(topes, c.cat, c.hoy)
			if ok != c.ok || (ok && got.ID != c.id) {
				t.Fatalf("= %+v,%v, quiere id %d,%v", got, ok, c.id, c.ok)
			}
		})
	}
	if _, ok := dominio.TopeVigente(nil, "A", "2026-12-12"); ok {
		t.Fatal("sin filas no hay tope")
	}
}

// RF-11. Firma: func NormalizarCategoria(s string) (string, bool) — trim + mayúscula; válida solo [A-K].
func TestNormalizarCategoria(t *testing.T) {
	casos := []struct {
		entrada, quiere string
		ok              bool
	}{
		{" b ", "B", true}, {"a", "A", true}, {"K", "K", true}, {"\tk\n", "K", true},
		{"Z", "", false}, {"L", "", false}, {"AB", "", false}, {"", "", false}, {"  ", "", false}, {"1", "", false},
	}
	for _, c := range casos {
		got, ok := dominio.NormalizarCategoria(c.entrada)
		if ok != c.ok || got != c.quiere {
			t.Errorf("%q = %q,%v, quiere %q,%v", c.entrada, got, ok, c.quiere, c.ok)
		}
	}
}

// RF-70 @PC-3 HU-21 "Recordatorio". Firma:
//
//	type RecordatorioTope struct { Vence string } // "AAAA-02-05" o "AAAA-08-05"
//	func Recordatorio(ahora time.Time) (RecordatorioTope, bool)
//
// Fecha de BA: del 1/1 al 5/2 inclusive vence el 5/2 del mismo año; del 1/7 al 5/8 inclusive vence el 5/8.
func TestRecordatorio(t *testing.T) {
	casos := []struct {
		ahora, vence string
		ok           bool
	}{
		{"2026-12-31 12:00", "", false},
		{"2027-01-01 00:00", "2027-02-05", true},
		{"2027-01-15 12:00", "2027-02-05", true},
		{"2027-02-05 23:59", "2027-02-05", true},
		{"2027-02-06 00:00", "", false},
		{"2026-06-30 23:00", "", false},
		{"2026-07-01 00:00", "2026-08-05", true},
		{"2026-08-05 23:59", "2026-08-05", true},
		{"2026-08-06 00:00", "", false},
		{"2026-12-12 10:00", "", false},
	}
	for _, c := range casos {
		t.Run(c.ahora, func(t *testing.T) {
			r, ok := dominio.Recordatorio(baT(t, c.ahora))
			if ok != c.ok || r.Vence != c.vence {
				t.Fatalf("= %+v,%v, quiere %s,%v", r, ok, c.vence, c.ok)
			}
		})
	}
	t.Run("medianoche: 02:30 UTC del 1/7 sigue siendo 30/6 en BA", func(t *testing.T) {
		if r, ok := dominio.Recordatorio(time.Date(2026, 7, 1, 2, 30, 0, 0, time.UTC)); ok {
			t.Fatalf("no corresponde: %+v", r)
		}
	})
}
