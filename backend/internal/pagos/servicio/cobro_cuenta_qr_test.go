// RN-03 RN-04 RN-12 RN-23 CP «Pago tardío de un cobro de cuenta» (T-NUE-124, propuesta 0131): la plata de un cobro de cuenta
// con QR no entra también en Cobros recibidos ni se factura dos veces.
package servicio_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/integrados"
	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	contabilidad "pos/backend/internal/contabilidad/servicio"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/pagos/adaptadores/falso"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// conCobroQR conecta el cobro de cuenta con QR. El Mercado Pago falso paga a los 10 s.
func (e *entornoCierre) conCobroQR() {
	e.t.Helper()
	e.sql(`UPDATE cuenta_cobro SET mp_store_id = '1', mp_external_pos_id = 'CAJA1' WHERE id = ?`, e.cuentaMP)
	e.svc.ConOrdenesMP(falso.NuevasOrdenesMP(e.reloj))
	e.cont.ConReceptorCC(func() dinero.Centavos { return topeFx }, fiscaldominio.ExigeIdentificacion,
		func(context.Context, db.Ejecutor, contabilidaddominio.ReceptorCC) error { return nil })
	e.cont.ConCobrosIntegrados(integrados.Nuevo(e.svc), e.limite, func() contabilidad.ConfigIntegrado {
		return contabilidad.ConfigIntegrado{QR: true, Vencimiento: 10 * time.Minute}
	}, nil)
}

func (e *entornoCierre) cobrarConQR(cliente, monto int64) contabilidad.VistaCobroCC {
	e.t.Helper()
	clave := fmt.Sprintf("qr-%d", e.reloj.Ahora().UnixNano())
	v, _, err := e.cont.IniciarCobroIntegrado(e.ctx, cliente, contabilidaddominio.PedidoCobroCC{Medio: "QR",
		MontoCentavos: dinero.Centavos(monto), CuentaCobroID: &e.cuentaMP, ClaveSolicitud: &clave})
	if err != nil {
		e.t.Fatal(err)
	}
	return v
}

func (e *entornoCierre) vueltaQR(avanza time.Duration) {
	e.t.Helper()
	e.reloj.Avanzar(avanza)
	if err := e.cont.VueltaCobrosIntegrados(e.ctx); err != nil {
		e.t.Fatal(err)
	}
}

func pagoQR(id int64, monto int64, creado time.Time, ref, orden string) dominio.PagoMP {
	p := ingresoCVU(id, monto, creado) // la forma que «Cobros recibidos» tomaría
	p.ExternalReference, p.OrderID = ref, orden
	return p
}

func TestCobroDeCuentaConQR_NoEntraEnCobrosRecibidos(t *testing.T) {
	for _, momento := range []string{"esperando", "registrado", "tardío"} {
		t.Run(momento, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			e.conCobroQR()
			m := e.cliente("Marta G.")
			e.fiar(m, 900, montoFiado, false)
			v := e.cobrarConQR(m, montoFiado)
			if v.OrdenID == "" {
				t.Fatalf("cobro = %+v", v)
			}
			switch momento {
			case "registrado":
				e.vueltaQR(11 * time.Second)
			case "tardío":
				e.sql(`UPDATE intento_cobro_cc SET estado = 'Timeout', respuesta_json = json_object('pasado_manual', json('true'), 'pasado_en', ?) WHERE id = ?`,
					e.reloj.Ahora().Format(time.RFC3339Nano), v.ID)
				e.vueltaQR(11 * time.Second)
				if n := e.n(`SELECT count(*) FROM intento_cobro_cc WHERE tardio = 'PENDIENTE'`); n != 1 {
					t.Fatal("tenía que quedar pendiente de que alguien decida")
				}
			}
			ahora := e.reloj.Ahora()
			e.llega(pagoQR(101, montoFiado, ahora, v.ReferenciaExterna, v.OrdenID), pagoQR(102, montoFiado, ahora, v.ReferenciaExterna, ""),
				pagoQR(103, montoFiado, ahora, "", v.OrdenID), pagoQR(104, montoFiado+100, ahora, "", ""))
			if n := e.n(`SELECT count(*) FROM cobro_recibido`); n != 1 {
				t.Fatalf("cobros recibidos = %d; quiero 1 (el ajeno)", n)
			}
			if momento == "esperando" {
				return
			}
			e.cerrar()
			e.procesar()
			quiero := map[string]int{"registrado": 1, "tardío": 0}[momento]
			if n := e.n(`SELECT count(*) FROM comprobante_fiscal WHERE monto_centavos = ?`, montoFiado); n != quiero {
				t.Errorf("facturas por el QR = %d; quiero %d", n, quiero)
			}
		})
	}
}

// Un cobro que ya estaba en Cobros recibidos con el mismo ID externo no se factura solo, ni a mano, ni se ofrece para unir.
func TestCobroDeCuentaConQR_YaRecibido(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.conCobroQR()
	cobro := e.cvu(101, montoFiado)
	m := e.cliente("Marta G.")
	e.fiar(m, 900, montoFiado, false)
	v := e.cobrarConQR(m, montoFiado)
	e.sql(`UPDATE intento_cobro_cc SET estado = 'Timeout' WHERE id = ?`, v.ID)
	e.sql(`UPDATE intento_cobro_cc SET estado = 'Aprobado', tardio = 'PENDIENTE', respuesta_json = '{"id_externo":"mp:101"}' WHERE id = ?`, v.ID)
	if usado, err := e.repo.PagoExternoUsado(e.ctx, e.base.Lector(), "mp:101"); err != nil || !usado {
		t.Errorf("usado = %v, %v", usado, err)
	}
	if err := e.svc.FacturarCobroAMano(e.ctx, cobro, true, pin); !errors.Is(err, dominio.ErrCobroVinculado) {
		t.Errorf("facturar a mano = %v", err)
	}
	e.cerrar()
	e.procesar()
	if n := e.cbtes(cobro); n != 0 {
		t.Errorf("facturas del cobro recibido = %d; quiero 0", n)
	}
}

// RN-03: con el cobro de una deuda esperando, esa cuenta no abre el de una venta ni cambia su conexión (D5).
func TestCobroDeCuentaConQR_OcupaLaCuenta(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.conCobroQR()
	m := e.cliente("Marta G.")
	e.fiar(m, 900, montoFiado, false)
	e.cobrarConQR(m, montoFiado)
	e.ticket(901, 5_000, "EsperandoPago")
	err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		_, err := e.svc.CrearIntento(e.ctx, tx, 901, e.cuentaMP, 5_000, time.Minute, false)
		return err
	})
	if !errors.Is(err, dominio.ErrCuentaConCobroQR) {
		t.Errorf("abrir la venta = %v", err)
	}
	if _, err := e.svc.QuitarMP(e.ctx, e.cuentaMP, pin); !errors.Is(err, dominio.ErrCuentaConCobroQR) {
		t.Errorf("desconectar = %v", err)
	}
}
