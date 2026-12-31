// RF-55 RN-04 RN-13 11.1 CP-23 @PC-3 (T-PC3-06): adaptador que da a hardware las facturas de una venta.
//
// Contrato que asumen estas pruebas (package fiscal de hardware/adaptadores):
//
//	func Nuevo(b *db.Base, svc *fiscalservicio.Servicio) *Fuente
//	*Fuente implementa hardware/servicio.FuenteFacturas y RegistroEntrega (MarcarImpresos delega en svc).
//
// FacturasDeVenta(ctx, ventaID, facturacionEventoID):
//   - Facturas: solo comprobantes tipo 11 con CAE, por id; Datos sin Comercio; NumeroTicket = venta.numero_ticket;
//     emisor de cuit_monotributo (razón social, CUIT, IIBB, domicilio, inicio); receptor tal cual el comprobante;
//     CondicionIVA = nombre (caché arca_condicion_iva o respaldo, NombreCondicionIVA); URLQR = fiscal/dominio.URLQR.
//   - Pendientes: comprobantes en PendienteCAE de la venta.
//   - Resuelta: facturacionEventoID == 0 -> true (reimpresión: no hay evento que esperar); si no, outbox.EstaProcesado.
//   - ConError: algún PendienteCAE de la venta con intentos > 0 (incierto o fallido) o el evento de facturación con ultimo_error.
//
// Factura(ctx, comprobanteID): una factura con CAE; error si no tiene CAE o no existe.
package fiscal_test

import (
	"bytes"
	"database/sql"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/adaptadores/falso"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	hwfiscal "pos/backend/internal/hardware/adaptadores/fiscal"
	hwdominio "pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
)

var (
	_ servicio.FuenteFacturas  = (*hwfiscal.Fuente)(nil)
	_ servicio.RegistroEntrega = (*hwfiscal.Fuente)(nil)
)

type fx struct {
	*fiscaltest.Entorno
	f *hwfiscal.Fuente
}

func nuevoFx(t *testing.T) *fx {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	e.SQL(`UPDATE cuit_monotributo SET domicilio = 'Calle Falsa 123, Peñaflor', iibb = '901-123456-7', inicio_actividades = '2019-03-01' WHERE cuit = ?`, fiscaltest.CuitA)
	return &fx{Entorno: e, f: hwfiscal.Nuevo(e.Base, e.Svc)}
}

func (x *fx) comprobante(d fiscaltest.DatosComprobante) (cid, venta int64) {
	x.T.Helper()
	cid = x.NuevoComprobante(fiscaltest.CuitA, d)
	if err := x.Base.Lector().QueryRowContext(x.T.Context(), `SELECT venta_id FROM comprobante_fiscal WHERE id = ?`, cid).Scan(&venta); err != nil {
		x.T.Fatal(err)
	}
	return
}

func (x *fx) facturar(cid, numero int64) {
	x.T.Helper()
	x.SQL(`UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = '2026-12-05' WHERE id = ?`, numero, cid)
	x.SQL(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = '70123456789012', cae_vto = '2026-12-15' WHERE id = ?`, cid)
}

// RF-55 11.1 CP-23: los datos de la factura salen del comprobante, del emisor y del ticket.
func TestFuente_DatosDeLaFactura(t *testing.T) {
	x := nuevoFx(t)
	cid, venta := x.comprobante(fiscaltest.DatosComprobante{Monto: 495000, DocTipo: 96, DocNro: 30123456})
	x.facturar(cid, 123)
	var ticket int64
	if err := x.Base.Lector().QueryRowContext(t.Context(), `SELECT numero_ticket FROM venta WHERE id = ?`, venta).Scan(&ticket); err != nil {
		t.Fatal(err)
	}

	r, err := x.f.FacturasDeVenta(t.Context(), venta, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Resuelta || r.Pendientes != 0 || r.ConError || len(r.Facturas) != 1 {
		t.Fatalf("FacturasDeVenta = %+v; quiero resuelta, 0 pendientes, 1 factura", r)
	}
	f := r.Facturas[0]
	d := f.Datos
	if f.ComprobanteID != cid || d.RazonSocial != "Almacén de prueba" || d.CUIT != fiscaltest.CuitA || d.IIBB != "901-123456-7" ||
		d.Domicilio != "Calle Falsa 123, Peñaflor" || d.InicioActividades != "2019-03-01" ||
		d.PuntoVenta != 2 || d.Numero != 123 || d.DocTipo != 96 || d.DocNro != 30123456 ||
		d.CondicionIVAID != 5 || d.CondicionIVA != "Consumidor Final" || d.NumeroTicket != ticket ||
		d.MontoCentavos != 495000 || d.CAE != "70123456789012" || d.CAEVto != "2026-12-15" {
		t.Errorf("datos de la factura = %+v (ticket %d)", d, ticket)
	}
	if d.FechaCbte.Format("2006-01-02") != "2026-12-05" {
		t.Errorf("fecha = %v", d.FechaCbte)
	}
	if !strings.HasPrefix(d.URLQR, "https://www.arca.gob.ar/fe/qr/?p=") {
		t.Errorf("URLQR = %q", d.URLQR)
	}
	if d.Comercio.NombreFantasia != "" {
		t.Error("el comercio lo completa el manejador, no el adaptador")
	}
	uno, err := x.f.Factura(t.Context(), cid)
	if err != nil || uno.ComprobanteID != cid || uno.Datos.Numero != 123 {
		t.Errorf("Factura(%d) = %+v, %v", cid, uno, err)
	}
}

// RF-55 (auditoría M174): solo en producción la factura sale sin la marca de prueba.
func TestFuente_MarcaDePrueba(t *testing.T) {
	x := nuevoFx(t)
	cid, venta := x.comprobante(fiscaltest.DatosComprobante{})
	x.facturar(cid, 123)
	for modo, prueba := range map[string]bool{
		fiscaldominio.EntornoProduccion: false, fiscaldominio.EntornoHomologacion: true, fiscaldominio.EntornoFalso: true,
	} {
		f := hwfiscal.Nuevo(x.Base, x.Svc).EnEntorno(modo)
		r, err := f.FacturasDeVenta(t.Context(), venta, 0)
		if err != nil || len(r.Facturas) != 1 || r.Facturas[0].Datos.Prueba != prueba {
			t.Errorf("%s: facturas = %+v, %v; quiero Prueba = %v", modo, r.Facturas, err, prueba)
		}
		if uno, err := f.Factura(t.Context(), cid); err != nil || uno.Datos.Prueba != prueba {
			t.Errorf("%s: Factura = %+v, %v; quiero Prueba = %v", modo, uno, err, prueba)
		}
	}
}

// RN-13 dec. 7: pendientes, resuelta y error previo.
func TestFuente_EstadoDeLaFacturacion(t *testing.T) {
	x := nuevoFx(t)
	cid, venta := x.comprobante(fiscaltest.DatosComprobante{})
	// El evento de facturación sin terminar.
	var ev int64
	if err := x.Base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		var err error
		ev, err = outbox.Nuevo(x.Base, x.Reloj, slog.Default()).Publicar(t.Context(), tx, "VentaFacturacionPedida", map[string]any{"venta_id": venta})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	r, _ := x.f.FacturasDeVenta(t.Context(), venta, ev)
	if r.Resuelta || r.Pendientes != 1 || r.ConError || len(r.Facturas) != 0 {
		t.Errorf("pendiente = %+v; quiero sin resolver, 1 pendiente, sin error, sin facturas", r)
	}
	// Reimpresión (sin evento): Resuelta, pero el pendiente sigue contando (leyenda).
	if r, _ := x.f.FacturasDeVenta(t.Context(), venta, 0); !r.Resuelta || r.Pendientes != 1 {
		t.Errorf("reimpresión = %+v; quiero resuelta con 1 pendiente (enmienda 4)", r)
	}
	// Intento fallido o incierto: ConError.
	x.SQL(`UPDATE comprobante_fiscal SET intentos = 1 WHERE id = ?`, cid)
	if r, _ := x.f.FacturasDeVenta(t.Context(), venta, ev); !r.ConError {
		t.Errorf("con intentos > 0 tiene que dar ConError: %+v", r)
	}
	x.SQL(`UPDATE comprobante_fiscal SET intentos = 0 WHERE id = ?`, cid)
	x.SQL(`UPDATE outbox SET ultimo_error = 'arca_no_disponible' WHERE id = ?`, ev)
	if r, _ := x.f.FacturasDeVenta(t.Context(), venta, ev); !r.ConError {
		t.Errorf("con ultimo_error en el evento tiene que dar ConError: %+v", r)
	}
	// Resuelto con CAE.
	x.facturar(cid, 7)
	x.SQL(`UPDATE outbox SET estado = 'PROCESADO', procesado_en = created_at WHERE id = ?`, ev)
	r, _ = x.f.FacturasDeVenta(t.Context(), venta, ev)
	if !r.Resuelta || r.Pendientes != 0 || len(r.Facturas) != 1 {
		t.Errorf("resuelto = %+v", r)
	}
}

// RF-55: sin CAE no hay factura que imprimir.
func TestFuente_FacturaSinCAE(t *testing.T) {
	x := nuevoFx(t)
	cid, _ := x.comprobante(fiscaltest.DatosComprobante{})
	if _, err := x.f.Factura(t.Context(), cid); !errors.Is(err, hwdominio.ErrFacturaSinCAE) {
		t.Errorf("Factura de un PendienteCAE: %v; quiero hwdominio.ErrFacturaSinCAE (el manejador no reintenta con ese)", err)
	}
	if _, err := x.f.Factura(t.Context(), 9999); err == nil {
		t.Error("Factura inexistente tiene que fallar")
	}
}

func (x *fx) publicar(evento string, payload any) int64 {
	x.T.Helper()
	var id int64
	if err := x.Base.EnTransaccion(x.T.Context(), func(tx db.Ejecutor) error {
		var err error
		id, err = outbox.Nuevo(x.Base, x.Reloj, slog.Default()).Publicar(x.T.Context(), tx, evento, payload)
		return err
	}); err != nil {
		x.T.Fatal(err)
	}
	return id
}

// RF-55 RN-13 (revisión F4 ronda 1, fiscal 2): una falla de la emisión previa a reservar el número (TA, último
// autorizado, serie ocupada) queda en el evento ComprobanteEmisionPedida y también da ConError.
func TestFuente_ConErrorPorFallaPreviaAReservarElNumero(t *testing.T) {
	x := nuevoFx(t)
	cid, venta := x.comprobante(fiscaltest.DatosComprobante{})
	ev := x.publicar("VentaFacturacionPedida", map[string]any{"venta_id": venta})
	emi := x.publicar("ComprobanteEmisionPedida", map[string]int64{"comprobante_id": cid})
	if r, _ := x.f.FacturasDeVenta(t.Context(), venta, ev); r.ConError {
		t.Fatalf("sin falla no tiene que dar ConError: %+v", r)
	}
	// Otro comprobante con falla no contagia a esta venta.
	_, otraVenta := x.comprobante(fiscaltest.DatosComprobante{})
	_ = otraVenta
	x.SQL(`UPDATE outbox SET ultimo_error = 'arca_no_disponible', intentos = 1 WHERE id = ?`, emi)
	if r, _ := x.f.FacturasDeVenta(t.Context(), venta, ev); !r.ConError || r.Pendientes != 1 {
		t.Errorf("con falla en el evento de emisión tiene que dar ConError: %+v", r)
	}
	x.SQL(`UPDATE outbox SET ultimo_error = NULL, intentos = 2 WHERE id = ?`, emi)
	if r, _ := x.f.FacturasDeVenta(t.Context(), venta, ev); !r.ConError {
		t.Errorf("con intentos > 0 en el evento de emisión tiene que dar ConError: %+v", r)
	}
	x.SQL(`UPDATE outbox SET intentos = 0, estado = 'ERROR' WHERE id = ?`, emi)
	if r, _ := x.f.FacturasDeVenta(t.Context(), venta, ev); !r.ConError {
		t.Errorf("con el evento de emisión en ERROR tiene que dar ConError: %+v", r)
	}
	if r, _ := x.f.FacturasDeVenta(t.Context(), otraVenta, ev); r.ConError {
		t.Errorf("la falla de otra venta no cuenta: %+v", r)
	}
}

// RN-13, ADR 0074: con la emisión en otro carril, el ticket puede mirar mientras ARCA contesta. El primer intento EN
// CURSO no es una falla (se sigue esperando el CAE); un reintento en curso, sí.
func TestFuente_EmisionEnCursoNoEsFalla(t *testing.T) {
	x := nuevoFx(t)
	cid, venta := x.comprobante(fiscaltest.DatosComprobante{})
	ev := x.publicar("ComprobanteEmisionPedida", map[string]any{"comprobante_id": cid})
	for _, c := range []struct {
		estado   string
		intentos int
		conError bool
	}{
		{"PENDIENTE", 0, false},
		{"EN_PROCESO", 1, false},
		{"PENDIENTE", 1, true},
		{"EN_PROCESO", 2, true},
		{"ERROR", 1, true},
	} {
		x.SQL(`UPDATE outbox SET estado = ?, intentos = ? WHERE id = ?`, c.estado, c.intentos, ev)
		r, err := x.f.FacturasDeVenta(t.Context(), venta, 0)
		if err != nil {
			t.Fatal(err)
		}
		if r.ConError != c.conError || r.Pendientes != 1 {
			t.Errorf("%s con %d intentos: ConError = %v, Pendientes = %d; quiero %v y 1", c.estado, c.intentos, r.ConError, r.Pendientes, c.conError)
		}
	}
}

// RF-55 RN-13 (revisión F4 ronda 1, datos 1; ronda 3): el estado del evento y la lista salen del mismo snapshot. El
// gancho cierra la facturación (CAE + evento PROCESADO) justo entre las dos lecturas, de forma determinista: la
// venta nunca puede salir "resuelta" con la lista vieja (pendientes o sin facturas).
func TestFuente_EventoYListaDelMismoSnapshot(t *testing.T) {
	x := nuevoFx(t)
	cid, venta := x.comprobante(fiscaltest.DatosComprobante{})
	ev := x.publicar("VentaFacturacionPedida", map[string]any{"venta_id": venta})
	hecho := false
	f := hwfiscal.Nuevo(x.Base, x.Svc).ConGancho(func(string) {
		if hecho {
			return
		}
		hecho = true
		x.SQL(`UPDATE comprobante_fiscal SET numero = 1, fecha_cbte = '2026-12-05' WHERE id = ?`, cid)
		x.SQL(`UPDATE comprobante_fiscal SET cae = '74123456789012', cae_vto = '2026-12-15', estado = 'FacturadaCAE' WHERE id = ?`, cid)
		x.SQL(`UPDATE outbox SET estado = 'PROCESADO', procesado_en = created_at WHERE id = ?`, ev)
	})
	r, err := f.FacturasDeVenta(t.Context(), venta, ev)
	if err != nil {
		t.Fatal(err)
	}
	if !hecho {
		t.Fatal("el gancho no corrió")
	}
	if r.Resuelta && (r.Pendientes > 0 || len(r.Facturas) == 0) {
		t.Errorf("resuelta pero con la lista vieja: %+v", r)
	}
	// Con la facturación ya cerrada, la lectura siguiente ve todo junto.
	r, err = f.FacturasDeVenta(t.Context(), venta, ev)
	if err != nil || !r.Resuelta || r.Pendientes != 0 || len(r.Facturas) != 1 {
		t.Errorf("después de cerrar: %+v, %v", r, err)
	}
}

// RF-55 RN-13 enmienda 3 (revisión F4 ronda 3): con la serie ocupada por un incierto de otra venta, el ticket no
// espera los 10 s: da ConError. Pasa por el ManejadorEmision y el outbox reales (que dejan el evento sin error).
func TestFuente_ConErrorConLaSerieOcupadaPorElOutbox(t *testing.T) {
	x := nuevoFx(t)
	ocupante, _ := x.comprobante(fiscaltest.DatosComprobante{})
	x.SQL(`UPDATE comprobante_fiscal SET numero = 7, fecha_cbte = '2026-12-05', intentos = 1 WHERE id = ?`, ocupante)
	cid, venta := x.comprobante(fiscaltest.DatosComprobante{})
	ev := x.publicar("VentaFacturacionPedida", map[string]any{"venta_id": venta})
	emi := x.publicar("ComprobanteEmisionPedida", map[string]int64{"comprobante_id": cid})

	cli := fiscalservicio.NuevoClienteWSFE(x.Base, x.Repo, x.TA, falso.NuevoWSFE())
	ob := outbox.Nuevo(x.Base, x.Reloj, slog.Default())
	fiscalservicio.NuevoManejadorEmision(fiscalservicio.NuevoEmisor(x.Base, x.Repo, cli, x.Reloj)).Registrar(ob)
	if _, err := ob.ProcesarUno(t.Context()); err != nil {
		t.Fatal(err)
	}
	// El outbox dejó el evento pendiente y sin error (SeguirEn): la serie ocupada es lo único que lo delata.
	var estado string
	var intentos int
	var ult sql.NullString
	if err := x.Base.Lector().QueryRowContext(t.Context(), `SELECT estado, intentos, ultimo_error FROM outbox WHERE id = ?`, emi).Scan(&estado, &intentos, &ult); err != nil {
		t.Fatal(err)
	}
	if estado != "PENDIENTE" || intentos != 0 || ult.Valid {
		t.Fatalf("evento de emisión = %s, intentos %d, error %v; quiero PENDIENTE sin intentos ni error (serie ocupada)", estado, intentos, ult)
	}
	if r, _ := x.f.FacturasDeVenta(t.Context(), venta, ev); !r.ConError || r.Pendientes != 1 {
		t.Errorf("con la serie ocupada tiene que dar ConError: %+v", r)
	}
}

// RF-55 11.1 (revisión F4 ronda 1, fiscal): la URL real de URLQR (unos 370 bytes) entra en MaxQR y sale en los bytes
// del GS ( k; si no, la línea del QR se omitiría sin error.
func TestFuente_URLRealDelQRSaleEnLaFactura(t *testing.T) {
	x := nuevoFx(t)
	cid, venta := x.comprobante(fiscaltest.DatosComprobante{})
	x.facturar(cid, 7)
	r, err := x.f.FacturasDeVenta(t.Context(), venta, 0)
	if err != nil || len(r.Facturas) != 1 {
		t.Fatalf("FacturasDeVenta = %+v, %v", r, err)
	}
	d := r.Facturas[0].Datos
	if !strings.HasPrefix(d.URLQR, fiscaldominio.URLBaseQR) {
		t.Fatalf("URLQR = %q; quiero la URL de ARCA", d.URLQR)
	}
	if len(d.URLQR) > hwdominio.MaxQR {
		t.Fatalf("la URL real mide %d y MaxQR es %d: el QR no saldría", len(d.URLQR), hwdominio.MaxQR)
	}
	d.Comercio = hwdominio.Comercio{}
	ls, err := hwdominio.ComponerFactura(d, 42)
	if err != nil {
		t.Fatal(err)
	}
	if ult := ls[len(ls)-1]; ult.QR != d.URLQR {
		t.Errorf("la última línea no lleva el QR de la factura: %+v", ult)
	}
	b, err := hwdominio.ImpresoFactura(d, 42)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte(d.URLQR)) {
		t.Error("los bytes de la factura no llevan la URL del QR")
	}
}

// RN-13 ADR-0043 RN-09 @PC-3 (T-PC3-08): venta mixta con un pago omitido por falta de receptor (evento cerrado con
// omitido_receptor) y otro pago facturable sin CAE todavía: no es una falla (ConError false) y el ticket espera el CAE
// del otro pago; un cierre con otro código sí sigue siendo ConError.
func TestTicketOmitidoEsperaCAE(t *testing.T) {
	x := nuevoFx(t)
	cid, venta := x.comprobante(fiscaltest.DatosComprobante{}) // el pago facturable: PendienteCAE, intentos 0
	ev := x.publicar("VentaFacturacionPedida", map[string]any{"venta_id": venta})
	x.SQL(`UPDATE outbox SET estado = 'PROCESADO', procesado_en = created_at, ultimo_error = ? WHERE id = ?`, fiscaldominio.CierreOmitidoReceptor, ev)
	r, err := x.f.FacturasDeVenta(t.Context(), venta, ev)
	if err != nil {
		t.Fatal(err)
	}
	if r.ConError || !r.Resuelta || r.Pendientes != 1 || len(r.Facturas) != 0 {
		t.Errorf("con omitido = %+v; quiero sin error, evento resuelto y 1 pendiente (el ticket espera el CAE)", r)
	}
	x.facturar(cid, 7)
	if r, _ = x.f.FacturasDeVenta(t.Context(), venta, ev); r.ConError || r.Pendientes != 0 || len(r.Facturas) != 1 {
		t.Errorf("con el CAE = %+v; quiero la factura y sin error", r)
	}

	otro, venta2 := x.comprobante(fiscaltest.DatosComprobante{})
	_ = otro
	ev2 := x.publicar("VentaFacturacionPedida", map[string]any{"venta_id": venta2})
	x.SQL(`UPDATE outbox SET estado = 'PROCESADO', procesado_en = created_at, ultimo_error = 'arca_no_disponible' WHERE id = ?`, ev2)
	if r, _ = x.f.FacturasDeVenta(t.Context(), venta2, ev2); !r.ConError {
		t.Errorf("cierre con otro código = %+v; sigue siendo ConError", r)
	}
}

// RF-21 RF-55 (T-NUE-43): la factura de un cobro de cuenta sale por su pago, sin ticket.
func TestFuente_FacturasDePago(t *testing.T) {
	x := nuevoFx(t)
	pago := x.NuevoPagoCCEfectivo(fiscaltest.CuitA, 500000)
	x.SQL(`INSERT INTO comprobante_fiscal (pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at) VALUES (?, ?, 2, 11, 99, '0', 5, 500000, 'PendienteCAE', 0, ?, ?)`,
		pago, fiscaltest.CuitA, db.Fecha(x.Reloj.Ahora()), db.Fecha(x.Reloj.Ahora()))
	fv, err := x.f.FacturasDePago(t.Context(), pago, 0)
	if err != nil || fv.Pendientes != 1 || len(fv.Facturas) != 0 {
		t.Fatalf("sin CAE = %+v (%v)", fv, err)
	}
	var cid int64
	if err := x.Base.Lector().QueryRowContext(t.Context(), `SELECT id FROM comprobante_fiscal WHERE pago_id = ?`, pago).Scan(&cid); err != nil {
		t.Fatal(err)
	}
	x.facturar(cid, 77)
	fv, err = x.f.FacturasDePago(t.Context(), pago, 0)
	if err != nil || fv.Pendientes != 0 || len(fv.Facturas) != 1 || !fv.Resuelta {
		t.Fatalf("con CAE = %+v (%v)", fv, err)
	}
	b, err := hwdominio.ImpresoFactura(fv.Facturas[0].Datos, 42)
	if err != nil || bytes.Contains(b, []byte("Seg\xa3n ticket")) {
		t.Errorf("la factura de un cobro no nombra ningún ticket (%v)", err)
	}
}

// La factura avisa si ya figuraba entregada en papel (para marcar la copia del botón «Imprimir factura»).
func TestFuente_FacturaImpresa(t *testing.T) {
	x := nuevoFx(t)
	cid, _ := x.comprobante(fiscaltest.DatosComprobante{})
	x.facturar(cid, 7)
	for _, c := range []struct {
		entrega any
		quiero  bool
	}{{nil, false}, {"DIGITAL", false}, {"RECHAZADO", false}, {"IMPRESO", true}} {
		x.SQL(`UPDATE comprobante_fiscal SET entrega = ? WHERE id = ?`, c.entrega, cid)
		f, err := x.f.Factura(t.Context(), cid)
		if err != nil {
			t.Fatal(err)
		}
		if f.Impresa != c.quiero {
			t.Errorf("entrega %v: Impresa = %v; quiero %v", c.entrega, f.Impresa, c.quiero)
		}
	}
}
