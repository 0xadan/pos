package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
)

// RF-81, RN-04: con la caja esperando una transferencia igual (cuenta corriente o venta), el ingreso no se factura
// solo: queda ARevisar.
func TestPoller_ConEsperaAbiertaNoFactura(t *testing.T) {
	const monto = 350_000
	sembrar := map[string]func(e *entornoCobros, ahora time.Time){
		"cobro de cuenta": func(e *entornoCobros, ahora time.Time) {
			e.sql(`INSERT INTO cliente (id, nombre, created_at, updated_at) VALUES (1, 'Ana', ?1, ?1)`, db.Fecha(ahora))
			e.sql(`INSERT INTO espera_transferencia_cc (cliente_id, cuenta_cobro_id, monto_centavos, estado, clave_solicitud,
				desde, vence_en, usuario_id, created_at) VALUES (1, ?, ?, 'EsperandoPago', 'k', ?, ?, 1, ?)`, e.cuentaMP, monto,
				db.Fecha(ahora.Add(-3*time.Minute)), db.Fecha(ahora.Add(5*time.Minute)), db.Fecha(ahora))
		},
		"venta": func(e *entornoCobros, ahora time.Time) {
			e.sql(`INSERT INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, created_at)
				VALUES (9, 9, 1, 1, 1, ?1, 'EsperandoPago', ?1)`, db.Fecha(ahora))
			e.sql(`INSERT INTO intento_cobro (venta_id, numero, medio, cuenta_cobro_id, monto_centavos, idempotency_key,
				external_reference, estado, vence_en, imprimir, created_at) VALUES (9, 1, 'TRANSFERENCIA', ?, ?, 'k', 'venta-9-1',
				'EsperandoPago', ?, 0, ?)`, e.cuentaMP, monto, db.Fecha(ahora.Add(5*time.Minute)), db.Fecha(ahora))
		},
	}
	for nombre, sembrarEspera := range sembrar {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoCobros(t)
			pub := e.conFacturacion()
			if _, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, true, pin); err != nil {
				t.Fatal(err)
			}
			e.consultar()
			e.activarFacturacion()
			if _, err := e.base.Escritor().ExecContext(e.ctx, "PRAGMA foreign_keys = OFF"); err != nil {
				t.Fatal(err)
			}
			e.reloj.Avanzar(time.Minute)
			ahora := e.reloj.Ahora()
			sembrarEspera(e, ahora)
			e.mpPagos.pagos = []dominio.PagoMP{ingresoCVU(2001, monto, ahora), ingresoCVU(2002, monto+100, ahora)}
			e.reloj.Avanzar(time.Minute)
			cobros := e.consultar()
			e.cerrarCaja()
			c := cobros["2001"]
			if c.Estado != dominio.CobroRecibidoARevisar || c.MotivoARevisar != dominio.MotivoCobroAbierto {
				t.Fatalf("cobro igual al esperado = %s/%s; quiero ARevisar/cobro_abierto", c.Estado, c.MotivoARevisar)
			}
			ev := pub.lista()
			if len(ev) != 1 || ev[0].p.CobroID != cobros["2002"].ID {
				t.Fatalf("pedidos de factura = %+v; solo el de otro monto", ev)
			}
		})
	}
}
