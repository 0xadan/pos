package dominio_test

import (
	"testing"

	"pos/backend/internal/catalogo/dominio"
)

// RF-87: errores permitidos según el largo y los números.
func TestErroresPermitidos_RF87(t *testing.T) {
	casos := map[string]int{"az": 0, "sal": 0, "yerba": 1, "azucar": 1, "lavandi": 1, "lavandina": 2, "coca2": 0, "2,25": 0, "": 0}
	for p, want := range casos {
		if got := dominio.ErroresPermitidos(p); got != want {
			t.Errorf("ErroresPermitidos(%q) = %d, quiero %d", p, got, want)
		}
	}
}

// RF-87: letra de más, de menos, cambiada o dos letras invertidas.
func TestDistanciaTipeo_RF87(t *testing.T) {
	casos := []struct {
		a, b string
		max  int
		ok   bool
	}{
		{"yerva", "yerba", 1, true},
		{"yera", "yerba", 1, true},
		{"yerbaa", "yerba", 1, true},
		{"yreba", "yerba", 1, true}, // dos letras invertidas = 1 error
		{"yrbea", "yerba", 1, false},
		{"yrbea", "yerba", 2, true},
		{"fideo", "fideos", 1, true},
		{"abc", "xyz", 1, false},
		{"corto", "muchisimolargo", 2, false},
	}
	for _, c := range casos {
		if _, ok := dominio.DistanciaTipeo(c.a, c.b, c.max); ok != c.ok {
			t.Errorf("DistanciaTipeo(%q,%q,%d) ok=%v, quiero %v", c.a, c.b, c.max, ok, c.ok)
		}
	}
}

func buscable(nombre string, marca *string, cat int64) dominio.ProductoBuscable {
	return dominio.NuevoProductoBuscable(nombre, marca, cat)
}

// CP-64: exacta antes que prefijo, prefijo antes que contenida, tipeo al final.
func TestCoincidenciaNombrePorPalabras_CP64(t *testing.T) {
	p := buscable("Coca Cola 2,25 L", nil, 1)
	casos := []struct {
		texto string
		want  dominio.Coincidencia
		ok    bool
	}{
		{"coca", dominio.CoincidenciaNombreExacta, true},
		{"coca cola", dominio.CoincidenciaNombreExacta, true},
		{"coca 2", dominio.CoincidenciaNombrePrefijo, true},
		{"oca", dominio.CoincidenciaNombreContenida, true},
		{"coka", dominio.CoincidenciaNombreTolerante, true},
		{"coca 3", 0, false},
		{"az", 0, false},
	}
	for _, c := range casos {
		got, ok := dominio.CoincidenciaNombrePorPalabras(dominio.Palabras(c.texto), p, true, dominio.Sinonimos{})
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("%q: got %v,%v quiero %v,%v", c.texto, got, ok, c.want, c.ok)
		}
	}
	// Palabras cortas no toleran errores: «az» no trae «Azúcar» por tipeo.
	if _, ok := dominio.CoincidenciaNombrePorPalabras([]string{"sl"}, buscable("Sal fina", nil, 1), true, dominio.Sinonimos{}); ok {
		t.Error("«sl» no admite errores")
	}
	// Con la búsqueda tolerante apagada vuelve RF-01: sin errores y un solo grupo.
	if _, ok := dominio.CoincidenciaNombrePorPalabras([]string{"coka"}, p, false, dominio.Sinonimos{}); ok {
		t.Error("apagada no admite errores")
	}
	if got, ok := dominio.CoincidenciaNombrePorPalabras([]string{"coca"}, p, false, dominio.Sinonimos{}); !ok || got != dominio.CoincidenciaNombre {
		t.Errorf("apagada: got %v,%v", got, ok)
	}
}

// CP-65: sinónimos de palabra (en los dos sentidos ya expandidos) y de categoría.
func TestCoincidenciaNombrePorPalabras_Sinonimos_CP65(t *testing.T) {
	sin := dominio.Sinonimos{
		Palabras:   map[string][]string{"cloro": {"lavandina"}, "lavandina": {"cloro"}, "unidireccional": {"x"}},
		Categorias: map[string][]int64{"fiambre": {7}},
	}
	lav := buscable("Lavandina Ayudín 1 L", nil, 3)
	if got, ok := dominio.CoincidenciaNombrePorPalabras([]string{"cloro"}, lav, true, sin); !ok || got != dominio.CoincidenciaNombreTolerante {
		t.Errorf("cloro → lavandina: %v %v", got, ok)
	}
	clo := buscable("Cloro gel", nil, 3)
	if _, ok := dominio.CoincidenciaNombrePorPalabras([]string{"lavandina"}, clo, true, sin); !ok {
		t.Error("lavandina → cloro")
	}
	jam := buscable("Jamón cocido", nil, 7)
	if got, ok := dominio.CoincidenciaNombrePorPalabras([]string{"fiambre"}, jam, true, sin); !ok || got != dominio.CoincidenciaNombreTolerante {
		t.Errorf("fiambre → categoría: %v %v", got, ok)
	}
	if _, ok := dominio.CoincidenciaNombrePorPalabras([]string{"fiambre"}, buscable("Jamón", nil, 8), true, sin); ok {
		t.Error("otra categoría no entra")
	}
	// Sinónimo de un solo sentido: la inversa no se aplica.
	if _, ok := dominio.CoincidenciaNombrePorPalabras([]string{"x"}, buscable("Unidireccional", nil, 1), true, sin); ok {
		t.Error("el sentido inverso no está cargado")
	}
	// Apagada la tolerancia, los sinónimos no valen.
	if _, ok := dominio.CoincidenciaNombrePorPalabras([]string{"cloro"}, lav, false, sin); ok {
		t.Error("tolerante apagado ignora sinónimos")
	}
}

// RF-87: dentro de cada grupo, primero los más vendidos; después nombre e id.
func TestOrdenarYRecortar_MasVendidos_CP64(t *testing.T) {
	cs := []dominio.Candidato{
		{ProductoID: 1, Nombre: "Coca Cola 1,5 L", Coincidencia: dominio.CoincidenciaNombreExacta, Vendidos: 5},
		{ProductoID: 2, Nombre: "Coca Cola 2,25 L", Coincidencia: dominio.CoincidenciaNombreExacta, Vendidos: 30},
		{ProductoID: 3, Nombre: "Coca Zero", Coincidencia: dominio.CoincidenciaNombreTolerante, Vendidos: 99},
		{ProductoID: 4, Nombre: "Aaa", Coincidencia: dominio.CoincidenciaNombreExacta, Vendidos: 5},
	}
	sal, _ := dominio.OrdenarYRecortar(cs, 10)
	var ids []int64
	for _, c := range sal {
		ids = append(ids, c.ProductoID)
	}
	want := []int64{2, 4, 1, 3}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("orden %v, quiero %v", ids, want)
		}
	}
}
