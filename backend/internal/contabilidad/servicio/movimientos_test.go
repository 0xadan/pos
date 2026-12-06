// RF-50 (retiro y pago a proveedor), RF-69 (ingreso de valores), RF-20
// (turno abierto), RN-22 (esperado), RN-21 (auditoría en la misma tx),
// RF-39 / propuesta 0009 (pulso del cajón en R, Y y Alt+I), RN-13 y ADR 0018
// (ventanas 60 s / 120 s), CP-15 (retiro), @PC-1 HU-06 (parcial), HU-18,
// HU-20: RegistrarMovimiento con SQLite real, reloj falso y outbox real.
// T-PC1-18 tanda 2. Contrato en caja_ayudas_test.go.
package servicio_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
)

func (e *entornoCaja) esperado() int64 {
	e.t.Helper()
	esp, err := e.svc.EfectivoEsperadoTurnoAbierto(e.t.Context())
	if err != nil {
		e.t.Fatalf("EfectivoEsperadoTurnoAbierto: %v", err)
	}
	return int64(esp.EsperadoEfectivoCentavos)
}

// CP-15 (retiro) RF-50 @PC-1 HU-06 (parcial): R $50.000 baja $50.000 el esperado.
func TestMovimiento_Retiro_DescuentaDelEsperado_CP15(t *testing.T) {
	e := nuevaCaja(t)
	tu := e.abrir(10_000_000) // fondo $100.000
	e.ventaEfectivo(tu.ID, 2_000_000, 0)
	if got := e.esperado(); got != 12_000_000 {
		t.Fatalf("esperado antes = %d; quiero 12000000", got)
	}
	e.avanzar()
	m := e.mov(dominio.MovCajaRetiro, 5_000_000, "", 0)
	if m.ID <= 0 || m.TurnoID != tu.ID || m.Tipo != dominio.MovCajaRetiro || m.MontoCentavos != 5_000_000 ||
		m.Concepto != nil || m.ProveedorID != nil || m.ProveedorNombre != nil || m.UsuarioID != e.dueno {
		t.Fatalf("movimiento = %+v", m)
	}
	if !m.FechaHora.Equal(e.ahoraMs()) || m.FechaHora.Location() != time.UTC {
		t.Errorf("fecha_hora = %v; quiero %v en UTC", m.FechaHora, e.ahoraMs())
	}
	if got := e.esperado(); got != 7_000_000 {
		t.Fatalf("esperado después del retiro = %d; quiero 7000000 (−$50.000)", got)
	}
	esp, err := e.svc.EfectivoEsperadoTurnoAbierto(t.Context())
	if err != nil || esp.RetirosCentavos != 5_000_000 {
		t.Fatalf("RetirosCentavos = %+v, %v; quiero 5000000", esp, err)
	}
	if n := e.contar("SELECT count(*) FROM movimiento_caja WHERE tipo = 'RETIRO' AND monto_centavos = 5000000 AND turno_id = ?", tu.ID); n != 1 {
		t.Fatalf("filas RETIRO = %d; quiero 1", n)
	}
}

// @PC-1 HU-18 "Ingreso de valores" RF-69 RN-22: fondo $20.000 + Alt+I $10.000
// "Cambio del banco" → esperado $30.000; el X lo muestra con su concepto.
func TestMovimiento_IngresoDeValores_HU18(t *testing.T) {
	e := nuevaCaja(t)
	tu := e.abrir(2_000_000)
	e.avanzar()
	m := e.mov(dominio.MovCajaIngreso, 1_000_000, "  Cambio del banco  ", 0)
	if m.Concepto == nil || *m.Concepto != "Cambio del banco" {
		t.Fatalf("concepto = %v; quiero recortado «Cambio del banco»", m.Concepto)
	}
	if got := e.esperado(); got != 3_000_000 {
		t.Fatalf("esperado = %d; quiero 3000000", got)
	}
	r, err := e.svc.CierreX(conCaja(t), false, nil)
	if err != nil {
		t.Fatalf("CierreX: %v", err)
	}
	if r.TurnoID != tu.ID || r.Componentes.IngresosCentavos != 1_000_000 || r.Componentes.FondoFijoCentavos != 2_000_000 {
		t.Fatalf("resumen = %+v", r)
	}
	if len(r.Movimientos) != 1 || r.Movimientos[0].ID != m.ID || r.Movimientos[0].Tipo != dominio.MovCajaIngreso ||
		r.Movimientos[0].Concepto == nil || *r.Movimientos[0].Concepto != "Cambio del banco" {
		t.Fatalf("movimientos del X = %+v", r.Movimientos)
	}
	// Alt+I sin concepto: rechazado (RF-69), sin escribir nada.
	antes := e.totalFilas()
	_, err = e.svc.RegistrarMovimiento(conCaja(t), dominio.PedidoMovimiento{Tipo: dominio.MovCajaIngreso, MontoCentavos: 100_000})
	if !errors.Is(err, dominio.ErrConceptoInvalido) {
		t.Fatalf("ingreso sin concepto = %v; quiero ErrConceptoInvalido", err)
	}
	if e.totalFilas() != antes {
		t.Fatalf("filas = %v; quiero %v (sin escribir)", e.totalFilas(), antes)
	}
}

// @PC-1 HU-20 RN-22: "Distribuidora Sur" + Y $40.000 baja el esperado y el X
// muestra el pago con el nombre; proveedor de baja o inexistente se rechaza
// sin insertar nada.
func TestMovimiento_PagoProveedor_HU20(t *testing.T) {
	e := nuevaCaja(t)
	e.abrir(5_000_000)
	// Alta rápida: por SQL (el catálogo da el alta en la API; contabilidad no lo importa).
	sur := e.proveedor("Distribuidora Sur", false)
	e.avanzar()
	m := e.mov(dominio.MovCajaPagoProveedor, 4_000_000, "", sur)
	if m.ProveedorID == nil || *m.ProveedorID != sur || m.ProveedorNombre == nil || *m.ProveedorNombre != "Distribuidora Sur" {
		t.Fatalf("pago = %+v; quiero proveedor %d «Distribuidora Sur»", m, sur)
	}
	if got := e.esperado(); got != 1_000_000 {
		t.Fatalf("esperado = %d; quiero 1000000 (50.000 − 40.000)", got)
	}
	r, err := e.svc.CierreX(conCaja(t), false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Componentes.PagosProveedorCentavos != 4_000_000 || len(r.Movimientos) != 1 ||
		r.Movimientos[0].ProveedorNombre == nil || *r.Movimientos[0].ProveedorNombre != "Distribuidora Sur" {
		t.Fatalf("X = %+v", r)
	}

	baja := e.proveedor("Lácteos del Oeste", true)
	for _, c := range []struct {
		nombre string
		id     int64
	}{{"de baja", baja}, {"inexistente", 9999}} {
		t.Run(c.nombre, func(t *testing.T) {
			antes := e.totalFilas()
			id := c.id
			_, err := e.svc.RegistrarMovimiento(conCaja(t), dominio.PedidoMovimiento{
				Tipo: dominio.MovCajaPagoProveedor, MontoCentavos: 100_000, ProveedorID: &id})
			if !errors.Is(err, dominio.ErrProveedorInvalido) {
				t.Fatalf("err = %v; quiero ErrProveedorInvalido", err)
			}
			if e.totalFilas() != antes {
				t.Fatalf("filas = %v; quiero %v", e.totalFilas(), antes)
			}
		})
	}
}

// RF-20: sin turno abierto (nunca abierto o ya cerrado) no hay movimiento,
// ni auditoría, ni outbox. Sin sesión, ErrSinDispositivo.
func TestMovimiento_SinTurno_Rechaza(t *testing.T) {
	e := nuevaCaja(t)
	sur := e.proveedor("Distribuidora Sur", false)
	pedidos := []dominio.PedidoMovimiento{
		{Tipo: dominio.MovCajaRetiro, MontoCentavos: 100_000},
		{Tipo: dominio.MovCajaIngreso, MontoCentavos: 100_000, Concepto: ptr("Cambio")},
		{Tipo: dominio.MovCajaPagoProveedor, MontoCentavos: 100_000, ProveedorID: &sur},
	}
	probar := func(caso string) {
		t.Run(caso, func(t *testing.T) {
			for _, p := range pedidos {
				if _, err := e.svc.RegistrarMovimiento(conCaja(t), p); !errors.Is(err, dominio.ErrSinTurno) {
					t.Errorf("%s = %v; quiero ErrSinTurno", p.Tipo, err)
				}
			}
			if f := e.totalFilas(); f != [3]int{0, 0, 0} {
				t.Errorf("filas (mov, outbox, auditoría) = %v; quiero ceros", f)
			}
			if e.pub.Despertares() != 0 {
				t.Errorf("Despertar sin movimiento")
			}
		})
	}
	probar("nunca abierto")
	tu := e.abrir(2_000_000)
	e.cerrar(tu.ID)
	probar("turno cerrado")

	e.abrir(2_000_000)
	if _, err := e.svc.RegistrarMovimiento(t.Context(), pedidos[0]); !errors.Is(err, servicio.ErrSinDispositivo) {
		t.Errorf("sin sesión = %v; quiero ErrSinDispositivo", err)
	}
}

// Propuesta 0009 (RF-39), RN-13, ADR 0018: en la misma tx que el movimiento
// quedan CajonAperturaPedida (vence a los 60 s) y después CajaImpresionPedida
// tipo MOVIMIENTO (vence a los 120 s); Despertar una vez, después del commit.
func TestMovimiento_PulsoCajonYTicketInterno(t *testing.T) {
	casos := []struct {
		nombre   string
		tipo     dominio.TipoMovimiento
		concepto string
		conProv  bool
	}{
		{"R retiro", dominio.MovCajaRetiro, "", false},
		{"Y pago a proveedor", dominio.MovCajaPagoProveedor, "Factura 0001-123", true},
		{"Alt+I ingreso", dominio.MovCajaIngreso, "Cambio del banco", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevaCaja(t)
			tu := e.abrir(2_000_000)
			var prov int64
			if c.conProv {
				prov = e.proveedor("Distribuidora Sur", false)
			}
			// Con nanosegundos: vence_en sale de la hora truncada a ms.
			e.reloj.Avanzar(7*time.Minute + 1_234_567*time.Nanosecond)
			ahora := e.ahoraMs()
			m := e.mov(c.tipo, 300_000, c.concepto, prov)

			filas := e.outbox()
			if len(filas) != 2 {
				t.Fatalf("eventos = %d; quiero 2 (pulso y ticket interno): %+v", len(filas), filas)
			}
			if filas[0].Evento != servicio.EventoCajonAperturaPedida || filas[1].Evento != servicio.EventoCajaImpresionPedida {
				t.Fatalf("eventos = %s, %s; quiero primero el pulso y después el ticket", filas[0].Evento, filas[1].Evento)
			}
			for _, f := range filas {
				if f.Estado != "PENDIENTE" {
					t.Errorf("%s en %s; quiero PENDIENTE", f.Evento, f.Estado)
				}
				if strings.Contains(f.Payload, "esperado") {
					t.Errorf("el payload revela el esperado: %s", f.Payload)
				}
			}
			pc := decodificar[payloadCajon](e, filas[0])
			if pc.MovimientoID == nil || *pc.MovimientoID != m.ID || pc.DispositivoID != cajaPC.ID ||
				pc.VenceEn == nil || !pc.VenceEn.Equal(ahora.Add(servicio.VentanaCajon)) {
				t.Fatalf("CajonAperturaPedida = %s; quiero movimiento %d y vence_en %v", filas[0].Payload, m.ID, ahora.Add(60*time.Second))
			}
			pi := decodificar[payloadCaja](e, filas[1])
			if pi.Tipo != servicio.ImpresionMovimiento || pi.MovimientoID == nil || *pi.MovimientoID != m.ID ||
				pi.MovimientoTipo == nil || *pi.MovimientoTipo != string(c.tipo) || pi.TurnoID != tu.ID ||
				pi.Reimpresion == nil || *pi.Reimpresion || pi.DispositivoID != cajaPC.ID ||
				pi.VenceEn == nil || !pi.VenceEn.Equal(ahora.Add(servicio.VentanaImpresion)) {
				t.Fatalf("CajaImpresionPedida = %s", filas[1].Payload)
			}
			if e.pub.Despertares() != 1 {
				t.Fatalf("Despertares = %d; quiero 1", e.pub.Despertares())
			}
		})
	}
	if servicio.VentanaCajon != 60*time.Second || servicio.VentanaImpresion != 120*time.Second {
		t.Fatalf("ventanas = %v / %v; quiero 60 s / 120 s", servicio.VentanaCajon, servicio.VentanaImpresion)
	}
	if servicio.EventoCajonAperturaPedida != "CajonAperturaPedida" || servicio.EventoCajaImpresionPedida != "CajaImpresionPedida" ||
		servicio.ImpresionMovimiento != "MOVIMIENTO" || servicio.ImpresionCierreX != "CIERRE_X" || servicio.ImpresionCierreZ != "CIERRE_Z" {
		t.Fatal("nombres de eventos o tipos de impresión distintos del plan")
	}
}

// Outbox RN-21: si publicar falla, no queda movimiento, ni auditoría, ni
// evento (rollback), y no se despierta al worker. Con la auditoría que no
// acepta la acción, tampoco.
func TestMovimiento_Atomicidad(t *testing.T) {
	t.Run("falla el outbox", func(t *testing.T) {
		e := nuevaCaja(t)
		e.abrir(2_000_000)
		e.pub.FallarCon(errors.New("disco lleno"))
		if _, err := e.svc.RegistrarMovimiento(conCaja(t), dominio.PedidoMovimiento{Tipo: dominio.MovCajaRetiro, MontoCentavos: 100_000}); err == nil {
			t.Fatal("RegistrarMovimiento con el outbox caído no falló")
		}
		if f := e.totalFilas(); f != [3]int{0, 0, 0} {
			t.Fatalf("filas (mov, outbox, auditoría) = %v; quiero ceros", f)
		}
		if e.pub.Despertares() != 0 {
			t.Fatal("Despertar tras una falla")
		}
		e.pub.FallarCon(nil)
		e.mov(dominio.MovCajaRetiro, 100_000, "", 0)
		if f := e.totalFilas(); f != [3]int{1, 2, 1} {
			t.Fatalf("filas tras el reintento = %v; quiero [1 2 1]", f)
		}
	})
	t.Run("falla la auditoría", func(t *testing.T) {
		// Auditoría sin las acciones de caja: Registrar falla dentro de la tx.
		ec := nuevaCajaDe(t, armar(t, opciones{dueno: duenoConPIN, acciones: []string{servicio.AccionTurnoAbierto}, cfg: porDefecto}))
		ec.abrir(2_000_000)
		if _, err := ec.svc.RegistrarMovimiento(conCaja(t), dominio.PedidoMovimiento{Tipo: dominio.MovCajaRetiro, MontoCentavos: 100_000}); err == nil {
			t.Fatal("RegistrarMovimiento con la auditoría rechazando no falló")
		}
		if f := ec.totalFilas(); f != [3]int{0, 0, 0} {
			t.Fatalf("filas (mov, outbox, auditoría) = %v; quiero ceros", f)
		}
	})
}

// Supuesto 4 y arqueo ciego: un retiro mayor que el esperado se acepta (el
// esperado queda negativo) y ni el error ni la respuesta lo revelan.
func TestMovimiento_SuperaEsperado_SeAcepta(t *testing.T) {
	e := nuevaCaja(t)
	e.abrir(2_000_000)
	m := e.mov(dominio.MovCajaRetiro, 5_000_000, "", 0)
	if m.MontoCentavos != 5_000_000 {
		t.Fatalf("retiro = %+v", m)
	}
	if got := e.esperado(); got != -3_000_000 {
		t.Fatalf("esperado = %d; quiero -3000000", got)
	}
	// Un rechazo por monto no menciona el esperado.
	_, err := e.svc.RegistrarMovimiento(conCaja(t), dominio.PedidoMovimiento{Tipo: dominio.MovCajaRetiro, MontoCentavos: 0})
	if !errors.Is(err, dominio.ErrMontoInvalido) {
		t.Fatalf("monto 0 = %v; quiero ErrMontoInvalido", err)
	}
	if strings.Contains(strings.ToLower(err.Error()), "esperado") {
		t.Fatalf("el error revela el esperado: %v", err)
	}
	// GASTO no se acepta por esta vía (supuesto 11).
	if _, err := e.svc.RegistrarMovimiento(conCaja(t), dominio.PedidoMovimiento{Tipo: dominio.MovCajaGasto, MontoCentavos: 100_000}); err == nil {
		t.Fatal("GASTO se aceptó")
	}
}
