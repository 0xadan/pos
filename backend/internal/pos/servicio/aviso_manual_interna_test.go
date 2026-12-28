// B-055 (RF-77): prueba interna del aviso de «ya podés pasarlo a mano».
package servicio

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

type coordHabilita struct{ CoordinadorCuentaMP }

func (coordHabilita) Estado(int64, time.Time) (bool, time.Time, bool) { return true, time.Time{}, true }

// Si la lectura falla, el aviso no se da por mandado: la vuelta siguiente lo reintenta.
func TestAvisarCruceManual_SiNoPudoLeerNoQuedaAvisado_B055(t *testing.T) {
	base, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = base.Cerrar() })
	s := &Servicio{base: base, coordMP: coordHabilita{}}
	s.poller.cuentas = map[int64]*cuentaQR{1: {}}
	ctx, cancelar := context.WithCancel(t.Context())
	cancelar()
	s.avisarCruceManual(ctx, 1, time.Now())
	if s.poller.cuentas[1].manualAvisado {
		t.Error("quedó como avisado sin haber avisado")
	}
}
