// T-AND1-02, tanda 4: lo que el celular no puede pedir al cobrar, y dos pedidos de impresión a la vez.
package main

import (
	"bytes"
	"fmt"
	"net/http"
	"sync"
	"testing"
)

// La tarjeta queda en la caja de la PC: no se crea pago ni se llama a la terminal.
func TestCelular_VenderSinTarjeta(t *testing.T) {
	p := nuevoVenderPC(t, false)
	cuenta := p.cuentaManual("Posnet", "tarjeta")
	venta := p.anaTel.escanear(1)
	tarjeta := map[string]any{"medio": "TARJETA", "monto_centavos": precioVenta, "cuenta_cobro_id": cuenta,
		"marca_tarjeta": "VISA", "cuotas": 1}
	for _, tel := range []*telefono{p.anaTel} {
		s, b := tel.pedir("POST", "/api/caja/ticket/cobrar", cobro(venta, tarjeta))
		quiereError(t, "tarjeta", s, b, http.StatusConflict, "tarjeta_en_la_caja", "Con tarjeta se cobra en la caja de la PC.")
	}
	s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobro-point", pedidoIntegrado(venta, cuenta))
	quiereError(t, "Point", s, b, http.StatusForbidden, "no_desde_celular", "")
	if n := consultar(t, p.dir, "SELECT count(*) FROM pago"); n != 0 {
		t.Errorf("pagos = %d; quiero 0", n)
	}
}

// Ajuste 4: dos «Imprimir» a la vez sacan un solo ticket original.
func TestCelular_DosImpresionesALaVez(t *testing.T) {
	p := nuevoVenderPC(t, false)
	venta := p.anaTel.escanear(1)
	p.anaTel.cobrar(cobro(venta, efectivo(precioVenta, precioVenta)))
	ruta := fmt.Sprintf("/api/celular/ventas/%d/imprimir", venta.ID)
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if s, b := p.anaTel.pedir("POST", ruta, nil); s != http.StatusAccepted {
				t.Errorf("imprimir = %d %s", s, b)
			}
		}()
	}
	wg.Wait()
	esperarQue(t, "dos tickets", func() bool { return bytes.Count(p.impresora(), corteESCPOS) == 2 })
	if n := bytes.Count(p.impresora(), []byte("REIMPRESI")); n != 1 {
		t.Errorf("«REIMPRESIÓN» = %d; quiero 1", n)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM log_auditoria WHERE accion = 'TICKET_REIMPRESO'"); n != 1 {
		t.Errorf("auditorías = %d; quiero 1", n)
	}
}
