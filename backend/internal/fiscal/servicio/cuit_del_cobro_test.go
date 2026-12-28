// RN-16, RN-23.5 (auditoría 2026-12-25, I26): el pago se anotó en una cuenta y el cobro elegido entró en otra, de otro
// CUIT: factura el CUIT de la cuenta que cobró, y la conciliación lo cuenta ahí.
package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
)

// unirCobro une el pago a un cobro recibido sin factura de la cuenta de ese CUIT.
func unirCobro(e *fiscaltest.Entorno, pago int64, cuit string, monto int64) {
	e.T.Helper()
	f := db.Fecha(e.Reloj.Ahora())
	e.SQL(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, pago_id, created_at)
		VALUES ((SELECT id FROM cuenta_cobro WHERE cuit = ? ORDER BY id LIMIT 1), 'mp:i26', ?, ?, 'TRANSFERENCIA_CVU', 'Recibido', ?, ?)`,
		cuit, monto, f, pago, f)
}

func TestFacturacion_CuitDeLaCuentaQueCobro(t *testing.T) {
	const monto = 400_000
	for nombre, pedir := range map[string]func(*fz) (pago, evento int64){
		"venta": func(f *fz) (int64, int64) {
			v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: monto, Cuit: cuitA})
			return v.Pagos[0], f.pedirVenta(v.ID, nil)
		},
		"cobro de cuenta": func(f *fz) (int64, int64) {
			pago := f.NuevoPagoCC(cuitA, monto)
			f.imputarCC(pago, monto, 1)
			return pago, f.pedirCC(pago, nil)
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			f := nuevoFz(t)
			f.CuentaCobro(cuitB)
			f.SinPuntoVenta(cuitB)
			pago, ev := pedir(f)
			unirCobro(f.Entorno, pago, cuitB, monto)
			f.procesar()
			if est, _, _ := f.estadoEvento(ev); est != "PENDIENTE" || len(f.comprobantes()) != 0 {
				t.Fatalf("evento %s, comprobantes %+v; quiero que espere el punto de venta del CUIT que cobró", est, f.comprobantes())
			}
			f.PuntoVenta(cuitB, 3)
			f.Reloj.Avanzar(servicio.EsperaPuntoVentaFaltante + time.Second)
			f.procesar()
			cs := f.comprobantes()
			if len(cs) != 1 || cs[0].Cuit != cuitB || cs[0].PV != 3 || cs[0].Monto != monto || cs[0].PagoID.Int64 != pago {
				t.Fatalf("comprobantes = %+v; quiero uno, del CUIT que cobró (%s)", cs, cuitB)
			}
		})
	}
}

// La lista «Sin factura» nombra la cuenta que cobró: es la del CUIT al que le falta el punto de venta.
func TestPendientes_NombraLaCuentaQueCobro(t *testing.T) {
	c := nuevoCt(t)
	c.CuentaCobro(cuitB)
	c.SinPuntoVenta(cuitB)
	v := c.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 400_000, Cuit: cuitA})
	c.pedirVenta(v.ID, nil)
	unirCobro(c.Entorno, v.Pagos[0], cuitB, 400_000)
	c.procesar()
	evs := c.pendientes().Eventos
	if len(evs) != 1 || evs[0].CuentaNombre == nil || evs[0].MontoCentavos != 400_000 {
		t.Fatalf("eventos = %+v; quiero uno por 400000 con su cuenta", evs)
	}
	var quiero string
	if err := c.Base.Lector().QueryRowContext(t.Context(), `SELECT nombre FROM cuenta_cobro WHERE cuit = ? ORDER BY id LIMIT 1`, cuitB).Scan(&quiero); err != nil {
		t.Fatal(err)
	}
	if got := *evs[0].CuentaNombre; got != quiero {
		t.Errorf("cuenta = %q; quiero la que cobró, %q", got, quiero)
	}
}

func TestConciliacion_PagoUnidoACobroDeOtroCuit(t *testing.T) {
	e := nuevoEntornoConc(t)
	ahora := e.Reloj.Ahora().UTC().Format(iso)
	venta, pago, comp := e.semilla(cuitA, 400_000, 400_000, ahora, "", "")
	unirCobro(e.Entorno, pago, cuitB, 400_000)
	e.SQL(`INSERT INTO comprobante_fiscal (venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at) VALUES (?, ?, ?, 2, 11, 99, '0', 5, 400000, 'PendienteCAE', 0, ?, ?)`,
		venta, pago, cuitB, ahora, ahora)
	if err := e.Base.Lector().QueryRowContext(t.Context(), `SELECT max(id) FROM comprobante_fiscal`).Scan(&comp); err != nil {
		t.Fatal(err)
	}
	e.emitir(comp, e.Reloj.Ahora().Format("2006-01-02"))
	cobrado := func(cuit string) (n int64) {
		c := e.conciliar("2026-12", "")
		for _, x := range c.Cuits {
			if x.CUIT == cuit {
				n = int64(x.CobradoDigital)
			}
		}
		return n
	}
	if c := e.conciliar("2026-12", ""); len(c.Inconsistencias) != 0 {
		t.Errorf("inconsistencias = %+v; quiero 0", c.Inconsistencias)
	}
	if a, b := cobrado(cuitA), cobrado(cuitB); a != 0 || b != 400_000 {
		t.Errorf("cobrado A %d, B %d; quiero 0 y 400000", a, b)
	}
	// La devolución sale anotada en la cuenta del pago y resta donde se sumó.
	e.SQL(`INSERT INTO devolucion (venta_id, tipo, usuario_id, motivo, total, monto_centavos, fecha_hora, created_at)
		VALUES (?, 'VENTA', ?, 'Devuelve', 0, 100000, ?, ?)`, venta, e.Dueno, ahora, ahora)
	e.SQL(`INSERT INTO pago (devolucion_id, turno_id, cuenta_cobro_id, medio, monto_centavos, created_at)
		SELECT (SELECT max(id) FROM devolucion), turno_id, cuenta_cobro_id, medio, -100000, ? FROM pago WHERE id = ?`, ahora, pago)
	if a, b := cobrado(cuitA), cobrado(cuitB); a != 0 || b != 300_000 {
		t.Errorf("con devolución: cobrado A %d, B %d; quiero 0 y 300000", a, b)
	}
}
