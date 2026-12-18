// RF-15 @PC-1 (T-PC1-20, 02-plan.md "Archivos" y "Diseño > Impresión de la
// cola", hueco 13): impresión de una etiqueta a pedido. Compone con
// dominio.ImpresoEtiqueta(d, Config.Columnas) y llama una sola vez a
// Impresora.Enviar: sin outbox, sin ventana corta y sin reintento (la cola de
// etiquetas es el reintento). Nunca manda el pulso del cajón. Impresora falsa.
//
// Contrato que asumen estas pruebas (hardware/servicio):
//
//	type ImpresoraEtiquetas struct{ … }
//	func NuevaImpresoraEtiquetas(imp Impresora, cfg dominio.ConfigImpresora) (*ImpresoraEtiquetas, error) // error si imp es nil o cfg inválida
//	func (*ImpresoraEtiquetas) ImprimirEtiqueta(ctx context.Context, d dominio.DatosEtiqueta) error // devuelve el error de Enviar envuelto (errors.Is ErrNoEnviado/ErrIncierto)
package servicio_test

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
	"time"

	"pos/backend/internal/hardware/adaptadores/falso"
	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/raster"
)

func datosEtiquetaJamon() dominio.DatosEtiqueta {
	return dominio.DatosEtiqueta{
		Nombre:              "Jamón cocido",
		Pesable:             true,
		PrecioCentavos:      1_200_000, // HU-02: $12.000/kg
		PrecioActualizadoEn: time.Date(2026, 12, 7, 3, 0, 0, 0, time.UTC),
	}
}

// RF-15: manda exactamente la etiqueta compuesta a las columnas configuradas.
func TestImprimirEtiqueta_EnviaLaEtiqueta(t *testing.T) {
	for _, n := range []int{42, 48} {
		imp := falso.NuevaImpresora("")
		e, err := servicio.NuevaImpresoraEtiquetas(imp, dominio.ConfigImpresora{Columnas: n, CajonPin: 2})
		if err != nil {
			t.Fatalf("NuevaImpresoraEtiquetas(%d): %v", n, err)
		}
		d := datosEtiquetaJamon()
		if err := e.ImprimirEtiqueta(t.Context(), d); err != nil {
			t.Fatalf("ImprimirEtiqueta: %v", err)
		}
		want, err := dominio.ImpresoEtiqueta(d, n)
		if err != nil {
			t.Fatal(err)
		}
		envios := imp.Envios()
		if len(envios) != 1 || !bytes.Equal(envios[0], want) {
			t.Fatalf("%d col: envíos = %d; quiero 1 igual a ImpresoEtiqueta", n, len(envios))
		}
		if bytes.Contains(envios[0], []byte{0x1B, 0x70}) {
			t.Errorf("la etiqueta no abre el cajón")
		}
	}
}

// RF-15 hueco 13: si falla, devuelve el error (sigue PENDIENTE en la cola) y
// no reintenta: un solo intento por llamada.
func TestImprimirEtiqueta_FallaSinReintento(t *testing.T) {
	for _, causa := range []error{servicio.ErrNoEnviado, servicio.ErrIncierto} {
		imp := falso.NuevaImpresora("")
		e, err := servicio.NuevaImpresoraEtiquetas(imp, dominio.ConfigImpresoraPorDefecto())
		if err != nil {
			t.Fatal(err)
		}
		imp.FallarProximos(fmt.Errorf("%w: sin papel", causa))
		err = e.ImprimirEtiqueta(t.Context(), datosEtiquetaJamon())
		if !errors.Is(err, causa) {
			t.Errorf("err = %v; quiero %v", err, causa)
		}
		if imp.Intentos() != 1 || len(imp.Envios()) != 0 {
			t.Errorf("intentos = %d, envíos = %d; quiero 1 y 0 (sin reintento)", imp.Intentos(), len(imp.Envios()))
		}
		if err := e.ImprimirEtiqueta(t.Context(), datosEtiquetaJamon()); err != nil {
			t.Errorf("la siguiente llamada tiene que imprimir: %v", err)
		}
	}
}

// RF-15: armado inválido.
func TestNuevaImpresoraEtiquetas_Invalida(t *testing.T) {
	if _, err := servicio.NuevaImpresoraEtiquetas(nil, dominio.ConfigImpresoraPorDefecto()); err == nil {
		t.Error("sin impresora tiene que dar error")
	}
	if _, err := servicio.NuevaImpresoraEtiquetas(falso.NuevaImpresora(""), dominio.ConfigImpresora{Columnas: 40, CajonPin: 2}); !errors.Is(err, dominio.ErrColumnasInvalidas) {
		t.Errorf("columnas 40: err = %v; quiero ErrColumnasInvalidas", err)
	}
}

// RF-15 (T-PC6-21): la etiqueta con modelo sale en un solo envío y nunca abre el cajón.
func TestImprimirEtiquetaImagen_UnEnvioSinPulso(t *testing.T) {
	imp := falso.NuevaImpresora("")
	e, err := servicio.NuevaImpresoraEtiquetas(imp, dominio.ConfigImpresora{Columnas: 42, CajonPin: 2})
	if err != nil {
		t.Fatal(err)
	}
	m := &raster.Mapa{Ancho: 576, Alto: 10, Datos: bytes.Repeat([]byte{0xA5}, 720)}
	if err := e.ImprimirEtiquetaImagen(t.Context(), m); err != nil {
		t.Fatalf("ImprimirEtiquetaImagen: %v", err)
	}
	envios := imp.Envios()
	if len(envios) != 1 {
		t.Fatalf("envíos = %d; quiero 1", len(envios))
	}
	if bytes.Contains(envios[0], []byte{0x1B, 0x70}) {
		t.Error("la etiqueta con modelo no abre el cajón")
	}
}
