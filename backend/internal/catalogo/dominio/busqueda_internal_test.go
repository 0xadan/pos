package dominio

import (
	"strings"
	"testing"
)

// RF-01 RNF-01 (revisión F4 ronda 1, punto 3): sinAcento solo produce letras
// de LetrasConVariante, que el prefiltro SQL trata como comodín. Si alguien
// agrega una runa que da otra letra, el prefiltro podría perder filas.
func TestSinAcento_SoloLetrasConVariante(t *testing.T) {
	for desde, hacia := range sinAcento {
		if !strings.ContainsRune(LetrasConVariante, hacia) {
			t.Errorf("sinAcento[%q] = %q; tiene que ser una de %q", desde, hacia, LetrasConVariante)
		}
		if desde < 0x80 {
			t.Errorf("sinAcento tiene la runa ASCII %q; solo van no ASCII", desde)
		}
	}
}

// RNF-01 (revisión F4 ronda 1, punto 1): OrdenarYRecortar usa Normal si viene
// y da el mismo orden que calculándolo.
func TestOrdenarYRecortar_UsaNormal(t *testing.T) {
	sin := []Candidato{
		{ProductoID: 1, Nombre: "Yerba", Coincidencia: CoincidenciaNombre},
		{ProductoID: 2, Nombre: "Ñandú", Coincidencia: CoincidenciaNombre},
	}
	con := []Candidato{
		{ProductoID: 1, Nombre: "Yerba", Coincidencia: CoincidenciaNombre, Normal: "yerba"},
		{ProductoID: 2, Nombre: "Ñandú", Coincidencia: CoincidenciaNombre, Normal: "nandu"},
	}
	a, _ := OrdenarYRecortar(sin, TopeBusqueda)
	b, _ := OrdenarYRecortar(con, TopeBusqueda)
	if a[0].ProductoID != 2 || b[0].ProductoID != 2 {
		t.Errorf("orden sin Normal %v, con Normal %v; quiero el 2 primero", a, b)
	}
	// Normal manda: con otro valor, cambia el orden.
	c, _ := OrdenarYRecortar([]Candidato{
		{ProductoID: 1, Nombre: "Yerba", Coincidencia: CoincidenciaNombre, Normal: "a"},
		{ProductoID: 2, Nombre: "Ñandú", Coincidencia: CoincidenciaNombre, Normal: "z"},
	}, TopeBusqueda)
	if c[0].ProductoID != 1 {
		t.Errorf("con Normal forzado = %v; quiero el 1 primero", c)
	}
}
