// T-PC4-02 tanda 1: el operador en el contexto (RF-32, RN-21, HU-03 @PC-4).
package operador_test

import (
	"context"
	"testing"

	"pos/backend/internal/shared/operador"
)

// RF-32: sin operador en el contexto, De dice que no hay.
func TestDe_SinOperador(t *testing.T) {
	if _, ok := operador.De(context.Background()); ok {
		t.Fatal("De sin operador devolvió ok")
	}
}

// RF-32 RN-21: Con y De van y vuelven con todos los campos.
func TestConDe_IdaYVuelta(t *testing.T) {
	quiero := operador.Operador{UsuarioID: 2, Rol: "CAJERO", DispositivoID: 7, DuenoVerificado: false}
	ctx := operador.Con(context.Background(), quiero)
	got, ok := operador.De(ctx)
	if !ok || got != quiero {
		t.Fatalf("De = %+v, %v; quiero %+v", got, ok, quiero)
	}
	// Un Con más adentro pisa al anterior.
	otro := operador.Operador{UsuarioID: 1, Rol: "DUENO", DispositivoID: 7, DuenoVerificado: true}
	got, _ = operador.De(operador.Con(ctx, otro))
	if got != otro {
		t.Fatalf("De = %+v; quiero %+v", got, otro)
	}
}

// RN-21: ID devuelve el operador del momento o el valor de hoy (workers, subcomandos).
func TestID_OperadorODefecto(t *testing.T) {
	if got := operador.ID(context.Background(), 9); got != 9 {
		t.Errorf("ID sin operador = %d; quiero el defecto 9", got)
	}
	ctx := operador.Con(context.Background(), operador.Operador{UsuarioID: 3, Rol: "CAJERO"})
	if got := operador.ID(ctx, 9); got != 3 {
		t.Errorf("ID con operador = %d; quiero 3", got)
	}
}
