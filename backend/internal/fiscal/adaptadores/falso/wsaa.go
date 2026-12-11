// Package falso es el WSAA falso: sin red, determinista y con contadores.
package falso

import (
	"context"
	"fmt"
	"sync"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

// DuracionTA es la vigencia por defecto de un TA falso (la real es de 12 h).
const DuracionTA = 12 * time.Hour

// WSAA cuenta las llamadas a LoginCms y devuelve "falso-token-N" y
// "falso-sign-N". Los campos de configuración se fijan antes de usarlo.
type WSAA struct {
	Duracion      time.Duration // vigencia del TA; 0 = DuracionTA
	Err           error         // si no es nil, LoginCms lo devuelve (p. ej. sin red)
	YaEmitido     bool          // imita alreadyAuthenticated
	HoraDesfasada bool          // imita el fault de generationTime
	// AlLlamar corre antes de responder, fuera del candado interno (permite
	// bloquear una llamada para probar el paralelismo).
	AlLlamar func(cred dominio.Credencial)

	reloj reloj.Reloj
	mu    sync.Mutex
	n     int
}

var _ dominio.WSAA = (*WSAA)(nil)

// NuevoWSAA arma el falso con el reloj de la prueba.
func NuevoWSAA(r reloj.Reloj) *WSAA { return &WSAA{reloj: r} }

// Llamadas es la cantidad de LoginCms recibidos (incluidos los que fallan).
func (w *WSAA) Llamadas() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.n
}

// LoginCms implementa dominio.WSAA.
func (w *WSAA) LoginCms(_ context.Context, cred dominio.Credencial, servicio, _ string) (dominio.TA, error) {
	w.mu.Lock()
	w.n++
	n := w.n
	w.mu.Unlock()
	if w.AlLlamar != nil {
		w.AlLlamar(cred)
	}
	switch {
	case w.Err != nil:
		return dominio.TA{}, w.Err
	case w.HoraDesfasada:
		return dominio.TA{}, dominio.ErrHoraDesfasada
	case w.YaEmitido:
		return dominio.TA{}, dominio.ErrTAYaEmitido
	}
	d := w.Duracion
	if d == 0 {
		d = DuracionTA
	}
	ahora := w.reloj.Ahora().UTC()
	return dominio.TA{
		Token:    registro.Secreto(fmt.Sprintf("falso-token-%d-%s", n, servicio)),
		Sign:     registro.Secreto(fmt.Sprintf("falso-sign-%d-%s", n, servicio)),
		Generado: ahora,
		Vence:    ahora.Add(d),
	}, nil
}
