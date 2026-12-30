// RF-21, RN-03, CP-21 (T-AND1-02, F4: T3, ajuste 12): una espera de deuda vencida con una transferencia a la vista
// sigue siendo del celular que la inició. Reloj y Mercado Pago falsos.
package http_test

import (
	"context"
	"errors"
	"testing"
	"time"

	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/sesion"
)

func TestCobroCelular_EsperaVencidaAjenaConCandidata_CP21(t *testing.T) {
	a, f := conTransferencias(t, true)
	celular := func(nombre string) context.Context {
		t.Helper()
		fecha := db.Fecha(a.rel.Ahora())
		r, err := a.base.Escritor().ExecContext(t.Context(),
			`INSERT INTO dispositivo (nombre, tipo, created_at, updated_at) VALUES (?, 'PWA', ?, ?)`, nombre, fecha, fecha)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := r.LastInsertId()
		return sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: id, Nombre: nombre, Tipo: sesion.TipoPWA})
	}
	uno, otro := celular("Uno"), celular("Otro")
	transferencia := func(clave string) contabilidaddominio.PedidoCobroCC {
		return contabilidaddominio.PedidoCobroCC{ClaveSolicitud: &clave, MontoCentavos: 500_000, CuentaCobroID: &a.cuenta}
	}
	if _, _, err := a.svc.IniciarEsperaCC(uno, a.cliente, transferencia("f1111111-1111-4111-8111-111111111111")); err != nil {
		t.Fatalf("esperar: %v", err)
	}
	f.pagos = []contabilidaddominio.TransferenciaCC{{ID: 777, MontoCentavos: 500_000, Creado: a.rel.Ahora()}}
	a.vuelta()
	a.rel.Avanzar(10 * time.Minute) // la ventana es de 5
	v, hay, err := a.svc.EsperaDelCliente(t.Context(), a.cliente)
	if err != nil || !hay || v.Buscando || len(v.Candidatas) != 1 || v.Estado != contabilidaddominio.EsperaAbierta {
		t.Fatalf("espera = %+v %v %v; quiero abierta, vencida y con una candidata", v, hay, err)
	}
	intacta := func() {
		t.Helper()
		if n := a.contar(`SELECT count(*) FROM espera_transferencia_cc WHERE estado = 'EsperandoPago'`); n != 1 {
			t.Errorf("esperas abiertas = %d; quiero 1", n)
		}
		if n := a.contar(`SELECT count(*) FROM espera_transferencia_cc`); n != 1 {
			t.Errorf("esperas = %d; quiero 1", n)
		}
		if n := a.contar(`SELECT count(*) FROM pago`); n != 0 {
			t.Errorf("pagos = %d; quiero 0", n)
		}
	}

	t.Run("pagos", func(t *testing.T) {
		clave, recibido := "f2222222-2222-4222-8222-222222222222", dinero.Centavos(500_000)
		_, err := a.svc.CobrarCuentaCorriente(otro, a.cliente, contabilidaddominio.PedidoCobroCC{ClaveSolicitud: &clave,
			Medio: "EFECTIVO", MontoCentavos: 500_000, EfectivoRecibidoCentavos: &recibido})
		if !errors.Is(err, contabilidaddominio.ErrCobroDeOtroEquipo) {
			t.Errorf("efectivo desde otro celular = %v; quiero cobro_en_curso", err)
		}
		intacta()
	})
	t.Run("transferencia", func(t *testing.T) {
		_, _, err := a.svc.IniciarEsperaCC(otro, a.cliente, transferencia("f3333333-3333-4333-8333-333333333333"))
		if !errors.Is(err, contabilidaddominio.ErrCobroDeOtroEquipo) {
			t.Errorf("esperar desde otro celular = %v; quiero cobro_en_curso", err)
		}
		intacta()
	})
}
