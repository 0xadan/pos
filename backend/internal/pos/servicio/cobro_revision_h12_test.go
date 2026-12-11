// RN-23, RF-80, RF-08, ADR 0035 @PC-2: H12 de la auditoría de PC-2 (a), transferencia que
// cubriría de más: no se entra en bucle de error, queda a revisar y auditada una sola vez.
package servicio_test

import (
	"context"
	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestConfirmarTransferencia_CubiertoDeMas_ARevisarUnaVez_H12a(t *testing.T) {
	e := nuevoEntornoTransf(t)
	v := e.escanear(codTransf, 1)
	e.iniciarTransf(e.cuentaT, 800_000)
	t0 := e.reloj.Ahora()
	e.mpp.agregar(e.pago(1001, t0.Add(10*time.Second), 800_000))
	e.irA(t0.Add(10 * time.Second))
	e.seguir()
	// El total de la venta baja por debajo de lo que cubre el intento.
	if _, err := e.base.Escritor().Exec("UPDATE venta SET total_final_centavos = ?, ajustes_centavos = ? - total_bruto_centavos", 700_000, 700_000); err != nil {
		t.Fatal(err)
	}
	for k := 0; k < 3; k++ {
		if _, err := e.confirmar(1001); err != nil && k == 0 {
			t.Fatalf("confirmar con cubierto de más: %v; quiero que no falle", err)
		}
	}
	e.quieroEstados(v.ID, "EsperandoPago/Timeout")
	e.sinPagos()
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PAGO_QR_NO_COINCIDE'"); n != 1 {
		t.Fatalf("auditorías PAGO_QR_NO_COINCIDE = %d; quiero 1", n)
	}
}

// H12 (b): un vínculo fallido deja registro en LOG_AUDITORIA y no rompe la venta (RN-23, RF-80).
func TestVinculoFallido_QuedaAuditado_H12b(t *testing.T) {
	e := nuevoEntornoTransf(t)
	e.conCobrosRecibidos()
	v := e.escanear("7791111111111", 1)
	t0 := e.reloj.Ahora()
	e.mpp.agregar(e.pago(5002, t0.Add(10*time.Second), totalQR))
	e.irA(t0.Add(30 * time.Second))
	e.consultarCobros()
	if _, err := e.base.Escritor().ExecContext(t.Context(), `CREATE TRIGGER prueba_vinculo_falla BEFORE UPDATE ON cobro_recibido WHEN NEW.pago_id IS NOT NULL
		BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END`); err != nil {
		t.Fatal(err)
	}
	res := e.cobrar(e.transfManual(totalQR))
	if res.Venta.ID != v.ID || res.Venta.Estado != dominio.VentaConfirmada {
		t.Fatalf("venta = %+v; quiero Confirmada", res.Venta)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'VINCULO_COBRO_FALLIDO' AND entidad_id = ? AND detalle_json NOT LIKE '%falla de prueba%'", v.ID); n != 1 {
		t.Fatalf("auditorías VINCULO_COBRO_FALLIDO = %d; quiero 1 (sin texto técnico)", n)
	}
}

// H12 (c), RF-53, RN-14, ADR 0035: el cierre de un cobro Point pasado a mano no reintenta la
// cancelación sin fin: tiene tope, y al agotarlo se deja de cancelar (la cuenta sigue sin cobro
// integrado hasta que Mercado Pago conteste) y se avisa una sola vez en el log.
func TestCobroPoint_CancelacionConTope_H12c(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	e.escanear(codPoint2, 1)
	if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
		CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 1, Imprimir: ptr(false),
	}); err != nil {
		t.Fatal(err)
	}
	e.tp.FallarCon(pagosdominio.ErrMPSinConexion)
	for range 3 {
		e.seguir()
	}
	if _, err := e.pos.PasarCobroQRAManual(conCaja(t)); err != nil {
		t.Fatalf("PasarCobroQRAManual: %v", err)
	}
	e.tp.FallarCon(nil)
	var mu sync.Mutex
	cancelaciones := 0
	e.tp.overrideCan = func(context.Context, pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error) {
		mu.Lock()
		defer mu.Unlock()
		cancelaciones++
		return pagosdominio.RespuestaTerminal{}, pagosdominio.ErrMPSinConexion
	}
	for range servicio.TopeCancelacionesPoint + 10 {
		e.seguir()
	}
	mu.Lock()
	defer mu.Unlock()
	if cancelaciones != servicio.TopeCancelacionesPoint {
		t.Fatalf("cancelaciones = %d; quiero exactamente el tope (%d)", cancelaciones, servicio.TopeCancelacionesPoint)
	}
}

// H12 (d), RF-08, RF-53, ADR 0031: un 401/403 de Mercado Pago no es "sin conexión": se avisa que
// rechazó el acceso de la cuenta y el poller de esa cuenta deja de consultar hasta reconectarla.
func TestPoller_TokenRechazado_NoSigueConsultando_H12d(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	e.escanear(codPoint2, 1)
	if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
		CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 1, Imprimir: ptr(false),
	}); err != nil {
		t.Fatal(err)
	}
	e.tp.FallarCon(pagosdominio.ErrMPTokenRechazado)
	e.seguir()
	llamadas := len(e.tp.LlamadasConsulta())
	for range 5 {
		e.seguir()
	}
	if n := len(e.tp.LlamadasConsulta()); n != llamadas {
		t.Fatalf("consultas = %d tras el rechazo; quiero %d (el poller de la cuenta se frena)", n, llamadas)
	}
	c, err := e.pos.CobroQRActual(conCaja(t))
	if err != nil || c == nil {
		t.Fatalf("CobroQRActual = %+v, %v", c, err)
	}
	if !strings.Contains(c.Mensaje, "rechazó el acceso") || !strings.Contains(c.Mensaje, "Cuentas de cobro") {
		t.Fatalf("mensaje = %q; quiero el aviso de token rechazado", c.Mensaje)
	}
	// Reconectada la cuenta, el poller vuelve.
	e.tp.FallarCon(nil)
	e.pos.CuentaReconectada(e.cuenta)
	e.seguir()
	if n := len(e.tp.LlamadasConsulta()); n <= llamadas {
		t.Fatalf("consultas = %d; quiero más de %d tras reconectar", n, llamadas)
	}
}

// H12 (c) ampliada, RF-53, RN-14: agotado el tope del poller, la cancelación pedida por el cajero
// igual llega a Mercado Pago (no cuenta contra el tope ni queda bloqueada).
func TestCobroPoint_CancelacionManualNoBloqueadaPorTope_H12c(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-action-1")
	e.escanear(codPoint, 1)
	c := e.iniciarPoint(495_000, 1, 0)
	e.seguir()
	e.seguir()
	e.reloj.Avanzar(c.VenceEn.Sub(e.reloj.Ahora()) + time.Hour) // la orden venció: el poller intenta cancelarla
	var mu sync.Mutex
	cancelaciones := 0
	e.tp.overrideCan = func(context.Context, pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error) {
		mu.Lock()
		defer mu.Unlock()
		cancelaciones++
		return pagosdominio.RespuestaTerminal{}, pagosdominio.ErrMPSinConexion
	}
	for range servicio.TopeCancelacionesPoint + 3 {
		e.seguir()
	}
	mu.Lock()
	antes := cancelaciones
	mu.Unlock()
	_, _ = e.pos.CancelarCobroQR(conCaja(t))
	mu.Lock()
	defer mu.Unlock()
	if antes != servicio.TopeCancelacionesPoint || cancelaciones != antes+1 {
		t.Fatalf("cancelaciones antes = %d, después = %d; quiero el tope y una más por el cajero", antes, cancelaciones)
	}
}
