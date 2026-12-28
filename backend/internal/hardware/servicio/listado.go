package servicio

import (
	"context"
	"fmt"

	"pos/backend/internal/hardware/dominio"
)

// ImprimirListado manda una sola vez un informe a pedido: sin outbox, reintento ni pulso de cajón.
func (e *ImpresoraEtiquetas) ImprimirListado(ctx context.Context, d dominio.DatosListado) error {
	b, err := dominio.ImpresoListado(d, int(e.columnas.Load()))
	if err != nil {
		return err
	}
	if err := e.imp.Enviar(ctx, b); err != nil {
		return fmt.Errorf("imprimir informe: %w", err)
	}
	return nil
}
