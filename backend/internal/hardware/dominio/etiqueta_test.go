// RF-15 @PC-1 HU-06 (T-PC1-20, 02-plan.md "Diseño > Etiqueta 80 mm", huecos
// 10–12): etiqueta de góndola en la TM-T20II. Un corte por etiqueta; todo
// centrado; nombre en negrita (2 renglones como máximo, por palabra); precio
// con doble alto y doble ancho; en PESABLE "$x/kg" grande y "$y/100 g"
// normal (precio_kg/10, mitad lejos de cero); "Precio al dd/mm/aaaa" con
// precio_actualizado_en en Buenos Aires; al final el código de barras si hay
// uno (EAN-13/EAN-8). PC858; 42 y 48 columnas.
//
// Contrato que asumen estas pruebas (hardware/dominio):
//
//	type DatosEtiqueta struct {
//		Nombre              string
//		Pesable             bool
//		PrecioCentavos      dinero.Centavos // NORMAL: precio de venta; PESABLE: precio por kg
//		CodigoBarras        string          // EAN ya elegido por catálogo; "" = sin barra
//		PrecioActualizadoEn time.Time
//	}
//	func ComponerEtiqueta(d DatosEtiqueta, columnas int) ([]Linea, error) // ErrColumnasInvalidas
//	func ImpresoEtiqueta(d DatosEtiqueta, columnas int) ([]byte, error)   // CodificarLineas(ComponerEtiqueta)
//
// Golden: a diferencia de los tickets, el volcado .txt de las etiquetas se
// escribió A MANO y es la especificación. -actualizar solo escribe el .bin, y
// solo si el volcado de lo generado es igual al .txt:
//
//	go test ./internal/hardware/dominio -run TestComponerEtiqueta_Golden -args -actualizar
//
// Para cambiar el diseño, primero se edita el .txt (cambio visible en la
// revisión) y después se regenera el .bin.
package dominio_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/shared/dinero"
)

// Fechas de precio: 07/12 00:00 en Buenos Aires es 03:00 UTC.
var (
	precioAl07 = time.Date(2026, 12, 7, 3, 0, 0, 0, time.UTC) // 07/12/2026 00:00 en Buenos Aires
	precioAl06 = time.Date(2026, 12, 7, 2, 0, 0, 0, time.UTC) // 06/12/2026 23:00 en Buenos Aires
)

// etiquetaNormal: Bebidas, EAN-13 válido; el nombre ocupa 2 renglones a 42 y 1 a 48.
func etiquetaNormal() dominio.DatosEtiqueta {
	return dominio.DatosEtiqueta{
		Nombre:              "Gaseosa Coca-Cola sabor original botella 2,25 L",
		PrecioCentavos:      330_000,
		CodigoBarras:        "7790000000010",
		PrecioActualizadoEn: precioAl07,
	}
}

// etiquetaPesable: fiambre a $12.345,05/kg → $1.234,51/100 g (123.450,5 → 123.451).
func etiquetaPesable() dominio.DatosEtiqueta {
	return dominio.DatosEtiqueta{
		Nombre:              "Jamón cocido natural feteado",
		Pesable:             true,
		PrecioCentavos:      1_234_505,
		PrecioActualizadoEn: precioAl06,
	}
}

// etiquetaSinEAN: nombre de 3 renglones que se corta en 2, sin código de barras.
func etiquetaSinEAN() dominio.DatosEtiqueta {
	return dominio.DatosEtiqueta{
		Nombre:              "Fideos tirabuzón de sémola Don Vicente paquete económico familiar de 500 g con huevo y espinaca",
		PrecioCentavos:      125_000,
		PrecioActualizadoEn: precioAl07,
	}
}

// RF-15 HU-06: bytes exactos contra testdata/escpos/etiqueta-*.{bin,txt}.
func TestComponerEtiqueta_Golden(t *testing.T) {
	casos := []struct {
		nombre string
		datos  func() dominio.DatosEtiqueta
		n      int
	}{
		{"etiqueta-normal-42", etiquetaNormal, 42},
		{"etiqueta-normal-48", etiquetaNormal, 48},
		{"etiqueta-pesable-42", etiquetaPesable, 42},
		{"etiqueta-pesable-48", etiquetaPesable, 48},
		{"etiqueta-sin-ean-42", etiquetaSinEAN, 42},
		{"etiqueta-sin-ean-48", etiquetaSinEAN, 48},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.ImpresoEtiqueta(c.datos(), c.n)
			if err != nil {
				t.Fatalf("ImpresoEtiqueta: %v", err)
			}
			if !bytes.HasPrefix(got, prefijoTicket) || !bytes.HasSuffix(got, cmdCorte) || bytes.Count(got, cmdCorte) != 1 {
				t.Errorf("tiene que empezar con ESC @ ESC t 19 y terminar con un solo corte:\n%s", volcar(got))
			}
			if bytes.Contains(got, prefijoPulso) {
				t.Errorf("la etiqueta no abre el cajón:\n%s", volcar(got))
			}

			rutaTxt := filepath.Join(dirEscpos, c.nombre+".txt")
			rutaBin := filepath.Join(dirEscpos, c.nombre+".bin")
			txt, err := os.ReadFile(rutaTxt)
			if err != nil {
				t.Fatalf("falta el volcado escrito a mano %s: %v", rutaTxt, err)
			}
			if v := volcar(got); v != string(txt) {
				t.Fatalf("lo generado no es el volcado esperado %s.\n%s", rutaTxt, diferenciaVolcados(v, string(txt)))
			}
			if *actualizar {
				if err := os.WriteFile(rutaBin, got, 0o644); err != nil {
					t.Fatal(err)
				}
				t.Logf("escrito %s (igual al volcado de %s)", rutaBin, rutaTxt)
			}
			want, err := os.ReadFile(rutaBin)
			if err != nil {
				t.Fatalf("falta %s; generalo con -args -actualizar: %v", rutaBin, err)
			}
			if volcar(want) != string(txt) {
				t.Errorf("%s no es el volcado de %s", rutaTxt, rutaBin)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("bytes distintos del golden %s.\n%s", rutaBin, diferenciaVolcados(volcar(got), volcar(want)))
			}
		})
	}
}

// textos devuelve el texto de cada línea (sin las de barras) y las barras.
func textos(ls []dominio.Linea) (txt []string, barras []string) {
	for _, l := range ls {
		if l.Barras != "" {
			barras = append(barras, l.Barras)
			continue
		}
		txt = append(txt, l.Texto)
	}
	return txt, barras
}

func contieneTexto(ls []string, s string) bool {
	for _, l := range ls {
		if l == s {
			return true
		}
	}
	return false
}

// RF-15 hueco 12: $/100 g = precio_kg / 10, al centavo, mitad lejos de cero.
func TestComponerEtiqueta_PrecioPor100g(t *testing.T) {
	casos := []struct {
		kg             dinero.Centavos
		porKg, por100g string
	}{
		{1_234_500, "$12.345,00/kg", "$1.234,50/100 g"},
		{1_234_505, "$12.345,05/kg", "$1.234,51/100 g"}, // 123.450,5 → 123.451
		{1_234_504, "$12.345,04/kg", "$1.234,50/100 g"}, // 123.450,4 → 123.450
		{1_200_000, "$12.000,00/kg", "$1.200,00/100 g"}, // HU-02: jamón a $12.000/kg
		{5, "$0,05/kg", "$0,01/100 g"},                  // 0,5 → 1
	}
	for _, c := range casos {
		for _, n := range []int{42, 48} {
			d := etiquetaPesable()
			d.PrecioCentavos = c.kg
			ls, err := dominio.ComponerEtiqueta(d, n)
			if err != nil {
				t.Fatalf("ComponerEtiqueta(%d, %d): %v", c.kg, n, err)
			}
			txt, _ := textos(ls)
			if !contieneTexto(txt, c.porKg) || !contieneTexto(txt, c.por100g) {
				t.Errorf("precio_kg %d a %d col: líneas %q; quiero %q y %q", c.kg, n, txt, c.porKg, c.por100g)
			}
			for _, l := range ls {
				if l.Texto == c.porKg && !(l.DobleAlto && l.DobleAncho) {
					t.Errorf("%q tiene que ir con doble alto y ancho", c.porKg)
				}
				if l.Texto == c.por100g && (l.DobleAlto || l.DobleAncho) {
					t.Errorf("%q va en tamaño normal", c.por100g)
				}
			}
		}
	}
}

// RF-15 hueco 11: $/kg y $/100 g solo en PESABLE; el normal lleva el precio solo.
func TestComponerEtiqueta_NormalSinKg(t *testing.T) {
	ls, err := dominio.ComponerEtiqueta(etiquetaNormal(), 48)
	if err != nil {
		t.Fatal(err)
	}
	txt, _ := textos(ls)
	if !contieneTexto(txt, "$3.300,00") {
		t.Errorf("falta el precio $3.300,00: %q", txt)
	}
	for _, s := range txt {
		if strings.Contains(s, "/kg") || strings.Contains(s, "/100 g") {
			t.Errorf("un NORMAL no lleva %q", s)
		}
	}
}

// RF-15: fecha del precio en Buenos Aires (CLAUDE.md "Fechas").
func TestComponerEtiqueta_FechaBuenosAires(t *testing.T) {
	for _, c := range []struct {
		en   time.Time
		want string
	}{
		{precioAl07, "Precio al 07/12/2026"},
		{precioAl06, "Precio al 06/12/2026"},
	} {
		d := etiquetaNormal()
		d.PrecioActualizadoEn = c.en
		ls, err := dominio.ComponerEtiqueta(d, 42)
		if err != nil {
			t.Fatal(err)
		}
		if txt, _ := textos(ls); !contieneTexto(txt, c.want) {
			t.Errorf("%s: líneas %q; quiero %q", c.en.Format(time.RFC3339), txt, c.want)
		}
	}
}

// RF-15 hueco 10: barra con el EAN que viene (EAN-13 o EAN-8); sin EAN, sin barra.
func TestComponerEtiqueta_Barras(t *testing.T) {
	for _, c := range []struct {
		nombre, codigo string
		want           []string
	}{
		{"EAN-13", "7790000000010", []string{"7790000000010"}},
		{"EAN-8", "96385074", []string{"96385074"}},
		{"sin EAN", "", nil},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			d := etiquetaNormal()
			d.CodigoBarras = c.codigo
			ls, err := dominio.ComponerEtiqueta(d, 48)
			if err != nil {
				t.Fatal(err)
			}
			_, barras := textos(ls)
			if strings.Join(barras, ",") != strings.Join(c.want, ",") {
				t.Errorf("barras = %q; quiero %q", barras, c.want)
			}
			if len(c.want) > 0 && (len(ls) == 0 || ls[len(ls)-1].Barras != c.codigo) {
				t.Errorf("la barra va al final de la etiqueta")
			}
		})
	}
}

// RF-15: ninguna línea pasa el ancho; las de doble ancho, la mitad.
func TestComponerEtiqueta_Ancho(t *testing.T) {
	grande := dominio.DatosEtiqueta{
		Nombre: strings.Repeat("Ñandú ", 30), Pesable: true,
		PrecioCentavos: dinero.MaxImporteCentavos, PrecioActualizadoEn: precioAl07,
	}
	for _, d := range []dominio.DatosEtiqueta{etiquetaNormal(), etiquetaPesable(), etiquetaSinEAN(), grande} {
		for _, n := range []int{42, 48} {
			ls, err := dominio.ComponerEtiqueta(d, n)
			if err != nil {
				t.Fatal(err)
			}
			nombre := 0
			for _, l := range ls {
				max := n
				if l.DobleAncho {
					max = n / 2
				}
				if utf8.RuneCountInString(l.Texto) > max {
					t.Errorf("%d col: %q pasa de %d", n, l.Texto, max)
				}
				if l.Negrita {
					nombre++
				}
				if l.Alineacion != dominio.AlinearCentro && l.Texto != "" {
					t.Errorf("%q tiene que ir centrada", l.Texto)
				}
			}
			if nombre < 1 || nombre > 2 {
				t.Errorf("%d col: el nombre ocupa %d renglones en negrita; quiero 1 o 2", n, nombre)
			}
		}
	}
}

// RF-15: solo 42 o 48 columnas.
func TestComponerEtiqueta_Columnas(t *testing.T) {
	for _, n := range []int{0, 40, 47, 80} {
		if _, err := dominio.ComponerEtiqueta(etiquetaNormal(), n); !errors.Is(err, dominio.ErrColumnasInvalidas) {
			t.Errorf("ComponerEtiqueta(%d) err = %v; quiero ErrColumnasInvalidas", n, err)
		}
		if _, err := dominio.ImpresoEtiqueta(etiquetaNormal(), n); !errors.Is(err, dominio.ErrColumnasInvalidas) {
			t.Errorf("ImpresoEtiqueta(%d) err = %v; quiero ErrColumnasInvalidas", n, err)
		}
	}
}

// RF-15 (P-Etiquetas): el precio por litro sale debajo del precio.
func TestComponerEtiqueta_PorMedida(t *testing.T) {
	ls, err := dominio.ComponerEtiqueta(dominio.DatosEtiqueta{Nombre: "Coca", PrecioCentavos: 395000,
		PorMedidaCentavos: 175556, Medida: "litro", PrecioActualizadoEn: time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if len(ls) < 3 || ls[2].Texto != "$1.755,56 por litro" {
		t.Errorf("renglones = %+v", ls)
	}
}
