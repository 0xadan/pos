// RF-55 RN-13 RN-04 11.1 CP-23 (T-PC3-06, enmiendas 3, 4 y 5 del plan): el
// manejador de TicketImpresionPedida imprime ticket + Factura C en UN solo
// envío (sin pulso de cajón), espera un poco al CAE sin gastar intentos ni
// avisar, marca IMPRESO con Resultado.Aplicar y nunca pisa DIGITAL/RECHAZADO
// salvo con el botón "Imprimir factura".
//
// Contrato que asumen estas pruebas (package servicio de hardware):
//
//	type FacturaImprimible struct { ComprobanteID int64; Datos dominio.DatosFactura } // Datos sin Comercio: lo completa el manejador
//	type FacturasVenta struct {
//		Resuelta   bool // el evento de facturación de la venta ya terminó (con o sin comprobantes)
//		Pendientes int  // comprobantes de la venta en PendienteCAE
//		ConError   bool // el evento de facturación ya falló/quedó incierto o la serie está bloqueada: no vale la pena esperar
//		Facturas   []FacturaImprimible // solo los que tienen CAE, en orden de id
//	}
//	type FuenteFacturas interface {
//		FacturasDeVenta(ctx context.Context, ventaID, facturacionEventoID int64) (FacturasVenta, error)
//		Factura(ctx context.Context, comprobanteID int64) (FacturaImprimible, error)
//	}
//	type RegistroEntrega interface {
//		// sobrescribir=false: solo escribe IMPRESO si entrega IS NULL (impresión automática y P).
//		// sobrescribir=true: el botón "Imprimir factura" de Alt+T.
//		MarcarImpresos(ctx context.Context, tx db.Ejecutor, ids []int64, sobrescribir bool) error
//	}
//	Dependencias: campos Facturas FuenteFacturas y Entrega RegistroEntrega, opcionales (nil = como PC-1).
//	Payload de TicketImpresionPedida: facturacion_evento_id, espera_cae_hasta (RFC 3339), comprobante_id.
//	const EsperaCAE = 10 * time.Second
//
// Manejar: si no es reimpresión ni solo-factura, tiene facturacion_evento_id y
// ahora < espera_cae_hasta y (!Resuelta || Pendientes > 0) y !ConError →
// SeguirEn 2 s. Si no: ImpresoTicket (con ComprobanteEnTramite si
// !Resuelta || Pendientes > 0) + un ImpresoFactura por factura, en un Enviar.
package servicio_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/hardware"
	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
)

var fechaFact = time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

func facturaImp(id, numero int64, doc int) servicio.FacturaImprimible {
	return servicio.FacturaImprimible{ComprobanteID: id, Datos: dominio.DatosFactura{
		RazonSocial: "Pérez Juan Carlos", CUIT: "20123456786", IIBB: "901-123456-7",
		Domicilio: "Calle Falsa 123, Peñaflor", InicioActividades: "2019-03-01",
		PuntoVenta: 2, Numero: numero, FechaCbte: fechaFact, DocTipo: doc, DocNro: 0,
		CondicionIVAID: 5, CondicionIVA: "Consumidor Final", NumeroTicket: 123, MontoCentavos: 495000,
		CAE: "70123456789012", CAEVto: "2026-12-15", URLQR: "https://www.afip.gob.ar/fe/qr/?p=eyJ2ZXIiOjF9",
	}}
}

// fuenteFacturasFalsa responde en orden (la última respuesta se repite).
type fuenteFacturasFalsa struct {
	mu         sync.Mutex
	respuesta  []servicio.FacturasVenta
	llamadas   int
	porID      map[int64]servicio.FacturaImprimible
	eventoIDs  []int64
	errFactura error // si no es nil, Factura devuelve este error
}

func (f *fuenteFacturasFalsa) FacturasDeVenta(_ context.Context, ventaID, evID int64) (servicio.FacturasVenta, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.eventoIDs = append(f.eventoIDs, evID)
	i := min(f.llamadas, len(f.respuesta)-1)
	f.llamadas++
	return f.respuesta[i], nil
}

func (f *fuenteFacturasFalsa) Factura(_ context.Context, id int64) (servicio.FacturaImprimible, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.errFactura != nil {
		return servicio.FacturaImprimible{}, f.errFactura
	}
	fi, ok := f.porID[id]
	if !ok {
		return servicio.FacturaImprimible{}, errors.New("comprobante inexistente")
	}
	return fi, nil
}

type llamadaMarca struct {
	ids          []int64
	sobrescribir bool
}

type registroEntregaFalso struct {
	mu       sync.Mutex
	llamadas []llamadaMarca
	falla    error
}

func (r *registroEntregaFalso) MarcarImpresos(_ context.Context, _ db.Ejecutor, ids []int64, sobrescribir bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.falla != nil {
		return r.falla
	}
	r.llamadas = append(r.llamadas, llamadaMarca{ids: append([]int64(nil), ids...), sobrescribir: sobrescribir})
	return nil
}

func (r *registroEntregaFalso) hechas() []llamadaMarca {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]llamadaMarca(nil), r.llamadas...)
}

// entornoFact es el entorno de T-PC1-17 con la fuente de facturas y el registro.
type entornoFact struct {
	*entornoHW
	ff  *fuenteFacturasFalsa
	reg *registroEntregaFalso
	man outbox.Manejador // el manejador del ticket, para Manejar directo
}

func nuevoEntornoFact(t *testing.T, ff *fuenteFacturasFalsa) *entornoFact {
	t.Helper()
	e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto()) // 48 columnas
	reg := &registroEntregaFalso{}
	e.deps.Facturas, e.deps.Entrega = ff, reg
	mod, err := hardware.Nuevo(e.deps)
	if err != nil {
		t.Fatalf("hardware.Nuevo con facturas: %v", err)
	}
	mod.Registrar(e.outbox) // pisa los manejadores sin facturas
	man, err := servicio.NuevosManejadores(e.deps)
	if err != nil {
		t.Fatal(err)
	}
	return &entornoFact{entornoHW: e, ff: ff, reg: reg, man: man.Ticket()}
}

// pedidoFact publica un TicketImpresionPedida de la venta 10 con los campos extra.
func (e *entornoFact) pedidoFact(extra map[string]any) int64 {
	p := map[string]any{
		"venta_id": 10, "numero_ticket": 123, "dispositivo_id": 1, "vence_en": vence(120 * time.Second),
	}
	for k, v := range extra {
		p[k] = v
	}
	return e.publicar(servicio.EventoTicketImpresionPedida, p)
}

func conEspera() map[string]any {
	return map[string]any{"facturacion_evento_id": 77, "espera_cae_hasta": vence(10 * time.Second)}
}

// esperado arma lo que tiene que salir: el ticket de datosCP04 con el
// comercio del entorno + cada factura (también con comercio).
func (e *entornoFact) esperado(t *testing.T, tramite, reimpresion bool, facturas ...servicio.FacturaImprimible) []byte {
	t.Helper()
	d := datosCP04()
	d.Comercio, d.Reimpresion, d.ComprobanteEnTramite = comercioEjemplo, reimpresion, tramite
	out, err := dominio.ImpresoTicket(d, 48)
	if err != nil {
		t.Fatal(err)
	}
	return append(out, e.facturasBytes(t, facturas...)...)
}

func (e *entornoFact) facturasBytes(t *testing.T, facturas ...servicio.FacturaImprimible) []byte {
	t.Helper()
	var out []byte
	for _, f := range facturas {
		f.Datos.Comercio = comercioEjemplo
		b, err := dominio.ImpresoFactura(f.Datos, 48)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, b...)
	}
	return out
}

func (e *entornoFact) unEnvio(t *testing.T) []byte {
	t.Helper()
	env := e.imp.Envios()
	if len(env) != 1 {
		t.Fatalf("envíos = %d; quiero 1 (ticket y facturas en un solo trabajo)", len(env))
	}
	if bytes.Contains(env[0], []byte{0x1B, 0x70}) {
		t.Errorf("ni el ticket ni las facturas abren el cajón:\n%x", env[0])
	}
	return env[0]
}

func evento(id int64, payload string) outbox.Evento {
	return outbox.Evento{ID: id, Tipo: servicio.EventoTicketImpresionPedida, Payload: []byte(payload)}
}

func (e *entornoFact) aplicar(t *testing.T, res outbox.Resultado) {
	t.Helper()
	if res.Aplicar == nil {
		t.Fatal("Resultado.Aplicar es nil: falta marcar IMPRESO en la misma transacción del cierre")
	}
	if err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error { return res.Aplicar(t.Context(), tx) }); err != nil {
		t.Fatal(err)
	}
}

func iso(d time.Duration) string { return t0.Add(d).Format(time.RFC3339) }

// RN-13 dec. 7: pendiente → SeguirEn 2 s, sin intento gastado, sin aviso ni envío.
func TestManejadorEsperaCAE_PendienteSigue(t *testing.T) {
	e := nuevoEntornoFact(t, &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{{Resuelta: false, Pendientes: 1}}})
	id := e.pedidoFact(conEspera())
	if hubo, err := e.outbox.ProcesarUno(t.Context()); err != nil || !hubo {
		t.Fatalf("ProcesarUno: hubo=%v err=%v", hubo, err)
	}
	s := e.estado(id)
	if s.Estado != "PENDIENTE" || s.Intentos != 0 {
		t.Errorf("estado = %+v; quiero PENDIENTE con 0 intentos (la espera no cuenta)", s)
	}
	if got := s.Proximo.Sub(t0); got != 2*time.Second {
		t.Errorf("próximo intento a %v; quiero a 2 s", got)
	}
	if n := len(e.imp.Envios()); n != 0 {
		t.Errorf("envíos = %d; quiero 0 mientras espera", n)
	}
	if av := e.avisos.todos(); len(av) != 0 {
		t.Errorf("avisos = %+v; la espera no avisa", av)
	}
	e.sinErrorEnLog()
}

// RN-13 dec. 7: el CAE llega dentro de la espera → ticket + factura, un envío.
func TestManejadorEsperaCAE_LlegaElCAE(t *testing.T) {
	f1 := facturaImp(501, 123, 99)
	e := nuevoEntornoFact(t, &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{
		{Resuelta: false, Pendientes: 1},
		{Resuelta: false, Pendientes: 1},
		{Resuelta: true, Facturas: []servicio.FacturaImprimible{f1}},
	}})
	id := e.pedidoFact(conEspera())
	e.correr(id)
	if got, want := e.unEnvio(t), e.esperado(t, false, false, f1); !bytes.Equal(got, want) {
		t.Errorf("envío distinto de ticket + factura:\n got %q\nwant %q", got, want)
	}
	if h := e.reg.hechas(); len(h) != 1 || len(h[0].ids) != 1 || h[0].ids[0] != 501 || h[0].sobrescribir {
		t.Errorf("marcas = %+v; quiero una sola con la factura 501, sin sobrescribir", h)
	}
	if ids := e.ff.eventoIDs; len(ids) == 0 || ids[0] != 77 {
		t.Errorf("la fuente tiene que recibir facturacion_evento_id 77, recibió %v", ids)
	}
}

// RN-13 dec. 7: vencida la espera sin CAE → ticket con la leyenda y sin factura.
func TestManejadorEsperaCAE_VenceLaEspera(t *testing.T) {
	e := nuevoEntornoFact(t, &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{{Resuelta: false, Pendientes: 1}}})
	e.reloj.Avanzar(11 * time.Second) // pasó espera_cae_hasta (10 s) y aún no vence_en (120 s)
	id := e.pedidoFact(map[string]any{"facturacion_evento_id": 77, "espera_cae_hasta": iso(10 * time.Second)})
	if n := e.correr(id); n != 1 {
		t.Errorf("pasadas = %d; quiero 1 (ya no espera)", n)
	}
	if got, want := e.unEnvio(t), e.esperado(t, true, false); !bytes.Equal(got, want) {
		t.Errorf("tiene que salir el ticket con 'Comprobante en trámite' y sin factura:\n got %q\nwant %q", got, want)
	}
	if !bytes.Contains(e.imp.Envios()[0], pc858Bytes("Comprobante en trámite")) {
		t.Error("falta la leyenda Comprobante en trámite")
	}
}

// RN-13 dec. 7: venta mixta con una factura ya autorizada y otra pendiente → ticket con leyenda + la factura con CAE.
func TestManejadorEsperaCAE_VenceConUnaAutorizada(t *testing.T) {
	f1 := facturaImp(501, 123, 99)
	e := nuevoEntornoFact(t, &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{{Pendientes: 1, Facturas: []servicio.FacturaImprimible{f1}}}})
	e.reloj.Avanzar(11 * time.Second)
	id := e.pedidoFact(map[string]any{"facturacion_evento_id": 77, "espera_cae_hasta": iso(10 * time.Second)})
	e.correr(id)
	if got, want := e.unEnvio(t), e.esperado(t, true, false, f1); !bytes.Equal(got, want) {
		t.Errorf("ticket con leyenda + factura 501:\n got %q\nwant %q", got, want)
	}
}

// RN-13 dec. 7 + enmienda 3 (i): venta con política y cero comprobantes
// (facturación resuelta sin facturas) → imprime ya, sin SeguirEn y sin leyenda.
func TestManejadorEsperaCAE_SinComprobantes(t *testing.T) {
	e := nuevoEntornoFact(t, &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{{Resuelta: true}}})
	id := e.pedidoFact(conEspera())
	if n := e.correr(id); n != 1 {
		t.Errorf("pasadas = %d; quiero 1 (sin SeguirEn)", n)
	}
	if got, want := e.unEnvio(t), e.esperado(t, false, false); !bytes.Equal(got, want) {
		t.Errorf("ticket sin leyenda ni facturas:\n got %q\nwant %q", got, want)
	}
	if bytes.Contains(e.imp.Envios()[0], pc858Bytes("Comprobante en trámite")) {
		t.Error("sin comprobantes no hay leyenda")
	}
	if len(e.reg.hechas()) != 0 {
		t.Errorf("sin facturas no hay nada que marcar: %+v", e.reg.hechas())
	}
}

// Enmienda 3 (ii): venta mixta efectivo + transferencia: el pulso del cajón
// (otro evento) sale de inmediato aunque el ticket esté esperando el CAE.
func TestManejadorEsperaCAE_MixtaPulsoInmediato(t *testing.T) {
	e := nuevoEntornoFact(t, &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{{Pendientes: 1}}})
	e.pedidoFact(conEspera())
	e.cajon(vence(60 * time.Second))
	for i := 0; i < 2; i++ { // 1ª: el ticket espera; 2ª: el pulso, sin avanzar el reloj
		if hubo, err := e.outbox.ProcesarUno(t.Context()); err != nil || !hubo {
			t.Fatalf("pasada %d: hubo=%v err=%v", i+1, hubo, err)
		}
	}
	env := e.imp.Envios()
	if len(env) != 1 || !bytes.Equal(env[0], pulso(t, 2)) {
		t.Fatalf("envíos = %d; quiero solo el pulso del cajón antes de que llegue el CAE", len(env))
	}
}

// Enmienda 3 (iii): la espera nunca pasa de la ventana de 120 s. El manejador
// no espera más allá de vence_en aunque espera_cae_hasta diga otra cosa.
func TestManejadorEsperaCAE_NoPasaLaVentana(t *testing.T) {
	e := nuevoEntornoFact(t, &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{{Pendientes: 1}}})
	id := e.pedidoFact(map[string]any{"facturacion_evento_id": 77, "espera_cae_hasta": iso(500 * time.Second)})
	e.correr(id) // sigue esperando hasta vence_en y recién ahí se descarta
	if e.reloj.Ahora().After(t0.Add(122 * time.Second)) {
		t.Errorf("siguió esperando hasta %v, después de la ventana de 120 s", e.reloj.Ahora().Sub(t0))
	}
	if n := len(e.imp.Envios()); n > 1 {
		t.Errorf("envíos = %d", n)
	}
}

// Enmienda 3 (iv): si el evento de facturación ya falló (ConError), no se
// espera: ticket ya con la leyenda.
func TestManejadorEsperaCAE_ErrorPrevioSinEspera(t *testing.T) {
	e := nuevoEntornoFact(t, &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{{Pendientes: 1, ConError: true}}})
	id := e.pedidoFact(conEspera())
	if n := e.correr(id); n != 1 {
		t.Errorf("pasadas = %d; quiero 1 (sin espera con error previo)", n)
	}
	if got, want := e.unEnvio(t), e.esperado(t, true, false); !bytes.Equal(got, want) {
		t.Errorf("ticket con leyenda y sin factura:\n got %q\nwant %q", got, want)
	}
}

// RF-55 RN-13 dec. 2: IMPRESO se marca con Aplicar, en la misma transacción
// del cierre, y solo con envío exitoso.
func TestManejadorMarcaImpreso_OKDevuelveAplicar(t *testing.T) {
	f1, f2 := facturaImp(501, 123, 99), facturaImp(502, 124, 99)
	e := nuevoEntornoFact(t, &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{{Resuelta: true, Facturas: []servicio.FacturaImprimible{f1, f2}}}})
	res, err := e.man.Manejar(t.Context(), evento(900, `{"venta_id":10,"numero_ticket":123,"dispositivo_id":1,"vence_en":"`+iso(120*time.Second)+`"}`))
	if err != nil {
		t.Fatalf("Manejar: %v", err)
	}
	if got, want := e.unEnvio(t), e.esperado(t, false, false, f1, f2); !bytes.Equal(got, want) {
		t.Errorf("ticket + 2 facturas seguidas, con un corte cada uno:\n got %q\nwant %q", got, want)
	}
	if n := bytes.Count(e.imp.Envios()[0], []byte{0x1D, 0x56, 66, 0}); n != 3 {
		t.Errorf("cortes = %d; quiero 3 (ticket + 2 facturas)", n)
	}
	if len(e.reg.hechas()) != 0 {
		t.Fatal("no marca antes del cierre: lo hace Aplicar")
	}
	e.aplicar(t, res)
	h := e.reg.hechas()
	if len(h) != 1 || len(h[0].ids) != 2 || h[0].ids[0] != 501 || h[0].ids[1] != 502 || h[0].sobrescribir {
		t.Errorf("marcas = %+v; quiero [501 502] sin sobrescribir", h)
	}
}

// RF-55 idempotencia: si el cierre falló y el evento vuelve, no reimprime y
// devuelve el mismo Aplicar (ADR 0018).
func TestManejadorMarcaImpreso_ReentregaSinReimprimir(t *testing.T) {
	f1 := facturaImp(501, 123, 99)
	e := nuevoEntornoFact(t, &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{{Resuelta: true, Facturas: []servicio.FacturaImprimible{f1}}}})
	pl := `{"venta_id":10,"numero_ticket":123,"dispositivo_id":1,"vence_en":"` + iso(120*time.Second) + `"}`
	if _, err := e.man.Manejar(t.Context(), evento(901, pl)); err != nil {
		t.Fatal(err)
	}
	res2, err := e.man.Manejar(t.Context(), evento(901, pl)) // el cierre falló: vuelve el mismo evento
	if err != nil {
		t.Fatalf("2ª entrega: %v", err)
	}
	if n := len(e.imp.Envios()); n != 1 {
		t.Fatalf("envíos = %d; quiero 1 (la reentrega no reimprime)", n)
	}
	e.aplicar(t, res2)
	if h := e.reg.hechas(); len(h) != 1 || len(h[0].ids) != 1 || h[0].ids[0] != 501 {
		t.Errorf("la reentrega tiene que devolver el mismo Aplicar con [501]: %+v", h)
	}
}

// RF-55: si la impresora falla no hay marca; reintenta y avisa con el texto literal de RN-13.
func TestManejadorMarcaImpreso_FallaImpresoraSinMarca(t *testing.T) {
	f1 := facturaImp(501, 123, 99)
	e := nuevoEntornoFact(t, &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{{Resuelta: true, Facturas: []servicio.FacturaImprimible{f1}}}})
	e.imp.FallarProximos(servicio.ErrNoEnviado)
	res, err := e.man.Manejar(t.Context(), evento(902, `{"venta_id":10,"numero_ticket":123,"dispositivo_id":1,"vence_en":"`+iso(120*time.Second)+`"}`))
	if err == nil || res.Aplicar != nil {
		t.Fatalf("err=%v Aplicar=%v; quiero error y sin Aplicar", err, res.Aplicar != nil)
	}
	av := e.avisos.todos()
	const quiero = "No se pudo imprimir el ticket Nº 123. Reintentando…"
	if len(av) != 1 || av[0].Estado != servicio.AvisoReintentando || av[0].Mensaje != quiero {
		t.Errorf("avisos = %+v; quiero un 'reintentando' con %q", av, quiero)
	}
	if len(e.reg.hechas()) != 0 {
		t.Error("sin envío no se marca IMPRESO")
	}
}

// RN-13 dec. 6: vencida la ventana, aviso literal de RN-13 (sin texto nuevo "Factura Nº") y sin marca.
func TestManejadorMarcaImpreso_VencidoAvisoLiteral(t *testing.T) {
	f1 := facturaImp(501, 123, 99)
	for _, c := range []struct {
		extra, quiero string
	}{
		{"", "No se imprimió el ticket Nº 123. Revisá la impresora y apretá Alt+P para reimprimir."},
		{`,"desde_consulta":true`, "No se imprimió el ticket Nº 123. Revisá la impresora y reimprimilo desde Alt+T."},
	} {
		e := nuevoEntornoFact(t, &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{{Resuelta: true, Facturas: []servicio.FacturaImprimible{f1}}}})
		e.reloj.Avanzar(121 * time.Second)
		res, err := e.man.Manejar(t.Context(), evento(903, `{"venta_id":10,"numero_ticket":123,"dispositivo_id":1,"vence_en":"`+iso(120*time.Second)+`"`+c.extra+`}`))
		if err != nil || res.Aplicar != nil {
			t.Fatalf("err=%v Aplicar=%v; vencido = PROCESADO sin efecto", err, res.Aplicar != nil)
		}
		av := e.avisos.todos()
		if len(av) != 1 || av[0].Estado != servicio.AvisoDescartado || av[0].Mensaje != c.quiero {
			t.Errorf("avisos = %+v; quiero descartado con %q", av, c.quiero)
		}
		if strings.Contains(av[0].Mensaje, "Factura") {
			t.Error("dec. 6: sin texto nuevo 'Factura Nº'")
		}
		if n := len(e.imp.Envios()); n != 0 {
			t.Errorf("envíos = %d; vencido no imprime", n)
		}
	}
}

// Enmienda 5 + dec. 9: el botón "Imprimir factura" (comprobante_id) imprime
// SOLO esa factura (sin ticket ni espera) y sobrescribe la entrega.
func TestManejadorMarcaImpreso_SoloFacturaDelBoton(t *testing.T) {
	f1 := facturaImp(501, 123, 99)
	e := nuevoEntornoFact(t, &fuenteFacturasFalsa{
		respuesta: []servicio.FacturasVenta{{Pendientes: 1}},
		porID:     map[int64]servicio.FacturaImprimible{501: f1},
	})
	res, err := e.man.Manejar(t.Context(), evento(904, `{"venta_id":10,"numero_ticket":123,"dispositivo_id":1,"reimpresion":true,"desde_consulta":true,"comprobante_id":501,"vence_en":"`+iso(120*time.Second)+`"}`))
	if err != nil {
		t.Fatalf("Manejar: %v", err)
	}
	if got, want := e.unEnvio(t), e.facturasBytes(t, f1); !bytes.Equal(got, want) {
		t.Errorf("tiene que salir solo la factura 501:\n got %q\nwant %q", got, want)
	}
	if bytes.Contains(e.imp.Envios()[0], pc858Bytes("Documento no válido como factura")) {
		t.Error("solo-factura no lleva ticket")
	}
	e.aplicar(t, res)
	if h := e.reg.hechas(); len(h) != 1 || len(h[0].ids) != 1 || h[0].ids[0] != 501 || !h[0].sobrescribir {
		t.Errorf("marcas = %+v; quiero [501] con sobrescribir=true (acción deliberada)", h)
	}
}

// Enmienda 4 y 5: la reimpresión P lleva el ticket con REIMPRESIÓN + facturas
// con CAE, sin espera, con la leyenda si hay pendientes, y NO pisa DIGITAL/RECHAZADO.
func TestManejadorMarcaImpreso_ReimpresionPNoPisa(t *testing.T) {
	f1 := facturaImp(501, 123, 99)
	e := nuevoEntornoFact(t, &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{{Pendientes: 1, Facturas: []servicio.FacturaImprimible{f1}}}})
	res, err := e.man.Manejar(t.Context(), evento(905, `{"venta_id":10,"numero_ticket":123,"dispositivo_id":1,"reimpresion":true,"facturacion_evento_id":77,"espera_cae_hasta":"`+iso(10*time.Second)+`","vence_en":"`+iso(120*time.Second)+`"}`))
	if err != nil {
		t.Fatalf("Manejar: %v", err)
	}
	if res.SeguirEn != 0 {
		t.Fatal("la reimpresión no espera el CAE")
	}
	if got, want := e.unEnvio(t), e.esperado(t, true, true, f1); !bytes.Equal(got, want) {
		t.Errorf("REIMPRESIÓN + leyenda en trámite + factura:\n got %q\nwant %q", got, want)
	}
	if ids := e.ff.eventoIDs; len(ids) != 1 || ids[0] != 0 {
		t.Errorf("la reimpresión consulta la fuente con evento 0 (nada que esperar); recibió %v", ids)
	}
	e.aplicar(t, res)
	if h := e.reg.hechas(); len(h) != 1 || h[0].sobrescribir {
		t.Errorf("marcas = %+v; la reimpresión P marca con sobrescribir=false (no pisa DIGITAL/RECHAZADO)", h)
	}
}

// Sin las dependencias nuevas, todo sigue como PC-1 (nada de espera ni facturas).
func TestManejadorSinFacturasComoPC1(t *testing.T) {
	e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
	id := e.publicar(servicio.EventoTicketImpresionPedida, map[string]any{
		"venta_id": 10, "numero_ticket": 123, "dispositivo_id": 1, "vence_en": vence(120 * time.Second),
		"facturacion_evento_id": 77, "espera_cae_hasta": vence(10 * time.Second),
	})
	if n := e.correr(id); n != 1 {
		t.Errorf("pasadas = %d; sin fuente de facturas no se espera", n)
	}
	if env := e.imp.Envios(); len(env) != 1 || !bytes.Equal(env[0], golden(t, "efectivo-vuelto")) {
		t.Errorf("sin facturas, el ticket tiene que ser el golden efectivo-vuelto (envíos %d)", len(env))
	}
}

func pc858Bytes(s string) []byte { return dominio.CodificarPC858(s) }

// RN-13 (revisión F4 ronda 1, pruebas 1): sinResolver combina las dos condiciones. {no resuelta, 0 pendientes}
// (el comprobante todavía no existe) y {resuelta, 1 pendiente} esperan el CAE y, vencida la espera, salen con la leyenda.
func TestManejadorEsperaCAE_SinResolverPorCadaCondicion(t *testing.T) {
	casos := []struct {
		nombre string
		fv     servicio.FacturasVenta
	}{
		{"evento sin procesar y comprobante sin crear", servicio.FacturasVenta{Resuelta: false, Pendientes: 0}},
		{"evento procesado con un comprobante pendiente", servicio.FacturasVenta{Resuelta: true, Pendientes: 1}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			// Dentro de la espera: sigue esperando, sin intento gastado ni envío.
			e := nuevoEntornoFact(t, &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{c.fv}})
			id := e.pedidoFact(conEspera())
			if hubo, err := e.outbox.ProcesarUno(t.Context()); err != nil || !hubo {
				t.Fatalf("ProcesarUno: hubo=%v err=%v", hubo, err)
			}
			if s := e.estado(id); s.Estado != "PENDIENTE" || s.Intentos != 0 || s.Proximo.Sub(t0) != 2*time.Second {
				t.Errorf("estado = %+v; quiero PENDIENTE, 0 intentos, próximo a 2 s", s)
			}
			if n := len(e.imp.Envios()); n != 0 {
				t.Errorf("envíos = %d; quiero 0 mientras espera", n)
			}
			// Vencida la espera: ticket con la leyenda.
			e = nuevoEntornoFact(t, &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{c.fv}})
			e.reloj.Avanzar(11 * time.Second)
			id = e.pedidoFact(map[string]any{"facturacion_evento_id": 77, "espera_cae_hasta": iso(10 * time.Second)})
			e.correr(id)
			if got, want := e.unEnvio(t), e.esperado(t, true, false); !bytes.Equal(got, want) {
				t.Errorf("tiene que salir con 'Comprobante en trámite':\n got %q\nwant %q", got, want)
			}
		})
	}
}

// RN-13 (revisión F4 ronda 1, pruebas 3): con el reloj exactamente en espera_cae_hasta ya no se espera.
func TestManejadorEsperaCAE_BordeIgualNoEspera(t *testing.T) {
	e := nuevoEntornoFact(t, &fuenteFacturasFalsa{respuesta: []servicio.FacturasVenta{{Resuelta: false, Pendientes: 1}}})
	e.reloj.Avanzar(10 * time.Second)
	id := e.pedidoFact(map[string]any{"facturacion_evento_id": 77, "espera_cae_hasta": iso(10 * time.Second)})
	if n := e.correr(id); n != 1 {
		t.Errorf("pasadas = %d; quiero 1 (ahora == espera_cae_hasta ya no espera)", n)
	}
	if got, want := e.unEnvio(t), e.esperado(t, true, false); !bytes.Equal(got, want) {
		t.Errorf("tiene que salir el ticket con la leyenda:\n got %q\nwant %q", got, want)
	}
}

// RF-55 (revisión F4 ronda 1, fiscal): "Imprimir factura" de un comprobante sin CAE corta sin reintentar.
func TestManejadorSoloFactura_SinCAECortaSinReintentar(t *testing.T) {
	e := nuevoEntornoFact(t, &fuenteFacturasFalsa{errFactura: fmt.Errorf("fuente: %w", dominio.ErrFacturaSinCAE)})
	res, err := e.man.Manejar(t.Context(), evento(905, `{"venta_id":10,"numero_ticket":123,"dispositivo_id":1,"reimpresion":true,"desde_consulta":true,"comprobante_id":501,"vence_en":"`+iso(120*time.Second)+`"}`))
	if err != nil {
		t.Errorf("Manejar = %v; quiero nil (error permanente: se descarta, no se reintenta)", err)
	}
	if res.SeguirEn != 0 || res.Aplicar != nil {
		t.Errorf("resultado = %+v; quiero vacío", res)
	}
	if n := len(e.imp.Envios()); n != 0 {
		t.Errorf("envíos = %d; sin CAE no se imprime nada", n)
	}
}

// RF-38 CP-11 11.1 (T-PC3-07): el botón «Imprimir» de una NC (solo-factura desde Alt+T) saca la NC sola, sin ticket, sin
// cajón, con título, código y asociado, y marca la entrega con sobrescribir=true.
func TestManejadorSoloFactura_NotaDeCredito(t *testing.T) {
	nc := facturaImp(601, 7, 99)
	nc.Datos.TipoCbte, nc.Datos.MontoCentavos = 13, 120000
	nc.Datos.Asociado = &dominio.AsociadoFactura{TipoCbte: 11, PuntoVenta: 2, Numero: 124}
	e := nuevoEntornoFact(t, &fuenteFacturasFalsa{
		respuesta: []servicio.FacturasVenta{{Resuelta: true}},
		porID:     map[int64]servicio.FacturaImprimible{601: nc},
	})
	res, err := e.man.Manejar(t.Context(), evento(905, `{"venta_id":10,"numero_ticket":123,"dispositivo_id":1,"reimpresion":true,"desde_consulta":true,"comprobante_id":601,"vence_en":"`+iso(120*time.Second)+`"}`))
	if err != nil {
		t.Fatalf("Manejar: %v", err)
	}
	got := e.unEnvio(t)
	if want := e.facturasBytes(t, nc); !bytes.Equal(got, want) {
		t.Errorf("tiene que salir solo la NC 601:\n got %q\nwant %q", got, want)
	}
	for _, q := range []string{"NOTA DE CRÉDITO C", "Cód. 013", "Asoc. Factura C Nº 00002-00000124"} {
		if !bytes.Contains(got, pc858Bytes(q)) {
			t.Errorf("la NC impresa no dice %q", q)
		}
	}
	e.aplicar(t, res)
	if h := e.reg.hechas(); len(h) != 1 || len(h[0].ids) != 1 || h[0].ids[0] != 601 || !h[0].sobrescribir {
		t.Errorf("marcas = %+v; quiero [601] con sobrescribir=true", h)
	}
}
