// Criterio PC-3, RN-10, CP-24 @PC-3 (T-PC3-10, tanda A1): decorador de cortes de red sobre dominio.WSFE.
// Sin red: el interno es el WSFE falso.
//
// Contrato fijado (sin stubs: no compila hasta que el dev cree estos símbolos), paquete cortes:
//
//	type Corte int  // SinCorte (0), PerderRespuesta, CortarAntes, Colgar, RechazarSinEnviar, TARechazado
//	type Op string  // OpUltimoAutorizado, OpSolicitarCAE, OpConsultarComprobante
//	type Plan struct{ Semilla uint64; PorCien map[Corte]int }  // % de llamadas con ese corte (0 = nunca); la suma <= 100
//	func PlanSubcomando(semilla uint64) Plan  // los 4 cortes de red con PorCien > 0; sin TARechazado (ADR 0038)
//	func Nuevo(interno dominio.WSFE, plan Plan) *WSFE           // implementa dominio.WSFE
//	func (*WSFE) Registro() []Llamada                            // copia, en orden
//	type Llamada struct {
//	    Op Op; CUIT string; PV, Tipo int; Nro int64; Monto dinero.Centavos; CondicionIVA int
//	    Corte Corte; LlegoAlInterno bool
//	    CAE string   // lo que devolvió el interno, aunque el corte lo haya descartado
//	    Existe bool  // solo OpConsultarComprobante
//	    Err error    // lo que recibió el llamador
//	}
//	Aplicabilidad: PerderRespuesta, Colgar, RechazarSinEnviar solo en SolicitarCAE; CortarAntes y TARechazado en las tres.
//	Errores: CortarAntes = dominio.ErrWSFENoDisponible; Colgar/PerderRespuesta = dominio.ErrResultadoIncierto;
//	RechazarSinEnviar = *dominio.RechazoARCA; TARechazado = dominio.ErrTARechazado (no llama al interno).
//	Cada llamada consume un sorteo (PCG con la semilla), aplique o no el corte.
package cortes_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/fiscal/adaptadores/cortes"
	"pos/backend/internal/fiscal/adaptadores/falso"
	"pos/backend/internal/fiscal/dominio"
)

const cuit = "20123456786"

var (
	auth  = dominio.AuthWSFE{CUIT: cuit}
	fecha = time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
)

func factura(nro int64) dominio.SolicitudCAE {
	return dominio.NuevaFacturaC(2, nro, fecha, 99, 0, 123456, 5)
}

func solo(c cortes.Corte) cortes.Plan {
	return cortes.Plan{Semilla: 1, PorCien: map[cortes.Corte]int{c: 100}}
}

// RN-10, CP-24, Criterio PC-3 "Cada corte: llama o no al interno y devuelve su error"
func TestCortes_TablaPorTipo(t *testing.T) {
	casos := []struct {
		nombre      string
		corte       cortes.Corte
		llamadas    int  // llamadas que recibe el interno
		llego       bool // LlegoAlInterno
		conCAEdelIn bool // el registro guarda el CAE del interno
		quiero      func(error) bool
	}{
		{"PerderRespuesta", cortes.PerderRespuesta, 1, true, true, func(e error) bool { return errors.Is(e, dominio.ErrResultadoIncierto) }},
		{"CortarAntes", cortes.CortarAntes, 0, false, false, func(e error) bool { return errors.Is(e, dominio.ErrWSFENoDisponible) }},
		{"Colgar", cortes.Colgar, 1, true, true, func(e error) bool { return errors.Is(e, dominio.ErrResultadoIncierto) }},
		{"RechazarSinEnviar", cortes.RechazarSinEnviar, 0, false, false, func(e error) bool {
			var r *dominio.RechazoARCA
			return errors.As(e, &r)
		}},
		{"TARechazado", cortes.TARechazado, 0, false, false, func(e error) bool { return errors.Is(e, dominio.ErrTARechazado) }},
		{"SinCorte", cortes.SinCorte, 1, true, true, func(e error) bool { return e == nil }},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			fal := falso.NuevoWSFE()
			w := cortes.Nuevo(fal, solo(c.corte))
			ctx, cancelar := context.WithTimeout(t.Context(), 50*time.Millisecond)
			defer cancelar()
			_, err := w.SolicitarCAE(ctx, auth, factura(1))
			if !c.quiero(err) {
				t.Fatalf("error = %v", err)
			}
			if n := len(fal.Solicitudes()); n != c.llamadas {
				t.Fatalf("el interno recibió %d solicitudes; quiero %d", n, c.llamadas)
			}
			reg := w.Registro()
			if len(reg) != 1 || reg[0].Corte != c.corte || reg[0].LlegoAlInterno != c.llego || (reg[0].CAE != "") != c.conCAEdelIn {
				t.Fatalf("registro = %+v", reg)
			}
		})
	}
}

// RN-10, CP-24: CortarAntes también corta las lecturas; los otros cortes no las tocan.
func TestCortes_TablaPorTipo_Lecturas(t *testing.T) {
	fal := falso.NuevoWSFE()
	w := cortes.Nuevo(fal, solo(cortes.CortarAntes))
	if _, err := w.UltimoAutorizado(t.Context(), auth, 2, 11); !errors.Is(err, dominio.ErrWSFENoDisponible) {
		t.Fatalf("UltimoAutorizado: %v", err)
	}
	if _, _, err := w.ConsultarComprobante(t.Context(), auth, 2, 11, 1); !errors.Is(err, dominio.ErrWSFENoDisponible) {
		t.Fatalf("ConsultarComprobante: %v", err)
	}
	if fal.Llamadas() != 0 {
		t.Fatalf("el interno recibió %d llamadas; quiero 0", fal.Llamadas())
	}
	// PerderRespuesta no aplica a lecturas: pasan.
	fal2 := falso.NuevoWSFE()
	w2 := cortes.Nuevo(fal2, solo(cortes.PerderRespuesta))
	if _, err := w2.UltimoAutorizado(t.Context(), auth, 2, 11); err != nil {
		t.Fatalf("UltimoAutorizado con PerderRespuesta: %v", err)
	}
	if _, ok, err := w2.ConsultarComprobante(t.Context(), auth, 2, 11, 1); err != nil || ok {
		t.Fatalf("ConsultarComprobante con PerderRespuesta: ok=%v err=%v", ok, err)
	}
	if fal2.Llamadas() != 2 {
		t.Fatalf("el interno recibió %d llamadas; quiero 2", fal2.Llamadas())
	}
}

func secuencia(semilla uint64) []cortes.Corte {
	w := cortes.Nuevo(falso.NuevoWSFE(), cortes.Plan{Semilla: semilla, PorCien: map[cortes.Corte]int{
		cortes.PerderRespuesta: 20, cortes.CortarAntes: 20, cortes.RechazarSinEnviar: 10, cortes.TARechazado: 10}})
	for i := int64(1); i <= 80; i++ {
		switch i % 3 {
		case 0:
			_, _ = w.UltimoAutorizado(context.Background(), auth, 2, 11)
		case 1:
			_, _ = w.SolicitarCAE(context.Background(), auth, factura(i))
		default:
			_, _, _ = w.ConsultarComprobante(context.Background(), auth, 2, 11, i)
		}
	}
	var out []cortes.Corte
	for _, l := range w.Registro() {
		out = append(out, l.Corte)
	}
	return out
}

// Criterio PC-3 "la corrida es reproducible": misma semilla, misma secuencia de cortes.
func TestCortes_MismaSemillaMismaSecuencia(t *testing.T) {
	a, b, c := secuencia(42), secuencia(42), secuencia(43)
	if len(a) != 80 || !slices.Equal(a, b) {
		t.Fatalf("la misma semilla dio secuencias distintas (largo %d)", len(a))
	}
	if slices.Equal(a, c) {
		t.Fatal("semillas distintas dieron la misma secuencia")
	}
	for _, corte := range []cortes.Corte{cortes.SinCorte, cortes.PerderRespuesta, cortes.CortarAntes} {
		if !slices.Contains(a, corte) {
			t.Fatalf("la secuencia no incluye %v", corte)
		}
	}
}

// RN-10, CP-24, CP-23: el registro anota cada llamada con sus datos y si llegó al interno.
func TestCortes_RegistroFiel(t *testing.T) {
	fal := falso.NuevoWSFE()
	w := cortes.Nuevo(fal, cortes.Plan{Semilla: 1})
	if _, err := w.UltimoAutorizado(t.Context(), auth, 2, 11); err != nil {
		t.Fatal(err)
	}
	r, err := w.SolicitarCAE(t.Context(), auth, factura(1))
	if err != nil || r.CAE == "" {
		t.Fatalf("SolicitarCAE: %+v %v", r, err)
	}
	c, ok, err := w.ConsultarComprobante(t.Context(), auth, 2, 11, 1)
	if err != nil || !ok {
		t.Fatalf("ConsultarComprobante: %v %v", ok, err)
	}
	reg := w.Registro()
	if len(reg) != 3 {
		t.Fatalf("registro de %d llamadas; quiero 3", len(reg))
	}
	if reg[0].Op != cortes.OpUltimoAutorizado || reg[1].Op != cortes.OpSolicitarCAE || reg[2].Op != cortes.OpConsultarComprobante {
		t.Fatalf("orden de operaciones: %+v", reg)
	}
	s := reg[1]
	if s.CUIT != cuit || s.PV != 2 || s.Tipo != 11 || s.Nro != 1 || s.Monto != 123456 || s.CondicionIVA != 5 ||
		!s.LlegoAlInterno || s.CAE != r.CAE || s.Err != nil || s.Corte != cortes.SinCorte {
		t.Fatalf("llamada SolicitarCAE = %+v", s)
	}
	q := reg[2]
	if q.Nro != 1 || !q.Existe || q.CAE != c.CAE || !q.LlegoAlInterno {
		t.Fatalf("llamada ConsultarComprobante = %+v", q)
	}
	reg[1].Nro = 99 // Registro devuelve una copia
	if w.Registro()[1].Nro != 1 {
		t.Fatal("Registro no devuelve una copia")
	}
}

// ADR 0038: el plan del subcomando nunca incluye TARechazado (alreadyAuthenticated/TA rechazado no se simula contra el real).
func TestCortes_PlanSubcomandoSinTARechazado(t *testing.T) {
	p := cortes.PlanSubcomando(7)
	if p.Semilla != 7 {
		t.Fatalf("semilla = %d", p.Semilla)
	}
	if p.PorCien[cortes.TARechazado] != 0 {
		t.Fatalf("el plan del subcomando incluye TARechazado: %v", p.PorCien)
	}
	suma := 0
	for _, c := range []cortes.Corte{cortes.PerderRespuesta, cortes.CortarAntes, cortes.Colgar, cortes.RechazarSinEnviar} {
		if p.PorCien[c] <= 0 {
			t.Fatalf("el plan del subcomando no incluye %v", c)
		}
		suma += p.PorCien[c]
	}
	if suma > 100 {
		t.Fatalf("la suma de porcentajes es %d", suma)
	}
}
