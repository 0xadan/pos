// Catálogo fijo de acciones de teclado de la caja: RF-27 (atajos compatibles
// con StarPOS, mapa configurable), documento maestro sección 5 (tabla
// completa, eliminadas N/L/F9/F4/F12/I, reservada K, teclas fijas del campo
// de código), RF-63 (Alt+1…Alt+5 del panel de genéricos), RF-67 (billetes
// rápidos F5…F8 y J en el cobro) y RNF-16 (teclas bloqueadas del navegador).
// El vector testdata/teclado/catalogo.json lo comparten Go y Vitest.
// Plan T-PC1-11, "Plan de pruebas" (Go). T-PC1-11.
//
// Contrato que asumen estas pruebas (backend/internal/shared/atajos):
//
//	type Modo string
//	const (
//		ModoEscaneo  Modo = "escaneo"
//		ModoBusqueda Modo = "busqueda"
//		ModoCobro    Modo = "cobro"
//		ModoGlobal   Modo = "global"   // vale en todos los modos (choca con todos)
//	)
//	type Accion struct {
//		ID          string // "retiro", "buscar_articulo", "panel_pestana_1"…
//		Modo        Modo
//		Descripcion string // texto de la ayuda H (sección 5)
//		Etapa       string // "PC-1", "PC-3"…: etapa en la que la tecla existe
//		Tecla       string // tecla por defecto: "R", "F3", "Alt+W", "Espacio", "Supr", "↑"…
//	}
//	func Catalogo() []Accion      // en el orden del vector (copia: modificarla no cambia el catálogo)
//	func Fijas() []string         // 0–9, "*", ",", ".", "Enter", "Esc": no se reasignan
//	func Eliminadas() []string    // N, L, F9, F4, F12, I (sección 5)
//	func Reservadas() []string    // K
//	func Bloqueadas() []string    // atajos del navegador (RNF-16): incluye "F12" y "Ctrl+R"
package atajos_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"pos/backend/internal/shared/atajos"
)

// vectorAccion es una fila de testdata/teclado/catalogo.json.
type vectorAccion struct {
	Accion      string `json:"accion"`
	Tecla       string `json:"tecla"`
	Modo        string `json:"modo"`
	Descripcion string `json:"descripcion"`
	Etapa       string `json:"etapa"`
	Tema        string `json:"tema"`
	Corto       string `json:"corto"`
}

type vectorCatalogo struct {
	Comentario string         `json:"_comentario"`
	Acciones   []vectorAccion `json:"acciones"`
	Fijas      []string       `json:"fijas"`
	Eliminadas []string       `json:"eliminadas"`
	Reservadas []string       `json:"reservadas"`
}

// leerVector lee el vector compartido con el frontend.
func leerVector(t *testing.T) vectorCatalogo {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "testdata", "teclado", "catalogo.json"))
	if err != nil {
		t.Fatalf("falta testdata/teclado/catalogo.json: %v", err)
	}
	var v vectorCatalogo
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("testdata/teclado/catalogo.json: %v", err)
	}
	if len(v.Acciones) == 0 {
		t.Fatal("testdata/teclado/catalogo.json sin acciones")
	}
	return v
}

func ordenadas(s []string) []string {
	c := slices.Clone(s)
	slices.Sort(c)
	return c
}

// RF-27 RF-63 RF-67 sección 5: el catálogo es exactamente el del vector
// (acción, modo, etapa, descripción y tecla por defecto), en el mismo orden.
func TestCatalogo_Seccion5(t *testing.T) {
	v := leerVector(t)
	cat := atajos.Catalogo()
	if len(cat) != len(v.Acciones) {
		t.Errorf("Catalogo() tiene %d acciones; el vector tiene %d", len(cat), len(v.Acciones))
	}
	for i, q := range v.Acciones {
		if i >= len(cat) {
			t.Errorf("falta la acción %q (posición %d)", q.Accion, i)
			continue
		}
		g := cat[i]
		if g.ID != q.Accion || string(g.Modo) != q.Modo || g.Etapa != q.Etapa || g.Descripcion != q.Descripcion || g.Tecla != q.Tecla ||
			string(g.Tema) != q.Tema || g.Corto != q.Corto {
			t.Errorf("posición %d = {%q %q %q %q %q %q %q}; quiero {%q %q %q %q %q %q %q}", i,
				g.ID, g.Modo, g.Etapa, g.Descripcion, g.Tecla, g.Tema, g.Corto,
				q.Accion, q.Modo, q.Etapa, q.Descripcion, q.Tecla, q.Tema, q.Corto)
		}
	}
}

// T-DIS-04 (lienzo Ayuda): toda acción va en una de las 4 columnas y tiene
// texto corto; las teclas del cobro van en «Cobro y panel».
func TestCatalogo_TemasDeLaAyuda(t *testing.T) {
	for _, a := range atajos.Catalogo() {
		if !a.Tema.Valido() {
			t.Errorf("%s: tema %q no está entre %v", a.ID, a.Tema, atajos.Temas())
		}
		if a.Corto == "" || len([]rune(a.Corto)) > 24 {
			t.Errorf("%s: texto corto %q vacío o largo (máx. 24)", a.ID, a.Corto)
		}
		if a.Modo == atajos.ModoCobro && a.Tema != atajos.TemaCobroPanel {
			t.Errorf("%s: es del cobro y va en %q", a.ID, a.Tema)
		}
	}
	if atajos.Tema("cobro").Valido() || !atajos.TemaOtros.Valido() {
		t.Error("Tema.Valido acepta solo los 4 temas del lienzo")
	}
}

// Sección 5: teclas puntuales que el documento nombra (control escrito a
// mano, independiente del vector).
func TestCatalogo_TeclasNombradas(t *testing.T) {
	por := map[string]atajos.Accion{}
	for _, a := range atajos.Catalogo() {
		por[a.ID] = a
	}
	casos := []struct {
		id, tecla string
		modo      atajos.Modo
		etapa     string
	}{
		{"buscar_articulo", "A", atajos.ModoEscaneo, "PC-1"},
		{"buscar_nombre", "M", atajos.ModoEscaneo, "PC-1"},
		{"buscar_referencia", "B", atajos.ModoEscaneo, "PC-1"},
		{"fondo_fijo", "F", atajos.ModoEscaneo, "PC-1"},
		{"retiro", "R", atajos.ModoEscaneo, "PC-1"},
		{"recargo", "E", atajos.ModoEscaneo, "PC-1"},
		{"ayuda", "H", atajos.ModoEscaneo, "PC-1"},
		{"cobrar", "Espacio", atajos.ModoEscaneo, "PC-1"},
		{"borrar_item", "Supr", atajos.ModoEscaneo, "PC-1"},
		{"linea_anterior", "↑", atajos.ModoEscaneo, "PC-1"},
		{"linea_siguiente", "↓", atajos.ModoEscaneo, "PC-1"},
		{"alternar_factura", "C", atajos.ModoEscaneo, "PC-3"},    // "desde PC-3"
		{"cambiar_usuario", "U", atajos.ModoEscaneo, "PC-4"},     // "desde PC-4"
		{"stock_articulo", "Alt+S", atajos.ModoBusqueda, "PC-6"}, // reemplaza a la I; PC-6
		{"volver", "Alt+V", atajos.ModoGlobal, "PC-1"},
		{"panel_pestana_1", "Alt+1", atajos.ModoEscaneo, "PC-1"}, // RF-63
		{"panel_pestana_5", "Alt+5", atajos.ModoEscaneo, "PC-1"},
		{"reimprimir_cierres", "F6", atajos.ModoEscaneo, "PC-1"},
		{"billete_2000", "F6", atajos.ModoCobro, "PC-1"}, // RF-67: F6 en el cobro es $2.000
		{"billete_1000", "F5", atajos.ModoCobro, "PC-1"},
		{"justo", "J", atajos.ModoCobro, "PC-1"},
		{"confirmar_imprimir", "P", atajos.ModoCobro, "PC-1"},
		{"reimprimir_ultimo", "Alt+P", atajos.ModoEscaneo, "PC-1"},
	}
	for _, c := range casos {
		a, ok := por[c.id]
		if !ok {
			t.Errorf("falta la acción %q", c.id)
			continue
		}
		if a.Tecla != c.tecla || a.Modo != c.modo || a.Etapa != c.etapa {
			t.Errorf("%s = {%q %q %q}; quiero {%q %q %q}", c.id, a.Tecla, a.Modo, a.Etapa, c.tecla, c.modo, c.etapa)
		}
		if a.Descripcion == "" {
			t.Errorf("%s sin descripción", c.id)
		}
	}
}

// Sección 5 RNF-16: fijas, eliminadas, reservadas y bloqueadas; ninguna tecla
// por defecto del catálogo cae en esas listas.
func TestCatalogo_ListasEspeciales(t *testing.T) {
	v := leerVector(t)
	if g, q := ordenadas(atajos.Fijas()), ordenadas(v.Fijas); !slices.Equal(g, q) {
		t.Errorf("Fijas() = %v; quiero %v", g, q)
	}
	if g, q := ordenadas(atajos.Eliminadas()), ordenadas(v.Eliminadas); !slices.Equal(g, q) {
		t.Errorf("Eliminadas() = %v; quiero %v", g, q)
	}
	if g, q := ordenadas(atajos.Reservadas()), ordenadas(v.Reservadas); !slices.Equal(g, q) {
		t.Errorf("Reservadas() = %v; quiero %v", g, q)
	}
	bloq := atajos.Bloqueadas()
	for _, k := range []string{"F12", "Ctrl+R"} {
		if !slices.Contains(bloq, k) {
			t.Errorf("Bloqueadas() = %v; falta %q (sección 5, RNF-16)", bloq, k)
		}
	}
	especiales := map[string]string{}
	for _, k := range atajos.Fijas() {
		especiales[k] = "fija"
	}
	for _, k := range atajos.Eliminadas() {
		especiales[k] = "eliminada"
	}
	for _, k := range atajos.Reservadas() {
		especiales[k] = "reservada"
	}
	for _, k := range bloq {
		especiales[k] = "bloqueada"
	}
	for _, a := range atajos.Catalogo() {
		if tipo, ok := especiales[a.Tecla]; ok {
			t.Errorf("%s usa por defecto %q, que es %s", a.ID, a.Tecla, tipo)
		}
	}
}

// RF-27: los ids son únicos y en un mismo modo (global choca con todos) no
// hay dos acciones con la misma tecla por defecto.
func TestCatalogo_SinDuplicados(t *testing.T) {
	ids := map[string]bool{}
	porModo := map[atajos.Modo]map[string]string{}
	var globales []atajos.Accion
	for _, a := range atajos.Catalogo() {
		if ids[a.ID] {
			t.Errorf("id repetido %q", a.ID)
		}
		ids[a.ID] = true
		if a.Modo == atajos.ModoGlobal {
			globales = append(globales, a)
			continue
		}
		if porModo[a.Modo] == nil {
			porModo[a.Modo] = map[string]string{}
		}
		if otra, ok := porModo[a.Modo][a.Tecla]; ok {
			t.Errorf("%s y %s usan %q en %s", otra, a.ID, a.Tecla, a.Modo)
		}
		porModo[a.Modo][a.Tecla] = a.ID
	}
	for _, g := range globales {
		for modo, teclas := range porModo {
			if otra, ok := teclas[g.Tecla]; ok {
				t.Errorf("global %s choca con %s (%s) en %q", g.ID, otra, modo, g.Tecla)
			}
		}
	}
}

// Catalogo() devuelve una copia: modificarla no cambia el catálogo.
func TestCatalogo_Copia(t *testing.T) {
	c := atajos.Catalogo()
	if len(c) == 0 {
		t.Fatal("catálogo vacío")
	}
	c[0].Tecla = "Z"
	if atajos.Catalogo()[0].Tecla == "Z" {
		t.Error("Catalogo() expone su arreglo interno")
	}
}
