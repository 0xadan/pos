// RF-21, RN-03 (T-AND1-02, ronda 1, P3): con un pago de Mercado Pago que llegó tarde y no se anotó, un celular no cobra
// la deuda de ese cliente por ningún medio. La PC sigue igual.
package http_test

import (
	"errors"
	"testing"
	"time"

	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	pagos "pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/sesion"
)

func TestCobroCelular_ConPagoTardioSinAnotarNoCobra(t *testing.T) {
	a, c := pasadoAMano(t, 500_000)
	a.svc.ConTransferencias(&transfFalsas{a: a.apiDigital}, pagos.NuevoControlLimiteMP(), func() servicio.ConfigTransferencia {
		return servicio.ConfigTransferencia{Integrado: true, Antes: 3 * time.Minute, Despues: 5 * time.Minute}
	})
	a.mp.fallar(nil)
	a.mp.poner(c.ID, "processed", 0)
	a.vueltas(2)
	if r := a.actual(); r.Tardio != "PENDIENTE" {
		t.Fatalf("cobro = %+v", r)
	}
	f := db.Fecha(a.rel.Ahora())
	r, err := a.base.Escritor().ExecContext(t.Context(),
		`INSERT INTO dispositivo (nombre, tipo, created_at, updated_at) VALUES ('Celu', 'PWA', ?, ?)`, f, f)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	cel := sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: id, Nombre: "Celu", Tipo: sesion.TipoPWA})
	pedido := func(clave, medio string) contabilidaddominio.PedidoCobroCC {
		p := contabilidaddominio.PedidoCobroCC{Medio: medio, ClaveSolicitud: &clave, MontoCentavos: 100_000}
		if medio != "EFECTIVO" {
			p.CuentaCobroID = &a.cuenta
		} else {
			p.EfectivoRecibidoCentavos = &p.MontoCentavos
		}
		return p
	}
	sinAnotar := func(que string, err error) {
		t.Helper()
		var e *contabilidaddominio.Error
		if !errors.As(err, &e) || e.Codigo != "pago_sin_anotar" || e.Mensaje != "Hay un pago de este cliente sin anotar. Miralo en la PC." {
			t.Errorf("%s = %v; quiero pago_sin_anotar", que, err)
		}
	}
	_, err = a.svc.CobrarCuentaCorriente(cel, a.cliente, pedido("cel-ef", "EFECTIVO"))
	sinAnotar("efectivo", err)
	for _, medio := range []string{"QR", "TRANSFERENCIA"} {
		_, err = a.svc.CobrarCuentaCorriente(cel, a.cliente, pedido("cel-mano-"+medio, medio))
		sinAnotar("a mano "+medio, err)
	}
	_, _, err = a.svc.IniciarCobroIntegrado(cel, a.cliente, pedido("cel-qr", contabilidaddominio.CobroCCQR))
	sinAnotar("QR", err)
	_, _, err = a.svc.IniciarEsperaCC(cel, a.cliente, pedido("cel-tr", "TRANSFERENCIA"))
	sinAnotar("transferencia", err)
	a.numeros(map[string]int{nPagos: 0, `SELECT count(*) FROM espera_transferencia_cc`: 0})

	// La PC cobra como siempre.
	if _, err := a.svc.CobrarCuentaCorriente(conCaja(t), a.cliente, pedido("pc-ef", "EFECTIVO")); err != nil {
		t.Errorf("efectivo desde la PC = %v", err)
	}
	a.numeros(map[string]int{nPagos: 1})
}

// La espera se abrió antes de que llegara el pago tardío: tampoco se confirma hasta que alguien lo resuelva.
func TestCobroCelular_ConPagoTardioNoConfirmaLaTransferencia(t *testing.T) {
	a, c := pasadoAMano(t, 500_000)
	transf := &transfFalsas{a: a.apiDigital}
	a.svc.ConTransferencias(transf, pagos.NuevoControlLimiteMP(), func() servicio.ConfigTransferencia {
		return servicio.ConfigTransferencia{Integrado: true, Antes: 3 * time.Minute, Despues: 5 * time.Minute}
	})
	f := db.Fecha(a.rel.Ahora())
	r, err := a.base.Escritor().ExecContext(t.Context(),
		`INSERT INTO dispositivo (nombre, tipo, created_at, updated_at) VALUES ('Celu', 'PWA', ?, ?)`, f, f)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	cel := sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: id, Nombre: "Celu", Tipo: sesion.TipoPWA})
	clave := "cel-tr"
	e, _, err := a.svc.IniciarEsperaCC(cel, a.cliente, contabilidaddominio.PedidoCobroCC{
		Medio: "TRANSFERENCIA", ClaveSolicitud: &clave, MontoCentavos: 100_000, CuentaCobroID: &a.cuenta})
	if err != nil {
		t.Fatal(err)
	}
	transf.pagos = []contabilidaddominio.TransferenciaCC{{ID: 900, MontoCentavos: 100_000, Creado: a.rel.Ahora()}}
	if v, err := a.svc.RevisarEsperaCC(cel, a.cliente, e.ID); err != nil || len(v.Candidatas) != 1 {
		t.Fatalf("revisar = %+v, %v; quiero una candidata", v, err)
	}
	a.mp.fallar(nil)
	a.mp.poner(c.ID, "processed", 0)
	a.vueltas(2)

	_, err = a.svc.ConfirmarEsperaCC(cel, a.cliente, e.ID, contabilidaddominio.PedidoConfirmarEspera{PagoMP: 900})
	var fallo *contabilidaddominio.Error
	if !errors.As(err, &fallo) || fallo.Codigo != "pago_sin_anotar" {
		t.Errorf("confirmar = %v; quiero pago_sin_anotar", err)
	}
	a.numeros(map[string]int{nPagos: 0, `SELECT count(*) FROM espera_transferencia_cc WHERE estado = 'EsperandoPago'`: 1})
}
