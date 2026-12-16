// RF-87 y RNF-01 (I1 de RENDIMIENTO-PC-6): «más vendidos» se calcula al abrir la caja
// (o al arrancar) con PrecalentarBusqueda, no dentro de la primera búsqueda del turno.
package servicio_test

import (
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
)

// RF-87 I1: lo precalentado para el turno es lo que usa su búsqueda; ventas cargadas
// después no cambian el orden (la búsqueda no recalculó). Otro turno sin precalentar
// recalcula como siempre.
func TestPrecalentarBusqueda_MasVendidosFueraDelPedido_I1(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.svc.FijarBusqueda(servicio.ConfigBusqueda{Tolerante: true, DiasMasVendidos: 10})
	a := e.normal("Coca A", nil, nil, 100)
	b := e.normal("Coca B", nil, nil, 100)
	e.ventasDe(a.ID, 1, 1)
	if err := e.svc.PrecalentarBusqueda(t.Context(), 2); err != nil {
		t.Fatal(err)
	}
	e.ventasDe(b.ID, 3, 1)
	quiereNombres(t, "turno precalentado", e.nombres(t, dominio.BusquedaNombre, "coca", 2), "Coca A", "Coca B")
	quiereNombres(t, "turno nuevo sin precalentar: recalcula", e.nombres(t, dominio.BusquedaNombre, "coca", 3), "Coca B", "Coca A")

	// Precalentar recalcula siempre, aunque lo guardado para ese turno esté vigente.
	e.ventasDe(a.ID, 5, 1)
	if err := e.svc.PrecalentarBusqueda(t.Context(), 3); err != nil {
		t.Fatal(err)
	}
	quiereNombres(t, "turno 3 precalentado de nuevo", e.nombres(t, dominio.BusquedaNombre, "coca", 3), "Coca A", "Coca B")
}

// RF-87 I1: al arrancar sin turno abierto se precalienta con turno 0; el consultor
// (turno 0) lo usa sin recalcular.
func TestPrecalentarBusqueda_SinTurno_I1(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.svc.FijarBusqueda(servicio.ConfigBusqueda{Tolerante: true, DiasMasVendidos: 10})
	a := e.normal("Coca A", nil, nil, 100)
	b := e.normal("Coca B", nil, nil, 100)
	e.ventasDe(a.ID, 1, 1)
	if err := e.svc.PrecalentarBusqueda(t.Context(), 0); err != nil {
		t.Fatal(err)
	}
	e.ventasDe(b.ID, 3, 1)
	quiereNombres(t, "sin turno", e.nombres(t, dominio.BusquedaNombre, "coca", 0), "Coca A", "Coca B")
}

// RF-87 I1 (regla de la revisión F4 de T-PC6-13): precalentar un turno anterior no
// pisa lo calculado para uno más nuevo.
func TestPrecalentarBusqueda_TurnoViejoNoPisa_I1(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.svc.FijarBusqueda(servicio.ConfigBusqueda{Tolerante: true, DiasMasVendidos: 10})
	a := e.normal("Coca A", nil, nil, 100)
	b := e.normal("Coca B", nil, nil, 100)
	e.ventasDe(a.ID, 1, 1)
	if err := e.svc.PrecalentarBusqueda(t.Context(), 5); err != nil {
		t.Fatal(err)
	}
	e.ventasDe(b.ID, 3, 1)
	if err := e.svc.PrecalentarBusqueda(t.Context(), 4); err != nil {
		t.Fatal(err)
	}
	quiereNombres(t, "turno 5 tras precalentar el 4", e.nombres(t, dominio.BusquedaNombre, "coca", 5), "Coca A", "Coca B")
}

// RF-87 I1: con la búsqueda tolerante apagada (RF-01) y con el catálogo vacío,
// precalentar no da error.
func TestPrecalentarBusqueda_ApagadaYVacio_I1(t *testing.T) {
	for _, tolerante := range []bool{true, false} {
		e := nuevoEntorno(t, true)
		e.svc.FijarBusqueda(servicio.ConfigBusqueda{Tolerante: tolerante, DiasMasVendidos: 30})
		if err := e.svc.PrecalentarBusqueda(t.Context(), 1); err != nil {
			t.Errorf("tolerante=%v, catálogo vacío: %v", tolerante, err)
		}
		e.normal("Coca A", nil, nil, 100)
		if err := e.svc.PrecalentarBusqueda(t.Context(), 2); err != nil {
			t.Errorf("tolerante=%v, con un producto: %v", tolerante, err)
		}
	}
}
