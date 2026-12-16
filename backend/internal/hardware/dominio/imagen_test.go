// RF-16 CP-73: el cartel de ofertas sale como imagen GS v 0 (ADR 0068), por
// franjas, con avance y corte y sin pulso del cajón.
package dominio_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/shared/raster"
)

// mapaPrueba: 576 × 130 filas (dos franjas: 128 + 2) con un patrón conocido.
func mapaPrueba() *raster.Mapa {
	m := &raster.Mapa{Ancho: 576, Alto: 130}
	m.Datos = make([]byte, 72*130)
	for y := range 130 {
		for x := range 72 {
			m.Datos[y*72+x] = byte(x*3 + y) // determinista
		}
	}
	return m
}

func TestImpresoImagen_Estructura(t *testing.T) {
	b, err := dominio.ImpresoImagen(mapaPrueba())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte{0x1B, '@'}) {
		t.Errorf("tiene que empezar con ESC @")
	}
	if !bytes.HasSuffix(b, []byte{0x1D, 'V', 66, 0}) {
		t.Errorf("tiene que terminar con GS V 66 0 (avance y corte)")
	}
	if bytes.Contains(b, []byte{0x1B, 0x70}) {
		t.Errorf("el cartel no abre el cajón")
	}
	// Franja 1: GS v 0 m=0 xL=72 xH=0 yL=128 yH=0, y la fila 0 sigue.
	cab1 := []byte{0x1D, 'v', '0', 0, 72, 0, 128, 0}
	i := bytes.Index(b, cab1)
	if i != 2 {
		t.Fatalf("la primera franja de 128 filas tiene que seguir a ESC @ (índice %d)", i)
	}
	if !bytes.Equal(b[i+8:i+8+72], mapaPrueba().Datos[:72]) {
		t.Errorf("la fila 0 no es la del mapa (bit 1 = negro)")
	}
	cab2 := []byte{0x1D, 'v', '0', 0, 72, 0, 2, 0}
	j := i + 8 + 128*72
	if !bytes.HasPrefix(b[j:], cab2) {
		t.Fatalf("la segunda franja tiene que ser de 2 filas")
	}
	if want := j + 8 + 2*72 + 4; len(b) != want {
		t.Errorf("largo = %d; quiero %d", len(b), want)
	}
	if !bytes.Equal(b[j+8:j+8+144], mapaPrueba().Datos[128*72:]) {
		t.Errorf("filas 128 y 129 no coinciden")
	}
}

func TestImpresoImagen_Invalidas(t *testing.T) {
	for nombre, m := range map[string]*raster.Mapa{
		"nil":      nil,
		"ancho":    {Ancho: 575, Alto: 1, Datos: make([]byte, 72)},
		"sin alto": {Ancho: 576, Alto: 0},
		"muy alto": {Ancho: 576, Alto: 4001, Datos: make([]byte, 72*4001)},
		"datos":    {Ancho: 576, Alto: 2, Datos: make([]byte, 72)},
	} {
		if _, err := dominio.ImpresoImagen(m); err == nil {
			t.Errorf("%s: quiero error", nombre)
		}
	}
}

// Una franja exacta de 128 filas no deja una franja vacía; 4000 filas = 32 franjas (31 × 128 + 32).
func TestImpresoImagen_Franjas(t *testing.T) {
	for alto, franjas := range map[int]int{1: 1, 128: 1, 129: 2, 256: 2, 4000: 32} {
		m := &raster.Mapa{Ancho: 576, Alto: alto, Datos: make([]byte, 72*alto)}
		b, err := dominio.ImpresoImagen(m)
		if err != nil {
			t.Fatal(err)
		}
		if n := bytes.Count(b, []byte{0x1D, 'v', '0', 0, 72, 0}); n != franjas {
			t.Errorf("alto %d: %d franjas; quiero %d", alto, n, franjas)
		}
	}
}

// RF-16 CP-73: golden de bytes del cartel (testdata/escpos/cartel-prueba.bin).
// Se regenera con: go test ./internal/hardware/dominio -run TestImpresoImagen_Golden -args -actualizar
func TestImpresoImagen_Golden(t *testing.T) {
	got, err := dominio.ImpresoImagen(mapaPrueba())
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(dirEscpos, "cartel-prueba.bin")
	if *actualizar {
		if err := os.WriteFile(ruta, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("falta %s; generalo con -args -actualizar", ruta)
	}
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("bytes distintos del golden %s (%d vs %d)", ruta, len(got), len(want))
	}
}
