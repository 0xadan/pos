// RN-10, CP-24, RN-11, RF-10 @PC-3 (T-PC3-03, tanda T4): manejador del evento ComprobanteEmisionPedida sobre el
// outbox REAL (reloj falso, ProcesarUno, sin esperas reales) y el WSFE falso.
//
// Contrato fijado (sin stubs: no compila hasta que el dev cree estos símbolos), en backend/internal/fiscal/servicio:
//
//	const EventoComprobanteEmisionPedida = "ComprobanteEmisionPedida"   // payload {"comprobante_id": <id>}
//	const EsperaSerieOcupada = 30 * time.Second                          // SeguirEn ante ErrSerieOcupada (plan v2.3)
//	func NuevoManejadorEmision(e *Emisor) *ManejadorEmision              // implementa outbox.Manejador
//	func (*ManejadorEmision) Registrar(o *outbox.Outbox)                 // con outbox.Politica{MaxIntentos: outbox.SinTope}
//
// Resultados de Manejar:
//   - aprobado, o comprobante ya resuelto (Facturada/Rechazada): PROCESADO, sin llamar a ARCA la segunda vez
//   - incierto / sin conexión (dominio.ErrResultadoIncierto): error -> PENDIENTE con espera outbox.Espera(intento); sin tope
//   - ErrSerieOcupada: Resultado{SeguirEn: EsperaSerieOcupada} -> PENDIENTE, intentos sin sumar, sin ultimo_error
//   - rechazo firme, ErrConflictoCAE, ErrPVCambiado, comprobante inexistente: el evento TERMINA sin reintento
//     (estado PROCESADO o ERROR, a criterio del dev) y ultimo_error lleva SOLO un código fijo, sin texto de ARCA:
//     "rechazo_arca" | "CONFLICTO_CAE" | "PV_CAMBIADO" | "no_existe". Los logs tampoco llevan texto de ARCA.
package servicio_test

import (
	"bytes"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
)

const textoARCA = "TEXTO-DE-ARCA-<xml>secreto</xml>"

type mj struct {
	*em
	o    *outbox.Outbox
	logs *bytes.Buffer
}

func nuevoMj(t *testing.T) *mj {
	t.Helper()
	m := nuevoEm(t)
	return m.conOutbox()
}

func (m *em) conOutbox() *mj {
	logs := &bytes.Buffer{}
	return m.conOutboxDe(m.em, logs)
}

func (m *em) conOutboxDe(e *servicio.Emisor, logs *bytes.Buffer) *mj {
	o := outbox.Nuevo(m.Base, m.Reloj, slog.New(slog.NewJSONHandler(io.MultiWriter(logs, io.Discard), nil)))
	servicio.NuevoManejadorEmision(e).Registrar(o)
	return &mj{em: m, o: o, logs: logs}
}

func (m *mj) publicar(id int64) int64 {
	m.T.Helper()
	var evID int64
	err := m.Base.EnTransaccion(m.Ctx, func(tx db.Ejecutor) (err error) {
		evID, err = m.o.Publicar(m.Ctx, tx, servicio.EventoComprobanteEmisionPedida, map[string]int64{"comprobante_id": id})
		return err
	})
	if err != nil {
		m.T.Fatal(err)
	}
	return evID
}

type filaOutbox struct {
	Estado   string
	Intentos int
	Proximo  string
	Error    sql.NullString
}

func (m *mj) evento(id int64) filaOutbox {
	m.T.Helper()
	var f filaOutbox
	err := m.Base.Lector().QueryRowContext(m.Ctx,
		`SELECT estado, intentos, proximo_intento, ultimo_error FROM outbox WHERE id = ?`, id).
		Scan(&f.Estado, &f.Intentos, &f.Proximo, &f.Error)
	if err != nil {
		m.T.Fatal(err)
	}
	return f
}

// procesar corre un evento y exige que haya habido uno.
func (m *mj) procesar() {
	m.T.Helper()
	hubo, err := m.o.ProcesarUno(m.Ctx)
	if err != nil || !hubo {
		m.T.Fatalf("ProcesarUno = (%v, %v); quiero (true, nil)", hubo, err)
	}
}

func (m *mj) nadaPendiente() {
	m.T.Helper()
	if hubo, err := m.o.ProcesarUno(m.Ctx); err != nil || hubo {
		m.T.Fatalf("ProcesarUno = (%v, %v); quiero (false, nil): nada vencido", hubo, err)
	}
}

// terminado: sin reintento, con el código fijo y sin texto de ARCA en ultimo_error ni en los logs.
func (m *mj) terminado(evID int64, codigo string) {
	m.T.Helper()
	f := m.evento(evID)
	if f.Estado != "PROCESADO" && f.Estado != "ERROR" {
		m.T.Fatalf("evento %+v; quiero terminado (PROCESADO o ERROR), sin reintento", f)
	}
	if !f.Error.Valid || f.Error.String != codigo {
		m.T.Errorf("ultimo_error = %v; quiero exactamente el código fijo %q", f.Error, codigo)
	}
	for _, malo := range []string{"TEXTO-DE-ARCA", "<xml", "<?xml", "secreto"} {
		if strings.Contains(f.Error.String, malo) {
			m.T.Errorf("ultimo_error lleva texto de ARCA (%q): %q", malo, f.Error.String)
		}
		if strings.Contains(m.logs.String(), malo) || strings.Contains(m.Logs.String(), malo) {
			m.T.Errorf("los logs llevan texto de ARCA (%q)", malo)
		}
	}
	m.Reloj.Avanzar(outbox.EsperaMaxima)
	m.nadaPendiente() // aunque pase el tiempo, no se reintenta
}

func rechazoConTexto(dominio.SolicitudCAE) (dominio.RespuestaCAE, error) {
	return dominio.RespuestaCAE{RequestXML: "<xml>" + textoARCA, ResponseXML: "<xml>" + textoARCA},
		&dominio.RechazoARCA{Observaciones: []dominio.Observacion{{Codigo: 10015, Mensaje: textoARCA}}}
}

// RN-10: camino feliz por el outbox.
func TestManejador_Aprobado(t *testing.T) {
	m := nuevoMj(t)
	id := m.nuevo()
	ev := m.publicar(id)
	m.procesar()
	m.debeFacturada(id, 1)
	if f := m.evento(ev); f.Estado != "PROCESADO" || f.Error.Valid {
		t.Fatalf("evento %+v; quiero PROCESADO sin error", f)
	}
	m.nadaPendiente()
}

// RN-10, CP-24: incierto / sin conexión: el outbox reintenta con espera, sin tope, y el comprobante sigue PendienteCAE.
func TestManejador_IncertoReintentaConEsperaSinTope(t *testing.T) {
	m := nuevoMj(t)
	id := m.nuevo()
	ev := m.publicar(id)
	ahora := m.Reloj.Ahora()
	m.esp.guion = []paso{incierto}
	m.procesar()

	f := m.evento(ev)
	if f.Estado != "PENDIENTE" || f.Intentos != 1 || f.Proximo != db.Fecha(ahora.Add(outbox.Espera(1))) {
		t.Fatalf("evento %+v; quiero PENDIENTE, intentos 1, próximo en %v", f, outbox.Espera(1))
	}
	if !f.Error.Valid || f.Error.String == "" {
		t.Errorf("ultimo_error vacío; quiero el código fijo del incierto")
	}
	m.debePendiente(id, 1)
	m.nadaPendiente() // todavía no venció la espera

	m.Reloj.Avanzar(outbox.Espera(1))
	m.procesar() // consulta (no existe) y reenvía el MISMO número
	m.debeFacturada(id, 1)
	if f := m.evento(ev); f.Estado != "PROCESADO" {
		t.Fatalf("evento %+v; quiero PROCESADO", f)
	}
}

func TestManejador_IncertoNoTieneTope(t *testing.T) {
	m := nuevoMj(t)
	id := m.nuevo()
	ev := m.publicar(id)
	veces := outbox.MaxIntentosPorDefecto + 5
	for range veces {
		m.esp.guion = append(m.esp.guion, incierto)
	}
	for range veces {
		m.procesar()
		m.Reloj.Avanzar(outbox.EsperaMaxima)
	}
	if f := m.evento(ev); f.Estado != "PENDIENTE" || f.Intentos != veces {
		t.Fatalf("evento %+v; quiero PENDIENTE tras %d inciertos (sin tope)", f, veces)
	}
	m.debePendiente(id, 1)
	m.procesar() // el guion se acabó: el falso responde
	m.debeFacturada(id, 1)
}

// RN-10: otra factura de la serie en vuelo: sigue en 30 s sin sumar intento fallido ni llamar a ARCA.
func TestManejador_SerieOcupadaSigueEn30sSinSumarIntento(t *testing.T) {
	m := nuevoMj(t)
	a := m.nuevo()
	m.w.PerderRespuestaVeces = 1
	esperarError(t, m.emitir(a), dominio.ErrResultadoIncierto) // A queda con número 1 sin CAE
	b := m.nuevo()
	ev := m.publicar(b)
	llamadas := m.w.Llamadas()
	ahora := m.Reloj.Ahora()
	m.procesar()

	f := m.evento(ev)
	if f.Estado != "PENDIENTE" || f.Intentos != 0 || f.Error.Valid || f.Proximo != db.Fecha(ahora.Add(servicio.EsperaSerieOcupada)) {
		t.Fatalf("evento %+v; quiero PENDIENTE, intentos 0, sin error, próximo en %v", f, servicio.EsperaSerieOcupada)
	}
	if servicio.EsperaSerieOcupada != 30*time.Second {
		t.Errorf("EsperaSerieOcupada = %v; quiero 30 s", servicio.EsperaSerieOcupada)
	}
	if m.w.Llamadas() != llamadas {
		t.Errorf("ARCA recibió %d llamadas con la serie ocupada; quiero 0", m.w.Llamadas()-llamadas)
	}
	if fb := m.fila(b); fb.Numero.Valid {
		t.Errorf("B tiene número %v; quiero ninguno", fb.Numero)
	}
	m.nadaPendiente()
	for range 12 { // mucho más que el tope por defecto: nunca suma intentos
		m.Reloj.Avanzar(servicio.EsperaSerieOcupada)
		m.procesar()
	}
	if f := m.evento(ev); f.Estado != "PENDIENTE" || f.Intentos != 0 {
		t.Fatalf("evento %+v; quiero PENDIENTE con intentos 0", f)
	}
	m.debeEmitir(a) // se resuelve A (consulta y adopta) y B sigue con el 2
	m.Reloj.Avanzar(servicio.EsperaSerieOcupada)
	m.procesar()
	m.debeFacturada(b, 2)
}

// RN-10: rechazo firme de ARCA: sin reintento, código fijo y sin texto de ARCA.
func TestManejador_RechazoFirmeTerminaSinTextoDeARCA(t *testing.T) {
	m := nuevoMj(t)
	id := m.nuevo()
	ev := m.publicar(id)
	m.esp.guion = []paso{rechazoConTexto}
	m.procesar()
	if f := m.fila(id); f.Estado != "RechazadaARCA" || f.Numero.Valid {
		t.Fatalf("comprobante %+v; quiero RechazadaARCA sin número", f)
	}
	m.terminado(ev, "rechazo_arca")
	if n := m.esp.nSolicitudes(); n != 1 {
		t.Errorf("SolicitarCAE %d veces; quiero 1 (sin reintento)", n)
	}
}

// RN-10, v2.3: ARCA tiene el número con otro contenido: incidente, sin reintento, queda con su número.
func TestManejador_ConflictoTerminaSinReintento(t *testing.T) {
	m, id := conflicto(t)
	mm := m.conOutbox()
	ev := mm.publicar(id)
	mm.procesar()
	mm.terminado(ev, dominio.ErrConflictoCAE.Codigo)
	m.debePendiente(id, 1)
}

// v2.3: punto de venta cambiado: incidente, sin reintento, sin llamar a ARCA.
func TestManejador_PVCambiadoTerminaSinReintento(t *testing.T) {
	m := nuevoMj(t)
	id := m.nuevo()
	m.esp.guion = []paso{incierto}
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	m.SQL(`UPDATE cuit_monotributo SET punto_venta = ? WHERE cuit = ?`, puntoVenta+1, m.cuit)
	llamadas := m.w.Llamadas()
	ev := m.publicar(id)
	m.procesar()
	m.terminado(ev, dominio.ErrPVCambiado.Codigo)
	if m.w.Llamadas() != llamadas {
		t.Errorf("ARCA recibió llamadas con el PV cambiado")
	}
	m.debePendiente(id, 1)
}

// Un id que no existe no se reintenta para siempre (la política no tiene tope).
func TestManejador_ComprobanteInexistenteTermina(t *testing.T) {
	m := nuevoMj(t)
	ev := m.publicar(9999)
	m.procesar()
	m.terminado(ev, dominio.ErrComprobanteNoExiste.Codigo)
}

// Entrega al menos una vez: el mismo evento dos veces deja un solo CAE y la segunda no llama a ARCA ni a WSAA.
func TestManejador_AlMenosUnaVezUnSoloCAE(t *testing.T) {
	m := nuevoMj(t)
	id := m.nuevo()
	e1, e2 := m.publicar(id), m.publicar(id)
	m.procesar()
	f := m.debeFacturada(id, 1)
	llamadas, ta := m.w.Llamadas(), m.WSAA.Llamadas()
	m.procesar()
	if m.w.Llamadas() != llamadas || m.WSAA.Llamadas() != ta {
		t.Errorf("la segunda entrega llamó a ARCA (%d) o a WSAA (%d); quiero 0 y 0",
			m.w.Llamadas()-llamadas, m.WSAA.Llamadas()-ta)
	}
	if g := m.fila(id); g.CAE != f.CAE || m.esp.nSolicitudes() != 1 || len(m.w.Solicitudes()) != 1 {
		t.Errorf("fila %+v / solicitudes %d; quiero el mismo CAE y 1 sola solicitud", g, m.esp.nSolicitudes())
	}
	for _, ev := range []int64{e1, e2} {
		if f := m.evento(ev); f.Estado != "PROCESADO" || f.Error.Valid {
			t.Errorf("evento %d = %+v; quiero PROCESADO sin error", ev, f)
		}
	}
	if n := m.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE cae IS NOT NULL`); n != 1 {
		t.Errorf("comprobantes con CAE = %d; quiero 1", n)
	}
}

// CP-24, RN-10, RNF-08: ARCA emitió pero la respuesta se perdió y el worker se reinició con el evento EN_PROCESO:
// RecuperarHuerfanos lo devuelve a PENDIENTE y el emisor nuevo consulta y adopta el CAE (1 sola SolicitarCAE).
func TestManejador_ReinicioConRespuestaPerdidaCP24(t *testing.T) {
	m := nuevoMj(t)
	id := m.nuevo()
	ev := m.publicar(id)
	m.w.PerderRespuestaVeces = 1
	m.procesar()
	m.debePendiente(id, 1)
	// El proceso muere antes de cerrar el evento: queda EN_PROCESO.
	m.SQL(`UPDATE outbox SET estado = 'EN_PROCESO' WHERE id = ?`, ev)

	// Reinicio: outbox, emisor y manejador nuevos sobre la misma base y el mismo ARCA.
	nuevo := m.emisorCon(m.esp)
	r := m.conOutboxDe(nuevo, &bytes.Buffer{})
	n, err := r.o.RecuperarHuerfanos(m.Ctx)
	if err != nil || n != 1 {
		t.Fatalf("RecuperarHuerfanos = (%d, %v); quiero (1, nil)", n, err)
	}
	if f := r.evento(ev); f.Estado != "PENDIENTE" {
		t.Fatalf("evento %+v; quiero PENDIENTE", f)
	}
	m.Reloj.Avanzar(outbox.EsperaMaxima)
	r.procesar()

	f := r.debeFacturada(id, 1)
	if arca, ok := r.arca(1); !ok || f.CAE.String != arca.CAE {
		t.Errorf("CAE guardado %q; el de ARCA %q (existe %v)", f.CAE.String, arca.CAE, ok)
	}
	if n := len(m.w.Solicitudes()); n != 1 {
		t.Errorf("ARCA recibió %d solicitudes de CAE; quiero 1 (sin duplicar)", n)
	}
	if e := r.evento(ev); e.Estado != "PROCESADO" {
		t.Errorf("evento %+v; quiero PROCESADO", e)
	}
	r.nadaPendiente()
}

// Seguridad: un error de transporte (no *dominio.Error) no llega crudo a ultimo_error del outbox.
func TestManejador_ErrorCrudoNoLlegaAlOutbox(t *testing.T) {
	m := nuevoMj(t)
	id := m.nuevo()
	ev := m.publicar(id)
	m.esp.guion = []paso{func(dominio.SolicitudCAE) (dominio.RespuestaCAE, error) {
		return dominio.RespuestaCAE{}, errors.New(`Post "https://servicio.ejemplo.test/wsfev1": dial tcp 10.0.0.1:443: connect: refused`)
	}}
	m.procesar()
	f := m.evento(ev)
	if f.Estado != "PENDIENTE" || !f.Error.Valid {
		t.Fatalf("evento %+v; quiero PENDIENTE con un error fijo", f)
	}
	for _, malo := range []string{"dial tcp", "https://", "refused"} {
		if strings.Contains(f.Error.String, malo) {
			t.Errorf("ultimo_error lleva el error crudo (%q): %q", malo, f.Error.String)
		}
	}
	if !strings.Contains(f.Error.String, dominio.ErrResultadoIncierto.Error()) && !strings.Contains(f.Error.String, dominio.ErrResultadoIncierto.Codigo) {
		t.Errorf("ultimo_error = %q; quiero el error fijo del incierto", f.Error.String)
	}
}
