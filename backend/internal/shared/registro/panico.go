package registro

import (
	"fmt"
	"log/slog"
	"runtime/debug"
)

// AtajarPanico es para «defer» en una goroutine de fondo: registra el pánico, sin secretos, en vez de tirar el programa
// (B-056). No sirve llamada desde otra función diferida: recover solo anda así.
func AtajarPanico(log *slog.Logger, tarea string) {
	if p := recover(); p != nil {
		if log == nil {
			log = slog.Default()
		}
		log.Error("pánico en una tarea de fondo", "tarea", tarea,
			"detalle", RedactarTexto(fmt.Sprint(p)), "pila", string(debug.Stack()))
	}
}
