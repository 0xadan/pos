// RF-72 HU-20 @PC-5 T-PC5-09 (dec. 3): RevisarCostos, la vista previa de las alertas de costo antes de
// guardar una compra. Solo lectura: no cambia costos, ni historial, ni auditoría.
//
// Firmas que fijan estas pruebas (catalogo/servicio/costos.go):
//
//	type LineaRevisionCosto struct{ ProductoID int64; CostoUnitario dinero.Centavos }
//	type ResultadoRevisionCostos struct {
//		UmbralPB         dinero.PuntosBasicos
//		MultiploCentavos dinero.Centavos
//		Revisiones       []dominio.RevisionCosto // una por línea, en el mismo orden
//	}
//	(s *Servicio) RevisarCostos(ctx, []LineaRevisionCosto) (ResultadoRevisionCostos, error) // 1 a 200 líneas
package servicio_test

import (
	"testing"

	"pos/backend/internal/catalogo/servicio"
)

func TestRevisarCostos(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.conAlertas()
	y := e.normalCon("9101", "Yerba Playadito 1 kg", 100000, 450000)
	f := e.normalCon("9102", "Fideos Matarazzo", 300000, 450000)
	historial := e.contar("SELECT count(*) FROM historial_precio")
	auditoria := e.contar("SELECT count(*) FROM log_auditoria")

	r, err := e.svc.RevisarCostos(t.Context(), []servicio.LineaRevisionCosto{
		{ProductoID: y.ID, CostoUnitario: 115000}, {ProductoID: f.ID, CostoUnitario: 305000},
	})
	if err != nil {
		t.Fatal(err)
	}
	if r.UmbralPB != 1000 || r.MultiploCentavos != 100 || len(r.Revisiones) != 2 {
		t.Fatalf("resultado = %+v", r)
	}
	a, b := r.Revisiones[0], r.Revisiones[1]
	if a.ProductoID != y.ID || !a.AlertaCosto || a.SubaPB == nil || *a.SubaPB != 1500 || a.PrecioSugerido == nil || *a.PrecioSugerido != 149500 {
		t.Errorf("revisión de la yerba = %+v", a)
	}
	if b.ProductoID != f.ID || b.AlertaCosto || b.MargenBajo || b.CostoAnterior != 300000 {
		t.Errorf("revisión de los fideos = %+v", b)
	}
	// Solo lectura.
	if got := e.producto(y.ID); got.CostoCentavos != 100000 {
		t.Errorf("costo = %d; la vista previa no escribe", got.CostoCentavos)
	}
	if n := e.contar("SELECT count(*) FROM historial_precio"); n != historial {
		t.Errorf("historial %d → %d", historial, n)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria"); n != auditoria {
		t.Errorf("auditoría %d → %d", auditoria, n)
	}
}

func TestRevisarCostos_Invalidos(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.conAlertas()
	y := e.normalCon("9101", "Yerba Playadito 1 kg", 100000, 450000)

	_, err := e.svc.RevisarCostos(t.Context(), []servicio.LineaRevisionCosto{{ProductoID: 99999, CostoUnitario: 1}})
	quiereCodigo(t, err, "datos_invalidos")
	_, err = e.svc.RevisarCostos(t.Context(), []servicio.LineaRevisionCosto{{ProductoID: y.ID, CostoUnitario: -1}})
	quiereCodigo(t, err, "datos_invalidos")
	_, err = e.svc.RevisarCostos(t.Context(), nil)
	quiereCodigo(t, err, "datos_invalidos")
	muchas := make([]servicio.LineaRevisionCosto, 201)
	for i := range muchas {
		muchas[i] = servicio.LineaRevisionCosto{ProductoID: y.ID, CostoUnitario: 1}
	}
	_, err = e.svc.RevisarCostos(t.Context(), muchas)
	quiereCodigo(t, err, "datos_invalidos")
	if _, err := e.svc.RevisarCostos(t.Context(), muchas[:200]); err != nil {
		t.Errorf("200 líneas: %v", err)
	}
}
