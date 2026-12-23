package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
)

type listaSubida struct {
	Productos   int `json:"productos"`
	ConError    int `json:"con_error"`
	SinCambios  int `json:"sin_cambios"`
	Duplicados  int `json:"duplicados"`
	Descartados int `json:"descartados"`
	Errores     []struct {
		Fila    int    `json:"fila"`
		Mensaje string `json:"mensaje"`
	} `json:"errores"`
}

// RF-49 (primer uso): subir una planilla CSV da de alta los productos, informa las filas con error y repetirla no
// duplica nada, ni siquiera lo que no trae referencia ni código de barras.
func TestHTTPSubirLista_CSV_RF49(t *testing.T) {
	a := nuevaAPI(t, true)
	csv := []byte("Nombre;Precio;Barra;Costo\nYerba 1 kg;3500,50;7790001000014;2000\nPan casero;1200;;\nSin precio;abc;;\n")
	subir := func() listaSubida {
		t.Helper()
		r := a.pedirMultipart("/api/productos/importar", "lista.csv", csv, "")
		if r.codigo != http.StatusOK {
			t.Fatalf("importar = %d %s", r.codigo, r.cuerpo)
		}
		var l listaSubida
		if err := json.Unmarshal(r.cuerpo, &l); err != nil {
			t.Fatal(err)
		}
		return l
	}
	l := subir()
	if l.Productos != 2 || l.ConError != 1 || len(l.Errores) != 1 || l.Errores[0].Fila != 4 || l.Errores[0].Mensaje == "" {
		t.Fatalf("primera = %+v", l)
	}
	l = subir()
	if l.Productos != 0 || l.SinCambios != 2 || l.ConError != 1 {
		t.Fatalf("repetida = %+v; quiero 0 productos y 2 sin cambios", l)
	}
	var n int
	if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM producto WHERE tipo = 'NORMAL'").Scan(&n); err != nil || n != 2 {
		t.Fatalf("productos = %d (%v); quiero 2", n, err)
	}
}

// Nunca cambia precios de lo que ya existe, aunque el archivo traiga otro (ni con opciones enviadas).
func TestHTTPSubirLista_NoCambiaPrecios_RF49(t *testing.T) {
	a := nuevaAPI(t, true)
	a.pedirMultipart("/api/productos/importar", "a.csv", []byte("nombre;precio\nYerba;100\n"), "")
	r := a.pedirMultipart("/api/productos/importar", "b.csv", []byte("nombre;precio\n  yerba ;999\n"), `{"actualizar_existentes":true}`)
	if r.codigo != http.StatusOK {
		t.Fatalf("importar = %d %s", r.codigo, r.cuerpo)
	}
	var n, precio int64
	if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT count(*), max(precio_venta_centavos) FROM producto WHERE tipo = 'NORMAL'").
		Scan(&n, &precio); err != nil || n != 1 || precio != 10_000 {
		t.Fatalf("productos = %d, precio = %d (%v); quiero 1 y 10000", n, precio, err)
	}
}

func TestHTTPSubirLista_Errores_RF49(t *testing.T) {
	a := nuevaAPI(t, true)
	casos := []struct {
		nombre   string
		archivo  []byte
		codigo   int
		contiene string
	}{
		{"excel nuevo", []byte("PK\x03\x04resto"), http.StatusBadRequest, "Guardalo como CSV"},
		{"excel viejo", []byte("\xD0\xCF\x11\xE0resto"), http.StatusBadRequest, "Guardalo como CSV"},
		{"sin columnas", []byte("producto;importe\nYerba;100\n"), http.StatusBadRequest, "«nombre» y «precio»"},
		{"vacío", []byte(""), http.StatusBadRequest, "vacío"},
		{"muy grande", bytes.Repeat([]byte("a"), 11<<20), http.StatusRequestEntityTooLarge, "tamaño"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			r := a.pedirMultipart("/api/productos/importar", "x", c.archivo, "")
			if r.codigo != c.codigo || !bytes.Contains(r.cuerpo, []byte(c.contiene)) {
				t.Fatalf("= %d %.200s; quiero %d con %q", r.codigo, r.cuerpo, c.codigo, c.contiene)
			}
		})
	}
}
