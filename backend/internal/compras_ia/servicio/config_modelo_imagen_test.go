// RF-56 RNF-08 (plan T-PC5-04, C6): `modelo_imagen` es opcional en ia.json.
// Firma esperada: servicio.Config suma el campo ModeloImagen string;
// ConfigPorDefecto().ModeloImagen = "gemini-nano-banana-3". Validación
// ^[a-z0-9.-]{1,64}$ cuando está presente.
// Ojo dev: TestConfigIA ("por defecto") compara Config entera; hay que
// sumar ModeloImagen a `porDefecto` de config_test.go.
package servicio_test

import (
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/compras_ia/servicio"
)

func conModeloImagen(valor string) string {
	return strings.TrimSuffix(iaJSONValido, "}") + `,"modelo_imagen":` + valor + `}`
}

// RF-56
func TestCargarConfigModeloImagen(t *testing.T) {
	const defecto = "gemini-nano-banana-3"
	if got := servicio.ConfigPorDefecto().ModeloImagen; got != defecto {
		t.Errorf("ConfigPorDefecto().ModeloImagen = %q; quiero %q", got, defecto)
	}
	if got, err := servicio.CargarConfig(filepath.Join(t.TempDir(), "no-esta.json")); err != nil || got.ModeloImagen != defecto {
		t.Errorf("sin archivo: %q %v", got.ModeloImagen, err)
	}
	// Falta el campo (copias de producción viejas) → defecto.
	got, err := servicio.CargarConfig(escribirIA(t, iaJSONValido))
	if err != nil || got.ModeloImagen != defecto {
		t.Errorf("sin campo: %q %v; quiero %q", got.ModeloImagen, err, defecto)
	}
	// Presente y válido.
	got, err = servicio.CargarConfig(escribirIA(t, conModeloImagen(`"imagen-x.2-1"`)))
	if err != nil || got.ModeloImagen != "imagen-x.2-1" {
		t.Errorf("válido: %q %v", got.ModeloImagen, err)
	}
	if _, err := servicio.CargarConfig(escribirIA(t, conModeloImagen(`"`+strings.Repeat("a", 64)+`"`))); err != nil {
		t.Errorf("64 caracteres tenía que valer: %v", err)
	}
	for nombre, v := range map[string]string{
		"vacío":      `""`,
		"mayúsculas": `"Gemini"`,
		"espacio":    `"a b"`,
		"barra":      `"a/b"`,
		"guion bajo": `"a_b"`,
		"65 chars":   `"` + strings.Repeat("a", 65) + `"`,
		"número":     `5`,
	} {
		t.Run(nombre, func(t *testing.T) {
			if _, err := servicio.CargarConfig(escribirIA(t, conModeloImagen(v))); err == nil {
				t.Errorf("modelo_imagen=%s tenía que dar error", v)
			}
		})
	}
}
