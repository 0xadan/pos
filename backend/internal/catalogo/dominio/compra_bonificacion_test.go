package dominio_test

import (
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-41, RN-08: con bonificación, el IVA y las percepciones se guardan en proporción a lo que se paga.
func TestDesgloseConBonificacion(t *testing.T) {
	iva, perc := dinero.Centavos(21_000), dinero.Centavos(3_000)
	i, p, err := dominio.DesgloseConBonificacion(124_000, 62_000, &iva, &perc)
	if err != nil || *i != 10_500 || *p != 1_500 {
		t.Fatalf("desglose = %v %v %v; quiero 10500 1500", i, p, err)
	}
	// Todo impuesto: nunca pasa el total que queda.
	todo := dinero.Centavos(100)
	i, p, err = dominio.DesgloseConBonificacion(100, 1, &todo, nil)
	if err != nil || *i != 1 || p != nil {
		t.Fatalf("desglose = %v %v %v; quiero 1 nil", i, p, err)
	}
	if i, p, err = dominio.DesgloseConBonificacion(100, 50, nil, nil); err != nil || i != nil || p != nil {
		t.Fatalf("sin desglose = %v %v %v", i, p, err)
	}
}
