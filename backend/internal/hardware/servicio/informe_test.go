// RF-64 T-DIS-04: el informe de ventas se imprime a pedido con la misma
// impresora que las etiquetas: una sola llamada a Enviar, sin outbox, sin
// reintento y sin pulso de cajón, al ancho configurado.
package servicio_test

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
	"time"

	"pos/backend/internal/hardware/adaptadores/falso"
	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
)

func datosInforme() dominio.DatosInformeVentas {
	return dominio.DatosInformeVentas{
		Vista: "Por medio", Desde: time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC),
		Hasta: time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC), Impreso: time.Date(2026, 12, 5, 23, 0, 0, 0, time.UTC),
		Tickets: 1, VentasCentavos: 100, NetoCentavos: 100, TicketPromedioCentavos: 100,
		Filas: []dominio.FilaInformeVentas{{Rotulo: "Efectivo", MontoCentavos: 100}},
	}
}

// RF-64 T-DIS-04
func TestImprimirInformeVentas_EnviaUnaVez(t *testing.T) {
	for _, n := range []int{42, 48} {
		imp := falso.NuevaImpresora("")
		e, err := servicio.NuevaImpresoraEtiquetas(imp, dominio.ConfigImpresora{Columnas: n, CajonPin: 2})
		if err != nil {
			t.Fatal(err)
		}
		if err := e.ImprimirInformeVentas(t.Context(), datosInforme()); err != nil {
			t.Fatalf("ImprimirInformeVentas: %v", err)
		}
		want, err := dominio.ImpresoInformeVentas(datosInforme(), n)
		if err != nil {
			t.Fatal(err)
		}
		if env := imp.Envios(); len(env) != 1 || !bytes.Equal(env[0], want) {
			t.Fatalf("%d col: envíos = %d; quiero 1 igual a ImpresoInformeVentas", n, len(env))
		}
	}
}

// RF-64 T-DIS-04: la falla vuelve envuelta y no se reintenta.
func TestImprimirInformeVentas_FallaSinReintento(t *testing.T) {
	imp := falso.NuevaImpresora("")
	imp.FallarProximos(fmt.Errorf("%w: sin papel", servicio.ErrNoEnviado))
	e, err := servicio.NuevaImpresoraEtiquetas(imp, dominio.ConfigImpresora{Columnas: 48, CajonPin: 2})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.ImprimirInformeVentas(t.Context(), datosInforme()); !errors.Is(err, servicio.ErrNoEnviado) {
		t.Fatalf("err = %v, quiero ErrNoEnviado", err)
	}
	if imp.Intentos() != 1 {
		t.Errorf("intentos = %d, quiero 1", imp.Intentos())
	}
}
