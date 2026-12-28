// Carga de config/atajos.json: RF-27 (mapa configurable), sección 5 y 10.1
// (valores por defecto en config/, vigentes en POS_DIR_CONFIG). Plan
// T-PC1-11, "Validación": carga estricta; inválido → el servidor no arranca
// nombrando la acción; teclas fijas no reasignables (hueco 4); falta el
// archivo → el llamador usa PorDefecto() (hueco 5). T-PC1-11.
//
// Contrato que asumen estas pruebas (backend/internal/shared/atajos):
//
//	type Atajo struct {
//		Accion      string
//		Tecla       string
//		Modo        Modo
//		Descripcion string
//		Etapa       string
//	}
//	type Mapa struct{ /* sin campos exportados */ }
//	func PorDefecto() Mapa                  // las teclas por defecto del catálogo
//	func Cargar(ruta string) (Mapa, error)  // archivo faltante: error con errors.Is(err, fs.ErrNotExist)
//	func (m Mapa) Atajos() []Atajo          // en el orden de Catalogo()
//	func (m Mapa) Tecla(accion string) string // "" si la acción no existe
//
// Formato: {"version":1,"teclas":{"<accion>":"<tecla>", …}} con exactamente
// las acciones del catálogo. Gramática de teclas: "A"–"Z", "F1"–"F11",
// "Alt+A"–"Alt+Z", "Alt+1"–"Alt+9", "Espacio", "Supr", "↑", "↓". Sin
// fijas, bloqueadas, eliminadas ni reservadas; sin duplicados en un modo
// (global choca con todos); en busqueda y global no vale una letra sola.
// Todo error de una acción nombra la acción.
package atajos_test

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/shared/atajos"
)

// teclasPorDefecto arma {"accion": "tecla"} desde el vector (independiente
// de la implementación).
func teclasPorDefecto(t *testing.T) map[string]string {
	t.Helper()
	m := map[string]string{}
	for _, a := range leerVector(t).Acciones {
		m[a.Accion] = a.Tecla
	}
	return m
}

// archivoAtajos escribe un atajos.json en una carpeta temporal.
func archivoAtajos(t *testing.T, contenido string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "atajos.json")
	if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

// conTeclas devuelve el JSON válido por defecto con cambios: valor "" en
// cambios borra la acción; json.RawMessage permite null u otros tipos.
func conTeclas(t *testing.T, cambios map[string]any) string {
	t.Helper()
	teclas := map[string]any{}
	for k, v := range teclasPorDefecto(t) {
		teclas[k] = v
	}
	for k, v := range cambios {
		if s, ok := v.(string); ok && s == "" {
			delete(teclas, k)
			continue
		}
		teclas[k] = v
	}
	b, err := json.Marshal(map[string]any{"version": 1, "teclas": teclas})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func teclasDe(m atajos.Mapa) map[string]string {
	out := map[string]string{}
	for _, a := range m.Atajos() {
		out[a.Accion] = a.Tecla
	}
	return out
}

// RF-27 sección 5 10.1: el config/atajos.json del repositorio carga y es
// exactamente el mapa por defecto (mismas teclas que el catálogo).
func TestAtajosRepo_CoincideConPorDefecto(t *testing.T) {
	ruta := filepath.Join("..", "..", "..", "..", "config", "atajos.json")
	m, err := atajos.Cargar(ruta)
	if err != nil {
		t.Fatalf("config/atajos.json del repositorio: %v", err)
	}
	got, quiero := teclasDe(m), teclasDe(atajos.PorDefecto())
	if len(got) != len(quiero) {
		t.Errorf("config/atajos.json tiene %d acciones; el catálogo %d", len(got), len(quiero))
	}
	for acc, tecla := range quiero {
		if got[acc] != tecla {
			t.Errorf("config/atajos.json: %s = %q; quiero %q (por defecto)", acc, got[acc], tecla)
		}
	}
	for acc, tecla := range teclasPorDefecto(t) {
		if got[acc] != tecla {
			t.Errorf("config/atajos.json: %s = %q; el vector dice %q", acc, got[acc], tecla)
		}
	}

	// Forma literal: {"version":1,"teclas":{…}} sin más claves.
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	var crudo map[string]json.RawMessage
	if err := json.Unmarshal(b, &crudo); err != nil {
		t.Fatal(err)
	}
	if len(crudo) != 2 || string(crudo["version"]) != "1" || crudo["teclas"] == nil {
		t.Errorf("config/atajos.json no tiene la forma {\"version\":1,\"teclas\":{…}}: %s", b)
	}
}

// RF-27: PorDefecto() trae todas las acciones del catálogo, en orden, con su
// modo, descripción y etapa; Tecla() las devuelve.
func TestPorDefecto_Catalogo(t *testing.T) {
	v := leerVector(t)
	m := atajos.PorDefecto()
	got := m.Atajos()
	if len(got) != len(v.Acciones) {
		t.Fatalf("PorDefecto().Atajos() = %d; quiero %d", len(got), len(v.Acciones))
	}
	for i, q := range v.Acciones {
		g := got[i]
		if g.Accion != q.Accion || g.Tecla != q.Tecla || string(g.Modo) != q.Modo || g.Descripcion != q.Descripcion || g.Etapa != q.Etapa {
			t.Errorf("Atajos()[%d] = %+v; quiero %+v", i, g, q)
		}
		if m.Tecla(q.Accion) != q.Tecla {
			t.Errorf("Tecla(%q) = %q; quiero %q", q.Accion, m.Tecla(q.Accion), q.Tecla)
		}
	}
	if m.Tecla("no_existe") != "" {
		t.Errorf("Tecla(no_existe) = %q; quiero \"\"", m.Tecla("no_existe"))
	}
}

// Hueco 5: sin archivo, Cargar devuelve un error reconocible (el servidor
// usa PorDefecto() y lo registra).
func TestCargar_ArchivoFaltante(t *testing.T) {
	_, err := atajos.Cargar(filepath.Join(t.TempDir(), "atajos.json"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Cargar(sin archivo) = %v; quiero un error con fs.ErrNotExist", err)
	}
}

// RF-27 huecos 4 y 5: todo atajos.json inválido da error; los errores de
// una acción la nombran.
func TestCargar_Invalido(t *testing.T) {
	nulo := json.RawMessage("null")
	casos := []struct {
		nombre    string
		contenido string
		nombra    string // la acción que el error tiene que nombrar ("" = no se exige)
	}{
		{"JSON roto", `{"version":1,"teclas":{`, ""},
		{"vacío", ``, ""},
		{"no es objeto", `[]`, ""},
		{"datos después del objeto", conTeclas(t, nil) + ` {}`, ""},
		{"campo desconocido", strings.Replace(conTeclas(t, nil), `{"teclas"`, `{"extra":1,"teclas"`, 1), ""},
		{"falta version", `{"teclas":` + teclasJSON(t, nil) + `}`, ""},
		{"falta teclas", `{"version":1}`, ""},
		{"version nula", `{"version":null,"teclas":` + teclasJSON(t, nil) + `}`, ""},
		{"teclas nulas", `{"version":1,"teclas":null}`, ""},
		{"version 2", `{"version":2,"teclas":` + teclasJSON(t, nil) + `}`, ""},
		{"version texto", `{"version":"1","teclas":` + teclasJSON(t, nil) + `}`, ""},
		{"version decimal", `{"version":1.5,"teclas":` + teclasJSON(t, nil) + `}`, ""},
		{"teclas no es objeto", `{"version":1,"teclas":["R"]}`, ""},
		{"acción desconocida", conTeclas(t, map[string]any{"accion_inventada": "F1"}), "accion_inventada"},
		{"tecla nula", conTeclas(t, map[string]any{"retiro": nulo}), "retiro"},
		{"tecla número", conTeclas(t, map[string]any{"retiro": 5}), "retiro"},
		{"tecla vacía", strings.Replace(conTeclas(t, nil), `"retiro":"R"`, `"retiro":""`, 1), "retiro"},
		{"minúscula", conTeclas(t, map[string]any{"retiro": "r"}), "retiro"},
		{"dos letras", conTeclas(t, map[string]any{"retiro": "RR"}), "retiro"},
		{"Ctrl", conTeclas(t, map[string]any{"retiro": "Ctrl+R"}), "retiro"},
		{"Shift", conTeclas(t, map[string]any{"retiro": "Shift+R"}), "retiro"},
		{"Alt minúscula", conTeclas(t, map[string]any{"retiro": "Alt+r"}), "retiro"},
		{"Alt+F1", conTeclas(t, map[string]any{"retiro": "Alt+F1"}), "retiro"},
		{"Alt+0", conTeclas(t, map[string]any{"retiro": "Alt+0"}), "retiro"},
		{"F13", conTeclas(t, map[string]any{"retiro": "F13"}), "retiro"},
		{"F0", conTeclas(t, map[string]any{"retiro": "F0"}), "retiro"},
		{"Ñ", conTeclas(t, map[string]any{"retiro": "Ñ"}), "retiro"},
		{"espacio literal", conTeclas(t, map[string]any{"retiro": " "}), "retiro"},
		{"fija: dígito", conTeclas(t, map[string]any{"retiro": "5"}), "retiro"},
		{"fija: *", conTeclas(t, map[string]any{"retiro": "*"}), "retiro"},
		{"fija: coma", conTeclas(t, map[string]any{"retiro": ","}), "retiro"},
		{"fija: punto", conTeclas(t, map[string]any{"retiro": "."}), "retiro"},
		{"fija: Enter", conTeclas(t, map[string]any{"retiro": "Enter"}), "retiro"},
		{"fija: Esc", conTeclas(t, map[string]any{"retiro": "Esc"}), "retiro"},
		{"bloqueada: F12", conTeclas(t, map[string]any{"retiro": "F12"}), "retiro"},
		{"eliminada: N", conTeclas(t, map[string]any{"retiro": "N"}), "retiro"},
		{"eliminada: L", conTeclas(t, map[string]any{"retiro": "L"}), "retiro"},
		{"eliminada: I", conTeclas(t, map[string]any{"retiro": "I"}), "retiro"},
		{"eliminada: F4", conTeclas(t, map[string]any{"retiro": "F4"}), "retiro"},
		{"eliminada: F9", conTeclas(t, map[string]any{"retiro": "F9"}), "retiro"},
		{"reservada: K", conTeclas(t, map[string]any{"retiro": "K"}), "retiro"},
		{"duplicado en escaneo", conTeclas(t, map[string]any{"retiro": "E"}), "retiro"},
		{"duplicado en cobro", conTeclas(t, map[string]any{"justo": "F5"}), "justo"},
		{"escaneo choca con global", conTeclas(t, map[string]any{"retiro": "Alt+V"}), "retiro"},
		{"global choca con escaneo", conTeclas(t, map[string]any{"volver": "F6"}), "volver"},
		{"global choca con búsqueda", conTeclas(t, map[string]any{"volver": "Alt+S"}), "volver"},
		{"letra sola en global", conTeclas(t, map[string]any{"volver": "S"}), "volver"},
		{"letra sola en búsqueda", conTeclas(t, map[string]any{"stock_articulo": "S"}), "stock_articulo"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := atajos.Cargar(archivoAtajos(t, c.contenido))
			if err == nil {
				t.Fatalf("Cargar aceptó %s", c.contenido)
			}
			if errors.Is(err, fs.ErrNotExist) {
				t.Errorf("error %v parece de archivo faltante", err)
			}
			if c.nombra != "" && !strings.Contains(err.Error(), c.nombra) {
				t.Errorf("error %q no nombra la acción %q", err, c.nombra)
			}
		})
	}
}

// teclasJSON es solo el objeto "teclas" del mapa por defecto con cambios.
func teclasJSON(t *testing.T, cambios map[string]any) string {
	t.Helper()
	var m struct {
		Teclas json.RawMessage `json:"teclas"`
	}
	if err := json.Unmarshal([]byte(conTeclas(t, cambios)), &m); err != nil {
		t.Fatal(err)
	}
	return string(m.Teclas)
}

// RF-27: los comandos se pueden reasignar dentro de la gramática.
func TestCargar_ReasignaComando(t *testing.T) {
	casos := []struct {
		nombre  string
		cambios map[string]any
		quiero  map[string]string
	}{
		{"R a Alt+R", map[string]any{"retiro": "Alt+R"}, map[string]string{"retiro": "Alt+R"}},
		{"intercambio R ↔ Y", map[string]any{"retiro": "Y", "pago_proveedores": "R"},
			map[string]string{"retiro": "Y", "pago_proveedores": "R"}},
		{"letra libre", map[string]any{"retiro": "S"}, map[string]string{"retiro": "S"}},
		{"F1 y F10 libres", map[string]any{"ayuda": "F1", "fondo_fijo": "F10"}, map[string]string{"ayuda": "F1", "fondo_fijo": "F10"}},
		{"Alt+dígito libre", map[string]any{"etiquetas": "Alt+9"}, map[string]string{"etiquetas": "Alt+9"}},
		{"búsqueda con Alt", map[string]any{"stock_articulo": "Alt+K"}, map[string]string{"stock_articulo": "Alt+K"}},
		{"búsqueda puede repetir una tecla de escaneo", map[string]any{"stock_articulo": "F2"}, map[string]string{"stock_articulo": "F2"}},
		{"global con F libre", map[string]any{"volver": "F1"}, map[string]string{"volver": "F1"}},
		{"cobro con letra libre", map[string]any{"justo": "S"}, map[string]string{"justo": "S"}},
		{"cobro repite una tecla de escaneo", map[string]any{"justo": "R"}, map[string]string{"justo": "R"}},
		{"Espacio, Supr, ↑ y ↓ se reasignan", map[string]any{"cobrar": "F1", "borrar_item": "F10", "linea_anterior": "Alt+A", "linea_siguiente": "Alt+B"},
			map[string]string{"cobrar": "F1", "borrar_item": "F10", "linea_anterior": "Alt+A", "linea_siguiente": "Alt+B"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			m, err := atajos.Cargar(archivoAtajos(t, conTeclas(t, c.cambios)))
			if err != nil {
				t.Fatalf("Cargar: %v", err)
			}
			for acc, tecla := range c.quiero {
				if m.Tecla(acc) != tecla {
					t.Errorf("Tecla(%q) = %q; quiero %q", acc, m.Tecla(acc), tecla)
				}
			}
			// Lo demás queda como por defecto.
			for acc, tecla := range teclasPorDefecto(t) {
				if _, cambiada := c.quiero[acc]; cambiada {
					continue
				}
				if m.Tecla(acc) != tecla {
					t.Errorf("Tecla(%q) = %q; quiero %q (sin cambios)", acc, m.Tecla(acc), tecla)
				}
			}
		})
	}
}

// RF-27 M179 (ADR 0116): a un atajos.json de una versión
// anterior le falta la acción nueva; carga igual con su tecla por defecto.
func TestCargar_AccionNueva_M179(t *testing.T) {
	m, err := atajos.Cargar(archivoAtajos(t, conTeclas(t, map[string]any{"abrir_cajon": "", "retiro": "Alt+R"})))
	if err != nil {
		t.Fatalf("Cargar sin abrir_cajon: %v", err)
	}
	if m.Tecla("abrir_cajon") != "G" || m.Tecla("retiro") != "Alt+R" {
		t.Errorf("abrir_cajon = %q, retiro = %q; quiero G y Alt+R", m.Tecla("abrir_cajon"), m.Tecla("retiro"))
	}
	if c := m.Completadas(); len(c) != 1 || c[0].Accion != "abrir_cajon" || c[0].Tecla != "G" {
		t.Errorf("Completadas() = %+v; quiero solo abrir_cajon con G", c)
	}
	if c := atajos.PorDefecto().Completadas(); len(c) != 0 {
		t.Errorf("PorDefecto().Completadas() = %+v", c)
	}
}

// RF-27 M179: si el Dueño ya usa la tecla por defecto de la acción nueva, la
// suya no se toca y la nueva recibe una libre: ninguna queda muda.
func TestCargar_AccionNuevaConTeclaOcupada_M179(t *testing.T) {
	for _, c := range []struct{ falta, otra, tecla string }{
		{"abrir_cajon", "retiro", "G"}, // escaneo
		{"volver", "retiro", "Alt+V"},  // global contra escaneo
		{"justo", "billete_1000", "J"}, // cobro
		{"cobrar", "volver", "Alt+9"},  // sin choque: va la de fábrica
	} {
		t.Run(c.falta, func(t *testing.T) {
			m, err := atajos.Cargar(archivoAtajos(t, conTeclas(t, map[string]any{c.falta: "", c.otra: c.tecla})))
			if err != nil {
				t.Fatalf("Cargar: %v", err)
			}
			if m.Tecla(c.otra) != c.tecla {
				t.Errorf("%s = %q; quiero la del Dueño, %q", c.otra, m.Tecla(c.otra), c.tecla)
			}
			fabrica := atajos.PorDefecto().Tecla(c.falta)
			if got := m.Tecla(c.falta); got == "" || (got == fabrica) != (c.tecla != fabrica) {
				t.Errorf("%s = %q (de fábrica %q)", c.falta, got, fabrica)
			}
			if err := atajos.Validar(teclasDe(m)); err != nil {
				t.Errorf("el mapa completado no es válido: %v", err)
			}
		})
	}
}

// RF-27 M179: al guardar siguen haciendo falta todas las acciones.
func TestDecodificar_ExigeTodasLasAcciones_M179(t *testing.T) {
	_, err := atajos.Decodificar([]byte(conTeclas(t, map[string]any{"retiro": ""})))
	if err == nil || !strings.Contains(err.Error(), "retiro") {
		t.Errorf("Decodificar sin retiro = %v; quiero un error que la nombre", err)
	}
}
