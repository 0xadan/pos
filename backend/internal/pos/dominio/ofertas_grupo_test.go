package dominio_test

import (
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

const (
	ofComun = int64(501)
	ofZero  = int64(502)
	ofLight = int64(503)
)

// ofGrupo2x son «2 x $3.500» para un grupo de tres sabores a $2.000.
func ofGrupo2x(id int64, mezcla bool) dominio.OfertaTicket {
	return dominio.OfertaTicket{ID: id, Titulo: "2 gaseosas", Tipo: dominio.OfertaCantidad, Vigente: true, Mezcla: mezcla,
		PrecioCentavos: 350_000, CantidadMinima: 2, Items: []dominio.ItemOfertaTicket{
			ofItem(ofComun, dominio.RolItem, 1000, 200_000), ofItem(ofZero, dominio.RolItem, 1000, 200_000), ofItem(ofLight, dominio.RolItem, 1000, 200_000)}}
}

// RF-14, RF-93, RN-18 (propuesta 0144): por cantidad, los sabores del grupo se suman entre sí.
func TestAplicarOfertas_GrupoMezclaSabores(t *testing.T) {
	id := int64(9)
	casos := []struct {
		nombre string
		lineas [][2]int64 // producto y unidades
		total  int64
	}{
		{"una sola: precio normal", [][2]int64{{ofComun, 1}}, 200_000},
		{"una de cada una", [][2]int64{{ofComun, 1}, {ofZero, 1}}, 350_000},
		{"tres sabores: un juego y una suelta", [][2]int64{{ofComun, 1}, {ofZero, 1}, {ofLight, 1}}, 550_000},
		{"tres y una: dos juegos", [][2]int64{{ofComun, 3}, {ofZero, 1}}, 700_000},
		{"todas iguales", [][2]int64{{ofLight, 2}}, 350_000},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var puestas, libres []dominio.ItemVenta
			for i, l := range c.lineas {
				puestas = append(puestas, ofLinea(int64(i+1), l[0], &id, l[1], 200_000))
				libres = append(libres, ofLinea(int64(i+1), l[0], nil, l[1], 200_000))
			}
			v := ofVenta(t, puestas...)
			if _, err := v.AplicarOfertas([]dominio.OfertaTicket{ofGrupo2x(id, true)}, ofAhora); err != nil {
				t.Fatal(err)
			}
			if int64(v.TotalFinalCentavos) != c.total {
				t.Errorf("total %d; quiero %d", v.TotalFinalCentavos, c.total)
			}
			cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{ofGrupo2x(id, true)}, ofAhora)
			ofSinCambios(t, cambios, err)
			// Pisándose con otra que no conviene da lo mismo: decide el reparto entre las dos.
			v = ofVenta(t, libres...)
			otra := ofPrecio(3, ofComun, 199_999)
			if _, err := v.AplicarOfertas([]dominio.OfertaTicket{ofGrupo2x(id, true), otra}, ofAhora); err != nil {
				t.Fatal(err)
			}
			if d := int64(v.TotalFinalCentavos); d > c.total || c.total-d > 1 {
				t.Errorf("pisándose: total %d; quiero %d o un centavo menos", d, c.total)
			}
		})
	}
}

// Sin grupo, dos productos en una por cantidad no se suman.
func TestAplicarOfertas_SinGrupoNoMezcla(t *testing.T) {
	id := int64(9)
	v := ofVenta(t, ofLinea(1, ofComun, &id, 1, 200_000), ofLinea(2, ofZero, &id, 1, 200_000))
	if _, err := v.AplicarOfertas([]dominio.OfertaTicket{ofGrupo2x(id, false)}, ofAhora); err != nil {
		t.Fatal(err)
	}
	if v.TotalFinalCentavos != dinero.Centavos(400_000) {
		t.Errorf("total %d; quiero 400000", v.TotalFinalCentavos)
	}
}
