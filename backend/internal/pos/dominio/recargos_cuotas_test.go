package dominio

import (
	"errors"
	"testing"

	"pos/backend/internal/shared/dinero"
)

// RF-53: con tabla manda la tabla; sin tabla, el recargo que manda la caja.
func TestTablaRecargosResolver_RF53(t *testing.T) {
	tabla := TablaRecargos{{Cuotas: 1}, {Cuotas: 3, RecargoPB: 1200}}
	pb := func(v int64) *dinero.PuntosBasicos { p := dinero.PuntosBasicos(v); return &p }
	casos := []struct {
		nombre string
		tabla  TablaRecargos
		cuotas int
		pedido *dinero.PuntosBasicos
		quiero dinero.PuntosBasicos
		err    error
	}{
		{"sin tabla vale el pedido", nil, 3, pb(500), 500, nil},
		{"sin tabla y sin pedido", nil, 3, nil, 0, nil},
		{"tabla sin pedido", tabla, 3, nil, 1200, nil},
		{"tabla igual al pedido", tabla, 3, pb(1200), 1200, nil},
		{"tabla con pedido viejo", tabla, 3, pb(1000), 0, ErrRecargoDistinto},
		{"tabla con cero explícito", tabla, 3, pb(0), 0, ErrRecargoDistinto},
		{"cuotas fuera de la tabla", tabla, 6, nil, 0, &Error{CodigoDatosInvalidos, "Esa cantidad de cuotas no está disponible."}},
	}
	for _, c := range casos {
		got, err := c.tabla.Resolver(c.cuotas, c.pedido)
		if got != c.quiero || !errors.Is(err, c.err) {
			t.Errorf("%s: %d, %v; quiero %d, %v", c.nombre, got, err, c.quiero, c.err)
		}
	}
}

func TestTablaRecargosValidar_RF53(t *testing.T) {
	ok, err := TablaRecargos{{Cuotas: 6, RecargoPB: 2500}, {Cuotas: 1}}.Validar()
	if err != nil || len(ok) != 2 || ok[0].Cuotas != 1 {
		t.Fatalf("tabla = %+v, %v", ok, err)
	}
	for _, mala := range []TablaRecargos{{{Cuotas: 3, RecargoPB: 1}}, {{Cuotas: 1, RecargoPB: -1}},
		{{Cuotas: 1}, {Cuotas: 1}}, {{Cuotas: 25}}} {
		if _, err := mala.Validar(); err == nil {
			t.Errorf("%+v: quiero error", mala)
		}
	}
}

// El mensaje dice la venta con punto de miles.
func TestCuponRepetidoMensaje(t *testing.T) {
	e := &CuponRepetido{VentaNumeroTicket: 1271}
	if e.Mensaje() != "Ese cupón ya se usó en la venta 1.271." || !errors.Is(e, ErrCuponRepetido) {
		t.Errorf("mensaje = %q", e.Mensaje())
	}
}
