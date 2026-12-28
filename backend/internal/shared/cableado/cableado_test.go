// RNF-08 (B-104a): el arranque nombra las dependencias opcionales que quedaron sin conectar.
package cableado

import (
	"io"
	"slices"
	"testing"
)

func TestSinConectar(t *testing.T) {
	type servicio struct {
		conectado io.Writer
		falta     io.Writer
		funcion   func()
		puntero   *int
		lista     []int
		estado    *int
		numero    int
		mapa      map[int]int
	}
	s := &servicio{conectado: io.Discard}
	got := SinConectar(s, "estado")
	_ = []any{s.falta, s.funcion, s.puntero, s.lista, s.estado, s.numero, s.mapa} // se miran por reflexión
	if quiero := []string{"falta", "funcion", "puntero", "lista"}; !slices.Equal(got, quiero) {
		t.Fatalf("SinConectar = %v; quiero %v", got, quiero)
	}
}
