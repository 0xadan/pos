// RNF-08 (B-104a): la lista de tareas de fondo se para en orden inverso, una sola vez y esperando a cada una.
package main

import (
	"slices"
	"testing"
)

func TestTareasDeFondo_OrdenInversoUnaSolaVez(t *testing.T) {
	var paradas []string
	var tareas tareasDeFondo
	for _, n := range []string{"primera", "segunda", "tercera"} {
		fin := make(chan struct{})
		frenar := make(chan struct{})
		go func() { <-frenar; paradas = append(paradas, n); close(fin) }()
		tareas.anotar(n, func() { close(frenar); <-fin }) // como las reales: cancela y espera
	}
	tareas.parar()
	if quiero := []string{"tercera", "segunda", "primera"}; !slices.Equal(paradas, quiero) {
		t.Fatalf("orden %v; quiero %v", paradas, quiero)
	}
	tareas.parar() // el defer después del apagado ordenado no vuelve a parar nada (cerrar dos veces un canal explota)
	if len(paradas) != 3 {
		t.Fatalf("paradas %v", paradas)
	}
}
