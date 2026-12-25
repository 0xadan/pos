package servicio_test

import (
	"context"
	"testing"

	contdominio "pos/backend/internal/contabilidad/dominio"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

type entornoFiado struct {
	*entornoNC
	cliente int64
	clave   int
}

func nuevoEntornoFiado(t *testing.T) *entornoFiado {
	t.Helper()
	e := &entornoFiado{entornoNC: nuevoEntornoNC(t, true)}
	e.cont.ConOutbox(e.outbox).ConReceptorCC(
		func() dinero.Centavos { return 10_000_000_00 }, fiscaldominio.ExigeIdentificacion,
		func(context.Context, db.Ejecutor, contdominio.ReceptorCC) error { return nil })
	c, err := e.cont.CrearCliente(conCaja(t), contdominio.DatosCliente{Nombre: "Juan", LimiteCentavos: 10_000_000})
	if err != nil {
		t.Fatal(err)
	}
	e.cliente = c.ID
	return e
}

// fiar vende un queso de $3.000 fiado, con o sin C, y deja salir lo que haya que facturar.
func (e *entornoFiado) fiar(conC bool) int64 {
	e.t.Helper()
	e.escanear(e.codigo(queso.Nombre, queso.Precio), 1)
	if _, err := e.pos.AsignarCliente(conCaja(e.t), &e.cliente); err != nil {
		e.t.Fatal(err)
	}
	ped := servicio.CobrarPedido{Tramos: []dominio.TramoCobro{{Medio: dominio.MedioFiado, MontoCentavos: 300_000}},
		PIN: registro.Secreto(pinDuenoPrueba)}
	if conC {
		if _, err := e.pos.AlternarFactura(conCaja(e.t), true); err != nil {
			e.t.Fatal(err)
		}
		ped.Receptor = dni()
	}
	res, err := e.pos.CobrarTicket(conCaja(e.t), ped)
	if err != nil {
		e.t.Fatal(err)
	}
	e.drenar()
	return res.Venta.ID
}

// pagar cobra la cuenta por transferencia y devuelve lo que se facturó de ese cobro.
func (e *entornoFiado) pagar(monto int64, aFavor bool) (factura, facturado int64) {
	e.t.Helper()
	e.clave++
	clave := "cc-" + string(rune('a'+e.clave))
	r, err := e.cont.CobrarCuentaCorriente(conCaja(e.t), e.cliente, contdominio.PedidoCobroCC{MontoCentavos: dinero.Centavos(monto),
		Medio: "TRANSFERENCIA", CuentaCobroID: &e.cuentaT, AFavor: aFavor, ClaveSolicitud: &clave})
	if err != nil {
		e.t.Fatal(err)
	}
	e.drenar()
	if e.contar(`SELECT count(*) FROM comprobante_fiscal WHERE pago_id = ? AND tipo_cbte = 11`, r.Pago.ID) == 0 {
		return 0, 0
	}
	return int64(e.contar(`SELECT id FROM comprobante_fiscal WHERE pago_id = ? AND tipo_cbte = 11`, r.Pago.ID)),
		int64(e.contar(`SELECT monto_centavos FROM comprobante_fiscal WHERE pago_id = ? AND tipo_cbte = 11`, r.Pago.ID))
}

func (e *entornoFiado) anular(venta, monto int64) {
	e.t.Helper()
	c := e.facturas(venta)[0]
	if _, err := e.fsvc.NotaCreditoVenta(conCaja(e.t), venta, c.ID, fiscalservicio.PedidoNCVenta{
		MontoCentavos: dinero.Centavos(monto), Motivo: "DNI 30123456 mal", PIN: registro.Secreto(pinDuenoPrueba), Clave: "nc-1"}); err != nil {
		e.t.Fatal(err)
	}
	e.drenar()
	if n := e.contar(`SELECT count(*) FROM nota_credito_venta WHERE motivo LIKE '%30123456%'`); n != 0 {
		e.t.Fatal("el motivo no puede guardar el documento")
	}
}

// RF-38, RN-04: anulada la «C» de un fiado, el pago posterior se factura por lo anulado.
func TestNCSinDevolucion_ElPagoPosteriorSeFactura(t *testing.T) {
	for _, anulado := range []int64{300_000, 100_000} {
		e := nuevoEntornoFiado(t)
		v := e.fiar(true)
		e.anular(v, anulado)
		if _, f := e.pagar(300_000, false); f != anulado {
			t.Fatalf("anulado %d: facturado del pago = %d", anulado, f)
		}
	}
}

// RF-38, RN-04, ADR 0109: la «C» se puede volver a sacar por lo anulado, una sola vez; después el pago no factura.
func TestNCSinDevolucion_FacturarDeNuevo(t *testing.T) {
	e := nuevoEntornoFiado(t)
	v := e.fiar(true)
	pin := fiscalservicio.PedidoFacturaDeNuevo{PIN: registro.Secreto(pinDuenoPrueba)}
	if _, err := e.fsvc.FacturarDeNuevoVenta(conCaja(t), v, pin); err == nil {
		t.Fatal("sin nada anulado no hay C de nuevo")
	}
	e.anular(v, 0)
	r, err := e.fsvc.FacturarDeNuevoVenta(conCaja(t), v, pin)
	if err != nil || r.MontoCentavos != 300_000 || r.Repetida {
		t.Fatalf("de nuevo = %+v, %v", r, err)
	}
	e.drenar()
	rep, err := e.fsvc.FacturarDeNuevoVenta(conCaja(t), v, pin)
	if err != nil || !rep.Repetida || rep.ComprobanteID != r.ComprobanteID || e.estadoCbte(r.ComprobanteID) != "FacturadaCAE" {
		t.Fatalf("repetido = %+v, %v (%s)", rep, err, e.estadoCbte(r.ComprobanteID))
	}
	if _, f := e.pagar(300_000, false); f != 0 {
		t.Fatalf("el pago volvió a facturar %d", f)
	}
}

// RF-21, RN-04, ADR 0097/0109: el saldo a favor que deja devolver un fiado ya facturado no se factura de nuevo.
func TestDevolverFiadoFacturado_NoSeFacturaDosVeces(t *testing.T) {
	e := nuevoEntornoFiado(t)
	e.fiar(false) // debe $3.000
	if _, f := e.pagar(450_000, true); f != 450_000 {
		t.Fatalf("factura del cobro = %d; quiero 450000", f)
	}
	b := e.fiar(false) // consume $1.500 del saldo a favor y debe $1.500
	if _, f := e.pagar(150_000, false); f != 150_000 {
		t.Fatalf("factura del resto = %d", f)
	}
	e.debeDevolver(servicio.DevolverVentaPedido{VentaID: b, Total: true})
	e.drenar()
	c := e.fiar(true) // cubierto entero con ese saldo a favor
	if n := len(e.facturas(c)); n != 0 {
		t.Fatalf("la C salió de nuevo: %+v", e.facturas(c))
	}
}

// pagarMixto paga $1.000 en efectivo y $2.000 por transferencia (salen en factura).
func (e *entornoFiado) pagarMixto() {
	e.t.Helper()
	clave := "cc-efectivo"
	if _, err := e.cont.CobrarCuentaCorriente(conCaja(e.t), e.cliente, contdominio.PedidoCobroCC{MontoCentavos: 100_000,
		Medio: "EFECTIVO", ClaveSolicitud: &clave}); err != nil {
		e.t.Fatal(err)
	}
	if _, f := e.pagar(200_000, false); f != 200_000 {
		e.t.Fatalf("factura del cobro = %d; quiero 200000", f)
	}
}

// RF-21, RN-01, RN-04, ADR 0109: el saldo a favor de un fiado devuelto que estaba facturado solo en parte cubre un
// fiado nuevo: lo ya facturado queda anotado aparte y no se factura de nuevo.
func TestDevolverFiadoPagadoMixto_SePuedeVolverAFiar(t *testing.T) {
	for _, conC := range []bool{false, true} {
		e := nuevoEntornoFiado(t)
		a := e.fiar(false)
		e.pagarMixto()
		e.debeDevolver(servicio.DevolverVentaPedido{VentaID: a, Total: true})
		e.drenar()
		b := e.fiar(conC)
		if n := e.contar(`SELECT SUM(monto_centavos) FROM movimiento_cc WHERE cliente_id = ?`, e.cliente); n != 0 {
			t.Fatalf("saldo = %d; quiero 0", n)
		}
		imputado := `SELECT COALESCE(SUM(i.monto_centavos), 0) FROM imputacion_cc i JOIN movimiento_cc m ON m.id = i.cargo_movimiento_id
			WHERE m.venta_id = ? AND i.facturable = ?`
		if f, r := e.contar(imputado, b, 1), e.contar(imputado, b, 0); f != 200_000 || r != 100_000 {
			t.Fatalf("imputado: ya facturado %d, resto %d; quiero 200000 y 100000", f, r)
		}
		if conC { // la C lleva solo lo que no estaba facturado
			if n := e.contar(`SELECT SUM(monto_centavos) FROM comprobante_fiscal WHERE venta_id = ? AND tipo_cbte = 11`, b); n != 100_000 {
				t.Fatalf("C = %d; quiero 100000", n)
			}
		}
		e.fiar(false) // y el cobro posterior sigue andando
		if _, f := e.pagar(300_000, false); f != 300_000 {
			t.Fatalf("factura del cobro posterior = %d; quiero 300000", f)
		}
	}
}

// RF-21, ADR 0109: con otra deuda ya facturada con «C», las dos partes de ese saldo a favor son del mismo tipo y van
// en una sola imputación; el cobro de lo que falta no falla.
func TestDevolverFiadoPagadoMixto_ConOtraDeudaFacturada(t *testing.T) {
	e := nuevoEntornoFiado(t)
	a := e.fiar(false)
	e.pagarMixto()
	b := e.fiar(true)
	e.debeDevolver(servicio.DevolverVentaPedido{VentaID: a, Total: true})
	e.drenar()
	c := e.fiar(false)
	if _, f := e.pagar(300_000, false); f != 300_000 {
		t.Fatalf("factura del cobro de la venta %d = %d; quiero 300000", c, f)
	}
	if n := e.contar(`SELECT SUM(i.monto_centavos) FROM imputacion_cc i JOIN movimiento_cc m ON m.id = i.cargo_movimiento_id
		WHERE m.venta_id = ? AND i.facturable = 0`, b); n != 300_000 {
		t.Fatalf("imputado a la deuda con C = %d; quiero 300000", n)
	}
}

// RF-38, ADR 0109: la factura de un cobro de cuenta también se anula con Nota de Crédito, con PIN.
func TestNCDeCobroDeCuenta(t *testing.T) {
	e := nuevoEntornoFiado(t)
	e.fiar(false)
	factura, monto := e.pagar(300_000, false)
	if monto != 300_000 {
		t.Fatalf("factura = %d", monto)
	}
	p := fiscalservicio.PedidoNCVenta{Motivo: "Mal cargada", Clave: "nccc-1"}
	if _, err := e.fsvc.NotaCreditoCuenta(conCaja(t), factura, p); err == nil {
		t.Fatal("sin PIN")
	}
	p.PIN = registro.Secreto(pinDuenoPrueba)
	r, err := e.fsvc.NotaCreditoCuenta(conCaja(t), factura, p)
	if err != nil || r.MontoCentavos != 300_000 {
		t.Fatalf("NC = %+v, %v", r, err)
	}
	e.drenar()
	if got := e.estadoCbte(factura); got != "AnuladaConNC" {
		t.Fatalf("factura = %s", got)
	}
	rep, err := e.fsvc.NotaCreditoCuenta(conCaja(t), factura, p)
	if err != nil || !rep.Repetida || rep.NCID != r.NCID {
		t.Fatalf("repetida = %+v, %v", rep, err)
	}
}

// RF-21, RN-09, ADR 0104: si al confirmar la transferencia falta el receptor obligatorio, el pedido se cierra como
// omitido, se ve en «Omitidos» y la respuesta no lo muestra «en trámite».
func TestCobroCC_SinReceptorSobreElTopeQuedaOmitido(t *testing.T) {
	e := nuevoEntornoFiado(t)
	e.cont.ConReceptorCC(func() dinero.Centavos { return 100_000 }, fiscaldominio.ExigeIdentificacion,
		func(context.Context, db.Ejecutor, contdominio.ReceptorCC) error { return nil })
	e.fiar(false)
	clave := "sin-rec"
	r, err := e.cont.CobrarCuentaCorriente(conCaja(t), e.cliente, contdominio.PedidoCobroCC{MontoCentavos: 300_000,
		Medio: "TRANSFERENCIA", CuentaCobroID: &e.cuentaT, ClaveSolicitud: &clave, Receptor: &contdominio.ReceptorCC{DocTipo: 96, DocNro: "30123456", CondicionIVA: 5}})
	if err != nil {
		t.Fatal(err)
	}
	// El caso de la espera confirmada sin receptor: el movimiento queda sin él.
	for _, q := range []string{`DROP TRIGGER movimiento_cc_inmutable`, `UPDATE movimiento_cc SET receptor_doc_tipo = NULL,
		receptor_doc_nro = NULL, receptor_condicion_iva = NULL`} {
		if _, err := e.base.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	e.drenar()
	p, err := e.fsvc.Pendientes(conCaja(t))
	if err != nil || len(p.Omitidos) != 1 || p.Omitidos[0].PagoID == nil || *p.Omitidos[0].PagoID != r.Pago.ID {
		t.Fatalf("omitidos = %+v, %v", p.Omitidos, err)
	}
	d, err := e.cont.DetallePagoCC(conCaja(t), e.cliente, r.Pago.ID)
	if err != nil || d.Factura != nil {
		t.Fatalf("factura = %+v, %v; quiero ninguna", d.Factura, err)
	}
}
