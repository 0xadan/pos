// RF-81 RF-38 RN-21 RN-04 RN-16 ADR 0044 CP-11 @PC-3 HU-08 (T-PC3-11, tanda 1): Nota de Crédito C de un cobro recibido desde la
// pantalla de cobros (PIN + auditoría). Mismo entorno que facturacion_cobro_test.go; ARCA no se llama (la NC sale por el outbox).
//
// Símbolos nuevos (fiscal/servicio):
//
//	type PedidoNCCobro struct{ PIN registro.Secreto; MontoCentavos dinero.Centavos }  // 0 = total (el saldo que queda)
//	type ResultadoNCCobro struct{ NCID int64; MontoCentavos dinero.Centavos }
//	(*Servicio).NotaCreditoCobro(ctx, cobroID int64, p PedidoNCCobro) (ResultadoNCCobro, error)
//	const AccionNotaCreditoCobro = "NOTA_CREDITO_COBRO" (en servicio.Acciones())
//	La NC se crea con InsertarNC copiando cobro_recibido_id de la factura (venta_id NULL), PendienteCAE, y publica
//	ComprobanteEmisionPedida en la misma transacción. Códigos de error (*dominio.Error): datos_invalidos (monto <= 0 o > saldo,
//	nc_supera_saldo), cobro_sin_factura (no hay comprobante con cobro_recibido_id), nc_por_devolucion (la factura es de la
//	venta vinculada: la NC sale solo por la devolución, ADR 0044), y los ya existentes comprobante_pendiente, comprobante_rechazado
//	y nc_pendiente.
package servicio_test

import (
	"errors"
	"strings"
	"testing"

	fiscalsqlite "pos/backend/internal/fiscal/adaptadores/sqlite"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

type fzn struct {
	*fzc
}

func nuevoFzn(t *testing.T) *fzn {
	t.Helper()
	f := &fzn{fzc: nuevoFzc(t)}
	pol, err := dominio.NuevaPolitica("digitales")
	if err != nil {
		t.Fatal(err)
	}
	f.Svc.ConFacturacionNC(servicio.NuevoManejadorFacturacion(f.Base, pol, f.o, f.Reloj), f.o)
	return f
}

// facturado deja un cobro AFacturar con su Factura C (FacturadaCAE, nº 1) por $13.000 y devuelve (cobro, factura).
func (f *fzn) facturado() (cobro, fac int64) {
	f.T.Helper()
	cobro = f.cvu(montoCobroFx)
	f.pedirCobro(cobro, false, topeCobroFx)
	f.procesar()
	if err := f.Base.Lector().QueryRowContext(f.T.Context(), `SELECT id FROM comprobante_fiscal WHERE cobro_recibido_id = ?`, cobro).Scan(&fac); err != nil {
		f.T.Fatal(err)
	}
	f.Facturar(fac, 1)
	return cobro, fac
}

func (f *fzn) nc(cobro int64, monto int64, pin string) (servicio.ResultadoNCCobro, error) {
	f.T.Helper()
	return f.Svc.NotaCreditoCobro(f.Ctx, cobro, servicio.PedidoNCCobro{PIN: registroSecreto(pin), MontoCentavos: dineroCentavos(monto)})
}

func (f *fzn) exigirSinNC() {
	f.T.Helper()
	if n := f.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 13`); n != 0 {
		f.T.Errorf("NC creadas = %d; quiero 0", n)
	}
}

func (f *fzn) auditNC() int {
	return f.Contar(`SELECT count(*) FROM log_auditoria WHERE accion = ?`, servicio.AccionNotaCreditoCobro)
}

// RF-81 CP-11: NC total (monto 0): por todo el saldo, asociada a la factura, del mismo CUIT/PV/receptor, sin venta ni pago,
// con el cobro_recibido_id de la factura; PendienteCAE, un pedido de emisión y una auditoría.
func TestNCCobroRecibido_Total(t *testing.T) {
	f := nuevoFzn(t)
	cobro, fac := f.facturado()
	emisionesAntes := len(f.emisiones())
	r, err := f.nc(cobro, 0, string(fiscaltest.PIN))
	if err != nil || r.MontoCentavos != montoCobroFx {
		t.Fatalf("NotaCreditoCobro = (%+v, %v); quiero la NC por $13.000", r, err)
	}
	var tipo, pv, doc, cond int
	var cuit, estado, nro string
	var monto, asoc int64
	var venta, pago, cr *int64
	if err := f.Base.Lector().QueryRowContext(f.T.Context(), `SELECT tipo_cbte, punto_venta, cuit, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, cbte_asociado_id, estado, venta_id, pago_id, cobro_recibido_id FROM comprobante_fiscal WHERE id = ?`, r.NCID).
		Scan(&tipo, &pv, &cuit, &doc, &nro, &cond, &monto, &asoc, &estado, &venta, &pago, &cr); err != nil {
		t.Fatal(err)
	}
	if tipo != 13 || pv != 3 || cuit != cuitB || doc != 99 || nro != "0" || cond != 5 || monto != montoCobroFx || asoc != fac ||
		estado != "PendienteCAE" || venta != nil || pago != nil || cr == nil || *cr != cobro {
		t.Errorf("NC = tipo %d PV %d CUIT %s receptor %d/%s/%d $%d asociada %d %s venta %v pago %v cobro %v; quiero la NC C del cobro %d",
			tipo, pv, cuit, doc, nro, cond, monto, asoc, estado, venta, pago, cr, cobro)
	}
	em := f.emisiones()
	if len(em) != emisionesAntes+1 || em[len(em)-1] != r.NCID {
		t.Errorf("emisiones = %v; quiero un pedido más, el de la NC %d", em, r.NCID)
	}
	if f.auditNC() != 1 {
		t.Errorf("auditorías NOTA_CREDITO_COBRO = %d; quiero 1", f.auditNC())
	}
}

// RF-38 ADR 0044: parcial, suma exacta y tope: $5.000 + $8.000 = $13.000; un centavo más no entra.
func TestNCCobroRecibido_ParcialYTope(t *testing.T) {
	f := nuevoFzn(t)
	cobro, _ := f.facturado()
	if _, err := f.nc(cobro, 500_000, string(fiscaltest.PIN)); err != nil {
		t.Fatalf("NC parcial de $5.000: %v", err)
	}
	if _, err := f.nc(cobro, 800_001, string(fiscaltest.PIN)); err == nil {
		t.Fatal("aceptó una NC que deja la suma en $13.000,01")
	}
	// La primera NC todavía no tiene CAE: la segunda choca con «NC pendiente» antes que con el saldo.
	if _, err := f.nc(cobro, 800_000, string(fiscaltest.PIN)); !errors.Is(err, servicio.ErrNCPendiente) {
		t.Fatalf("con una NC esperando el CAE = %v; quiero ErrNCPendiente", err)
	}
}

func TestNCCobroRecibido_SaldoExactoConNCConCAE(t *testing.T) {
	f := nuevoFzn(t)
	cobro, fac := f.facturado()
	n1 := f.NuevaNC(fac, 500_000) // misma fila que la de la pantalla pero por fixture: sirve para el saldo
	f.SQL(`UPDATE comprobante_fiscal SET cobro_recibido_id = ?, venta_id = NULL WHERE id = ?`, cobro, n1)
	f.Facturar(n1, 1)
	f.SQL(`UPDATE comprobante_fiscal SET estado = 'ConNCParcial' WHERE id = ?`, fac)
	if _, err := f.nc(cobro, 800_001, string(fiscaltest.PIN)); err == nil {
		t.Fatal("aceptó una NC por encima del saldo ($8.000,01 sobre $8.000)")
	}
	if code := func() string { _, err := f.nc(cobro, -5, string(fiscaltest.PIN)); return codigoDe(t, err) }(); code != dominio.CodigoDatosInvalidos {
		t.Errorf("monto negativo = %s; quiero datos_invalidos", code)
	}
	if _, err := f.nc(cobro, 800_000, string(fiscaltest.PIN)); err != nil {
		t.Errorf("NC por el saldo exacto: %v", err)
	}
}

// RN-21: PIN malo o ausente no crea la NC ni audita.
func TestNCCobroRecibido_PIN(t *testing.T) {
	f := nuevoFzn(t)
	cobro, _ := f.facturado()
	if _, err := f.nc(cobro, 0, "0000"); !errors.Is(err, dominio.ErrPINIncorrecto) {
		t.Errorf("PIN malo = %v", err)
	}
	if _, err := f.nc(cobro, 0, ""); !errors.Is(err, dominio.ErrPINRequerido) {
		t.Errorf("sin PIN = %v", err)
	}
	f.exigirSinNC()
	if f.auditNC() != 0 {
		t.Errorf("auditorías = %d; quiero 0", f.auditNC())
	}
}

// ADR 0044 (bloqueos): factura en trámite o rechazada, y cobro sin factura.
func TestNCCobroRecibido_Bloqueos(t *testing.T) {
	t.Run("factura en trámite", func(t *testing.T) {
		f := nuevoFzn(t)
		cobro := f.cvu(montoCobroFx)
		f.pedirCobro(cobro, false, topeCobroFx)
		f.procesar()
		if _, err := f.nc(cobro, 0, string(fiscaltest.PIN)); !errors.Is(err, servicio.ErrComprobantePendiente) {
			t.Errorf("= %v; quiero ErrComprobantePendiente", err)
		}
		f.exigirSinNC()
	})
	t.Run("factura rechazada", func(t *testing.T) {
		f := nuevoFzn(t)
		cobro := f.cvu(montoCobroFx)
		f.pedirCobro(cobro, false, topeCobroFx)
		f.procesar()
		f.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE cobro_recibido_id = ?`, cobro)
		if _, err := f.nc(cobro, 0, string(fiscaltest.PIN)); !errors.Is(err, servicio.ErrComprobanteRechazado) {
			t.Errorf("= %v; quiero ErrComprobanteRechazado", err)
		}
		f.exigirSinNC()
	})
	// RN-23 ADR 0044 (T1): otra NC del mismo cobro rechazada traba una NC nueva.
	t.Run("otra NC del cobro rechazada", func(t *testing.T) {
		f := nuevoFzn(t)
		cobro, fac := f.facturado()
		nc := f.NuevaNC(fac, 500_000)
		f.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, nc)
		antes := f.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 13`)
		if _, err := f.nc(cobro, 0, string(fiscaltest.PIN)); !errors.Is(err, servicio.ErrComprobanteRechazado) {
			t.Errorf("= %v; quiero ErrComprobanteRechazado", err)
		}
		if n := f.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 13`); n != antes {
			t.Errorf("NC = %d; quiero %d", n, antes)
		}
	})
	t.Run("cobro sin factura", func(t *testing.T) {
		f := nuevoFzn(t)
		cobro := f.cvu(montoCobroFx)
		if _, err := f.nc(cobro, 0, string(fiscaltest.PIN)); codigoDe(t, err) != "cobro_sin_factura" {
			t.Errorf("= %v; quiero cobro_sin_factura", err)
		}
		if _, err := f.nc(9999, 0, string(fiscaltest.PIN)); err == nil {
			t.Error("un cobro inexistente debería fallar")
		}
		f.exigirSinNC()
	})
	t.Run("la factura es de la venta vinculada", func(t *testing.T) {
		f := nuevoFzn(t)
		fac := f.NuevoComprobante(cuitB, fiscaltest.DatosComprobante{Monto: montoCobroFx})
		f.Facturar(fac, 1)
		cobro := f.cobro("TRANSFERENCIA_CVU", "ARevisar", montoCobroFx, f.Reloj.Ahora())
		f.SQL(`UPDATE cobro_recibido SET pago_id = (SELECT pago_id FROM comprobante_fiscal WHERE id = ?) WHERE id = ?`, fac, cobro)
		if _, err := f.nc(cobro, 0, string(fiscaltest.PIN)); codigoDe(t, err) != "nc_por_devolucion" {
			t.Errorf("= %v; quiero nc_por_devolucion (la NC sale solo por la devolución)", err)
		}
		f.exigirSinNC()
	})
}

// Ayudas de conversión para mantener los parámetros del helper como tipos simples.
func registroSecreto(s string) registro.Secreto { return registro.Secreto(s) }
func dineroCentavos(n int64) dinero.Centavos    { return dinero.Centavos(n) }

// RF-81 RN-21: el motivo de la NC es opcional y queda en la auditoría; de más de 200 letras no pasa.
func TestNCCobroRecibido_Motivo(t *testing.T) {
	f := nuevoFzn(t)
	cobro, _ := f.facturado()
	p := servicio.PedidoNCCobro{PIN: fiscaltest.PIN, Motivo: strings.Repeat("x", 201)}
	if _, err := f.Svc.NotaCreditoCobro(f.Ctx, cobro, p); err == nil {
		t.Fatal("motivo largo sin error")
	}
	f.exigirSinNC()
	p.Motivo = "Se devolvió la plata"
	if _, err := f.Svc.NotaCreditoCobro(f.Ctx, cobro, p); err != nil {
		t.Fatal(err)
	}
	if n := f.Contar(`SELECT count(*) FROM log_auditoria WHERE accion = ? AND json_extract(detalle_json, '$.motivo') = ?`,
		servicio.AccionNotaCreditoCobro, p.Motivo); n != 1 {
		t.Errorf("auditorías con motivo = %d; quiero 1", n)
	}
}

// RF-38, ADR 0093: la NC por la ruta de cobros sobre un cobro ligado a una venta cuenta como ya descontada: una
// devolución posterior no pide esa parte de nuevo.
func TestNCCobroVinculado_CuentaComoAbsorbido(t *testing.T) {
	f := nuevoFzn(t)
	cobro, _ := f.facturado()
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: montoCobroFx, Cuit: cuitB})
	f.SQL(`UPDATE cobro_recibido SET pago_id = ? WHERE id = ?`, v.Pagos[0], cobro)
	if _, err := f.nc(cobro, 300_000, string(fiscaltest.PIN)); err != nil {
		t.Fatal(err)
	}
	d, err := fiscalsqlite.NuevoRepositorio(f.Base, nil).LeerNC(f.Ctx, f.Base.Lector(), v.ID)
	if err != nil || len(d.Facturas) != 1 || d.Facturas[0].Absorbido != 300_000 {
		t.Fatalf("facturas = %+v, %v; quiero Absorbido 300000", d.Facturas, err)
	}
}
