package servicio_test

import (
	"slices"
	"testing"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
)

// RF-82 T-PC6-22: los producto_ids salen solo de los resultados de las funciones que anduvieron.
func TestProductosDePasos(t *testing.T) {
	paso := func(estado dominio.EstadoPaso, resultado string) dominio.PasoAsistente {
		return dominio.PasoAsistente{Estado: estado, ResultadoJSON: resultado, ArgumentosJSON: `{"producto_id":99}`}
	}
	got := servicio.ProductosDePasos([]dominio.PasoAsistente{
		paso(dominio.PasoOK, `{"productos":[{"producto_id":3},{"producto_id":1},{"nombre":"sin id"}]}`),
		paso(dominio.PasoOK, `{"encoladas":[{"producto_id":1},{"producto_id":4}],"omitidos":[{"producto_id":8}]}`),
		paso(dominio.PasoOK, `{"producto_id":5,"cambios":[]}`),
		paso(dominio.PasoOK, `{"producto_id":6,"proveedores":[{"nombre":"x"}]}`),
		paso(dominio.PasoError, `{"producto_id":7}`),
		paso(dominio.PasoOK, `{"truncado":true,"resultado":"{\"producto_id\":2"}`),
	})
	if want := []int64{3, 1, 4, 6}; !slices.Equal(got, want) {
		t.Errorf("ids = %v; quiero %v", got, want)
	}
}
