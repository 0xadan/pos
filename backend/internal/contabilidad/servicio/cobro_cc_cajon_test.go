package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
)

const pulsosPedidos = `SELECT count(*) FROM outbox WHERE evento = 'CajonAperturaPedida'`

// RF-39, RF-21: el cobro de cuenta en efectivo abre el cajón una sola vez, antes de imprimir, y vence a los 60 s.
func TestCobroCC_EfectivoAbreElCajon(t *testing.T) {
	e := nuevoCCDigital(t, 800_000)
	despertares := e.pub.Despertares()
	p := conClave(e.efectivo(300_000, 500_000), claveA)
	p.Imprimir = true
	res := e.cobrar(p)
	if e.pub.Despertares() == despertares {
		t.Error("no despierta al outbox: el cajón espera al próximo tick")
	}
	if n := e.contar(pulsosPedidos); n != 1 {
		t.Fatalf("pulsos pedidos = %d; quiero 1", n)
	}
	if n := e.contar(`SELECT count(*) FROM outbox c JOIN outbox i ON i.id > c.id
		WHERE c.evento = 'CajonAperturaPedida' AND i.evento = 'CajaImpresionPedida'
		AND json_extract(c.payload_json, '$.pago_id') = ? AND json_extract(c.payload_json, '$.dispositivo_id') = ?
		AND json_type(c.payload_json, '$.movimiento_id') IS NULL`, res.Pago.ID, cajaPC.ID); n != 1 {
		t.Error("el pulso no lleva el pago y la caja, o no va antes del comprobante")
	}
	var vence string
	if err := e.base.Lector().QueryRowContext(t.Context(),
		`SELECT json_extract(payload_json, '$.vence_en') FROM outbox WHERE evento = 'CajonAperturaPedida'`).Scan(&vence); err != nil {
		t.Fatal(err)
	}
	if v, err := time.Parse(time.RFC3339Nano, vence); err != nil || !v.Equal(e.ahoraMs().Add(servicio.VentanaCajon)) {
		t.Errorf("vence_en = %s (%v); quiero 60 s después del cobro", vence, err)
	}

	if rep := e.cobrar(p); !rep.Repetido {
		t.Fatal("el segundo envío no salió como repetido")
	}
	if n := e.contar(pulsosPedidos); n != 1 {
		t.Errorf("pulsos tras repetir el envío = %d; quiero 1", n)
	}
}

// CP-39: transferencia, QR y tarjeta no abren el cajón.
func TestCobroCC_DigitalNoAbreElCajon(t *testing.T) {
	for medio, pedido := range map[string]func(*ccDigital) dominio.PedidoCobroCC{
		"TRANSFERENCIA": func(e *ccDigital) dominio.PedidoCobroCC {
			p := e.qr(300_000)
			p.Medio = "TRANSFERENCIA"
			return p
		},
		"QR":      func(e *ccDigital) dominio.PedidoCobroCC { return e.qr(300_000) },
		"TARJETA": func(e *ccDigital) dominio.PedidoCobroCC { return e.tarjeta(300_000) },
	} {
		t.Run(medio, func(t *testing.T) {
			e := nuevoCCDigital(t, 800_000)
			e.cobrar(pedido(e))
			if n := e.contar(pulsosPedidos); n != 0 {
				t.Errorf("pulsos pedidos = %d; quiero 0", n)
			}
		})
	}
}
