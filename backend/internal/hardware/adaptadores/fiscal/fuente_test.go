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
	"log/slog"
	"strings"
	"sync"
	"testing"

	fiscaldominio "pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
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
	if !strings.HasPrefix(d.URLQR, "https://www.afip.gob.ar/fe/qr/?p=") {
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
	if _, err := x.f.Factura(t.Context(), cid); err == nil {
		t.Error("Factura de un PendienteCAE tiene que fallar")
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

// RF-55 RN-13 (revisión F4 ronda 1, datos 1): el estado del evento y la lista salen del mismo snapshot. Con el evento
// PROCESADO el comprobante ya tiene su CAE: nunca "resuelta" con pendientes. (Prueba de carrera: con lecturas
// separadas y la lista primero, falla de vez en cuando.)
func TestFuente_EventoYListaDelMismoSnapshot(t *testing.T) {
	x := nuevoFx(t)
	const n = 200
	type par struct{ cid, venta, ev int64 }
	var ps []par
	for range n {
		cid, venta := x.comprobante(fiscaltest.DatosComprobante{})
		ps = append(ps, par{cid, venta, x.publicar("VentaFacturacionPedida", map[string]any{"venta_id": venta})})
	}
	hecho := make(chan struct{})
	go func() {
		defer close(hecho)
		for i, p := range ps {
			err := x.Base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
				if _, err := tx.ExecContext(t.Context(), `UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = '2026-12-05' WHERE id = ?`, i+1, p.cid); err != nil {
					return err
				}
				if _, err := tx.ExecContext(t.Context(), `UPDATE comprobante_fiscal SET cae = '74123456789012', cae_vto = '2026-12-15', estado = 'FacturadaCAE' WHERE id = ?`, p.cid); err != nil {
					return err
				}
				_, err := tx.ExecContext(t.Context(), `UPDATE outbox SET estado = 'PROCESADO', procesado_en = created_at WHERE id = ?`, p.ev)
				return err
			})
			if err != nil {
				t.Error(err)
				return
			}
		}
	}()
	var lectores sync.WaitGroup
	for range 4 {
		lectores.Add(1)
		go func() {
			defer lectores.Done()
			for fin := false; !fin; {
				select {
				case <-hecho:
					fin = true
				default:
				}
				for _, p := range ps {
					r, err := x.f.FacturasDeVenta(t.Context(), p.venta, p.ev)
					if err != nil {
						t.Error(err)
						return
					}
					if r.Resuelta && (r.Pendientes > 0 || len(r.Facturas) == 0) {
						t.Errorf("venta %d: resuelta pero con la lista vieja: %+v", p.venta, r)
						return
					}
				}
			}
		}()
	}
	lectores.Wait()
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
