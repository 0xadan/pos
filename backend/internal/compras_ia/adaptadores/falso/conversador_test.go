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

// HU-23 @AND-1: «hoy» es un solo día, el del reloj que se le dé.
func TestConversadorFalso_Hoy(t *testing.T) {
	c := falso.NuevoConversador()
	c.Hoy = func() time.Time { return time.Date(2026, 12, 30, 23, 30, 0, 0, time.FixedZone("ART", -3*3600)) }
	r := turno(t, c, dueno("¿Cuánto se vendió hoy por medio de pago?"))
	if len(r.Llamadas) != 1 || r.Llamadas[0].Nombre != dominio.HerrVentasResumen {
		t.Fatalf("llamadas = %+v", r.Llamadas)
	}
	if a := r.Llamadas[0].Argumentos; a["desde"] != "2026-12-30" || a["hasta"] != "2026-12-30" {
		t.Errorf("argumentos = %v; quiero solo el 30/12", a)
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

// RF-83: «cargala» pide la función de borrador sin argumentos; «subí/bajá» sigue sin llamar nada.
func TestConversadorFalso_Cargala(t *testing.T) {
	c := falso.NuevoConversador()
	for _, p := range []string{"Cargala", "cargala", "Carga la boleta", "cargá la boleta"} {
		r := turno(t, c, dueno(p))
		if len(r.Llamadas) != 1 || r.Llamadas[0].Nombre != dominio.FuncCargarBoleta || len(r.Llamadas[0].Argumentos) != 0 {
			t.Errorf("%q: %+v; quiero cargar_boleta sin argumentos", p, r)
		}
	}
	for _, p := range []string{"subí 10% el aceite", "bajá el precio"} {
		if r := turno(t, c, dueno(p)); len(r.Llamadas) != 0 {
			t.Errorf("%q: llamó funciones: %+v", p, r.Llamadas)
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

// RF-82, T-PC5-10 tanda 0: con un resultado, el falso arma una frase legible, sin JSON ni Markdown.
func TestFalso_FraseLegible(t *testing.T) {
	c := falso.NuevoConversador()
	json := `{"desde":"2026-12-10","hasta":"2026-12-16","productos":[` +
		`{"producto":"Coca-Cola 2,25 L","cantidad":"48 u.","monto":"$72.000","monto_centavos":7200000},` +
		`{"producto":"Yerba 1 kg","cantidad":"30 u.","monto":"$45.000","monto_centavos":4500000}]}`
	r := turno(t, c, dueno("lo más vendido"), dominio.Entrada{Tipo: dominio.EntradaResultado, CallID: "x", Nombre: dominio.HerrProductosMasVendidos, JSON: []byte(json)})
	for _, no := range []string{"{", `"`, "Esto encontré", "*", "centavos"} {
		if strings.Contains(r.Texto, no) {
			t.Errorf("la frase %q contiene %q", r.Texto, no)
		}
	}
	for _, si := range []string{"10/12", "16/12", "1. Coca-Cola 2,25 L, 48 u., $72.000", "2. Yerba 1 kg, 30 u., $45.000"} {
		if !strings.Contains(r.Texto, si) {
			t.Errorf("la frase %q no contiene %q", r.Texto, si)
		}
	}
}

func TestFalso_SinResultadoLegible(t *testing.T) {
	c := falso.NuevoConversador()
	r := turno(t, c, dueno("rentabilidad"), dominio.Entrada{Tipo: dominio.EntradaResultado, CallID: "x", Nombre: dominio.HerrRentabilidad, JSON: []byte(`{"filas":[{"a":1},{"a":2}]}`)})
	if r.Texto != "Encontré 2 resultados. Mirá los datos que usé." {
		t.Errorf("texto = %q", r.Texto)
	}
	r = turno(t, falso.NuevoConversador(), dueno("rentabilidad"), dominio.Entrada{Tipo: dominio.EntradaResultado, CallID: "x", Nombre: dominio.HerrRentabilidad, JSON: []byte(`no es json`)})
	if r.Texto != "Listo. Mirá los datos que usé." {
		t.Errorf("texto = %q", r.Texto)
	}
}
