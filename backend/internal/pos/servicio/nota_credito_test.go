// RF-38 CP-11 RN-04 RN-10 RN-11 RN-16 RN-21 @PC-3 HU-17 (T-PC3-07, tanda 2): Nota de Crédito por devolución de punta a punta.
// Pos real + outbox real + fiscal real + WSFE falso (ver nota_credito_entorno_test.go). Importes en centavos
// ($10.000 = 1.000.000). Las pruebas fallan hasta que la devolución reserve y emita la NC.
package servicio_test

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
)

const (
	msgPendiente   = "Esta venta tiene una factura esperando el CAE de ARCA. Probá de nuevo cuando esté autorizada."
	msgRechazado   = "Esta venta tiene un comprobante rechazado por ARCA. Hay que resolverlo antes de devolver."
	msgNCPendiente = "La nota de crédito anterior de esta venta todavía espera el CAE. Probá de nuevo en un rato."
	msgEnCurso     = "La factura de esta venta se está generando. Probá de nuevo en unos segundos."
	msgConError    = "La factura de esta venta no se pudo generar. Revisá los CUIT de facturación y volvé a intentar."
	msgAvisoError  = "La factura de esta venta quedó con error: la devolución sale sin nota de crédito. Avisá al Dueño."
	msgFaltaPV     = "Al CUIT 20123456786 le falta el punto de venta y la factura de esta venta no salió. Cargalo en la pantalla de CUIT de facturación y volvé a intentar."
)

func item(id int64) []dominio.ItemDevolucionSolicitado {
	return []dominio.ItemDevolucionSolicitado{{ItemID: id, CantidadMilesimas: 1000}}
}

// RF-38 CP-11 RN-11 RN-16: devolución TOTAL de una venta de $10.000 por transferencia. Una NC por la factura, por su
// saldo, que copia CUIT, PV, receptor y condición IVA; el CAE de la NC deja la factura en AnuladaConNC.
func TestCP11NCTotal(t *testing.T) {
	t.Run("una factura: NC por $10.000 y la factura queda AnuladaConNC", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		v := e.ventaFacturada()
		f := e.facturas(v.ID)[0]
		if f.Estado != "FacturadaCAE" || f.Monto != 1_000_000 || f.Numero != 1 {
			t.Fatalf("factura = %+v; quiero la Factura C Nº 1 por $10.000 con CAE", f)
		}
		e.reloj.Avanzar(24 * time.Hour)

		res := e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Total: true})
		if len(res.NotasCredito) != 1 || res.NotasCredito[0].ID == 0 || res.NotasCredito[0].ComprobanteID != f.ID ||
			res.NotasCredito[0].MontoCentavos != 1_000_000 || res.NotasCredito[0].Estado != "PendienteCAE" || res.Aviso != "" {
			t.Fatalf("NotasCredito = %+v aviso %q; quiero una NC PendienteCAE por $10.000 contra la factura %d", res.NotasCredito, res.Aviso, f.ID)
		}
		if res.Venta == nil || res.Venta.Estado != dominio.VentaAnulada {
			t.Fatalf("venta = %+v; quiero Anulada", res.Venta)
		}
		nc := e.ncs(v.ID)
		if len(nc) != 1 || nc[0].ID != res.NotasCredito[0].ID || nc[0].Estado != "PendienteCAE" || nc[0].Asoc != f.ID || nc[0].PagoID != 0 {
			t.Fatalf("NC guardadas = %+v; quiero una PendienteCAE sin pago contra la factura", nc)
		}
		if got := e.estadoCbte(f.ID); got != "FacturadaCAE" {
			t.Errorf("factura antes del CAE de la NC = %s; quiero FacturadaCAE (decisión 6)", got)
		}

		e.drenar()
		nc = e.ncs(v.ID)
		if nc[0].Estado != "FacturadaCAE" || nc[0].Numero != 1 {
			t.Fatalf("NC tras la emisión = %+v; quiero FacturadaCAE Nº 1", nc[0])
		}
		if got := e.estadoCbte(f.ID); got != "AnuladaConNC" {
			t.Errorf("factura = %s; quiero AnuladaConNC", got)
		}
		// La NC copia CUIT, PV, doc_tipo, doc_nro y condición IVA de la factura (decisión 8, RN-16).
		if nc[0].CUIT != f.CUIT || nc[0].PV != f.PV || nc[0].DocTipo != 96 || nc[0].DocNro != "30123456" || nc[0].Cond != 5 || nc[0].Monto != 1_000_000 {
			t.Errorf("NC = %+v; quiero CUIT %s, PV %d, DNI 30123456 y condición 5 como la factura", nc[0], f.CUIT, f.PV)
		}
		sol := e.solicitudes13()
		if len(sol) != 1 {
			t.Fatalf("pedidos tipo 13 = %d; quiero 1", len(sol))
		}
		s := sol[0]
		quiero := fiscaldominio.CbteAsoc{Tipo: 11, PtoVta: f.PV, Nro: 1, Cuit: f.CUIT, CbteFch: "20261201"}
		if s.Asociado == nil || *s.Asociado != quiero {
			t.Errorf("CbtesAsoc = %+v; quiero %+v", s.Asociado, quiero)
		}
		if s.CondicionIVAReceptorId != 5 || s.DocTipo != 96 || s.DocNro != 30123456 || s.ImpTotalCentavos != 1_000_000 ||
			s.PtoVta != f.PV || fiscaldominio.FechaCbte(s.Fecha) != "20261202" {
			t.Errorf("pedido = %+v; quiero condición IVA 5, DNI 30123456, $10.000 y fecha 20261202", s)
		}
	})

	t.Run("E3: con una factura ya AnuladaConNC el total solo anula la otra (nunca una NC de $0)", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		a, b := itemNC{"Aceite", 600_000}, itemNC{"Yerba", 400_000}
		v := e.vender([]itemNC{a, b}, e.transfEn(e.cuentaT, 600_000), e.transfEn(e.cuenta2, 400_000))
		e.drenar()
		fs := e.facturas(v.ID)
		if len(fs) != 2 || fs[0].Monto != 600_000 || fs[1].Monto != 400_000 {
			t.Fatalf("facturas = %+v; quiero dos, de $6.000 y $4.000", fs)
		}
		res1 := e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0]),
			Tramos: []dominio.TramoDevolucion{{Medio: dominio.MedioTransferencia, MontoCentavos: 600_000, ComprobanteID: fs[0].ID}}})
		if len(res1.NotasCredito) != 1 || res1.NotasCredito[0].ComprobanteID != fs[0].ID || res1.NotasCredito[0].MontoCentavos != 600_000 {
			t.Fatalf("NC de la 1.ª devolución = %+v; quiero $6.000 contra la factura %d", res1.NotasCredito, fs[0].ID)
		}
		e.drenar()
		if got := e.estadoCbte(fs[0].ID); got != "AnuladaConNC" {
			t.Fatalf("factura 1 = %s; quiero AnuladaConNC", got)
		}
		res2 := e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Total: true})
		if len(res2.NotasCredito) != 1 || res2.NotasCredito[0].ComprobanteID != fs[1].ID || res2.NotasCredito[0].MontoCentavos != 400_000 {
			t.Fatalf("NC del total = %+v; quiero una de $4.000 contra la factura %d y ninguna contra la anulada", res2.NotasCredito, fs[1].ID)
		}
		e.drenar()
		if got := e.estadoCbte(fs[1].ID); got != "AnuladaConNC" {
			t.Errorf("factura 2 = %s; quiero AnuladaConNC", got)
		}
		if n := len(e.ncs(v.ID)); n != 2 {
			t.Errorf("NC de la venta = %d; quiero 2", n)
		}
	})
}

// RF-38 CP-11: devolución PARCIAL en dos tandas (queso $3.000 y jamón $7.000): la factura pasa por ConNCParcial y
// termina AnuladaConNC; el saldo es el monto menos lo que suman las NC con CAE.
func TestCP11NCParcial(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	v := e.ventaFacturada()
	f := e.facturas(v.ID)[0]
	e.reloj.Avanzar(24 * time.Hour)

	res := e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0])})
	if len(res.NotasCredito) != 1 || res.NotasCredito[0].MontoCentavos != 300_000 || res.NotasCredito[0].ComprobanteID != f.ID {
		t.Fatalf("NotasCredito = %+v; quiero una de $3.000 contra la factura", res.NotasCredito)
	}
	if res.Venta.Estado != dominio.VentaDevueltaParcial {
		t.Errorf("venta = %s; quiero DevueltaParcial", res.Venta.Estado)
	}
	e.drenar()
	if got := e.estadoCbte(f.ID); got != "ConNCParcial" {
		t.Fatalf("factura tras $3.000 = %s; quiero ConNCParcial", got)
	}
	if saldo := f.Monto - e.sumaNCConCAE(f.ID); saldo != 700_000 {
		t.Errorf("saldo = %d; quiero 700000 ($7.000)", saldo)
	}
	s := e.solicitudes13()[0]
	if s.ImpTotalCentavos != 300_000 || s.Asociado == nil || s.Asociado.Nro != f.Numero || s.CondicionIVAReceptorId != 5 {
		t.Errorf("pedido de la NC parcial = %+v; quiero $3.000 asociado a la Nº %d con condición 5", s, f.Numero)
	}

	res2 := e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[1])})
	if len(res2.NotasCredito) != 1 || res2.NotasCredito[0].MontoCentavos != 700_000 || res2.Venta.Estado != dominio.VentaAnulada {
		t.Fatalf("2.ª devolución = %+v; quiero NC de $7.000 y venta Anulada", res2)
	}
	e.drenar()
	if got := e.estadoCbte(f.ID); got != "AnuladaConNC" {
		t.Errorf("factura tras $3.000 + $7.000 = %s; quiero AnuladaConNC", got)
	}
	if e.sumaNCConCAE(f.ID) != 1_000_000 {
		t.Errorf("NC con CAE suman %d; quiero 1000000", e.sumaNCConCAE(f.ID))
	}
	if n := len(e.solicitudes13()); n != 2 {
		t.Errorf("pedidos tipo 13 = %d; quiero 2 (uno por devolución)", n)
	}
}

// RF-38 RN-04 decisión 3: el efectivo facturado con C se devuelve con una NC contra la C de la venta.
func TestCP11NCSobreLaCDeEfectivo(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	v := e.venderC(true, []itemNC{queso, jamon}, dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 1_000_000, EfectivoRecibidoCentavos: cent(1_000_000)})
	e.drenar()
	fs := e.facturas(v.ID)
	if len(fs) != 1 || fs[0].PagoID != 0 {
		t.Fatalf("facturas = %+v; quiero la C de la venta, sin pago", fs)
	}
	res := e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0])})
	if len(res.NotasCredito) != 1 || res.NotasCredito[0].ComprobanteID != fs[0].ID || res.NotasCredito[0].MontoCentavos != 300_000 {
		t.Fatalf("NotasCredito = %+v; quiero $3.000 contra la C", res.NotasCredito)
	}
	e.drenar()
	if got := e.estadoCbte(fs[0].ID); got != "ConNCParcial" {
		t.Errorf("C = %s; quiero ConNCParcial", got)
	}
}

// RF-38 7.4 decisiones 5 y 6: sin CAE, rechazada o con una NC esperando, la devolución no se acepta y no deja nada.
func TestDevolucionBloqueaPendienteRechazadaNCPendiente(t *testing.T) {
	t.Run("factura PendienteCAE: comprobante_pendiente", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		e.wsfe.Err = errors.New("sin conexión") // ARCA no responde: la factura queda esperando el CAE
		v := e.vender([]itemNC{queso, jamon}, e.transf(1_000_000))
		e.drenar()
		if fs := e.facturas(v.ID); len(fs) != 1 || fs[0].Estado != "PendienteCAE" {
			t.Fatalf("facturas = %+v; quiero una PendienteCAE", fs)
		}
		e.debeFallar(servicio.DevolverVentaPedido{VentaID: v.ID, Total: true}, "comprobante_pendiente", msgPendiente)
	})
	t.Run("factura RechazadaARCA: comprobante_rechazado", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		e.wsfe.Rechazar(10016)
		v := e.vender([]itemNC{queso, jamon}, e.transf(1_000_000))
		e.drenar()
		if fs := e.facturas(v.ID); len(fs) != 1 || fs[0].Estado != "RechazadaARCA" {
			t.Fatalf("facturas = %+v; quiero una RechazadaARCA", fs)
		}
		e.debeFallar(servicio.DevolverVentaPedido{VentaID: v.ID, Total: true}, "comprobante_rechazado", msgRechazado)
	})
	t.Run("NC todavía PendienteCAE: nc_pendiente", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		v := e.ventaFacturada()
		e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0])}) // la NC sale después
		e.debeFallar(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[1])}, "nc_pendiente", msgNCPendiente)
	})
	t.Run("NC RechazadaARCA: comprobante_rechazado hasta T-PC3-08", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		v := e.ventaFacturada()
		e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0])})
		e.wsfe.Rechazar(10016)
		e.drenar()
		if nc := e.ncs(v.ID); len(nc) != 1 || nc[0].Estado != "RechazadaARCA" {
			t.Fatalf("NC = %+v; quiero RechazadaARCA", nc)
		}
		e.debeFallar(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[1])}, "comprobante_rechazado", msgRechazado)
	})
}

// E1: un VentaConfirmada sin «politica» no publica facturación (ADR 0040), así que nunca bloquea.
func TestBloqueoVentaConfirmadaSinPoliticaNoBloquea(t *testing.T) {
	e := nuevoEntornoNC(t, false)
	v := e.vender([]itemNC{queso, jamon}, e.transf(1_000_000))
	if fs := e.filasOutbox(servicio.EventoVentaConfirmada); len(fs) != 1 || fs[0].Estado != "PENDIENTE" {
		t.Fatalf("VentaConfirmada = %+v; quiero uno PENDIENTE", fs)
	}
	res := e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0])})
	if len(res.NotasCredito) != 0 || res.Aviso != "" || res.Devolucion.MontoCentavos != 300_000 {
		t.Errorf("resultado = %+v; quiero la devolución de $3.000 sin NC y sin aviso", res)
	}
}

// E1: el VentaConfirmada en ERROR no bloquea: la devolución sale sin NC, con aviso y con la marca en la auditoría.
func TestBloqueoEventoEnErrorNoBloqueaYAvisa(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	v := e.vender([]itemNC{queso, jamon}, e.transf(1_000_000))
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		`UPDATE outbox SET estado = 'ERROR', intentos = 10, ultimo_error = 'falla' WHERE evento = ?`, servicio.EventoVentaConfirmada); err != nil {
		t.Fatalf("no pude dejar el evento en ERROR: %v", err)
	}
	res := e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0])})
	if len(res.NotasCredito) != 0 || res.Aviso != msgAvisoError {
		t.Fatalf("resultado = %+v; quiero sin NC y el aviso %q", res, msgAvisoError)
	}
	det, _ := e.detalleAuditoria()
	if det["facturacion_con_error"] != true {
		t.Errorf("detalle de auditoría = %v; quiero facturacion_con_error: true", det)
	}
	if n := e.contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 13`); n != 0 {
		t.Errorf("NC = %d; quiero 0", n)
	}
}

// E1: a un CUIT le falta el punto de venta y la factura no salió: se bloquea con el CUIT del comercio.
func TestBloqueoFaltaPuntoVenta(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	v := e.vender([]itemNC{queso, jamon}, e.transf(1_000_000))
	if _, err := e.base.Escritor().ExecContext(t.Context(), `UPDATE cuit_monotributo SET punto_venta = NULL WHERE cuit = ?`, cuitPruebaA); err != nil {
		t.Fatal(err)
	}
	e.drenar() // el evento se reprograma a los 5 minutos: no hay comprobante
	if len(e.facturas(v.ID)) != 0 {
		t.Fatal("no tendría que haber factura sin punto de venta")
	}
	e.debeFallar(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0])}, "falta_punto_venta", msgFaltaPV)
}

// E1: el evento de facturación falla siempre (PENDIENTE con ultimo_error): bloquea y dice qué revisar.
func TestBloqueoFacturacionConErrorPersistente(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	v := e.vender([]itemNC{queso, jamon}, e.transf(1_000_000))
	if !e.procesar() { // VentaConfirmada → VentaFacturacionPedida
		t.Fatal("no había nada que procesar")
	}
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		`UPDATE outbox SET intentos = 3, ultimo_error = 'cuit_no_existe' WHERE evento = ? AND estado = 'PENDIENTE'`, fiscalservicio.EventoVentaFacturacionPedida); err != nil {
		t.Fatalf("no pude simular el error del manejador: %v", err)
	}
	e.debeFallar(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0])}, "facturacion_con_error", msgConError)
}

// E1: el cálculo falla antes del primer intento del manejador (el CUIT de la cuenta no tiene alta) y el evento aún no
// tiene ultimo_error: es facturacion_con_error (409), nunca un error genérico.
func TestBloqueoCalculoFallaSinUltimoError(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	v := e.vender([]itemNC{queso, jamon}, e.transf(1_000_000))
	if !e.procesar() { // VentaConfirmada → VentaFacturacionPedida (con política), todavía sin intentos
		t.Fatal("no había nada que procesar")
	}
	if n := e.contar(`SELECT count(*) FROM outbox WHERE evento = 'VentaFacturacionPedida' AND estado <> 'PROCESADO' AND ultimo_error IS NULL AND intentos = 0`); n != 1 {
		t.Fatalf("eventos de facturación sin intentos = %d; quiero 1", n)
	}
	// La tabla es de registro: para simular el CUIT sin alta se quita el trigger solo en esta base de prueba.
	for _, q := range []string{`DROP TRIGGER cuit_monotributo_sin_delete`, `PRAGMA foreign_keys = OFF`, `DELETE FROM cuit_monotributo WHERE cuit = '` + cuitPruebaA + `'`, `PRAGMA foreign_keys = ON`} {
		if _, err := e.base.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	e.debeFallar(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0])}, "facturacion_con_error", msgConError)
	if n := e.contar(`SELECT count(*) FROM devolucion`); n != 0 {
		t.Errorf("devoluciones = %d; quiero 0 (no se devuelve nada)", n)
	}
}

// E1: el evento en curso bloquea solo si crearía un comprobante (transferencia sí; efectivo sin C no).
func TestBloqueoEnCursoSoloSiCreariaComprobante(t *testing.T) {
	t.Run("transferencia con VentaConfirmada y después VentaFacturacionPedida pendientes: facturacion_en_curso", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		v := e.vender([]itemNC{queso, jamon}, e.transf(1_000_000))
		e.debeFallar(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0])}, "facturacion_en_curso", msgEnCurso)
		e.procesar() // sale el VentaFacturacionPedida; todavía sin comprobante
		e.debeFallar(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0])}, "facturacion_en_curso", msgEnCurso)
	})
	t.Run("efectivo sin C con los eventos pendientes: la devolución pasa sin NC", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		v := e.vender([]itemNC{queso, jamon}, dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 1_000_000, EfectivoRecibidoCentavos: cent(1_000_000)})
		res := e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0])})
		if len(res.NotasCredito) != 0 || res.Aviso != "" {
			t.Errorf("resultado = %+v; quiero sin NC ni aviso", res)
		}
	})
}

// RF-38 HU-17 @PC-1 (E5): devolver en efectivo apenas se vendió, sin esperar al outbox: con VentaConfirmada y
// VentaFacturacionPedida todavía pendientes, la devolución pasa sin NC.
func TestDevolucionEfectivoSinFacturaRecienVendida(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	v := e.vender([]itemNC{queso, jamon}, dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 1_000_000, EfectivoRecibidoCentavos: cent(1_000_000)})
	e.procesar() // el repartidor publica los eventos derivados, incluida la facturación (que no crearía nada)
	if fs := e.filasOutbox(fiscalservicio.EventoVentaFacturacionPedida); len(fs) != 1 || fs[0].Estado != "PENDIENTE" {
		t.Fatalf("VentaFacturacionPedida = %+v; quiero uno PENDIENTE", fs)
	}
	res := e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Total: true})
	if len(res.NotasCredito) != 0 || res.Aviso != "" || res.Venta.Estado != dominio.VentaAnulada {
		t.Errorf("resultado = %+v; quiero venta Anulada sin NC", res)
	}
}

// V3: el bloqueo se recalcula dentro de la transacción. Entre la lectura previa y la transacción (el PIN) aparece una NC
// esperando el CAE (otra devolución): la nuestra tiene que rechazarse con nc_pendiente, sin 500 y sin escribir.
func TestBloqueoSeRecalculaEnLaTransaccion(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	v := e.ventaFacturada()
	f := e.facturas(v.ID)[0]
	e.pin.gancho = func() {
		if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO comprobante_fiscal (venta_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
			condicion_iva_receptor, monto_centavos, cbte_asociado_id, estado, intentos, created_at, updated_at)
			SELECT venta_id, cuit, punto_venta, 13, doc_tipo, doc_nro, condicion_iva_receptor, 100000, id, 'PendienteCAE', 0, created_at, updated_at
			FROM comprobante_fiscal WHERE id = ?`, f.ID); err != nil {
			t.Errorf("no pude simular la otra devolución: %v", err)
		}
	}
	_, err := e.devolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0])})
	var de *dominio.Error
	if !errors.As(err, &de) || de.Codigo != "nc_pendiente" || de.Mensaje != msgNCPendiente {
		t.Fatalf("error = %v; quiero nc_pendiente (recalculado en la transacción)", err)
	}
	if n := e.contar(`SELECT count(*) FROM devolucion`); n != 0 {
		t.Errorf("devoluciones = %d; quiero 0", n)
	}
	if n := e.contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 13`); n != 1 {
		t.Errorf("NC = %d; quiero solo la de la otra devolución", n)
	}
}

// V2: sin_nota_credito. Con un pago facturado no se acepta; con un pago sin factura, solo por lo no facturado.
func TestSinNotaCredito_V2(t *testing.T) {
	t.Run("un único pago con factura: nota_credito_obligatoria", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		v := e.ventaFacturada()
		e.debeFallar(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0]),
			Tramos: []dominio.TramoDevolucion{{Medio: dominio.MedioTransferencia, MontoCentavos: 300_000, SinNotaCredito: true}}},
			"nota_credito_obligatoria", "Todos los pagos con transferencia tienen factura. Elegí cuál anula la devolución.")
	})
	t.Run("dos pagos y una factura descartada: se acepta por lo no facturado y después corresponde_nota_credito", func(t *testing.T) {
		e := nuevoEntornoNC(t, true)
		a, b := itemNC{"Aceite", 600_000}, itemNC{"Yerba", 400_000}
		v := e.vender([]itemNC{a, b}, e.transfEn(e.cuentaT, 600_000), e.transfEn(e.cuenta2, 400_000))
		// El pago de $4.000 quedó sin factura: su comprobante se descartó (RechazadaARCA → Descartado).
		pago2 := int64(e.contar(`SELECT id FROM pago WHERE venta_id = ? AND cuenta_cobro_id = ?`, v.ID, e.cuenta2))
		for _, q := range []string{
			`INSERT INTO comprobante_fiscal (venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor, monto_centavos,
				estado, intentos, created_at, updated_at) SELECT venta_id, id, '20123456786', 1, 11, 96, '30123456', 5, 400000, 'PendienteCAE', 0, created_at, created_at
				FROM pago WHERE id = ?`,
			`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE pago_id = ?`,
			`UPDATE comprobante_fiscal SET estado = 'Descartado' WHERE pago_id = ?`,
		} {
			if _, err := e.base.Escritor().ExecContext(t.Context(), q, pago2); err != nil {
				t.Fatalf("%s: %v", q, err)
			}
		}
		e.drenar()
		fs := e.facturas(v.ID)
		estados := []string{}
		for _, f := range fs {
			estados = append(estados, f.Estado)
		}
		slices.Sort(estados)
		if len(fs) != 2 || !slices.Equal(estados, []string{"Descartado", "FacturadaCAE"}) {
			t.Fatalf("facturas = %+v; quiero una con CAE y la otra descartada", fs)
		}
		// $4.000 sin factura: se devuelve sin NC.
		res := e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[1]),
			Tramos: []dominio.TramoDevolucion{{Medio: dominio.MedioTransferencia, MontoCentavos: 400_000, SinNotaCredito: true}}})
		if len(res.NotasCredito) != 0 || res.Devolucion.MontoCentavos != 400_000 {
			t.Fatalf("resultado = %+v; quiero $4.000 devueltos sin NC", res)
		}
		// Lo que queda ($6.000) es de la factura con CAE: sin_nota_credito supera lo no facturado.
		_, err := e.devolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0]),
			Tramos: []dominio.TramoDevolucion{{Medio: dominio.MedioTransferencia, MontoCentavos: 600_000, SinNotaCredito: true}}})
		var de *dominio.Error
		if !errors.As(err, &de) || de.Codigo != "corresponde_nota_credito" {
			t.Fatalf("error = %v; quiero corresponde_nota_credito", err)
		}
		if !strings.HasPrefix(de.Mensaje, "De transferencia sin factura quedan ") {
			t.Errorf("mensaje = %q", de.Mensaje)
		}
	})
}

// Decisión 13: la NC rechazada queda RechazadaARCA, la devolución no se revierte, no reintenta sola y el saldo se libera.
func TestNCRechazadaLiberaSaldoNoRevierte(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	v := e.ventaFacturada()
	f := e.facturas(v.ID)[0]
	res := e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0])})
	e.wsfe.Rechazar(10016)
	e.drenar()
	nc := e.ncs(v.ID)
	if len(nc) != 1 || nc[0].Estado != "RechazadaARCA" || nc[0].Numero != 0 {
		t.Fatalf("NC = %+v; quiero RechazadaARCA sin número", nc)
	}
	if got := e.ventaEstado(v.ID); got != string(dominio.VentaDevueltaParcial) {
		t.Errorf("venta = %s; la devolución no se revierte (DevueltaParcial)", got)
	}
	if n := e.contar(`SELECT count(*) FROM devolucion WHERE id = ?`, res.Devolucion.ID); n != 1 {
		t.Errorf("la devolución %d desapareció", res.Devolucion.ID)
	}
	if got := e.estadoCbte(f.ID); got != "FacturadaCAE" {
		t.Errorf("factura = %s; quiero FacturadaCAE (no cambia sin CAE de la NC)", got)
	}
	if reservado := e.contar(`SELECT COALESCE(SUM(monto_centavos), 0) FROM comprobante_fiscal WHERE cbte_asociado_id = ? AND estado IN ('PendienteCAE', 'FacturadaCAE')`, f.ID); reservado != 0 {
		t.Errorf("saldo reservado = %d; quiero 0 (la rechazada no cuenta)", reservado)
	}
	// No reintenta sola: aunque ARCA vuelva, la NC sigue rechazada y no hay un segundo pedido.
	e.wsfe.Rechazar(0)
	e.reloj.Avanzar(time.Hour)
	e.drenar()
	if got := e.ncs(v.ID)[0].Estado; got != "RechazadaARCA" || len(e.solicitudes13()) != 1 {
		t.Errorf("NC = %s con %d pedidos; quiero RechazadaARCA y un solo pedido", got, len(e.solicitudes13()))
	}
}

// RN-10 outbox al menos una vez: reentregar ComprobanteEmisionPedida de la NC no duplica ni pide otro CAE.
func TestOutboxReentregaNoDuplicaNC(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	v := e.ventaFacturada()
	e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0])})
	e.drenar()
	nc := e.ncs(v.ID)
	if len(nc) != 1 || nc[0].Estado != "FacturadaCAE" {
		t.Fatalf("NC = %+v; quiero una FacturadaCAE", nc)
	}
	llamadas := e.wsfe.Llamadas()
	e.publicarCrudo(fiscalservicio.EventoComprobanteEmisionPedida, map[string]int64{"comprobante_id": nc[0].ID})
	e.publicarCrudo(fiscalservicio.EventoComprobanteEmisionPedida, map[string]int64{"comprobante_id": nc[0].ID})
	e.drenar()
	if e.wsfe.Llamadas() != llamadas || len(e.solicitudes13()) != 1 || len(e.ncs(v.ID)) != 1 {
		t.Errorf("la reentrega llamó a ARCA (%d → %d) o duplicó la NC (%d pedidos, %d NC)", llamadas, e.wsfe.Llamadas(), len(e.solicitudes13()), len(e.ncs(v.ID)))
	}
}

// RN-10 / ADR 0005: varias devoluciones a la vez de la misma venta; la escritura única de SQLite las serializa y la
// suma de NC reservadas nunca pasa del monto de la factura. Solo una prospera; las demás reciben un error de dominio.
func TestDevolucionesConcurrentesNoSuperanSaldo(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	v := e.ventaFacturada()
	f := e.facturas(v.ID)[0]
	const n = 6
	var wg sync.WaitGroup
	errs := make([]error, n)
	wg.Add(n)
	for i := range n {
		go func() {
			defer wg.Done()
			_, errs[i] = e.devolver(servicio.DevolverVentaPedido{VentaID: v.ID, Total: true})
		}()
	}
	wg.Wait()
	ok := 0
	for _, err := range errs {
		var de *dominio.Error
		switch {
		case err == nil:
			ok++
		case !errors.As(err, &de) && !errors.Is(err, dominio.ErrTicketModificado):
			t.Errorf("una devolución concurrente falló con un error que no es de dominio: %v", err)
		}
	}
	if ok != 1 {
		t.Errorf("devoluciones aceptadas = %d; quiero exactamente 1", ok)
	}
	if reservado := e.contar(`SELECT COALESCE(SUM(monto_centavos), 0) FROM comprobante_fiscal WHERE cbte_asociado_id = ? AND estado IN ('PendienteCAE', 'FacturadaCAE')`, f.ID); reservado != 1_000_000 {
		t.Errorf("NC reservadas = %d; quiero 1000000 (nunca más que la factura)", reservado)
	}
	if nc, dv := len(e.ncs(v.ID)), e.contar(`SELECT count(*) FROM devolucion`); nc != 1 || dv != 1 {
		t.Errorf("NC = %d, devoluciones = %d; quiero 1 y 1", nc, dv)
	}
}

// RNF-08 decisión 6, CP-11 offline: con ARCA caído la devolución se confirma igual; la NC espera (PendienteCAE) y la
// factura sigue FacturadaCAE hasta el CAE de la NC; al volver ARCA sale sola.
func TestDevolucionOfflineConfirmaConNCPendiente(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	v := e.ventaFacturada()
	f := e.facturas(v.ID)[0]
	e.wsfe.Err = errors.New("sin conexión")
	res := e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Total: true})
	if res.Venta.Estado != dominio.VentaAnulada || len(res.NotasCredito) != 1 || res.NotasCredito[0].Estado != "PendienteCAE" {
		t.Fatalf("resultado = %+v; quiero la venta Anulada con una NC PendienteCAE", res)
	}
	e.drenar()
	e.reloj.Avanzar(15 * time.Minute) // pasa el reintento del outbox
	e.drenar()
	if nc := e.ncs(v.ID); nc[0].Estado != "PendienteCAE" {
		t.Fatalf("NC con ARCA caído = %+v; quiero PendienteCAE", nc[0])
	}
	if got := e.estadoCbte(f.ID); got != "FacturadaCAE" {
		t.Errorf("factura con la NC esperando = %s; quiero FacturadaCAE", got)
	}
	if e.ventaEstado(v.ID) != string(dominio.VentaAnulada) {
		t.Errorf("la venta tiene que seguir Anulada")
	}
	e.wsfe.Err = nil
	e.reloj.Avanzar(15 * time.Minute)
	e.drenar()
	if nc := e.ncs(v.ID); nc[0].Estado != "FacturadaCAE" || e.estadoCbte(f.ID) != "AnuladaConNC" {
		t.Errorf("NC = %+v, factura = %s; quiero FacturadaCAE y AnuladaConNC cuando vuelve ARCA", nc[0], e.estadoCbte(f.ID))
	}
	if n := len(e.solicitudes13()); n != 1 {
		t.Errorf("pedidos tipo 13 = %d; quiero 1 (consultar antes de reenviar)", n)
	}
}

// RN-21 decisión 7: la NC va en el detalle de DEVOLUCION_REGISTRADA (ids y monto, sin el documento del cliente); no hay
// acción NC_EMITIDA y se pide un solo PIN.
func TestAuditoriaDevolucionConNC(t *testing.T) {
	e := nuevoEntornoNC(t, true)
	v := e.ventaFacturada()
	f := e.facturas(v.ID)[0]
	antes := e.pin.llamadas.Load()
	res := e.debeDevolver(servicio.DevolverVentaPedido{VentaID: v.ID, Items: item(v.Items[0]),
		Tramos: []dominio.TramoDevolucion{{Medio: dominio.MedioTransferencia, MontoCentavos: 300_000, ComprobanteID: f.ID}}})
	e.drenar()
	if got := e.pin.llamadas.Load() - antes; got != 1 {
		t.Errorf("se verificó el PIN %d veces; quiero 1 (el de la devolución cubre la NC)", got)
	}
	det, raw := e.detalleAuditoria()
	ncs, _ := det["notas_credito"].([]any)
	if len(ncs) != 1 {
		t.Fatalf("detalle = %s; quiero notas_credito con una NC", raw)
	}
	n, _ := ncs[0].(map[string]any)
	if n["comprobante_id"] != float64(f.ID) || n["nota_credito_id"] != float64(res.NotasCredito[0].ID) || n["monto_centavos"] != float64(300_000) {
		t.Errorf("notas_credito[0] = %v; quiero comprobante %d, NC %d y $3.000", n, f.ID, res.NotasCredito[0].ID)
	}
	trs, _ := det["tramos"].([]any)
	if len(trs) != 1 {
		t.Fatalf("tramos = %v; quiero 1", det["tramos"])
	}
	if tr, _ := trs[0].(map[string]any); tr["sin_nota_credito"] != false {
		t.Errorf("tramo = %v; quiero la clave sin_nota_credito: false", tr)
	}
	if strings.Contains(raw, "30123456") {
		t.Errorf("la auditoría trae el documento del cliente: %s", raw)
	}
	if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'NC_EMITIDA'`); n != 0 {
		t.Errorf("NC_EMITIDA = %d; esa acción no existe", n)
	}
	if acciones := e.contar(`SELECT count(DISTINCT accion) FROM log_auditoria WHERE accion LIKE 'NC%'`); acciones != 0 {
		t.Errorf("hay %d acciones de NC en la auditoría; quiero 0", acciones)
	}
	if !slices.Contains(servicio.Acciones(), servicio.AccionDevolucionRegistrada) {
		t.Error("falta DEVOLUCION_REGISTRADA")
	}
}
