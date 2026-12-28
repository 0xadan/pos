package main

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// B-056: un pánico en una tarea de fondo se registra y la tarea sigue; no tira el programa.
func TestCadaTickMP_UnPanicoNoTiraElPrograma(t *testing.T) {
	var salida bytes.Buffer
	var vueltas atomic.Int32
	segunda := make(chan struct{})
	parar := cadaTickMP(t.Context(), func(context.Context) error {
		if vueltas.Add(1) == 1 {
			panic("se rompió la vuelta")
		}
		if vueltas.Load() == 2 {
			close(segunda)
		}
		return nil
	}, "prueba", slog.New(slog.NewTextHandler(&salida, nil)))
	select {
	case <-segunda:
	case <-time.After(3*tickCobrosQR + 2*time.Second):
		t.Fatal("después del pánico no hubo otra vuelta")
	}
	parar()
	if !strings.Contains(salida.String(), "se rompió la vuelta") {
		t.Errorf("el pánico no quedó en el registro: %s", salida.String())
	}
}

// B-056: el apagado no espera la pausa que sigue a un pánico.
func TestSeguirSiempre_CancelarCortaLaPausa(t *testing.T) {
	ctx, cancelar := context.WithCancel(t.Context())
	fin := make(chan struct{})
	entro := make(chan struct{})
	go func() {
		defer close(fin)
		seguirSiempre(ctx, slog.New(slog.DiscardHandler), "prueba", time.Hour, func() {
			close(entro)
			panic("boom")
		})
	}()
	<-entro
	cancelar()
	select {
	case <-fin:
	case <-time.After(5 * time.Second):
		t.Fatal("cancelar no cortó la pausa")
	}
}
