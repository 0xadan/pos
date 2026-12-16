// RF-41 RN-24 @PC-5 T-PC5-09 dec. 9 y 18: `boleta_confianza_minima` (1 a 100, por defecto 80) y
// `boleta_lecturas_por_dia` (1 a 500, por defecto 30) son opcionales en ia.json.
// Firma: servicio.Config suma BoletaConfianzaMinima int y BoletaLecturasPorDia int; el
// config/ia.json del repositorio los trae con los valores por defecto (config_test.go lo compara entero).
package servicio_test

import (
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/compras_ia/servicio"
)

func conBoleta(extra string) string {
	return strings.TrimSuffix(iaJSONValido, "}") + `,` + extra + `}`
}

func TestCargarConfigBoleta(t *testing.T) {
	d := servicio.ConfigPorDefecto()
	if d.BoletaConfianzaMinima != 80 || d.BoletaLecturasPorDia != 30 {
		t.Errorf("por defecto = %d y %d; quiero 80 y 30", d.BoletaConfianzaMinima, d.BoletaLecturasPorDia)
	}
	if got, err := servicio.CargarConfig(filepath.Join(t.TempDir(), "no-esta.json")); err != nil || got.BoletaConfianzaMinima != 80 || got.BoletaLecturasPorDia != 30 {
		t.Errorf("sin archivo: %+v %v", got, err)
	}
	// Copias viejas de producción sin los campos.
	if got, err := servicio.CargarConfig(escribirIA(t, iaJSONValido)); err != nil || got.BoletaConfianzaMinima != 80 || got.BoletaLecturasPorDia != 30 {
		t.Errorf("sin campos: %+v %v", got, err)
	}
	got, err := servicio.CargarConfig(escribirIA(t, conBoleta(`"boleta_confianza_minima":70,"boleta_lecturas_por_dia":10`)))
	if err != nil || got.BoletaConfianzaMinima != 70 || got.BoletaLecturasPorDia != 10 {
		t.Errorf("válido: %+v %v", got, err)
	}
	for _, extremo := range []string{`"boleta_confianza_minima":1`, `"boleta_confianza_minima":100`, `"boleta_lecturas_por_dia":1`, `"boleta_lecturas_por_dia":500`} {
		if _, err := servicio.CargarConfig(escribirIA(t, conBoleta(extremo))); err != nil {
			t.Errorf("%s tenía que valer: %v", extremo, err)
		}
	}
	for _, malo := range []string{
		`"boleta_confianza_minima":0`, `"boleta_confianza_minima":101`, `"boleta_confianza_minima":-5`, `"boleta_confianza_minima":"80"`,
		`"boleta_confianza_minima":null`, `"boleta_lecturas_por_dia":0`, `"boleta_lecturas_por_dia":501`, `"boleta_lecturas_por_dia":2.5`,
	} {
		t.Run(malo, func(t *testing.T) {
			if _, err := servicio.CargarConfig(escribirIA(t, conBoleta(malo))); err == nil {
				t.Errorf("%s tenía que dar error", malo)
			}
		})
	}
}

// RF-56 T-PC6-13: `foto_quitar_fondo_por_dia` (1 a 500, por defecto 30) es opcional en ia.json.
func TestCargarConfigFotoQuitarFondoPorDia(t *testing.T) {
	if servicio.ConfigPorDefecto().FotoQuitarFondoPorDia != 30 {
		t.Error("el defecto tiene que ser 30")
	}
	if got, err := servicio.CargarConfig(escribirIA(t, iaJSONValido)); err != nil || got.FotoQuitarFondoPorDia != 30 {
		t.Errorf("sin campo: %+v %v", got, err)
	}
	if got, err := servicio.CargarConfig(escribirIA(t, conBoleta(`"foto_quitar_fondo_por_dia":7`))); err != nil || got.FotoQuitarFondoPorDia != 7 {
		t.Errorf("válido: %+v %v", got, err)
	}
	for _, malo := range []string{`"foto_quitar_fondo_por_dia":null`, `"foto_quitar_fondo_por_dia":0`, `"foto_quitar_fondo_por_dia":501`} {
		if _, err := servicio.CargarConfig(escribirIA(t, conBoleta(malo))); err == nil {
			t.Errorf("%s tenía que dar error", malo)
		}
	}
}
