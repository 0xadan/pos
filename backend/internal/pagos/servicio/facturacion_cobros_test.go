// RF-81 RN-21 RN-23 RN-23.2 RN-23.3 RN-23.5 CP-48 CP-49 CP-50 @PC-3 HU-08 (T-PC3-11, tanda 1): servicio de facturación de
// cobros recibidos (activar/pausar/reanudar con PIN, facturar a mano, «No es venta», volver a revisar) y el poller que publica
// el evento. Mismo entorno que cobros_recibidos_test.go (SQLite temporal, MP falso, reloj falso).
//
// Símbolos nuevos (pagos/servicio y pagos/dominio):
//
//	type PublicadorEventos interface { Publicar(ctx, tx db.Ejecutor, tipo string, payload any) (int64, error) }  // lo cumple *outbox.Outbox
//	(*Servicio).ConFacturacionCobros(pub PublicadorEventos, tope func(ctx, q db.Ejecutor) (dinero.Centavos, error), exige dominio.ReglaTope) *Servicio
//	const EventoCobroRecibidoFacturacionPedida = "CobroRecibidoFacturacionPedida"   // payload {cobro_recibido_id, manual, tope_centavos}
//	(*Servicio).ConfigurarFacturacionCobros(ctx, cuentaID int64, activo bool, rubroID int64, pin registro.Secreto) (dominio.CuentaCobro, bool, error)
//	(*Servicio).FacturarCobroAMano(ctx, cobroID int64) error   // sin PIN; audita; publica manual=true
//	(*Servicio).MarcarNoEsVenta(ctx, cobroID int64, pin) (dominio.CobroRecibido, error) // PIN solo si hace esperar a un pago
//	(*Servicio).VolverARevisarCobro(ctx, cobroID int64) (dominio.CobroRecibido, error) // sin PIN; audita
//	const AccionFacturacionCobrosCambiada = "FACTURACION_COBROS_CAMBIADA", AccionCobroFacturadoManual = "COBRO_FACTURADO_MANUAL",
//	      AccionCobroNoEsVenta = "COBRO_NO_ES_VENTA"   // todas en servicio.Acciones()
//	dominio.CuentaCobro suma FacturarAutomatico bool, FacturarDesde *time.Time, RubroID *int64
//	errores: dominio.ErrCobroVinculado, ErrCobroSinRubro, ErrRubroNoHabilitado, ErrCobroEstado (todos *dominio.Error datos_invalidos)
package servicio_test

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	fiscaldominio "pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

type eventoPub struct {
	tipo string
	p    struct {
		CobroID      int64  `json:"cobro_recibido_id"`
		Manual       bool   `json:"manual"`
		TopeCentavos *int64 `json:"tope_centavos"`
	}
}

type pubEspia struct {
	mu      sync.Mutex
	eventos []eventoPub
}

func (p *pubEspia) Publicar(_ context.Context, _ db.Ejecutor, tipo string, payload any) (int64, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return 0, err
	}
	e := eventoPub{tipo: tipo}
	if err := json.Unmarshal(raw, &e.p); err != nil {
		return 0, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.eventos = append(p.eventos, e)
	return int64(len(p.eventos)), nil
}

func (p *pubEspia) lista() []eventoPub {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]eventoPub(nil), p.eventos...)
}

const topeFx = 500_000

func (e *entornoCobros) conFacturacion() *pubEspia {
	e.t.Helper()
	pub := &pubEspia{}
	e.sql(`UPDATE cuenta_cobro SET ver_cobros = 1 WHERE id = ?`, e.cuentaMP) // «Facturarlos solos» lo exige
	e.svc.ConFacturacionCobros(pub, func(context.Context, db.Ejecutor) (dinero.Centavos, error) { return topeFx, nil }, fiscaldominio.ExigeIdentificacion)
	return pub
}

// cerrarCaja pide las facturas que pediría el Cierre Z (ADR 0114).
func (e *entornoCobros) cerrarCaja() {
	e.t.Helper()
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		_, err := e.svc.PedirFacturasDelCierre(e.ctx, tx, nil)
		return err
	}); err != nil {
		e.t.Fatal(err)
	}
}

func (e *entornoCobros) auditorias(accion string) int {
	e.t.Helper()
	return e.n(`SELECT count(*) FROM log_auditoria WHERE accion = ?`, accion)
}

// cobroEn inserta un cobro en la cuenta MP con el estado dado y devuelve su id.
func (e *entornoCobros) cobroEn(estado dominio.EstadoCobroRecibido, tipo dominio.TipoCobroRecibido, op string, monto int64, fecha time.Time) int64 {
	e.t.Helper()
	var id int64
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		c, _, err := e.repo.InsertarCobroRecibido(e.ctx, tx, dominio.CobroRecibido{CuentaCobroID: e.cuentaMP, IDExterno: "mp:" + op, OperacionID: op,
			Monto: dinero.Centavos(monto), FechaPago: fecha, Tipo: tipo, Estado: estado, CreatedAt: e.reloj.Ahora()})
		id = c.ID
		return err
	}); err != nil {
		e.t.Fatal(err)
	}
	// El cobro figura acreditado en Mercado Pago: «Facturar» a mano lo consulta antes (B-007, ADR 0114).
	if n, err := strconv.ParseInt(op, 10, 64); err == nil {
		e.mpPagos.mu.Lock()
		e.mpPagos.pagos = append(e.mpPagos.pagos, ingresoCVU(n, monto, fecha))
		e.mpPagos.mu.Unlock()
	}
	return id
}

func (e *entornoCobros) estadoCobro(id int64) string {
	e.t.Helper()
	var s string
	if err := e.base.Lector().QueryRowContext(e.ctx, `SELECT estado FROM cobro_recibido WHERE id = ?`, id).Scan(&s); err != nil {
		e.t.Fatal(err)
	}
	return s
}

func (e *entornoCobros) activarFacturacion() {
	e.t.Helper()
	if _, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, true, 1, pin); err != nil {
		e.t.Fatal(err)
	}
}

func esError(err error, quiero *dominio.Error) bool { return errors.Is(err, quiero) }

// RF-81 RN-21 RN-23.2 RN-23.5: activar y pausar piden PIN y auditan; activar fija facturar_desde = ahora y exige rubro
// habilitado en CUIT_RUBRO; reanudar lo vuelve a fijar (no retroactivo); sin cambios no pide PIN ni audita.
func TestActivarPausarPIN_RF81(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.conFacturacion()
	if _, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.manualID, true, 1, pin); !errors.Is(err, dominio.ErrCuentaSinMP) {
		t.Errorf("cuenta manual = %v; quiero ErrCuentaSinMP", err)
	}
	if _, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, true, 1, "0000"); err == nil {
		t.Fatal("PIN incorrecto debía fallar")
	}
	if _, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, true, 1, ""); err == nil {
		t.Fatal("sin PIN debía fallar")
	}
	if _, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, true, 0, pin); err == nil {
		t.Error("activar sin rubro debía fallar")
	}
	if n := e.n(`SELECT facturar_automatico FROM cuenta_cobro WHERE id = ?`, e.cuentaMP); n != 0 || e.auditorias(servicio.AccionFacturacionCobrosCambiada) != 0 {
		t.Fatalf("los intentos fallidos no cambian ni auditan (facturar_automatico=%d)", n)
	}

	t0 := e.reloj.Ahora()
	cta, sinCambios, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, true, 1, pin)
	if err != nil || sinCambios || !cta.FacturarAutomatico || cta.FacturarDesde == nil || !cta.FacturarDesde.Equal(t0) || cta.RubroID == nil || *cta.RubroID != 1 {
		t.Fatalf("activar = (%+v, %v, %v); quiero activa desde %s con rubro 1", cta, sinCambios, err, t0)
	}
	if cta2, sc, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, true, 1, ""); err != nil || !sc || !cta2.FacturarAutomatico {
		t.Errorf("sin cambios = (%+v, %v, %v); quiero sin_cambios sin PIN", cta2, sc, err)
	}
	if cta3, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, false, 1, pin); err != nil || cta3.FacturarAutomatico {
		t.Fatalf("pausar = (%+v, %v)", cta3, err)
	}
	e.reloj.Avanzar(3 * time.Hour)
	cta4, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, true, 1, pin)
	if err != nil || cta4.FacturarDesde == nil || !cta4.FacturarDesde.Equal(t0.Add(3*time.Hour)) {
		t.Fatalf("reanudar = (%+v, %v); quiero facturar_desde = ahora (no retroactivo)", cta4, err)
	}
	if n := e.auditorias(servicio.AccionFacturacionCobrosCambiada); n != 3 {
		t.Errorf("auditorías FACTURACION_COBROS_CAMBIADA = %d; quiero 3 (activar, pausar, reanudar)", n)
	}
}

// RN-23.5 (hueco 6): si el CUIT tiene filas en CUIT_RUBRO y el rubro elegido no está, no se activa.
func TestActivarRubroDeshabilitadoBloquea(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.conFacturacion()
	e.sql(`INSERT INTO cuit_rubro (cuit, rubro_id, created_at) VALUES (?, 2, ?)`, cuit1, db.Fecha(e.reloj.Ahora()))
	if _, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, true, 1, pin); !esError(err, dominio.ErrRubroNoHabilitado) {
		t.Fatalf("rubro 1 con el CUIT habilitado solo para el 2 = %v; quiero ErrRubroNoHabilitado", err)
	}
	if _, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, true, 2, pin); err != nil {
		t.Errorf("rubro habilitado: %v", err)
	}
}

// CP-48 RN-23.2 RN-23.4 RF-81: el poller publica el evento en la misma pasada solo para un cobro nuevo, de tipo facturable,
// desde facturar_desde, de una cuenta activa; el tope viaja congelado; reconsultar no publica otra vez.
func TestPollerPublicaEventoSoloSiElegible(t *testing.T) {
	e := nuevoEntornoCobros(t)
	pub := e.conFacturacion()
	if _, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, true, pin); err != nil {
		t.Fatal(err)
	}
	// Apagada: el CVU no publica nada.
	e.mpPagos.pagos = []dominio.PagoMP{ingresoCVU(3001, 100_000, e.reloj.Ahora().Add(-time.Minute))}
	e.consultar()
	if n := len(pub.lista()); n != 0 {
		t.Fatalf("cuenta apagada: eventos = %d; quiero 0", n)
	}
	e.activarFacturacion()
	e.reloj.Avanzar(10 * time.Minute)
	desde := e.reloj.Ahora().Add(-5 * time.Minute) // facturar_desde = 15:00 (activación)
	pago := dominio.PagoMP{ID: 3002, Estado: "approved", Detalle: "accredited", TipoPago: "bank_transfer", MedioPago: "cvu",
		Operacion: "account_fund", Monto: 250_000, Creado: desde.Add(time.Minute), CollectorID: 100001}
	viejo := ingresoCVU(3003, 100_000, desde.Add(-time.Hour)) // anterior a facturar_desde (RN-23.2)
	otro := dominio.PagoMP{ID: 3004, Estado: "approved", Detalle: "accredited", TipoPago: "regular_payment", MedioPago: "account_money",
		Operacion: "regular_payment", Monto: 100_000, Creado: desde.Add(2 * time.Minute), CollectorID: 100001}
	e.mpPagos.pagos = []dominio.PagoMP{pago, viejo, otro}
	cobros := e.consultar()
	if n := len(pub.lista()); n != 0 {
		t.Fatalf("al llegar: eventos = %d; quiero 0 (sale al Cierre Z)", n)
	}
	e.cerrarCaja()
	ev := pub.lista()
	if len(ev) != 1 || ev[0].tipo != servicio.EventoCobroRecibidoFacturacionPedida || ev[0].p.CobroID != cobros["3002"].ID || ev[0].p.Manual ||
		ev[0].p.TopeCentavos == nil || *ev[0].p.TopeCentavos != topeFx {
		t.Fatalf("eventos = %+v; quiero uno solo para el cobro 3002, manual=false, tope %d congelado", ev, topeFx)
	}
	e.consultar() // misma lista: nada nuevo
	if n := len(pub.lista()); n != 1 {
		t.Errorf("tras reconsultar eventos = %d; quiero 1 (el cobro ya existía)", n)
	}
}

// RN-23.3 (Parada 1, punto 1): el emparejamiento manual corre antes que la evaluación automática: un cobro que calza con una
// transferencia pasada a mano queda vinculado/ARevisar y no publica evento.
func TestPollerManualAntesQueAutomatico(t *testing.T) {
	const monto = 350_000
	e := nuevoEntornoCobros(t)
	pub := e.conFacturacion()
	e.svc.ConVentanaVinculo(dominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute})
	if _, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, true, pin); err != nil {
		t.Fatal(err)
	}
	e.activarFacturacion()
	if _, err := e.base.Escritor().ExecContext(e.ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(10 * time.Minute)
	ahora := e.reloj.Ahora()
	e.pagoManual(1, 1, 41, monto, ahora.Add(-2*time.Minute))
	e.mpPagos.pagos = []dominio.PagoMP{ingresoCVU(3010, monto, ahora.Add(-90*time.Second))}
	c := e.consultar()["3010"]
	if c.Estado != dominio.CobroRecibidoARevisar || c.PagoID == nil || *c.PagoID != 1 {
		t.Fatalf("cobro = %+v; quiero ARevisar vinculado al pago 1", c)
	}
	if n := len(pub.lista()); n != 0 {
		t.Errorf("eventos = %d; quiero 0 (vinculado: la venta ya lo factura)", n)
	}
}

// RF-81 RN-23.3: facturar a mano rechaza el cobro vinculado, no audita ni publica; «No es venta» sí se permite.
func TestFacturarAManoVinculadoRechazado(t *testing.T) {
	e := nuevoEntornoCobros(t)
	pub := e.conFacturacion()
	e.activarFacturacion()
	if _, err := e.base.Escritor().ExecContext(e.ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
	e.pagoManual(1, 1, 41, 100_000, time.Time{})
	c := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "4001", 100_000, e.reloj.Ahora())
	e.sql(`UPDATE cobro_recibido SET pago_id = 1 WHERE id = ?`, c)
	if err := e.svc.FacturarCobroAMano(e.ctx, c, false, pin); !esError(err, dominio.ErrCobroVinculado) {
		t.Fatalf("FacturarCobroAMano vinculado = %v; quiero ErrCobroVinculado", err)
	}
	if n := len(pub.lista()); n != 0 || e.auditorias(servicio.AccionCobroFacturadoManual) != 0 {
		t.Errorf("eventos %d, auditorías %d; quiero 0 y 0", n, e.auditorias(servicio.AccionCobroFacturadoManual))
	}
	if got, err := e.svc.MarcarNoEsVenta(e.ctx, c, ""); err != nil || got.Estado != dominio.CobroRecibidoNoEsVenta {
		t.Errorf("MarcarNoEsVenta sobre un vinculado = (%+v, %v); quiero NoEsVenta (ADR 0035)", got, err)
	}
}

// Parada 1 punto 3 (hueco 13): facturar a mano exige el rubro de la cuenta (sin rubro o deshabilitado bloquea); con rubro
// publica manual=true y audita COBRO_FACTURADO_MANUAL sin PIN; no toma NoEsVenta ni AFacturar.
func TestFacturarAManoExigeRubro(t *testing.T) {
	e := nuevoEntornoCobros(t)
	pub := e.conFacturacion()
	c := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroOtroIngreso, "4101", 80_000, e.reloj.Ahora())
	if err := e.svc.FacturarCobroAMano(e.ctx, c, false, pin); !esError(err, dominio.ErrCobroSinRubro) {
		t.Fatalf("sin rubro = %v; quiero ErrCobroSinRubro", err)
	}
	e.activarFacturacion() // fija el rubro 1
	if _, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, false, 1, pin); err != nil {
		t.Fatal(err) // pausada: a mano igual se puede
	}
	e.sql(`INSERT INTO cuit_rubro (cuit, rubro_id, created_at) VALUES (?, 2, ?)`, cuit1, db.Fecha(e.reloj.Ahora()))
	if err := e.svc.FacturarCobroAMano(e.ctx, c, false, pin); !esError(err, dominio.ErrRubroNoHabilitado) {
		t.Fatalf("rubro deshabilitado = %v; quiero ErrRubroNoHabilitado", err)
	}
	e.sql(`INSERT INTO cuit_rubro (cuit, rubro_id, created_at) VALUES (?, 1, ?)`, cuit1, db.Fecha(e.reloj.Ahora()))
	if err := e.svc.FacturarCobroAMano(e.ctx, c, false, pin); err != nil {
		t.Fatalf("a mano con rubro: %v", err)
	}
	ev := pub.lista()
	if len(ev) != 1 || ev[0].p.CobroID != c || !ev[0].p.Manual || ev[0].p.TopeCentavos == nil || *ev[0].p.TopeCentavos != topeFx {
		t.Errorf("eventos = %+v; quiero uno manual=true con el tope congelado", ev)
	}
	if n := e.auditorias(servicio.AccionCobroFacturadoManual); n != 1 {
		t.Errorf("auditorías COBRO_FACTURADO_MANUAL = %d; quiero 1", n)
	}
	for _, estado := range []dominio.EstadoCobroRecibido{dominio.CobroRecibidoNoEsVenta, dominio.CobroRecibidoAFacturar} {
		x := e.cobroEn(estado, dominio.TipoCobroTransferenciaCVU, "4102"+string(estado), 80_000, e.reloj.Ahora())
		if err := e.svc.FacturarCobroAMano(e.ctx, x, false, pin); !esError(err, dominio.ErrCobroEstado) {
			t.Errorf("a mano sobre %s = %v; quiero ErrCobroEstado", estado, err)
		}
	}
}

// RN-21 7.4: «No es venta» y «Volver a revisar» sin PIN, auditados; AFacturar no sale de su estado.
func TestNoEsVentaSinPINAudita(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.conFacturacion()
	c := e.cobroEn(dominio.CobroRecibidoRecibido, dominio.TipoCobroEnvioMP, "4201", 60_000, e.reloj.Ahora())
	got, err := e.svc.MarcarNoEsVenta(e.ctx, c, "")
	if err != nil || got.Estado != dominio.CobroRecibidoNoEsVenta || e.estadoCobro(c) != "NoEsVenta" {
		t.Fatalf("MarcarNoEsVenta = (%+v, %v)", got, err)
	}
	if n := e.auditorias(servicio.AccionCobroNoEsVenta); n != 1 {
		t.Errorf("auditorías COBRO_NO_ES_VENTA = %d; quiero 1", n)
	}
	if _, err := e.svc.MarcarNoEsVenta(e.ctx, c, ""); !errors.Is(err, dominio.ErrTransicionCobroRecibido) {
		t.Errorf("No es venta dos veces = %v; quiero ErrTransicionCobroRecibido", err)
	}
	got, err = e.svc.VolverARevisarCobro(e.ctx, c)
	if err != nil || got.Estado != dominio.CobroRecibidoARevisar {
		t.Fatalf("VolverARevisarCobro = (%+v, %v)", got, err)
	}
	if n := e.auditorias(servicio.AccionCobroNoEsVenta); n != 2 {
		t.Errorf("auditorías tras volver a revisar = %d; quiero 2", n)
	}
	af := e.cobroEn(dominio.CobroRecibidoAFacturar, dominio.TipoCobroTransferenciaCVU, "4202", 60_000, e.reloj.Ahora())
	if _, err := e.svc.MarcarNoEsVenta(e.ctx, af, ""); !errors.Is(err, dominio.ErrTransicionCobroRecibido) {
		t.Errorf("No es venta sobre AFacturar = %v; quiero ErrTransicionCobroRecibido (sin salida)", err)
	}
	if _, err := e.svc.MarcarNoEsVenta(e.ctx, 9999, ""); err == nil {
		t.Error("un cobro inexistente debería fallar")
	}
}

// CP-49 RN-23.3 (vuelta 2, 9′, precisión 1): una venta cuya transferencia coincide con un cobro ya AFacturar con comprobante lo
// vincula sin cambiar su estado (el trigger prohíbe AFacturar->ARevisar) y sin otro comprobante, por el camino manual...
func TestCP49_VinculoManualConservaAFacturar(t *testing.T) {
	const monto = 350_000
	e := nuevoEntornoCobros(t)
	e.svc.ConVentanaVinculo(dominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute})
	if _, err := e.base.Escritor().ExecContext(e.ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
	ahora := e.reloj.Ahora()
	e.pagoManual(1, 1, 41, monto, ahora.Add(-2*time.Minute))
	c := e.cobroEn(dominio.CobroRecibidoAFacturar, dominio.TipoCobroTransferenciaCVU, "5001", monto, ahora.Add(-90*time.Second))
	e.sql(`INSERT INTO comprobante_fiscal (cobro_recibido_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at) VALUES (?, ?, 1, 11, 99, '0', 5, ?, 'PendienteCAE', 0, ?, ?)`,
		c, cuit1, monto, db.Fecha(ahora), db.Fecha(ahora))
	var res dominio.ResultadoVinculo
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		var err error
		res, err = e.svc.VincularTransferenciaManual(e.ctx, tx, 1)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(res.Pares) != 1 || res.Pares[0] != (dominio.ParVinculo{PagoID: 1, CobroID: c}) {
		t.Fatalf("resultado = %+v; quiero el par (pago 1, cobro %d)", res, c)
	}
	if s := e.estadoCobro(c); s != "AFacturar" {
		t.Errorf("estado final = %s; quiero AFacturar (no baja a ARevisar)", s)
	}
	if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE id = ? AND pago_id = 1`, c); n != 1 {
		t.Error("el cobro no quedó con pago_id 1")
	}
	if id, nulo := e.idExternoDelPago(1); nulo || id != "mp:5001" {
		t.Errorf("pago.id_externo = %q; quiero mp:5001", id)
	}
	if n := e.n(`SELECT count(*) FROM comprobante_fiscal`); n != 1 {
		t.Errorf("comprobantes = %d; quiero 1 (el del cobro)", n)
	}
}

// ... y por el camino integrado (la venta ya se cobró con la transferencia de MP: AnotarCobroRecibidoIntegrado).
func TestCP49_VinculoIntegradoConservaAFacturar(t *testing.T) {
	e := nuevoEntornoCobros(t)
	if _, err := e.base.Escritor().ExecContext(e.ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
	e.pagoManual(2, 2, 42, 120_000, time.Time{})
	c := e.cobroEn(dominio.CobroRecibidoAFacturar, dominio.TipoCobroTransferenciaCVU, "5002", 120_000, e.reloj.Ahora())
	e.sql(`UPDATE pago SET id_externo = 'mp:5002' WHERE id = 2`)
	var anotado bool
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		var err error
		anotado, err = e.svc.AnotarCobroRecibidoIntegrado(e.ctx, tx, 2)
		return err
	}); err != nil || !anotado {
		t.Fatalf("AnotarCobroRecibidoIntegrado = %v, %v; quiero true", anotado, err)
	}
	if s := e.estadoCobro(c); s != "AFacturar" {
		t.Errorf("estado final = %s; quiero AFacturar", s)
	}
	if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE id = ? AND pago_id = 2`, c); n != 1 {
		t.Error("el cobro no quedó con pago_id 2")
	}
}
