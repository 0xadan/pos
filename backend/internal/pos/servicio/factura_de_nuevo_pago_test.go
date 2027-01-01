package servicio_test

import (
	"sync"
	"testing"
	"time"

	"pos/backend/internal/fiscal/certprueba"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	pagosmanual "pos/backend/internal/pagos/adaptadores/manual"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// Volver a facturar un pago digital cuya factura se anuló entera (RF-38, RN-04, RN-21, HU-08, CP-83, ADR 0124).

type entornoPagoNuevo struct {
	*entornoFiado
	notas int
}

func nuevoEntornoPagoNuevo(t *testing.T) *entornoPagoNuevo {
	t.Helper()
	e := &entornoPagoNuevo{entornoFiado: nuevoEntornoFiado(t)}
	e.fsvc.ConRevisorPagos(e.pagos)
	return e
}

// nota pide la Nota de Crédito sin devolución de esa factura (monto 0 = entera), sin dejarla salir.
func (e *entornoPagoNuevo) nota(venta, factura, monto int64) int64 {
	e.t.Helper()
	e.notas++
	r, err := e.fsvc.NotaCreditoVenta(conCaja(e.t), venta, factura, fiscalservicio.PedidoNCVenta{MontoCentavos: dinero.Centavos(monto),
		Motivo: "Cliente equivocado", PIN: registro.Secreto(pinDuenoPrueba), Clave: "nota-" + string(rune('a'+e.notas))})
	if err != nil {
		e.t.Fatal(err)
	}
	return r.NCID
}

func (e *entornoPagoNuevo) rehacer(venta, pago int64, r *fiscaldominio.Receptor) (fiscalservicio.FacturaDeNuevo, error) {
	p := deNuevo(r, "")
	p.PagoID = pago
	return e.fsvc.FacturarDeNuevoVenta(conCaja(e.t), venta, p)
}

func (e *entornoPagoNuevo) debeRehacer(venta, pago int64, r *fiscaldominio.Receptor) int64 {
	e.t.Helper()
	f, err := e.rehacer(venta, pago, r)
	if err != nil || f.Repetida {
		e.t.Fatalf("rehacer = %+v, %v", f, err)
	}
	e.drenar()
	if s := e.estadoCbte(f.ComprobanteID); s != "FacturadaCAE" {
		e.t.Fatalf("la factura nueva quedó %s", s)
	}
	return f.ComprobanteID
}

// noRehace exige ese código (y ese mensaje, si se da) y que no se haya creado ninguna factura.
func (e *entornoPagoNuevo) noRehace(venta, pago int64, r *fiscaldominio.Receptor, codigo, mensaje string) {
	e.t.Helper()
	n := e.contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 11`)
	_, err := e.rehacer(venta, pago, r)
	if codigoFiscal(err) != codigo || (mensaje != "" && err.Error() != codigo+": "+mensaje) {
		e.t.Fatalf("error = %v (%s); quiero %s %q", err, codigoFiscal(err), codigo, mensaje)
	}
	if m := e.contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 11`); m != n {
		e.t.Fatalf("facturas %d → %d", n, m)
	}
}

func (e *entornoPagoNuevo) ventaQueso() (venta int64, factura cbteFila) {
	e.t.Helper()
	v := e.vender([]itemNC{queso}, e.transf(300_000))
	e.drenar()
	return v.ID, e.facturas(v.ID)[0]
}

func (e *entornoPagoNuevo) movimientos() int {
	return e.contar(`SELECT (SELECT count(*) FROM pago) + (SELECT count(*) FROM devolucion) + (SELECT count(*) FROM movimiento_caja)
		+ (SELECT count(*) FROM movimiento_cc) + (SELECT count(*) FROM movimiento_stock)`)
}

var clienteCUIT = &fiscaldominio.Receptor{DocTipo: 80, DocNro: "20111111112", CondicionIVA: 6}

// HU-08: «Volver a facturar una transferencia con el cliente corregido» y «Con la Nota de Crédito en trámite todavía no».
func TestRehacerPago_ConElClienteCorregido(t *testing.T) {
	e := nuevoEntornoPagoNuevo(t)
	v, f := e.ventaQueso()
	e.noRehace(v, f.PagoID, nil, "nada_para_facturar", "")
	e.nota(v, f.ID, 0)
	e.noRehace(v, f.PagoID, nil, "nc_pendiente", "La nota de crédito todavía no está autorizada. Probá de nuevo en un rato.")
	if _, err := e.fsvc.OpcionesFacturaDeNuevo(conCaja(t), v); codigoFiscal(err) != "nc_pendiente" {
		t.Fatalf("opciones con la nota en trámite: %v", err)
	}
	e.drenar()
	antes := e.movimientos()

	op, err := e.fsvc.OpcionesFacturaDeNuevo(conCaja(t), v)
	if err != nil || len(op.Facturas) != 1 {
		t.Fatalf("opciones = %+v, %v", op, err)
	}
	if o := op.Facturas[0]; o.PagoID != f.PagoID || o.Medio != "TRANSFERENCIA" || o.Cuenta != "MP transf" || o.MontoCentavos != queso300 ||
		o.CUIT != cuitPruebaA || o.Receptor.DocNroEnmascarado != "*****456" || len(o.Cuits) != 0 {
		t.Fatalf("opción = %+v", o)
	}
	// Sin decir qué pago es, sigue siendo la «C» de siempre: acá no hay ninguna.
	e.noRehace(v, 0, nil, "nada_para_facturar", "")

	id := e.debeRehacer(v, f.PagoID, clienteCUIT)
	cuit, tipo, doc, cond := e.emisorYReceptor(id)
	if cuit != cuitPruebaA || tipo != 80 || doc != clienteCUIT.DocNro || cond != 6 {
		t.Fatalf("salió con %s, %d %s (%d)", cuit, tipo, doc, cond)
	}
	if n := e.contar(`SELECT count(*) FROM comprobante_fiscal WHERE id = ? AND pago_id = ? AND venta_id = ? AND monto_centavos = 300000`, id, f.PagoID, v); n != 1 {
		t.Fatal("tiene que ser la factura de ese pago, por su monto")
	}
	if n := e.movimientos(); n != antes {
		t.Fatalf("movimientos %d → %d; no mueve plata ni mercadería", antes, n)
	}
	if n := e.contar(`SELECT count(*) FROM venta WHERE id = ? AND receptor_doc_nro = '30123456'`, v); n != 1 {
		t.Fatal("el receptor de la venta no cambia")
	}
	rep, err := e.rehacer(v, f.PagoID, clienteCUIT)
	if err != nil || !rep.Repetida || rep.ComprobanteID != id {
		t.Fatalf("repetido = %+v, %v", rep, err)
	}
	if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'FACTURA_C_DE_NUEVO' AND autorizado_por IS NOT NULL
		AND json_extract(detalle_json, '$.pago_id') = ? AND json_extract(detalle_json, '$.corrigio_receptor') = 1
		AND detalle_json NOT LIKE '%20111111112%'`, f.PagoID); n != 1 {
		t.Fatalf("auditoría = %d", n)
	}

	// Anulada también esa, se rehace otra vez y sin corregir sale como la última.
	e.nota(v, id, 0)
	e.noRehace(v, f.PagoID, nil, "nc_pendiente", "")
	e.drenar()
	if _, _, doc, _ := e.emisorYReceptor(e.debeRehacer(v, f.PagoID, nil)); doc != clienteCUIT.DocNro {
		t.Fatalf("copió el documento %s", doc)
	}
}

// CP-83: QR del CUIT A y tarjeta del CUIT B; se rehace una sin tocar la otra, y con el CUIT de su cuenta (RN-16).
func TestRehacerPago_PagoMixto_CP83(t *testing.T) {
	for _, medio := range []dominio.MedioPago{dominio.MedioQR, dominio.MedioTarjeta} {
		t.Run(string(medio), func(t *testing.T) {
			e := nuevoEntornoPagoNuevo(t)
			b, uno := e.cuitB(), 1
			par, err := certprueba.Generar(cuitPruebaB, e.reloj.Ahora().AddDate(0, 0, 200))
			if err != nil {
				t.Fatal(err)
			}
			if err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
				return e.frepo.GuardarCertificado(t.Context(), tx, cuitPruebaB, par.CertPEM, registro.Secreto(par.ClavePEM), par.NotAfter, e.reloj.Ahora())
			}); err != nil {
				t.Fatal(err)
			}
			e.pagos.ConTerminal(pagosmanual.NuevaTerminal())
			v := e.vender([]itemNC{queso, jamon}, dominio.TramoCobro{Medio: dominio.MedioQR, MontoCentavos: 400_000, CuentaCobroID: &e.cuentaT},
				dominio.TramoCobro{Medio: dominio.MedioTarjeta, MontoCentavos: 600_000, CuentaCobroID: &b, MarcaTarjeta: ptrS("Visa"),
					Ultimos4: ptrS("1234"), Cuotas: &uno, Lote: ptrS("1"), Cupon: ptrS("77")})
			e.drenar()
			var f, otra cbteFila
			for _, x := range e.facturas(v.ID) {
				if e.contar(`SELECT count(*) FROM pago WHERE id = ? AND medio = ?`, x.PagoID, string(medio)) == 1 {
					f = x
				} else {
					otra = x
				}
			}
			e.nota(v.ID, f.ID, 0)
			e.drenar()
			op, err := e.fsvc.OpcionesFacturaDeNuevo(conCaja(t), v.ID)
			if err != nil || len(op.Facturas) != 1 || op.Facturas[0].PagoID != f.PagoID || int64(op.Facturas[0].MontoCentavos) != f.Monto {
				t.Fatalf("opciones = %+v, %v", op, err)
			}
			id := e.debeRehacer(v.ID, f.PagoID, nil)
			if cuit, _, _, _ := e.emisorYReceptor(id); cuit != f.CUIT {
				t.Fatalf("salió con el CUIT %s; quiero %s", cuit, f.CUIT)
			}
			e.noRehace(v.ID, otra.PagoID, nil, "nada_para_facturar", "")
			if rep, err := e.rehacer(v.ID, f.PagoID, nil); err != nil || !rep.Repetida || e.estadoCbte(otra.ID) != "FacturadaCAE" {
				t.Fatalf("repetido = %+v, %v", rep, err)
			}
			if n := len(e.facturas(v.ID)); n != 3 {
				t.Fatalf("facturas = %d", n)
			}
		})
	}
}

// RF-38: con la «C» y el pago digital anulados a la vez se ofrecen las dos, la «C» adelante, y se rehace de a una en
// cualquier orden sin tocar la otra.
func TestRehacerPago_ConLaCTambienAnulada(t *testing.T) {
	for _, primeroC := range []bool{true, false} {
		e := nuevoEntornoPagoNuevo(t)
		v := e.venderC(true, []itemNC{queso, jamon}, e.transf(400_000),
			dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 600_000, EfectivoRecibidoCentavos: cent(600_000)})
		e.drenar()
		fs := e.facturas(v.ID)
		if len(fs) != 2 {
			t.Fatalf("facturas = %+v; quiero la del pago y la «C»", fs)
		}
		var pago int64
		for _, f := range fs {
			pago = max(pago, f.PagoID)
			e.nota(v.ID, f.ID, 0)
			e.drenar() // una nota en trámite por venta
		}
		op, err := e.fsvc.OpcionesFacturaDeNuevo(conCaja(t), v.ID)
		if err != nil || len(op.Facturas) != 2 || op.Facturas[0].PagoID != 0 || op.Facturas[0].MontoCentavos != 600_000 ||
			op.Facturas[1].PagoID != pago || op.Facturas[1].MontoCentavos != 400_000 {
			t.Fatalf("opciones = %+v, %v", op, err)
		}
		primero, segundo, queda := int64(0), pago, dinero.Centavos(400_000)
		if !primeroC {
			primero, segundo, queda = pago, 0, 600_000
		}
		e.debeRehacer(v.ID, primero, nil)
		op, err = e.fsvc.OpcionesFacturaDeNuevo(conCaja(t), v.ID)
		if err != nil || len(op.Facturas) != 1 || op.Facturas[0].PagoID != segundo || op.Facturas[0].MontoCentavos != queda {
			t.Fatalf("primero la C = %v: después quedan %+v, %v", primeroC, op, err)
		}
		e.debeRehacer(v.ID, segundo, nil)
		if n := len(e.facturas(v.ID)); n != 4 {
			t.Fatalf("facturas = %d; quiero las dos anuladas y las dos nuevas", n)
		}
	}
}

func TestRehacerPago_CuandoNoSePuede(t *testing.T) {
	e := nuevoEntornoPagoNuevo(t)
	v, f := e.ventaQueso()
	e.nota(v, f.ID, 100_000)
	e.drenar()
	e.noRehace(v, f.PagoID, nil, "nada_para_facturar", "") // anulada en parte
	if _, err := e.fsvc.OpcionesFacturaDeNuevo(conCaja(t), v); codigoFiscal(err) != "nada_para_facturar" {
		t.Fatalf("opciones con nota parcial: %v", err)
	}
	e.wsfe.Rechazar(10015)
	nc := e.nota(v, f.ID, 0)
	e.drenar()
	e.wsfe.Rechazar(0)
	if s := e.estadoCbte(nc); s != "RechazadaARCA" {
		t.Fatalf("la nota quedó %s", s)
	}
	e.noRehace(v, f.PagoID, nil, "comprobante_rechazado", "ARCA rechazó la nota de crédito: resolvela primero en Facturas pendientes.")

	// Otro importe: con el mismo, la caja pregunta si es la misma transferencia (T-NUE-154).
	v2 := e.vender([]itemNC{{"Salame", 310_000}}, e.transf(310_000))
	e.drenar()
	otra, g := v2.ID, e.facturas(v2.ID)[0]
	e.nota(otra, g.ID, 0)
	e.drenar()
	e.noRehace(v, g.PagoID, nil, "nada_para_facturar", "") // pago de otra venta
	e.noRehace(otra, g.PagoID, &fiscaldominio.Receptor{DocTipo: 80, DocNro: "20111111113", CondicionIVA: 5}, fiscaldominio.CodigoDatosInvalidos, "")
	p := deNuevo(nil, cuitPruebaB)
	p.PagoID = g.PagoID
	if _, err := e.fsvc.FacturarDeNuevoVenta(conCaja(t), otra, p); codigoFiscal(err) != fiscaldominio.CodigoDatosInvalidos {
		t.Fatalf("con otro CUIT: %v", err)
	}
	p = deNuevo(nil, "")
	p.PagoID, p.PIN = g.PagoID, "0000"
	if _, err := e.fsvc.FacturarDeNuevoVenta(conCaja(t), otra, p); err == nil {
		t.Fatal("sin el PIN del Dueño no sale")
	}
	e.sql(`UPDATE cuit_monotributo SET punto_venta = NULL WHERE cuit = ?`, cuitPruebaA)
	e.noRehace(otra, g.PagoID, nil, "falta_punto_venta", "A ese CUIT le falta el punto de venta.")
}

// RN-09: a Consumidor Final se puede bajo el tope congelado en la venta; desde el tope hace falta el documento.
func TestRehacerPago_AConsumidorFinal(t *testing.T) {
	final := &fiscaldominio.Receptor{DocTipo: 99, DocNro: "0", CondicionIVA: 5}
	e := nuevoEntornoPagoNuevo(t)
	e.tope.Store(300_001)
	v, f := e.ventaQueso()
	e.nota(v, f.ID, 0)
	e.drenar()
	if _, tipo, doc, cond := e.emisorYReceptor(e.debeRehacer(v, f.PagoID, final)); tipo != 99 || doc != "0" || cond != 5 {
		t.Fatalf("salió con %d %s (%d)", tipo, doc, cond)
	}

	e = nuevoEntornoPagoNuevo(t)
	e.tope.Store(300_000)
	v, f = e.ventaQueso()
	e.nota(v, f.ID, 0)
	e.drenar()
	e.noRehace(v, f.PagoID, final, "RECEPTOR_REQUERIDO", "Hay que poner el documento del cliente.")
}

// RF-38, ADR 0044: con devoluciones no se rehace, y devolver después de rehacer anula la factura nueva, no la vieja.
func TestRehacerPago_YDevoluciones(t *testing.T) {
	e := nuevoEntornoPagoNuevo(t)
	v := e.vender([]itemNC{queso, jamon}, e.transf(400_000), e.transfEn(e.cuenta2, 600_000))
	e.drenar()
	fs := e.facturas(v.ID)
	e.nota(v.ID, fs[1].ID, 0)
	e.drenar()
	nueva := e.debeRehacer(v.ID, fs[1].PagoID, nil)
	e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0]),
		Tramos: []dominio.TramoDevolucion{{Medio: dominio.MedioTransferencia, MontoCentavos: 300_000, ComprobanteID: nueva}}})
	e.drenar()
	if s := e.estadoCbte(nueva); s != "ConNCParcial" {
		t.Fatalf("la factura nueva quedó %s", s)
	}
	if n := e.contar(`SELECT count(*) FROM pago WHERE devolucion_id IS NOT NULL AND cuenta_cobro_id = ?`, e.cuenta2); n != 1 {
		t.Fatal("la devolución tiene que salir de la cuenta del pago elegido")
	}
	e.nota(v.ID, fs[0].ID, 0)
	e.drenar()
	e.noRehace(v.ID, fs[0].PagoID, nil, "venta_con_devolucion", "")
	if _, err := e.fsvc.OpcionesFacturaDeNuevo(conCaja(t), v.ID); codigoFiscal(err) != "venta_con_devolucion" {
		t.Fatalf("opciones: %v", err)
	}
	e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Total: true})
	e.drenar()
	if s := e.estadoCbte(nueva); s != "AnuladaConNC" {
		t.Fatalf("devuelta entera, la factura nueva quedó %s", s)
	}
}

// RN-04: un evento viejo repetido no rehace la anulada, y rechazada y descartada la nueva se puede volver a pedir.
func TestRehacerPago_NadaLaRehaceSola(t *testing.T) {
	e := nuevoEntornoPagoNuevo(t)
	v, f := e.ventaQueso()
	e.nota(v, f.ID, 0)
	e.drenar()
	for _, ev := range []string{"VentaConfirmada", fiscalservicio.EventoVentaFacturacionPedida} {
		if err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
			_, err := tx.ExecContext(t.Context(), `INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at)
				SELECT evento, payload_json, 'PENDIENTE', 0, created_at, created_at FROM outbox WHERE evento = ? ORDER BY id LIMIT 1`, ev)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	e.drenar()
	if n := len(e.facturas(v)); n != 1 {
		t.Fatalf("facturas = %d; un evento repetido no factura de nuevo", n)
	}
	e.wsfe.Rechazar(10015)
	r, err := e.rehacer(v, f.PagoID, clienteCUIT)
	if err != nil {
		t.Fatal(err)
	}
	e.drenar()
	e.wsfe.Rechazar(0)
	if _, err := e.fsvc.Descartar(conCaja(t), r.ComprobanteID, fiscalservicio.PedidoDescarte{PIN: registro.Secreto(pinDuenoPrueba), Motivo: "CUIT mal"}); err != nil {
		t.Fatal(err)
	}
	if _, _, doc, _ := e.emisorYReceptor(e.debeRehacer(v, f.PagoID, nil)); doc != "30123456" {
		t.Fatalf("salió con %s; quiero el de la anulada, no el de la descartada", doc)
	}
}

// RN-04: dos pedidos a la vez hacen una sola factura.
func TestRehacerPago_DosALaVez(t *testing.T) {
	e := nuevoEntornoPagoNuevo(t)
	v, f := e.ventaQueso()
	e.nota(v, f.ID, 0)
	e.drenar()
	var wg sync.WaitGroup
	res := make([]fiscalservicio.FacturaDeNuevo, 2)
	errs := make([]error, 2)
	for i := range res {
		wg.Go(func() { res[i], errs[i] = e.rehacer(v, f.PagoID, nil) })
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil || res[0].ComprobanteID != res[1].ComprobanteID || res[0].Repetida == res[1].Repetida {
		t.Fatalf("%+v %v", res, errs)
	}
	if n := len(e.facturas(v)); n != 2 {
		t.Fatalf("facturas = %d; quiero la anulada y una nueva", n)
	}
}

// cobroFacturado deja un cobro recibido sin venta por $3.000 en la cuenta de la caja, con su factura autorizada.
func (e *entornoPagoNuevo) cobroFacturado() (cobro, factura int64) {
	e.t.Helper()
	f := db.Fecha(e.reloj.Ahora())
	e.sql(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
		VALUES (?, 'mp:9001', 300000, ?, 'TRANSFERENCIA_CVU', 'AFacturar', ?)`, e.cuentaT, f, f)
	cobro = int64(e.contar(`SELECT max(id) FROM cobro_recibido`))
	e.sql(`INSERT INTO comprobante_fiscal (cobro_recibido_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at) VALUES (?, ?, 1, 11, 99, '0', 5, 300000, 'PendienteCAE', 0, ?, ?)`, cobro, cuitPruebaA, f, f)
	factura = int64(e.contar(`SELECT max(id) FROM comprobante_fiscal`))
	if err := e.base.EnTransaccion(e.t.Context(), func(tx db.Ejecutor) error {
		_, err := e.outbox.Publicar(e.t.Context(), tx, fiscalservicio.EventoComprobanteEmisionPedida, map[string]int64{"comprobante_id": factura})
		return err
	}); err != nil {
		e.t.Fatal(err)
	}
	e.drenar()
	return cobro, factura
}

// RN-23.3, ADR 0114: la plata salió con la factura del cobro recibido; anulada con la venta ya anotada, se rehace por el pago.
func TestRehacerPago_FacturaDelCobroRecibido(t *testing.T) {
	e := nuevoEntornoPagoNuevo(t)
	e.tope.Store(1_000_000)
	cobro, fac := e.cobroFacturado()
	if _, err := e.fsvc.NotaCreditoCobro(conCaja(t), cobro, fiscalservicio.PedidoNCCobro{PIN: registro.Secreto(pinDuenoPrueba)}); err != nil {
		t.Fatal(err)
	}
	// La venta se anota mientras la nota espera a ARCA: el sistema la da por facturada.
	v := e.vender([]itemNC{queso}, e.transf(300_000))
	pago := int64(e.contar(`SELECT id FROM pago WHERE venta_id = ?`, v.ID))
	e.sql(`UPDATE pago SET id_externo = 'mp:9001' WHERE id = ?`, pago)
	e.sql(`UPDATE cobro_recibido SET pago_id = ? WHERE id = ?`, pago, cobro)
	e.noRehace(v.ID, pago, nil, "nc_pendiente", "")
	// Primero el pedido de la venta y después la nota, que espera un minuto: una espera de verdad nunca pasa de
	// outbox.EsperaMaxima (más lejos es una hora mal puesta y sale ya, M1).
	e.sql(`UPDATE outbox SET proximo_intento = ? WHERE evento = ? AND estado <> 'PROCESADO'`, db.Fecha(e.reloj.Ahora().Add(time.Minute)), fiscalservicio.EventoComprobanteEmisionPedida)
	e.drenar()
	if n := len(e.facturas(v.ID)); n != 0 {
		t.Fatalf("facturas propias = %d; quiero 0", n)
	}
	e.sql(`UPDATE outbox SET proximo_intento = created_at WHERE evento = ? AND estado <> 'PROCESADO'`, fiscalservicio.EventoComprobanteEmisionPedida)
	e.drenar()
	if s := e.estadoCbte(fac); s != "AnuladaConNC" {
		t.Fatalf("factura del cobro = %s", s)
	}
	op, err := e.fsvc.OpcionesFacturaDeNuevo(conCaja(t), v.ID)
	if err != nil || len(op.Facturas) != 1 || op.Facturas[0].Receptor.DocTipo != 99 {
		t.Fatalf("opciones = %+v, %v", op, err)
	}
	// F-041: lo que se puede rehacer mira también la factura del cobro unido, y la nueva lo descuenta.
	refacturable := func(quiero dinero.Centavos) {
		t.Helper()
		if n, err := e.fsvc.RefacturableDeVenta(t.Context(), v.ID); err != nil || n != quiero {
			t.Errorf("refacturable = %d, %v; quiero %d", n, err, quiero)
		}
	}
	refacturable(300_000)
	id := e.debeRehacer(v.ID, pago, nil)
	if n := e.contar(`SELECT count(*) FROM comprobante_fiscal WHERE id = ? AND pago_id = ? AND cobro_recibido_id IS NULL AND doc_tipo = 99`, id, pago); n != 1 {
		t.Fatal("la factura nueva es del pago")
	}
	refacturable(0)
	if rep, err := e.rehacer(v.ID, pago, nil); err != nil || !rep.Repetida {
		t.Fatalf("repetido = %+v, %v", rep, err)
	}
}

// ADR 0114: si la plata puede ser la de un cobro ya facturado, primero se elige la transferencia.
func TestRehacerPago_ConDudaDeOtroCobro(t *testing.T) {
	const aviso = "Puede que esta plata ya esté en otra factura: no se facturó de nuevo. Buscá en Cobros recibidos otro cobro por el mismo monto."
	e := nuevoEntornoPagoNuevo(t)
	v, f := e.ventaQueso()
	e.nota(v, f.ID, 0)
	e.drenar()
	e.cobroFacturado()
	e.noRehace(v, f.PagoID, nil, "elegir_transferencia", aviso)
	// Dicho que no es ese cobro, se puede.
	e.sql(`INSERT INTO transferencia_a_elegir (pago_id, created_at) SELECT id, created_at FROM pago WHERE id = ?`, f.PagoID)
	e.noRehace(v, f.PagoID, nil, "elegir_transferencia", aviso)
	e.sql(`UPDATE transferencia_a_elegir SET ninguna_en = created_at WHERE pago_id = ?`, f.PagoID)
	e.debeRehacer(v, f.PagoID, nil)
}
