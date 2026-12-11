// RF-54 RN-16 CP-28 @PC-3 HU-08 (T-PC3-05, tanda 1): rubros habilitados de un CUIT.
package dominio_test

import (
	"reflect"
	"testing"

	"pos/backend/internal/fiscal/dominio"
)

func TestHabilitaRubros_CP28(t *testing.T) {
	const almacen, fiambreria, verduleria = 1, 2, 3
	casos := []struct {
		nombre      string
		habilitados []int64
		ticket      []int64
		ok          bool
		faltan      []int64
	}{
		{"sin filas habilita todos (dec. 2)", nil, []int64{fiambreria, verduleria}, true, nil},
		{"CUIT A sin Fiambrería", []int64{almacen, verduleria}, []int64{almacen, fiambreria}, false, []int64{fiambreria}},
		{"cubre todo", []int64{almacen, fiambreria}, []int64{fiambreria}, true, nil},
		{"rubros repetidos faltan una vez", []int64{almacen}, []int64{fiambreria, fiambreria}, false, []int64{fiambreria}},
		{"rubro 0 (genérico, sin rubro) se ignora (dec. 3)", []int64{almacen}, []int64{0, almacen}, true, nil},
		{"ticket sin rubros", []int64{almacen}, nil, true, nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			ok, faltan := dominio.HabilitaRubros(c.habilitados, c.ticket)
			if ok != c.ok || !reflect.DeepEqual(faltan, c.faltan) {
				t.Fatalf("HabilitaRubros = (%v, %v); quiero (%v, %v)", ok, faltan, c.ok, c.faltan)
			}
		})
	}
}
