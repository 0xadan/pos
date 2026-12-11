// RF-10 RN-01 RN-15 CP-07 @PC-3 HU-08 (T-PC3-04, tanda 1): tecla C, marca de factura de la venta.
package dominio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/pos/dominio"
)

// La marca se enciende y se apaga solo con la venta EnCurso; con cobro abierto (EsperandoPago, con o sin tramos
// ya cobrados) o ya confirmada, cancelada o pausada no se toca: «Marcá la factura antes de cobrar.».
func TestMarcarFactura_Estados(t *testing.T) {
	casos := []struct {
		estado dominio.EstadoVenta
		ok     bool
	}{
		{dominio.VentaEnCurso, true},
		{dominio.VentaEsperandoPago, false},
		{dominio.VentaPausada, false},
		{dominio.VentaConfirmada, false},
		{dominio.VentaCancelada, false},
	}
	for _, c := range casos {
		t.Run(string(c.estado), func(t *testing.T) {
			v := &dominio.Venta{Estado: c.estado}
			err := v.MarcarFactura(true)
			if c.ok {
				if err != nil || !v.FacturarManual {
					t.Fatalf("MarcarFactura(true) en %s = (%v, marca %v); quiero encendida", c.estado, err, v.FacturarManual)
				}
				if err := v.MarcarFactura(false); err != nil || v.FacturarManual {
					t.Fatalf("MarcarFactura(false) = (%v, marca %v); quiero apagada", err, v.FacturarManual)
				}
				return
			}
			if !errors.Is(err, dominio.ErrFacturaTrasCobro) && !errors.Is(err, dominio.ErrTransicionInvalida) {
				t.Fatalf("MarcarFactura en %s = %v; quiero error de dominio", c.estado, err)
			}
			if c.estado == dominio.VentaEsperandoPago {
				var de *dominio.Error
				if !errors.As(err, &de) || de.Mensaje != "Marcá la factura antes de cobrar." {
					t.Errorf("mensaje = %v; quiero «Marcá la factura antes de cobrar.»", err)
				}
			}
			if v.FacturarManual {
				t.Errorf("la marca cambió en %s", c.estado)
			}
		})
	}
}
