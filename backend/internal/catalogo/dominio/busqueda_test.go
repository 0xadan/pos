// Búsqueda por texto de la caja (A, M, B), parte pura del dominio del
// catálogo: normalización sin mayúsculas ni acentos (ñ → n, tabla de runas
// propia), palabras en cualquier orden y posición, y orden de resultados
// (código exacto, prefijo de código, alfabético, id) con tope de 50 y
// «hay más». RF-01, RF-27, RNF-01, RNF-12. Plan T-PC1-13 ("Plan de pruebas",
// "Reglas"; huecos 4, 6 y 7 del análisis). T-PC1-13.
//
// Contrato que asumen estas pruebas (backend/internal/catalogo/dominio/busqueda.go):
//
//	type TipoBusqueda string
//	const (
//		BusquedaArticulo   TipoBusqueda = "articulo"   // A: nombre, marca, referencia o CODIGO_BARRA
//		BusquedaNombre     TipoBusqueda = "nombre"     // M: nombre y marca
//		BusquedaReferencia TipoBusqueda = "referencia" // B: referencia (exacta o prefijo)
//	)
//	func (t TipoBusqueda) Valido() bool
//	const TopeBusqueda = 50        // filas por respuesta (la 51 solo prende HayMas)
//	const MaxTextoBusqueda = 100   // runas, después de recortar espacios
//
//	// NormalizarTexto: minúsculas, sin acentos ni diéresis (á é í ó ú ü → a e i o u u,
//	// también en mayúscula), ñ/Ñ → n, recorta los extremos y junta los espacios
//	// internos en uno. El resto (dígitos, guiones, puntos) queda igual.
//	func NormalizarTexto(s string) string
//	// Palabras: las palabras normalizadas, separadas por espacios; nunca vacías.
//	func Palabras(texto string) []string
//	// CoincideTodas: cada palabra aparece (como subcadena, en cualquier orden y
//	// posición) en el texto ya normalizado. Sin palabras, false.
//	func CoincideTodas(palabras []string, normalizado string) bool
//
//	type Coincidencia int
//	const (
//		CoincidenciaCodigoExacto  Coincidencia = iota // referencia o CODIGO_BARRA igual al texto
//		CoincidenciaCodigoPrefijo                     // referencia o CODIGO_BARRA que empieza con el texto
//		CoincidenciaNombre                            // por palabras en nombre y marca
//	)
//	type Candidato struct {
//		ProductoID   int64
//		Nombre       string // tal cual (con acentos); se ordena por NormalizarTexto(Nombre)
//		Coincidencia Coincidencia
//	}
//	// OrdenarYRecortar: un candidato por producto (queda la mejor coincidencia),
//	// orden por Coincidencia, después NormalizarTexto(Nombre), después ProductoID;
//	// devuelve hasta tope y hayMas = había más de tope productos.
//	func OrdenarYRecortar(cs []Candidato, tope int) (salida []Candidato, hayMas bool)
package dominio_test

import (
	"slices"
	"strconv"
	"testing"

	"pos/backend/internal/catalogo/dominio"
)

// RF-01 (hueco 4): sin mayúsculas ni acentos; ñ → n; espacios juntados.
func TestNormalizarTexto(t *testing.T) {
	casos := []struct{ entrada, quiero string }{
		{"Yerba", "yerba"},
		{"YERBA MATE", "yerba mate"},
		{"Jamón cocido", "jamon cocido"},
		{"JAMÓN", "jamon"},
		{"Azúcar Ledesma", "azucar ledesma"},
		{"Café", "cafe"},
		{"Pingüino", "pinguino"},
		{"PINGÜINO", "pinguino"},
		{"Mañanita", "mananita"},
		{"ÑANDÚ", "nandu"},
		{"áéíóú ÁÉÍÓÚ", "aeiou aeiou"},
		{"  Yerba   Mate  ", "yerba mate"},
		{"Yerba\tMate", "yerba mate"},
		{"Coca-Cola 2.25L", "coca-cola 2.25l"},
		{"7790895000997", "7790895000997"},
		{"", ""},
		{"   ", ""},
	}
	for _, c := range casos {
		if got := dominio.NormalizarTexto(c.entrada); got != c.quiero {
			t.Errorf("NormalizarTexto(%q) = %q; quiero %q", c.entrada, got, c.quiero)
		}
	}
}

// RF-01 (hueco 4): las palabras salen normalizadas y sin vacías.
func TestPalabras(t *testing.T) {
	casos := []struct {
		entrada string
		quiero  []string
	}{
		{"yerba", []string{"yerba"}},
		{"  Mate   YERBA ", []string{"mate", "yerba"}},
		{"Jamón cocido", []string{"jamon", "cocido"}},
		{"", nil},
		{"   ", nil},
	}
	for _, c := range casos {
		got := dominio.Palabras(c.entrada)
		if len(got) != len(c.quiero) || (len(got) > 0 && !slices.Equal(got, c.quiero)) {
			t.Errorf("Palabras(%q) = %q; quiero %q", c.entrada, got, c.quiero)
		}
	}
}

// RF-01 (hueco 4): todas las palabras, en cualquier orden y posición
// (subcadena, también pegada a otra palabra: "CbseYerba").
func TestCoincide_TodasLasPalabras(t *testing.T) {
	nombre := dominio.NormalizarTexto("Playadito Yerba Mate 1kg")
	casos := []struct {
		nombre   string
		buscado  string
		normal   string
		coincide bool
	}{
		{"una palabra", "yerba", nombre, true},
		{"mayúsculas", "YERBA", nombre, true},
		{"orden inverso", "mate yerba", nombre, true},
		{"tres palabras desordenadas", "1kg playadito mate", nombre, true},
		{"parte de palabra", "yerb adito", nombre, true},
		{"una palabra que no está", "yerba suave", nombre, false},
		{"pegada a otra palabra", "yerba", dominio.NormalizarTexto("CbseYerba Mate H/Serranas 500g"), true},
		{"acento buscado sin acento", "jamon", dominio.NormalizarTexto("Jamón cocido"), true},
		{"acento buscado con acento", "jamón", dominio.NormalizarTexto("Jamon crudo"), true},
		{"ñ buscada como n", "mananita", dominio.NormalizarTexto("Mañanita Yerba Mate 500g"), true},
		{"ñ buscada con ñ", "mañanita", dominio.NormalizarTexto("Mañanita Yerba Mate 500g"), true},
		{"sin palabras", "", nombre, false},
		{"solo espacios", "   ", nombre, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := dominio.CoincideTodas(dominio.Palabras(c.buscado), c.normal); got != c.coincide {
				t.Errorf("CoincideTodas(%q, %q) = %v; quiero %v", c.buscado, c.normal, got, c.coincide)
			}
		})
	}
}

// RF-01: los tres tipos de búsqueda y el tope.
func TestTipoBusqueda_ValidoYConstantes(t *testing.T) {
	for _, tp := range []dominio.TipoBusqueda{dominio.BusquedaArticulo, dominio.BusquedaNombre, dominio.BusquedaReferencia} {
		if !tp.Valido() {
			t.Errorf("%q no es válido", tp)
		}
	}
	if string(dominio.BusquedaArticulo) != "articulo" || string(dominio.BusquedaNombre) != "nombre" ||
		string(dominio.BusquedaReferencia) != "referencia" {
		t.Errorf("valores = %q %q %q", dominio.BusquedaArticulo, dominio.BusquedaNombre, dominio.BusquedaReferencia)
	}
	for _, malo := range []dominio.TipoBusqueda{"", "ARTICULO", "codigo", "stock"} {
		if malo.Valido() {
			t.Errorf("%q es válido; no debía", malo)
		}
	}
	if dominio.TopeBusqueda != 50 || dominio.MaxTextoBusqueda != 100 {
		t.Errorf("TopeBusqueda=%d MaxTextoBusqueda=%d; quiero 50 y 100", dominio.TopeBusqueda, dominio.MaxTextoBusqueda)
	}
}

func ids(cs []dominio.Candidato) []int64 {
	out := make([]int64, 0, len(cs))
	for _, c := range cs {
		out = append(out, c.ProductoID)
	}
	return out
}

// RF-01 (huecos 6 y 7): código exacto, prefijo de código, alfabético sin
// acentos, id; un producto una sola vez con su mejor coincidencia.
func TestOrdenYTope_Orden(t *testing.T) {
	cs := []dominio.Candidato{
		{ProductoID: 9, Nombre: "Yerba Rosamonte 500 g", Coincidencia: dominio.CoincidenciaNombre},
		{ProductoID: 3, Nombre: "Yerba Playadito 1 kg", Coincidencia: dominio.CoincidenciaNombre},
		{ProductoID: 7, Nombre: "Ñandú Yerba", Coincidencia: dominio.CoincidenciaNombre},
		{ProductoID: 5, Nombre: "Yerba Mañanita 500 g", Coincidencia: dominio.CoincidenciaNombre},
		{ProductoID: 4, Nombre: "Alfajor", Coincidencia: dominio.CoincidenciaCodigoPrefijo},
		{ProductoID: 8, Nombre: "Zapallo", Coincidencia: dominio.CoincidenciaCodigoExacto},
		{ProductoID: 2, Nombre: "Yerba Playadito 1 kg", Coincidencia: dominio.CoincidenciaNombre},
		// El 3 aparece también por prefijo de código: queda una vez, como prefijo.
		{ProductoID: 3, Nombre: "Yerba Playadito 1 kg", Coincidencia: dominio.CoincidenciaCodigoPrefijo},
	}
	got, hayMas := dominio.OrdenarYRecortar(cs, dominio.TopeBusqueda)
	// exacto (8); prefijos alfabéticos (4 Alfajor, 3 Yerba Playadito); nombres:
	// "nandu yerba", "yerba mananita", "yerba playadito" (id 2), "yerba rosamonte".
	quiero := []int64{8, 4, 3, 7, 5, 2, 9}
	if !slices.Equal(ids(got), quiero) || hayMas {
		t.Errorf("orden = %v hayMas=%v; quiero %v false", ids(got), hayMas, quiero)
	}
	for _, c := range got {
		if c.ProductoID == 3 && c.Coincidencia != dominio.CoincidenciaCodigoPrefijo {
			t.Errorf("producto 3 quedó con coincidencia %d; quiero la mejor (prefijo)", c.Coincidencia)
		}
	}
	if got, _ := dominio.OrdenarYRecortar(nil, dominio.TopeBusqueda); len(got) != 0 {
		t.Errorf("sin candidatos = %v; quiero vacío", got)
	}
}

// RF-01 (hueco 7), RNF-01: tope 50; con 51 productos hay más; 50 justos no.
func TestOrdenYTope_HayMas(t *testing.T) {
	armar := func(n int) []dominio.Candidato {
		cs := make([]dominio.Candidato, 0, n)
		for i := n; i >= 1; i-- {
			cs = append(cs, dominio.Candidato{
				ProductoID:   int64(i),
				Nombre:       "Yerba " + strconv.Itoa(1000+i),
				Coincidencia: dominio.CoincidenciaNombre,
			})
		}
		return cs
	}
	casos := []struct {
		n       int
		filas   int
		hayMas  bool
		primero int64
		ultimo  int64
	}{
		{49, 49, false, 1, 49},
		{50, 50, false, 1, 50},
		{51, 50, true, 1, 50},
		{120, 50, true, 1, 50},
	}
	for _, c := range casos {
		got, hayMas := dominio.OrdenarYRecortar(armar(c.n), dominio.TopeBusqueda)
		if len(got) != c.filas || hayMas != c.hayMas {
			t.Errorf("%d candidatos: %d filas hayMas=%v; quiero %d %v", c.n, len(got), hayMas, c.filas, c.hayMas)
			continue
		}
		if got[0].ProductoID != c.primero || got[len(got)-1].ProductoID != c.ultimo {
			t.Errorf("%d candidatos: primero %d último %d; quiero %d y %d", c.n, got[0].ProductoID, got[len(got)-1].ProductoID, c.primero, c.ultimo)
		}
	}
	// 51 candidatos de solo 50 productos (uno repetido): no hay más.
	cs := append(armar(50), dominio.Candidato{ProductoID: 7, Nombre: "Yerba 1007", Coincidencia: dominio.CoincidenciaCodigoExacto})
	got, hayMas := dominio.OrdenarYRecortar(cs, dominio.TopeBusqueda)
	if len(got) != 50 || hayMas || got[0].ProductoID != 7 {
		t.Errorf("50 productos con uno repetido: %d filas hayMas=%v primeros=%v; quiero 50 false y el 7 primero", len(got), hayMas, ids(got[:min(len(got), 3)]))
	}
}
