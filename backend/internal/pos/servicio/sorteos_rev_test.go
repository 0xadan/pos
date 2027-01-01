// T-NUE-161: si el savepoint del sorteo queda roto, la venta no se confirma a medias. RN-32.
package servicio_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
)

type sorteosRotoRev struct{ llamadas int }

func (s *sorteosRotoRev) EntregarTx(context.Context, db.Ejecutor, servicio.VentaConNumeros) (int64, error) {
	s.llamadas++
	return 0, fmt.Errorf("prueba: %w", db.ErrSavepointRoto)
}

func (s *sorteosRotoRev) TieneCuponTx(context.Context, db.Ejecutor, int64) (bool, error) {
	return false, nil
}

func (s *sorteosRotoRev) AnularTx(context.Context, db.Ejecutor, servicio.DevolucionDeNumeros) error {
	return nil
}

func TestSorteoRev_SavepointRotoCortaElCobro_RN32(t *testing.T) {
	e := nuevoEntornoCobro(t)
	roto := &sorteosRotoRev{}
	e.pos.ConSorteos(roto, slog.New(slog.DiscardHandler))
	e.prepararProducto("Aceite", 495_000, "7791111111111")
	v := e.escanear("7791111111111", 1)

	_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioEfectivo, MontoCentavos: 495_000, EfectivoRecibidoCentavos: cent(495_000)}}})
	if !errors.Is(err, db.ErrSavepointRoto) {
		t.Fatalf("CobrarTicket = %v; quiero ErrSavepointRoto", err)
	}
	if roto.llamadas != 1 {
		t.Errorf("llamadas al sorteo = %d; quiero 1", roto.llamadas)
	}
	if n := e.contar("SELECT count(*) FROM venta WHERE id = ? AND estado = 'EnCurso'", v.ID); n != 1 {
		t.Error("la venta no siguió en curso")
	}
	for _, tabla := range []string{"pago", "outbox"} {
		if n := e.contar("SELECT count(*) FROM " + tabla); n != 0 {
			t.Errorf("%s quedó con %d filas", tabla, n)
		}
	}
}
