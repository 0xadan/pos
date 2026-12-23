package http_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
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

// RNF-12: los importes de una planilla se leen a la argentina («1.200» son mil doscientos); lo ambiguo es un error.
func TestHTTPSubirLista_ImportesArgentinos_RF49(t *testing.T) {
	a := nuevaAPI(t, true)
	csv := "nombre;precio;costo;iva\n" +
		"A;1.200;1.000;21\n" +
		"B;1.200,50;;\n" +
		"C;$ 980;$ 500;\n" +
		"D;$ 1200;;\n" +
		"E;3500.50;;\n" +
		"F;3500,50;;\n" +
		"G;1,200.50;;\n" +
		"H;1.2000;;\n" +
		"I;100;1,000.5;\n"
	r := a.pedirMultipart("/api/productos/importar", "l.csv", []byte(csv), "")
	var l listaSubida
	if err := json.Unmarshal(r.cuerpo, &l); r.codigo != http.StatusOK || err != nil {
		t.Fatalf("= %d %s", r.codigo, r.cuerpo)
	}
	if l.Productos != 6 || l.ConError != 3 {
		t.Fatalf("= %+v; quiero 6 productos y 3 errores", l)
	}
	quiero := map[string][2]int64{"A": {120_000, 121_000}, "B": {120_050, 0}, "C": {98_000, 50_000},
		"D": {120_000, 0}, "E": {350_050, 0}, "F": {350_050, 0}}
	for nombre, q := range quiero {
		var precio, costo int64
		if err := a.base.Lector().QueryRowContext(t.Context(),
			"SELECT precio_venta_centavos, costo_centavos FROM producto WHERE nombre = ?", nombre).Scan(&precio, &costo); err != nil {
			t.Fatal(err)
		}
		if precio != q[0] || costo != q[1] {
			t.Errorf("%s: precio %d, costo %d; quiero %d y %d", nombre, precio, costo, q[0], q[1])
		}
	}
}

// Más de 20.000 filas: 413 sin cargar nada.
func TestHTTPSubirLista_DemasiadasFilas_RF49(t *testing.T) {
	a := nuevaAPI(t, true)
	var b bytes.Buffer
	b.WriteString("nombre;precio\n")
	for i := range 20_001 {
		fmt.Fprintf(&b, "P%d;100\n", i)
	}
	r := a.pedirMultipart("/api/productos/importar", "l.csv", b.Bytes(), "")
	if r.codigo != http.StatusRequestEntityTooLarge || !bytes.Contains(r.cuerpo, []byte("20.000 filas")) {
		t.Fatalf("= %d %.200s", r.codigo, r.cuerpo)
	}
	var n int
	if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM producto WHERE tipo = 'NORMAL'").Scan(&n); err != nil || n != 0 {
		t.Fatalf("productos = %d (%v); quiero 0", n, err)
	}
}

// Mismo nombre sin código y distinto precio: las dos filas van a errores; no se elige una.
func TestHTTPSubirLista_NombreRepetidoConOtroPrecio_RF49(t *testing.T) {
	a := nuevaAPI(t, true)
	r := a.pedirMultipart("/api/productos/importar", "l.csv", []byte("nombre;precio\nPan;100\nLeche;50\n pan ;200\nLeche;50\n"), "")
	var l listaSubida
	if err := json.Unmarshal(r.cuerpo, &l); r.codigo != http.StatusOK || err != nil {
		t.Fatalf("= %d %s", r.codigo, r.cuerpo)
	}
	if l.Productos != 1 || l.Duplicados != 1 || l.ConError != 2 || len(l.Errores) != 2 ||
		l.Errores[0].Fila != 2 || l.Errores[1].Fila != 4 || !strings.Contains(l.Errores[0].Mensaje, "precios distintos") {
		t.Fatalf("= %+v", l)
	}
}

// Un producto cargado sin código que después viene con código de barras no se duplica.
func TestHTTPSubirLista_LlegaElCodigoDeBarras_RF49(t *testing.T) {
	a := nuevaAPI(t, true)
	a.pedirMultipart("/api/productos/importar", "a.csv", []byte("nombre;precio\nYerba;100\n"), "")
	con := []byte("nombre;precio;barra;referencia\nYerba;100;7790001000014;\nYerba;120;7790001000021;\n")
	for i, quiero := range [][2]int{{1, 1}, {0, 2}} {
		r := a.pedirMultipart("/api/productos/importar", "b.csv", con, "")
		var l listaSubida
		if err := json.Unmarshal(r.cuerpo, &l); r.codigo != http.StatusOK || err != nil {
			t.Fatalf("= %d %s", r.codigo, r.cuerpo)
		}
		if l.Productos != quiero[0] || l.SinCambios != quiero[1] {
			t.Fatalf("subida %d = %+v; quiero %d altas y %d sin cambios", i, l, quiero[0], quiero[1])
		}
	}
}
