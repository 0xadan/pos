// T-NUE-161: el cupón no sale dos veces si el evento vuelve antes de que se marque. RN-32, RF-100.
package servicio_test

import (
	"context"
	"testing"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
)

type fuenteCuponRev struct{ marcados []int64 }

// DatosCupon sigue diciendo que sale: la marca todavía no se guardó.
func (f *fuenteCuponRev) DatosCupon(context.Context, int64) (dominio.DatosCuponSorteo, bool, error) {
	return dominio.DatosCuponSorteo{
		Sorteo: "Canasta de Reyes", FechaSorteo: "2027-01-06", RetiraHasta: "2027-01-13",
		Premio:  []dominio.PremioCupon{{Nombre: "Sidra premio", CantidadMilesimas: 2000}},
		Numeros: []int{1, 2, 3}, NumeroTicket: 10, Creado: t0,
	}, true, nil
}

func (f *fuenteCuponRev) MarcarImpresoTx(_ context.Context, _ db.Ejecutor, id int64) error {
	f.marcados = append(f.marcados, id)
	return nil
}

func TestSorteoRev_CuponUnaSolaVezSinAplicar_RN32(t *testing.T) {
	e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
	fuente := &fuenteCuponRev{}
	e.deps.Sorteos = fuente
	m, err := servicio.NuevosManejadores(e.deps)
	if err != nil {
		t.Fatal(err)
	}
	h := m.CuponSorteo()
	ev := outbox.Evento{ID: 51, Tipo: servicio.EventoCuponSorteoImpresionPedida,
		Payload: []byte(`{"impresion_sorteo_id":7}`), Intento: 1}
	if _, err := h.Manejar(t.Context(), ev); err != nil {
		t.Fatal(err)
	}
	ev.Intento = 2 // falló el cierre: Aplicar no corrió y el evento vuelve
	r, err := h.Manejar(t.Context(), ev)
	if err != nil {
		t.Fatal(err)
	}
	if n := e.imp.Intentos(); n != 1 {
		t.Errorf("envíos a la impresora = %d; quiero 1", n)
	}
	if r.Aplicar == nil {
		t.Fatal("la segunda entrega no marca el cupón como impreso")
	}
	if err := r.Aplicar(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	if len(fuente.marcados) != 1 || fuente.marcados[0] != 7 {
		t.Errorf("marcados = %v; quiero [7]", fuente.marcados)
	}
}
