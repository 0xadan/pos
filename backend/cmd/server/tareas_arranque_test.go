// RNF-08: auditoría 2026-12-26 (B-037, B-104a, MOD-08): cuando se cierra la base no queda ninguna tarea de fondo corriendo.
package main

import (
	"runtime"
	"strings"
	"testing"
)

func TestApagado_NingunaTareaCorreAlCerrarLaBase(t *testing.T) {
	// Lo que aparece en la pila de cada tarea de fondo que arranca run (seguidores, pollers, subidor y worker).
	marcas := []string{"cmd/server.seguirCobrosQR.", "cmd/server.cadaTickMP.", "cmd/server.seguirCobrosRecibidos.",
		"cmd/server.correrSubidorDrive.", "outbox.(*Outbox).Correr(", "fiscal/servicio.(*Condiciones)."}
	pilas := func() string {
		b := make([]byte, 1<<20)
		return string(b[:runtime.Stack(b, true)])
	}
	var alCerrar string
	llamado := 0
	alCerrarBase = func() { llamado++; alCerrar = pilas() }
	t.Cleanup(func() { alCerrarBase = nil })

	env, _ := envBase(t)
	e := arrancar(t, env)
	// Control: corriendo, las pilas muestran las tareas (si cambian de nombre, la prueba no quedaría mirando nada).
	antes := pilas()
	for _, m := range marcas[:5] {
		if !strings.Contains(antes, m) {
			t.Fatalf("con el servidor arriba no aparece %q", m)
		}
	}
	apagar(t, e)
	if llamado != 1 {
		t.Fatalf("la base se cerró %d veces", llamado)
	}
	for _, m := range marcas {
		if strings.Contains(alCerrar, m) {
			t.Errorf("al cerrar la base sigue corriendo %s", m)
		}
	}
}

// El armado real no deja dependencias sin conectar en los servicios de plata (B-104a).
func TestArranque_SinDependenciasSinConectar(t *testing.T) {
	env, _ := envBase(t)
	e := arrancar(t, env)
	apagar(t, e)
	for _, l := range strings.Split(e.stderr.String(), "\n") {
		if strings.Contains(l, "sin conectar") {
			t.Error(l)
		}
	}
}
