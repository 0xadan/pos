// RF-83 RN-24 CP-53: el catálogo acepta la clase BORRADOR solo para la lista
// fija de cuatro funciones (T-PC6-09, tanda 1). La clase BORRADOR es
// dominio.ClaseBorrador = "BORRADOR".
package dominio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/compras_ia/dominio"
)

// RN-24 CP-53
func TestCatalogo_BorradorSoloListaFija(t *testing.T) {
	for _, n := range []string{"encolar_etiquetas", "proponer_oferta", "cargar_boleta", "armar_reposicion"} {
		c, err := dominio.NuevoCatalogoAsistente(hf(n, dominio.ClaseBorrador), hf("ventas_resumen", dominio.ClaseLectura))
		if err != nil {
			t.Errorf("%s como BORRADOR: %v", n, err)
			continue
		}
		h, ok := c.Buscar(n)
		if !ok || h.Declaracion().Clase != dominio.ClaseBorrador {
			t.Errorf("%s: Buscar = %v, %v", n, h, ok)
		}
	}
	// Cualquier otro nombre con clase BORRADOR se rechaza (incluido armar_cartel,
	// que es de lectura, y los que tocarían precios, costos, cobros o impresión).
	for _, n := range []string{"armar_cartel", "cambiar_precio", "aplicar_compra", "activar_oferta",
		"imprimir_etiquetas", "enviar_pedido", "ventas_resumen", "encolar_etiquetas2", "Encolar_Etiquetas"} {
		_, err := dominio.NuevoCatalogoAsistente(hf(n, dominio.ClaseBorrador))
		if !errors.Is(err, dominio.ErrHerramientaInvalida) {
			t.Errorf("%s como BORRADOR: err = %v; quiero ErrHerramientaInvalida", n, err)
		}
	}
	// Siguen rechazadas las demás clases.
	for _, cl := range []dominio.ClaseHerramienta{"ESCRITURA", "", "borrador"} {
		if _, err := dominio.NuevoCatalogoAsistente(hf("encolar_etiquetas", cl)); !errors.Is(err, dominio.ErrHerramientaInvalida) {
			t.Errorf("clase %q: err = %v; quiero ErrHerramientaInvalida", cl, err)
		}
	}
}
