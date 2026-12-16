// RF-16 CP-73: ImprimirCartel manda una copia con un solo Enviar, sin pulso ni
// reintento (la cola de carteles de ofertas es el reintento). Impresora falsa.
package servicio_test

import (
	"bytes"
	"errors"
	"fmt"
	"testing"

	"pos/backend/internal/hardware/adaptadores/falso"
	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/raster"
)

func mapaCartel() *raster.Mapa {
	return &raster.Mapa{Ancho: 576, Alto: 10, Datos: bytes.Repeat([]byte{0xA5}, 720)}
}

func TestImprimirCartel_UnEnvioSinPulso(t *testing.T) {
	imp := falso.NuevaImpresora("")
	e, err := servicio.NuevaImpresoraEtiquetas(imp, dominio.ConfigImpresoraPorDefecto())
	if err != nil {
		t.Fatal(err)
	}
	if err := e.ImprimirCartel(t.Context(), mapaCartel()); err != nil {
		t.Fatal(err)
	}
	want, _ := dominio.ImpresoImagen(mapaCartel())
	envios := imp.Envios()
	if len(envios) != 1 || !bytes.Equal(envios[0], want) {
		t.Fatalf("envíos = %d; quiero 1 igual a ImpresoImagen", len(envios))
	}
	if bytes.Contains(envios[0][:2], []byte{0x1B, 0x70}) || bytes.Contains(envios[0], []byte{0x1B, 0x70}) {
		t.Errorf("el cartel no abre el cajón")
	}
}

func TestImprimirCartel_FallaSinReintento(t *testing.T) {
	for _, causa := range []error{servicio.ErrNoEnviado, servicio.ErrIncierto} {
		imp := falso.NuevaImpresora("")
		e, _ := servicio.NuevaImpresoraEtiquetas(imp, dominio.ConfigImpresoraPorDefecto())
		imp.FallarProximos(fmt.Errorf("%w: sin papel", causa))
		err := e.ImprimirCartel(t.Context(), mapaCartel())
		if !errors.Is(err, causa) {
			t.Errorf("err = %v; quiero %v", err, causa)
		}
		if imp.Intentos() != 1 || len(imp.Envios()) != 0 {
			t.Errorf("intentos = %d, envíos = %d; quiero 1 y 0", imp.Intentos(), len(imp.Envios()))
		}
	}
}

func TestImprimirCartel_ImagenInvalidaNoEnvia(t *testing.T) {
	imp := falso.NuevaImpresora("")
	e, _ := servicio.NuevaImpresoraEtiquetas(imp, dominio.ConfigImpresoraPorDefecto())
	if err := e.ImprimirCartel(t.Context(), &raster.Mapa{Ancho: 100, Alto: 1, Datos: make([]byte, 13)}); err == nil {
		t.Fatal("quiero error")
	}
	if imp.Intentos() != 0 {
		t.Errorf("no tiene que llegar a la impresora")
	}
}
