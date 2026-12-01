// RNF-08 (cada sistema externo con adaptador falso) y RNF-07: LLM falso
// para pruebas y `make dev` (plan T-PC1-07, "Reglas de diseño"). Sin
// Responder: primer rubro, primera categoría distinta de "General" (o
// "Varios", que puede ser nueva a propósito), sin marca, confianza 50.
// Con Responder, contesta lo programado. Siempre anota las llamadas.
// T-PC1-07 (a).
package falso_test

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"

	"pos/backend/internal/compras_ia/adaptadores/falso"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

const centinela = registro.Secreto("CLAVE-CENTINELA-T07")

var _ dominio.LLM = (*falso.LLM)(nil)

func pedido(rubros ...dominio.RubroDisponible) dominio.PedidoCategorizacion {
	return dominio.PedidoCategorizacion{
		Productos: []dominio.ProductoACategorizar{
			{ID: 101, Nombre: "Yerba Playadito 1kg", Marca: "", Categoria: "General"},
			{ID: 205, Nombre: "Leche entera 1L", Marca: "La Serenisima", Categoria: "General"},
		},
		Rubros: rubros,
	}
}

// RNF-08
func TestFalso_PorDefecto(t *testing.T) {
	casos := []struct {
		nombre    string
		rubros    []dominio.RubroDisponible
		rubro     int64
		categoria string
	}{
		{"primera distinta de General",
			[]dominio.RubroDisponible{
				{ID: 7, Nombre: "Almacén", Categorias: []string{"General", "Bebidas", "Lácteos"}},
				{ID: 8, Nombre: "Verdulería", Categorias: []string{"Frutas"}},
			}, 7, "Bebidas"},
		{"General no está primera",
			[]dominio.RubroDisponible{{ID: 3, Nombre: "Almacén", Categorias: []string{"Yerbas", "General"}}},
			3, "Yerbas"},
		{"solo General → Varios",
			[]dominio.RubroDisponible{
				{ID: 4, Nombre: "Almacén", Categorias: []string{"General"}},
				{ID: 5, Nombre: "Fiambrería", Categorias: []string{"Fiambres"}},
			}, 4, "Varios"},
		{"sin categorías → Varios",
			[]dominio.RubroDisponible{{ID: 9, Nombre: "Almacén"}},
			9, "Varios"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			f := falso.Nuevo()
			p := pedido(c.rubros...)
			got, err := f.SugerirCategorias(t.Context(), centinela, p)
			if err != nil {
				t.Fatalf("SugerirCategorias = %v", err)
			}
			quiero := []dominio.SugerenciaCruda{
				{ProductoID: 101, RubroID: c.rubro, Categoria: c.categoria, Marca: "", ConfianzaPct: 50},
				{ProductoID: 205, RubroID: c.rubro, Categoria: c.categoria, Marca: "", ConfianzaPct: 50},
			}
			if !reflect.DeepEqual(got, quiero) {
				t.Errorf("SugerirCategorias =\n %+v\nquiero\n %+v", got, quiero)
			}
		})
	}

	t.Run("lote vacío", func(t *testing.T) {
		f := falso.Nuevo()
		got, err := f.SugerirCategorias(t.Context(), centinela, dominio.PedidoCategorizacion{
			Rubros: []dominio.RubroDisponible{{ID: 1, Nombre: "Almacén", Categorias: []string{"Bebidas"}}}})
		if err != nil || len(got) != 0 {
			t.Errorf("lote vacío = %+v, %v; quiero nada", got, err)
		}
	})
}

// RNF-08: Responder programable (también errores del puerto) y registro
// de cada llamada con la clave y el pedido recibidos.
func TestFalso_Responder(t *testing.T) {
	f := falso.Nuevo()
	if n := len(f.Llamadas()); n != 0 {
		t.Fatalf("Llamadas al crear = %d; quiero 0", n)
	}

	programada := []dominio.SugerenciaCruda{{ProductoID: 101, RubroID: 2, Categoria: "Yerbas", Marca: "Playadito", ConfianzaPct: 90}}
	f.Responder = func(_ context.Context, clave registro.Secreto, p dominio.PedidoCategorizacion) ([]dominio.SugerenciaCruda, error) {
		if clave != centinela {
			t.Errorf("Responder recibió otra clave")
		}
		return programada, nil
	}
	p := pedido(dominio.RubroDisponible{ID: 2, Nombre: "Almacén", Categorias: []string{"General"}})
	got, err := f.SugerirCategorias(t.Context(), centinela, p)
	if err != nil || !reflect.DeepEqual(got, programada) {
		t.Errorf("con Responder = %+v, %v; quiero %+v", got, err, programada)
	}

	f.Responder = func(context.Context, registro.Secreto, dominio.PedidoCategorizacion) ([]dominio.SugerenciaCruda, error) {
		return nil, dominio.ErrLLMNoDisponible
	}
	if _, err := f.SugerirCategorias(t.Context(), centinela, p); !errors.Is(err, dominio.ErrLLMNoDisponible) {
		t.Errorf("con Responder que falla = %v; quiero ErrLLMNoDisponible", err)
	}

	ll := f.Llamadas()
	if len(ll) != 2 {
		t.Fatalf("Llamadas = %d; quiero 2", len(ll))
	}
	for i, l := range ll {
		if l.Clave != centinela || !reflect.DeepEqual(l.Pedido, p) {
			t.Errorf("llamada %d = %+v; quiero la clave y el pedido enviados", i, l.Pedido)
		}
	}

	// Llamadas devuelve una copia: modificarla no cambia el registro.
	ll[0].Pedido.Productos = nil
	if len(f.Llamadas()[0].Pedido.Productos) != 2 {
		t.Error("Llamadas devolvió el registro interno, no una copia")
	}
}

// RNF-08: el falso es seguro desde varias goroutines (el servidor de dev
// atiende pedidos en paralelo).
func TestFalso_Concurrente(t *testing.T) {
	f := falso.Nuevo()
	p := pedido(dominio.RubroDisponible{ID: 1, Nombre: "Almacén", Categorias: []string{"Bebidas"}})
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := f.SugerirCategorias(context.Background(), centinela, p); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if n := len(f.Llamadas()); n != 20 {
		t.Errorf("Llamadas = %d; quiero 20", n)
	}
}
