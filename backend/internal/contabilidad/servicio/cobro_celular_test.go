// RF-21, RF-23, RF-39 (T-AND1-02, tanda 1; riesgo R1): cobrar una deuda en efectivo desde un celular no abre el cajón.
package servicio_test

import (
	"testing"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/sesion"
)

func TestCobroCelular_DeudaSinCajon(t *testing.T) {
	e := nuevoCCDigital(t, 800_000)
	f := db.Fecha(apertura)
	cel := e.exec(`INSERT INTO dispositivo (nombre, tipo, created_at, updated_at) VALUES ('Celu', 'PWA', ?, ?)`, f, f)
	ctx := sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: cel, Nombre: "Celu", Tipo: sesion.TipoPWA})

	res, err := e.svc.CobrarCuentaCorriente(ctx, e.cliente, conClave(e.efectivo(500_000, 500_000), claveA))
	if err != nil {
		t.Fatalf("cobrar la deuda desde el celular: %v", err)
	}
	if n := e.contar(pulsosPedidos); n != 0 {
		t.Errorf("pulsos de cajón desde el celular = %d; quiero 0", n)
	}
	// La plata entra al arqueo igual que en la PC.
	if n := e.contar(`SELECT count(*) FROM pago p JOIN caja_turno t ON t.id = p.turno_id
		WHERE p.id = ? AND p.medio = 'EFECTIVO' AND p.monto_centavos = 500000 AND p.estado = 'APROBADO' AND t.estado = 'ABIERTO'`,
		res.Pago.ID); n != 1 {
		t.Error("el cobro no quedó en el turno abierto")
	}

	e.cobrar(conClave(e.efectivo(300_000, 300_000), "b2222222-2222-4222-8222-222222222222"))
	if n := e.contar(pulsosPedidos); n != 1 {
		t.Errorf("pulsos tras cobrar en la PC = %d; quiero 1", n)
	}
}
