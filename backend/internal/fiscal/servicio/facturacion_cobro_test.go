// RF-81 RN-23 RN-23.1 RN-23.2 RN-23.3 RN-23.4 RN-23.5 RN-16 CP-48 CP-49 CP-50 @PC-3 HU-08 (T-PC3-11, tanda 1): el manejador
// de CobroRecibidoFacturacionPedida sobre el outbox real, reloj falso, SQLite temporal y ARCA falso (nunca se emite).
//
// Contrato fijado (fiscal/servicio/facturacion.go, fiscal/dominio):
//
//	const EventoCobroRecibidoFacturacionPedida = "CobroRecibidoFacturacionPedida"; Registrar lo suma al outbox sin tope
//	payload {cobro_recibido_id, manual, tope_centavos}; tope_centavos ausente = ilegible = falla cerrado (ARevisar);
//	0 = sin tope; el worker verifica monto >= tope, 5 días desde fecha_pago, rubro en CUIT_RUBRO, pago_id nulo.
//	Crea comprobante tipo 11 (cobro_recibido_id, sin venta ni pago, 99/0/5, CUIT de la cuenta, PV del CUIT, PendienteCAE),
//	publica ComprobanteEmisionPedida y pasa el cobro a AFacturar, todo en la misma transacción que cierra el evento.
//	Cierres sin emitir: dominio.CierreOmitidoPausa (cuenta pausada) y dominio.CierreOmitidoCobro (no cumple / ya vinculado /
//	estado distinto de Recibido, etc.); el evento queda PROCESADO sin reintento. Un fallo de RN-23.4/rubro/tope pasa el
//	cobro Recibido a ARevisar. manual=true ignora pausa y facturar_desde pero no el vínculo, el tope, el rubro ni un
//	comprobante previo (incluido Descartado); toma Recibido y ARevisar, nunca NoEsVenta.
package servicio_test

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
)

const (
	topeCobroFx  = 2_000_000 // $20.000: por encima de montoCobroFx (la prueba original lo dejaba en $5.000 y mandaba a ARevisar el cobro de $13.000)
	montoCobroFx = 1_300_000
)

type fzc struct {
	*fz
	cuenta int64
	desde  time.Time
	n      int
}

// nuevoFzc arma la cuenta del CUIT B con la facturación automática activa desde ayer, rubro 1.
func nuevoFzc(t *testing.T) *fzc {
	t.Helper()
	f := &fzc{fz: nuevoFz(t)}
	f.cuenta = f.CuentaCobro(cuitB)
	f.desde = f.Reloj.Ahora().Add(-24 * time.Hour)
	f.activar(f.desde)
	return f
}

func (f *fzc) activar(desde time.Time) {
	f.T.Helper()
	f.desde = desde
	f.SQL(`UPDATE cuenta_cobro SET facturar_automatico = 1, facturar_desde = ?, rubro_id = 1 WHERE id = ?`, db.Fecha(desde), f.cuenta)
}

func (f *fzc) pausar() {
	f.T.Helper()
	f.SQL(`UPDATE cuenta_cobro SET facturar_automatico = 0 WHERE id = ?`, f.cuenta)
}

func (f *fzc) cobro(tipo, estado string, monto int64, pago time.Time) int64 {
	f.T.Helper()
	f.n++
	f.SQL(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, f.cuenta, fmt.Sprintf("mp:%d", 5000+f.n), monto, db.Fecha(pago), tipo, estado, db.Fecha(f.Reloj.Ahora()))
	var id int64
	if err := f.Base.Lector().QueryRowContext(f.T.Context(), `SELECT max(id) FROM cobro_recibido`).Scan(&id); err != nil {
		f.T.Fatal(err)
	}
	return id
}

func (f *fzc) cvu(monto int64) int64 {
	return f.cobro("TRANSFERENCIA_CVU", "Recibido", monto, f.Reloj.Ahora().Add(-time.Hour))
}

func (f *fzc) pedirCobro(cobro int64, manual bool, tope any) int64 {
	f.T.Helper()
	p := map[string]any{"cobro_recibido_id": cobro, "manual": manual}
	if tope != nil {
		p["tope_centavos"] = tope
	}
	return f.publicar(servicio.EventoCobroRecibidoFacturacionPedida, p)
}

func (f *fzc) estadoCobro(id int64) string {
	f.T.Helper()
	var s string
	if err := f.Base.Lector().QueryRowContext(f.T.Context(), `SELECT estado FROM cobro_recibido WHERE id = ?`, id).Scan(&s); err != nil {
		f.T.Fatal(err)
	}
	return s
}

func (f *fzc) nCbtes(cobro int64) int {
	return f.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE cobro_recibido_id = ? AND tipo_cbte = 11`, cobro)
}

func (f *fzc) cierre(ev int64) string {
	f.T.Helper()
	var s *string
	if err := f.Base.Lector().QueryRowContext(f.T.Context(), `SELECT ultimo_error FROM outbox WHERE id = ?`, ev).Scan(&s); err != nil {
		f.T.Fatal(err)
	}
	if s == nil {
		return ""
	}
	return *s
}

// exigirNoFactura procesa el evento y exige PROCESADO sin comprobante ni emisión y el cobro en el estado dado.
func (f *fzc) exigirNoFactura(ev, cobro int64, estadoFinal string) {
	f.T.Helper()
	f.procesar()
	if est, _, _ := f.estadoEvento(ev); est != "PROCESADO" {
		f.T.Errorf("evento %s; quiero PROCESADO (se cierra sin reintento)", est)
	}
	if n := f.nCbtes(cobro); n != 0 {
		f.T.Errorf("comprobantes del cobro = %d; quiero 0", n)
	}
	if em := f.emisiones(); len(em) != 0 {
		f.T.Errorf("emisiones = %v; quiero 0", em)
	}
	if s := f.estadoCobro(cobro); s != estadoFinal {
		f.T.Errorf("estado del cobro = %s; quiero %s", s, estadoFinal)
	}
}

// CP-48 RN-23.3 RF-81: tres consultas del poller (tres eventos) y la re-entrega = una sola Factura C a Consumidor Final.
func TestAutomaticoUnaFactura_CP48(t *testing.T) {
	f := nuevoFzc(t)
	c := f.cvu(montoCobroFx)
	for range 3 {
		f.pedirCobro(c, false, topeCobroFx)
		f.procesar()
	}
	var cuit string
	var pv, tipo, doc, cond int
	var monto int64
	var venta, pago *int64
	var estado, nro string
	if err := f.Base.Lector().QueryRowContext(f.T.Context(), `SELECT venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
		condicion_iva_receptor, monto_centavos, estado FROM comprobante_fiscal WHERE cobro_recibido_id = ?`, c).
		Scan(&venta, &pago, &cuit, &pv, &tipo, &doc, &nro, &cond, &monto, &estado); err != nil {
		t.Fatal(err)
	}
	if venta != nil || pago != nil || cuit != cuitB || pv != 3 || tipo != 11 || doc != 99 || nro != "0" || cond != 5 ||
		monto != montoCobroFx || estado != "PendienteCAE" {
		t.Errorf("comprobante = (%v %v %s %d %d %d %s %d %d %s); quiero C a CF 99/0/5 del CUIT B, PV 3, $13.000 PendienteCAE sin venta ni pago",
			venta, pago, cuit, pv, tipo, doc, nro, cond, monto, estado)
	}
	if n := f.nCbtes(c); n != 1 {
		t.Fatalf("comprobantes del cobro = %d; quiero 1", n)
	}
	if s := f.estadoCobro(c); s != "AFacturar" {
		t.Errorf("estado del cobro = %s; quiero AFacturar", s)
	}
	f.exigirEmisionPorFila(f.comprobantes())
}

// CP-50 RF-81: cuenta en pausa = nada sale, el evento ya encolado se cierra y el cobro queda Recibido (facturable a mano).
func TestCuentaPausadaNoFactura_CP50(t *testing.T) {
	f := nuevoFzc(t)
	c := f.cvu(montoCobroFx)
	ev := f.pedirCobro(c, false, topeCobroFx)
	f.pausar()
	f.exigirNoFactura(ev, c, "Recibido")
	if got := f.cierre(ev); got != dominio.CierreOmitidoPausa {
		t.Errorf("cierre = %q; quiero %q", got, dominio.CierreOmitidoPausa)
	}
}

// CP-50 RN-23.1: un ingreso propio (OTRO_INGRESO, ARevisar) nunca se factura solo.
func TestOtroIngresoNoFactura_CP50(t *testing.T) {
	f := nuevoFzc(t)
	c := f.cobro("OTRO_INGRESO", "ARevisar", 100_000, f.Reloj.Ahora().Add(-time.Hour))
	ev := f.pedirCobro(c, false, topeCobroFx)
	f.exigirNoFactura(ev, c, "ARevisar")
}

// CP-50 RN-23.4 RN-09: monto >= tope va a ARevisar (no hay DNI); un centavo menos factura. tope 0 = sin tope.
func TestMontoDesdeTopeARevisar_CP50(t *testing.T) {
	f := nuevoFzc(t)
	igual := f.cvu(topeCobroFx)
	ev := f.pedirCobro(igual, false, topeCobroFx)
	f.exigirNoFactura(ev, igual, "ARevisar")

	debajo := f.cvu(topeCobroFx - 1)
	f.pedirCobro(debajo, false, topeCobroFx)
	f.procesar()
	if n := f.nCbtes(debajo); n != 1 {
		t.Errorf("monto = tope - 1: comprobantes = %d; quiero 1", n)
	}
	sinTope := f.cvu(90_000_000)
	f.pedirCobro(sinTope, false, 0)
	f.procesar()
	if n := f.nCbtes(sinTope); n != 1 {
		t.Errorf("tope 0 (apagado): comprobantes = %d; quiero 1", n)
	}
}

// Parada 1, hueco 13 punto 13: sin tope legible en el evento (o política ilegible) falla cerrado: ARevisar, no emite.
func TestTopeIlegibleFallaCerrado(t *testing.T) {
	f := nuevoFzc(t)
	c := f.cvu(100_000)
	ev := f.pedirCobro(c, false, nil)
	f.exigirNoFactura(ev, c, "ARevisar")
}

// RN-23.4 RN-19: más de 5 días desde fecha_pago va a ARevisar en el worker; justo 5 días factura.
func TestMasDe5DiasARevisar(t *testing.T) {
	f := nuevoFzc(t)
	f.activar(f.Reloj.Ahora().Add(-30 * 24 * time.Hour))
	viejo := f.cobro("TRANSFERENCIA_CVU", "Recibido", 100_000, f.Reloj.Ahora().Add(-5*24*time.Hour-time.Minute))
	ev := f.pedirCobro(viejo, false, topeCobroFx)
	f.exigirNoFactura(ev, viejo, "ARevisar")

	limite := f.cobro("TRANSFERENCIA_CVU", "Recibido", 100_000, f.Reloj.Ahora().Add(-5*24*time.Hour))
	f.pedirCobro(limite, false, topeCobroFx)
	f.procesar()
	if n := f.nCbtes(limite); n != 1 {
		t.Errorf("justo 5 días: comprobantes = %d; quiero 1", n)
	}
}

// RN-23.2: reanudar fija facturar_desde = ahora; lo de la pausa (y un evento viejo) no se factura al reanudar.
func TestReanudarNoRetroactivo(t *testing.T) {
	f := nuevoFzc(t)
	durantePausa := f.cvu(montoCobroFx) // pago hace 1 h
	ev := f.pedirCobro(durantePausa, false, topeCobroFx)
	f.pausar()
	f.Reloj.Avanzar(2 * time.Hour)
	f.activar(f.Reloj.Ahora()) // reanuda
	f.exigirNoFactura(ev, durantePausa, "Recibido")

	nuevo := f.cobro("TRANSFERENCIA_CVU", "Recibido", montoCobroFx, f.Reloj.Ahora().Add(time.Minute))
	f.pedirCobro(nuevo, false, topeCobroFx)
	f.procesar()
	if n := f.nCbtes(nuevo); n != 1 {
		t.Errorf("cobro posterior a la reanudación: comprobantes = %d; quiero 1", n)
	}
}

// AD-1: un evento viejo solo actúa si el cobro sigue en Recibido: «No es venta» -> «Volver a revisar» no factura.
func TestEventoViejoNoFacturaUnCobroRevisado(t *testing.T) {
	f := nuevoFzc(t)
	c := f.cvu(montoCobroFx)
	ev := f.pedirCobro(c, false, topeCobroFx)
	f.SQL(`UPDATE cobro_recibido SET estado = 'NoEsVenta' WHERE id = ?`, c)
	f.SQL(`UPDATE cobro_recibido SET estado = 'ARevisar' WHERE id = ?`, c)
	f.exigirNoFactura(ev, c, "ARevisar")
	if got := f.cierre(ev); got != dominio.CierreOmitidoCobro {
		t.Errorf("cierre = %q; quiero %q", got, dominio.CierreOmitidoCobro)
	}
}

// RN-23.3 (manual antes que automático) y ADR 0035: un cobro vinculado a una venta no se factura, ni solo ni a mano.
func TestVinculadoNoFacturaNiAManoNiSolo(t *testing.T) {
	f := nuevoFzc(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: montoCobroFx, Cuit: cuitB})
	c := f.cvu(montoCobroFx)
	f.SQL(`UPDATE cobro_recibido SET pago_id = ?, estado = 'ARevisar' WHERE id = ?`, v.Pagos[0], c)
	for _, manual := range []bool{false, true} {
		ev := f.pedirCobro(c, manual, topeCobroFx)
		f.exigirNoFactura(ev, c, "ARevisar")
	}
}

// RF-81: «Facturar a mano» ignora pausa y facturar_desde; toma ARevisar; no toma NoEsVenta; respeta tope y rubro.
func TestManual(t *testing.T) {
	f := nuevoFzc(t)
	f.pausar()
	otro := f.cobro("OTRO_INGRESO", "ARevisar", 100_000, f.Reloj.Ahora().Add(-48*time.Hour)) // antes de facturar_desde y pausada
	f.pedirCobro(otro, true, topeCobroFx)
	f.procesar()
	if n, s := f.nCbtes(otro), f.estadoCobro(otro); n != 1 || s != "AFacturar" {
		t.Errorf("a mano sobre ARevisar: %d comprobantes, estado %s; quiero 1 y AFacturar", n, s)
	}
	nada := f.cobro("TRANSFERENCIA_CVU", "NoEsVenta", 100_000, f.Reloj.Ahora().Add(-time.Hour))
	ev := f.pedirCobro(nada, true, topeCobroFx)
	emisiones := len(f.emisiones()) // la de «otro» sigue pendiente: exigirNoFactura la contaría
	f.procesar()
	if est, _, _ := f.estadoEvento(ev); est != "PROCESADO" || f.nCbtes(nada) != 0 || len(f.emisiones()) != emisiones || f.estadoCobro(nada) != "NoEsVenta" {
		t.Errorf("a mano sobre NoEsVenta: evento %s, %d comprobantes, estado %s; quiero PROCESADO, 0 y NoEsVenta", est, f.nCbtes(nada), f.estadoCobro(nada))
	}
}

func TestManualRespetaTope(t *testing.T) {
	f := nuevoFzc(t)
	c := f.cobro("OTRO_INGRESO", "ARevisar", topeCobroFx, f.Reloj.Ahora().Add(-time.Hour))
	ev := f.pedirCobro(c, true, topeCobroFx)
	f.exigirNoFactura(ev, c, "ARevisar")
}

// AD-4 RN-23.5: si el CUIT tiene filas en CUIT_RUBRO y el rubro de la cuenta no está, el worker lo manda a ARevisar.
func TestRubroNoHabilitadoARevisar(t *testing.T) {
	f := nuevoFzc(t)
	f.SQL(`INSERT INTO cuit_rubro (cuit, rubro_id, created_at) VALUES (?, 2, ?)`, cuitB, db.Fecha(f.Reloj.Ahora()))
	c := f.cvu(100_000)
	ev := f.pedirCobro(c, false, topeCobroFx)
	f.exigirNoFactura(ev, c, "ARevisar")
	// Con el rubro de la cuenta habilitado (y otro más) sí factura.
	f.SQL(`INSERT INTO cuit_rubro (cuit, rubro_id, created_at) VALUES (?, 1, ?)`, cuitB, db.Fecha(f.Reloj.Ahora()))
	d := f.cvu(100_000)
	f.pedirCobro(d, false, topeCobroFx)
	f.procesar()
	if n := f.nCbtes(d); n != 1 {
		t.Errorf("rubro habilitado: comprobantes = %d; quiero 1", n)
	}
}

// ADR 0045 (ronda 1): un comprobante Descartado de un cobro no se refactura, ni automático ni a mano.
func TestDescartadoNoSeRefactura(t *testing.T) {
	f := nuevoFzc(t)
	c := f.cvu(montoCobroFx)
	f.pedirCobro(c, false, topeCobroFx)
	f.procesar()
	f.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE cobro_recibido_id = ?`, c)
	f.SQL(`UPDATE comprobante_fiscal SET estado = 'Descartado' WHERE cobro_recibido_id = ?`, c)
	for _, manual := range []bool{false, true} {
		f.pedirCobro(c, manual, topeCobroFx)
		f.procesar()
		if n := f.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE cobro_recibido_id = ?`, c); n != 1 {
			t.Fatalf("manual=%v: comprobantes = %d; quiero 1 (descartado no se refactura)", manual, n)
		}
	}
	if s := f.estadoCobro(c); s != "AFacturar" {
		t.Errorf("estado = %s; AFacturar es final (se muestra «factura descartada»)", s)
	}
}

// Dec. 6 de T-PC3-04: CUIT sin punto de venta: no se crea, el evento espera y el cobro sigue Recibido.
func TestCobroSinPuntoVentaEspera(t *testing.T) {
	f := nuevoFzc(t)
	f.SinPuntoVenta(cuitB)
	c := f.cvu(100_000)
	ev := f.pedirCobro(c, false, topeCobroFx)
	f.procesar()
	if est, _, _ := f.estadoEvento(ev); est != "PENDIENTE" {
		t.Errorf("evento %s; quiero PENDIENTE esperando el PV", est)
	}
	if n, s := f.nCbtes(c), f.estadoCobro(c); n != 0 || s != "Recibido" {
		t.Errorf("%d comprobantes, estado %s; quiero 0 y Recibido", n, s)
	}
}

// CP-49 RN-23.3 AD-3: el poller factura el cobro mientras la caja lo vincula a una venta. 200 vueltas en dos goroutines:
// entre el comprobante del cobro y el del pago de la venta hay siempre exactamente uno, y el estado es coherente.
func TestCarreraPollerVsCaja_CP49(t *testing.T) {
	f := nuevoFzc(t)
	for i := range 200 {
		v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: montoCobroFx, Cuit: cuitB})
		c := f.cvu(montoCobroFx)
		f.pedirCobro(c, false, topeCobroFx)
		var wg sync.WaitGroup
		errs := make(chan error, 2)
		wg.Add(2)
		go func() {
			defer wg.Done()
			if _, err := f.o.ProcesarUno(f.Ctx); err != nil {
				errs <- err
			}
		}()
		go func() {
			defer wg.Done()
			errs <- f.Base.EnTransaccion(f.Ctx, func(tx db.Ejecutor) error {
				_, err := tx.ExecContext(f.Ctx, `UPDATE cobro_recibido SET pago_id = ? WHERE id = ? AND pago_id IS NULL`, v.Pagos[0], c)
				return err
			})
		}()
		wg.Wait()
		close(errs)
		for err := range errs {
			if err != nil {
				t.Fatalf("vuelta %d: %v", i, err)
			}
		}
		f.pedirVenta(v.ID, nil)
		f.procesar()
		if n := f.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 11 AND (cobro_recibido_id = ? OR pago_id = ?)`, c, v.Pagos[0]); n != 1 {
			t.Fatalf("vuelta %d: comprobantes del cobro o del pago = %d; quiero exactamente 1 (nunca dos facturas por el mismo ingreso)", i, n)
		}
		if s, n := f.estadoCobro(c), f.nCbtes(c); (n == 1) != (s == "AFacturar") {
			t.Fatalf("vuelta %d: estado %s con %d comprobantes del cobro; AFacturar solo con comprobante", i, s, n)
		}
	}
}

// RF-81, RN-04: el worker no factura un cobro recibido cuya transferencia ya cerró una venta (intento aprobado) o
// un cobro de cuenta corriente.
func TestFacturacionCobro_YaCobradoNoSeFactura(t *testing.T) {
	f := nuevoFzc(t)
	venta, cc := f.cvu(montoCobroFx), f.cvu(montoCobroFx)
	externo := func(id int64) string {
		var s string
		if err := f.Base.Lector().QueryRowContext(f.T.Context(), `SELECT id_externo FROM cobro_recibido WHERE id = ?`, id).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: montoCobroFx, Cuit: cuitB})
	ahora := db.Fecha(f.Reloj.Ahora())
	f.SQL(`INSERT INTO intento_cobro (venta_id, numero, medio, cuenta_cobro_id, monto_centavos, idempotency_key,
		external_reference, estado, respuesta_json, vence_en, imprimir, created_at)
		VALUES (?, 1, 'TRANSFERENCIA', ?, ?, 'k-ya', 'venta-ya-1', 'Aprobado', json_object('id_externo', ?), ?, 0, ?)`,
		v.ID, f.cuenta, montoCobroFx, externo(venta), ahora, ahora)
	f.SQL(`UPDATE pago SET id_externo = ? WHERE id = ?`, externo(cc), f.NuevoPagoCC(cuitB, montoCobroFx))
	for _, id := range []int64{venta, cc} {
		for _, manual := range []bool{false, true} {
			f.pedirCobro(id, manual, topeCobroFx)
			f.procesar()
		}
	}
	var n int
	if err := f.Base.Lector().QueryRowContext(f.T.Context(), `SELECT count(*) FROM comprobante_fiscal`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("comprobantes = %d, %v; quiero 0", n, err)
	}
}
