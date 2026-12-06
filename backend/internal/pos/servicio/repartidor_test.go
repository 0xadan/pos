// RF-39 RN-13 RNF-08 CP-04 @PC-1 HU-04 "Venta en efectivo offline sin
// imprimir": repartidor de VentaConfirmada (T-PC1-17, ADR 0018). Un único
// manejador de VentaConfirmada, sin efectos externos, publica en Aplicar (la
// misma transacción que pasa el evento a PROCESADO) los eventos derivados:
// primero CajonAperturaPedida (si abrir_cajon) y después TicketImpresionPedida
// (si imprimir), cada uno con vence_en = confirmada_en + ventana (60 s / 120 s).
// Vencido, sin confirmada_en o ilegible, no se publica.
//
// Contrato que asumen estas pruebas (backend/internal/pos/servicio):
//
//	const (
//		EventoVentaConfirmada       = "VentaConfirmada"
//		EventoCajonAperturaPedida   = "CajonAperturaPedida"
//		EventoTicketImpresionPedida = "TicketImpresionPedida"
//		VentanaCajon  = 60 * time.Second
//		VentanaTicket = 120 * time.Second
//	)
//	func NuevoRepartidor(pub PublicadorOutbox, r reloj.Reloj, log *slog.Logger) *Repartidor
//	func (*Repartidor) Manejar(ctx context.Context, ev outbox.Evento) (outbox.Resultado, error) // outbox.Manejador
//
//	Payload de VentaConfirmada: el de T-PC1-16 + "confirmada_en" (UTC, = venta.fecha_hora).
//	Payload de CajonAperturaPedida:   {"venta_id","numero_ticket","dispositivo_id","vence_en"}
//	Payload de TicketImpresionPedida: {"venta_id","numero_ticket","dispositivo_id","reimpresion","vence_en"}
package servicio_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/registro"
)

// payloadDerivado es el JSON de CajonAperturaPedida y TicketImpresionPedida.
type payloadDerivado struct {
	VentaID       int64     `json:"venta_id"`
	NumeroTicket  int64     `json:"numero_ticket"`
	DispositivoID int64     `json:"dispositivo_id"`
	Reimpresion   *bool     `json:"reimpresion"`
	VenceEn       time.Time `json:"vence_en"`
}

type filaOutbox struct {
	ID          int64
	Tipo        string
	Estado      string
	Intentos    int
	UltimoError *string
	Payload     string
}

func (e *entornoCobro) filasOutbox(tipos ...string) []filaOutbox {
	e.t.Helper()
	filas, err := e.base.Lector().QueryContext(e.t.Context(),
		"SELECT id, evento, estado, intentos, ultimo_error, payload_json FROM outbox ORDER BY id")
	if err != nil {
		e.t.Fatal(err)
	}
	defer filas.Close()
	var out []filaOutbox
	for filas.Next() {
		var f filaOutbox
		if err := filas.Scan(&f.ID, &f.Tipo, &f.Estado, &f.Intentos, &f.UltimoError, &f.Payload); err != nil {
			e.t.Fatal(err)
		}
		if len(tipos) == 0 {
			out = append(out, f)
			continue
		}
		for _, tp := range tipos {
			if f.Tipo == tp {
				out = append(out, f)
				break
			}
		}
	}
	if err := filas.Err(); err != nil {
		e.t.Fatal(err)
	}
	return out
}

// derivados devuelve los eventos de impresora y cajón, en orden de publicación.
func (e *entornoCobro) derivados() []filaOutbox {
	return e.filasOutbox(servicio.EventoCajonAperturaPedida, servicio.EventoTicketImpresionPedida)
}

func tiposDe(fs []filaOutbox) []string {
	out := make([]string, 0, len(fs))
	for _, f := range fs {
		out = append(out, f.Tipo)
	}
	return out
}

func mismosTipos(a, b []string) bool {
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

func decodificarDerivado(t *testing.T, f filaOutbox) payloadDerivado {
	t.Helper()
	var p payloadDerivado
	if err := json.Unmarshal([]byte(f.Payload), &p); err != nil {
		t.Fatalf("payload de %s %q: %v", f.Tipo, f.Payload, err)
	}
	return p
}

func (e *entornoCobro) logger() *slog.Logger {
	e.t.Helper()
	l, err := registro.Nuevo(&e.logBuf, "json", slog.LevelDebug)
	if err != nil {
		e.t.Fatal(err)
	}
	return l
}

// registrarRepartidor registra el repartidor en el outbox real del entorno.
// pub nil = el mismo outbox.
func (e *entornoCobro) registrarRepartidor(pub servicio.PublicadorOutbox) {
	e.t.Helper()
	if pub == nil {
		pub = e.outbox
	}
	e.outbox.Registrar(servicio.EventoVentaConfirmada, servicio.NuevoRepartidor(pub, e.reloj, e.logger()), outbox.Politica{})
}

func (e *entornoCobro) procesar() bool {
	e.t.Helper()
	hubo, err := e.outbox.ProcesarUno(e.t.Context())
	if err != nil {
		e.t.Fatalf("ProcesarUno: %v", err)
	}
	return hubo
}

func (e *entornoCobro) publicarCrudo(tipo string, payload any) int64 {
	e.t.Helper()
	var id int64
	err := e.base.EnTransaccion(e.t.Context(), func(tx db.Ejecutor) error {
		var err error
		id, err = e.outbox.Publicar(e.t.Context(), tx, tipo, payload)
		return err
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return id
}

// publicadorQueFalla publica en el outbox real salvo el tipo indicado.
type publicadorQueFalla struct {
	*outbox.Outbox
	tipo string
	err  error
}

func (p *publicadorQueFalla) Publicar(ctx context.Context, tx db.Ejecutor, tipo string, payload any) (int64, error) {
	if tipo == p.tipo && p.err != nil {
		return 0, p.err
	}
	return p.Outbox.Publicar(ctx, tx, tipo, payload)
}

// venta es lo que se cobra en cada caso del repartidor.
type ventaRepartidor struct {
	cliente bool
	tramos  []dominio.TramoCobro
}

var (
	// CP-04: $4.950 en efectivo con $5.000.
	ventaEfectivo = ventaRepartidor{tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioEfectivo, MontoCentavos: 495_000, EfectivoRecibidoCentavos: cent(500_000)},
	}}
	ventaFiado = ventaRepartidor{cliente: true, tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioFiado, MontoCentavos: 495_000},
	}}
	ventaMixta = ventaRepartidor{cliente: true, tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioEfectivo, MontoCentavos: 300_000, EfectivoRecibidoCentavos: cent(300_000)},
		{Medio: dominio.MedioFiado, MontoCentavos: 195_000},
	}}
)

func (e *entornoCobro) cobrarRepartidor(v ventaRepartidor, imprimir bool) servicio.ResultadoCobro {
	e.t.Helper()
	e.prepararProducto("Aceite Natura 1,5 L", 495_000, "7790060000016")
	e.escanear("7790060000016", 1)
	if v.cliente {
		cli := e.crearCliente("Rosa Díaz", 2_000_000, 0)
		if _, err := e.pos.AsignarCliente(conCaja(e.t), &cli); err != nil {
			e.t.Fatal(err)
		}
	}
	res, err := e.pos.CobrarTicket(conCaja(e.t), servicio.CobrarPedido{Tramos: v.tramos, Imprimir: ptr(imprimir)})
	if err != nil {
		e.t.Fatalf("CobrarTicket: %v", err)
	}
	return res
}

func TestEventos_NombresYVentanas(t *testing.T) {
	// RF-39 RN-13 (ADR 0018): nombres de los eventos y ventanas cortas.
	if servicio.EventoVentaConfirmada != "VentaConfirmada" ||
		servicio.EventoCajonAperturaPedida != "CajonAperturaPedida" ||
		servicio.EventoTicketImpresionPedida != "TicketImpresionPedida" {
		t.Fatalf("eventos = %q, %q, %q", servicio.EventoVentaConfirmada,
			servicio.EventoCajonAperturaPedida, servicio.EventoTicketImpresionPedida)
	}
	if servicio.VentanaCajon != 60*time.Second || servicio.VentanaTicket != 120*time.Second {
		t.Fatalf("ventanas = %v, %v; quiero 60s y 120s", servicio.VentanaCajon, servicio.VentanaTicket)
	}
}

// RF-39 RN-13 RNF-08 CP-04 @PC-1 HU-04: el repartidor publica los derivados
// según el medio y la impresión, en la tx del cierre de VentaConfirmada.
func TestRepartidor_PublicaDerivados(t *testing.T) {
	casos := []struct {
		nombre   string
		venta    ventaRepartidor
		imprimir bool
		quiero   []string
	}{
		{"CP-04 efectivo con impresión: cajón y después ticket", ventaEfectivo, true,
			[]string{servicio.EventoCajonAperturaPedida, servicio.EventoTicketImpresionPedida}},
		{"HU-04 efectivo sin imprimir: solo cajón", ventaEfectivo, false,
			[]string{servicio.EventoCajonAperturaPedida}},
		{"fiado con impresión: solo ticket (sin efectivo no abre el cajón)", ventaFiado, true,
			[]string{servicio.EventoTicketImpresionPedida}},
		{"fiado sin imprimir: nada", ventaFiado, false, nil},
		{"mixto efectivo + fiado con impresión: cajón y ticket", ventaMixta, true,
			[]string{servicio.EventoCajonAperturaPedida, servicio.EventoTicketImpresionPedida}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoCobro(t, conModoImpresion("preguntar", "no_imprimir"))
			e.registrarRepartidor(nil)
			res := e.cobrarRepartidor(c.venta, c.imprimir)
			confirmada := res.Venta.FechaHora

			// Antes de procesar no hay derivados: se publican en Aplicar.
			if d := e.derivados(); len(d) != 0 {
				t.Fatalf("derivados antes de procesar = %v", tiposDe(d))
			}
			// confirmada_en viaja en VentaConfirmada (UTC, = fecha_hora de la venta).
			vc := e.filasOutbox(servicio.EventoVentaConfirmada)
			if len(vc) != 1 {
				t.Fatalf("VentaConfirmada = %d; quiero 1", len(vc))
			}
			var pvc struct {
				ConfirmadaEn *time.Time `json:"confirmada_en"`
			}
			if err := json.Unmarshal([]byte(vc[0].Payload), &pvc); err != nil {
				t.Fatal(err)
			}
			if pvc.ConfirmadaEn == nil || !pvc.ConfirmadaEn.Equal(confirmada) || pvc.ConfirmadaEn.Location() != time.UTC {
				t.Fatalf("confirmada_en = %v; quiero %v en UTC (%s)", pvc.ConfirmadaEn, confirmada, vc[0].Payload)
			}

			// Se procesa 30 s después: vence_en sale de confirmada_en, no de la hora de proceso.
			e.reloj.Avanzar(30 * time.Second)
			if !e.procesar() {
				t.Fatal("no procesó VentaConfirmada")
			}
			if vc := e.filasOutbox(servicio.EventoVentaConfirmada); vc[0].Estado != "PROCESADO" {
				t.Fatalf("VentaConfirmada = %s; quiero PROCESADO", vc[0].Estado)
			}
			d := e.derivados()
			if !mismosTipos(tiposDe(d), c.quiero) {
				t.Fatalf("derivados = %v; quiero %v", tiposDe(d), c.quiero)
			}
			for _, f := range d {
				if f.Estado != "PENDIENTE" || f.Intentos != 0 {
					t.Errorf("%s = %s intentos %d; quiero PENDIENTE 0", f.Tipo, f.Estado, f.Intentos)
				}
				p := decodificarDerivado(t, f)
				if p.VentaID != res.Venta.ID || p.NumeroTicket != res.Venta.NumeroTicket || p.DispositivoID != cajaPC.ID {
					t.Errorf("%s payload = %+v; quiero venta %d ticket %d dispositivo %d",
						f.Tipo, p, res.Venta.ID, res.Venta.NumeroTicket, cajaPC.ID)
				}
				ventana := servicio.VentanaCajon
				if f.Tipo == servicio.EventoTicketImpresionPedida {
					ventana = servicio.VentanaTicket
					if p.Reimpresion == nil || *p.Reimpresion {
						t.Errorf("ticket reimpresion = %v; quiero false explícito (%s)", p.Reimpresion, f.Payload)
					}
				}
				if !p.VenceEn.Equal(confirmada.Add(ventana)) {
					t.Errorf("%s vence_en = %v; quiero confirmada_en + %v = %v", f.Tipo, p.VenceEn, ventana, confirmada.Add(ventana))
				}
			}

			// Nada más que procesar: los derivados no tienen manejador acá y
			// VentaConfirmada no se vuelve a tomar.
			if e.procesar() {
				t.Fatal("ProcesarUno encontró otro evento")
			}
			if n := len(e.derivados()); n != len(c.quiero) {
				t.Fatalf("derivados tras reprocesar = %d; quiero %d", n, len(c.quiero))
			}
		})
	}

	t.Run("RNF-08 rollback: si falla publicar el ticket no queda el cajón y VentaConfirmada se reintenta", func(t *testing.T) {
		e := nuevoEntornoCobro(t, conModoImpresion("preguntar", "no_imprimir"))
		pub := &publicadorQueFalla{Outbox: e.outbox, tipo: servicio.EventoTicketImpresionPedida, err: errors.New("disco lleno")}
		e.registrarRepartidor(pub)
		res := e.cobrarRepartidor(ventaEfectivo, true)

		if !e.procesar() {
			t.Fatal("no procesó VentaConfirmada")
		}
		if d := e.derivados(); len(d) != 0 {
			t.Fatalf("tras la falla quedaron derivados %v; quiero ninguno (rollback)", tiposDe(d))
		}
		vc := e.filasOutbox(servicio.EventoVentaConfirmada)[0]
		if vc.Estado != "PENDIENTE" || vc.Intentos != 1 || vc.UltimoError == nil {
			t.Fatalf("VentaConfirmada tras falla = %+v; quiero PENDIENTE, 1 intento y error anotado", vc)
		}

		pub.err = nil
		e.reloj.Avanzar(outbox.Espera(1))
		if !e.procesar() {
			t.Fatal("no reprocesó VentaConfirmada")
		}
		d := e.derivados()
		quiero := []string{servicio.EventoCajonAperturaPedida, servicio.EventoTicketImpresionPedida}
		if !mismosTipos(tiposDe(d), quiero) {
			t.Fatalf("derivados tras reintento = %v; quiero %v una sola vez", tiposDe(d), quiero)
		}
		for _, f := range d {
			if p := decodificarDerivado(t, f); p.VentaID != res.Venta.ID {
				t.Errorf("%s venta_id = %d; quiero %d", f.Tipo, p.VentaID, res.Venta.ID)
			}
		}
		if vc := e.filasOutbox(servicio.EventoVentaConfirmada)[0]; vc.Estado != "PROCESADO" {
			t.Fatalf("VentaConfirmada = %s; quiero PROCESADO", vc.Estado)
		}
	})
}

// RNF-08 RF-39 RN-13: un VentaConfirmada viejo (cola atrasada, reinicio) no
// produce efectos físicos fuera de la ventana; uno sin confirmada_en (formato
// de T-PC1-16) o ilegible no publica nada. Nunca queda en ERROR.
func TestRepartidor_EventoViejo(t *testing.T) {
	base := map[string]any{
		"venta_id": 77, "numero_ticket": 77, "turno_id": 1, "dispositivo_id": 1,
		"imprimir": true, "abrir_cajon": true, "facturar_manual": false,
	}
	con := func(extra map[string]any) map[string]any {
		m := map[string]any{}
		for k, v := range base {
			m[k] = v
		}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	casos := []struct {
		nombre  string
		payload func(ahora time.Time) map[string]any
		quiero  []string
	}{
		{"sin confirmada_en (formato T-PC1-16): nada", func(time.Time) map[string]any { return con(nil) }, nil},
		{"confirmada_en ilegible: nada", func(time.Time) map[string]any {
			return con(map[string]any{"confirmada_en": "ayer a la tarde"})
		}, nil},
		{"confirmada hace 61 s: vencido el cajón, sale el ticket", func(ahora time.Time) map[string]any {
			return con(map[string]any{"confirmada_en": ahora.Add(-61 * time.Second)})
		}, []string{servicio.EventoTicketImpresionPedida}},
		{"confirmada hace 121 s: nada", func(ahora time.Time) map[string]any {
			return con(map[string]any{"confirmada_en": ahora.Add(-121 * time.Second)})
		}, nil},
		{"confirmada hace 10 s: los dos", func(ahora time.Time) map[string]any {
			return con(map[string]any{"confirmada_en": ahora.Add(-10 * time.Second)})
		}, []string{servicio.EventoCajonAperturaPedida, servicio.EventoTicketImpresionPedida}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoCobro(t)
			e.registrarRepartidor(nil)
			e.publicarCrudo(servicio.EventoVentaConfirmada, c.payload(e.reloj.Ahora()))
			if !e.procesar() {
				t.Fatal("no procesó VentaConfirmada")
			}
			if vc := e.filasOutbox(servicio.EventoVentaConfirmada)[0]; vc.Estado != "PROCESADO" {
				t.Fatalf("VentaConfirmada = %+v; quiero PROCESADO", vc)
			}
			if d := e.derivados(); !mismosTipos(tiposDe(d), c.quiero) {
				t.Fatalf("derivados = %v; quiero %v", tiposDe(d), c.quiero)
			}
		})
	}

	// vence_en se guarda en milisegundos, como el resto de las fechas.
	t.Run("confirmada_en con nanosegundos: vence_en truncado a ms", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		e.registrarRepartidor(nil)
		conf := e.reloj.Ahora().Add(-10*time.Second + 1_234_567*time.Nanosecond)
		e.publicarCrudo(servicio.EventoVentaConfirmada, con(map[string]any{"confirmada_en": conf}))
		if !e.procesar() {
			t.Fatal("no procesó VentaConfirmada")
		}
		d := e.derivados()
		if len(d) != 2 {
			t.Fatalf("derivados = %v; quiero 2", tiposDe(d))
		}
		for _, f := range d {
			if p := decodificarDerivado(t, f); p.VenceEn.Nanosecond()%int(time.Millisecond) != 0 {
				t.Errorf("%s vence_en = %v; quiero truncado a ms", f.Tipo, p.VenceEn)
			}
		}
	})
}
