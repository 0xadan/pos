// RF-15 @PC-1 (T-PC1-20): el adaptador del catálogo manda a la impresora
// (falsa) exactamente la etiqueta que compone hardware.
package impresora_test

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
	"time"

	"pos/backend/internal/catalogo/adaptadores/impresora"
	catdom "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/hardware/adaptadores/falso"
	hwdom "pos/backend/internal/hardware/dominio"
	hwservicio "pos/backend/internal/hardware/servicio"
)

// RF-15: traduce todos los campos y devuelve el error de la impresora.
func TestEtiquetas_ImprimeConHardware(t *testing.T) {
	imp := falso.NuevaImpresora("")
	hw, err := hwservicio.NuevaImpresoraEtiquetas(imp, hwdom.ConfigImpresora{Columnas: 42, CajonPin: 2})
	if err != nil {
		t.Fatal(err)
	}
	a := impresora.NuevasEtiquetas(hw)
	en := time.Date(2026, 12, 7, 3, 0, 0, 0, time.UTC)
	d := catdom.DatosEtiqueta{Nombre: "Jamón cocido", Pesable: true, PrecioCentavos: 1_200_000,
		CodigoBarras: "7790000000010", PrecioActualizadoEn: en}
	if err := a.ImprimirEtiqueta(t.Context(), d); err != nil {
		t.Fatalf("ImprimirEtiqueta: %v", err)
	}
	want, err := hwdom.ImpresoEtiqueta(hwdom.DatosEtiqueta{Nombre: "Jamón cocido", Pesable: true,
		PrecioCentavos: 1_200_000, CodigoBarras: "7790000000010", PrecioActualizadoEn: en}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if e := imp.Envios(); len(e) != 1 || !bytes.Equal(e[0], want) {
		t.Fatalf("envíos = %d; quiero 1 igual a ImpresoEtiqueta", len(e))
	}

	imp.FallarProximos(fmt.Errorf("%w: sin papel", hwservicio.ErrNoEnviado))
	if err := a.ImprimirEtiqueta(t.Context(), d); !errors.Is(err, hwservicio.ErrNoEnviado) {
		t.Errorf("err = %v; quiero ErrNoEnviado", err)
	}
}
