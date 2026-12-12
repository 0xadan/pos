// Package cortes decora dominio.WSFE con cortes de red sembrados (RN-10, CP-24): pierde la respuesta, corta antes
// de enviar, cuelga, rechaza sin enviar o devuelve TA rechazado, según un Plan con semilla (PCG, reproducible).
// Registra cada llamada para que la prueba verifique "consultar antes de reintentar" sin mirar el interno.
package cortes

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/dinero"
)

// Corte es la falla que el decorador aplica a una llamada.
type Corte int

const (
	SinCorte          Corte = iota
	PerderRespuesta         // el interno procesa y la respuesta se pierde: resultado incierto
	CortarAntes             // no llega al interno: sin conexión
	Colgar                  // el interno procesa y la llamada no vuelve hasta el plazo del llamador
	RechazarSinEnviar       // rechazo firme sin llegar al interno
	TARechazado             // ARCA no acepta el acceso guardado; no llega al interno
)

// ordenCortes fija el orden del sorteo (un mapa no tiene orden).
var ordenCortes = []Corte{PerderRespuesta, CortarAntes, Colgar, RechazarSinEnviar, TARechazado}

// Op es la operación del puerto que se decora.
type Op string

const (
	OpUltimoAutorizado     Op = "UltimoAutorizado"
	OpSolicitarCAE         Op = "SolicitarCAE"
	OpConsultarComprobante Op = "ConsultarComprobante"
)

// Plan dice qué porcentaje de las llamadas sufre cada corte (0 = nunca; la suma no pasa de 100).
type Plan struct {
	Semilla uint64
	PorCien map[Corte]int
}

// PlanSubcomando es la mezcla de la corrida real: los cuatro cortes de red y nunca TARechazado (ADR 0038).
func PlanSubcomando(semilla uint64) Plan {
	return Plan{Semilla: semilla, PorCien: map[Corte]int{
		PerderRespuesta: 10, CortarAntes: 10, Colgar: 5, RechazarSinEnviar: 5}}
}

// Llamada es una operación registrada.
type Llamada struct {
	Op             Op
	CUIT           string
	PV, Tipo       int
	Nro            int64
	Monto          dinero.Centavos
	CondicionIVA   int
	Corte          Corte
	LlegoAlInterno bool
	CAE            string // lo que devolvió el interno, aunque el corte lo haya descartado
	Existe         bool   // solo OpConsultarComprobante
	Err            error  // lo que recibió el llamador
	Codigos        []int  // códigos de observación que devolvió el interno (aprobado u observado/rechazado)
}

// WSFE es el decorador.
type WSFE struct {
	interno dominio.WSFE
	plan    Plan

	mu       sync.Mutex
	azar     *rand.Rand
	registro []Llamada
}

var _ dominio.WSFE = (*WSFE)(nil)

// Nuevo arma el decorador sobre el interno.
func Nuevo(interno dominio.WSFE, plan Plan) *WSFE {
	return &WSFE{interno: interno, plan: plan, azar: rand.New(rand.NewPCG(plan.Semilla, plan.Semilla^0x9e3779b97f4a7c15))}
}

// Registro devuelve una copia de las llamadas, en orden.
func (w *WSFE) Registro() []Llamada {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]Llamada(nil), w.registro...)
}

// sortear consume un sorteo por llamada y devuelve el corte que corresponde a esa operación.
func (w *WSFE) sortear(op Op) Corte {
	w.mu.Lock()
	defer w.mu.Unlock()
	n := w.azar.IntN(100)
	acum := 0
	for _, c := range ordenCortes {
		acum += w.plan.PorCien[c]
		if n >= acum {
			continue
		}
		if aplica(c, op) {
			return c
		}
		return SinCorte
	}
	return SinCorte
}

func aplica(c Corte, op Op) bool {
	switch c {
	case PerderRespuesta, Colgar, RechazarSinEnviar:
		return op == OpSolicitarCAE
	}
	return true
}

func (w *WSFE) anotar(l Llamada) {
	w.mu.Lock()
	w.registro = append(w.registro, l)
	w.mu.Unlock()
}

// errorSinInterno es el error de un corte que no llega al interno.
func errorSinInterno(c Corte) error {
	switch c {
	case CortarAntes:
		return dominio.ErrWSFENoDisponible
	case RechazarSinEnviar:
		return &dominio.RechazoARCA{Observaciones: []dominio.Observacion{{Codigo: 10015, Mensaje: "Rechazo simulado."}}}
	case TARechazado:
		return dominio.ErrTARechazado
	}
	return nil
}

func (w *WSFE) UltimoAutorizado(ctx context.Context, auth dominio.AuthWSFE, ptoVta, cbteTipo int) (int64, error) {
	l := Llamada{Op: OpUltimoAutorizado, CUIT: auth.CUIT, PV: ptoVta, Tipo: cbteTipo, Corte: w.sortear(OpUltimoAutorizado)}
	if err := errorSinInterno(l.Corte); err != nil {
		l.Err = err
		w.anotar(l)
		return 0, err
	}
	n, err := w.interno.UltimoAutorizado(ctx, auth, ptoVta, cbteTipo)
	l.LlegoAlInterno, l.Err = true, err
	w.anotar(l)
	return n, err
}

func (w *WSFE) SolicitarCAE(ctx context.Context, auth dominio.AuthWSFE, s dominio.SolicitudCAE) (dominio.RespuestaCAE, error) {
	l := Llamada{Op: OpSolicitarCAE, CUIT: auth.CUIT, PV: s.PtoVta, Tipo: s.CbteTipo, Nro: s.Nro,
		Monto: s.ImpTotalCentavos, CondicionIVA: s.CondicionIVAReceptorId, Corte: w.sortear(OpSolicitarCAE)}
	if err := errorSinInterno(l.Corte); err != nil {
		l.Err = err
		w.anotar(l)
		return dominio.RespuestaCAE{}, err
	}
	r, err := w.interno.SolicitarCAE(ctx, auth, s)
	l.LlegoAlInterno, l.CAE = true, r.CAE
	for _, o := range r.Observaciones {
		l.Codigos = append(l.Codigos, o.Codigo)
	}
	var rech *dominio.RechazoARCA
	if errors.As(err, &rech) {
		for _, o := range rech.Observaciones {
			l.Codigos = append(l.Codigos, o.Codigo)
		}
	}
	switch l.Corte {
	case PerderRespuesta:
		r, err = dominio.RespuestaCAE{}, dominio.ErrResultadoIncierto
	case Colgar:
		// La llamada no vuelve: se espera el plazo del llamador (sin plazo no se cuelga, para no trabar la corrida).
		if _, hayPlazo := ctx.Deadline(); hayPlazo {
			<-ctx.Done()
		}
		r, err = dominio.RespuestaCAE{}, dominio.ErrResultadoIncierto
	}
	l.Err = err
	w.anotar(l)
	return r, err
}

func (w *WSFE) ConsultarComprobante(ctx context.Context, auth dominio.AuthWSFE, ptoVta, cbteTipo int, nro int64) (dominio.ComprobanteARCA, bool, error) {
	l := Llamada{Op: OpConsultarComprobante, CUIT: auth.CUIT, PV: ptoVta, Tipo: cbteTipo, Nro: nro, Corte: w.sortear(OpConsultarComprobante)}
	if err := errorSinInterno(l.Corte); err != nil {
		l.Err = err
		w.anotar(l)
		return dominio.ComprobanteARCA{}, false, err
	}
	c, ok, err := w.interno.ConsultarComprobante(ctx, auth, ptoVta, cbteTipo, nro)
	l.LlegoAlInterno, l.Existe, l.CAE, l.Err = true, ok, c.CAE, err
	w.anotar(l)
	return c, ok, err
}

// CondicionesIVAReceptor pasa sin cortes ni registro: es una lectura de catálogo fuera del ciclo de emisión.
func (w *WSFE) CondicionesIVAReceptor(ctx context.Context, auth dominio.AuthWSFE, clase string) ([]dominio.CondicionIVA, error) {
	return w.interno.CondicionesIVAReceptor(ctx, auth, clase)
}
