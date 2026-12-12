package falso

import (
	"context"
	"fmt"
	"hash/fnv"
	"sync"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/dinero"
)

// WSFE es el WSFEv1 falso: determinista, sin red y sin reloj (la fecha viene en la solicitud).
// Numeración por (CUIT, PtoVta, CbteTipo); un número que no es el siguiente, o una fecha
// anterior a la del último, se rechaza con 10016 como ARCA.
// Perillas: Err, EmitirYPerderRespuesta, PerderRespuestaVeces, TARechazadoVeces, Rechazar(codigo), EmitirPorFuera, AlterarEmitido.
type WSFE struct {
	Err                    error
	EmitirYPerderRespuesta bool
	TARechazadoVeces       int
	PerderRespuestaVeces   int // las próximas N SolicitarCAE emiten y devuelven incierto

	mu         sync.Mutex
	rechazo    int
	llamadas   int
	solicitud  []dominio.SolicitudCAE
	auths      []dominio.AuthWSFE
	emitidos   map[claveWSFE]dominio.ComprobanteARCA
	ultimoNro  map[claveSerie]int64
	ultimaFech map[claveSerie]string
}

type claveSerie struct {
	cuit         string
	pv, cbteTipo int
}

type claveWSFE struct {
	claveSerie
	nro int64
}

// DocumentoRechazado es el DocNro que el falso siempre rechaza con 10015 (documento inválido).
const DocumentoRechazado = 11111111

var _ dominio.WSFE = (*WSFE)(nil)

// NuevoWSFE arma el falso.
func NuevoWSFE() *WSFE {
	return &WSFE{emitidos: map[claveWSFE]dominio.ComprobanteARCA{},
		ultimoNro: map[claveSerie]int64{}, ultimaFech: map[claveSerie]string{}}
}

// Rechazar hace que SolicitarCAE rechace con ese código (0 = apagado).
func (w *WSFE) Rechazar(codigo int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.rechazo = codigo
}

// EmitirPorFuera emite ese número como si lo hubiera hecho otro (la web de ARCA): ocupa la numeración
// y se puede consultar, pero no cuenta como solicitud ni como llamada.
func (w *WSFE) EmitirPorFuera(cuit string, s dominio.SolicitudCAE) {
	w.mu.Lock()
	defer w.mu.Unlock()
	k := claveSerie{cuit, s.PtoVta, s.CbteTipo}
	fecha := dominio.FechaCbte(s.Fecha)
	var asociados []dominio.CbteAsoc
	if s.Asociado != nil {
		asociados = []dominio.CbteAsoc{*s.Asociado}
	}
	w.ultimoNro[k], w.ultimaFech[k] = s.Nro, fecha
	w.emitidos[claveWSFE{k, s.Nro}] = dominio.ComprobanteARCA{
		PtoVta: s.PtoVta, CbteTipo: s.CbteTipo, Nro: s.Nro, Resultado: "A", CAE: caeDe(k, s.Nro), VenceCAE: venceDe(s.Fecha),
		ImpTotalCentavos: s.ImpTotalCentavos, DocTipo: s.DocTipo, DocNro: s.DocNro, CbteFch: fecha, Asociados: asociados}
}

// AlterarEmitido cambia el monto de un comprobante ya emitido.
func (w *WSFE) AlterarEmitido(cuit string, pv, tipo int, nro int64, monto dinero.Centavos) {
	w.mu.Lock()
	defer w.mu.Unlock()
	k := claveWSFE{claveSerie{cuit, pv, tipo}, nro}
	if c, ok := w.emitidos[k]; ok {
		c.ImpTotalCentavos = monto
		w.emitidos[k] = c
	}
}

// Llamadas cuenta todas las operaciones recibidas (incluidas las que fallan).
func (w *WSFE) Llamadas() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.llamadas
}

// Solicitudes son los pedidos de CAE recibidos, en orden.
func (w *WSFE) Solicitudes() []dominio.SolicitudCAE {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]dominio.SolicitudCAE(nil), w.solicitud...)
}

// Auths son las credenciales de cada operación recibida, en orden.
func (w *WSFE) Auths() []dominio.AuthWSFE {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]dominio.AuthWSFE(nil), w.auths...)
}

// entrar registra la operación y aplica las perillas de falla (con el candado tomado).
func (w *WSFE) entrar(auth dominio.AuthWSFE) error {
	w.llamadas++
	w.auths = append(w.auths, auth)
	if w.TARechazadoVeces > 0 {
		w.TARechazadoVeces--
		return dominio.ErrTARechazado
	}
	return w.Err
}

func (w *WSFE) UltimoAutorizado(_ context.Context, auth dominio.AuthWSFE, ptoVta, cbteTipo int) (int64, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.entrar(auth); err != nil {
		return 0, err
	}
	return w.ultimoNro[claveSerie{auth.CUIT, ptoVta, cbteTipo}], nil
}

func rechazar(codigo int) error {
	return &dominio.RechazoARCA{Observaciones: []dominio.Observacion{{Codigo: codigo, Mensaje: "Rechazo simulado."}}}
}

func (w *WSFE) SolicitarCAE(_ context.Context, auth dominio.AuthWSFE, s dominio.SolicitudCAE) (dominio.RespuestaCAE, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.solicitud = append(w.solicitud, s)
	if err := w.entrar(auth); err != nil {
		return dominio.RespuestaCAE{}, err
	}
	if err := s.Validar(); err != nil {
		return dominio.RespuestaCAE{}, err
	}
	if w.rechazo != 0 {
		return dominio.RespuestaCAE{}, rechazar(w.rechazo)
	}
	// Regla fija para probar «Reenviar» de punta a punta (e2e): el documento 11111111 se rechaza con 10015.
	if s.DocNro == DocumentoRechazado {
		return dominio.RespuestaCAE{}, rechazar(10015)
	}
	k := claveSerie{auth.CUIT, s.PtoVta, s.CbteTipo}
	fecha := dominio.FechaCbte(s.Fecha)
	var asociados []dominio.CbteAsoc
	if s.Asociado != nil {
		a := *s.Asociado
		if _, ok := w.emitidos[claveWSFE{claveSerie{auth.CUIT, a.PtoVta, a.Tipo}, a.Nro}]; !ok || a.Cuit != auth.CUIT {
			return dominio.RespuestaCAE{}, rechazar(10151) // el comprobante asociado no existe para este emisor
		}
		asociados = []dominio.CbteAsoc{a}
	}
	if s.Nro != w.ultimoNro[k]+1 || fecha < w.ultimaFech[k] {
		return dominio.RespuestaCAE{}, rechazar(10016)
	}
	w.ultimoNro[k], w.ultimaFech[k] = s.Nro, fecha
	cae, vence := caeDe(k, s.Nro), venceDe(s.Fecha)
	w.emitidos[claveWSFE{k, s.Nro}] = dominio.ComprobanteARCA{
		PtoVta: s.PtoVta, CbteTipo: s.CbteTipo, Nro: s.Nro, Resultado: "A", CAE: cae, VenceCAE: vence,
		ImpTotalCentavos: s.ImpTotalCentavos, DocTipo: s.DocTipo, DocNro: s.DocNro, CbteFch: fecha, Asociados: asociados}
	if w.PerderRespuestaVeces > 0 {
		w.PerderRespuestaVeces--
		return dominio.RespuestaCAE{}, dominio.ErrResultadoIncierto
	}
	if w.EmitirYPerderRespuesta {
		return dominio.RespuestaCAE{}, dominio.ErrResultadoIncierto
	}
	return dominio.RespuestaCAE{CAE: cae, VenceCAE: vence}, nil
}

func (w *WSFE) ConsultarComprobante(_ context.Context, auth dominio.AuthWSFE, ptoVta, cbteTipo int, nro int64) (dominio.ComprobanteARCA, bool, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.entrar(auth); err != nil {
		return dominio.ComprobanteARCA{}, false, err
	}
	c, ok := w.emitidos[claveWSFE{claveSerie{auth.CUIT, ptoVta, cbteTipo}, nro}]
	return c, ok, nil
}

func (w *WSFE) CondicionesIVAReceptor(_ context.Context, auth dominio.AuthWSFE, clase string) ([]dominio.CondicionIVA, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.entrar(auth); err != nil {
		return nil, err
	}
	return []dominio.CondicionIVA{{ID: 5, Desc: "Consumidor Final", Clase: clase}}, nil
}

// caeDe arma un CAE de 14 dígitos, igual para el mismo (CUIT, PV, tipo, número).
func caeDe(k claveSerie, nro int64) string {
	h := fnv.New64a()
	fmt.Fprintf(h, "%s|%d|%d|%d", k.cuit, k.pv, k.cbteTipo, nro)
	return fmt.Sprintf("%014d", h.Sum64()%100000000000000)
}

func venceDe(fecha time.Time) string {
	f, _ := time.Parse("20060102", dominio.FechaCbte(fecha))
	return f.AddDate(0, 0, 10).Format("20060102")
}
