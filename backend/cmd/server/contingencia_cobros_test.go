// RN-28.5 a 28.7, RN-23.7, RN-04 @AND-2 (T-AND2-04): los pagos digitales de una venta sin sistema y sus cobros recibidos.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

const montoSinSistema = int64(1_455_500)

// conCuentaMP deja una cuenta que mira sus cobros y factura sola, con el CUIT listo para emitir.
func (v venderPC) conCuentaMP(medio string) int64 {
	v.t.Helper()
	id := v.cuentaMP(medio, "TEST-sin-sistema-"+medio)
	ejecutar(v.t, v.dir, `UPDATE cuenta_cobro SET ver_cobros = 1, facturar_automatico = 1, facturar_desde = '2000-01-01T00:00:00.000Z',
		rubro_id = 1, admite_tarjeta = 1, admite_tarjeta_manual = 1 WHERE id = ?`, id)
	ejecutar(v.t, v.dir, "UPDATE cuit_monotributo SET punto_venta = 4")
	return id
}

func (v venderPC) cobroRecibido(cuenta int64, idExterno string, monto int64, fecha time.Time, tipo, estado string) int64 {
	v.t.Helper()
	return ejecutar(v.t, v.dir, `INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, cuenta, idExterno, monto, db.Fecha(fecha), tipo, estado, db.Fecha(time.Now()))
}

func (v venderPC) facturas() int {
	v.t.Helper()
	return consultar(v.t, v.dir, "SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 11 AND estado <> 'Descartado'")
}

// eventosListos espera a que el worker haya decidido sobre todas las ventas pasadas.
func (v venderPC) eventosListos() {
	v.t.Helper()
	esperarQue(v.t, "se procesan los eventos de la venta", func() bool {
		return consultar(v.t, v.dir, "SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada' AND estado <> 'PROCESADO'") == 0
	})
}

// adelantarEspera hace que el worker mire ya la factura que espera su cobro: solo lo hace una vez por minuto.
func (v venderPC) adelantarEspera() {
	v.t.Helper()
	ejecutar(v.t, v.dir, "UPDATE outbox SET proximo_intento = ? WHERE evento = 'VentaFacturacionPedida' AND estado = 'PENDIENTE'", db.Fecha(time.Now()))
}

// HU-24, CP-111: la transferencia que llegó un minuto después se une sola, y hay una sola factura.
func TestSinSistema_TransferenciaQueLlego(t *testing.T) {
	v := nuevoVenderPC(t, true)
	cuenta := v.conCuentaMP("transferencia")
	hora := haceHoras(2)
	cobro := v.cobroRecibido(cuenta, "mp-1", montoSinSistema, hora.Add(time.Minute), "TRANSFERENCIA_CVU", "Recibido")
	l := lote(v.ventaCel("k-1", hora, montoSinSistema, digital("TRANSFERENCIA", cuenta)))
	if _, rev := v.duenoTel.revisar(l); len(rev[0].Cobros) != 1 || rev[0].Cobros[0].ID != cobro {
		t.Fatalf("revisar = %+v; quiero el cobro %d", rev, cobro)
	}
	r := v.duenoTel.pasar(l)
	quiereEstados(t, r, "pasada")
	if !r[0].Unida || r[0].Esperando {
		t.Errorf("respuesta = %+v; quiero unida", r[0])
	}
	if n := consultar(t, v.dir, "SELECT count(*) FROM cobro_recibido c JOIN pago p ON p.id = c.pago_id AND p.id_externo = 'mp-1' WHERE c.id = ? AND p.venta_id = ?", cobro, r[0].VentaID); n != 1 {
		t.Error("la venta no quedó unida al cobro")
	}
	esperarQue(t, "sale la factura de la venta", func() bool { return v.facturas() == 1 })
	if n := consultar(t, v.dir, "SELECT monto_centavos FROM comprobante_fiscal"); int64(n) != montoSinSistema {
		t.Errorf("factura por %d; quiero %d", n, montoSinSistema)
	}
}

// RN-28.5: un cobro ya facturado no vuelve a facturarse por unirse a la venta (QR: el cobro es «otro ingreso»).
func TestSinSistema_CobroYaFacturado(t *testing.T) {
	v := nuevoVenderPC(t, true)
	cuenta := v.conCuentaMP("qr")
	hora := haceHoras(2)
	cobro := v.cobroRecibido(cuenta, "mp-1", montoSinSistema, hora.Add(time.Minute), "OTRO_INGRESO", "AFacturar")
	ejecutar(t, v.dir, `INSERT INTO comprobante_fiscal (cobro_recibido_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
			condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
		SELECT ?, cuit, 4, 11, 99, '0', 5, ?, 'PendienteCAE', 0, ?, ? FROM cuenta_cobro WHERE id = ?`,
		cobro, montoSinSistema, db.Fecha(hora), db.Fecha(hora), cuenta)
	r := v.duenoTel.pasar(lote(v.ventaCel("k-1", hora, montoSinSistema, digital("QR", cuenta))))
	quiereEstados(t, r, "pasada")
	if !r[0].Unida {
		t.Errorf("respuesta = %+v; quiero unida", r[0])
	}
	v.eventosListos()
	esperarQue(t, "se decide la factura de la venta", func() bool {
		return consultar(t, v.dir, "SELECT count(*) FROM outbox WHERE evento = 'VentaFacturacionPedida' AND estado = 'PROCESADO'") == 1
	})
	if n := v.facturas(); n != 1 {
		t.Errorf("facturas = %d; quiero 1: la del cobro ya es la de la venta", n)
	}
}

// HU-24: sin ningún cobro la venta entra sin factura y espera; si el cobro aparece después, se une sola.
func TestSinSistema_NoApareceYLlegaDespues(t *testing.T) {
	v := nuevoVenderPC(t, true)
	cuenta := v.conCuentaMP("transferencia")
	hora := haceHoras(2)
	r := v.duenoTel.pasar(lote(v.ventaCel("k-1", hora, montoSinSistema, digital("TRANSFERENCIA", cuenta))))
	quiereEstados(t, r, "pasada")
	if r[0].Unida || !r[0].Esperando {
		t.Fatalf("respuesta = %+v; quiero esperando", r[0])
	}
	v.eventosListos()
	if n := v.facturas(); n != 0 {
		t.Fatalf("facturas = %d; quiero 0", n)
	}
	s, b := v.pedir("GET", "/api/transferencias-a-elegir", nil, nil)
	var abiertas struct {
		Transferencias []struct {
			VentaID    int64 `json:"venta_id"`
			SinSistema bool  `json:"sin_sistema"`
		} `json:"transferencias"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &abiertas) != nil || len(abiertas.Transferencias) != 1 ||
		abiertas.Transferencias[0].VentaID != r[0].VentaID || !abiertas.Transferencias[0].SinSistema {
		t.Fatalf("a elegir = %d %s; quiero la venta sin sistema", s, b)
	}
	// Antes de la hora de la venta no es de ella.
	v.cobroRecibido(cuenta, "mp-antes", montoSinSistema, hora.Add(-13*time.Hour), "TRANSFERENCIA_CVU", "Recibido")
	v.cobroRecibido(cuenta, "mp-1", montoSinSistema, hora.Add(3*time.Minute), "TRANSFERENCIA_CVU", "Recibido")
	// Pasar otra venta de la misma cuenta vuelve a buscar.
	quiereEstados(t, v.duenoTel.pasar(lote(v.ventaCel("k-2", haceHoras(1), 77_700, digital("TRANSFERENCIA", cuenta)))), "pasada")
	if n := consultar(t, v.dir, "SELECT count(*) FROM pago WHERE venta_id = ? AND id_externo = 'mp-1'", r[0].VentaID); n != 1 {
		t.Error("el cobro que llegó después no se unió")
	}
	v.adelantarEspera()
	esperarQue(t, "sale la factura", func() bool { return v.facturas() == 1 })
}

// RN-28.5: con dos cobros posibles elige quien pasa; si no elige, espera al Dueño. Dos ventas iguales no se pelean un cobro.
func TestSinSistema_DosCandidatos(t *testing.T) {
	v := nuevoVenderPC(t, true)
	cuenta := v.conCuentaMP("transferencia")
	hora := haceHoras(3)
	v.cobroRecibido(cuenta, "mp-1", montoSinSistema, hora.Add(time.Minute), "TRANSFERENCIA_CVU", "Recibido")
	dos := v.cobroRecibido(cuenta, "mp-2", montoSinSistema, hora.Add(2*time.Minute), "TRANSFERENCIA_CVU", "Recibido")
	sinElegir := v.duenoTel.pasar(lote(v.ventaCel("k-1", hora, montoSinSistema, digital("TRANSFERENCIA", cuenta))))
	if sinElegir[0].Unida || !sinElegir[0].Esperando {
		t.Errorf("sin elegir = %+v; quiero esperando", sinElegir[0])
	}
	otra := digital("TRANSFERENCIA", cuenta)
	otra["cobro_recibido_id"] = dos
	r := v.duenoTel.pasar(lote(v.ventaCel("k-2", hora, montoSinSistema, otra)))
	if !r[0].Unida || consultar(t, v.dir, "SELECT count(*) FROM pago WHERE venta_id = ? AND id_externo = 'mp-2'", r[0].VentaID) != 1 {
		t.Errorf("eligiendo = %+v; quiero unida a mp-2", r[0])
	}
}

func TestSinSistema_DosVentasUnCobro(t *testing.T) {
	v := nuevoVenderPC(t, true)
	cuenta := v.conCuentaMP("transferencia")
	hora := haceHoras(3)
	v.cobroRecibido(cuenta, "mp-1", montoSinSistema, hora.Add(10*time.Minute), "TRANSFERENCIA_CVU", "Recibido")
	r := v.duenoTel.pasar(lote(v.ventaCel("k-1", hora, montoSinSistema, digital("TRANSFERENCIA", cuenta)),
		v.ventaCel("k-2", hora.Add(5*time.Minute), montoSinSistema, digital("TRANSFERENCIA", cuenta))))
	quiereEstados(t, r, "pasada", "pasada")
	if r[0].Unida || r[1].Unida {
		t.Errorf("respuesta = %+v; con un cobro para dos ventas no se adivina", r)
	}
	v.eventosListos()
	if n := v.facturas(); n != 0 {
		t.Errorf("facturas = %d; quiero 0", n)
	}
}

// CP-118, RN-28.6: la tarjeta de una cuenta que mira sus cobros espera el suyo; la de otra terminal se factura al pasar.
func TestSinSistema_Tarjeta(t *testing.T) {
	v := nuevoVenderPC(t, true)
	mp := v.conCuentaMP("qr")
	banco := v.cuentaManual("Payway", "tarjeta")
	hora := haceHoras(2)
	l := lote(v.ventaCel("k-mp", hora, montoSinSistema, digital("TARJETA", mp)), v.ventaCel("k-banco", hora, 250_000, digital("TARJETA", banco)))
	if _, rev := v.duenoTel.revisar(l); !rev[0].EsperaCobro || rev[1].EsperaCobro {
		t.Errorf("revisar = %+v; quiero que espere solo la de Mercado Pago", rev)
	}
	r := v.duenoTel.pasar(l)
	quiereEstados(t, r, "pasada", "pasada")
	if !r[0].Esperando || r[1].Esperando {
		t.Errorf("respuesta = %+v; quiero que espere solo la de Mercado Pago", r)
	}
	esperarQue(t, "sale la factura de la otra terminal", func() bool { return v.facturas() == 1 })
	v.eventosListos()
	if n := consultar(t, v.dir, "SELECT monto_centavos FROM comprobante_fiscal"); n != 250_000 || v.facturas() != 1 {
		t.Errorf("factura = %d (%d); quiero solo la de 250.000", n, v.facturas())
	}
}

// RN-28.5: una transferencia a una cuenta que no mira sus cobros nunca se factura por haberla anotado.
func TestSinSistema_TransferenciaABanco(t *testing.T) {
	v := nuevoVenderPC(t, true)
	banco := v.cuentaManual("Banco", "transferencia")
	ejecutar(t, v.dir, "UPDATE cuit_monotributo SET punto_venta = 4")
	r := v.duenoTel.pasar(lote(v.ventaCel("k-1", haceHoras(1), montoSinSistema, digital("TRANSFERENCIA", banco))))
	if !r[0].Esperando {
		t.Errorf("respuesta = %+v; quiero esperando al Dueño", r[0])
	}
	v.eventosListos()
	if n := v.facturas(); n != 0 {
		t.Fatalf("facturas = %d; quiero 0", n)
	}
	pago := consultar(t, v.dir, "SELECT id FROM pago")
	if s, b := v.post(fmt.Sprintf("/api/transferencias-a-elegir/%d", pago), map[string]any{"ninguna": true, "pin": pinBueno}); s != http.StatusOK {
		t.Fatalf("«Ninguna de estas» = %d %s", s, b)
	}
	v.adelantarEspera()
	esperarQue(t, "sale la factura que eligió el Dueño", func() bool { return v.facturas() == 1 })
}

// RN-23.7, CP-111: el Cierre Z no factura los cobros de una cuenta con ventas sin sistema sin unir o todavía en el celular.
func TestSinSistema_ElCierreNoFacturaElCobro(t *testing.T) {
	v := nuevoVenderPC(t, true)
	cuenta := v.conCuentaMP("transferencia")
	hora := haceHoras(2)
	a := v.cobroRecibido(cuenta, "mp-a", montoSinSistema, hora.Add(5*time.Minute), "TRANSFERENCIA_CVU", "Recibido")
	facturables := func() []int64 {
		t.Helper()
		s, b := v.pedir("GET", "/api/cobros-recibidos/cierre-z", nil, nil)
		var r struct {
			SeFacturan struct {
				IDs []int64 `json:"ids"`
			} `json:"se_facturan"`
		}
		if s != http.StatusOK || json.Unmarshal(b, &r) != nil {
			t.Fatalf("vista previa = %d %s", s, b)
		}
		var propios []int64
		for _, id := range r.SeFacturan.IDs {
			if id == a {
				propios = append(propios, id)
			}
		}
		return propios
	}
	if got := facturables(); len(got) != 1 {
		t.Fatalf("sin ventas sin sistema = %v; quiero que se facture", got)
	}
	aviso := func(ventas ...map[string]any) {
		t.Helper()
		if ventas == nil {
			ventas = []map[string]any{}
		}
		if s, b := v.anaTel.pedir("PUT", rutaPendientes, map[string]any{"celular": "cel-ana", "ventas": ventas}); s != http.StatusOK {
			t.Fatalf("avisar pendientes = %d %s", s, b)
		}
	}
	aviso(map[string]any{"clave": "k-1", "hora": db.Fecha(hora), "total_centavos": 99_900, "cuenta_cobro_id": cuenta})
	if got := facturables(); len(got) != 0 {
		t.Errorf("con una venta sin pasar de esa cuenta = %v; quiero que espere", got)
	}
	aviso()
	if got := facturables(); len(got) != 1 {
		t.Errorf("sin nada pendiente = %v; quiero que se facture", got)
	}
	// Pasada y sin unir (otro monto): sigue esperando.
	quiereEstados(t, v.duenoTel.pasar(lote(v.ventaCel("k-1", hora, 99_900, digital("TRANSFERENCIA", cuenta)))), "pasada")
	if got := facturables(); len(got) != 0 {
		t.Errorf("con una venta sin unir = %v; quiero que espere", got)
	}
}
