// RF-21 RN-03 (T-NUE-124, T-NUE-125, ADR 0128): el arranque conecta el cobro de cuenta con QR o Point, su poller y la reconexión de la cuenta.
// Sin el poller, un pago aprobado no se registraría hasta que alguien toque «Revisar ahora».
package main

import (
	"os"
	"strings"
	"testing"
)

func TestCmdServer_CableaCobroCuentaQR(t *testing.T) {
	b, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"svcContabilidad.ConCobrosIntegrados(", ":= seguirCobrosCC(", "svcContabilidad.CuentaReconectada(cuentaID)", "svcPOS.CuentaReconectada(cuentaID)",
		"QR: c.Integrado, Point: c.Integrado && c.Point,"} {
		if n := strings.Count(string(b), s); n != 1 {
			t.Errorf("%q: %d en main.go; quiero 1", s, n)
		}
	}
}
