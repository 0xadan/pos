// T-NUE-156, RF-36: lo que vence en una ventana elegida, con lo ya vencido.
package servicio_test

import "testing"

func TestProductosQueVencen(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.arroz()
	e.cambiarVence(p.ID, ptr(e.reloj.Ahora().AddDate(0, 0, 20).Format("2006-01-02")))
	for dias, quiero := range map[int]int{7: 0, 30: 1} {
		ps, err := e.svc.ProductosQueVencen(t.Context(), dias)
		if err != nil || len(ps) != quiero {
			t.Errorf("%d días: %d productos, %v; quiero %d", dias, len(ps), err, quiero)
		}
	}
	e.reloj.Avanzar(40 * unDia)
	if ps, err := e.svc.ProductosQueVencen(t.Context(), 0); err != nil || len(ps) != 1 {
		t.Errorf("vencido: %d, %v; quiero 1", len(ps), err)
	}
}
