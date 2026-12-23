// RF-21 RF-47 (T-NUE-43): el comprobante del cobro de cuenta espera el CAE y sale con su factura detrás.
package servicio_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/outbox"
)

type cobrosFalsos struct{ respuestas []servicio.FacturasVenta }

func (c *cobrosFalsos) DatosCobroCC(context.Context, int64) (dominio.DatosCobroCC, error) {
	return dominio.DatosCobroCC{Cliente: "Marta", FechaHora: t0, Medio: "QR", MontoCentavos: 100000, SaldoAnterior: 100000}, nil
}

func (c *cobrosFalsos) FacturasDeCobro(context.Context, int64, int64) (servicio.FacturasVenta, error) {
	r := c.respuestas[0]
	if len(c.respuestas) > 1 {
		c.respuestas = c.respuestas[1:]
	}
	return r, nil
}

func eventoCaja(t *testing.T, p map[string]any) outbox.Evento {
	t.Helper()
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	return outbox.Evento{ID: 900, Tipo: servicio.EventoCajaImpresionPedida, Payload: b, Intento: 1}
}

func TestCobroCC_EsperaElCAE(t *testing.T) {
	e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
	e.deps.Cobros = &cobrosFalsos{respuestas: []servicio.FacturasVenta{{Pendientes: 1}, {Resuelta: true}}}
	man, err := servicio.NuevosManejadores(e.deps)
	if err != nil {
		t.Fatal(err)
	}
	ev := eventoCaja(t, map[string]any{"tipo": "COBRO_CC", "pago_id": 5, "facturacion_evento_id": 7,
		"espera_cae_hasta": vence(10e9), "vence_en": vence(120e9)})
	r, err := man.Caja().Manejar(t.Context(), ev)
	if err != nil || r.SeguirEn == 0 || len(e.imp.Envios()) != 0 {
		t.Fatalf("primera vez = %+v (%v), %d envíos; quiero esperar", r, err, len(e.imp.Envios()))
	}
	if _, err := man.Caja().Manejar(t.Context(), ev); err != nil {
		t.Fatal(err)
	}
	envios := e.imp.Envios()
	if len(envios) != 1 || !bytes.Contains(envios[0], []byte("COMPROBANTE DE PAGO")) || bytes.Contains(envios[0], []byte("tr\xa0mite")) {
		t.Fatalf("envíos = %q", envios)
	}
	if _, err := man.Caja().Manejar(t.Context(), ev); err != nil || len(e.imp.Envios()) != 1 {
		t.Errorf("la reentrega no vuelve a imprimir (%v)", err)
	}
}
