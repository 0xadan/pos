package servicio

import "context"

// AnotarPrecioBajo deja probar la auditoría de un precio rechazado con el pedido ya cortado.
func (s *Servicio) AnotarPrecioBajo(ctx context.Context, pedido PrecioCelular) {
	s.anotarPrecioBajo(ctx, pedido)
}
