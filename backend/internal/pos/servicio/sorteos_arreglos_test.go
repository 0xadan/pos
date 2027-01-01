// T-NUE-161: una devolución de una venta sin cupón no pasa por el sorteo. RN-32.
package servicio

import (
	"context"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
)

type sorteosSinCupon struct{ t *testing.T }

func (sorteosSinCupon) TieneCuponTx(context.Context, db.Ejecutor, int64) (bool, error) {
	return false, nil
}

func (sorteosSinCupon) EntregarTx(context.Context, db.Ejecutor, VentaConNumeros) (int64, error) {
	return 0, nil
}

func (s sorteosSinCupon) AnularTx(context.Context, db.Ejecutor, DevolucionDeNumeros) error {
	s.t.Error("anuló números de una venta sin cupón")
	return nil
}

// El servicio va sin repositorio: leer lo devuelto de la venta haría fallar la prueba.
func TestSorteo_DevolucionSinCuponNoHaceNada_RN32(t *testing.T) {
	s := (&Servicio{}).ConSorteos(sorteosSinCupon{t}, nil)
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("leyó la venta de una devolución ajena al sorteo: %v", r)
		}
	}()
	if err := s.anularNumeros(context.Background(), nil, &dominio.Venta{ID: 1}, 1); err != nil {
		t.Fatal(err)
	}
}
