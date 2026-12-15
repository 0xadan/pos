// RF-82, RN-24: el Conversador falso es determinista (T-PC5-10, tanda 2).
package falso_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/compras_ia/adaptadores/falso"
	"pos/backend/internal/compras_ia/dominio"
)

func turno(t *testing.T, c *falso.Conversador, hist ...dominio.Entrada) dominio.RespuestaTurno {
	t.Helper()
	r, err := c.Turno(context.Background(), "clave-de-prueba", dominio.PedidoTurno{Instruccion: "sistema", Historial: hist})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func dueno(s string) dominio.Entrada { return dominio.Entrada{Tipo: dominio.EntradaDueno, Texto: s} }

// CP-52
func TestConversadorFalso_MasVendidos(t *testing.T) {
	c := falso.NuevoConversador()
	r := turno(t, c, dueno("¿Qué fue lo más vendido de la semana?"))
	if len(r.Llamadas) != 1 || r.Llamadas[0].Nombre != dominio.HerrProductosMasVendidos {
		t.Fatalf("llamadas = %+v", r.Llamadas)
	}
	if v, ok := r.Llamadas[0].Argumentos["dias"].(int64); !ok || v != 7 {
		t.Errorf("dias = %#v; quiero 7", r.Llamadas[0].Argumentos["dias"])
	}
	// Con el resultado a la vista, contesta con texto sacado del resultado.
	r2 := turno(t, c, dueno("lo más vendido"), dominio.Entrada{Tipo: dominio.EntradaResultado, CallID: "x", Nombre: dominio.HerrProductosMasVendidos, JSON: []byte(`{"productos":[{"producto":"Yerba"}]}`)})
	if len(r2.Llamadas) != 0 || !strings.Contains(r2.Texto, "Yerba") {
		t.Errorf("respuesta final = %+v", r2)
	}
}

// RN-24, HU-23 @PC-5 "No cambia precios"
func TestConversadorFalso_NoCambiaNada(t *testing.T) {
	c := falso.NuevoConversador()
	for _, p := range []string{"subí 10% el aceite", "cambiá el precio de la yerba", "borrá el producto", "bajá el stock"} {
		r := turno(t, c, dueno(p))
		if len(r.Llamadas) != 0 || r.Texto == "" {
			t.Errorf("%q: %+v; quiero texto sin llamadas", p, r)
		}
	}
}

// RN-24: un guion inyectable puede pedir cualquier cosa (también fuera del catálogo).
func TestConversadorFalso_GuionYRegistro(t *testing.T) {
	c := falso.NuevoConversador()
	c.Guion = []dominio.RespuestaTurno{
		{Llamadas: []dominio.LlamadaHerramienta{{ID: "1", Nombre: "cambiar_precio", Argumentos: map[string]any{"id": int64(1)}}}},
		{Texto: "listo"},
	}
	if r := turno(t, c, dueno("hola")); r.Llamadas[0].Nombre != "cambiar_precio" {
		t.Errorf("1.º = %+v", r)
	}
	if r := turno(t, c, dueno("hola")); r.Texto != "listo" {
		t.Errorf("2.º = %+v", r)
	}
	if c.Cuenta() != 2 || len(c.Pedidos()) != 2 || c.Pedidos()[0].Historial[0].Texto != "hola" {
		t.Errorf("registro: cuenta=%d pedidos=%+v", c.Cuenta(), c.Pedidos())
	}
	// Agotado el guion vuelve a las palabras clave.
	if r := turno(t, c, dueno("lo más vendido")); len(r.Llamadas) != 1 {
		t.Errorf("tras el guion = %+v", r)
	}
}

func TestConversadorFalso_ErrorYBloqueo(t *testing.T) {
	c := falso.NuevoConversador()
	c.Error = dominio.ErrLLMNoDisponible
	if _, err := c.Turno(context.Background(), "k", dominio.PedidoTurno{}); !errors.Is(err, dominio.ErrLLMNoDisponible) {
		t.Errorf("err = %v", err)
	}
	c2 := falso.NuevoConversador()
	c2.Responder = func(ctx context.Context, _ dominio.PedidoTurno) (dominio.RespuestaTurno, error) {
		<-ctx.Done()
		return dominio.RespuestaTurno{}, ctx.Err()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := c2.Turno(ctx, "k", dominio.PedidoTurno{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v", err)
	}
}
