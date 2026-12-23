// RN-10, CP-24, RN-11, RF-10 @PC-3 (T-PC3-03, tanda T3): servicio Emisor (cola por CUIT + punto de venta e idempotencia).
// Integración: SQLite temporal, WSAA y WSFE falsos (con un espía que mira la base desde dentro de cada llamada), reloj falso.
//
// Contrato fijado (sin stubs: no compila hasta que el dev cree estos símbolos):
//
//	servicio.NuevoEmisor(b *db.Base, repo RepoComprobantes, cli *ClienteWSFE, rel reloj.Reloj) *Emisor
//	  RepoComprobantes: interfaz de servicio que cumple *sqlite.Repositorio (e.Repo); métodos a criterio del dev
//	  (adaptadores/sqlite/comprobantes.go). Las pruebas leen la tabla con SQL, no por el repositorio.
//	(*Emisor).Emitir(ctx context.Context, id int64) error   // id = comprobante_fiscal.id; vale para el outbox (al menos una vez)
//	Resultados (se comparan con errors.Is / errors.As):
//	  - aprobado, o ya FacturadaCAE / RechazadaARCA (no hace nada, sin llamar a ARCA ni a WSAA): nil
//	  - rechazo firme de ARCA: *dominio.RechazoARCA (RechazadaARCA, numero y fecha_cbte NULL), solo la vez que ocurre
//	  - respuesta perdida / sin conexión: dominio.ErrResultadoIncierto; conserva número y fecha; intentos+1
//	  - otro comprobante de la serie con número sin CAE (en la base, aunque sea de otro Emisor), o el UNIQUE de la base
//	    al reservar el número: dominio.ErrSerieOcupada (sin llamar a ARCA si ya se sabe antes de UltimoAutorizado)
//	  - ARCA tiene el número con otro contenido: dominio.ErrConflictoCAE; queda PendienteCAE con su número y
//	    bloquea la serie (los demás reciben ErrSerieOcupada) hasta que lo resuelva una persona (T-PC3-08)
//	  - punto de venta guardado en el comprobante distinto del vigente del CUIT: dominio.ErrPVCambiado, sin llamar a ARCA
//	Orden por comprobante sin número: serie ocupada -> UltimoAutorizado+1 -> UPDATE numero + fecha_cbte (BA, reloj) en
//	transacción propia -> SolicitarCAE. Con número: ConsultarComprobante -> (adopta | reenvía el MISMO número | incierto
//	| conflicto). Las llamadas a ARCA nunca van dentro de una transacción de escritura.
//	Fixture: fiscaltest.(*Entorno).NuevoComprobante(cuit, fiscaltest.DatosComprobante{}) int64 (ya escrito).
package servicio_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pos/backend/internal/fiscal/adaptadores/falso"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
)

// paso es un guion para SolicitarCAE: nil delega en el falso.
type paso func(dominio.SolicitudCAE) (dominio.RespuestaCAE, error)

func incierto(dominio.SolicitudCAE) (dominio.RespuestaCAE, error) {
	return dominio.RespuestaCAE{}, dominio.ErrResultadoIncierto
}

func rechazo10016(dominio.SolicitudCAE) (dominio.RespuestaCAE, error) {
	return dominio.RespuestaCAE{}, &dominio.RechazoARCA{Observaciones: []dominio.Observacion{{Codigo: 10016, Mensaje: "x"}}}
}

// espia envuelve el WSFE falso: cuenta, sigue un guion y, en cada llamada, comprueba que no hay una
// transacción de escritura abierta (si la hubiera, BeginTx no consigue la conexión del escritor).
type espia struct {
	*falso.WSFE
	base *db.Base

	mu             sync.Mutex
	guion          []paso
	solicitudes    []dominio.SolicitudCAE
	violaciones    []string
	enSolicitar    func(cuit string)
	enUltimo       func()
	consultaSinCAE bool // ConsultarComprobante devuelve existe=true con CAE vacío
	enVuelo        int32
	maxEnVuelo     int32
}

func (e *espia) entrar(op string) {
	ctx, cancelar := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelar()
	err := e.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := tx.ExecContext(ctx, "SELECT 1")
		return err
	})
	if err != nil {
		e.mu.Lock()
		e.violaciones = append(e.violaciones, fmt.Sprintf("%s con transacción de escritura abierta: %v", op, err))
		e.mu.Unlock()
	}
}

func (e *espia) UltimoAutorizado(ctx context.Context, a dominio.AuthWSFE, pv, tipo int) (int64, error) {
	e.entrar("UltimoAutorizado")
	if e.enUltimo != nil {
		e.enUltimo()
	}
	return e.WSFE.UltimoAutorizado(ctx, a, pv, tipo)
}

func (e *espia) ConsultarComprobante(ctx context.Context, a dominio.AuthWSFE, pv, tipo int, nro int64) (dominio.ComprobanteARCA, bool, error) {
	e.entrar("ConsultarComprobante")
	c, ok, err := e.WSFE.ConsultarComprobante(ctx, a, pv, tipo, nro)
	if e.consultaSinCAE && ok {
		c.CAE = ""
	}
	return c, ok, err
}

func (e *espia) SolicitarCAE(ctx context.Context, a dominio.AuthWSFE, s dominio.SolicitudCAE) (dominio.RespuestaCAE, error) {
	e.entrar("SolicitarCAE")
	n := atomic.AddInt32(&e.enVuelo, 1)
	defer atomic.AddInt32(&e.enVuelo, -1)
	for {
		m := atomic.LoadInt32(&e.maxEnVuelo)
		if n <= m || atomic.CompareAndSwapInt32(&e.maxEnVuelo, m, n) {
			break
		}
	}
	runtime.Gosched()
	e.mu.Lock()
	e.solicitudes = append(e.solicitudes, s)
	var p paso
	if len(e.guion) > 0 {
		p, e.guion = e.guion[0], e.guion[1:]
	}
	hook := e.enSolicitar
	e.mu.Unlock()
	if hook != nil {
		hook(a.CUIT)
	}
	if p != nil {
		return p(s)
	}
	return e.WSFE.SolicitarCAE(ctx, a, s)
}

func (e *espia) nSolicitudes() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.solicitudes)
}

type em struct {
	*fx
	w   *falso.WSFE
	esp *espia
	em  *servicio.Emisor
}

func (m *em) nuevoEspia(w *falso.WSFE) *espia {
	e := &espia{WSFE: w, base: m.Base}
	m.T.Cleanup(func() {
		e.mu.Lock()
		defer e.mu.Unlock()
		for _, v := range e.violaciones {
			m.T.Errorf("ARCA dentro de una transacción: %s", v)
		}
	})
	return e
}

// emisorCon arma un Emisor sobre la misma base con otro espía (otro "proceso").
func (m *em) emisorCon(esp *espia) *servicio.Emisor {
	cli := servicio.NuevoClienteWSFE(m.Base, m.Repo, m.TA, esp)
	return servicio.NuevoEmisor(m.Base, m.Repo, cli, m.Reloj)
}

func nuevoEm(t *testing.T) *em {
	t.Helper()
	f := nuevoFx(t)
	f.SQL(`UPDATE cuit_monotributo SET punto_venta = ? WHERE cuit = ?`, puntoVenta, f.cuit)
	m := &em{fx: f, w: falso.NuevoWSFE()}
	m.esp = m.nuevoEspia(m.w)
	m.em = m.emisorCon(m.esp)
	return m
}

func (m *em) nuevo() int64 { return m.NuevoComprobante(m.cuit, fiscaltest.DatosComprobante{}) }

type fila struct {
	Estado   string
	Numero   sql.NullInt64
	Fecha    sql.NullString
	CAE      sql.NullString
	CAEVto   sql.NullString
	Intentos int
}

func (m *em) fila(id int64) fila {
	m.T.Helper()
	var f fila
	err := m.Base.Lector().QueryRowContext(m.T.Context(),
		`SELECT estado, numero, fecha_cbte, cae, cae_vto, intentos FROM comprobante_fiscal WHERE id = ?`, id).
		Scan(&f.Estado, &f.Numero, &f.Fecha, &f.CAE, &f.CAEVto, &f.Intentos)
	if err != nil {
		m.T.Fatalf("leer comprobante %d: %v", id, err)
	}
	return f
}

func (m *em) arca(nro int64) (dominio.ComprobanteARCA, bool) {
	m.T.Helper()
	c, ok, err := m.w.ConsultarComprobante(m.T.Context(), dominio.AuthWSFE{CUIT: m.cuit}, puntoVenta, 11, nro)
	if err != nil {
		m.T.Fatal(err)
	}
	return c, ok
}

func (m *em) emitir(id int64) error { return m.em.Emitir(m.Ctx, id) }

func (m *em) debeEmitir(id int64) {
	m.T.Helper()
	if err := m.emitir(id); err != nil {
		m.T.Fatalf("Emitir(%d) = %v; quiero nil", id, err)
	}
}

func (m *em) debePendiente(id int64, numero int64) fila {
	m.T.Helper()
	f := m.fila(id)
	if f.Estado != "PendienteCAE" || f.Numero.Int64 != numero || !f.Numero.Valid || f.CAE.Valid {
		m.T.Fatalf("fila = %+v; quiero PendienteCAE con número %d y sin CAE", f, numero)
	}
	return f
}

func (m *em) debeFacturada(id, numero int64) fila {
	m.T.Helper()
	f := m.fila(id)
	if f.Estado != "FacturadaCAE" || f.Numero.Int64 != numero || len(f.CAE.String) != 14 || !f.CAEVto.Valid {
		m.T.Fatalf("fila = %+v; quiero FacturadaCAE número %d con CAE de 14 dígitos", f, numero)
	}
	return f
}

// RN-10: el número y la fecha están en la base ANTES de pedir el CAE (si el proceso muere ahí, no se pierde).
func TestEmitir_NumeroGuardadoAntesDeEnviar(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	vio := 0
	m.esp.enSolicitar = func(string) {
		vio++
		f := m.fila(id)
		if f.Estado != "PendienteCAE" || f.Numero.Int64 != 1 || f.Fecha.String != "2026-12-11" || f.CAE.Valid {
			t.Errorf("dentro de SolicitarCAE: %+v; quiero PendienteCAE, número 1, fecha 2026-12-11, sin CAE", f)
		}
	}
	m.debeEmitir(id)
	if vio != 1 {
		t.Fatalf("SolicitarCAE vista %d veces; quiero 1", vio)
	}
	m.debeFacturada(id, 1)
}

// CP-24, RN-10: ARCA emitió pero la respuesta se perdió; tras el reinicio (Emisor nuevo) se consulta y se adopta el CAE.
func TestEmitir_RespuestaPerdidaRecuperaCAE(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	m.w.PerderRespuestaVeces = 1
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	f := m.debePendiente(id, 1)
	if f.Intentos != 1 {
		t.Errorf("intentos = %d; quiero 1", f.Intentos)
	}
	reinicio := m.emisorCon(m.esp) // mismo ARCA y misma base, memoria nueva
	if err := reinicio.Emitir(m.Ctx, id); err != nil {
		t.Fatalf("tras el reinicio: %v", err)
	}
	f = m.debeFacturada(id, 1)
	if arca, ok := m.arca(1); !ok || f.CAE.String != arca.CAE {
		t.Errorf("CAE guardado %q; el de ARCA %q (existe %v)", f.CAE.String, arca.CAE, ok)
	}
	if n := len(m.w.Solicitudes()); n != 1 {
		t.Errorf("ARCA recibió %d SolicitarCAE; quiero exactamente 1 (CP-24: sin factura duplicada)", n)
	}
}

// RN-10, CP-24: ARCA no recibió el pedido (cayó antes): se reenvía el MISMO número, no uno nuevo.
func TestEmitir_NoExisteReenviaMismoNumero(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	m.esp.guion = []paso{incierto}
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	m.debePendiente(id, 1)
	m.debeEmitir(id)
	m.debeFacturada(id, 1)
	if len(m.esp.solicitudes) != 2 || m.esp.solicitudes[0].Nro != 1 || m.esp.solicitudes[1].Nro != 1 {
		t.Errorf("solicitudes = %+v; quiero dos pedidos con el número 1", m.esp.solicitudes)
	}
	if !m.esp.solicitudes[0].Fecha.Equal(m.esp.solicitudes[1].Fecha) {
		t.Errorf("la fecha cambió entre envíos")
	}
}

// RN-10: no existe N, pero ARCA ya autorizó más (otra emisión): no se sabe qué pasó; no se reenvía ni se libera.
func TestEmitir_NoExisteYUltimoSuperaEsIncierto(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	m.esp.guion = []paso{incierto}
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	m.w.EmitirPorFuera(m.cuit, dominio.NuevaFacturaC(puntoVenta, 2, fiscaltest.Ahora, 99, 0, 150000, 5))
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	m.debePendiente(id, 1)
	if m.esp.nSolicitudes() != 1 {
		t.Errorf("SolicitarCAE llamada %d veces; quiero 1 (no se reenvía a ciegas)", m.esp.nSolicitudes())
	}
}

// ARCA tiene el número guardado con otro monto: no se adopta ese CAE (RN-10).
func conflicto(t *testing.T) (*em, int64) {
	t.Helper()
	m := nuevoEm(t)
	id := m.nuevo()
	m.w.PerderRespuestaVeces = 1
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	m.w.AlterarEmitido(m.cuit, puntoVenta, 11, 1, 99900)
	return m, id
}

func TestEmitir_ConflictoNoAdopta(t *testing.T) {
	m, id := conflicto(t)
	esperarError(t, m.emitir(id), dominio.ErrConflictoCAE)
	m.debePendiente(id, 1)
	if m.esp.nSolicitudes() != 1 {
		t.Errorf("SolicitarCAE llamada %d veces; quiero 1", m.esp.nSolicitudes())
	}
}

// Un incidente bloquea su serie a propósito (plan v2.3): nadie más emite hasta que una persona lo resuelva.
func TestEmitir_IncidenteBloqueaSerie(t *testing.T) {
	m, id := conflicto(t)
	esperarError(t, m.emitir(id), dominio.ErrConflictoCAE)
	otro := m.nuevo()
	llamadas := m.w.Llamadas()
	esperarError(t, m.emitir(otro), dominio.ErrSerieOcupada)
	if f := m.fila(otro); f.Numero.Valid || f.Estado != "PendienteCAE" {
		t.Errorf("el bloqueado quedó %+v; quiero sin número", f)
	}
	if m.w.Llamadas() != llamadas {
		t.Errorf("ARCA recibió %d llamadas más; quiero 0", m.w.Llamadas()-llamadas)
	}
	esperarError(t, m.emitir(id), dominio.ErrConflictoCAE) // sigue igual al reintentar
}

// RN-10, v2.1: rechazo del primer envío: RechazadaARCA y se libera el número y la fecha; el siguiente lo reusa.
func TestEmitir_RechazoLiberaNumeroYFecha(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	m.w.Rechazar(10015)
	var r *dominio.RechazoARCA
	if err := m.emitir(id); !errors.As(err, &r) {
		t.Fatalf("Emitir = %v; quiero *RechazoARCA", err)
	}
	f := m.fila(id)
	if f.Estado != "RechazadaARCA" || f.Numero.Valid || f.Fecha.Valid || f.CAE.Valid {
		t.Fatalf("fila = %+v; quiero RechazadaARCA sin número, sin fecha y sin CAE", f)
	}
	m.w.Rechazar(0)
	sig := m.nuevo()
	m.debeEmitir(sig)
	m.debeFacturada(sig, 1)
}

// v2.1.3: tras un envío incierto, un rechazo se consulta antes de liberar el número (3 ramas).
func TestEmitir_RechazoEnReenvioConsultaAntesDeLiberar(t *testing.T) {
	preparar := func(t *testing.T, segundo paso) (*em, int64) {
		m := nuevoEm(t)
		id := m.nuevo()
		m.esp.guion = []paso{incierto, segundo}
		esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
		return m, id
	}
	t.Run("no existe y el último es N-1: rechazo real, libera", func(t *testing.T) {
		m, id := preparar(t, rechazo10016)
		var r *dominio.RechazoARCA
		if err := m.emitir(id); !errors.As(err, &r) {
			t.Fatalf("Emitir = %v; quiero *RechazoARCA", err)
		}
		if f := m.fila(id); f.Estado != "RechazadaARCA" || f.Numero.Valid || f.Fecha.Valid {
			t.Fatalf("fila = %+v; quiero RechazadaARCA sin número ni fecha", f)
		}
	})
	t.Run("existe con el mismo contenido: adopta el CAE", func(t *testing.T) {
		var m *em
		m, id := preparar(t, func(s dominio.SolicitudCAE) (dominio.RespuestaCAE, error) {
			m.w.EmitirPorFuera(m.cuit, s) // ARCA lo emitió pese a devolver el rechazo
			return rechazo10016(s)
		})
		m.debeEmitir(id)
		f := m.debeFacturada(id, 1)
		if arca, _ := m.arca(1); f.CAE.String != arca.CAE {
			t.Errorf("CAE %q; el de ARCA %q", f.CAE.String, arca.CAE)
		}
	})
	t.Run("cualquier otro caso: incierto, conserva el número", func(t *testing.T) {
		var m *em
		m, id := preparar(t, func(s dominio.SolicitudCAE) (dominio.RespuestaCAE, error) {
			s.Nro = 2
			m.w.EmitirPorFuera(m.cuit, s) // el último de ARCA salta a 2 y el 1 no existe
			return rechazo10016(s)
		})
		esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
		m.debePendiente(id, 1)
	})
}

// El outbox entrega al menos una vez: repetir sobre algo ya resuelto no toca ARCA ni WSAA.
func TestEmitir_Idempotente(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	m.debeEmitir(id)
	antes := m.fila(id)
	llamadas, ta := m.w.Llamadas(), m.WSAA.Llamadas()
	m.debeEmitir(id) // FacturadaCAE: no hace nada
	if m.fila(id) != antes || m.w.Llamadas() != llamadas || m.WSAA.Llamadas() != ta {
		t.Errorf("repetir sobre lo facturado cambió la fila o llamó a ARCA/WSAA")
	}
	m.w.Rechazar(10015)
	rech := m.nuevo()
	_ = m.emitir(rech)
	llamadas, ta = m.w.Llamadas(), m.WSAA.Llamadas()
	m.debeEmitir(rech) // RechazadaARCA: no hace nada
	if m.w.Llamadas() != llamadas || m.WSAA.Llamadas() != ta {
		t.Errorf("ARCA %d y WSAA %d llamadas más; quiero 0 y 0", m.w.Llamadas()-llamadas, m.WSAA.Llamadas()-ta)
	}
}

// RN-10: la misma serie se emite de a una; los números salen únicos y consecutivos (correr con -race).
func TestEmitir_MismaSerieSerializa(t *testing.T) {
	m := nuevoEm(t)
	const n = 8
	ids := make([]int64, n)
	for i := range ids {
		ids[i] = m.nuevo()
	}
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = m.emitir(ids[i])
		}()
	}
	wg.Wait()
	var nums []int
	for i, id := range ids {
		if errs[i] != nil {
			t.Errorf("Emitir(%d) = %v; quiero nil", id, errs[i])
			continue
		}
		nums = append(nums, int(m.debeFacturada(id, m.fila(id).Numero.Int64).Numero.Int64))
	}
	sort.Ints(nums)
	for i, v := range nums {
		if v != i+1 {
			t.Fatalf("números %v; quiero 1..%d", nums, n)
		}
	}
	if m.esp.maxEnVuelo != 1 {
		t.Errorf("hubo %d SolicitarCAE a la vez; quiero 1", m.esp.maxEnVuelo)
	}
}

// RN-10: series de distinto CUIT no se frenan entre sí (las dos están dentro de SolicitarCAE a la vez).
func TestEmitir_OtraSerieEnParalelo(t *testing.T) {
	m := nuevoEm(t)
	m.ConCertificado(fiscaltest.CuitB)
	m.SQL(`UPDATE cuit_monotributo SET punto_venta = ? WHERE cuit = ?`, puntoVenta, fiscaltest.CuitB)
	a, b := m.nuevo(), m.NuevoComprobante(fiscaltest.CuitB, fiscaltest.DatosComprobante{})
	llegan := map[string]chan struct{}{m.cuit: make(chan struct{}), fiscaltest.CuitB: make(chan struct{})}
	m.esp.enSolicitar = func(cuit string) {
		close(llegan[cuit])
		for otro, ch := range llegan {
			if otro == cuit {
				continue
			}
			select {
			case <-ch:
			case <-time.After(5 * time.Second):
				t.Errorf("%s esperó en vano a la otra serie: se serializan", cuit)
			}
		}
	}
	var wg sync.WaitGroup
	for _, id := range []int64{a, b} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := m.emitir(id); err != nil {
				t.Errorf("Emitir(%d) = %v", id, err)
			}
		}()
	}
	wg.Wait()
	m.debeFacturada(a, 1)
	m.debeFacturada(b, 1)
}

// CP-24: uno incierto en el medio no deja huecos ni duplicados; el posterior espera.
func TestEmitir_SecuenciaSinHuecos(t *testing.T) {
	m := nuevoEm(t)
	var ids []int64
	for range 5 {
		ids = append(ids, m.nuevo())
	}
	m.esp.guion = []paso{nil, incierto}
	m.debeEmitir(ids[0])
	esperarError(t, m.emitir(ids[1]), dominio.ErrResultadoIncierto)
	llamadas := m.w.Llamadas()
	esperarError(t, m.emitir(ids[2]), dominio.ErrSerieOcupada)
	if m.fila(ids[2]).Numero.Valid || m.w.Llamadas() != llamadas {
		t.Errorf("el posterior debe esperar sin número y sin llamar a ARCA")
	}
	m.debeEmitir(ids[1]) // se resuelve el incierto (mismo número 2)
	for _, id := range ids[2:] {
		m.debeEmitir(id)
	}
	for i, id := range ids {
		m.debeFacturada(id, int64(i+1))
	}
	if n := len(m.w.Solicitudes()); n != 5 {
		t.Errorf("ARCA autorizó %d; quiero 5", n)
	}
}

// RN-10: la fecha se congela al asignar el número; reintentar días después no la cambia.
func TestEmitir_FechaCongelada(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	m.esp.guion = []paso{incierto}
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	m.Reloj.Avanzar(48 * time.Hour)
	m.debeEmitir(id)
	f := m.debeFacturada(id, 1)
	if f.Fecha.String != "2026-12-11" {
		t.Errorf("fecha_cbte = %q; quiero 2026-12-11", f.Fecha.String)
	}
	if s := m.esp.solicitudes[1]; dominio.FechaCbte(s.Fecha) != "20261211" {
		t.Errorf("el reenvío llevó la fecha %s; quiero 20261211", dominio.FechaCbte(s.Fecha))
	}
}

// RN-10: si el punto de venta del CUIT cambió, no se envía con otro.
func TestEmitir_PVCambiado(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	m.esp.guion = []paso{incierto}
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	m.SQL(`UPDATE cuit_monotributo SET punto_venta = ? WHERE cuit = ?`, puntoVenta+1, m.cuit)
	llamadas := m.w.Llamadas()
	esperarError(t, m.emitir(id), dominio.ErrPVCambiado)
	if m.w.Llamadas() != llamadas || m.esp.nSolicitudes() != 1 {
		t.Errorf("ARCA recibió llamadas con el PV cambiado")
	}
	m.debePendiente(id, 1)
}

// RN-10 (auditoría 2026-12-22, B3): si cambian el punto de venta justo entre pedir el último número y mandar la factura,
// sale con el punto de venta en el que se reservó su número.
func TestEmitir_PVCambiaEnElMedio(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	m.esp.enUltimo = func() {
		m.esp.enUltimo = nil
		m.SQL(`UPDATE cuit_monotributo SET punto_venta = ? WHERE cuit = ?`, puntoVenta+1, m.cuit)
	}
	if err := m.emitir(id); err != nil {
		t.Fatal(err)
	}
	if n := m.esp.nSolicitudes(); n != 1 || m.esp.solicitudes[0].PtoVta != puntoVenta {
		t.Errorf("solicitudes = %+v; quiero una, con el punto de venta %d", m.esp.solicitudes, puntoVenta)
	}
}

// RN-11: la condición IVA del receptor viaja siempre (5 Consumidor Final por defecto) y se respeta si es otra.
func TestEmitir_CondicionIVAPorDefecto5(t *testing.T) {
	m := nuevoEm(t)
	cf := m.nuevo()
	ri := m.NuevoComprobante(m.cuit, fiscaltest.DatosComprobante{DocTipo: 80, DocNro: 20123456786, Condicion: 6})
	m.debeEmitir(cf)
	m.debeEmitir(ri)
	s := m.esp.solicitudes
	if len(s) != 2 || s[0].CondicionIVAReceptorId != 5 || s[1].CondicionIVAReceptorId != 6 || s[1].DocTipo != 80 {
		t.Errorf("solicitudes = %+v; quiero condición 5 y luego 6 (doc 80)", s)
	}
}

// v2.6: dos Emisores sobre la misma base (sin memoria compartida): la base impide duplicar o saltear.
func TestEmitir_DosEmisoresMismaBase(t *testing.T) {
	segundo := func(m *em) (*servicio.Emisor, *espia) {
		esp := m.nuevoEspia(falso.NuevoWSFE()) // su ARCA piensa que el último es 0
		return m.emisorCon(esp), esp
	}
	t.Run("el primero ya facturó el 1: el segundo no puede reusarlo", func(t *testing.T) {
		m := nuevoEm(t)
		a, b := m.nuevo(), m.nuevo()
		m.debeEmitir(a)
		e2, esp2 := segundo(m)
		esperarError(t, e2.Emitir(m.Ctx, b), dominio.ErrSerieOcupada)
		if m.fila(b).Numero.Valid || esp2.nSolicitudes() != 0 {
			t.Errorf("el segundo emisor no debe quedarse con el número ni enviar")
		}
		if n := m.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE numero = 1`); n != 1 {
			t.Errorf("hay %d comprobantes con el número 1; quiero 1", n)
		}
	})
	t.Run("el primero tiene un número en vuelo: el segundo espera", func(t *testing.T) {
		m := nuevoEm(t)
		a, b := m.nuevo(), m.nuevo()
		m.esp.guion = []paso{incierto}
		esperarError(t, m.emitir(a), dominio.ErrResultadoIncierto)
		e2, esp2 := segundo(m)
		esperarError(t, e2.Emitir(m.Ctx, b), dominio.ErrSerieOcupada)
		if m.fila(b).Numero.Valid || esp2.nSolicitudes() != 0 {
			t.Errorf("el segundo emisor no debe quedarse con el número ni enviar")
		}
	})
}

// RN-10: ARCA nunca se llama dentro de una transacción de escritura (el espía lo vigila en todas las pruebas;
// acá se recorre el camino largo: número, incierto, consulta, reenvío, rechazo y adopción, y se exige que haya llamadas).
func TestEmitir_ARCANuncaDentroDeTransaccion(t *testing.T) {
	m := nuevoEm(t)
	a, b := m.nuevo(), m.nuevo()
	m.esp.guion = []paso{incierto}
	_ = m.emitir(a) // UltimoAutorizado + SolicitarCAE
	m.debeEmitir(a) // ConsultarComprobante + SolicitarCAE
	m.w.Rechazar(10015)
	_ = m.emitir(b)
	if m.w.Llamadas() < 5 {
		t.Fatalf("solo %d llamadas a ARCA; la vigilancia no se ejerció", m.w.Llamadas())
	}
	m.esp.mu.Lock()
	defer m.esp.mu.Unlock()
	if len(m.esp.violaciones) != 0 {
		t.Errorf("violaciones: %v", m.esp.violaciones)
	}
	m.esp.violaciones = nil // ya informadas
}

// guardarNumero deja el comprobante como si el proceso hubiera caído durante SolicitarCAE: número y fecha
// guardados, intentos en 0.
func (m *em) guardarNumero(id, numero int64) {
	m.T.Helper()
	m.SQL(`UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = '2026-12-11' WHERE id = ?`, numero, id)
}

// RN-10, CP-24: corte tras el envío con intentos=0 y número guardado: el rechazo del reenvío NO libera a ciegas.
func TestEmitir_RechazoConNumeroPrevioSinIntentosConsulta(t *testing.T) {
	t.Run("ARCA ya avanzó: incierto, conserva el número", func(t *testing.T) {
		m := nuevoEm(t)
		id := m.nuevo()
		m.guardarNumero(id, 1)
		var w *em = m
		m.esp.guion = []paso{func(s dominio.SolicitudCAE) (dominio.RespuestaCAE, error) {
			s.Nro = 2
			w.w.EmitirPorFuera(w.cuit, s) // el último de ARCA salta a 2 y el 1 no existe
			return rechazo10016(s)
		}}
		esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
		f := m.debePendiente(id, 1)
		if f.Intentos != 1 {
			t.Errorf("intentos = %d; quiero 1", f.Intentos)
		}
	})
	t.Run("rechazo real (último N-1): libera", func(t *testing.T) {
		m := nuevoEm(t)
		id := m.nuevo()
		m.guardarNumero(id, 1)
		m.esp.guion = []paso{rechazo10016}
		var r *dominio.RechazoARCA
		if err := m.emitir(id); !errors.As(err, &r) {
			t.Fatalf("Emitir = %v; quiero *RechazoARCA", err)
		}
		if f := m.fila(id); f.Estado != "RechazadaARCA" || f.Numero.Valid || f.Fecha.Valid {
			t.Fatalf("fila = %+v; quiero RechazadaARCA sin número ni fecha", f)
		}
	})
}

// RN-10: ARCA dice que existe pero sin CAE: no se adopta ni se reenvía; sigue incierto con el número.
func TestEmitir_ExisteSinCAEEsIncierto(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	m.guardarNumero(id, 1)
	m.w.EmitirPorFuera(m.cuit, dominio.NuevaFacturaC(puntoVenta, 1, fiscaltest.Ahora, 99, 0, 150000, 5))
	m.esp.consultaSinCAE = true
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	f := m.debePendiente(id, 1)
	if f.Intentos != 1 {
		t.Errorf("intentos = %d; quiero 1", f.Intentos)
	}
	if m.esp.nSolicitudes() != 0 {
		t.Errorf("SolicitarCAE llamada %d veces; quiero 0", m.esp.nSolicitudes())
	}
}

// RN-19: tras un rechazo que libera número y fecha, el siguiente número trae la fecha del momento.
func TestEmitir_RN19_FechaNuevaTrasLiberar(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	m.w.Rechazar(10015)
	var r *dominio.RechazoARCA
	if err := m.emitir(id); !errors.As(err, &r) {
		t.Fatalf("Emitir = %v; quiero *RechazoARCA", err)
	}
	m.w.Rechazar(0)
	m.Reloj.Avanzar(48 * time.Hour)
	sig := m.nuevo()
	m.debeEmitir(sig)
	if f := m.debeFacturada(sig, 1); f.Fecha.String != "2026-12-13" {
		t.Errorf("fecha_cbte = %q; quiero 2026-12-13", f.Fecha.String)
	}
}

// RN-19 RN-10 ADR-0045 @PC-3 (T-PC3-08): un número con más de 5 días (fecha_cbte + 5, día de Buenos Aires) no se reenvía:
// se consulta; si ARCA lo tiene se adopta y si no, ErrVencido (cierre VENCIDO) y la serie queda trabada hasta destrabar.
//
//	dominio.ErrVencido = &dominio.Error{"VENCIDO", ...}; el manejador cierra el evento con terminal(ErrVencido.Codigo).
func TestEmitirVencidoNoReenvia(t *testing.T) {
	m := nuevoMj(t)
	id := m.nuevo()
	m.esp.guion = []paso{incierto}
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto) // número 1, fecha 2026-12-11; ARCA no lo tiene
	solicitudes := m.esp.nSolicitudes()
	m.Reloj.Avanzar(5 * 24 * time.Hour) // 2026-12-16: último día válido, todavía se reenvía
	m.esp.guion = []paso{incierto}
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	if m.esp.nSolicitudes() != solicitudes+1 {
		t.Fatalf("el día 5 todavía se reenvía: solicitudes = %d", m.esp.nSolicitudes())
	}

	m.Reloj.Avanzar(24 * time.Hour) // 2026-12-17: vencido
	antes, sol := m.w.Llamadas(), m.esp.nSolicitudes()
	if err := m.emitir(id); !errors.Is(err, dominio.ErrVencido) {
		t.Fatalf("Emitir vencido = %v; quiero ErrVencido", err)
	}
	if m.w.Llamadas() <= antes {
		t.Error("tiene que consultar a ARCA (FECompConsultar) antes de decidir")
	}
	if m.esp.nSolicitudes() != sol {
		t.Errorf("SolicitarCAE = %d veces más; quiero 0", m.esp.nSolicitudes()-sol)
	}
	m.debePendiente(id, 1) // sigue PendienteCAE con su número: lo resuelve el destrabe

	ev := m.publicar(id)
	m.procesar()
	m.terminado(ev, "VENCIDO")
}

// Vencido pero ARCA lo tiene (respuesta perdida): se adopta el CAE, no se cierra VENCIDO.
func TestEmitirVencidoAdoptaSiARCALoTiene(t *testing.T) {
	m := nuevoEm(t)
	id := m.nuevo()
	m.w.PerderRespuestaVeces = 1
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	m.Reloj.Avanzar(6 * 24 * time.Hour)
	m.debeEmitir(id)
	m.debeFacturada(id, 1)
}
