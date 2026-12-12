// RF-10 RN-01 RN-04 RN-16 RN-23 CP-07 CP-35 CP-47 @PC-3 HU-08 (T-PC3-04, tanda 2): ManejadorFacturacion sobre el outbox
// REAL (reloj falso, ProcesarUno, sin esperas reales), SQLite temporal y ARCA falso (nunca se emite: solo se crea el
// comprobante PendienteCAE y se publica ComprobanteEmisionPedida). Importes en centavos ($13.000 = 1.300.000).
//
// Contrato fijado (stubs en fiscal/servicio/facturacion.go y fiscal/dominio/politica.go):
//
//	NuevoManejadorFacturacion(b, pol, pub, reloj).Registrar(o)  // VentaFacturacionPedida y CobroCCFacturacionPedida
//	VentaFacturacionPedida   {venta_id, politica, facturar_manual, cuit_factura}  (sin "politica": no factura, RN-01 viejo)
//	CobroCCFacturacionPedida {pago_id}   (monto = Σ imputacion_cc facturable = 1 del abono del pago)
//	Falta el PV de algún CUIT: se crean los demás y el evento sigue PENDIENTE (EsperaPuntoVentaFaltante) con Warn.
package servicio_test

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
)

const (
	cuitA = fiscaltest.CuitA
	cuitB = fiscaltest.CuitB
)

// fz es el entorno de facturación: CUIT A (PV 1) y B (PV 3) con certificado, y solo el manejador registrado.
type fz struct {
	*fiscaltest.Entorno
	o *outbox.Outbox
}

func nuevoFz(t *testing.T) *fz {
	t.Helper()
	e := fiscaltest.Nuevo(t)
	e.ConCertificado(cuitA)
	e.PuntoVenta(cuitA, 1)
	e.ConCertificado(cuitB)
	e.PuntoVenta(cuitB, 3)
	pol, err := dominio.NuevaPolitica("digitales")
	if err != nil {
		t.Fatalf(`NuevaPolitica("digitales"): %v`, err)
	}
	o := outbox.Nuevo(e.Base, e.Reloj, slog.Default())
	servicio.NuevoManejadorFacturacion(e.Base, pol, o, e.Reloj).Registrar(o)
	return &fz{Entorno: e, o: o}
}

func (f *fz) publicar(tipo string, payload map[string]any) int64 {
	f.T.Helper()
	var id int64
	err := f.Base.EnTransaccion(f.Ctx, func(tx db.Ejecutor) (err error) {
		id, err = f.o.Publicar(f.Ctx, tx, tipo, payload)
		return err
	})
	if err != nil {
		f.T.Fatal(err)
	}
	return id
}

func (f *fz) pedirVenta(venta int64, extra map[string]any) int64 {
	f.T.Helper()
	p := map[string]any{"venta_id": venta, "politica": "digitales", "facturar_manual": false, "cuit_factura": ""}
	for k, v := range extra {
		p[k] = v
	}
	return f.publicar(servicio.EventoVentaFacturacionPedida, p)
}

func (f *fz) procesar() {
	f.T.Helper()
	if hubo, err := f.o.ProcesarUno(f.Ctx); err != nil || !hubo {
		f.T.Fatalf("ProcesarUno = (%v, %v); quiero (true, nil)", hubo, err)
	}
}

func (f *fz) nadaPendiente() {
	f.T.Helper()
	if hubo, err := f.o.ProcesarUno(f.Ctx); err != nil || hubo {
		f.T.Fatalf("ProcesarUno = (%v, %v); quiero (false, nil)", hubo, err)
	}
}

type cbte struct {
	ID          int64
	VentaID     sql.NullInt64
	PagoID      sql.NullInt64
	Cuit        string
	PV          int
	Tipo        int
	Monto       int64
	DocTipo     int
	DocNro      string
	Condicion   int
	Estado      string
	TieneNumero bool
}

func (f *fz) comprobantes() []cbte {
	f.T.Helper()
	filas, err := f.Base.Lector().QueryContext(f.Ctx, `SELECT id, venta_id, pago_id, cuit, punto_venta, tipo_cbte, monto_centavos,
		doc_tipo, doc_nro, condicion_iva_receptor, estado, numero IS NOT NULL FROM comprobante_fiscal ORDER BY id`)
	if err != nil {
		f.T.Fatal(err)
	}
	defer filas.Close()
	var out []cbte
	for filas.Next() {
		var c cbte
		if err := filas.Scan(&c.ID, &c.VentaID, &c.PagoID, &c.Cuit, &c.PV, &c.Tipo, &c.Monto, &c.DocTipo, &c.DocNro, &c.Condicion, &c.Estado, &c.TieneNumero); err != nil {
			f.T.Fatal(err)
		}
		out = append(out, c)
	}
	return out
}

// emisiones devuelve los comprobante_id de los ComprobanteEmisionPedida publicados, en orden.
func (f *fz) emisiones() []int64 {
	f.T.Helper()
	filas, err := f.Base.Lector().QueryContext(f.Ctx, `SELECT payload_json FROM outbox WHERE evento = ? ORDER BY id`, servicio.EventoComprobanteEmisionPedida)
	if err != nil {
		f.T.Fatal(err)
	}
	defer filas.Close()
	var ids []int64
	for filas.Next() {
		var s string
		var p struct {
			ID int64 `json:"comprobante_id"`
		}
		if err := filas.Scan(&s); err != nil {
			f.T.Fatal(err)
		}
		if err := json.Unmarshal([]byte(s), &p); err != nil {
			f.T.Fatal(err)
		}
		ids = append(ids, p.ID)
	}
	return ids
}

// exigirEmisionPorFila: un ComprobanteEmisionPedida por comprobante creado y ninguno de más (misma transacción).
func (f *fz) exigirEmisionPorFila(cs []cbte) {
	f.T.Helper()
	em := f.emisiones()
	if len(em) != len(cs) {
		f.T.Fatalf("ComprobanteEmisionPedida = %v; quiero uno por cada comprobante (%d)", em, len(cs))
	}
	for i, c := range cs {
		if em[i] != c.ID {
			f.T.Errorf("emisión %d = comprobante %d; quiero %d", i, em[i], c.ID)
		}
	}
}

func (f *fz) estadoEvento(id int64) (estado, proximo string, intentos int) {
	f.T.Helper()
	if err := f.Base.Lector().QueryRowContext(f.Ctx, `SELECT estado, proximo_intento, intentos FROM outbox WHERE id = ?`, id).Scan(&estado, &proximo, &intentos); err != nil {
		f.T.Fatal(err)
	}
	return
}

func exigirCbte(t *testing.T, c cbte, venta, pago int64, cuit string, monto int64) {
	t.Helper()
	if !c.VentaID.Valid || c.VentaID.Int64 != venta {
		t.Errorf("venta_id = %v; quiero %d", c.VentaID, venta)
	}
	if pago == 0 && c.PagoID.Valid || pago != 0 && (!c.PagoID.Valid || c.PagoID.Int64 != pago) {
		t.Errorf("pago_id = %v; quiero %d (0 = NULL)", c.PagoID, pago)
	}
	if c.Cuit != cuit || c.Monto != monto || c.Tipo != 11 || c.Estado != "PendienteCAE" || c.TieneNumero {
		t.Errorf("comprobante %+v; quiero tipo 11, CUIT %s, monto %d, PendienteCAE sin número", c, cuit, monto)
	}
	if c.DocTipo != 99 || c.DocNro != "0" || c.Condicion != 5 {
		t.Errorf("receptor %d/%q/%d; quiero Consumidor Final 99/\"0\"/5 (CondicionIVAReceptorId)", c.DocTipo, c.DocNro, c.Condicion)
	}
}

// CP-07: $7.000 efectivo + $13.000 transferencia (CUIT B): una Factura C de $13.000, PV de B, y un pedido de emisión.
func TestFacturacion_CP07(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "EFECTIVO", Monto: 700_000},
		fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: cuitB})
	ev := f.pedirVenta(v.ID, nil)
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 {
		t.Fatalf("comprobantes = %+v; quiero 1 (el efectivo no se factura)", cs)
	}
	exigirCbte(t, cs[0], v.ID, v.Pagos[1], cuitB, 1_300_000)
	if cs[0].PV != 3 {
		t.Errorf("punto de venta = %d; quiero el de B (3)", cs[0].PV)
	}
	f.exigirEmisionPorFila(cs)
	if est, _, _ := f.estadoEvento(ev); est != "PROCESADO" {
		t.Errorf("evento %s; quiero PROCESADO", est)
	}
}

// CP-35: QR cuenta A $8.000 + tarjeta CUIT B $12.000: dos facturas, cada una con su CUIT, su pago y su monto ($20.000).
func TestFacturacion_CP35(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 800_000, Cuit: cuitA},
		fiscaltest.PagoFx{Medio: "TARJETA", Monto: 1_200_000, Cuit: cuitB})
	f.pedirVenta(v.ID, nil)
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 2 {
		t.Fatalf("comprobantes = %+v; quiero 2", cs)
	}
	exigirCbte(t, cs[0], v.ID, v.Pagos[0], cuitA, 800_000)
	exigirCbte(t, cs[1], v.ID, v.Pagos[1], cuitB, 1_200_000)
	if cs[0].Monto+cs[1].Monto != 2_000_000 {
		t.Errorf("suma = %d; quiero 2000000", cs[0].Monto+cs[1].Monto)
	}
	f.exigirEmisionPorFila(cs)
}

// RN-04: tarjeta en 3 cuotas: el pago guardado ya trae base $10.000 + recargo $1.000 (fixture) = 1.100.000; la factura por 1.100.000.
func TestFacturacion_TarjetaConRecargo_RN04(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TARJETA", Monto: 1_100_000, Cuit: cuitB})
	f.pedirVenta(v.ID, nil)
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 {
		t.Fatalf("comprobantes = %+v; quiero 1", cs)
	}
	exigirCbte(t, cs[0], v.ID, v.Pagos[0], cuitB, 1_100_000)
}

// HU-08 «Cobro QR en la cuenta del CUIT B»: una Factura C del CUIT B por el total, condición IVA del receptor 5.
func TestFacturacion_QRCuitB(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 2_000_000, Cuit: cuitB})
	f.pedirVenta(v.ID, nil)
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 {
		t.Fatalf("comprobantes = %+v; quiero 1", cs)
	}
	exigirCbte(t, cs[0], v.ID, v.Pagos[0], cuitB, 2_000_000)
	if cs[0].Condicion != 5 {
		t.Errorf("condicion_iva_receptor = %d; quiero 5", cs[0].Condicion)
	}
}

// Idempotencia del outbox (al menos una vez): el mismo evento 2 veces deja 1 fila por pago y 0 eventos nuevos;
// con la 1ª en Descartado (T-PC3-08) tampoco se recrea.
func TestFacturacion_Reentrega_Idempotente(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: cuitB})
	f.pedirVenta(v.ID, nil)
	f.procesar()
	f.pedirVenta(v.ID, nil)
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 {
		t.Fatalf("comprobantes tras 2 entregas = %+v; quiero 1", cs)
	}
	f.exigirEmisionPorFila(cs)

	f.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, cs[0].ID)
	f.SQL(`UPDATE comprobante_fiscal SET estado = 'Descartado' WHERE id = ?`, cs[0].ID)
	f.pedirVenta(v.ID, nil)
	f.procesar()
	if cs := f.comprobantes(); len(cs) != 1 || cs[0].Estado != "Descartado" {
		t.Fatalf("tras Descartado = %+v; quiero la misma fila, sin recrear", cs)
	}
	if em := f.emisiones(); len(em) != 1 {
		t.Fatalf("emisiones = %v; quiero 1 (no se pide otra)", em)
	}
}

// Eventos viejos: un VentaFacturacionPedida sin "politica" no factura (ni crea ni pide emisión) y se cierra.
func TestFacturacion_EventoViejoNoFactura(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 1_300_000, Cuit: cuitB})
	ev := f.publicar(servicio.EventoVentaFacturacionPedida, map[string]any{"venta_id": v.ID, "facturar_manual": false})
	f.procesar()
	if cs := f.comprobantes(); len(cs) != 0 {
		t.Fatalf("comprobantes = %+v; quiero 0 (evento sin política)", cs)
	}
	if em := f.emisiones(); len(em) != 0 {
		t.Fatalf("emisiones = %v; quiero 0", em)
	}
	if est, _, _ := f.estadoEvento(ev); est != "PROCESADO" {
		t.Errorf("evento %s; quiero PROCESADO (no se reintenta)", est)
	}
}

// Abono de cuenta corriente anterior a 0020: sin imputaciones facturables (lo facturable es 0) no hay comprobante.
func TestFacturacion_CobroCCAnteriorA0020SinComprobante(t *testing.T) {
	f := nuevoFz(t)
	pago := f.NuevoPagoCC(cuitB, 500_000)
	ev := f.publicar(servicio.EventoCobroCCFacturacionPedida, map[string]any{"pago_id": pago})
	f.procesar()
	if cs := f.comprobantes(); len(cs) != 0 {
		t.Fatalf("comprobantes = %+v; quiero 0", cs)
	}
	if est, _, _ := f.estadoEvento(ev); est != "PROCESADO" {
		t.Errorf("evento %s; quiero PROCESADO", est)
	}
}

// RN-01 con C: reentrega del evento con facturar_manual y efectivo $7.000: una fila C (pago_id NULL) y 0 eventos nuevos.
func TestFacturacion_Reentrega_C(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "EFECTIVO", Monto: 700_000})
	extra := map[string]any{"facturar_manual": true, "cuit_factura": cuitA}
	f.pedirVenta(v.ID, extra)
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 {
		t.Fatalf("comprobantes = %+v; quiero 1", cs)
	}
	exigirCbte(t, cs[0], v.ID, 0, cuitA, 700_000)
	if cs[0].PV != 1 {
		t.Errorf("punto de venta = %d; quiero el de A (1)", cs[0].PV)
	}
	f.pedirVenta(v.ID, extra)
	f.procesar()
	if cs := f.comprobantes(); len(cs) != 1 {
		t.Fatalf("tras reentrega = %+v; quiero 1", cs)
	}
	f.exigirEmisionPorFila(f.comprobantes())
}

// CP-47: cobro CC por QR Manual de $5.000 con imputaciones facturables 300.000 + 200.000: un comprobante de 500.000 con el
// CUIT de la cuenta (B), pago_id del abono, venta_id NULL. La reentrega no duplica ni cambia el monto.
func TestCobroCC_Reentrega(t *testing.T) {
	f := nuevoFz(t)
	pago := f.NuevoPagoCC(cuitB, 500_000)
	f.imputarCC(pago, 300_000, 1)
	f.imputarCC(pago, 200_000, 1)
	for range 2 {
		f.publicar(servicio.EventoCobroCCFacturacionPedida, map[string]any{"pago_id": pago})
		f.procesar()
	}
	cs := f.comprobantes()
	if len(cs) != 1 {
		t.Fatalf("comprobantes = %+v; quiero 1", cs)
	}
	c := cs[0]
	if c.VentaID.Valid || !c.PagoID.Valid || c.PagoID.Int64 != pago || c.Cuit != cuitB || c.Monto != 500_000 || c.Estado != "PendienteCAE" ||
		c.DocTipo != 99 || c.DocNro != "0" || c.Condicion != 5 {
		t.Errorf("comprobante %+v; quiero pago %d, venta NULL, CUIT B, 500000, 99/0/5", c, pago)
	}
	f.exigirEmisionPorFila(cs)
}

// imputarCC agrega un cargo del monto y lo imputa al abono del pago (facturable según el argumento).
func (f *fz) imputarCC(pago, monto int64, facturable int) {
	f.T.Helper()
	fecha := db.Fecha(f.Reloj.Ahora())
	f.SQL(`INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		SELECT cliente_id, turno_id, usuario_id, 'CARGO', ?, 0, ?, ? FROM movimiento_cc WHERE id = (SELECT movimiento_cc_id FROM pago WHERE id = ?)`,
		monto, fecha, fecha, pago)
	f.SQL(`INSERT INTO imputacion_cc (abono_movimiento_id, cargo_movimiento_id, monto_centavos, facturable, created_at)
		VALUES ((SELECT movimiento_cc_id FROM pago WHERE id = ?), (SELECT MAX(id) FROM movimiento_cc WHERE tipo = 'CARGO'), ?, ?, ?)`,
		pago, monto, facturable, fecha)
}

// Decisión 6 (por comprobante, no todo o nada): CP-35 con CUIT A con PV y B sin PV: se crea el de A, no el de B; el evento
// espera 5 min con un Warn sin secretos; con el PV cargado, la reentrega crea solo el de B (A no se duplica).
func TestFacturacion_PVParcial_CreaPorComprobante(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 800_000, Cuit: cuitA},
		fiscaltest.PagoFx{Medio: "TARJETA", Monto: 1_200_000, Cuit: cuitB})
	f.SinPuntoVenta(cuitB)
	ev := f.pedirVenta(v.ID, nil)
	inicio := f.Reloj.Ahora()
	f.procesar()

	cs := f.comprobantes()
	if len(cs) != 1 {
		t.Fatalf("comprobantes = %+v; quiero solo el de A", cs)
	}
	exigirCbte(t, cs[0], v.ID, v.Pagos[0], cuitA, 800_000)
	est, proximo, intentos := f.estadoEvento(ev)
	if est != "PENDIENTE" || proximo != db.Fecha(inicio.Add(servicio.EsperaPuntoVentaFaltante)) || intentos != 0 {
		t.Errorf("evento (%s, %s, %d); quiero PENDIENTE con próximo en +5 min e intentos 0", est, proximo, intentos)
	}
	if !strings.Contains(f.Logs.String(), `"level":"WARN"`) {
		t.Errorf("falta el Warn por el punto de venta faltante; logs: %s", f.Logs)
	}
	for _, malo := range []string{"PRIVATE KEY", "BEGIN CERTIFICATE", "token"} {
		if strings.Contains(f.Logs.String(), malo) {
			t.Errorf("el log lleva %q", malo)
		}
	}

	f.PuntoVenta(cuitB, 3)
	f.nadaPendiente() // todavía no venció la espera
	f.Reloj.Avanzar(servicio.EsperaPuntoVentaFaltante)
	f.procesar()
	cs = f.comprobantes()
	if len(cs) != 2 {
		t.Fatalf("tras cargar el PV = %+v; quiero 2", cs)
	}
	exigirCbte(t, cs[1], v.ID, v.Pagos[1], cuitB, 1_200_000)
	if est, _, _ := f.estadoEvento(ev); est != "PROCESADO" {
		t.Errorf("evento %s; quiero PROCESADO", est)
	}
	f.exigirEmisionPorFila(cs)
}

// ADR 0039 p. 7 y 11: con punto de venta y sin certificado se crea PendienteCAE y espera al Emisor.
func TestFacturacion_SinCertCrea(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(cuitB, true) // sin certificado
	e.PuntoVenta(cuitB, 3)
	pol, err := dominio.NuevaPolitica("digitales")
	if err != nil {
		t.Fatal(err)
	}
	o := outbox.Nuevo(e.Base, e.Reloj, slog.Default())
	servicio.NuevoManejadorFacturacion(e.Base, pol, o, e.Reloj).Registrar(o)
	f := &fz{Entorno: e, o: o}
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: cuitB})
	f.pedirVenta(v.ID, nil)
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 {
		t.Fatalf("comprobantes = %+v; quiero 1 aunque no haya certificado", cs)
	}
	exigirCbte(t, cs[0], v.ID, v.Pagos[0], cuitB, 1_300_000)
}

// Limitación documentada (ADR 0040): fiado con C y el CUIT elegido (A) pierde el PV entre el cobro y el evento: el
// comprobante C no se crea, el evento espera y NO se reasigna al CUIT B (aunque tenga PV).
func TestFacturacion_FiadoC_CuitPierdePV(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "FIADO", Monto: 500_000})
	f.SinPuntoVenta(cuitA)
	ev := f.pedirVenta(v.ID, map[string]any{"facturar_manual": true, "cuit_factura": cuitA})
	inicio := f.Reloj.Ahora()
	f.procesar()
	if cs := f.comprobantes(); len(cs) != 0 {
		t.Fatalf("comprobantes = %+v; quiero 0 (no se reasigna a otro CUIT)", cs)
	}
	est, proximo, intentos := f.estadoEvento(ev)
	if est != "PENDIENTE" || proximo != db.Fecha(inicio.Add(servicio.EsperaPuntoVentaFaltante)) || intentos != 0 {
		t.Errorf("evento (%s, %s, %d); quiero PENDIENTE esperando el PV (+5 min, intentos 0)", est, proximo, intentos)
	}
}

// RN-23.3 (defensa para T-PC3-11): un pago vinculado a un cobro recibido que ya tiene comprobante no se factura de nuevo.
func TestFacturacion_CobroRecibidoYaFacturado(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: cuitB})
	f.CobroRecibidoFacturado(v.Pagos[0], cuitB)
	antes := len(f.comprobantes())
	ev := f.pedirVenta(v.ID, nil)
	f.procesar()
	if est, _, _ := f.estadoEvento(ev); est != "PROCESADO" {
		t.Errorf("evento %s; quiero PROCESADO (nada que crear, sin reintento)", est)
	}
	if cs := f.comprobantes(); len(cs) != antes {
		t.Fatalf("comprobantes = %+v; quiero los %d que ya había (el pago ya está facturado)", cs, antes)
	}
	if em := f.emisiones(); len(em) != 0 {
		t.Fatalf("emisiones = %v; quiero 0", em)
	}
}

// Ronda 1 F4 (pagos, decisión 8): descartar la factura de un cobro recibido y reprocesar el evento no crea otra factura.
func TestFacturacion_CobroRecibidoDescartadoNoSeRefactura(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: cuitB})
	f.CobroRecibidoFacturado(v.Pagos[0], cuitB)
	f.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE cobro_recibido_id IS NOT NULL`)
	f.SQL(`UPDATE comprobante_fiscal SET estado = 'Descartado' WHERE cobro_recibido_id IS NOT NULL`)
	antes := len(f.comprobantes())
	f.pedirVenta(v.ID, nil)
	f.procesar()
	if cs := f.comprobantes(); len(cs) != antes {
		t.Fatalf("comprobantes = %+v; quiero los %d que ya había (descartado no se refactura)", cs, antes)
	}
	if em := f.emisiones(); len(em) != 0 {
		t.Fatalf("emisiones = %v; quiero 0", em)
	}
}
