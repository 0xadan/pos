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
	if n := len(e.tp.LlamadasConsulta()); n != llamadas {
		t.Errorf("consultas = %d; quiero %d (no sale a la red)", n, llamadas)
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
