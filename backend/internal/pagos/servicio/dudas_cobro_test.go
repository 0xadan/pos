// RF-81 RN-23 @PC-3 (propuesta 0161, punto 12; U-141): las dudas de un cobro se leen antes de «Facturar», sin PIN, sin
// salir a Mercado Pago y sin escribir nada. Son las mismas que después da el aviso de «Facturar».
package servicio_test

import (
	"errors"
	"reflect"
	"testing"

	"pos/backend/internal/pagos/dominio"
)

func TestDudasDeCobro_SoloLee_U141(t *testing.T) {
	const monto = 400_000
	e := nuevoEntornoCierre(t)
	cobro := e.cvu(101, monto)
	e.enMercadoPago(monto, 150_000, "approved", "partially_refunded")
	e.sql(`UPDATE cobro_recibido SET monto_devuelto_centavos = 150000, estado = 'ARevisar' WHERE id = ?`, cobro)
	antes, auditorias := e.mpPagos.totalLlamadas(), e.n(`SELECT count(*) FROM log_auditoria`)

	aviso, err := e.svc.DudasDeCobro(e.ctx, cobro)
	if err != nil {
		t.Fatal(err)
	}
	if len(aviso.Dudas) != 1 || aviso.Dudas[0].Motivo != dominio.MotivoDevuelto || aviso.Dudas[0].MontoDevuelto != 150_000 || aviso.Dudas[0].MontoAFacturar != 250_000 {
		t.Fatalf("dudas = %+v; quiero devuelto $1.500, a facturar $2.500", aviso.Dudas)
	}
	if n := e.mpPagos.totalLlamadas() - antes; n != 0 {
		t.Errorf("consultas a Mercado Pago = %d; quiero 0", n)
	}
	if n := e.n(`SELECT count(*) FROM log_auditoria`) - auditorias; n != 0 || e.eventos() != 0 || e.estadoCobro(cobro) != "ARevisar" {
		t.Errorf("auditorías %d, eventos %d, estado %s; leer no escribe nada", n, e.eventos(), e.estadoCobro(cobro))
	}

	// El aviso de «Facturar» dice lo mismo.
	rechazo, ok := errors.AsType[*dominio.PagoAnotadoError](e.svc.FacturarCobroAMano(e.ctx, cobro, false, pin))
	if !ok || !reflect.DeepEqual(rechazo.Dudas, aviso.Dudas) || !reflect.DeepEqual(rechazo.Candidatos, aviso.Candidatos) {
		t.Errorf("aviso de Facturar = %+v; quiero %+v", rechazo, aviso)
	}
}

func TestDudasDeCobro_LosQueNoSePuedenFacturar_U141(t *testing.T) {
	for _, c := range []struct {
		nombre, sql string
		quiero      error
	}{
		{"devuelto entero", `UPDATE cobro_recibido SET monto_devuelto_centavos = monto_centavos, estado = 'ARevisar' WHERE id = ?`, dominio.ErrCobroDevuelto},
		{"no es venta", `UPDATE cobro_recibido SET estado = 'NoEsVenta' WHERE id = ?`, dominio.ErrCobroEstado},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			cobro := e.cvu(101, 400_000)
			e.sql(c.sql, cobro)
			if _, err := e.svc.DudasDeCobro(e.ctx, cobro); !errors.Is(err, c.quiero) {
				t.Errorf("err = %v; quiero %v", err, c.quiero)
			}
		})
	}
	t.Run("sin dudas", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		if a, err := e.svc.DudasDeCobro(e.ctx, e.cvu(101, 400_000)); err != nil || len(a.Dudas)+len(a.Candidatos) != 0 {
			t.Errorf("aviso = %+v, %v; quiero ninguna duda", a, err)
		}
	})
	t.Run("no existe", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		if _, err := e.svc.DudasDeCobro(e.ctx, 99999); err == nil {
			t.Error("quiero un error")
		}
	})
}
