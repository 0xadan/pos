// RNF-08: auditoría 2026-12-26 (B-037, B-104a, MOD-08): cuando se cierra la base no queda ninguna tarea de fondo corriendo.
package main

import (
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestApagado_NingunaTareaCorreAlCerrarLaBase(t *testing.T) {
	// Lo que aparece en la pila de cada tarea de fondo que arranca run (seguidores, pollers, subidor y worker).
	marcas := []string{"cmd/server.seguirCobrosQR.", "cmd/server.cadaTick.", "cmd/server.seguirCobrosRecibidos.",
		"cmd/server.correrSubidorDrive.", "outbox.(*Outbox).Correr(", "fiscal/servicio.(*Condiciones)."}
	pilas := func() string {
		b := make([]byte, 1<<20)
		return string(b[:runtime.Stack(b, true)])
	}
	var alCerrar string
	llamado := 0
	alCerrarBase = func() { llamado++; alCerrar = pilas() }
	t.Cleanup(func() { alCerrarBase = nil })

	env, _ := envMigrada(t)
	e := arrancar(t, env)
	// Control: corriendo, las pilas muestran las tareas (si cambian de nombre, la prueba no quedaría mirando nada).
	// Una tarea recién lanzada puede no haber entrado todavía en su función: se espera un rato corto.
	plazo := time.Now().Add(5 * time.Second)
	for _, m := range marcas[:5] {
		for !strings.Contains(pilas(), m) {
			if time.Now().After(plazo) {
				t.Fatalf("con el servidor arriba no aparece %q", m)
			}
			time.Sleep(5 * time.Millisecond)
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
	env, _ := envMigrada(t)
	e := arrancar(t, env)
	apagar(t, e)
	for _, l := range strings.Split(e.stderr.String(), "\n") {
		if strings.Contains(l, "sin conectar") {
			t.Error(l)
		}
	}
}

// Lo que se anota al arrancar es exactamente esta lista (en el orden en que se anota; se para al revés). No depende de
// que haya algo en vuelo: sacar un anotar, o sumar una tarea sin escribirla acá, falla.
func TestArranque_TareasAnotadas(t *testing.T) {
	var anotadas []string
	alAnotarTarea = func(nombre string) { anotadas = append(anotadas, nombre) }
	t.Cleanup(func() { alAnotarTarea = nil })
	env, _ := envMigrada(t)
	apagar(t, arrancar(t, env))
	quiero := []string{"permiso de ARCA", "refresco de condiciones IVA", "búsqueda de fotos", "worker del outbox",
		"subidor de Drive", "cobros recibidos", "cobros de cuenta con QR", "transferencias de cobros de cuenta",
		"seguidor de cobros con QR", "revisión de ofertas"}
	if !slices.Equal(anotadas, quiero) {
		t.Errorf("tareas anotadas:\n%q\nquiero:\n%q", anotadas, quiero)
	}
}
