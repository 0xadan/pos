// T-AND3-01 (RF-56, RN-29, CP-114, CP-115): la foto rápida desde el celular del Dueño, con el servidor entero.
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/url"
	"testing"
	"time"
)

func pngDe(t *testing.T, c color.NRGBA) []byte {
	t.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, 20, 20))
	for i := range 400 {
		im.SetNRGBA(i%20, i/20, c)
	}
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestCelular_FotoRapida_RF56_CP114_CP115(t *testing.T) {
	p, marta, _ := conEncargado(t)
	id, baja := p.producto("Yerba Playadito 1 kg", "NORMAL", 485_000, 360_000), p.producto("Galletitas viejas", "NORMAL", 150_000, 90_000)
	ejecutar(t, p.dir, "UPDATE producto SET activo = 0, deleted_at = updated_at WHERE id = ?", baja)
	hora := time.Now().UTC().Add(-time.Hour).Format("2006-01-02T15:04:05.000Z")
	ruta := func(prod int64, clave string) string {
		return "/api/celular/productos/" + itoa(prod) + "/foto?" + url.Values{"clave": {clave}, "hora": {hora}}.Encode()
	}
	enPC := "/api/productos/" + itoa(id) + "/foto"
	roja, verde := pngDe(t, color.NRGBA{200, 0, 0, 255}), pngDe(t, color.NRGBA{0, 200, 0, 255})
	color1 := func(que string, tel *telefono) color.Color {
		t.Helper()
		var s int
		var b []byte
		if tel == nil {
			s, b = p.pedir("GET", enPC, nil, nil)
		} else {
			s, b = tel.pedir("GET", enPC, nil)
		}
		im, err := png.Decode(bytes.NewReader(b))
		if s != http.StatusOK || err != nil {
			t.Fatalf("%s: ver la foto = %d, %v", que, s, err)
		}
		return color.NRGBAModel.Convert(im.At(5, 5))
	}
	sube := func(que string, tel *telefono, r string, b []byte, quiero int) {
		t.Helper()
		if s, c := tel.subir(r, b); s != quiero {
			t.Errorf("%s = %d %s; quiero %d", que, s, c, quiero)
		}
	}
	filas := func(quiero int) {
		t.Helper()
		if n := consultar(t, p.dir, "SELECT count(*) FROM anotacion_celular WHERE tipo = 'FOTO'"); n != quiero {
			t.Errorf("claves guardadas = %d; quiero %d", n, quiero)
		}
	}

	// Solo el Dueño.
	sube("Cajero", p.anaTel, ruta(id, "x-1"), roja, http.StatusForbidden)
	sube("Encargado", marta, ruta(id, "x-1"), roja, http.StatusForbidden)
	filas(0)

	sube("primera", p.duenoTel, ruta(id, "f-1"), roja, http.StatusCreated)
	rojo := color.NRGBA{200, 0, 0, 255}
	if c := color1("PC", nil); c != rojo {
		t.Errorf("en la PC se ve %v; quiero la roja", c)
	}
	for _, tel := range []*telefono{p.anaTel, marta, p.duenoTel} {
		if c := color1("celular", tel); c != rojo {
			t.Errorf("en el celular se ve %v; quiero la roja", c)
		}
	}
	// La que llega repetida no pisa la que se puso después desde la PC.
	if s, b, _ := subirDesdePC(t, p, enPC, verde); s != http.StatusOK {
		t.Fatalf("foto desde la PC = %d %s", s, b)
	}
	sube("repetida", p.duenoTel, ruta(id, "f-1"), roja, http.StatusOK)
	if c := color1("después de repetir", nil); c != (color.NRGBA{0, 200, 0, 255}) {
		t.Errorf("la repetida pisó la nueva: %v", c)
	}
	sube("misma clave, otra foto", p.duenoTel, ruta(id, "f-1"), verde, http.StatusConflict)
	sube("misma clave, otro producto", p.duenoTel, ruta(baja, "f-1"), roja, http.StatusConflict)
	filas(1)

	// Rechazos: dicen por qué y no gastan la clave.
	s, b := p.duenoTel.subir(ruta(baja, "f-2"), roja)
	quiereError(t, "de baja", s, b, http.StatusConflict, "padre_inactivo", "El producto está dado de baja.")
	sube("no es una foto", p.duenoTel, ruta(id, "f-2"), []byte("hola"), http.StatusBadRequest)
	sube("sin clave", p.duenoTel, ruta(id, ""), roja, http.StatusBadRequest)
	sube("sin hora", p.duenoTel, "/api/celular/productos/"+itoa(id)+"/foto?clave=f-3", roja, http.StatusBadRequest)
	sube("no existe", p.duenoTel, ruta(999_999, "f-3"), roja, http.StatusNotFound)
	filas(1)
	sube("la clave rechazada sirve", p.duenoTel, ruta(id, "f-2"), roja, http.StatusCreated)
	if c := color1("última", nil); c != rojo {
		t.Errorf("quedó %v; quiero la roja", c)
	}
	filas(2)
	if n := consultar(t, p.dir, "SELECT count(*) FROM anotacion_celular WHERE clave = 'f-1' AND anotada_en = ?", hora); n != 1 {
		t.Error("no guardó la hora del celular")
	}
}

func subirDesdePC(t *testing.T, p catalogoPC, ruta string, foto []byte) (int, []byte, http.Header) {
	t.Helper()
	s, h, b := p.pedirBinario("POST", ruta, foto)
	return s, b, h
}
