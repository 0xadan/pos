// RF-39 RNF-05 11.1 (10.1, configuración en config/): carga estricta de
// config/impresora.json ({"columnas":48,"cajon_pin":2}) y config/comercio.json
// ({"nombre_fantasia","direccion","telefono"}). Sin archivo, valores por
// defecto (impresora {48, 2}; comercio vacío, sin encabezado). Un campo
// desconocido, faltante o null, datos después del objeto o un valor inválido
// dan error. Un texto vacío en el comercio es válido: esa línea no se imprime.
// T-PC1-17.
package servicio_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
)

var dirConfigRepo = filepath.Join("..", "..", "..", "..", "config")

func escribir(t *testing.T, nombre, contenido string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), nombre)
	if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

// RF-39 RNF-05
func TestCargarConfigImpresora(t *testing.T) {
	t.Run("sin archivo = por defecto", func(t *testing.T) {
		got, err := servicio.CargarConfigImpresora(filepath.Join(t.TempDir(), "impresora.json"))
		if err != nil || got != dominio.ConfigImpresoraPorDefecto() {
			t.Errorf("CargarConfigImpresora sin archivo = %+v, %v; quiero %+v", got, err, dominio.ConfigImpresoraPorDefecto())
		}
	})

	t.Run("config/impresora.json del repositorio es el valor por defecto", func(t *testing.T) {
		got, err := servicio.CargarConfigImpresora(filepath.Join(dirConfigRepo, "impresora.json"))
		if err != nil || got != (dominio.ConfigImpresora{Columnas: 48, CajonPin: 2}) {
			t.Errorf("config/impresora.json = %+v, %v; quiero {48 2}", got, err)
		}
	})

	t.Run("válido", func(t *testing.T) {
		got, err := servicio.CargarConfigImpresora(escribir(t, "impresora.json", `{"columnas":42,"cajon_pin":5}`))
		if err != nil || got != (dominio.ConfigImpresora{Columnas: 42, CajonPin: 5}) {
			t.Errorf("= %+v, %v; quiero {42 5}", got, err)
		}
	})

	malos := []struct {
		nombre, json string
		err          error
	}{
		{"vacío", ``, nil},
		{"no es objeto", `[48, 2]`, nil},
		{"JSON roto", `{"columnas":48,`, nil},
		{"campo desconocido", `{"columnas":48,"cajon_pin":2,"papel":80}`, nil},
		{"falta columnas", `{"cajon_pin":2}`, nil},
		{"falta cajon_pin", `{"columnas":48}`, nil},
		{"columnas null", `{"columnas":null,"cajon_pin":2}`, nil},
		{"objeto vacío", `{}`, nil},
		{"null", `null`, nil},
		{"datos después del objeto", `{"columnas":48,"cajon_pin":2}{}`, nil},
		{"columnas como texto", `{"columnas":"48","cajon_pin":2}`, nil},
		{"columnas con decimales", `{"columnas":48.5,"cajon_pin":2}`, nil},
		{"columnas 40", `{"columnas":40,"cajon_pin":2}`, dominio.ErrColumnasInvalidas},
		{"pin 3", `{"columnas":48,"cajon_pin":3}`, dominio.ErrPinCajonInvalido},
	}
	for _, c := range malos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := servicio.CargarConfigImpresora(escribir(t, "impresora.json", c.json))
			if err == nil {
				t.Fatalf("= %+v, nil; quiero error", got)
			}
			if c.err != nil && !errors.Is(err, c.err) {
				t.Errorf("err = %v; quiero %v", err, c.err)
			}
			if got != (dominio.ConfigImpresora{}) {
				t.Errorf("con error devuelve %+v; quiero el valor cero", got)
			}
		})
	}

	t.Run("una carpeta en lugar del archivo es error, no el valor por defecto", func(t *testing.T) {
		if _, err := servicio.CargarConfigImpresora(t.TempDir()); err == nil {
			t.Error("quiero error")
		}
	})
}

// 11.1
func TestCargarComercio(t *testing.T) {
	t.Run("sin archivo = comercio vacío", func(t *testing.T) {
		got, err := servicio.CargarComercio(filepath.Join(t.TempDir(), "comercio.json"))
		if err != nil || got != (dominio.Comercio{}) {
			t.Errorf("CargarComercio sin archivo = %+v, %v; quiero vacío", got, err)
		}
	})

	t.Run("config/comercio.json del repositorio: datos de ejemplo válidos", func(t *testing.T) {
		got, err := servicio.CargarComercio(filepath.Join(dirConfigRepo, "comercio.json"))
		if err != nil {
			t.Fatalf("config/comercio.json: %v", err)
		}
		if strings.TrimSpace(got.NombreFantasia) == "" || strings.TrimSpace(got.Direccion) == "" || strings.TrimSpace(got.Telefono) == "" {
			t.Errorf("config/comercio.json = %+v; quiero los tres datos de ejemplo", got)
		}
		if err := got.Validar(); err != nil {
			t.Errorf("config/comercio.json no valida: %v", err)
		}
	})

	t.Run("válido con acentos", func(t *testing.T) {
		got, err := servicio.CargarComercio(escribir(t, "comercio.json",
			`{"nombre_fantasia":"Fiambrería Ñandú","direccion":"Güemes 1234, Peñaflor","telefono":"11 5555-0000"}`))
		want := dominio.Comercio{NombreFantasia: "Fiambrería Ñandú", Direccion: "Güemes 1234, Peñaflor", Telefono: "11 5555-0000"}
		if err != nil || got != want {
			t.Errorf("= %+v, %v; quiero %+v", got, err, want)
		}
	})

	t.Run("textos vacíos son válidos (esa línea no se imprime)", func(t *testing.T) {
		got, err := servicio.CargarComercio(escribir(t, "comercio.json",
			`{"nombre_fantasia":"Almacén","direccion":"","telefono":""}`))
		if err != nil || got != (dominio.Comercio{NombreFantasia: "Almacén"}) {
			t.Errorf("= %+v, %v", got, err)
		}
	})

	malos := []struct {
		nombre, json string
		err          error
	}{
		{"vacío", ``, nil},
		{"JSON roto", `{"nombre_fantasia":`, nil},
		{"campo desconocido", `{"nombre_fantasia":"A","direccion":"B","telefono":"C","cuit":"20111111112"}`, nil},
		{"falta telefono", `{"nombre_fantasia":"A","direccion":"B"}`, nil},
		{"direccion null", `{"nombre_fantasia":"A","direccion":null,"telefono":"C"}`, nil},
		{"null", `null`, nil},
		{"datos después del objeto", `{"nombre_fantasia":"A","direccion":"B","telefono":"C"} x`, nil},
		{"número en lugar de texto", `{"nombre_fantasia":"A","direccion":"B","telefono":1155550000}`, nil},
		{"salto de línea", `{"nombre_fantasia":"A\nB","direccion":"B","telefono":"C"}`, dominio.ErrComercioInvalido},
		{"ESC", `{"nombre_fantasia":"A","direccion":"\u001bp","telefono":"C"}`, dominio.ErrComercioInvalido},
	}
	for _, c := range malos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := servicio.CargarComercio(escribir(t, "comercio.json", c.json))
			if err == nil {
				t.Fatalf("= %+v, nil; quiero error", got)
			}
			if c.err != nil && !errors.Is(err, c.err) {
				t.Errorf("err = %v; quiero %v", err, c.err)
			}
			if got != (dominio.Comercio{}) {
				t.Errorf("con error devuelve %+v; quiero el valor cero", got)
			}
		})
	}
}
