package servicio_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

// armarPoint deja la venta de $10.000 con un tramo Point de $4.000 (+10 %) aprobado.
func armarPoint(t *testing.T) (*entornoPoint, dominio.Venta) {
	t.Helper()
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	v := e.escanear(codPoint2, 1)
	e.iniciarPoint(400_000, 2, 1000)
	e.reloj.Avanzar(10 * time.Second)
	e.seguir()
	e.quieroEstados(v.ID, "EsperandoPago/Aprobado")
	return e, v
}

// RF-33: un rechazo de Mercado Pago no manda a devolver a mano si, consultada de nuevo, la orden ya está
// devuelta; si sigue sin devolver, sí.
func TestDevolverPartes_RechazoSeVuelveAConsultar(t *testing.T) {
	for _, c := range []struct {
		yaDevuelta bool
		quiero     string
	}{{true, servicio.DevolucionDevuelta}, {false, servicio.DevolucionAMano}} {
		e, v := armarPoint(t)
		e.tp.AlDevolver(func() (bool, error) { return c.yaDevuelta, pagosdominio.ErrOrdenMPRechazada })
		if l := e.partes(t, v.ID, pinDuenoPrueba); l[0].Estado != c.quiero {
			t.Fatalf("ya devuelta %v: estado = %s; quiero %s", c.yaDevuelta, l[0].Estado, c.quiero)
		}
	}
}

// RF-33: un 400 o 404 de la consulta previa no es un rechazo de la devolución: queda PENDIENTE.
func TestDevolverPartes_ErrorDeConsultaQuedaPendiente(t *testing.T) {
	e, v := armarPoint(t)
	e.tp.FallarCon(pagosdominio.ErrOrdenMPRechazada)
	if l := e.partes(t, v.ID, pinDuenoPrueba); l[0].Estado != servicio.DevolucionPendiente {
		t.Fatalf("estado = %s; quiero PENDIENTE", l[0].Estado)
	}
}

// RF-33, ADR 0094: doble toque. Los dos pedidos terminan igual y la devolución se pide una sola vez.
func TestDevolverPartes_DobleToque(t *testing.T) {
	e, v := armarPoint(t)
	e.tp.AlDevolver(func() (bool, error) { time.Sleep(100 * time.Millisecond); return true, nil })
	var wg sync.WaitGroup
	var listas [2][]servicio.DevolucionTramo
	var errs [2]error
	for k := range 2 {
		wg.Go(func() {
			listas[k], errs[k] = e.pos.DevolverPartesYSalir(conCaja(t), v.ID, registro.Secreto(pinDuenoPrueba))
		})
	}
	wg.Wait()
	for k := range 2 {
		if errs[k] != nil || len(listas[k]) != 1 || listas[k][0].Estado != servicio.DevolucionDevuelta {
			t.Fatalf("pedido %d = %+v, %v", k, listas[k], errs[k])
		}
	}
	if n := e.tp.Devoluciones(); n != 1 {
		t.Fatalf("devoluciones pedidas = %d; quiero 1", n)
	}
}

// La respuesta dice lo que quedó en la base, aunque otro la haya cambiado mientras se pedía.
func TestDevolverPartes_RespondeLoQueHayEnLaBase(t *testing.T) {
	e, v := armarPoint(t)
	e.tp.AlDevolver(func() (bool, error) {
		_, err := e.base.Escritor().Exec("UPDATE devolucion_tramo SET estado = 'A_MANO'")
		return true, err
	})
	if l := e.partes(t, v.ID, pinDuenoPrueba); l[0].Estado != servicio.DevolucionAMano {
		t.Fatalf("estado = %s; quiero lo de la base, A_MANO", l[0].Estado)
	}
}

// RF-33, ADR 0031: un 429 deja la devolución pendiente y no se vuelve a llamar hasta que pasa la espera.
func TestDevolverPartes_Respeta429(t *testing.T) {
	e, v := armarPoint(t)
	e.tp.AlDevolver(func() (bool, error) { return false, &pagosdominio.LimiteMP{Espera: 10 * time.Second} })
	l := e.partes(t, v.ID, pinDuenoPrueba)
	e.tp.AlDevolver(nil)
	if d, err := e.pos.ReintentarDevolucionParte(conCaja(t), l[0].ID); err != nil || d.Estado != servicio.DevolucionPendiente {
		t.Fatalf("durante la espera = %+v, %v", d, err)
	}
	if n := e.tp.Devoluciones(); n != 1 {
		t.Fatalf("devoluciones pedidas = %d; quiero 1", n)
	}
	e.reloj.Avanzar(11 * time.Second)
	if d, err := e.pos.ReintentarDevolucionParte(conCaja(t), l[0].ID); err != nil || d.Estado != servicio.DevolucionDevuelta {
		t.Fatalf("después de la espera = %+v, %v", d, err)
	}
}

// RF-33: para devolver no hace falta la terminal (ni la caja): alcanza con la orden.
func TestDevolverPartes_SinTerminalElegida(t *testing.T) {
	e, v := armarMixto(t)
	if _, err := e.base.Escritor().Exec("UPDATE cuenta_cobro SET terminal_id = NULL, mp_external_pos_id = NULL, mp_store_id = NULL"); err != nil {
		t.Fatal(err)
	}
	for _, d := range e.partes(t, v.ID, pinDuenoPrueba) {
		if d.Estado != servicio.DevolucionDevuelta {
			t.Fatalf("devolución = %+v", d)
		}
	}
}

// RF-33, RN-21: una PENDIENTE sin salida por API pasa a «devolver a mano» con PIN y auditoría.
func TestDevolverPartes_NoSalio(t *testing.T) {
	e, v := armarPoint(t)
	e.tp.FallarCon(pagosdominio.ErrMPTokenRechazado)
	l := e.partes(t, v.ID, pinDuenoPrueba)
	if _, err := e.pos.ParteDevolucionNoSalio(conCaja(t), l[0].ID, ""); !errors.Is(err, dominio.ErrPINRequerido) {
		t.Fatalf("sin PIN = %v", err)
	}
	for range 2 {
		d, err := e.pos.ParteDevolucionNoSalio(conCaja(t), l[0].ID, registro.Secreto(pinDuenoPrueba))
		if err != nil || d.Estado != servicio.DevolucionAMano {
			t.Fatalf("no salió = %+v, %v", d, err)
		}
	}
	if e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PARTE_COBRO_DEVOLUCION_NO_SALIO' AND autorizado_por IS NOT NULL") != 1 {
		t.Fatal("se audita una sola vez, con quién autorizó")
	}
	if d, err := e.pos.MarcarParteDevueltaAMano(conCaja(t), l[0].ID); err != nil || d.Estado != servicio.DevolucionHechaAMano {
		t.Fatalf("marcar = %+v, %v", d, err)
	}
}

// RF-53: repetir el pedido con el Point abierto devuelve ese cobro aunque la tabla de recargos haya cambiado.
func TestIniciarCobroPoint_RepetidoConOtraTabla(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	e.escanear(codPoint2, 1)
	primero := e.iniciarPoint(400_000, 2, 1000)
	otro, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{CuentaCobroID: e.cuenta,
		MontoCentavos: 400_000, Cuotas: 2, RecargoPB: 2000, ErrorRecargo: dominio.ErrRecargoDistinto})
	if err != nil || otro.MontoCentavos != primero.MontoCentavos || otro.Numero != primero.Numero {
		t.Fatalf("repetido = %+v, %v; quiero %+v", otro, err, primero)
	}
}

// RN-04, ADR 0044: si la transferencia de la parte ya tiene factura, no se puede salir devolviéndola.
func TestDevolverPartes_ParteConFacturaSeBloquea(t *testing.T) {
	e := nuevoEntornoTransf(t)
	e.conCobrosRecibidos()
	v := e.escanear(codTransf, 1)
	e.iniciarTransf(e.cuentaT, 800_000)
	t0 := e.reloj.Ahora()
	e.mpp.agregar(e.pago(1003, t0.Add(10*time.Second), 800_000))
	e.irA(t0.Add(10 * time.Second))
	e.seguir()
	if _, err := e.confirmar(1003); err != nil {
		t.Fatal(err)
	}
	e.consultarCobros()
	if e.contar("SELECT count(*) FROM cobro_recibido WHERE id_externo = 'mp:1003'") == 0 {
		if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo,
			monto_centavos, fecha_pago, tipo, estado, created_at) VALUES (?, 'mp:1003', 800000, ?, 'TRANSFERENCIA_CVU', 'AFacturar', ?)`,
			e.cuentaT, db.Fecha(t0), db.Fecha(t0)); err != nil {
			t.Fatal(err)
		}
	}
	for _, q := range []string{"PRAGMA foreign_keys = OFF", `INSERT INTO comprobante_fiscal (cobro_recibido_id, cuit, punto_venta,
		tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
		SELECT id, '20123456786', 1, 11, 99, '0', 5, 800000, 'PendienteCAE', 0, created_at, created_at FROM cobro_recibido WHERE id_externo = 'mp:1003'`} {
		if _, err := e.base.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	_, err := e.pos.DevolverPartesYSalir(conCaja(t), v.ID, registro.Secreto(pinDuenoPrueba))
	var de *dominio.Error
	if !errors.As(err, &de) || de.Codigo != "parte_facturada" {
		t.Fatalf("error = %v; quiero parte_facturada", err)
	}
	if e.contar("SELECT count(*) FROM devolucion_tramo") != 0 || e.contar("SELECT count(*) FROM venta WHERE id = ? AND estado = 'EsperandoPago'", v.ID) != 1 {
		t.Fatal("no tiene que cambiar nada")
	}
}
