// RF-83 RN-24 CP-53: lista de enteros en los argumentos y clase BORRADOR del
// catálogo del asistente (T-PC6-09, tanda 1).
//
// Contrato nuevo para dominio:
//
//	const TipoListaEnteros TipoParametro = "LISTA_ENTEROS"
//	const ClaseBorrador ClaseHerramienta = "BORRADOR"
//	func (a Argumentos) ListaEnteros(n string) []int64
//
// En un Parametro de TipoListaEnteros, Min y Max son la cantidad de elementos
// permitida (ambos inclusive); cada elemento tiene que ser un int64 > 0 y no
// puede repetirse. El modelo manda []any con int64 (el conversador decodifica
// con UseNumber); un decimal o un texto es inválido.
package dominio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/compras_ia/dominio"
)

var declLista = dominio.Declaracion{
	Nombre: "encolar_etiquetas", Descripcion: "x", Clase: dominio.ClaseBorrador,
	Parametros: []dominio.Parametro{
		{Nombre: "producto_ids", Tipo: dominio.TipoListaEnteros, Obligatorio: true, Min: 1, Max: 20},
	},
}

func ids(n int) []any {
	out := make([]any, n)
	for i := range out {
		out[i] = int64(i + 1)
	}
	return out
}

// RF-83 RN-24
func TestValidarArgumentos_ListaEnteros(t *testing.T) {
	buenos := map[string][]any{
		"un elemento":      {int64(7)},
		"tres":             {int64(3), int64(1), int64(2)},
		"veinte (el tope)": ids(20),
		"id grande":        {int64(9007199254740993)},
	}
	for nombre, lista := range buenos {
		got, err := dominio.ValidarArgumentos(declLista, map[string]any{"producto_ids": lista})
		if err != nil {
			t.Errorf("%s: %v", nombre, err)
			continue
		}
		l := got.ListaEnteros("producto_ids")
		if len(l) != len(lista) {
			t.Errorf("%s: ListaEnteros = %v; quiero %d elementos", nombre, l, len(lista))
			continue
		}
		for i := range l { // mismo orden que mandó el modelo
			if l[i] != lista[i].(int64) {
				t.Errorf("%s: elemento %d = %d; quiero %d", nombre, i, l[i], lista[i])
			}
		}
	}
	malos := map[string]map[string]any{
		"falta (obligatoria)": {},
		"vacía":               {"producto_ids": []any{}},
		"veintiuno":           {"producto_ids": ids(21)},
		"repetidos":           {"producto_ids": []any{int64(4), int64(5), int64(4)}},
		"cero":                {"producto_ids": []any{int64(0)}},
		"negativo":            {"producto_ids": []any{int64(3), int64(-1)}},
		"decimal":             {"producto_ids": []any{int64(1), 2.5}},
		"decimal entero":      {"producto_ids": []any{float64(2)}},
		"texto":               {"producto_ids": []any{"7"}},
		"nulo adentro":        {"producto_ids": []any{nil}},
		"no es lista":         {"producto_ids": int64(7)},
		"texto suelto":        {"producto_ids": "1,2,3"},
		"nulo":                {"producto_ids": nil},
		"lista de listas":     {"producto_ids": []any{[]any{int64(1)}}},
		"campo de más":        {"producto_ids": []any{int64(1)}, "extra": int64(1)},
	}
	for nombre, crudo := range malos {
		_, err := dominio.ValidarArgumentos(declLista, crudo)
		if !errors.Is(err, dominio.ErrArgumentosInvalidos) {
			t.Errorf("%s: err = %v; quiero ErrArgumentosInvalidos", nombre, err)
		}
	}
}

// RN-24: una lista opcional ausente no molesta; la ausente devuelve nil.
func TestValidarArgumentos_ListaEnterosOpcional(t *testing.T) {
	d := declLista
	d.Parametros = []dominio.Parametro{{Nombre: "ids", Tipo: dominio.TipoListaEnteros, Min: 1, Max: 5}}
	got, err := dominio.ValidarArgumentos(d, map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	if l := got.ListaEnteros("ids"); l != nil {
		t.Errorf("ListaEnteros de una ausente = %v; quiero nil", l)
	}
}
