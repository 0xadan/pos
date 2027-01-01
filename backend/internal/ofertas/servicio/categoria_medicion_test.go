package servicio_test

import (
	"fmt"
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
)

// RNF-01, RN-31: la caja lee en cada escaneo una categoría de 500 productos. El tope es holgado: sirve para ver que no se
// lee producto por producto; el tiempo queda en el registro (-v).
func TestCategoria_MedicionVigentesParaCaja500(t *testing.T) {
	e := nuevoEntorno(t)
	var catID int64
	if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT categoria_id FROM producto WHERE id = ?`, e.hamburguesa).Scan(&catID); err != nil {
		t.Fatal(err)
	}
	for i := range 500 {
		e.producto(catID, fmt.Sprintf("Artículo %03d", i), 100_000, 60_000)
	}
	o := e.crear(e.vigente(servicio.PedidoOferta{Titulo: "General 10 % menos", Tipo: dominio.TipoCategoria, CategoriaID: catID, DescuentoPB: 1000}))
	const veces = 20
	desde := time.Now()
	for range veces {
		ofertas, err := e.svc.VigentesParaCaja(e.ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(ofertas) != 1 || ofertas[0].ID != o.ID || len(ofertas[0].Items) < 500 {
			t.Fatalf("ofertas = %d", len(ofertas))
		}
	}
	cada := time.Since(desde) / veces
	t.Logf("VigentesParaCaja con %d productos: %s", len(o.Participantes.Afuera)+o.Participantes.Participan, cada)
	if cada > 500*time.Millisecond {
		t.Errorf("tarda %s", cada)
	}
}
