package servicio_test

import "testing"

// T-NUE-69, RF-63: con mas_usados_activo apagado la caja no ve «Más usados»; al prenderlo vuelve la lista del turno.
func TestMasUsados_Apagado_RF63(t *testing.T) {
	e := nuevoEntorno(t)
	activo := false
	e.svc.ConMasUsadosActivo(func() bool { return activo })
	e.abrir(0)
	l, err := e.svc.MasUsados(conCaja(t))
	if err != nil || l.Productos == nil || len(l.Productos) != 0 {
		t.Fatalf("apagado = %+v, %v", l, err)
	}
	activo = true
	if l, err = e.svc.MasUsados(conCaja(t)); err != nil {
		t.Fatal(err)
	}
	if len(l.Productos) == 0 {
		t.Error("al prenderlo vuelve la lista fijada al abrir")
	}
}
