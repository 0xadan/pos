// CP-10 RN-19 RN-21 RN-10 RN-09 7.4 ADR-0039 ADR-0045 @PC-3 (T-PC3-08, tanda 2): contingencia fiscal con ARCA falso y reloj
// falso. Pendientes, Reenviar, Descartar, Destrabar y el cierre "omitido_receptor" de la facturación.
//
// API de servicio que fijan estas pruebas (fiscal/servicio; ver también el resumen del encargo):
//
//	(*Servicio).ConContingencia(e *Emisor, m *ManejadorFacturacion, pub PublicadorOutbox) *Servicio
//	(*Servicio).Pendientes(ctx) (Pendientes, error)                                  // sin PIN
//	(*Servicio).ReceptorCompleto(ctx, id int64, pin registro.Secreto) (dominio.Receptor, error)
//	(*Servicio).Reenviar(ctx, id int64, p PedidoReenvio) (ComprobanteVenta, error)   // PedidoReenvio{PIN, Receptor *dominio.Receptor}
//	(*Servicio).Descartar(ctx, id int64, p PedidoDescarte) (ComprobanteVenta, error) // PedidoDescarte{PIN, Motivo}
//	(*Servicio).Destrabar(ctx, id int64, p PedidoDestrabe) (ResultadoDestrabe, error) // PedidoDestrabe{PIN, Motivo, ConfirmarConflicto}
//	acciones de auditoría: AccionComprobanteReenviado, AccionComprobanteDescartado, AccionSerieDestrabada (en servicio.Acciones())
package servicio_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/fiscal/adaptadores/falso"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

const (
	pvFz         = 1 // punto de venta del CUIT A en nuevoFz
	pinMalo      = registro.Secreto("1111")
	dniMalo      = 11111111
	dniBueno     = 30123456
	textoRechazo = "El DocNro no es valido"
)

// ct: entorno de contingencia = fz (facturación con outbox real) + Emisor sobre un WSFE falso con espía.
type ct struct {
	*fz
	w   *falso.WSFE
	esp *espia
	emi *servicio.Emisor
	svc *servicio.Servicio
}

func nuevoCt(t *testing.T) *ct {
	t.Helper()
	f := nuevoFz(t)
	w := falso.NuevoWSFE()
	esp := &espia{WSFE: w, base: f.Base}
	emi := servicio.NuevoEmisor(f.Base, f.Repo, servicio.NuevoClienteWSFE(f.Base, f.Repo, f.TA, esp), f.Reloj)
	servicio.NuevoManejadorEmision(emi).Registrar(f.o)
	pol, err := dominio.NuevaPolitica("digitales")
	if err != nil {
		t.Fatal(err)
	}
	fact := servicio.NuevoManejadorFacturacion(f.Base, pol, f.o, f.Reloj)
	return &ct{fz: f, w: w, esp: esp, emi: emi, svc: f.Svc.ConContingencia(emi, fact, f.o)}
}

func (c *ct) nuevo(monto int64, dni int64) int64 {
	c.T.Helper()
	d := fiscaltest.DatosComprobante{Monto: 150000}
	if monto != 0 {
		d.Monto = dinero.Centavos(monto)
	}
	if dni != 0 {
		d.DocTipo, d.DocNro = 96, dni
	}
	return c.NuevoComprobante(cuitA, d)
}

// rechazado lleva un comprobante nuevo a RechazadaARCA (10015) y le deja un texto de ARCA con un documento adentro.
func (c *ct) rechazado(dni int64) int64 {
	c.T.Helper()
	id := c.nuevo(0, dni)
	c.w.Rechazar(10015)
	var rech *dominio.RechazoARCA
	if err := c.emi.Emitir(c.Ctx, id); !errors.As(err, &rech) {
		c.T.Fatalf("Emitir con rechazo = %v; quiero *RechazoARCA", err)
	}
	c.w.Rechazar(0)
	c.SQL(`UPDATE comprobante_fiscal SET response_xml = ? WHERE id = ?`,
		fmt.Sprintf(`<Errors><Err><Code>10015</Code><Msg>%s %d</Msg></Err></Errors>`, textoRechazo, dni), id)
	c.exigirEstado(id, "RechazadaARCA")
	return id
}

// incierto deja el comprobante PendienteCAE con número (reservado, enviado y sin respuesta; ARCA no lo tiene).
func (c *ct) incierto() int64 {
	c.T.Helper()
	id := c.nuevo(0, dniBueno)
	c.esp.guion = []paso{incierto}
	esperarError(c.T.(*testing.T), c.emi.Emitir(c.Ctx, id), dominio.ErrResultadoIncierto)
	return id
}

// perdido: ARCA lo emitió pero la respuesta se perdió (queda PendienteCAE con número).
func (c *ct) perdido() int64 {
	c.T.Helper()
	id := c.nuevo(0, dniBueno)
	c.w.PerderRespuestaVeces = 1
	esperarError(c.T.(*testing.T), c.emi.Emitir(c.Ctx, id), dominio.ErrResultadoIncierto)
	return id
}

type filaC struct {
	Estado string
	Numero *int64
	Fecha  *string
	DocNro string
	Cond   int
}

func (c *ct) fila(id int64) filaC {
	c.T.Helper()
	var f filaC
	if err := c.Base.Lector().QueryRowContext(c.Ctx, `SELECT estado, numero, fecha_cbte, doc_nro, condicion_iva_receptor
		FROM comprobante_fiscal WHERE id = ?`, id).Scan(&f.Estado, &f.Numero, &f.Fecha, &f.DocNro, &f.Cond); err != nil {
		c.T.Fatal(err)
	}
	return f
}

func (c *ct) exigirEstado(id int64, quiero string) {
	c.T.Helper()
	if got := c.fila(id).Estado; got != quiero {
		c.T.Fatalf("comprobante %d en %s; quiero %s", id, got, quiero)
	}
}

type audit struct {
	Autorizado *int64
	Detalle    map[string]any
	Crudo      string
}

func (c *ct) auditorias(accion string) []audit {
	c.T.Helper()
	filas, err := c.Base.Lector().QueryContext(c.Ctx, `SELECT autorizado_por, detalle_json FROM log_auditoria WHERE accion = ? ORDER BY id`, accion)
	if err != nil {
		c.T.Fatal(err)
	}
	defer filas.Close()
	var out []audit
	for filas.Next() {
		var a audit
		if err := filas.Scan(&a.Autorizado, &a.Crudo); err != nil {
			c.T.Fatal(err)
		}
		if err := json.Unmarshal([]byte(a.Crudo), &a.Detalle); err != nil {
			c.T.Fatal(err)
		}
		out = append(out, a)
	}
	return out
}

func (c *ct) sinAuditoria(accion string) {
	c.T.Helper()
	if n := len(c.auditorias(accion)); n != 0 {
		c.T.Errorf("%s auditada %d veces; quiero 0 (no cambió nada)", accion, n)
	}
}

func (c *ct) pendientes() servicio.Pendientes {
	c.T.Helper()
	p, err := c.svc.Pendientes(c.Ctx)
	if err != nil {
		c.T.Fatal(err)
	}
	return p
}

func buscar(p servicio.Pendientes, id int64) *servicio.PendienteComprobante {
	for i := range p.Comprobantes {
		if p.Comprobantes[i].ID == id {
			return &p.Comprobantes[i]
		}
	}
	return nil
}

func (c *ct) reenviar(id int64, r *dominio.Receptor) (servicio.ComprobanteVenta, error) {
	return c.svc.Reenviar(c.Ctx, id, servicio.PedidoReenvio{PIN: fiscaltest.PIN, Receptor: r})
}

func (c *ct) destrabar(id int64, confirmar bool) (servicio.ResultadoDestrabe, error) {
	return c.svc.Destrabar(c.Ctx, id, servicio.PedidoDestrabe{PIN: fiscaltest.PIN, Motivo: "Se trabó la serie", ConfirmarConflicto: confirmar})
}

func (c *ct) emisionesDe(id int64) int {
	n := 0
	for _, e := range c.emisiones() {
		if e == id {
			n++
		}
	}
	return n
}

func codigoDe(t *testing.T, err error) string {
	t.Helper()
	var de *dominio.Error
	if !errors.As(err, &de) {
		t.Fatalf("error = %v; quiero un *dominio.Error", err)
	}
	return de.Codigo
}

var recDNI = func(n int64) *dominio.Receptor {
	return &dominio.Receptor{DocTipo: 96, DocNro: fmt.Sprint(n), CondicionIVA: 5}
}

// ---------------------------------------------------------------------------------------------------------------
// Listado y alerta de 24 h

// CP-10 RN-19: ARCA no responde -> la venta queda confirmada y el comprobante PendienteCAE; a las 24 h salta la alerta.
func TestCP10_PendienteCAEAlerta24h(t *testing.T) {
	c := nuevoCt(t)
	id := c.incierto()
	c.SQL(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at)
		VALUES (?, ?, 'PENDIENTE', 1, ?, ?)`, servicio.EventoComprobanteEmisionPedida, fmt.Sprintf(`{"comprobante_id":%d}`, id),
		db.Fecha(c.Reloj.Ahora()), db.Fecha(c.Reloj.Ahora())) // el evento sigue abierto: la serie no está "trabada"
	if n := c.Contar(`SELECT count(*) FROM venta v JOIN comprobante_fiscal f ON f.venta_id = v.id WHERE f.id = ? AND v.estado = 'Confirmada'`, id); n != 1 {
		t.Fatal("la venta tiene que seguir Confirmada")
	}
	if p := c.pendientes(); p.Alertas != 0 || buscar(p, id) == nil || buscar(p, id).Alerta || buscar(p, id).Motivo != "EN_TRAMITE" {
		t.Fatalf("recién creado = %+v; quiero en trámite y sin alerta", p)
	}
	c.Reloj.Avanzar(24*time.Hour - time.Second)
	if p := c.pendientes(); p.Alertas != 0 || buscar(p, id).Alerta {
		t.Errorf("a las 23:59:59 no hay alerta: %+v", buscar(p, id))
	}
	c.Reloj.Avanzar(time.Second)
	p := c.pendientes()
	pc := buscar(p, id)
	if p.Alertas != 1 || pc == nil || !pc.Alerta || pc.Motivo != "MAS_DE_24H" || !slices.Contains(pc.Acciones, "destrabar") {
		t.Errorf("a las 24:00:00 = alertas %d, %+v; quiero alerta, MAS_DE_24H y la acción destrabar", p.Alertas, pc)
	}
}

// RN-19 decisión 7: el listado trae el documento enmascarado y el texto de ARCA sin el documento; rechazado = alerta.
func TestPendientesListado_ComprobantesRechazadoTrabadoVencido(t *testing.T) {
	c := nuevoCt(t)
	rech := c.rechazado(dniBueno)
	trabado := c.nuevo(0, 0) // PendienteCAE sin evento abierto
	vencido := c.incierto()
	c.Reloj.Avanzar(6 * 24 * time.Hour) // fecha 2026-12-11 + 5 = 12-16; hoy 12-17
	p := c.pendientes()
	r, tr, v := buscar(p, rech), buscar(p, trabado), buscar(p, vencido)
	if r == nil || tr == nil || v == nil {
		t.Fatalf("faltan comprobantes en %+v", p.Comprobantes)
	}
	if r.Motivo != "RECHAZADO" || !r.Alerta || r.Estado != "RechazadaARCA" || r.Receptor.DocNroEnmascarado != "*****456" ||
		r.Receptor.DocTipo != 96 || r.Receptor.CondicionIVA != 5 || !slices.Contains(r.Acciones, "reenviar") || !slices.Contains(r.Acciones, "descartar") {
		t.Errorf("rechazado = %+v", r)
	}
	if len(r.Rechazo) != 1 || r.Rechazo[0].Codigo != 10015 || !strings.Contains(r.Rechazo[0].Mensaje, textoRechazo) || strings.Contains(r.Rechazo[0].Mensaje, fmt.Sprint(dniBueno)) {
		t.Errorf("rechazo = %+v; quiero el código 10015 y el texto con el documento enmascarado", r.Rechazo)
	}
	if tr.Motivo != "SERIE_TRABADA" || !tr.Alerta || !slices.Contains(tr.Acciones, "destrabar") {
		t.Errorf("trabado = %+v", tr)
	}
	if v.Motivo != "VENCIDO" || !v.Alerta || v.LimiteFecha == nil || *v.LimiteFecha != "2026-12-16" || v.Numero == nil || *v.Numero != 1 {
		t.Errorf("vencido = %+v; quiero VENCIDO con límite 2026-12-16 y número 1", v)
	}
	if p.Alertas < 3 {
		t.Errorf("alertas = %d; quiero al menos 3", p.Alertas)
	}
	if s := fmt.Sprintf("%+v", p); strings.Contains(s, fmt.Sprint(dniBueno)) {
		t.Errorf("el listado expone el documento completo: %s", s)
	}
}

// Ronda 1 F4 (pagos): el código de un cierre viejo no se muestra si ya hay un evento abierto más nuevo para el comprobante.
func TestPendientesListado_CodigoViejoSeIgnoraConEventoAbierto(t *testing.T) {
	c := nuevoCt(t)
	id := c.incierto()
	f, f2 := db.Fecha(c.Reloj.Ahora()), db.Fecha(c.Reloj.Ahora().Add(time.Minute))
	c.SQL(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, ultimo_error, created_at, procesado_en)
		VALUES (?, ?, 'PROCESADO', 1, ?, 'CONFLICTO_CAE', ?, ?)`, servicio.EventoComprobanteEmisionPedida,
		fmt.Sprintf(`{"comprobante_id":%d}`, id), f, f, f)
	if pc := buscar(c.pendientes(), id); pc == nil || pc.Codigo == nil || *pc.Codigo != "CONFLICTO_CAE" {
		t.Fatalf("sin evento abierto = %+v; quiero el código CONFLICTO_CAE", pc)
	}
	c.Reloj.Avanzar(time.Minute)
	c.SQL(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at)
		VALUES (?, ?, 'PENDIENTE', 0, ?, ?)`, servicio.EventoComprobanteEmisionPedida, fmt.Sprintf(`{"comprobante_id":%d}`, id), f2, f2)
	if pc := buscar(c.pendientes(), id); pc == nil || pc.Codigo != nil {
		t.Errorf("con un evento abierto más nuevo = %+v; quiero sin código", pc)
	}
}

// Pendientes 2 y 4: eventos de facturación sin punto de venta, en ERROR y en espera; solo cuentan los abiertos.
func TestPendientesListado_Eventos(t *testing.T) {
	c := nuevoCt(t)
	c.SinPuntoVenta(cuitB)
	vSin := c.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 100_000, Cuit: cuitB})
	evSin := c.pedirVenta(vSin.ID, nil)
	c.procesar() // queda esperando con 0 intentos, como en la caja: se lista igual
	vErr := c.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 100_000, Cuit: cuitA})
	evErr := c.pedirVenta(vErr.ID, nil)
	c.SQL(`UPDATE outbox SET estado = 'ERROR', intentos = 5, ultimo_error = 'x' WHERE id = ?`, evErr)
	vEsp := c.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 100_000, Cuit: cuitA})
	evEsp := c.pedirVenta(vEsp.ID, nil)
	c.SQL(`UPDATE outbox SET intentos = 1, ultimo_error = 'arca_incierto' WHERE id = ?`, evEsp)
	c.pedirVenta(c.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 100_000, Cuit: cuitA}).ID, nil) // abierto sin intentos: no se lista

	p := c.pendientes()
	por := map[int64]servicio.PendienteEvento{}
	for _, e := range p.Eventos {
		por[e.ID] = e
	}
	if len(p.Eventos) != 3 {
		t.Fatalf("eventos = %+v; quiero 3 (sin sin-intentos)", p.Eventos)
	}
	if e := por[evSin]; e.Motivo != "SIN_PUNTO_VENTA" || e.Estado != "PENDIENTE" || e.VentaID == nil || *e.VentaID != vSin.ID || e.Evento != servicio.EventoVentaFacturacionPedida {
		t.Errorf("sin PV = %+v", e)
	}
	if e := por[evErr]; e.Motivo != "ERROR" || e.Estado != "ERROR" || !e.Alerta {
		t.Errorf("ERROR = %+v; quiero alerta", e)
	}
	if e := por[evEsp]; e.Motivo != "EN_ESPERA" || e.Alerta {
		t.Errorf("en espera recién creado = %+v; sin alerta", e)
	}
	c.Reloj.Avanzar(24 * time.Hour)
	if e := c.pendientesEvento(evEsp); !e.Alerta {
		t.Errorf("en espera más de 24 h = %+v; quiero alerta", e)
	}
}

func (c *ct) pendientesEvento(id int64) servicio.PendienteEvento {
	for _, e := range c.pendientes().Eventos {
		if e.ID == id {
			return e
		}
	}
	c.T.Fatalf("el evento %d no está en el listado", id)
	return servicio.PendienteEvento{}
}

// ---------------------------------------------------------------------------------------------------------------
// Facturación: cierre "omitido_receptor" (pendientes 2 y 4, RN-09)

const topeOmitir = 1_000_000

// RN-09 pendiente 2: el pago sobre el tope sin receptor no se factura: el evento se cierra con omitido_receptor y los
// demás pagos sí se facturan; es idempotente y aparece en el listado 30 días (alerta solo las primeras 24 h).
func TestFacturacionOmitidoCierre(t *testing.T) {
	c := nuevoCt(t)
	v := c.NuevaVentaConPagos(
		fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: cuitB}, // >= tope, sin receptor: omitido
		fiscaltest.PagoFx{Medio: "QR", Monto: 100_000, Cuit: cuitA})              // bajo el tope: se factura
	ev := c.pedirVenta(v.ID, map[string]any{"tope_centavos": topeOmitir})
	c.procesar()
	estado, ultimo := c.cierre(ev)
	if estado != "PROCESADO" || ultimo != dominio.CierreOmitidoReceptor || dominio.CierreOmitidoReceptor != "omitido_receptor" {
		t.Fatalf("evento = %s/%q; quiero PROCESADO con omitido_receptor", estado, ultimo)
	}
	if cs := c.comprobantes(); len(cs) != 1 || cs[0].Monto != 100_000 {
		t.Fatalf("comprobantes = %+v; quiero solo el del QR", cs)
	}
	c.pedirVenta(v.ID, map[string]any{"tope_centavos": topeOmitir}) // entrega repetida: nada nuevo
	c.procesar()
	if cs := c.comprobantes(); len(cs) != 1 {
		t.Errorf("tras la reentrega = %+v; quiero 1", cs)
	}

	p := c.pendientes()
	if len(p.Omitidos) < 1 || p.Omitidos[0].VentaID == nil || *p.Omitidos[0].VentaID != v.ID || !p.Omitidos[0].Alerta {
		t.Fatalf("omitidos = %+v; quiero la venta %d con alerta", p.Omitidos, v.ID)
	}
	if o := p.Omitidos[0]; o.Medio != "Transferencia" || o.MontoCentavos != 1_300_000 || o.CuentaNombre == nil || o.NumeroTicket == nil {
		t.Errorf("lo cobrado sin factura = %+v; quiero la transferencia, con su cuenta y ticket", o.DatosSinFactura)
	}
	c.Reloj.Avanzar(24 * time.Hour)
	if o := c.pendientes().Omitidos; len(o) == 0 || o[0].Alerta {
		t.Errorf("a las 24 h el omitido sigue en la lista pero ya sin alerta: %+v", o)
	}
	c.Reloj.Avanzar(31 * 24 * time.Hour)
	if o := c.pendientes().Omitidos; len(o) != 0 {
		t.Errorf("a los 30 días no se lista: %+v", o)
	}
}

// Sin pago omitido el evento se cierra sin código; con todos omitidos, también cierra y no crea comprobantes.
func TestFacturacionOmitidoCierre_SinOmitidoYTodosOmitidos(t *testing.T) {
	c := nuevoCt(t)
	ok := c.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 100_000, Cuit: cuitA})
	evOK := c.pedirVenta(ok.ID, map[string]any{"tope_centavos": topeOmitir})
	c.procesar()
	if estado, ultimo := c.cierre(evOK); estado != "PROCESADO" || ultimo != "" {
		t.Errorf("sin omitidos = %s/%q; quiero PROCESADO sin ultimo_error", estado, ultimo)
	}
	c.procesar() // la emisión del comprobante de la venta anterior (evento 2): ProcesarUno toma de a uno
	todos := c.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 1_100_000, Cuit: cuitA})
	evT := c.pedirVenta(todos.ID, map[string]any{"tope_centavos": topeOmitir})
	c.procesar()
	if estado, ultimo := c.cierre(evT); estado != "PROCESADO" || ultimo != "omitido_receptor" {
		t.Errorf("todos omitidos = %s/%q", estado, ultimo)
	}
	if cs := c.comprobantes(); len(cs) != 1 {
		t.Errorf("comprobantes = %+v; quiero solo el de la venta sin omitidos", cs)
	}
}

func (c *ct) cierre(ev int64) (estado, ultimoError string) {
	c.T.Helper()
	var u *string
	if err := c.Base.Lector().QueryRowContext(c.Ctx, `SELECT estado, ultimo_error FROM outbox WHERE id = ?`, ev).Scan(&estado, &u); err != nil {
		c.T.Fatal(err)
	}
	if u != nil {
		ultimoError = *u
	}
	return
}

// ---------------------------------------------------------------------------------------------------------------
// Reenviar (RechazadaARCA -> PendienteCAE)

// 7.4 RN-21 RN-09: corrige el DNI -> evento nuevo -> FacturadaCAE; auditoría con PIN y sin el documento.
func TestReenviar_CorrigeDNIYSeFactura(t *testing.T) {
	c := nuevoCt(t)
	id := c.rechazado(dniMalo)
	if _, err := c.reenviar(id, recDNI(dniBueno)); err != nil {
		t.Fatal(err)
	}
	if f := c.fila(id); f.Estado != "PendienteCAE" || f.DocNro != fmt.Sprint(dniBueno) || f.Numero != nil {
		t.Fatalf("tras reenviar = %+v; quiero PendienteCAE, DNI corregido y sin número", f)
	}
	if n := c.emisionesDe(id); n != 1 {
		t.Fatalf("ComprobanteEmisionPedida del comprobante = %d; quiero 1 (misma transacción)", n)
	}
	c.procesar()
	c.exigirEstado(id, "FacturadaCAE")
	au := c.auditorias(servicio.AccionComprobanteReenviado)
	if len(au) != 1 || au[0].Autorizado == nil || *au[0].Autorizado != c.Dueno {
		t.Fatalf("auditoría = %+v; quiero una con autorizado_por el Dueño", au)
	}
	d := au[0].Detalle
	if d["comprobante_id"] != float64(id) || d["corrigio_receptor"] != true || d["tipo_cbte"] != float64(11) || d["monto_centavos"] != float64(150000) {
		t.Errorf("detalle = %v", d)
	}
	for _, prohibido := range []string{fmt.Sprint(dniMalo), fmt.Sprint(dniBueno), "doc_nro", textoRechazo} {
		if strings.Contains(au[0].Crudo, prohibido) {
			t.Errorf("la auditoría no tiene que llevar %q: %s", prohibido, au[0].Crudo)
		}
	}
}

// Reenviar sin receptor (por ejemplo, ARCA caída al emitir): vuelve igual y no marca corrección.
func TestReenviar_SinCambiarReceptor(t *testing.T) {
	c := nuevoCt(t)
	id := c.rechazado(dniBueno)
	if _, err := c.reenviar(id, nil); err != nil {
		t.Fatal(err)
	}
	c.exigirEstado(id, "PendienteCAE")
	if au := c.auditorias(servicio.AccionComprobanteReenviado); len(au) != 1 || au[0].Detalle["corrigio_receptor"] != false {
		t.Errorf("auditoría = %+v; quiero corrigio_receptor false", au)
	}
}

// 7.4 decisión 5: la NC no admite corrección de receptor (ADR 0044): 409 y sin cambios.
func TestReenviar_NCConReceptor409(t *testing.T) {
	c := nuevoCt(t)
	fac := c.nuevo(0, dniBueno)
	if err := c.emi.Emitir(c.Ctx, fac); err != nil {
		t.Fatal(err)
	}
	nc := c.NuevaNC(fac, 50000)
	c.w.Rechazar(10015)
	var rech *dominio.RechazoARCA
	if err := c.emi.Emitir(c.Ctx, nc); !errors.As(err, &rech) {
		t.Fatalf("NC = %v; quiero rechazo", err)
	}
	c.w.Rechazar(0)
	_, err := c.reenviar(nc, recDNI(dniMalo))
	if !errors.Is(err, dominio.ErrNCSinCorreccion) {
		t.Fatalf("Reenviar NC con receptor = %v; quiero ErrNCSinCorreccion", err)
	}
	c.exigirEstado(nc, "RechazadaARCA")
	c.sinAuditoria(servicio.AccionComprobanteReenviado)
	if _, err := c.reenviar(nc, nil); err != nil { // sin receptor sí vuelve
		t.Fatalf("Reenviar NC sin receptor = %v", err)
	}
	c.exigirEstado(nc, "PendienteCAE")
}

// RN-09: monto igual o superior al tope congelado y receptor Consumidor Final -> hace falta identificar al receptor.
func TestReenviar_TopeSinReceptor409(t *testing.T) {
	c := nuevoCt(t)
	id := c.rechazado(0)
	var venta int64
	if err := c.Base.Lector().QueryRowContext(c.Ctx, `SELECT venta_id FROM comprobante_fiscal WHERE id = ?`, id).Scan(&venta); err != nil {
		t.Fatal(err)
	}
	c.SQL(`DROP TRIGGER venta_receptor_tope`)
	c.SQL(`UPDATE venta SET receptor_tope_centavos = 150000 WHERE id = ?`, venta) // monto 1.500 = tope: igual o superior
	if _, err := c.reenviar(id, nil); !errors.Is(err, dominio.ErrReceptorRequerido) {
		t.Fatalf("sin receptor sobre el tope = %v; quiero ErrReceptorRequerido", err)
	}
	c.exigirEstado(id, "RechazadaARCA")
	if _, err := c.reenviar(id, recDNI(dniBueno)); err != nil {
		t.Fatalf("con receptor = %v", err)
	}
	c.exigirEstado(id, "PendienteCAE")
}

// Receptor mal formado (DNI de 3 dígitos): datos_invalidos, sin cambios.
func TestReenviar_ReceptorInvalido(t *testing.T) {
	c := nuevoCt(t)
	id := c.rechazado(dniMalo)
	_, err := c.reenviar(id, &dominio.Receptor{DocTipo: 96, DocNro: "123", CondicionIVA: 5})
	if codigoDe(t, err) != dominio.CodigoDatosInvalidos {
		t.Fatalf("receptor inválido = %v; quiero datos_invalidos", err)
	}
	c.exigirEstado(id, "RechazadaARCA")
}

// 7.4 + decisión 4: con el PV cambiado el mensaje dice a qué número volver; es la salida de una NC (no se descarta).
func TestReenviar_PVCambiadoYNCRestaurarPV(t *testing.T) {
	c := nuevoCt(t)
	fac := c.nuevo(0, dniBueno)
	if err := c.emi.Emitir(c.Ctx, fac); err != nil {
		t.Fatal(err)
	}
	nc := c.NuevaNC(fac, 50000)
	c.w.Rechazar(10015)
	_ = c.emi.Emitir(c.Ctx, nc)
	c.w.Rechazar(0)
	c.exigirEstado(nc, "RechazadaARCA")

	c.PuntoVenta(cuitA, 7)
	_, err := c.reenviar(nc, nil)
	var de *dominio.Error
	if !errors.As(err, &de) || de.Codigo != dominio.ErrPVCambiado.Codigo || !strings.Contains(de.Mensaje, "N.º 1") {
		t.Fatalf("PV cambiado = %v; quiero PV_CAMBIADO con «N.º 1» en el mensaje", err)
	}
	c.exigirEstado(nc, "RechazadaARCA")

	c.PuntoVenta(cuitA, pvFz) // restaurar el PV
	if _, err := c.reenviar(nc, nil); err != nil {
		t.Fatal(err)
	}
	c.procesar()
	c.exigirEstado(nc, "FacturadaCAE")
}

// Doble clic: el segundo pedido ya no encuentra un rechazado.
func TestReenviar_DobleClic409(t *testing.T) {
	c := nuevoCt(t)
	id := c.rechazado(dniMalo)
	if _, err := c.reenviar(id, recDNI(dniBueno)); err != nil {
		t.Fatal(err)
	}
	if _, err := c.reenviar(id, recDNI(dniBueno)); !errors.Is(err, dominio.ErrNoRechazado) {
		t.Fatalf("segundo Reenviar = %v; quiero ErrNoRechazado", err)
	}
	if n := c.emisionesDe(id); n != 1 {
		t.Errorf("eventos de emisión = %d; quiero 1", n)
	}
}

// RN-21: PIN malo o ausente no cambia nada ni audita la acción.
func TestReenviar_PIN(t *testing.T) {
	c := nuevoCt(t)
	id := c.rechazado(dniMalo)
	if _, err := c.svc.Reenviar(c.Ctx, id, servicio.PedidoReenvio{PIN: pinMalo}); !errors.Is(err, dominio.ErrPINIncorrecto) {
		t.Fatalf("PIN malo = %v", err)
	}
	if _, err := c.svc.Reenviar(c.Ctx, id, servicio.PedidoReenvio{}); !errors.Is(err, dominio.ErrPINRequerido) {
		t.Fatalf("sin PIN = %v", err)
	}
	if _, err := c.svc.Reenviar(c.Ctx, 9999, servicio.PedidoReenvio{PIN: fiscaltest.PIN}); !errors.Is(err, dominio.ErrComprobanteNoExiste) {
		t.Fatalf("id inexistente = %v", err)
	}
	c.exigirEstado(id, "RechazadaARCA")
	c.sinAuditoria(servicio.AccionComprobanteReenviado)
}

// ---------------------------------------------------------------------------------------------------------------
// ReceptorCompleto (POST .../receptor)

func TestReceptorCompleto(t *testing.T) {
	c := nuevoCt(t)
	id := c.rechazado(dniBueno)
	if _, err := c.svc.ReceptorCompleto(c.Ctx, id, ""); !errors.Is(err, dominio.ErrPINRequerido) {
		t.Errorf("sin PIN = %v; quiero pin_requerido", err)
	}
	if _, err := c.svc.ReceptorCompleto(c.Ctx, id, pinMalo); !errors.Is(err, dominio.ErrPINIncorrecto) {
		t.Errorf("PIN malo = %v", err)
	}
	r, err := c.svc.ReceptorCompleto(c.Ctx, id, fiscaltest.PIN)
	if err != nil || r != (dominio.Receptor{DocTipo: 96, DocNro: fmt.Sprint(dniBueno), CondicionIVA: 5}) {
		t.Errorf("receptor = %+v, %v", r, err)
	}
	pend := c.nuevo(0, dniBueno)
	if _, err := c.svc.ReceptorCompleto(c.Ctx, pend, fiscaltest.PIN); !errors.Is(err, dominio.ErrNoRechazado) {
		t.Errorf("sobre un PendienteCAE = %v; quiero ErrNoRechazado (solo RechazadaARCA)", err)
	}
	c.sinAuditoria(servicio.AccionComprobanteReenviado)
}

// ---------------------------------------------------------------------------------------------------------------
// Descartar (RechazadaARCA -> Descartado, solo tipo 11)

// 7.4 RN-21 pendiente 3: la factura descartada queda Descartado con auditoría y deja de entrar en el reparto de la NC.
func TestDescartar_Factura(t *testing.T) {
	c := nuevoCt(t)
	id := c.rechazado(dniMalo)
	var venta int64
	_ = c.Base.Lector().QueryRowContext(c.Ctx, `SELECT venta_id FROM comprobante_fiscal WHERE id = ?`, id).Scan(&venta)
	if _, err := c.svc.Descartar(c.Ctx, id, servicio.PedidoDescarte{PIN: fiscaltest.PIN, Motivo: "El cliente no quiso factura"}); err != nil {
		t.Fatal(err)
	}
	c.exigirEstado(id, "Descartado")
	au := c.auditorias(servicio.AccionComprobanteDescartado)
	if len(au) != 1 || au[0].Autorizado == nil || au[0].Detalle["motivo"] != "El cliente no quiso factura" || au[0].Detalle["comprobante_id"] != float64(id) {
		t.Fatalf("auditoría = %+v", au)
	}
	if strings.Contains(au[0].Crudo, fmt.Sprint(dniMalo)) || strings.Contains(au[0].Crudo, textoRechazo) {
		t.Errorf("la auditoría lleva datos del receptor o de ARCA: %s", au[0].Crudo)
	}
	var datos servicio.DatosNC
	if err := c.Base.EnLectura(c.Ctx, func(q db.Ejecutor) (err error) {
		datos, err = c.Repo.LeerNC(c.Ctx, q, venta)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(datos.Facturas) != 0 {
		t.Errorf("LeerNC = %+v; la factura descartada no entra en el reparto de la NC", datos.Facturas)
	}
	if p := c.pendientes(); buscar(p, id) != nil {
		t.Errorf("un Descartado no se lista como pendiente")
	}
}

func TestDescartar_NC409(t *testing.T) {
	c := nuevoCt(t)
	fac := c.nuevo(0, dniBueno)
	if err := c.emi.Emitir(c.Ctx, fac); err != nil {
		t.Fatal(err)
	}
	nc := c.NuevaNC(fac, 50000)
	c.w.Rechazar(10015)
	_ = c.emi.Emitir(c.Ctx, nc)
	c.w.Rechazar(0)
	_, err := c.svc.Descartar(c.Ctx, nc, servicio.PedidoDescarte{PIN: fiscaltest.PIN, Motivo: "x"})
	if !errors.Is(err, dominio.ErrNCNoSeDescarta) {
		t.Fatalf("Descartar NC = %v; quiero ErrNCNoSeDescarta", err)
	}
	c.exigirEstado(nc, "RechazadaARCA")
	if p := c.pendientes(); buscar(p, nc) == nil || slices.Contains(buscar(p, nc).Acciones, "descartar") {
		t.Errorf("la NC rechazada se lista sin la acción descartar: %+v", buscar(p, nc))
	}
}

func TestDescartar_MotivoYPIN(t *testing.T) {
	c := nuevoCt(t)
	id := c.rechazado(dniMalo)
	for nombre, motivo := range map[string]string{"vacío": "", "blancos": "   ", "201 letras": strings.Repeat("a", 201)} {
		_, err := c.svc.Descartar(c.Ctx, id, servicio.PedidoDescarte{PIN: fiscaltest.PIN, Motivo: motivo})
		if codigoDe(t, err) != dominio.CodigoDatosInvalidos {
			t.Errorf("motivo %s = %v; quiero datos_invalidos", nombre, err)
		}
	}
	if _, err := c.svc.Descartar(c.Ctx, id, servicio.PedidoDescarte{PIN: pinMalo, Motivo: "ok"}); !errors.Is(err, dominio.ErrPINIncorrecto) {
		t.Errorf("PIN malo = %v", err)
	}
	c.exigirEstado(id, "RechazadaARCA")
	c.sinAuditoria(servicio.AccionComprobanteDescartado)
	if _, err := c.svc.Descartar(c.Ctx, id, servicio.PedidoDescarte{PIN: fiscaltest.PIN, Motivo: strings.Repeat("a", 200)}); err != nil {
		t.Errorf("200 letras = %v; quiero ok", err)
	}
	if _, err := c.svc.Descartar(c.Ctx, id, servicio.PedidoDescarte{PIN: fiscaltest.PIN, Motivo: "otra vez"}); !errors.Is(err, dominio.ErrNoRechazado) {
		t.Errorf("segundo Descartar = %v; quiero ErrNoRechazado", err)
	}
}

// ---------------------------------------------------------------------------------------------------------------
// Destrabar (tabla de ADR 0045): una prueba por fila

func (c *ct) liberado(id int64) {
	c.T.Helper()
	if f := c.fila(id); f.Estado != "RechazadaARCA" || f.Numero != nil || f.Fecha != nil {
		c.T.Fatalf("tras liberar = %+v; quiero RechazadaARCA sin número ni fecha", f)
	}
}

func (c *ct) resultado(id int64, confirmar bool, quiero string) servicio.ResultadoDestrabe {
	c.T.Helper()
	r, err := c.destrabar(id, confirmar)
	if err != nil {
		c.T.Fatalf("Destrabar = %v; quiero %s", err, quiero)
	}
	if r.Resultado != quiero {
		c.T.Fatalf("resultado = %s; quiero %s", r.Resultado, quiero)
	}
	return r
}

func (c *ct) auditoriaDestrabe(id int64, resultado string) {
	c.T.Helper()
	au := c.auditorias(servicio.AccionSerieDestrabada)
	if len(au) != 1 || au[0].Autorizado == nil || au[0].Detalle["resultado"] != resultado || au[0].Detalle["comprobante_id"] != float64(id) ||
		au[0].Detalle["motivo"] != "Se trabó la serie" {
		c.T.Fatalf("auditoría de destrabe = %+v; quiero una con resultado %s", au, resultado)
	}
	if strings.Contains(au[0].Crudo, fmt.Sprint(dniBueno)) || strings.Contains(au[0].Crudo, "doc_nro") {
		c.T.Errorf("la auditoría lleva el documento: %s", au[0].Crudo)
	}
}

// Fila 1: sin número y el PV de hoy no es el del comprobante -> RechazadaARCA, sin hablar con ARCA.
func TestDestrabar_SinNumeroPVCambiado(t *testing.T) {
	c := nuevoCt(t)
	id := c.nuevo(0, dniBueno)
	c.PuntoVenta(cuitA, 7)
	c.resultado(id, false, "LIBERADO")
	c.liberado(id)
	if n := c.w.Llamadas(); n != 0 {
		t.Errorf("llamadas a ARCA = %d; quiero 0 (no hay número)", n)
	}
	c.auditoriaDestrabe(id, "LIBERADO")
}

// Fila 2: sin número y el mismo PV -> evento nuevo, sin llamar a ARCA.
func TestDestrabar_SinNumeroMismoPV(t *testing.T) {
	c := nuevoCt(t)
	id := c.nuevo(0, dniBueno)
	c.resultado(id, false, "REENCOLADO")
	c.exigirEstado(id, "PendienteCAE")
	if c.emisionesDe(id) != 1 || c.w.Llamadas() != 0 {
		t.Errorf("eventos = %d, llamadas a ARCA = %d; quiero 1 y 0", c.emisionesDe(id), c.w.Llamadas())
	}
	c.auditoriaDestrabe(id, "REENCOLADO")
	c.procesar()
	c.exigirEstado(id, "FacturadaCAE")
}

// Fila 3: la consulta falla -> 409 consulta_fallida, sin cambios ni auditoría.
func TestDestrabar_ConsultaFalla(t *testing.T) {
	c := nuevoCt(t)
	id := c.incierto()
	c.Reloj.Avanzar(11 * time.Minute)
	c.w.Err = errors.New("timeout de red")
	if _, err := c.destrabar(id, false); !errors.Is(err, dominio.ErrConsultaFallida) {
		t.Fatalf("Destrabar = %v; quiero ErrConsultaFallida", err)
	}
	c.exigirEstado(id, "PendienteCAE")
	c.sinAuditoria(servicio.AccionSerieDestrabada)
}

// Fila 3: existe sin CAE -> ambiguo.
func TestDestrabar_ExisteSinCAE(t *testing.T) {
	c := nuevoCt(t)
	id := c.perdido()
	c.esp.consultaSinCAE = true
	c.Reloj.Avanzar(11 * time.Minute)
	if _, err := c.destrabar(id, false); !errors.Is(err, dominio.ErrConsultaAmbigua) {
		t.Fatalf("Destrabar = %v; quiero ErrConsultaAmbigua", err)
	}
	c.exigirEstado(id, "PendienteCAE")
	c.sinAuditoria(servicio.AccionSerieDestrabada)
}

// Fila 3: no existe y el último autorizado no es N-1 (alguien emitió por fuera) -> ambiguo.
func TestDestrabar_NoExisteUltimoDistinto(t *testing.T) {
	c := nuevoCt(t)
	id := c.incierto()
	c.w.EmitirPorFuera(cuitA, dominio.NuevaFacturaC(pvFz, 5, fiscaltest.Ahora, 99, 0, 150000, 0))
	c.Reloj.Avanzar(11 * time.Minute)
	if _, err := c.destrabar(id, false); !errors.Is(err, dominio.ErrConsultaAmbigua) {
		t.Fatalf("Destrabar = %v; quiero ErrConsultaAmbigua", err)
	}
	c.exigirEstado(id, "PendienteCAE")
	c.sinAuditoria(servicio.AccionSerieDestrabada)
}

// Fila 4: existe con el mismo contenido -> adopta el CAE.
func TestDestrabar_ExisteIgualAdopta(t *testing.T) {
	c := nuevoCt(t)
	id := c.perdido()
	r := c.resultado(id, false, "FACTURADO")
	if r.Comprobante.Estado != "FacturadaCAE" || r.Comprobante.CAE == "" {
		t.Errorf("comprobante = %+v", r.Comprobante)
	}
	c.exigirEstado(id, "FacturadaCAE")
	c.auditoriaDestrabe(id, "FACTURADO")
	if n := len(c.esp.solicitudes); n != 1 {
		t.Errorf("SolicitarCAE = %d veces; quiero 1 (adoptar no reenvía)", n)
	}
}

// Fila 4 con una NC: adoptar suma la NC a la factura (AplicarNC).
func TestDestrabar_NCAdoptadaAplicaALaFactura(t *testing.T) {
	c := nuevoCt(t)
	fac := c.nuevo(0, dniBueno)
	if err := c.emi.Emitir(c.Ctx, fac); err != nil {
		t.Fatal(err)
	}
	nc := c.NuevaNC(fac, 50000)
	c.w.PerderRespuestaVeces = 1
	esperarError(t, c.emi.Emitir(c.Ctx, nc), dominio.ErrResultadoIncierto)
	c.resultado(nc, false, "FACTURADO")
	c.exigirEstado(nc, "FacturadaCAE")
	c.exigirEstado(fac, "ConNCParcial")
}

// Ronda 1 F4 (fiscal, bloqueante): ARCA tiene una NC igual en monto, documento y fecha pero asociada a OTRA factura:
// es conflicto, no se adopta ni se aplica a la factura ajena.
func TestDestrabar_NCAsociadoDistintoEsConflicto(t *testing.T) {
	c := nuevoCt(t)
	a, b := c.nuevo(0, dniBueno), c.nuevo(0, dniBueno)
	for _, id := range []int64{a, b} {
		if err := c.emi.Emitir(c.Ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	nc := c.NuevaNC(b, 50000)
	c.SQL(`UPDATE comprobante_fiscal SET numero = 1, fecha_cbte = '2026-12-11' WHERE id = ?`, nc)
	// ARCA tiene la NC n.º 1 igual, pero asociada a la factura a (n.º 1).
	c.w.EmitirPorFuera(cuitA, dominio.NuevaNotaCreditoC(pvFz, 1, fiscaltest.Ahora, 96, dniBueno, 50000, 5,
		dominio.CbteAsoc{Tipo: 11, PtoVta: pvFz, Nro: 1, Cuit: cuitA, CbteFch: dominio.FechaCbte(fiscaltest.Ahora)}))
	c.Reloj.Avanzar(11 * time.Minute)
	_, err := c.destrabar(nc, false)
	if !errors.Is(err, dominio.ErrConflictoARCA) {
		t.Fatalf("Destrabar = %v; quiero conflicto_arca", err)
	}
	c.exigirEstado(nc, "PendienteCAE")
	c.exigirEstado(b, "FacturadaCAE")
	c.sinAuditoria(servicio.AccionSerieDestrabada)
}

// Fila 5: existe con otro contenido -> 1.er pedido: conflicto con los dos lados y sin cambios; 2.º con confirmación,
// pasados 10 min: se libera el número.
func TestDestrabar_ConflictoDeContenido(t *testing.T) {
	c := nuevoCt(t)
	id := c.perdido()
	c.w.AlterarEmitido(cuitA, pvFz, 11, 1, 99999)
	c.Reloj.Avanzar(11 * time.Minute)

	_, err := c.destrabar(id, false)
	var conf *servicio.ConflictoARCA
	if !errors.As(err, &conf) || !errors.Is(err, dominio.ErrConflictoARCA) {
		t.Fatalf("1.er pedido = %v; quiero *ConflictoARCA (es ErrConflictoARCA)", err)
	}
	if conf.ARCA.Numero != 1 || conf.ARCA.MontoCentavos != 99999 || conf.Propio.Numero != 1 || conf.Propio.MontoCentavos != 150000 ||
		conf.Propio.DocTipo != 96 || conf.Propio.DocNroEnmascarado != "*****456" || conf.ARCA.FechaCbte == "" || conf.Propio.FechaCbte != "2026-12-11" {
		t.Errorf("conflicto = %+v; quiero los dos lados (documentos enmascarados)", conf)
	}
	c.exigirEstado(id, "PendienteCAE")
	c.sinAuditoria(servicio.AccionSerieDestrabada)

	if _, err := c.svc.Destrabar(c.Ctx, id, servicio.PedidoDestrabe{PIN: fiscaltest.PIN, ConfirmarConflicto: true}); codigoDe(t, err) != dominio.CodigoDatosInvalidos {
		t.Errorf("confirmar sin motivo = %v; quiero datos_invalidos", err)
	}
	c.resultado(id, true, "LIBERADO")
	c.liberado(id)
	c.auditoriaDestrabe(id, "LIBERADO")
}

// ADR 0039: liberar un número exige 10 min desde el último intento (9:59 no, 10:00 sí).
func TestDestrabar_ConflictoConfirmadoAntesDeLos10Min(t *testing.T) {
	c := nuevoCt(t)
	id := c.perdido()
	c.w.AlterarEmitido(cuitA, pvFz, 11, 1, 99999)
	c.Reloj.Avanzar(dominio.EsperaLiberar - time.Second)
	if _, err := c.destrabar(id, true); !errors.Is(err, dominio.ErrConsultaAmbigua) {
		t.Fatalf("a los 9:59 = %v; quiero ErrConsultaAmbigua", err)
	}
	c.exigirEstado(id, "PendienteCAE")
	c.sinAuditoria(servicio.AccionSerieDestrabada)
	c.Reloj.Avanzar(time.Second)
	c.resultado(id, true, "LIBERADO")
	c.liberado(id)
}

// Ronda 1 F4 (fiscal): la espera de 10 min cuenta desde el ÚLTIMO envío, también el de un reenvío con número previo. Si el
// proceso cae dentro de SolicitarCAE, el destrabe inmediato no libera el número (el envío pudo llegar a ARCA).
func TestDestrabar_CaidaDuranteElReenvioEsperaLos10Min(t *testing.T) {
	c := nuevoCt(t)
	id := c.incierto() // número 1; el último intento queda en T0
	c.Reloj.Avanzar(11 * time.Minute)
	c.esp.guion = []paso{func(dominio.SolicitudCAE) (dominio.RespuestaCAE, error) { panic("caída del proceso") }}
	func() {
		defer func() { _ = recover() }()
		_ = c.emi.Emitir(c.Ctx, id) // reenvío con número previo: cae adentro de SolicitarCAE
	}()
	c.PuntoVenta(cuitA, 7) // el PV cambió: el único camino que libera necesita los 10 min
	if _, err := c.destrabar(id, false); !errors.Is(err, dominio.ErrConsultaAmbigua) {
		t.Fatalf("destrabe inmediato tras la caída = %v; quiero ErrConsultaAmbigua", err)
	}
	c.exigirEstado(id, "PendienteCAE")
	c.sinAuditoria(servicio.AccionSerieDestrabada)
	c.Reloj.Avanzar(dominio.EsperaLiberar)
	c.resultado(id, false, "LIBERADO")
}

// Fila 6: no existe, último = N-1, mismo PV, no vencido -> evento nuevo, mismo número (Emitir vuelve a consultar).
func TestDestrabar_NoExisteReencola(t *testing.T) {
	c := nuevoCt(t)
	id := c.incierto()
	c.resultado(id, false, "REENCOLADO")
	if f := c.fila(id); f.Estado != "PendienteCAE" || f.Numero == nil || *f.Numero != 1 {
		t.Fatalf("fila = %+v; quiero PendienteCAE con el mismo número 1", f)
	}
	if c.emisionesDe(id) != 1 {
		t.Errorf("eventos de emisión = %d; quiero 1", c.emisionesDe(id))
	}
	c.auditoriaDestrabe(id, "REENCOLADO")
	c.procesar()
	c.exigirEstado(id, "FacturadaCAE")
	if n := c.fila(id).Numero; n == nil || *n != 1 {
		t.Errorf("número final = %v; quiero 1", n)
	}
}

// Ronda 1 F4 (datos): Destrabar es idempotente. Dos pedidos seguidos dejan un solo evento abierto y una sola auditoría.
func TestDestrabar_DosVecesSeguidasUnSoloEventoYUnaAuditoria(t *testing.T) {
	c := nuevoCt(t)
	id := c.incierto()
	c.Reloj.Avanzar(25 * time.Hour) // más de 24 h: sigue pudiéndose destrabar aunque ya haya un evento abierto
	c.resultado(id, false, "REENCOLADO")
	c.resultado(id, false, "REENCOLADO")
	if n := c.emisionesDe(id); n != 1 {
		t.Errorf("eventos de emisión = %d; quiero 1 (no se duplica)", n)
	}
	c.auditoriaDestrabe(id, "REENCOLADO") // exige exactamente una auditoría
}

// Ronda 1 F4 (datos): con un evento viejo abierto y otro nuevo para el mismo comprobante, ARCA recibe un solo pedido de CAE.
func TestDestrabar_EventoViejoYNuevoUnaSolaSolicitud(t *testing.T) {
	c := nuevoCt(t)
	id := c.nuevo(0, dniBueno)
	c.pedirEmision(id)
	c.pedirEmision(id)
	c.procesar()
	c.exigirEstado(id, "FacturadaCAE")
	if n := c.esp.nSolicitudes(); n != 1 {
		t.Errorf("SolicitarCAE = %d veces; quiero 1", n)
	}
}

func (c *ct) pedirEmision(id int64) {
	c.T.Helper()
	c.SQL(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at)
		VALUES (?, ?, 'PENDIENTE', 0, ?, ?)`, servicio.EventoComprobanteEmisionPedida, fmt.Sprintf(`{"comprobante_id":%d}`, id),
		db.Fecha(c.Reloj.Ahora()), db.Fecha(c.Reloj.Ahora()))
}

// Ronda 1 F4 (seguridad): el motivo libre se enmascara antes de auditar (un documento escrito ahí no queda en el log).
func TestMotivoSeEnmascaraAntesDeAuditar(t *testing.T) {
	c := nuevoCt(t)
	rech := c.rechazado(dniBueno)
	motivo := fmt.Sprintf("Era el DNI %d / 30.123.456", dniBueno)
	if _, err := c.svc.Descartar(c.Ctx, rech, servicio.PedidoDescarte{PIN: fiscaltest.PIN, Motivo: motivo}); err != nil {
		t.Fatal(err)
	}
	trabado := c.incierto()
	if _, err := c.svc.Destrabar(c.Ctx, trabado, servicio.PedidoDestrabe{PIN: fiscaltest.PIN, Motivo: motivo}); err != nil {
		t.Fatal(err)
	}
	for _, accion := range []string{servicio.AccionComprobanteDescartado, servicio.AccionSerieDestrabada} {
		au := c.auditorias(accion)
		if len(au) != 1 || strings.Contains(au[0].Crudo, "30123456") || strings.Contains(au[0].Crudo, "30.123.456") ||
			au[0].Detalle["motivo"] != "Era el DNI *****456 / **.***.456" {
			t.Errorf("%s: auditoría = %+v; quiero el motivo enmascarado", accion, au)
		}
	}
}

// Fila 7: no existe, último = N-1 y vencido -> se libera; Reenviar toma número y fecha nuevos y la serie vuelve a emitir.
func TestDestrabar_VencidoLiberaYReenviarTomaNumeroYFechaNuevos(t *testing.T) {
	c := nuevoCt(t)
	id := c.incierto() // número 1, fecha 2026-12-11
	otro := c.nuevo(0, dniBueno)
	c.Reloj.Avanzar(6 * 24 * time.Hour) // 2026-12-17: vencido
	c.resultado(id, false, "LIBERADO")
	c.liberado(id)
	if _, err := c.reenviar(id, nil); err != nil {
		t.Fatal(err)
	}
	c.procesar()
	f := c.fila(id)
	if f.Estado != "FacturadaCAE" || f.Numero == nil || *f.Numero != 1 || f.Fecha == nil || *f.Fecha != "2026-12-17" {
		t.Fatalf("tras reenviar = %+v; quiero FacturadaCAE, número 1 nuevo y fecha 2026-12-17", f)
	}
	if err := c.emi.Emitir(c.Ctx, otro); err != nil {
		t.Fatalf("la serie tiene que volver a emitir: %v", err)
	}
	if n := c.fila(otro).Numero; n == nil || *n != 2 {
		t.Errorf("siguiente número = %v; quiero 2", n)
	}
}

// Fila 7 con el PV cambiado y número: se libera (nada en ARCA) en el PV propio del comprobante.
func TestDestrabar_ConNumeroPVCambiadoLibera(t *testing.T) {
	c := nuevoCt(t)
	id := c.incierto()
	c.PuntoVenta(cuitA, 7)
	c.Reloj.Avanzar(11 * time.Minute)
	c.resultado(id, false, "LIBERADO")
	c.liberado(id)
	for _, s := range c.w.Solicitudes() {
		if s.PtoVta == 7 {
			t.Errorf("no se pide nada en el PV nuevo: %+v", s)
		}
	}
}

// Precondición: PendienteCAE y (trabado o más de 24 h o vencido); un comprobante en trámite normal -> 409 no_trabado.
func TestDestrabar_NoTrabado(t *testing.T) {
	c := nuevoCt(t)
	id := c.nuevo(0, dniBueno)
	c.SQL(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at)
		VALUES (?, ?, 'PENDIENTE', 0, ?, ?)`, servicio.EventoComprobanteEmisionPedida, fmt.Sprintf(`{"comprobante_id":%d}`, id),
		db.Fecha(c.Reloj.Ahora()), db.Fecha(c.Reloj.Ahora()))
	if _, err := c.destrabar(id, false); !errors.Is(err, dominio.ErrNoTrabado) {
		t.Fatalf("en trámite normal = %v; quiero ErrNoTrabado", err)
	}
	rech := c.rechazado(dniMalo)
	if _, err := c.destrabar(rech, false); !errors.Is(err, dominio.ErrNoTrabado) {
		t.Fatalf("RechazadaARCA = %v; quiero ErrNoTrabado", err)
	}
	c.sinAuditoria(servicio.AccionSerieDestrabada)
}

func TestDestrabar_MotivoYPIN(t *testing.T) {
	c := nuevoCt(t)
	id := c.nuevo(0, dniBueno)
	if _, err := c.svc.Destrabar(c.Ctx, id, servicio.PedidoDestrabe{PIN: fiscaltest.PIN}); codigoDe(t, err) != dominio.CodigoDatosInvalidos {
		t.Errorf("sin motivo = %v", err)
	}
	if _, err := c.svc.Destrabar(c.Ctx, id, servicio.PedidoDestrabe{PIN: pinMalo, Motivo: "x"}); !errors.Is(err, dominio.ErrPINIncorrecto) {
		t.Errorf("PIN malo = %v", err)
	}
	if _, err := c.svc.Destrabar(c.Ctx, 9999, servicio.PedidoDestrabe{PIN: fiscaltest.PIN, Motivo: "x"}); !errors.Is(err, dominio.ErrComprobanteNoExiste) {
		t.Errorf("id inexistente = %v", err)
	}
	c.exigirEstado(id, "PendienteCAE")
	c.sinAuditoria(servicio.AccionSerieDestrabada)
	if c.emisionesDe(id) != 0 {
		t.Error("no se publica nada sin autorización")
	}
}

// ADR 0039: Destrabar corre bajo el mismo candado que Emitir; mientras la serie emite, espera.
func TestDestrabar_ComparteCandadoConEmitir(t *testing.T) {
	c := nuevoCt(t)
	a := c.nuevo(0, dniBueno)
	b := c.nuevo(0, dniBueno)
	adentro, soltar := make(chan struct{}), make(chan struct{})
	c.esp.enSolicitar = func(string) { close(adentro); <-soltar }
	emitido := make(chan error, 1)
	go func() { emitido <- c.emi.Emitir(c.Ctx, a) }()
	<-adentro // Emitir(a) tiene el candado de la serie y está dentro de SolicitarCAE
	destrabado := make(chan error, 1)
	go func() { _, err := c.destrabar(b, false); destrabado <- err }()
	for i := 0; i < 2000; i++ {
		runtime.Gosched()
	}
	select {
	case err := <-destrabado:
		t.Fatalf("Destrabar terminó (%v) con la serie en uso: no toma el candado de Emitir", err)
	default:
	}
	close(soltar)
	if err := <-emitido; err != nil {
		t.Fatal(err)
	}
	if err := <-destrabado; err != nil {
		t.Fatalf("Destrabar tras liberar la serie = %v", err)
	}
}

// ---------------------------------------------------------------------------------------------------------------
// Decisión 7: nada de texto de ARCA ni documentos en logs, ultimo_error ni auditoría

func TestSinTextoARCAEnLogs(t *testing.T) {
	c := nuevoCt(t)
	rech := c.rechazado(dniMalo)
	otro := c.rechazado(dniBueno)
	_ = c.pendientes()
	_, _ = c.svc.ReceptorCompleto(c.Ctx, rech, fiscaltest.PIN)
	if _, err := c.reenviar(rech, recDNI(dniBueno)); err != nil {
		t.Fatal(err)
	}
	if _, err := c.svc.Descartar(c.Ctx, otro, servicio.PedidoDescarte{PIN: fiscaltest.PIN, Motivo: "Sin factura"}); err != nil {
		t.Fatal(err)
	}
	id := c.incierto()
	c.Reloj.Avanzar(11 * time.Minute)
	_, _ = c.destrabar(id, false)
	c.procesar()
	prohibidos := []string{textoRechazo, fmt.Sprint(dniMalo), fmt.Sprint(dniBueno), "10015"}
	for _, p := range prohibidos[:3] {
		if strings.Contains(c.Logs.String(), p) {
			t.Errorf("el log contiene %q", p)
		}
	}
	for _, tabla := range []string{`SELECT coalesce(group_concat(ultimo_error, '|'), '') FROM outbox`,
		`SELECT coalesce(group_concat(detalle_json, '|'), '') FROM log_auditoria`} {
		var s string
		if err := c.Base.Lector().QueryRowContext(c.Ctx, tabla).Scan(&s); err != nil {
			t.Fatal(err)
		}
		for _, p := range prohibidos[:3] {
			if strings.Contains(s, p) {
				t.Errorf("%q contiene %q", tabla, p)
			}
		}
	}
}

// RN-09, RN-23, ADR 0045: la factura rechazada de un cobro recibido se reenvía a Consumidor Final si no llega al tope
// congelado en su evento; desde el tope sigue pidiendo receptor.
func TestReenviar_CobroRecibidoUsaElTopeDeSuEvento(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		tope   int64
		quiero error
	}{
		{"bajo el tope", 1_300_001, nil},
		{"sin tope", 0, nil},
		{"igual al tope", 1_300_000, dominio.ErrReceptorRequerido},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			c := nuevoCt(t)
			f := db.Fecha(c.Reloj.Ahora())
			cuenta := c.CuentaCobro(cuitA)
			c.SQL(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
				VALUES (?, 'mp:77', 1300000, ?, 'TRANSFERENCIA_CVU', 'AFacturar', ?)`, cuenta, f, f)
			c.SQL(`INSERT INTO outbox (evento, payload_json, estado, proximo_intento, procesado_en, created_at)
				VALUES ('CobroRecibidoFacturacionPedida', json_object('cobro_recibido_id', (SELECT max(id) FROM cobro_recibido),
					'manual', json('false'), 'tope_centavos', ?), 'PROCESADO', ?, ?, ?)`, caso.tope, f, f, f)
			c.SQL(`INSERT INTO comprobante_fiscal (cobro_recibido_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
					condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
				VALUES ((SELECT max(id) FROM cobro_recibido), ?, 1, 11, 99, '0', 5, 1300000, 'PendienteCAE', 1, ?, ?)`, cuitA, f, f)
			c.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE cobro_recibido_id IS NOT NULL`)
			var id int64
			if err := c.Base.Lector().QueryRowContext(c.Ctx, `SELECT max(id) FROM comprobante_fiscal`).Scan(&id); err != nil {
				t.Fatal(err)
			}
			if _, err := c.reenviar(id, nil); !errors.Is(err, caso.quiero) {
				t.Fatalf("Reenviar = %v; quiero %v", err, caso.quiero)
			}
		})
	}
}

// RN-21: el motivo de la corrección es opcional, se enmascara y queda en la auditoría; más de 200 letras no pasa.
func TestReenviar_Motivo(t *testing.T) {
	c := nuevoCt(t)
	id := c.rechazado(dniMalo)
	p := servicio.PedidoReenvio{PIN: fiscaltest.PIN, Motivo: strings.Repeat("x", 201)}
	if _, err := c.svc.Reenviar(c.Ctx, id, p); codigoDe(t, err) != dominio.CodigoDatosInvalidos {
		t.Fatalf("motivo largo = %v; quiero datos_invalidos", err)
	}
	c.sinAuditoria(servicio.AccionComprobanteReenviado)
	p.Motivo = "DNI mal cargado: 30123456"
	if _, err := c.svc.Reenviar(c.Ctx, id, p); err != nil {
		t.Fatal(err)
	}
	as := c.auditorias(servicio.AccionComprobanteReenviado)
	if len(as) != 1 {
		t.Fatalf("auditorías = %d; quiero 1", len(as))
	}
	if m, _ := as[0].Detalle["motivo"].(string); !strings.HasPrefix(m, "DNI mal cargado") || strings.Contains(m, "30123456") {
		t.Errorf("motivo auditado = %q; quiero el texto sin el documento entero", m)
	}
}

// RN-10 RN-19 RN-21 ADR-0099: con el número en conflicto, el Dueño puede poner el que le dio ARCA; se adopta solo si es la
// misma factura.
func TestDestrabar_ConflictoConOtroNumero(t *testing.T) {
	c := nuevoCt(t)
	id := c.perdido() // n.º 1
	c.w.AlterarEmitido(cuitA, pvFz, 11, 1, 99999)
	c.Reloj.Avanzar(48 * time.Hour)
	for _, tc := range []struct {
		numero int64
		quiero error
	}{
		{1, dominio.ErrOtraFactura},
		{2, dominio.ErrNumeroNoEsta},
	} {
		if _, err := c.recuperar(id, tc.numero); !errors.Is(err, tc.quiero) {
			t.Errorf("número %d = %v; quiero %v", tc.numero, err, tc.quiero)
		}
	}
	c.enARCA(2, 99999, fiscaltest.Ahora)
	if _, err := c.recuperar(id, 2); !errors.Is(err, dominio.ErrOtraFactura) {
		t.Errorf("otro monto = %v; quiero otra_factura", err)
	}
	c.sinAuditoria(servicio.AccionSerieDestrabada)
	c.enARCA(3, 150000, fiscaltest.Ahora)
	r, err := c.recuperar(id, 3)
	if err != nil || r.Resultado != "FACTURADO" || r.Comprobante.CAE == "" {
		t.Fatalf("con otro número = (%+v, %v); quiero FACTURADO", r, err)
	}
	if f := c.fila(id); f.Estado != "FacturadaCAE" || f.Numero == nil || *f.Numero != 3 {
		t.Errorf("fila = %+v; quiero FacturadaCAE n.º 3", f)
	}
	if as := c.auditorias(servicio.AccionSerieDestrabada); len(as) != 1 || as[0].Detalle["numero"] != float64(3) ||
		as[0].Detalle["numero_anterior"] != float64(1) {
		t.Errorf("auditoría = %+v", as)
	}
	if n := c.emisionesDe(id); n != 0 {
		t.Errorf("emisiones pedidas = %d; quiero 0", n)
	}
}

// Sin conflicto (ARCA tiene el número propio igual, o no lo tiene) el número no se cambia.
func TestDestrabar_OtroNumeroSinConflicto(t *testing.T) {
	for nombre, armar := range map[string]func(c *ct) int64{"igual": (*ct).perdido, "no está": (*ct).incierto} {
		t.Run(nombre, func(t *testing.T) {
			c := nuevoCt(t)
			id := armar(c)
			c.Reloj.Avanzar(48 * time.Hour)
			c.enARCA(3, 150000, fiscaltest.Ahora)
			if _, err := c.recuperar(id, 3); !errors.Is(err, dominio.ErrNoDetenida) {
				t.Fatalf("= %v; quiero no_detenida", err)
			}
			c.exigirEstado(id, "PendienteCAE")
			c.sinAuditoria(servicio.AccionSerieDestrabada)
		})
	}
}

// RN-19: el que no tiene número espera a la factura trabada de su serie; no es un estado y no tiene acciones.
func TestPendientes_EsperaALaAnterior(t *testing.T) {
	c := nuevoCt(t)
	trabada := c.perdido() // con número y sin evento abierto
	sigue := c.nuevo(0, dniBueno)
	c.pedirEmision(sigue)
	p := c.pendientes()
	a, b := buscar(p, trabada), buscar(p, sigue)
	if a == nil || a.Motivo != "SERIE_TRABADA" || a.EsperaAID != nil {
		t.Fatalf("la trabada = %+v", a)
	}
	if b == nil || b.Motivo != "ESPERA_ANTERIOR" || b.EsperaAID == nil || *b.EsperaAID != trabada || len(b.Acciones) != 0 || b.Reintentable {
		t.Fatalf("la que sigue = %+v; quiero ESPERA_ANTERIOR sin acciones", b)
	}
}

// RN-09 7.4: las ventas sin factura dicen cuánto y de qué, y las descartadas siguen a la vista 30 días con su motivo.
func TestPendientes_DescartadosYSinFactura(t *testing.T) {
	c := nuevoCt(t)
	id := c.rechazado(dniBueno)
	if _, err := c.svc.Descartar(c.Ctx, id, servicio.PedidoDescarte{PIN: fiscaltest.PIN, Motivo: "cobro duplicado"}); err != nil {
		t.Fatal(err)
	}
	d := c.pendientes().Descartados
	if len(d) != 1 || d[0].ComprobanteID != id || d[0].Motivo != "cobro duplicado" || d[0].MontoCentavos != 150000 {
		t.Fatalf("descartados = %+v", d)
	}
	c.Reloj.Avanzar(31 * 24 * time.Hour)
	if d := c.pendientes().Descartados; len(d) != 0 {
		t.Errorf("a los 31 días = %+v; quiero ninguno", d)
	}
}

// RN-04 ADR 0096: un cobro de cuenta en efectivo con factura pedida que espera se lista con su importe, sin tapar lo demás.
func TestPendientes_CobroDeCuentaEnEfectivoEnEspera(t *testing.T) {
	c := nuevoCt(t)
	pago := c.NuevoPagoCCEfectivo(cuitB, 500_000)
	c.imputarCC(pago, 500_000, 1)
	c.SinPuntoVenta(cuitB)
	v := c.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 100_000, Cuit: cuitB})
	c.pedirVenta(v.ID, nil)
	c.procesar()
	c.publicar(servicio.EventoCobroCCFacturacionPedida, map[string]any{"pago_id": pago})
	c.procesar()
	evs := c.pendientes().Eventos
	if len(evs) != 2 {
		t.Fatalf("eventos = %+v; quiero la venta y el cobro de cuenta", evs)
	}
	if e := evs[1]; e.PagoID == nil || *e.PagoID != pago || e.Medio != "Efectivo" || e.MontoCentavos != 500_000 || e.CuentaNombre != nil {
		t.Errorf("cobro de cuenta = %+v; quiero Efectivo por 500000 sin cuenta", e)
	}
}

// RN-04: el pedido de una venta solo en efectivo, sin nada para facturar, no tira abajo la lista.
func TestPendientes_VentaSoloEnEfectivoEnReintento(t *testing.T) {
	c := nuevoCt(t)
	v := c.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "EFECTIVO", Monto: 100_000})
	ev := c.pedirVenta(v.ID, nil)
	c.SQL(`UPDATE outbox SET intentos = 1, ultimo_error = 'x' WHERE id = ?`, ev)
	evs := c.pendientes().Eventos
	if len(evs) != 1 || evs[0].Medio != "" || evs[0].MontoCentavos != 0 || evs[0].CuentaNombre != nil {
		t.Fatalf("eventos = %+v; quiero el pedido sin importe", evs)
	}
}

// B-055: un pedido de factura dañado no se lee en silencio como ceros: queda en el registro y la lista sale igual.
func TestPendientes_PedidoDanadoQuedaRegistrado_B055(t *testing.T) {
	c := nuevoCt(t)
	c.SQL(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, ultimo_error, created_at)
		VALUES (?, '{"venta_id":"roto"}', 'ERROR', 5, ?, 'x', ?)`, servicio.EventoVentaFacturacionPedida,
		db.Fecha(c.Reloj.Ahora()), db.Fecha(c.Reloj.Ahora()))
	var registro strings.Builder
	antes := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&registro, nil)))
	defer slog.SetDefault(antes)
	if p := c.pendientes(); len(p.Eventos) != 1 {
		t.Fatalf("eventos = %+v; quiero el dañado igual en la lista", p.Eventos)
	}
	if !strings.Contains(registro.String(), "está dañado") {
		t.Errorf("registro = %q; quiero el aviso del pedido dañado", registro.String())
	}
}
