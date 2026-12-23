// Auditoría 2026-12-22, tanda 5 (B7, B8): cobros vencidos con el token rechazado y espera de Mercado Pago al iniciar.
package servicio_test

import (
	"strings"
	"testing"
	"time"

	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/servicio"
)

// B7, RF-08, RF-53: con el token rechazado no se puede preguntar; el cobro vencido se cierra solo, con aviso, y no frena
// el cierre. Antes de vencer sigue abierto y no sale a la red.
func TestPoller_TokenRechazado_CierraElVencido(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	v := e.escanear(codPoint2, 1)
	c, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 1, Imprimir: ptr(false)})
	if err != nil {
		t.Fatal(err)
	}
	e.tp.FallarCon(pagosdominio.ErrMPTokenRechazado)
	e.seguir()
	llamadas := len(e.tp.LlamadasConsulta())
	e.reloj.Avanzar(c.VenceEn.Add(29 * time.Second).Sub(e.reloj.Ahora()))
	e.seguir()
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
	e.reloj.Avanzar(5 * time.Second)
	e.seguir()
	e.quieroEstados(v.ID, "EnCurso/Cancelado")
	e.sinPagosNiAjustes(v.ID)
	if n := len(e.tp.LlamadasConsulta()); n != llamadas+1 {
		t.Errorf("consultas = %d; quiero %d (una sola, la última antes de cerrar)", n, llamadas+1)
	}
	if l, err := e.pos.PagosQRSinVenta(conCaja(t)); err != nil || len(l) != 1 || !strings.Contains(l[0].Mensaje, "revisá en Mercado Pago") {
		t.Errorf("aviso = %+v, %v", l, err)
	}
}

// B8, RNF-13: mientras Mercado Pago pide esperar no se abre un cobro que no se puede mandar.
func TestIniciarCobroQR_RespetaLaEsperaDeMP(t *testing.T) {
	e := nuevoEntornoPoller(t)
	e.vender()
	e.limite("consultar", tokenA, 10*time.Second)
	e.seguir()
	e.espia.fallar("consultar", tokenA, nil)
	antes := e.contar("SELECT count(*) FROM intento_cobro")
	creadas := e.espia.contar("crear", tokenA)
	for _, q := range []string{"UPDATE intento_cobro SET estado = 'Cancelado'", "UPDATE venta SET estado = 'EnCurso' WHERE estado = 'EsperandoPago'"} {
		if _, err := e.base.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	_, err := e.pos.IniciarCobroQR(conCaja(t), e.pedido())
	if codigoPos(err) != "mp_limite" {
		t.Fatalf("Iniciar durante la espera = %v; quiero mp_limite", err)
	}
	if n := e.contar("SELECT count(*) FROM intento_cobro"); n != antes || e.espia.contar("crear", tokenA) != creadas {
		t.Errorf("intentos = %d y pedidos = %d; quiero %d y %d", n, e.espia.contar("crear", tokenA), antes, creadas)
	}
}

// Un rechazo pasajero no puede cerrar a ciegas un cobro vencido: se pregunta una vez y, si contesta, sigue el camino normal.
func TestPoller_TokenRechazadoPasajero_NoCierraACiegas(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	v := e.escanear(codPoint2, 1)
	c, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 1, Imprimir: ptr(false)})
	if err != nil {
		t.Fatal(err)
	}
	e.tp.FallarCon(pagosdominio.ErrMPTokenRechazado)
	e.seguir()
	e.tp.FallarCon(nil)
	e.reloj.Avanzar(c.VenceEn.Add(40 * time.Second).Sub(e.reloj.Ahora()))
	e.seguir()
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
	if l, err := e.pos.PagosQRSinVenta(conCaja(t)); err != nil || len(l) != 0 {
		t.Errorf("avisos = %+v, %v; quiero ninguno (Mercado Pago contesta)", l, err)
	}
}

// Un cobro con terminal que quedó en Creado (la PC se apagó al mandarlo) y venció: avisa que hay que revisar.
func TestPoller_PointCreadoVencido_Avisa(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	v := e.escanear(codPoint2, 1)
	c, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 1, Imprimir: ptr(false)})
	if err != nil {
		t.Fatal(err)
	}
	for _, tr := range []string{"intento_cobro_transicion", "intento_cobro_inmutable"} {
		if _, err := e.base.Escritor().ExecContext(t.Context(), "DROP TRIGGER "+tr); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE intento_cobro SET estado = 'Creado', mp_order_id = NULL WHERE venta_id = ?", v.ID); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(c.VenceEn.Add(40 * time.Second).Sub(e.reloj.Ahora()))
	e.seguir()
	e.quieroEstados(v.ID, "EnCurso/Cancelado")
	if l, err := e.pos.PagosQRSinVenta(conCaja(t)); err != nil || len(l) != 1 || !strings.Contains(l[0].Mensaje, "revisá en Mercado Pago") {
		t.Errorf("aviso = %+v, %v", l, err)
	}
}

// Rechazo pasajero y después un corte: mientras no se le pueda preguntar a Mercado Pago, un cobro que pudo pagarse no se cierra.
func TestPoller_TokenRechazadoYDespuesCorte_Espera(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	v := e.escanear(codPoint2, 1)
	c, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 1, Imprimir: ptr(false)})
	if err != nil {
		t.Fatal(err)
	}
	e.tp.FallarCon(pagosdominio.ErrMPTokenRechazado)
	e.seguir()
	e.tp.FallarCon(pagosdominio.ErrMPSinConexion)
	e.reloj.Avanzar(c.VenceEn.Add(40 * time.Second).Sub(e.reloj.Ahora()))
	e.seguir()
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
	// Volvió internet y el token sigue rechazado: ahora sí se cierra, con aviso.
	e.tp.FallarCon(pagosdominio.ErrMPTokenRechazado)
	e.reloj.Avanzar(5 * time.Second)
	e.seguir()
	e.quieroEstados(v.ID, "EnCurso/Cancelado")
}
