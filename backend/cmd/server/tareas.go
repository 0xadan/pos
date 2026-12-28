package main

import (
	"context"
	"log/slog"
	"slices"
	"time"

	"pos/backend/internal/shared/registro"
)

// pausaTrasPanico evita que una tarea que entra en pánico en cada vuelta gire sin parar.
const pausaTrasPanico = 5 * time.Second

// seguirSiempre corre una tarea de fondo y, si entra en pánico, lo registra y la vuelve a arrancar después de la pausa,
// salvo que ya se esté apagando (B-056). Vuelve cuando la tarea termina sola.
func seguirSiempre(ctx context.Context, log *slog.Logger, nombre string, pausa time.Duration, tarea func()) {
	for {
		terminada := false
		func() {
			defer registro.AtajarPanico(log, nombre)
			tarea()
			terminada = true
		}()
		if terminada {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(pausa):
		}
	}
}

// tareasDeFondo anota cada tarea de fondo al arrancarla, con su forma de pararla (que cancela y espera a que termine).
// El apagado las para en orden inverso al que se anotaron, antes de cerrar la base. No es para uso concurrente.
type tareasDeFondo struct {
	log   *slog.Logger
	lista []tareaDeFondo
}

// alAnotarTarea es solo para las pruebas: avisa cada tarea que se anota.
var alAnotarTarea func(nombre string)

type tareaDeFondo struct {
	nombre string
	parar  func()
}

func (t *tareasDeFondo) anotar(nombre string, parar func()) {
	if alAnotarTarea != nil {
		alAnotarTarea(nombre)
	}
	t.lista = append(t.lista, tareaDeFondo{nombre, parar})
}

// parar para todo lo anotado; llamarla de nuevo no hace nada.
func (t *tareasDeFondo) parar() {
	lista := t.lista
	t.lista = nil
	for _, tarea := range slices.Backward(lista) {
		if t.log != nil {
			t.log.Debug("parando tarea de fondo", "tarea", tarea.nombre)
		}
		tarea.parar()
	}
}
