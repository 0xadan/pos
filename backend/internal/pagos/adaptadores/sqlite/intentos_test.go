// RN-03, 7.4, 0015 @PC-2: el intento guarda y lee su medio (QR o TRANSFERENCIA),
// sin migración nueva. T-PC2-05, tanda 2.
package sqlite_test

import (
	"fmt"
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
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
