// RF-39 RN-13 RF-47 RNF-08 (T-PC1-17, ADR 0018, decisión del Dueño del
// 2026-12-05 "ventana corta"): manejadores de outbox de CajonAperturaPedida y
// TicketImpresionPedida. Si la impresora falla, la venta no se toca: el pulso
// se descarta si no salió en 60 s (y enseguida si quedó incierto), el ticket
// se reintenta hasta 120 s; vencido = PROCESADO sin efecto físico, Warn y
// aviso "descartado". Nunca quedan en ERROR. Reloj falso y outbox.ProcesarUno,
// sin esperas reales. Impresora siempre falsa.
//
// Contrato que asumen estas pruebas:
//
//	backend/internal/hardware/servicio:
//		const (
//			EventoCajonAperturaPedida   = "CajonAperturaPedida"
//			EventoTicketImpresionPedida = "TicketImpresionPedida"
//			MaxIntentosImpresora        = 8 // tope de respaldo; la ventana corta antes
//			AvisoReintentando = "reintentando"; AvisoDescartado = "descartado"; AvisoOK = "ok"
//			ObjetoTicket = "ticket"; ObjetoCajon = "cajon"
//		)
//		var ErrNoEnviado, ErrIncierto error
//		type Impresora interface { Enviar(ctx context.Context, datos []byte) error }
//		type FuenteTicket interface { DatosTicket(ctx context.Context, ventaID int64) (dominio.DatosTicket, error) }
//		type Aviso struct { Estado, Objeto string; NumeroTicket, DispositivoID int64; Mensaje string }
//		type Avisador interface { Avisar(a Aviso) }
//		type Dependencias struct {
//			Impresora Impresora; Fuente FuenteTicket; Avisador Avisador
//			Comercio dominio.Comercio; Config dominio.ConfigImpresora
//			Reloj reloj.Reloj; Log *slog.Logger
//		}
//		func NuevosManejadores(d Dependencias) (*Manejadores, error) // error si falta algo o Config inválida
//		func (*Manejadores) Cajon() outbox.Manejador
//		func (*Manejadores) Ticket() outbox.Manejador
//	backend/internal/hardware:
//		func Nuevo(d servicio.Dependencias) (*Modulo, error)
//		func (*Modulo) Registrar(o *outbox.Outbox) // los dos tipos con Politica{MaxIntentos: MaxIntentosImpresora}
//
// El manejador del ticket completa Comercio (de Dependencias) y Reimpresion
// (del payload) sobre lo que da la Fuente, y manda dominio.ImpresoTicket con
// Config.Columnas. El del cajón manda dominio.PulsoCajon(Config.CajonPin).
package servicio_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/hardware"
	"pos/backend/internal/hardware/adaptadores/falso"
	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/migrations"
)

var (
	t0              = time.Date(2026, 12, 5, 17, 30, 0, 0, time.UTC) // 14:30 en Buenos Aires
	dirGolden       = filepath.Join("..", "..", "..", "..", "testdata", "escpos")
	comercioEjemplo = dominio.Comercio{
		NombreFantasia: "Almacén La Esquina",
		Direccion:      "Av. Siempre Viva 742",
		Telefono:       "11 4444-5555",
	}
)

// datosCP04 es lo que da la fuente para la venta 10 (CP-04, sin comercio).
func datosCP04() dominio.DatosTicket {
	return dominio.DatosTicket{
		NumeroTicket: 123,
		FechaHora:    t0,
		Operador:     "Dueño",
		Items: []dominio.ItemTicket{
			{Descripcion: "Leche La Serenísima 1 L", CantidadMilesimas: 3000, PrecioUnitarioCentavos: 100000, ImporteCentavos: 300000},
			{Descripcion: "Galletitas Criollitas", CantidadMilesimas: 1000, PrecioUnitarioCentavos: 195000, ImporteCentavos: 195000},
		},
		TotalCentavos:  495000,
		Pagos:          []dominio.PagoTicket{{Medio: "Efectivo", MontoCentavos: 495000, RecibidoCentavos: 500000}},
		VueltoCentavos: 5000,
	}
}

func golden(t *testing.T, nombre string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dirGolden, nombre+".bin"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// fuenteFalsa devuelve datos fijos por venta; con fallas programables.
type fuenteFalsa struct {
	mu      sync.Mutex
	datos   map[int64]dominio.DatosTicket
	fallas  []error
	llamado int
}

func (f *fuenteFalsa) DatosTicket(_ context.Context, ventaID int64) (dominio.DatosTicket, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.llamado++
	if len(f.fallas) > 0 {
		err := f.fallas[0]
		f.fallas = f.fallas[1:]
		if err != nil {
			return dominio.DatosTicket{}, err
		}
	}
	d, ok := f.datos[ventaID]
	if !ok {
		return dominio.DatosTicket{}, errors.New("venta inexistente")
	}
	return d, nil
}

type avisadorFalso struct {
	mu     sync.Mutex
	avisos []servicio.Aviso
}

func (a *avisadorFalso) Avisar(av servicio.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.avisos = append(a.avisos, av)
}

func (a *avisadorFalso) estados() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := []string{}
	for _, av := range a.avisos {
		out = append(out, av.Estado)
	}
	return out
}

func (a *avisadorFalso) todos() []servicio.Aviso {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]servicio.Aviso(nil), a.avisos...)
}

type entornoHW struct {
	t      *testing.T
	base   *db.Base
	reloj  *reloj.Falso
	outbox *outbox.Outbox
	imp    *falso.Impresora
	fuente *fuenteFalsa
	caja   *fuenteCajaFalsa // T-PC1-18: FuenteCaja (manejadores_caja_test.go)
	avisos *avisadorFalso
	panel  *servicio.Panel
	deps   servicio.Dependencias
	logBuf *bytes.Buffer
}

func nuevoEntornoHW(t *testing.T, cfg dominio.ConfigImpresora) *entornoHW {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	e := &entornoHW{
		t:      t,
		base:   b,
		reloj:  reloj.NuevoFalso(t0),
		imp:    falso.NuevaImpresora(""),
		fuente: &fuenteFalsa{datos: map[int64]dominio.DatosTicket{10: datosCP04()}},
		caja:   nuevaFuenteCajaFalsa(),
		avisos: &avisadorFalso{},
		logBuf: &bytes.Buffer{},
	}
	logger, err := registro.Nuevo(e.logBuf, "json", slog.LevelDebug)
	if err != nil {
		t.Fatal(err)
	}
	e.outbox = outbox.Nuevo(b, e.reloj, logger)
	e.deps = servicio.Dependencias{
		Impresora:  e.imp,
		Fuente:     e.fuente,
		FuenteCaja: e.caja,
		Avisador:   e.avisos,
		Comercio:   comercioEjemplo,
		Config:     cfg,
		Reloj:      e.reloj,
		Log:        logger,
	}
	mod, err := hardware.Nuevo(e.deps)
	if err != nil {
		t.Fatalf("hardware.Nuevo: %v", err)
	}
	mod.Registrar(e.outbox)
	e.panel = mod.Panel(func() bool { return true }, nil, nil)
	return e
}

type payload struct {
	VentaID       int64      `json:"venta_id"`
	NumeroTicket  int64      `json:"numero_ticket"`
	DispositivoID int64      `json:"dispositivo_id"`
	Reimpresion   bool       `json:"reimpresion"`
	VenceEn       *time.Time `json:"vence_en,omitempty"`
}

func vence(d time.Duration) *time.Time { v := t0.Add(d); return &v }

func (e *entornoHW) publicar(tipo string, p any) int64 {
	e.t.Helper()
	var id int64
	if err := e.base.EnTransaccion(e.t.Context(), func(tx db.Ejecutor) error {
		var err error
		id, err = e.outbox.Publicar(e.t.Context(), tx, tipo, p)
		return err
	}); err != nil {
		e.t.Fatal(err)
	}
	return id
}

func (e *entornoHW) cajon(venceEn *time.Time) int64 {
	return e.publicar(servicio.EventoCajonAperturaPedida, payload{VentaID: 10, NumeroTicket: 123, DispositivoID: 1, VenceEn: venceEn})
}

func (e *entornoHW) ticket(venceEn *time.Time, reimpresion bool) int64 {
	return e.publicar(servicio.EventoTicketImpresionPedida,
		payload{VentaID: 10, NumeroTicket: 123, DispositivoID: 1, Reimpresion: reimpresion, VenceEn: venceEn})
}

type estadoEvento struct {
	Estado   string
	Intentos int
	Proximo  time.Time
}

func (e *entornoHW) estado(id int64) estadoEvento {
	e.t.Helper()
	var s estadoEvento
	var prox string
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT estado, intentos, proximo_intento FROM outbox WHERE id = ?", id).Scan(&s.Estado, &s.Intentos, &prox); err != nil {
		e.t.Fatal(err)
	}
	p, err := db.LeerFecha(prox)
	if err != nil {
		e.t.Fatal(err)
	}
	s.Proximo = p
	return s
}

// correr procesa el evento hasta que queda PROCESADO, adelantando el reloj a
// cada reintento. Falla si alguna vez queda en ERROR. Devuelve las pasadas.
func (e *entornoHW) correr(id int64) int {
	e.t.Helper()
	for pasadas := 1; pasadas <= 20; pasadas++ {
		hubo, err := e.outbox.ProcesarUno(e.t.Context())
		if err != nil {
			e.t.Fatalf("ProcesarUno: %v", err)
		}
		if !hubo {
			e.t.Fatalf("pasada %d: no había nada vencido", pasadas)
		}
		s := e.estado(id)
		switch s.Estado {
		case "PROCESADO":
			return pasadas
		case "ERROR":
			e.t.Fatalf("el evento quedó en ERROR en la pasada %d (nunca debería)", pasadas)
		case "PENDIENTE":
			if s.Proximo.After(e.reloj.Ahora()) {
				e.reloj.Avanzar(s.Proximo.Sub(e.reloj.Ahora()))
			}
		default:
			e.t.Fatalf("estado inesperado %q", s.Estado)
		}
	}
	e.t.Fatal("el evento no terminó en 20 pasadas")
	return 0
}

func (e *entornoHW) sinErrorEnLog() {
	e.t.Helper()
	if strings.Contains(e.logBuf.String(), `"level":"ERROR"`) {
		e.t.Fatalf("hubo un log ERROR:\n%s", e.logBuf.String())
	}
}

func (e *entornoHW) conWarn() {
	e.t.Helper()
	if !strings.Contains(e.logBuf.String(), `"level":"WARN"`) {
		e.t.Fatalf("falta el Warn del descarte:\n%s", e.logBuf.String())
	}
}

func muchos(err error, n int) []error {
	out := make([]error, n)
	for i := range out {
		out[i] = err
	}
	return out
}

func mismos(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func pulso(t *testing.T, pin int) []byte {
	t.Helper()
	b, err := dominio.PulsoCajon(pin)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestManejadores_Constantes(t *testing.T) {
	// ADR 0018: nombres de los eventos (iguales a pos/servicio) y tope de respaldo.
	if servicio.EventoCajonAperturaPedida != "CajonAperturaPedida" || servicio.EventoTicketImpresionPedida != "TicketImpresionPedida" {
		t.Fatalf("eventos = %q, %q", servicio.EventoCajonAperturaPedida, servicio.EventoTicketImpresionPedida)
	}
	if servicio.MaxIntentosImpresora != 8 {
		t.Fatalf("MaxIntentosImpresora = %d; quiero 8", servicio.MaxIntentosImpresora)
	}
	if errors.Is(servicio.ErrNoEnviado, servicio.ErrIncierto) || errors.Is(servicio.ErrIncierto, servicio.ErrNoEnviado) {
		t.Fatal("ErrNoEnviado y ErrIncierto tienen que ser distintos")
	}
}

func TestNuevosManejadores_Valida(t *testing.T) {
	// RF-39 11.1: con configuración inválida o sin puertos, no se arma.
	e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
	casos := []struct {
		nombre string
		mod    func(d *servicio.Dependencias)
	}{
		{"columnas 40", func(d *servicio.Dependencias) { d.Config.Columnas = 40 }},
		{"pin 3", func(d *servicio.Dependencias) { d.Config.CajonPin = 3 }},
		{"comercio con control", func(d *servicio.Dependencias) { d.Comercio.NombreFantasia = "A\x1bp" }},
		{"sin impresora", func(d *servicio.Dependencias) { d.Impresora = nil }},
		{"sin fuente", func(d *servicio.Dependencias) { d.Fuente = nil }},
		{"sin fuente de caja (T-PC1-18)", func(d *servicio.Dependencias) { d.FuenteCaja = nil }},
		{"sin avisador", func(d *servicio.Dependencias) { d.Avisador = nil }},
		{"sin reloj", func(d *servicio.Dependencias) { d.Reloj = nil }},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d := e.deps
			c.mod(&d)
			if _, err := servicio.NuevosManejadores(d); err == nil {
				t.Fatal("NuevosManejadores no devolvió error")
			}
			if _, err := hardware.Nuevo(d); err == nil {
				t.Fatal("hardware.Nuevo no devolvió error")
			}
		})
	}
}

// RF-39: el pulso sale solo con ErrNoEnviado; incierto o vencido se descarta.
func TestCajon_Ventana(t *testing.T) {
	t.Run("ErrNoEnviado reintenta y sale el pulso (pin 2)", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresora{Columnas: 48, CajonPin: 2})
		e.imp.FallarProximos(servicio.ErrNoEnviado, servicio.ErrNoEnviado)
		id := e.cajon(vence(60 * time.Second))
		if p := e.correr(id); p != 3 {
			t.Fatalf("pasadas = %d; quiero 3", p)
		}
		env := e.imp.Envios()
		if len(env) != 1 || !bytes.Equal(env[0], pulso(t, 2)) || !bytes.Equal(env[0], golden(t, "solo-pulso")) {
			t.Fatalf("envíos = %q; quiero solo el pulso del pin 2", env)
		}
		e.sinErrorEnLog()
	})

	t.Run("pin 5 según la configuración", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresora{Columnas: 48, CajonPin: 5})
		id := e.cajon(vence(60 * time.Second))
		e.correr(id)
		if env := e.imp.Envios(); len(env) != 1 || !bytes.Equal(env[0], pulso(t, 5)) {
			t.Fatalf("envíos = %q; quiero el pulso del pin 5", env)
		}
	})

	for _, c := range []struct {
		nombre string
		err    error
	}{
		{"ErrIncierto se descarta sin reintentar (no abrir dos veces)", servicio.ErrIncierto},
		{"error desconocido se trata como incierto", errors.New("algo raro")},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
			e.imp.FallarProximos(c.err)
			id := e.cajon(vence(60 * time.Second))
			if p := e.correr(id); p != 1 {
				t.Fatalf("pasadas = %d; quiero 1", p)
			}
			if e.imp.Intentos() != 1 || len(e.imp.Envios()) != 0 {
				t.Fatalf("intentos = %d, envíos = %d; quiero 1 y 0", e.imp.Intentos(), len(e.imp.Envios()))
			}
			if s := e.avisos.estados(); !mismos(s, []string{servicio.AvisoDescartado}) {
				t.Fatalf("avisos = %v; quiero [descartado]", s)
			}
			e.conWarn()
			e.sinErrorEnLog()
		})
	}

	t.Run("sin impresora 60 s: 5 intentos (0, 2, 6, 14 y 30 s) y PROCESADO, nunca ERROR", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		e.imp.FallarProximos(muchos(servicio.ErrNoEnviado, 20)...)
		id := e.cajon(vence(60 * time.Second))
		e.correr(id)
		if e.imp.Intentos() != 5 || len(e.imp.Envios()) != 0 {
			t.Fatalf("intentos = %d, envíos = %d; quiero 5 y 0", e.imp.Intentos(), len(e.imp.Envios()))
		}
		if s := e.avisos.estados(); !mismos(s, []string{servicio.AvisoReintentando, servicio.AvisoDescartado}) {
			t.Fatalf("avisos = %v; quiero [reintentando descartado]", s)
		}
		e.conWarn()
		e.sinErrorEnLog()
	})

	t.Run("vencido al tomarlo: PROCESADO sin intentar", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		id := e.cajon(vence(60 * time.Second))
		e.reloj.Avanzar(61 * time.Second)
		e.correr(id)
		if e.imp.Intentos() != 0 {
			t.Fatalf("intentos = %d; quiero 0", e.imp.Intentos())
		}
		if s := e.avisos.estados(); !mismos(s, []string{servicio.AvisoDescartado}) {
			t.Fatalf("avisos = %v; quiero [descartado]", s)
		}
		e.conWarn()
	})

	t.Run("payload sin vence_en o ilegible: PROCESADO sin intentar", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		a := e.cajon(nil)
		e.correr(a)
		b := e.publicar(servicio.EventoCajonAperturaPedida, map[string]any{"venta_id": "diez", "vence_en": "mañana"})
		e.correr(b)
		if e.imp.Intentos() != 0 {
			t.Fatalf("intentos = %d; quiero 0", e.imp.Intentos())
		}
		e.sinErrorEnLog()
	})
}

// RN-13 RF-47: el ticket se reintenta con cualquier error mientras dure la ventana.
func TestTicket_Ventana(t *testing.T) {
	t.Run("reintenta con cualquier error y sale el ticket de CP-04 (golden)", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		e.imp.FallarProximos(servicio.ErrNoEnviado, servicio.ErrIncierto, errors.New("algo raro"))
		id := e.ticket(vence(120*time.Second), false)
		if p := e.correr(id); p != 4 {
			t.Fatalf("pasadas = %d; quiero 4", p)
		}
		env := e.imp.Envios()
		if len(env) != 1 || !bytes.Equal(env[0], golden(t, "efectivo-vuelto")) {
			t.Fatalf("envíos = %d; quiero el golden efectivo-vuelto", len(env))
		}
		e.sinErrorEnLog()
	})

	t.Run("reimpresión: golden con la línea REIMPRESIÓN", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		id := e.ticket(vence(120*time.Second), true)
		e.correr(id)
		if env := e.imp.Envios(); len(env) != 1 || !bytes.Equal(env[0], golden(t, "reimpresion")) {
			t.Fatalf("envíos = %d; quiero el golden reimpresion", len(env))
		}
	})

	t.Run("42 columnas según la configuración", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresora{Columnas: 42, CajonPin: 2})
		id := e.ticket(vence(120*time.Second), false)
		e.correr(id)
		d := datosCP04()
		d.Comercio = comercioEjemplo
		quiero, err := dominio.ImpresoTicket(d, 42)
		if err != nil {
			t.Fatal(err)
		}
		if env := e.imp.Envios(); len(env) != 1 || !bytes.Equal(env[0], quiero) {
			t.Fatal("el ticket no salió a 42 columnas")
		}
	})

	t.Run("si falla la fuente (base ocupada) también reintenta", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		e.fuente.fallas = []error{errors.New("database is locked")}
		id := e.ticket(vence(120*time.Second), false)
		if p := e.correr(id); p != 2 {
			t.Fatalf("pasadas = %d; quiero 2", p)
		}
		if len(e.imp.Envios()) != 1 {
			t.Fatalf("envíos = %d; quiero 1", len(e.imp.Envios()))
		}
	})

	t.Run("sin impresora 120 s: 6 intentos (0, 2, 6, 14, 30 y 62 s) y PROCESADO, nunca ERROR", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		e.imp.FallarProximos(muchos(servicio.ErrNoEnviado, 20)...)
		id := e.ticket(vence(120*time.Second), false)
		e.correr(id)
		if e.imp.Intentos() != 6 || len(e.imp.Envios()) != 0 {
			t.Fatalf("intentos = %d, envíos = %d; quiero 6 y 0", e.imp.Intentos(), len(e.imp.Envios()))
		}
		e.conWarn()
		e.sinErrorEnLog()
	})

	t.Run("huérfano vencido tras un reinicio no imprime", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		id := e.ticket(vence(120*time.Second), false)
		// Quedó EN_PROCESO por un corte de luz; el POS vuelve 10 minutos después.
		if _, err := e.base.Escritor().ExecContext(t.Context(),
			"UPDATE outbox SET estado = 'EN_PROCESO', intentos = 1 WHERE id = ?", id); err != nil {
			t.Fatal(err)
		}
		e.reloj.Avanzar(10 * time.Minute)
		if _, err := e.outbox.RecuperarHuerfanos(t.Context()); err != nil {
			t.Fatal(err)
		}
		e.correr(id)
		if e.imp.Intentos() != 0 {
			t.Fatalf("intentos = %d; quiero 0", e.imp.Intentos())
		}
		if s := e.avisos.estados(); !mismos(s, []string{servicio.AvisoDescartado}) {
			t.Fatalf("avisos = %v; quiero [descartado]", s)
		}
		e.conWarn()
		e.sinErrorEnLog()
	})
}

// RNF-08: el outbox entrega al menos una vez. Si Tx2 falla después de un envío
// que salió, el evento vuelve: no se imprime ni se abre dos veces (ids
// enviados en memoria). Un evento nuevo de la misma venta (reimpresión) sí sale.
func TestManejadores_Idempotencia(t *testing.T) {
	casos := []struct {
		nombre string
		tipo   string
		elegir func(m *servicio.Manejadores) outbox.Manejador
	}{
		{"cajón", servicio.EventoCajonAperturaPedida, (*servicio.Manejadores).Cajon},
		{"ticket", servicio.EventoTicketImpresionPedida, (*servicio.Manejadores).Ticket},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
			m, err := servicio.NuevosManejadores(e.deps)
			if err != nil {
				t.Fatal(err)
			}
			h := c.elegir(m)
			p, _ := json.Marshal(payload{VentaID: 10, NumeroTicket: 123, DispositivoID: 1, VenceEn: vence(60 * time.Second)})
			ev := outbox.Evento{ID: 41, Tipo: c.tipo, Payload: p, Intento: 1}

			// Primer intento falla sin enviar: no queda marcado.
			e.imp.FallarProximos(servicio.ErrNoEnviado)
			if _, err := h.Manejar(t.Context(), ev); err == nil {
				t.Fatal("con ErrNoEnviado Manejar tiene que devolver error (reintento)")
			}
			ev.Intento = 2
			if _, err := h.Manejar(t.Context(), ev); err != nil {
				t.Fatalf("2.º intento: %v", err)
			}
			// Redelivery del mismo evento (falló Tx2): no vuelve a mandar.
			ev.Intento = 3
			if _, err := h.Manejar(t.Context(), ev); err != nil {
				t.Fatalf("redelivery: %v", err)
			}
			if n := len(e.imp.Envios()); n != 1 {
				t.Fatalf("envíos = %d; quiero 1", n)
			}
			// Otro evento de la misma venta: sale de nuevo.
			ev2 := outbox.Evento{ID: 42, Tipo: c.tipo, Payload: p, Intento: 1}
			if _, err := h.Manejar(t.Context(), ev2); err != nil {
				t.Fatal(err)
			}
			if n := len(e.imp.Envios()); n != 2 {
				t.Fatalf("envíos = %d; quiero 2", n)
			}
		})
	}

	// Un evento descartado (pulso incierto) queda resuelto: una nueva entrega
	// no manda nada ni vuelve a avisar.
	t.Run("cajón incierto descartado", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		m, err := servicio.NuevosManejadores(e.deps)
		if err != nil {
			t.Fatal(err)
		}
		h := m.Cajon()
		p, _ := json.Marshal(payload{VentaID: 10, NumeroTicket: 123, DispositivoID: 1, VenceEn: vence(60 * time.Second)})
		ev := outbox.Evento{ID: 43, Tipo: servicio.EventoCajonAperturaPedida, Payload: p, Intento: 1}

		e.imp.FallarProximos(servicio.ErrIncierto)
		if _, err := h.Manejar(t.Context(), ev); err != nil {
			t.Fatalf("pulso incierto: se descarta sin error; dio %v", err)
		}
		intentos := e.imp.Intentos()
		ev.Intento = 2
		if _, err := h.Manejar(t.Context(), ev); err != nil {
			t.Fatalf("nueva entrega: %v", err)
		}
		if n := e.imp.Intentos(); n != intentos {
			t.Fatalf("la nueva entrega volvió a llamar a Enviar (%d → %d)", intentos, n)
		}
		if n := len(e.imp.Envios()); n != 0 {
			t.Fatalf("envíos = %d; quiero 0", n)
		}
		if got := e.avisos.estados(); !mismos(got, []string{servicio.AvisoDescartado}) {
			t.Fatalf("avisos = %v; quiero un solo %q", got, servicio.AvisoDescartado)
		}
	})
}

// RF-47 RF-39: avisos a la caja (WS "impresora"). "reintentando" solo en la
// primera falla, "descartado" al rendirse, "ok" en el próximo envío que
// funcione después de una falla. Sin fallas, sin avisos.
func TestAvisos(t *testing.T) {
	const msjTicket = "No se imprimió el ticket Nº 123. Revisá la impresora y apretá Alt+P para reimprimir."
	const msjCajon = "No se pudo abrir el cajón. Revisá la impresora."
	casos := []struct {
		nombre  string
		cajon   bool
		fallas  []error
		avanzar time.Duration // antes de procesar
		quiero  []string
		ultimo  string // mensaje del último aviso, si importa
	}{
		{"ticket sin fallas: nada", false, nil, 0, []string{}, ""},
		{"ticket falla dos veces y sale", false, []error{servicio.ErrNoEnviado, servicio.ErrNoEnviado}, 0,
			[]string{servicio.AvisoReintentando, servicio.AvisoOK}, ""},
		{"ticket nunca sale", false, muchos(servicio.ErrNoEnviado, 20), 0,
			[]string{servicio.AvisoReintentando, servicio.AvisoDescartado}, msjTicket},
		{"cajón incierto", true, []error{servicio.ErrIncierto}, 0, []string{servicio.AvisoDescartado}, msjCajon},
		{"cajón vencido", true, nil, 2 * time.Minute, []string{servicio.AvisoDescartado}, msjCajon},
		{"cajón falla una vez y sale", true, []error{servicio.ErrNoEnviado}, 0,
			[]string{servicio.AvisoReintentando, servicio.AvisoOK}, ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
			e.imp.FallarProximos(c.fallas...)
			var id int64
			if c.cajon {
				id = e.cajon(vence(60 * time.Second))
			} else {
				id = e.ticket(vence(120*time.Second), false)
			}
			e.reloj.Avanzar(c.avanzar)
			e.correr(id)
			if s := e.avisos.estados(); !mismos(s, c.quiero) {
				t.Fatalf("avisos = %v; quiero %v", s, c.quiero)
			}
			objeto := servicio.ObjetoTicket
			if c.cajon {
				objeto = servicio.ObjetoCajon
			}
			todos := e.avisos.todos()
			for _, a := range todos {
				if a.Objeto != objeto || a.NumeroTicket != 123 || a.DispositivoID != 1 || a.Mensaje == "" {
					t.Errorf("aviso = %+v; quiero objeto %s, ticket 123, dispositivo 1 y mensaje", a, objeto)
				}
			}
			if c.ultimo != "" && todos[len(todos)-1].Mensaje != c.ultimo {
				t.Errorf("mensaje = %q; quiero %q", todos[len(todos)-1].Mensaje, c.ultimo)
			}
		})
	}
}

// RF-39 RF-47 (L9): la caja puede preguntar cómo quedó la impresora: lo que avisó mientras no había conexión no se pierde.
// Solo lo de ese dispositivo; lo que salió deja de figurar.
func TestAvisosVigentes_L9(t *testing.T) {
	e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
	if av := e.panel.Avisos(1); len(av) != 0 {
		t.Fatalf("sin fallas: %+v", av)
	}
	e.imp.FallarProximos(servicio.ErrNoEnviado)
	id := e.ticket(vence(120*time.Second), false)
	if _, err := e.outbox.ProcesarUno(t.Context()); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Second)
	av := e.panel.Avisos(1)
	if len(av) != 1 || av[0].Estado != servicio.AvisoReintentando || av[0].NumeroTicket != 123 || av[0].Hace != time.Second {
		t.Fatalf("mientras reintenta: %+v", av)
	}
	if otro := e.panel.Avisos(2); len(otro) != 0 {
		t.Errorf("otro dispositivo ve %+v; quiero nada", otro)
	}
	e.reloj.Avanzar(10 * time.Second)
	e.correr(id)
	if av := e.panel.Avisos(1); len(av) != 0 {
		t.Errorf("ya salió: %+v; quiero nada", av)
	}

	e.cajon(vence(0)) // vencido: se descarta sin abrir
	if _, err := e.outbox.ProcesarUno(t.Context()); err != nil {
		t.Fatal(err)
	}
	if av := e.panel.Avisos(1); len(av) != 1 || av[0].Estado != servicio.AvisoDescartado || av[0].Objeto != servicio.ObjetoCajon {
		t.Errorf("descartado: %+v", av)
	}
}
