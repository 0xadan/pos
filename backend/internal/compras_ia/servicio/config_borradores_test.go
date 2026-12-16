// RF-83 RN-24: bloque "asistente.borradores" de config/ia.json (T-PC6-09, tanda 1).
//
// Contrato nuevo para servicio:
//
//	type BorradoresConfig struct {
//		EtiquetasPorPedido, OfertasPorPedido, BoletasPorPedido, ReposicionesPorPedido int
//		EtiquetasPorDia, OfertasPorDia, ReposicionesPorDia                           int
//	}
//	Config.Borradores BorradoresConfig
//
// Claves JSON: etiquetas_por_pedido, ofertas_por_pedido, boletas_por_pedido,
// reposiciones_por_pedido, etiquetas_por_dia, ofertas_por_dia, reposiciones_por_dia.
// Defectos: 20, 1, 1, 1, 100, 5, 5. Rangos (inclusive):
//
//	etiquetas_por_pedido 1–50; ofertas/boletas/reposiciones_por_pedido 1–3;
//	etiquetas_por_dia 1–500; ofertas_por_dia y reposiciones_por_dia 1–50.
//
// Cada clave es opcional; una clave desconocida, null, decimal o texto es error.
package servicio_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/compras_ia/servicio"
)

func conBorradores(bloque string) string {
	return conAsistente(`{"cupo_diario":30,"borradores":` + bloque + `}`)
}

func defectosBorradores() servicio.BorradoresConfig {
	return servicio.BorradoresConfig{
		EtiquetasPorPedido: 20, OfertasPorPedido: 1, BoletasPorPedido: 1, ReposicionesPorPedido: 1,
		EtiquetasPorDia: 100, OfertasPorDia: 5, ReposicionesPorDia: 5,
	}
}

// RF-83 RN-24
func TestConfig_BorradoresPorPedido(t *testing.T) {
	if got := servicio.ConfigPorDefecto().Borradores; got != defectosBorradores() {
		t.Fatalf("defecto = %+v; quiero %+v", got, defectosBorradores())
	}
	// Sin bloque, con asistente sin borradores y con borradores vacío: defectos.
	for nombre, contenido := range map[string]string{
		"sin asistente":        iaJSONValido,
		"asistente sin bloque": conAsistente(`{"cupo_diario":30}`),
		"bloque vacío":         conBorradores(`{}`),
	} {
		got, err := servicio.CargarConfig(escribirIA(t, contenido))
		if err != nil || got.Borradores != defectosBorradores() {
			t.Errorf("%s: %+v, %v; quiero los defectos", nombre, got.Borradores, err)
		}
	}
	// Todo explícito (también en los extremos de cada rango).
	completo := `{"etiquetas_por_pedido":50,"ofertas_por_pedido":3,"boletas_por_pedido":2,"reposiciones_por_pedido":3,
		"etiquetas_por_dia":500,"ofertas_por_dia":50,"reposiciones_por_dia":1}`
	got, err := servicio.CargarConfig(escribirIA(t, conBorradores(completo)))
	quiero := servicio.BorradoresConfig{
		EtiquetasPorPedido: 50, OfertasPorPedido: 3, BoletasPorPedido: 2, ReposicionesPorPedido: 3,
		EtiquetasPorDia: 500, OfertasPorDia: 50, ReposicionesPorDia: 1,
	}
	if err != nil || got.Borradores != quiero {
		t.Errorf("completo: %+v, %v; quiero %+v", got.Borradores, err, quiero)
	}
	// Uno solo: los demás quedan en su defecto.
	got, err = servicio.CargarConfig(escribirIA(t, conBorradores(`{"etiquetas_por_pedido":1}`)))
	d := defectosBorradores()
	d.EtiquetasPorPedido = 1
	if err != nil || got.Borradores != d {
		t.Errorf("parcial: %+v, %v; quiero %+v", got.Borradores, err, d)
	}

	// Fuera de rango, mal tipado o desconocido: la carga falla.
	type rango struct {
		clave    string
		min, max int
	}
	for _, r := range []rango{
		{"etiquetas_por_pedido", 1, 50}, {"ofertas_por_pedido", 1, 3}, {"boletas_por_pedido", 1, 3},
		{"reposiciones_por_pedido", 1, 3}, {"etiquetas_por_dia", 1, 500},
		{"ofertas_por_dia", 1, 50}, {"reposiciones_por_dia", 1, 50},
	} {
		for _, v := range []string{fmt.Sprint(r.min - 1), fmt.Sprint(r.max + 1), "-1", "1.5", "null", `"3"`, "true"} {
			bloque := fmt.Sprintf(`{%q:%s}`, r.clave, v)
			if _, err := servicio.CargarConfig(escribirIA(t, conBorradores(bloque))); err == nil {
				t.Errorf("%s: se aceptó", bloque)
			}
		}
	}
	for _, bloque := range []string{`null`, `{"extra":1}`, `{"etiquetas_por_pedido":5,"imprimir":true}`, `[]`, `3`} {
		if _, err := servicio.CargarConfig(escribirIA(t, conBorradores(bloque))); err == nil {
			t.Errorf("%s: se aceptó", bloque)
		}
	}
}

// RF-83: el config/ia.json del repositorio trae el bloque con los valores del plan.
func TestConfig_BorradoresRepo(t *testing.T) {
	ruta := filepath.Join("..", "..", "..", "..", "config", "ia.json")
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"borradores"`) {
		t.Errorf("ia.json del repo sin asistente.borradores:\n%s", b)
	}
	got, err := servicio.CargarConfig(ruta)
	if err != nil || got.Borradores != defectosBorradores() || got.CupoDiario != 30 {
		t.Errorf("CargarConfig(repo): %+v, cupo=%d, %v", got.Borradores, got.CupoDiario, err)
	}
}
