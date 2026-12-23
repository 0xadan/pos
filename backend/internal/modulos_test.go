// RNF-07 (monolito modular): exactamente los 10 módulos del documento maestro,
// cada uno con doc.go del mismo paquete y sin lógica. T-PC1-01.
package internal_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

var modulosRNF07 = []string{
	"backups", "catalogo", "compras_ia", "contabilidad", "fiscal",
	"hardware", "ofertas", "pagos", "pos", "shared",
}

func TestModulosRNF07(t *testing.T) {
	entradas, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, e := range entradas {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	sort.Strings(dirs)

	quiero := map[string]bool{}
	for _, m := range modulosRNF07 {
		quiero[m] = true
	}
	hay := map[string]bool{}
	for _, d := range dirs {
		hay[d] = true
		if !quiero[d] {
			t.Errorf("internal/%s no es un módulo de RNF-07", d)
		}
	}

	for _, m := range modulosRNF07 {
		t.Run(m, func(t *testing.T) {
			if !hay[m] {
				t.Fatalf("falta internal/%s", m)
			}
			ruta := filepath.Join(m, "doc.go")
			f, err := parser.ParseFile(token.NewFileSet(), ruta, nil, parser.ParseComments)
			if err != nil {
				t.Fatalf("doc.go de %s: %v", m, err)
			}
			if f.Name.Name != m {
				t.Errorf("%s declara package %s; quiero %s", ruta, f.Name.Name, m)
			}
			if f.Doc == nil {
				t.Errorf("%s sin comentario de paquete", ruta)
			}
			if len(f.Decls) != 0 || len(f.Imports) != 0 {
				t.Errorf("%s tiene declaraciones o imports; doc.go va sin lógica", ruta)
			}
		})
	}
}

// importsDe devuelve los imports de los .go (sin pruebas) de una carpeta.
// Falla si la carpeta no existe o no tiene código.
func importsDe(t *testing.T, dir string) map[string][]string {
	t.Helper()
	entradas, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("leer %s: %v", dir, err)
	}
	imps := map[string][]string{}
	for _, e := range entradas {
		n := e.Name()
		if e.IsDir() || filepath.Ext(n) != ".go" || len(n) > 8 && n[len(n)-8:] == "_test.go" {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, n), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range f.Imports {
			imps[n] = append(imps[n], i.Path.Value[1:len(i.Path.Value)-1])
		}
		if _, ok := imps[n]; !ok {
			imps[n] = nil
		}
	}
	if len(imps) == 0 {
		t.Fatalf("%s no tiene código Go", dir)
	}
	return imps
}

// RNF-07 y CLAUDE.md (arquitectura hexagonal), plan T-PC1-05 (a): el dominio
// del catálogo no importa infraestructura ni adaptadores; el servicio no
// importa adaptadores ni HTTP.
func TestCatalogo_DominioSinInfraestructura(t *testing.T) {
	prohibidos := map[string][]string{
		filepath.Join("catalogo", "dominio"): {
			"database/sql", "net/http", "encoding/json", "modernc.org/",
			"pos/backend/internal/shared/db", "pos/backend/internal/shared/auditoria",
			"pos/backend/internal/shared/servidor", "pos/backend/internal/catalogo/adaptadores",
			"pos/backend/internal/catalogo/servicio",
		},
		filepath.Join("catalogo", "servicio"): {
			"net/http", "modernc.org/", "pos/backend/internal/catalogo/adaptadores",
			"pos/backend/internal/shared/servidor",
		},
	}
	for dir, malos := range prohibidos {
		t.Run(dir, func(t *testing.T) {
			for archivo, imps := range importsDe(t, dir) {
				for _, i := range imps {
					for _, m := range malos {
						if i == m || len(i) > len(m) && i[:len(m)] == m && (m[len(m)-1] == '/' || i[len(m)] == '/') {
							t.Errorf("%s/%s importa %s", dir, archivo, i)
						}
					}
				}
			}
		})
	}
}

// RNF-07 y CLAUDE.md (hexagonal), plan T-PC1-07 (a): el dominio de
// compras_ia no importa infraestructura ni adaptadores; el servicio no
// importa adaptadores ni HTTP.
func TestComprasIA_DominioSinInfraestructura(t *testing.T) {
	prohibidos := map[string][]string{
		filepath.Join("compras_ia", "dominio"): {
			"database/sql", "net/http", "encoding/json", "modernc.org/", "os",
			"pos/backend/internal/shared/db", "pos/backend/internal/shared/auditoria",
			"pos/backend/internal/shared/servidor", "pos/backend/internal/shared/cifrado",
			"pos/backend/internal/compras_ia/adaptadores", "pos/backend/internal/compras_ia/servicio",
			"pos/backend/internal/catalogo/adaptadores", "pos/backend/internal/catalogo/servicio",
		},
		filepath.Join("compras_ia", "servicio"): {
			"net/http", "modernc.org/", "pos/backend/internal/compras_ia/adaptadores",
			"pos/backend/internal/shared/servidor",
		},
	}
	for dir, malos := range prohibidos {
		t.Run(dir, func(t *testing.T) {
			for archivo, imps := range importsDe(t, dir) {
				for _, i := range imps {
					for _, m := range malos {
						if i == m || len(i) > len(m) && i[:len(m)] == m && (m[len(m)-1] == '/' || i[len(m)] == '/') {
							t.Errorf("%s/%s importa %s", dir, archivo, i)
						}
					}
				}
			}
		})
	}
}

// S7 y RNF-06 (plan T-PC1-07): nada de caja depende de la IA. Ningún paquete
// fuera de internal/compras_ia importa compras_ia (el cableado vive en
// cmd/server).
func TestNingunModuloImportaComprasIA(t *testing.T) {
	const prefijo = "pos/backend/internal/compras_ia"
	for _, m := range modulosRNF07 {
		if m == "compras_ia" {
			continue
		}
		err := filepath.WalkDir(m, func(ruta string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || filepath.Ext(ruta) != ".go" {
				return nil
			}
			f, err := parser.ParseFile(token.NewFileSet(), ruta, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, i := range f.Imports {
				p := i.Path.Value[1 : len(i.Path.Value)-1]
				if p == prefijo || len(p) > len(prefijo) && p[:len(prefijo)+1] == prefijo+"/" {
					t.Errorf("%s importa %s (S7: la caja no depende de la IA)", ruta, p)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// RNF-07 RNF-08 y CLAUDE.md (hexagonal), plan T-PC1-09 decisión 12: el
// dominio de contabilidad no importa infraestructura ni adaptadores; el
// servicio no importa adaptadores ni HTTP.
func TestContabilidad_DominioSinInfraestructura(t *testing.T) {
	prohibidos := map[string][]string{
		filepath.Join("contabilidad", "dominio"): {
			"database/sql", "net/http", "encoding/json", "modernc.org/", "os",
			"pos/backend/internal/shared/db", "pos/backend/internal/shared/auditoria",
			"pos/backend/internal/shared/servidor", "pos/backend/internal/shared/sesion",
			"pos/backend/internal/contabilidad/adaptadores", "pos/backend/internal/contabilidad/servicio",
		},
		filepath.Join("contabilidad", "servicio"): {
			"net/http", "modernc.org/", "pos/backend/internal/contabilidad/adaptadores",
			"pos/backend/internal/shared/servidor",
		},
	}
	for dir, malos := range prohibidos {
		t.Run(dir, func(t *testing.T) {
			for archivo, imps := range importsDe(t, dir) {
				for _, i := range imps {
					for _, m := range malos {
						if i == m || len(i) > len(m) && i[:len(m)] == m && (m[len(m)-1] == '/' || i[len(m)] == '/') {
							t.Errorf("%s/%s importa %s", dir, archivo, i)
						}
					}
				}
			}
		})
	}
}

// RNF-07, plan T-PC1-09 ("Módulos"): contabilidad lee producto y
// codigo_barra con su propio adaptador, solo lectura; no importa el módulo
// catálogo (tampoco en pruebas).
func TestContabilidad_NoImportaCatalogo(t *testing.T) {
	const prefijo = "pos/backend/internal/catalogo"
	var archivos int
	err := filepath.WalkDir("contabilidad", func(ruta string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(ruta) != ".go" {
			return nil
		}
		archivos++
		f, err := parser.ParseFile(token.NewFileSet(), ruta, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, i := range f.Imports {
			p := i.Path.Value[1 : len(i.Path.Value)-1]
			if p == prefijo || len(p) > len(prefijo) && p[:len(prefijo)+1] == prefijo+"/" {
				t.Errorf("%s importa %s (contabilidad no depende del catálogo)", ruta, p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Control: que la prueba mire código de verdad (doc.go + dominio, servicio y adaptadores).
	if _, err := os.Stat(filepath.Join("contabilidad", "servicio", "turno.go")); err != nil {
		t.Errorf("falta contabilidad/servicio/turno.go: %v", err)
	}
	if archivos < 2 {
		t.Errorf("contabilidad tiene %d archivos Go; la prueba no está mirando el módulo", archivos)
	}
}

// RNF-07 RNF-08 y CLAUDE.md (hexagonal), plan T-PC1-10: pos/dominio no importa
// infraestructura, adaptadores, catalogo ni contabilidad; pos/servicio no
// importa net/http, modernc.org/, adaptadores, catalogo ni contabilidad.
func TestPos_DominioSinInfraestructura(t *testing.T) {
	prohibidos := map[string][]string{
		filepath.Join("pos", "dominio"): {
			"database/sql", "net/http", "encoding/json", "modernc.org/", "os",
			"github.com/coder/websocket",
			"pos/backend/internal/shared/db", "pos/backend/internal/shared/auditoria",
			"pos/backend/internal/shared/servidor", "pos/backend/internal/shared/sesion",
			"pos/backend/internal/pos/adaptadores", "pos/backend/internal/pos/servicio",
			"pos/backend/internal/catalogo", "pos/backend/internal/contabilidad",
		},
		filepath.Join("pos", "servicio"): {
			"net/http", "modernc.org/",
			"pos/backend/internal/pos/adaptadores", "pos/backend/internal/shared/servidor",
			"pos/backend/internal/catalogo", "pos/backend/internal/contabilidad",
		},
	}
	for dir, malos := range prohibidos {
		t.Run(dir, func(t *testing.T) {
			for archivo, imps := range importsDe(t, dir) {
				for _, i := range imps {
					for _, m := range malos {
						if i == m || len(i) > len(m) && i[:len(m)] == m && (m[len(m)-1] == '/' || i[len(m)] == '/') {
							t.Errorf("%s/%s importa %s", dir, archivo, i)
						}
					}
				}
			}
		})
	}
}

// RNF-07 RNF-08, plan T-PC1-10: ni catalogo ni contabilidad importan pos
// (tampoco en pruebas).
func TestCatalogoYContabilidad_NoImportanPos(t *testing.T) {
	const prefijo = "pos/backend/internal/pos"
	for _, mod := range []string{"catalogo", "contabilidad"} {
		t.Run(mod, func(t *testing.T) {
			var archivos int
			err := filepath.WalkDir(mod, func(ruta string, d os.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() || filepath.Ext(ruta) != ".go" {
					return nil
				}
				archivos++
				f, err := parser.ParseFile(token.NewFileSet(), ruta, nil, parser.ImportsOnly)
				if err != nil {
					return err
				}
				for _, i := range f.Imports {
					p := i.Path.Value[1 : len(i.Path.Value)-1]
					if p == prefijo || len(p) > len(prefijo) && p[:len(prefijo)+1] == prefijo+"/" {
						t.Errorf("%s importa %s (%s no depende de pos)", ruta, p, mod)
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if archivos < 2 {
				t.Errorf("%s tiene %d archivos Go; la prueba no está mirando el módulo", mod, archivos)
			}
		})
	}
}

// RNF-08 @PC-1: el dominio y servicio de pagos no importan infraestructura ni
// adaptadores ni otros módulos de negocio, y pos/pagos mantienen aislamiento
// hexagonal (solo pos/adaptadores/pagos acopla pos con pagos).
func TestPagos_DominioSinInfraestructura(t *testing.T) {
	prohibidos := map[string][]string{
		filepath.Join("pagos", "dominio"): {
			"database/sql", "net/http", "encoding/json", "modernc.org/", "os",
			"github.com/coder/websocket",
			"pos/backend/internal/shared/db", "pos/backend/internal/shared/auditoria",
			"pos/backend/internal/shared/servidor", "pos/backend/internal/shared/sesion",
			"pos/backend/internal/shared/cifrado",
			"pos/backend/internal/pagos/adaptadores", "pos/backend/internal/pagos/servicio",
			"pos/backend/internal/pos", "pos/backend/internal/contabilidad", "pos/backend/internal/catalogo",
		},
		filepath.Join("pagos", "servicio"): {
			"net/http", "modernc.org/",
			"pos/backend/internal/pagos/adaptadores", "pos/backend/internal/shared/servidor",
			"pos/backend/internal/pos", "pos/backend/internal/contabilidad", "pos/backend/internal/catalogo",
		},
	}
	for dir, malos := range prohibidos {
		t.Run(dir, func(t *testing.T) {
			for archivo, imps := range importsDe(t, dir) {
				for _, i := range imps {
					for _, m := range malos {
						if i == m || len(i) > len(m) && i[:len(m)] == m && (m[len(m)-1] == '/' || i[len(m)] == '/') {
							t.Errorf("%s/%s importa %s", dir, archivo, i)
						}
					}
				}
			}
		})
	}

	t.Run("pagos no importa pos", func(t *testing.T) {
		const prefijoPos = "pos/backend/internal/pos"
		var archivos int
		err := filepath.WalkDir("pagos", func(ruta string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || filepath.Ext(ruta) != ".go" {
				return nil
			}
			archivos++
			f, err := parser.ParseFile(token.NewFileSet(), ruta, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, i := range f.Imports {
				p := i.Path.Value[1 : len(i.Path.Value)-1]
				if p == prefijoPos || len(p) > len(prefijoPos) && p[:len(prefijoPos)+1] == prefijoPos+"/" {
					t.Errorf("%s importa %s (pagos no depende de pos)", ruta, p)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if archivos < 2 {
			t.Errorf("pagos tiene %d archivos Go; falta servicio y adaptadores", archivos)
		}
	})

	t.Run("pos/dominio y pos/servicio no importan pagos", func(t *testing.T) {
		const prefijoPagos = "pos/backend/internal/pagos"
		for _, dir := range []string{filepath.Join("pos", "dominio"), filepath.Join("pos", "servicio")} {
			for archivo, imps := range importsDe(t, dir) {
				for _, i := range imps {
					if i == prefijoPagos || len(i) > len(prefijoPagos) && i[:len(prefijoPagos)+1] == prefijoPagos+"/" {
						t.Errorf("%s/%s importa %s (solo pos/adaptadores/pagos acopla con pagos)", dir, archivo, i)
					}
				}
			}
		}
	})
}

// RNF-07 RNF-08 y CLAUDE.md (hexagonal), auditoría 2026-12-22 (B14): los mismos límites para los módulos que faltaban. El
// SQL dentro de fiscal/servicio es deuda conocida (B12): database/sql no se controla ahí.
func TestRestoDeModulos_DominioSinInfraestructura(t *testing.T) {
	const raiz = "pos/backend/internal/"
	for _, mod := range []string{"fiscal", "ofertas", "hardware", "backups"} {
		comunes := []string{"net/http", "modernc.org", raiz + "shared/servidor"}
		capas := map[string][]string{
			"servicio": comunes,
			"dominio": append([]string{"database/sql", "encoding/json", "github.com/coder/websocket", "os",
				raiz + "shared/db", raiz + "shared/auditoria", raiz + "shared/sesion", raiz + "shared/cifrado"}, comunes...),
		}
		for capa, malos := range capas {
			dir := filepath.Join(mod, capa)
			t.Run(dir, func(t *testing.T) {
				for archivo, imps := range importsDe(t, dir) {
					for _, i := range imps {
						for _, m := range malos {
							if i == m || strings.HasPrefix(i, m+"/") {
								t.Errorf("%s/%s importa %s", dir, archivo, i)
							}
						}
						// Ni adaptadores ni servicios, propios o de otro módulo: solo por un puerto.
						if resto, ok := strings.CutPrefix(i, raiz); ok && (strings.Contains(resto, "/adaptadores") || strings.Contains(resto, "/servicio")) {
							t.Errorf("%s/%s importa %s", dir, archivo, i)
						}
					}
				}
			})
		}
	}
}
