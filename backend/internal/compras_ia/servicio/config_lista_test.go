// RF-17 RN-24 T-PC6-01: `lista_confianza_minima` (1 a 100, por defecto 80) y `lista_lecturas_por_dia`
// (1 a 500, por defecto 30) son opcionales en ia.json; uno inválido corta el arranque.
package servicio_test

import (
	"path/filepath"
	"testing"

	"pos/backend/internal/compras_ia/servicio"
)

func TestCargarConfigLista(t *testing.T) {
	d := servicio.ConfigPorDefecto()
	if d.ListaConfianzaMinima != 80 || d.ListaLecturasPorDia != 30 {
		t.Errorf("por defecto = %d y %d; quiero 80 y 30", d.ListaConfianzaMinima, d.ListaLecturasPorDia)
	}
	if got, err := servicio.CargarConfig(filepath.Join(t.TempDir(), "no-esta.json")); err != nil || got.ListaConfianzaMinima != 80 || got.ListaLecturasPorDia != 30 {
		t.Errorf("sin archivo: %+v %v", got, err)
	}
	if got, err := servicio.CargarConfig(escribirIA(t, iaJSONValido)); err != nil || got.ListaConfianzaMinima != 80 || got.ListaLecturasPorDia != 30 {
		t.Errorf("sin campos: %+v %v", got, err)
	}
	got, err := servicio.CargarConfig(escribirIA(t, conBoleta(`"lista_confianza_minima":70,"lista_lecturas_por_dia":10`)))
	if err != nil || got.ListaConfianzaMinima != 70 || got.ListaLecturasPorDia != 10 {
		t.Errorf("válido: %+v %v", got, err)
	}
	for _, extremo := range []string{`"lista_confianza_minima":1`, `"lista_confianza_minima":100`, `"lista_lecturas_por_dia":1`, `"lista_lecturas_por_dia":500`} {
		if _, err := servicio.CargarConfig(escribirIA(t, conBoleta(extremo))); err != nil {
			t.Errorf("%s tenía que valer: %v", extremo, err)
		}
	}
	for _, malo := range []string{
		`"lista_confianza_minima":0`, `"lista_confianza_minima":101`, `"lista_confianza_minima":"80"`, `"lista_confianza_minima":null`,
		`"lista_lecturas_por_dia":0`, `"lista_lecturas_por_dia":501`, `"lista_lecturas_por_dia":2.5`,
	} {
		t.Run(malo, func(t *testing.T) {
			if _, err := servicio.CargarConfig(escribirIA(t, conBoleta(malo))); err == nil {
				t.Errorf("%s tenía que dar error", malo)
			}
		})
	}
}
