// RF-81 RN-23 RN-04 @PC-3 (auditoría 2026-12-26, B-007; decisión D18 del Dueño; ADR 0114): «Facturar» a mano un cobro
// recibido le pregunta antes a Mercado Pago si la plata se devolvió, igual que la factura automática. Con todo
// devuelto no se factura; con una parte, avisa; y si Mercado Pago no contesta, también avisa antes de «Facturar igual».
package servicio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/dinero"
)

// enMercadoPago deja el pago 101 como lo muestra Mercado Pago: devuelto en parte sigue «approved»; devuelto entero pasa a
// «refunded» y ya no sale en la búsqueda de aprobados.
func (e *entornoCierre) enMercadoPago(monto, devuelto dinero.Centavos, estado, detalle string) {
	e.t.Helper()
	p := ingresoCVU(101, int64(monto), e.reloj.Ahora())
	p.Estado, p.Detalle, p.Devuelto = estado, detalle, devuelto
	e.mpPagos.mu.Lock()
	e.mpPagos.pagos = []dominio.PagoMP{p}
	e.mpPagos.mu.Unlock()
}

func motivosDelAviso(err error) []dominio.MotivoARevisar {
	aviso, ok := errors.AsType[*dominio.PagoAnotadoError](err)
	if !ok {
		return nil
	}
	out := []dominio.MotivoARevisar{}
	for _, d := range aviso.Dudas {
		out = append(out, d.Motivo)
	}
	return out
}

func TestFacturarAMano_PreguntaPorLaDevolucion_B007(t *testing.T) {
	const monto = 400_000

	t.Run("sin devolución pregunta una vez y pide la factura", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		cobro := e.cvu(101, monto)
		antes := e.mpPagos.totalLlamadas()
		if err := e.svc.FacturarCobroAMano(e.ctx, cobro, false, pin); err != nil || e.eventos() != 1 {
			t.Fatalf("err = %v, eventos %d; quiero la factura pedida", err, e.eventos())
		}
		if n := e.mpPagos.totalLlamadas() - antes; n != 1 {
			t.Errorf("consultas a Mercado Pago = %d; quiero 1", n)
		}
	})

	t.Run("devuelto entero después de llegar: no se factura", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		cobro := e.cvu(101, monto)
		e.enMercadoPago(monto, monto, "refunded", "refunded")
		for _, confirmado := range []bool{false, true} {
			if err := e.svc.FacturarCobroAMano(e.ctx, cobro, confirmado, pin); !errors.Is(err, dominio.ErrCobroDevuelto) || e.eventos() != 0 {
				t.Fatalf("confirmado=%v: err = %v, eventos %d; quiero ErrCobroDevuelto y nada pedido", confirmado, err, e.eventos())
			}
		}
		if d := e.n(`SELECT monto_devuelto_centavos FROM cobro_recibido WHERE id = ?`, cobro); d != monto {
			t.Errorf("devuelto guardado = %d; quiero %d", d, monto)
		}
	})

	t.Run("devuelto en parte después de llegar: avisa con el monto y sigue solo confirmado", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		cobro := e.cvu(101, monto)
		e.enMercadoPago(monto, 150_000, "approved", "partially_refunded")
		err := e.svc.FacturarCobroAMano(e.ctx, cobro, false, pin)
		aviso, ok := errors.AsType[*dominio.PagoAnotadoError](err)
		if !ok || len(aviso.Dudas) != 1 || aviso.Dudas[0].Motivo != dominio.MotivoDevuelto || aviso.Dudas[0].MontoDevuelto != 150_000 || e.eventos() != 0 {
			t.Fatalf("err = %v (%+v), eventos %d; quiero el aviso de devuelto por $1.500", err, aviso, e.eventos())
		}
		if err := e.svc.FacturarCobroAMano(e.ctx, cobro, true, pin); err != nil || e.eventos() != 1 {
			t.Fatalf("confirmado: %v, eventos %d", err, e.eventos())
		}
	})

	t.Run("Mercado Pago no contesta: avisa que no se pudo comprobar y sigue solo confirmado", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		cobro := e.cvu(101, monto)
		e.mpPagos.mu.Lock()
		e.mpPagos.err = errors.New("sin respuesta")
		e.mpPagos.mu.Unlock()
		err := e.svc.FacturarCobroAMano(e.ctx, cobro, false, pin)
		if m := motivosDelAviso(err); len(m) != 1 || m[0] != dominio.MotivoSinComprobar || e.eventos() != 0 {
			t.Fatalf("err = %v (motivos %v), eventos %d; quiero el aviso sin_comprobar", err, m, e.eventos())
		}
		if got := (dominio.DudaCobro{Motivo: dominio.MotivoSinComprobar}).Mensaje(); got != "No se pudo preguntar a Mercado Pago si este cobro se devolvió. Fijate en la cuenta antes de facturarlo." {
			t.Errorf("mensaje = %q", got)
		}
		if s := e.estadoCobro(cobro); s != "Recibido" {
			t.Errorf("estado = %s; quiero Recibido: sin respuesta el cobro no cambia", s)
		}
		if err := e.svc.FacturarCobroAMano(e.ctx, cobro, true, pin); err != nil || e.eventos() != 1 {
			t.Fatalf("confirmado: %v, eventos %d", err, e.eventos())
		}
	})

	t.Run("Mercado Pago ya no lo muestra: avisa no_figura", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		cobro := e.cvu(101, monto)
		e.mpPagos.mu.Lock()
		e.mpPagos.pagos = nil
		e.mpPagos.mu.Unlock()
		err := e.svc.FacturarCobroAMano(e.ctx, cobro, false, pin)
		if m := motivosDelAviso(err); len(m) != 1 || m[0] != dominio.MotivoNoFigura || e.eventos() != 0 {
			t.Fatalf("err = %v (motivos %v), eventos %d; quiero el aviso no_figura", err, m, e.eventos())
		}
	})

	// El caso de la auditoría: quedó «A revisar» y días después se devolvió desde la app de Mercado Pago.
	t.Run("ya estaba A revisar y se devolvió entero: no se factura", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		cobro := e.cvu(101, monto)
		e.sql(`UPDATE cobro_recibido SET estado = 'ARevisar' WHERE id = ?`, cobro)
		e.enMercadoPago(monto, monto, "refunded", "refunded")
		if err := e.svc.FacturarCobroAMano(e.ctx, cobro, true, pin); !errors.Is(err, dominio.ErrCobroDevuelto) || e.eventos() != 0 {
			t.Fatalf("err = %v, eventos %d; quiero ErrCobroDevuelto y nada pedido", err, e.eventos())
		}
	})

	// Revisión de pagos, H1: la consulta no puede filtrar por aprobados, o un pago devuelto entero «no figura».
	t.Run("la consulta pide el pago en cualquier estado", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		cobro := e.cvu(101, monto)
		antes := e.mpPagos.totalLlamadas()
		if err := e.svc.FacturarCobroAMano(e.ctx, cobro, false, pin); err != nil {
			t.Fatal(err)
		}
		e.mpPagos.mu.Lock()
		f := e.mpPagos.filtros[antes]
		e.mpPagos.mu.Unlock()
		if !f.CualquierEstado || !f.Completa {
			t.Fatalf("filtro = %+v; quiero cualquier estado y lectura completa", f)
		}
	})

	t.Run("devuelto entero sin el monto devuelto informado, o por contracargo: no se factura", func(t *testing.T) {
		for _, estado := range []string{"refunded", "charged_back"} {
			e := nuevoEntornoCierre(t)
			cobro := e.cvu(101, monto)
			e.enMercadoPago(monto, 0, estado, estado)
			if err := e.svc.FacturarCobroAMano(e.ctx, cobro, true, pin); !errors.Is(err, dominio.ErrCobroDevuelto) || e.eventos() != 0 {
				t.Fatalf("%s: err = %v, eventos %d; quiero ErrCobroDevuelto y nada pedido", estado, err, e.eventos())
			}
		}
	})

	// Revisión de pagos, H2: con una parte ya anotada se vuelve a preguntar; puede haberse devuelto el resto.
	t.Run("ya tenía una parte devuelta y después devolvieron el resto: no se factura", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		cobro := e.cvu(101, monto)
		e.sql(`UPDATE cobro_recibido SET monto_devuelto_centavos = 150000, estado = 'ARevisar' WHERE id = ?`, cobro)
		e.enMercadoPago(monto, monto, "refunded", "refunded")
		if err := e.svc.FacturarCobroAMano(e.ctx, cobro, true, pin); !errors.Is(err, dominio.ErrCobroDevuelto) || e.eventos() != 0 {
			t.Fatalf("err = %v, eventos %d; quiero ErrCobroDevuelto y nada pedido", err, e.eventos())
		}
	})

	t.Run("un cobro ya devuelto entero no vuelve a consultar", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		cobro := e.cvu(101, monto)
		e.sql(`UPDATE cobro_recibido SET monto_devuelto_centavos = ? WHERE id = ?`, monto, cobro)
		antes := e.mpPagos.totalLlamadas()
		if err := e.svc.FacturarCobroAMano(e.ctx, cobro, true, pin); !errors.Is(err, dominio.ErrCobroDevuelto) {
			t.Fatalf("err = %v; quiero ErrCobroDevuelto", err)
		}
		if n := e.mpPagos.totalLlamadas() - antes; n != 0 {
			t.Errorf("consultas a Mercado Pago = %d; quiero 0", n)
		}
	})

	t.Run("ya estaba A revisar y Mercado Pago dejó de mostrarlo: avisa no_figura", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		cobro := e.cvu(101, monto)
		e.sql(`UPDATE cobro_recibido SET estado = 'ARevisar' WHERE id = ?`, cobro)
		e.mpPagos.mu.Lock()
		e.mpPagos.pagos = nil
		e.mpPagos.mu.Unlock()
		err := e.svc.FacturarCobroAMano(e.ctx, cobro, false, pin)
		if m := motivosDelAviso(err); len(m) != 1 || m[0] != dominio.MotivoNoFigura || e.eventos() != 0 {
			t.Fatalf("err = %v (motivos %v), eventos %d; quiero el aviso no_figura", err, m, e.eventos())
		}
		if err := e.svc.FacturarCobroAMano(e.ctx, cobro, true, pin); err != nil || e.eventos() != 1 {
			t.Fatalf("confirmado: %v, eventos %d", err, e.eventos())
		}
	})

	t.Run("un cobro que no se puede facturar no consulta a Mercado Pago", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		cobro := e.cvu(101, monto)
		e.sql(`UPDATE cobro_recibido SET estado = 'NoEsVenta' WHERE id = ?`, cobro)
		antes := e.mpPagos.totalLlamadas()
		if err := e.svc.FacturarCobroAMano(e.ctx, cobro, false, pin); !esError(err, dominio.ErrCobroEstado) {
			t.Fatalf("err = %v; quiero ErrCobroEstado", err)
		}
		if n := e.mpPagos.totalLlamadas() - antes; n != 0 {
			t.Errorf("consultas a Mercado Pago = %d; quiero 0", n)
		}
	})
}

// RF-81 RN-23 (auditoría, N-08; decisión D20 del Dueño): «Facturar igual» un cobro devuelto en parte saca la factura por
// lo que quedó; el aviso lo dice. Si antes de emitir se devolvió todo, no se factura.
func TestFacturarAMano_DevueltoEnParteFacturaLoQueQuedo_N08(t *testing.T) {
	const monto, devuelto = 400_000, 150_000
	for nombre, todo := range map[string]bool{"parte": false, "todo antes de emitir": true} {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			cobro := e.cvu(101, monto)
			e.enMercadoPago(monto, devuelto, "approved", "partially_refunded")
			err := e.svc.FacturarCobroAMano(e.ctx, cobro, false, pin)
			aviso, ok := errors.AsType[*dominio.PagoAnotadoError](err)
			if !ok || len(aviso.Dudas) != 1 {
				t.Fatalf("err = %v; quiero el aviso", err)
			}
			want := "Mercado Pago devolvió parte de este cobro. Si lo facturás, sale por " + dinero.FormatearPantalla(monto-devuelto) + "."
			if got := aviso.Dudas[0].Mensaje(); got != want || aviso.Dudas[0].MontoAFacturar != monto-devuelto {
				t.Errorf("aviso = %q (a facturar %d); quiero %q", got, aviso.Dudas[0].MontoAFacturar, want)
			}
			if err := e.svc.FacturarCobroAMano(e.ctx, cobro, true, pin); err != nil {
				t.Fatal(err)
			}
			if todo {
				e.sql(`UPDATE cobro_recibido SET monto_devuelto_centavos = monto_centavos WHERE id = ?`, cobro)
			}
			e.procesar()
			if todo {
				if n := e.n(`SELECT count(*) FROM comprobante_fiscal WHERE cobro_recibido_id = ?`, cobro); n != 0 {
					t.Errorf("comprobantes = %d; con todo devuelto no se factura", n)
				}
				return
			}
			if n := e.n(`SELECT COALESCE(sum(monto_centavos), 0) FROM comprobante_fiscal WHERE cobro_recibido_id = ?`, cobro); n != monto-devuelto {
				t.Errorf("facturado = %d; quiero %d", n, monto-devuelto)
			}
		})
	}
}

// RN-09 (N-08): el tope se mira contra lo que se factura, no contra lo que entró.
func TestFacturarAMano_TopeSobreLoQueQuedo_N08(t *testing.T) {
	e := nuevoEntornoCierre(t)
	monto := dinero.Centavos(topeFx) + 100_000
	cobro := e.cvu(101, int64(monto))
	e.enMercadoPago(monto, 200_000, "approved", "partially_refunded")
	if err := e.svc.FacturarCobroAMano(e.ctx, cobro, true, pin); err != nil {
		t.Fatalf("lo que quedó está bajo el tope: %v", err)
	}
	e.procesar()
	if n := e.n(`SELECT COALESCE(sum(monto_centavos), 0) FROM comprobante_fiscal WHERE cobro_recibido_id = ?`, cobro); n != int(monto)-200_000 {
		t.Errorf("facturado = %d; quiero %d", n, int(monto)-200_000)
	}
}
