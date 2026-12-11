// RN-03, 7.4, 0015 @PC-2: el intento guarda y lee su medio (QR o TRANSFERENCIA),
// sin migración nueva. T-PC2-05, tanda 2.
package sqlite_test

import (
	"fmt"
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

func TestIntentoSQLite_MedioTransferencia(t *testing.T) {
	b, repo := abrirBasePagos(t)
	ctx := t.Context()
	// Solo se prueba la columna medio: sin venta ni cuenta reales (las FK
	// se cubren en migrations/intento_cobro_test.go).
	if _, err := b.Escritor().ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
	ahora := time.Date(2026, 12, 9, 15, 5, 0, 0, time.UTC)
	alta := func(venta int64, medio string) dominio.IntentoCobro {
		t.Helper()
		var i dominio.IntentoCobro
		err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
			var err error
			i, err = repo.InsertarIntento(ctx, tx, dominio.IntentoCobro{
				VentaID: venta, Numero: 1, CuentaCobroID: venta, Monto: 1_300_000, Medio: medio,
				ClaveIdempotencia: "clave-" + medio, ReferenciaExterna: fmt.Sprintf("venta-%d-1", venta),
				Estado: dominio.IntentoCreado, VenceEn: ahora.Add(5 * time.Minute), CreadoEn: ahora,
			})
			return err
		})
		if err != nil {
			t.Fatalf("InsertarIntento(%s): %v", medio, err)
		}
		return i
	}
	for i, medio := range []string{"TRANSFERENCIA", "QR"} {
		creado := alta(int64(i+1), medio)
		leido, ok, err := repo.IntentoPorID(ctx, b.Lector(), creado.ID)
		if err != nil || !ok || leido.Medio != medio {
			t.Fatalf("%s: leído = %+v, %v, %v", medio, leido, ok, err)
		}
		var crudo string
		if err := b.Lector().QueryRowContext(ctx, "SELECT medio FROM intento_cobro WHERE id = ?", creado.ID).Scan(&crudo); err != nil || crudo != medio {
			t.Errorf("columna medio = %q, %v; quiero %q", crudo, err, medio)
		}
		ult, ok, err := repo.UltimoIntento(ctx, b.Lector(), int64(i+1))
		if err != nil || !ok || ult.Medio != medio {
			t.Errorf("UltimoIntento(%s) = %+v, %v, %v", medio, ult, ok, err)
		}
	}
	abiertos, err := repo.IntentosAbiertos(ctx, b.Lector())
	if err != nil || len(abiertos) != 2 || abiertos[0].Medio != "TRANSFERENCIA" || abiertos[1].Medio != "QR" {
		t.Errorf("IntentosAbiertos = %+v, %v", abiertos, err)
	}
}

// --- T-PC2-07, Tanda 2a ---
//
// Firmas esperadas (reemplazan a VincularPagoManualQR):
//
//	func (r *Repositorio) VincularPagoManual(ctx, tx db.Ejecutor, ventaID, cuentaID int64, medio string, monto dinero.Centavos, idExterno string) (bool, error)
//	func (r *Repositorio) IntentosDeVenta(ctx, q db.Ejecutor, ventaID int64) ([]dominio.IntentoCobro, error) // por numero
//	func (r *Repositorio) InicioCobroVenta(ctx, q db.Ejecutor, ventaID int64) (time.Time, bool, error)      // MIN(created_at); false si no hay intentos

// CU-01, RN-12, RN-23: el vínculo respeta el medio (QR, TRANSFERENCIA, TARJETA) y una sola vez;
// PagoExternoUsado mira pago.id_externo y el id_externo de los intentos Aprobado (no Timeout).
func TestVincularPagoManual_Y_PagoExternoUsado(t *testing.T) {
	b, repo := abrirBasePagos(t)
	ctx := t.Context()
	sinFK(t, b)
	ahora := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)
	cuenta, _ := sembrarCuentasMP(t, b, repo, ahora) // el trigger de 0013 exige que la cuenta exista
	sembrarVentaTicket(t, b, 1, 41, ahora)
	sembrarVentaTicket(t, b, 2, 42, ahora)
	sembrarPagoTransf(t, b, 1, 1, nil, cuenta, "QR", 50_000, 1, ahora)
	sembrarPagoTransf(t, b, 2, 1, nil, cuenta, "TRANSFERENCIA", 30_000, 1, ahora)
	sembrarPagoTransf(t, b, 3, 1, nil, cuenta, "TARJETA", 20_000, 1, ahora)
	vincular := func(medio string, monto int64, id string) bool {
		t.Helper()
		var ok bool
		if err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
			var err error
			ok, err = repo.VincularPagoManual(ctx, tx, 1, cuenta, medio, dinero.Centavos(monto), id)
			return err
		}); err != nil {
			t.Fatalf("VincularPagoManual(%s): %v", medio, err)
		}
		return ok
	}
	if vincular("QR", 30_000, "mp:900") {
		t.Error("QR con el monto de la transferencia vinculó; el medio tiene que coincidir")
	}
	for _, c := range []struct {
		medio string
		monto int64
		id    string
	}{{"TRANSFERENCIA", 30_000, "mp:900"}, {"TARJETA", 20_000, "mp:901"}, {"QR", 50_000, "mp:902"}} {
		if !vincular(c.medio, c.monto, c.id) {
			t.Errorf("%s %d no vinculó", c.medio, c.monto)
		}
		if vincular(c.medio, c.monto, c.id+"x") {
			t.Errorf("%s: un segundo vínculo no debe pisar el primero", c.medio)
		}
	}
	for pago, quiero := range map[int]string{1: "mp:902", 2: "mp:900", 3: "mp:901"} {
		var id string
		if err := b.Lector().QueryRowContext(ctx, "SELECT id_externo FROM pago WHERE id = ?", pago).Scan(&id); err != nil || id != quiero {
			t.Errorf("pago %d id_externo = %q, %v; quiero %q", pago, id, err, quiero)
		}
	}

	creado := func(n int64, estado dominio.EstadoIntento, venta int64, resp string, en time.Time) {
		t.Helper()
		if err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
			_, err := repo.InsertarIntento(ctx, tx, dominio.IntentoCobro{
				VentaID: venta, Numero: int(n), Medio: "QR", CuentaCobroID: cuenta + n, Monto: 50_000, ClaveIdempotencia: fmt.Sprintf("k%d-%d", venta, n),
				ReferenciaExterna: fmt.Sprintf("venta-%d-%d", venta, n), Estado: estado, Respuesta: resp, VenceEn: en.Add(5 * time.Minute), CreadoEn: en,
			})
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	creado(1, dominio.IntentoAprobado, 1, `{"id_externo":"mp:77"}`, ahora.Add(-2*time.Minute))
	creado(2, dominio.IntentoTimeout, 1, `{"id_externo":"mp:78"}`, ahora.Add(2*time.Minute))
	for id, quiero := range map[string]bool{"mp:900": true, "mp:77": true, "mp:78": false, "mp:999": false} {
		if usado, err := repo.PagoExternoUsado(ctx, b.Lector(), id); err != nil || usado != quiero {
			t.Errorf("PagoExternoUsado(%s) = %v, %v; quiero %v", id, usado, err, quiero)
		}
	}

	ints, err := repo.IntentosDeVenta(ctx, b.Lector(), 1)
	if err != nil || len(ints) != 2 || ints[0].Numero != 1 || ints[1].Numero != 2 || ints[0].Estado != dominio.IntentoAprobado {
		t.Errorf("IntentosDeVenta(1) = %+v, %v; quiero los 2 intentos por número", ints, err)
	}
	if ints, err := repo.IntentosDeVenta(ctx, b.Lector(), 2); err != nil || len(ints) != 0 {
		t.Errorf("IntentosDeVenta(2) = %+v, %v; quiero vacío", ints, err)
	}
	if ini, ok, err := repo.InicioCobroVenta(ctx, b.Lector(), 1); err != nil || !ok || !ini.Equal(ahora.Add(-2*time.Minute)) {
		t.Errorf("InicioCobroVenta(1) = %v, %v, %v; quiero 14:58", ini, ok, err)
	}
	if _, ok, err := repo.InicioCobroVenta(ctx, b.Lector(), 2); err != nil || ok {
		t.Errorf("InicioCobroVenta(2) ok=%v, %v; quiero false sin error", ok, err)
	}
}
