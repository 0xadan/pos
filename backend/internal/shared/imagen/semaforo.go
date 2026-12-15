// Package imagen tiene lo compartido para decodificar imágenes de forma
// acotada (RF-56, plan T-PC5-04, C5).
package imagen

import "context"

// semaforo deja decodificar una imagen por vez en todo el proceso: acota la
// memoria máxima (4096x4096 RGBA ~ 64 MiB) en la PC de entrada del local.
var semaforo = make(chan struct{}, 1)

// Adquirir espera el turno de decodificación y devuelve la función que lo
// libera. Si el contexto se cancela antes, devuelve su error.
func Adquirir(ctx context.Context) (func(), error) {
	select {
	case semaforo <- struct{}{}:
		return func() { <-semaforo }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
