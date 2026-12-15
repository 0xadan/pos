// RN-24: el validador de argumentos es estricto (T-PC5-10, tanda 2).
package dominio_test

import (
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/compras_ia/dominio"
)

var declPrueba = dominio.Declaracion{
	Nombre: "prueba", Descripcion: "x", Clase: dominio.ClaseLectura,
	Parametros: []dominio.Parametro{
		{Nombre: "desde", Tipo: dominio.TipoFecha, Obligatorio: true},
		{Nombre: "dias", Tipo: dominio.TipoEntero, Min: 1, Max: 31},
		{Nombre: "texto", Tipo: dominio.TipoTexto},
	},
}

// RN-24
func TestValidarArgumentos(t *testing.T) {
	buenos := []map[string]any{
		{"desde": "2026-12-01"},
		{"desde": "2026-02-28", "dias": int64(31), "texto": "aceite"},
		{"desde": "2026-12-01", "dias": int64(1), "texto": strings.Repeat("ñ", 100)},
	}
	for _, a := range buenos {
		if _, err := dominio.ValidarArgumentos(declPrueba, a); err != nil {
			t.Errorf("%v: %v", a, err)
		}
	}
	malos := map[string]map[string]any{
		"falta obligatorio":    {},
		"campo de más":         {"desde": "2026-12-01", "extra": int64(1)},
		"entero como texto":    {"desde": "2026-12-01", "dias": "7"},
		"decimal":              {"desde": "2026-12-01", "dias": 7.5},
		"bajo el mínimo":       {"desde": "2026-12-01", "dias": int64(0)},
		"sobre el máximo":      {"desde": "2026-12-01", "dias": int64(32)},
		"fecha mal formada":    {"desde": "01/12/2026"},
		"fecha imposible":      {"desde": "2026-02-30"},
		"fecha con hora":       {"desde": "2026-12-01T10:00:00Z"},
		"fecha como número":    {"desde": int64(20261201)},
		"texto como número":    {"desde": "2026-12-01", "texto": int64(5)},
		"texto de 101":         {"desde": "2026-12-01", "texto": strings.Repeat("a", 101)},
		"texto vacío":          {"desde": "2026-12-01", "texto": "   "},
		"texto con control":    {"desde": "2026-12-01", "texto": "a\x00b"},
		"nulo":                 {"desde": nil},
		"objeto anidado":       {"desde": "2026-12-01", "texto": map[string]any{"a": 1}},
		"nombre de campo raro": {"desde": "2026-12-01", "DESDE": "2026-12-01"},
	}
	for nombre, a := range malos {
		_, err := dominio.ValidarArgumentos(declPrueba, a)
		if !errors.Is(err, dominio.ErrArgumentosInvalidos) {
			t.Errorf("%s: err = %v; quiero ErrArgumentosInvalidos", nombre, err)
		}
	}
	got, err := dominio.ValidarArgumentos(declPrueba, map[string]any{"desde": "2026-12-01", "texto": "  aceite  "})
	if err != nil || got.Texto("texto") != "aceite" || got.Fecha("desde") != "2026-12-01" {
		t.Errorf("got = %+v, %v", got, err)
	}
	if _, ok := got.Entero("dias"); ok {
		t.Error("dias ausente no debería estar")
	}
}
