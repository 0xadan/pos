// RN-24: el catálogo del asistente es cerrado y solo de lectura (T-PC5-10, tanda 2).
package dominio_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/compras_ia/dominio"
)

type herrFalsa struct{ d dominio.Declaracion }

func (h herrFalsa) Declaracion() dominio.Declaracion { return h.d }
func (h herrFalsa) Ejecutar(context.Context, dominio.Argumentos) (dominio.Resultado, error) {
	return dominio.Resultado{}, nil
}

func hf(nombre string, clase dominio.ClaseHerramienta) herrFalsa {
	return herrFalsa{dominio.Declaracion{Nombre: nombre, Descripcion: "d", Clase: clase}}
}

// RN-24
func TestCatalogoAsistente(t *testing.T) {
	c, err := dominio.NuevoCatalogoAsistente(hf("ventas_resumen", dominio.ClaseLectura), hf("buscar_producto", dominio.ClaseLectura))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := c.Buscar("ventas_resumen"); !ok {
		t.Error("falta ventas_resumen")
	}
	for _, n := range []string{"cambiar_precio", "", "VENTAS_RESUMEN", "ventas_resumen ", strings.Repeat("a", 65)} {
		if _, ok := c.Buscar(n); ok {
			t.Errorf("Buscar(%q) encontró algo fuera del catálogo", n)
		}
	}
	if ds := c.Declaraciones(); len(ds) != 2 || ds[0].Nombre != "ventas_resumen" {
		t.Errorf("Declaraciones = %+v", ds)
	}

	malos := map[string][]dominio.Herramienta{
		"clase escritura": {hf("cambiar_precio", dominio.ClaseHerramienta("ESCRITURA"))},
		"clase vacía":     {hf("x", "")},
		"repetida":        {hf("x", dominio.ClaseLectura), hf("x", dominio.ClaseLectura)},
		"nombre largo":    {hf(strings.Repeat("a", 65), dominio.ClaseLectura)},
		"nombre raro":     {hf("Cambiar Precio", dominio.ClaseLectura)},
		"vacío":           {hf("", dominio.ClaseLectura)},
		"nula":            {nil},
	}
	for nombre, hs := range malos {
		if _, err := dominio.NuevoCatalogoAsistente(hs...); err == nil {
			t.Errorf("%s: se aceptó", nombre)
		}
	}
	if _, err := dominio.NuevoCatalogoAsistente(); !errors.Is(err, dominio.ErrCatalogoVacio) {
		t.Errorf("vacío: %v", err)
	}
}

// RN-24: topes del bucle.
func TestAsistente_Topes(t *testing.T) {
	if dominio.MaxPasos != 6 || dominio.Plazo.Seconds() != 90 {
		t.Errorf("MaxPasos=%d Plazo=%v; quiero 6 y 90 s", dominio.MaxPasos, dominio.Plazo)
	}
}
