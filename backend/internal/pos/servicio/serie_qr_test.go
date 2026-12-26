// RF-08, RN-03, RN-12, RNF-08, CP-05, CP-21, CP-36 @PC-2 (T-PC2-08 "Medición y criterio de PC-2").
// Serie de cobros QR sobre el Mercado Pago falso real (pagosfalso.NuevasOrdenesMP con reloj falso) y un
// decorador de prueba (serie_qr_dobles_test.go). SQLite temporal, sin time.Sleep, sin red.
package servicio_test

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"modernc.org/sqlite"

	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

const (
	cobrosSerie   = 50
	pasoPoller    = 2 * time.Second
	vueltasMaxima = 20
)

// cobrarHastaConfirmar avanza el reloj de a 2 s y corre una vuelta del poller hasta que la venta se confirma.
func (e *entornoSerie) cobrarHastaConfirmar(v dominio.Venta, cuenta int64) servicio.CobroQR {
	e.t.Helper()
	c, err := e.pos.IniciarCobroQR(conCaja(e.t), servicio.PedidoCobroQR{CuentaCobroID: cuenta, MontoCentavos: v.TotalFinalCentavos, Imprimir: ptr(true)})
	if err != nil {
		e.t.Fatalf("IniciarCobroQR venta %d: %v", v.ID, err)
	}
	for range vueltasMaxima {
		if e.texto("SELECT estado FROM venta WHERE id = ?", v.ID) == "Confirmada" {
			return c
		}
		e.reloj.Avanzar(pasoPoller)
		e.seguir()
	}
	e.t.Fatalf("la venta %d no se confirmó: %s", v.ID, e.estados(v.ID))
	return c
}

func (e *entornoSerie) serieDe(n int) []dominio.Venta {
	e.t.Helper()
	out := make([]dominio.Venta, 0, n)
	for i := 1; i <= n; i++ {
		v := e.escanear("7791111111111", int64(i)) // monto distinto por venta: i * 495000
		e.cobrarHastaConfirmar(v, e.cuenta)
		out = append(out, v)
	}
	return out
}

func (e *entornoSerie) unicidad(ventas int) {
	e.t.Helper()
	q := func(msg, sql string, quiero int) {
		e.t.Helper()
		if got := e.contar(sql); got != quiero {
			e.t.Errorf("%s = %d; quiero %d", msg, got, quiero)
		}
	}
	q("ventas Confirmada", "SELECT count(*) FROM venta WHERE estado = 'Confirmada'", ventas)
	q("intentos Aprobado", "SELECT count(*) FROM intento_cobro WHERE estado = 'Aprobado'", ventas)
	q("pagos", "SELECT count(*) FROM pago", ventas)
	q("ventas con pagos != 1", "SELECT count(*) FROM (SELECT venta_id FROM pago GROUP BY venta_id HAVING count(*) <> 1)", 0)
	q("eventos de outbox", "SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'", ventas)
	q("ventas con outbox != 1", `SELECT count(*) FROM (SELECT json_extract(payload_json, '$.venta_id') v FROM outbox
		WHERE evento = 'VentaConfirmada' GROUP BY v HAVING count(*) <> 1)`, 0)
	q("id_externo en más de una venta", "SELECT count(*) FROM (SELECT id_externo FROM pago GROUP BY id_externo HAVING count(DISTINCT venta_id) > 1)", 0)
	q("pagos sin id_externo", "SELECT count(*) FROM pago WHERE id_externo IS NULL", 0)
	q("intentos abiertos", "SELECT count(*) FROM intento_cobro WHERE estado IN ('Creado', 'EsperandoPago', 'Timeout')", 0)
}

// CP-05 x50, CP-21, RF-08, RN-03, sección 9 PC-2: 50 cobros QR seguidos sin intervención.
func TestSerieQR_50SinIntervencion_PC2(t *testing.T) {
	e := nuevoEntornoSerieQR(t)
	e.serieDe(cobrosSerie)
	e.seguir() // la vuelta siguiente a la última confirmación suelta el poller de la cuenta
	e.unicidad(cobrosSerie)
	if a := e.pos.PollersQRActivos(); len(a) != 0 {
		t.Errorf("pollers vivos al final = %v; quiero ninguno", a)
	}
	if n := e.contar("SELECT count(*) FROM intento_cobro WHERE respuesta_json LIKE '%\"revisar\":true%'"); n != 0 {
		t.Errorf("intentos a revisar = %d; quiero 0", n)
	}
	// ADR 0031: ninguna consulta a menos de 2 s de la anterior en la misma cuenta.
	ts := e.fake.ConsultasDe(tokenA)
	if len(ts) < cobrosSerie {
		t.Fatalf("consultas = %d; quiero al menos una por cobro", len(ts))
	}
	for i := 1; i < len(ts); i++ {
		if d := ts[i].Sub(ts[i-1]); d < pasoPoller {
			t.Fatalf("consultas %d y %d separadas %v; quiero >= 2 s", i-1, i, d)
		}
	}
	if got, quiero := e.dob.cantidad("consultar"), len(ts); got != quiero {
		t.Errorf("consultas del decorador = %d; del falso = %d", got, quiero)
	}
}

var reRef = regexp.MustCompile(`^venta-(\d+)-(\d+)$`)

// RF-08, RN-03, CP-05: monto enviado = monto del pago = total de la venta, referencia y clave únicas.
func TestSerieQR_MontosYReferencias_RF08(t *testing.T) {
	e := nuevoEntornoSerieQR(t)
	ventas := e.serieDe(cobrosSerie)
	if len(e.dob.pedidos) != cobrosSerie {
		t.Fatalf("pedidos enviados = %d; quiero %d", len(e.dob.pedidos), cobrosSerie)
	}
	var sumaEnviada, sumaPagos, sumaVentas int64
	claves := map[string]bool{}
	for i, p := range e.dob.pedidos {
		v := ventas[i]
		if want := fmt.Sprintf("venta-%d-1", v.ID); p.ReferenciaExterna != want || !reRef.MatchString(p.ReferenciaExterna) {
			t.Errorf("referencia %d = %q; quiero %q", i, p.ReferenciaExterna, want)
		}
		if p.Monto != v.TotalFinalCentavos {
			t.Errorf("venta %d: monto enviado %d != total %d", v.ID, p.Monto, v.TotalFinalCentavos)
		}
		if p.ClaveIdempotencia == "" || p.ClaveIdempotencia == p.ReferenciaExterna {
			t.Errorf("clave de la venta %d inválida: %q (no puede ser el id de venta)", v.ID, p.ClaveIdempotencia)
		}
		claves[p.ClaveIdempotencia] = true
		var monto int64
		if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT p.monto_centavos FROM pago p JOIN intento_cobro i ON i.id = p.intento_cobro_id
			WHERE i.external_reference = ? AND i.idempotency_key = ?`, p.ReferenciaExterna, p.ClaveIdempotencia).Scan(&monto); err != nil {
			t.Fatalf("pago de %s: %v", p.ReferenciaExterna, err)
		}
		if dinero.Centavos(monto) != p.Monto {
			t.Errorf("venta %d: pago %d != monto enviado %d", v.ID, monto, p.Monto)
		}
		sumaEnviada += int64(p.Monto)
		sumaPagos += monto
		sumaVentas += int64(v.TotalFinalCentavos)
	}
	if len(claves) != cobrosSerie {
		t.Errorf("claves únicas = %d; quiero %d", len(claves), cobrosSerie)
	}
	if sumaEnviada != sumaPagos || sumaPagos != sumaVentas {
		t.Errorf("sumas: enviado %d, pagos %d, ventas %d", sumaEnviada, sumaPagos, sumaVentas)
	}
}

// CP-21, RN-12: Mercado Pago devuelve el MISMO PagoID para otra venta: lo frena PagoExternoUsado.
func TestSerieQR_MismoPagoDosVentas_CP21(t *testing.T) {
	e := nuevoEntornoSerieQR(t)
	e.dob.fijar(func() { e.dob.pagoFijo = "PAYREPETIDO" })
	a := e.escanear("7791111111111", 1)
	e.cobrarHastaConfirmar(a, e.cuenta)

	b := e.escanear("7791111111111", 2)
	if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: e.cuenta, MontoCentavos: b.TotalFinalCentavos, Imprimir: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	for range 8 { // pasa los 10 s del falso y sigue dos vueltas más
		e.reloj.Avanzar(pasoPoller)
		e.seguir() // si el chequeo falta, el UNIQUE devuelve error y seguir() falla la prueba
	}
	if got := e.texto("SELECT estado FROM venta WHERE id = ?", b.ID); got == "Confirmada" {
		t.Fatalf("la venta B se confirmó con un pago ya usado")
	}
	if got := e.texto("SELECT estado FROM intento_cobro WHERE venta_id = ?", b.ID); got != "Timeout" {
		t.Errorf("intento de B = %s; quiero Timeout (a revisar)", got)
	}
	if n := e.contar("SELECT count(*) FROM pago WHERE venta_id = ?", b.ID); n != 0 {
		t.Errorf("pagos de B = %d; quiero 0", n)
	}
	if n := e.contar("SELECT count(*) FROM outbox WHERE json_extract(payload_json, '$.venta_id') = ?", b.ID); n != 0 {
		t.Errorf("outbox de B = %d; quiero 0", n)
	}
	if e.estados(a.ID) != "Confirmada/Aprobado" || e.contar("SELECT count(*) FROM pago WHERE venta_id = ?", a.ID) != 1 {
		t.Errorf("la venta A cambió: %s", e.estados(a.ID))
	}
	if e.contar("SELECT count(*) FROM pago") != 1 {
		t.Errorf("pagos totales != 1")
	}
}

// CP-21, RN-12: con el chequeo anulado, igual frena el índice UNIQUE (defensa en profundidad).
func TestSerieQR_MismoPagoDosVentas_SoloIndice_CP21(t *testing.T) {
	e := nuevoEntornoSerieQR(t)
	e.dob.fijar(func() { e.dob.pagoFijo = "PAYREPETIDO" })
	a := e.escanear("7791111111111", 1)
	e.cobrarHastaConfirmar(a, e.cuenta)
	e.reiniciarConPagos(func(p servicio.PagosQR) servicio.PagosQR { return sinChequeoPagoUsado{p} })

	b := e.escanear("7791111111111", 2)
	if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: e.cuenta, MontoCentavos: b.TotalFinalCentavos, Imprimir: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	var fallo error
	for range 8 {
		e.reloj.Avanzar(pasoPoller)
		if err := e.pos.SeguirCobrosQR(t.Context()); err != nil {
			fallo = err
		}
	}
	if sq, ok := errors.AsType[*sqlite.Error](fallo); !ok || sq.Code()&0xff != 19 { // SQLITE_CONSTRAINT
		t.Fatalf("sin el chequeo, el índice (o el trigger de solo agregado) tendría que frenar el pago; error = %v", fallo)
	}
	if got := e.texto("SELECT estado FROM venta WHERE id = ?", b.ID); got == "Confirmada" {
		t.Fatalf("la venta B se confirmó con un pago ya usado")
	}
	if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'") != 1 {
		t.Errorf("tras el rechazo tiene que quedar 1 pago y 1 evento")
	}
}

func (e *entornoSerie) ordenDe(ventaID int64) string {
	e.t.Helper()
	return e.texto("SELECT mp_order_id FROM intento_cobro WHERE venta_id = ? ORDER BY numero DESC LIMIT 1", ventaID)
}

// RN-03, CP-36: una orden que sigue pendiente al vencer se cancela y se consulta ANTES de cerrar el intento.
func TestSerieQR_VenceCancelaYConsulta_RN03(t *testing.T) {
	e := nuevoEntornoSerieQR(t)
	cuentaV := e.agregarCuentaConToken("TEST-usuario-31-vence-serie", "vence")
	e.dob.fijar(func() { e.dob.pendiente = true })
	v := e.escanear("7791111111111", 1)
	if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: cuentaV, MontoCentavos: v.TotalFinalCentavos, Imprimir: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	orden := e.ordenDe(v.ID)
	e.reloj.Avanzar(10*time.Minute + 31*time.Second) // pasada la ventana + el margen de 30 s
	e.seguir()
	ops := e.dob.opsDe(orden)
	if n := len(ops); n < 3 || ops[n-2] != "cancelar" || ops[n-1] != "consultar" {
		t.Fatalf("operaciones sobre la orden = %v; quiero ... cancelar, consultar", ops)
	}
	if got := e.texto("SELECT estado FROM intento_cobro WHERE venta_id = ?", v.ID); got != "Cancelado" {
		t.Errorf("intento = %s; quiero Cancelado", got)
	}
	e.sinPagos()
}

// ADR 0031, RN-03: si CancelarOrden responde 429, no se consulta hasta pasada la espera pedida; después sí.
func TestSerieQR_CancelarConLimite429_NoConsultaAntes_ADR0031(t *testing.T) {
	e := nuevoEntornoSerieQR(t)
	cuentaV := e.agregarCuentaConToken("TEST-usuario-34-vence-limite", "limite")
	e.dob.fijar(func() { e.dob.pendiente = true })
	v := e.escanear("7791111111111", 1)
	if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: cuentaV, MontoCentavos: v.TotalFinalCentavos, Imprimir: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	orden := e.ordenDe(v.ID)
	e.reloj.Avanzar(10*time.Minute + 31*time.Second)
	e.dob.fijar(func() { e.dob.limiteCancel = &pagosdominio.LimiteMP{Espera: 5 * time.Second} })
	e.seguir() // consulta (pendiente), cancela y recibe 429
	base := e.dob.cantidad("consultar")
	if n := e.dob.cantidad("cancelar"); n != 1 {
		t.Fatalf("cancelaciones = %d; quiero 1", n)
	}
	e.dob.fijar(func() { e.dob.limiteCancel = nil })
	e.reloj.Avanzar(2 * time.Second)
	e.seguir()
	if got := e.dob.cantidad("consultar"); got != base {
		t.Fatalf("consultas = %d tras 2 s; quiero %d (hay que esperar los 5 s)", got, base)
	}
	e.reloj.Avanzar(4 * time.Second) // 6 s desde el 429
	e.seguir()
	ops := e.dob.opsDe(orden)
	if e.dob.cantidad("consultar") <= base || ops[len(ops)-1] != "consultar" {
		t.Errorf("pasada la espera tenía que consultar; operaciones = %v", ops)
	}
}

// RN-03, CP-36: la orden paga justo al vencer, CancelarOrden falla y la consulta da processed:
// se confirma con el intento 1 y no se crea el intento 2.
func TestSerieQR_PagaAlVencer_CancelFalla_RN03(t *testing.T) {
	e := nuevoEntornoSerieQR(t)
	cuentaV := e.agregarCuentaConToken("TEST-usuario-32-vence-carrera", "carrera")
	e.dob.fijar(func() {
		e.dob.pendiente, e.dob.errCancelar, e.dob.pagaAlCancel = true, pagosdominio.ErrOrdenMPRechazada, true
	})
	v := e.escanear("7791111111111", 1)
	if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: cuentaV, MontoCentavos: v.TotalFinalCentavos, Imprimir: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(10*time.Minute + 31*time.Second)
	e.seguir()
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	if n := e.contar("SELECT count(*) FROM intento_cobro WHERE venta_id = ?", v.ID); n != 1 {
		t.Errorf("intentos de la venta = %d; quiero 1 (sin intento 2)", n)
	}
	if e.contar("SELECT count(*) FROM pago WHERE venta_id = ?", v.ID) != 1 ||
		e.contar("SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'") != 1 {
		t.Errorf("tiene que quedar exactamente 1 pago y 1 evento")
	}
}

// CP-36, RN-03: vencido el intento 1, el 2 lleva referencia y clave nuevas y cobra.
func TestSerieQR_Intento2RefYClaveNuevas_CP36(t *testing.T) {
	e := nuevoEntornoSerieQR(t)
	cuentaV := e.agregarCuentaConToken("TEST-usuario-33-vence-intento2", "vence2")
	v := e.escanear("7791111111111", 1)
	if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: cuentaV, MontoCentavos: v.TotalFinalCentavos, Imprimir: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(10 * time.Minute)
	e.seguir()
	if got := e.texto("SELECT estado FROM intento_cobro WHERE venta_id = ? AND numero = 1", v.ID); got != "Vencido" {
		t.Fatalf("intento 1 = %s; quiero Vencido", got)
	}
	e.cobrarHastaConfirmar(v, e.cuenta) // la caja vuelve al ticket y se cobra por la cuenta que sí paga
	if n := e.contar("SELECT count(*) FROM intento_cobro WHERE venta_id = ?", v.ID); n != 2 {
		t.Fatalf("intentos = %d; quiero 2", n)
	}
	p1, p2 := e.dob.pedidos[0], e.dob.pedidos[1]
	if p1.ReferenciaExterna != fmt.Sprintf("venta-%d-1", v.ID) || p2.ReferenciaExterna != fmt.Sprintf("venta-%d-2", v.ID) {
		t.Errorf("referencias = %q, %q", p1.ReferenciaExterna, p2.ReferenciaExterna)
	}
	if p1.ClaveIdempotencia == p2.ClaveIdempotencia || p1.ClaveIdempotencia == "" {
		t.Errorf("la clave del intento 2 tiene que ser nueva: %q vs %q", p1.ClaveIdempotencia, p2.ClaveIdempotencia)
	}
	if e.contar("SELECT count(*) FROM pago WHERE venta_id = ? AND intento_cobro_id = (SELECT id FROM intento_cobro WHERE venta_id = ? AND numero = 2)", v.ID, v.ID) != 1 {
		t.Errorf("el pago tiene que ser del intento 2")
	}
	e.unicidad(1)
}

// ADR 0031, RNF-08, CP-21: ante 429 no se consulta antes de lo pedido; tras un reinicio con la orden ya
// processed se confirma una sola vez.
func TestSerieQR_429YReinicioProcessed_RNF08(t *testing.T) {
	e := nuevoEntornoSerieQR(t)
	v := e.escanear("7791111111111", 1)
	if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: e.cuenta, MontoCentavos: v.TotalFinalCentavos, Imprimir: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	e.dob.fijar(func() { e.dob.limite = &pagosdominio.LimiteMP{Espera: 5 * time.Second} })
	paso := func(quieroConsultas int, donde string) {
		t.Helper()
		e.reloj.Avanzar(pasoPoller)
		e.seguir()
		if got := e.dob.cantidad("consultar"); got != quieroConsultas {
			t.Fatalf("%s: consultas = %d; quiero %d", donde, got, quieroConsultas)
		}
	}
	paso(1, "t+2 s: primera consulta, responde 429 con 5 s")
	paso(1, "t+4 s: tiene que esperar")
	paso(1, "t+6 s: tiene que esperar")
	e.dob.fijar(func() { e.dob.limite = nil })
	paso(2, "t+8 s: ya pasaron los 5 s")
	paso(3, "t+10 s: la orden ya pagó")
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	e.unicidad(1)

	// Reinicio con la orden ya processed y la venta sin confirmar.
	w := e.escanear("7791111111111", 2)
	if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: e.cuenta, MontoCentavos: w.TotalFinalCentavos, Imprimir: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(10 * time.Second) // la orden ya está processed en el falso
	e.quieroEstados(w.ID, "EsperandoPago/EsperandoPago")
	e.reiniciar()
	e.seguir()
	e.seguir()
	e.reiniciar()
	e.seguir()
	e.quieroEstados(w.ID, "Confirmada/Aprobado")
	e.unicidad(2)
}

func esOcupada(err error) bool {
	if sq, ok := errors.AsType[*sqlite.Error](err); ok {
		if c := sq.Code() & 0xff; c == 5 || c == 6 {
			return true
		}
	}
	m := strings.ToLower(err.Error())
	return strings.Contains(m, "sqlite_busy") || strings.Contains(m, "database is locked") || strings.Contains(m, "database table is locked")
}

// RF-08, ADR 0031, CP-21: 3 cuentas, 3 cajas, cobros y vueltas del poller en paralelo: 0 SQLITE_BUSY/LOCKED.
func TestSerieQR_ConcurrenteSinBusy(t *testing.T) {
	const cajas, porCaja = 3, 4
	e := nuevoEntornoSerieQR(t)
	type caja struct {
		disp   sesion.Dispositivo
		cuenta int64
	}
	var cs []caja
	for i := range cajas {
		d := sesion.Dispositivo{ID: int64(10 + i), Nombre: fmt.Sprintf("Caja %d", i), Tipo: "PWA"}
		ahora := db.Fecha(fechaRef)
		if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO dispositivo (id, nombre, tipo, activo, created_at, updated_at)
			VALUES (?, ?, ?, 1, ?, ?)`, d.ID, d.Nombre, d.Tipo, ahora, ahora); err != nil {
			t.Fatal(err)
		}
		cs = append(cs, caja{d, e.agregarCuentaConToken(registro.Secreto(fmt.Sprintf("TEST-usuario-4%d-conc", i)), fmt.Sprintf("conc%d", i))})
	}
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		busy  int
		otros []error
	)
	anotar := func(err error) {
		mu.Lock()
		defer mu.Unlock()
		if esOcupada(err) {
			busy++
		}
		otros = append(otros, err)
	}
	for _, c := range cs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := sesion.ConDispositivo(t.Context(), c.disp)
			for k := 1; k <= porCaja; k++ {
				v, err := e.pos.EscanearCodigo(ctx, servicio.EscanearPedido{Codigo: "7791111111111", Origen: dominio.OrigenLector, Multiplicador: int64(k)})
				if err != nil {
					anotar(err)
					return
				}
				if _, err := e.pos.IniciarCobroQR(ctx, servicio.PedidoCobroQR{CuentaCobroID: c.cuenta, MontoCentavos: v.TotalFinalCentavos, Imprimir: ptr(false)}); err != nil {
					anotar(err)
					return
				}
				// Una vuelta que encuentra la cuenta tomada por la vuelta de otra caja
				// vuelve enseguida (ADR 0031): hay que esperar en tiempo real a que esa
				// confirme. Los 50 ms acotan cuánto avanza el reloj falso mientras tanto,
				// para no vencer los cobros; el tope son 30 s reales.
				confirmada := false
				for range 600 {
					var estado string
					if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT estado FROM venta WHERE id = ?", v.ID).Scan(&estado); err != nil {
						anotar(err)
						return
					}
					if confirmada = estado == "Confirmada"; confirmada {
						break
					}
					e.reloj.Avanzar(pasoPoller)
					if err := e.pos.SeguirCobrosQR(t.Context()); err != nil {
						anotar(err)
					}
					time.Sleep(50 * time.Millisecond)
				}
				if !confirmada {
					anotar(fmt.Errorf("la venta %d no se confirmó", v.ID))
					return
				}
			}
		}()
	}
	wg.Wait()
	if busy != 0 {
		t.Errorf("SQLITE_BUSY/LOCKED = %d; quiero 0", busy)
	}
	for _, err := range otros {
		t.Errorf("error en la serie concurrente: %v", err)
	}
	e.unicidad(cajas * porCaja)
	t.Logf("SQLITE_BUSY medidos: %d (cobros: %d)", busy, cajas*porCaja)
}
