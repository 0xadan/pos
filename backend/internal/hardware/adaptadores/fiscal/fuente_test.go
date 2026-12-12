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
	"log/slog"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
	hwfiscal "pos/backend/internal/hardware/adaptadores/fiscal"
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
