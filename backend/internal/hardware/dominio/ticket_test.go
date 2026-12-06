// RF-04 11.1 RN-13 RF-47: contenido del ticket no fiscal de PC-1. Datos del
// comercio (el que falta no tiene línea), fecha y hora de Buenos Aires
// (dd/mm/aaaa hh:mm), "Ticket Nº", operador, ítems (descripción en hasta dos
// líneas; "3 x $1.000,00" o "0,350 kg x $8.000,00/kg"; importe tal cual, sin
// recalcular, RN-06), ajustes, total en negrita y doble alto, pagos por medio
// y vuelto, cliente y saldo si es fiado, "REIMPRESIÓN" y la leyenda
// "Documento no válido como factura". Importes con dinero.FormatearImpreso.
// CP-04 @PC-1 HU-04 "Venta en efectivo offline sin imprimir". T-PC1-17.
package dominio_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"pos/backend/internal/hardware/dominio"
)

func componer(t *testing.T, d dominio.DatosTicket, columnas int) []dominio.Linea {
	t.Helper()
	lineas, err := dominio.ComponerTicket(d, columnas)
	if err != nil {
		t.Fatalf("ComponerTicket(%d): %v", columnas, err)
	}
	return lineas
}

func mostrar(lineas []dominio.Linea) string {
	var sb strings.Builder
	for i, l := range lineas {
		fmt.Fprintf(&sb, "%2d %+v\n", i, l)
	}
	return sb.String()
}

func compararLineas(t *testing.T, got, want []dominio.Linea) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("líneas:\n%s\nquiero:\n%s", mostrar(got), mostrar(want))
	}
}

func indiceTexto(lineas []dominio.Linea, texto string) int {
	return slices.IndexFunc(lineas, func(l dominio.Linea) bool { return l.Texto == texto })
}

// cp04 son las líneas completas de CP-04 a n columnas.
func cp04(n int) []dominio.Linea {
	return []dominio.Linea{
		{Texto: "Almacén La Esquina", Alineacion: dominio.AlinearCentro, Negrita: true},
		centro("Av. Siempre Viva 742"),
		centro("Tel. 11 4444-5555"),
		separador(n),
		izq(fila("Ticket Nº 123", "05/12/2026 14:30", n)),
		izq("Operador: Dueño"),
		separador(n),
		izq("Leche La Serenísima 1 L"),
		izq(fila("  3 x $1.000,00", "$3.000,00", n)),
		izq("Galletitas Criollitas"),
		izq(fila("  1 x $1.950,00", "$1.950,00", n)),
		separador(n),
		{Texto: fila("TOTAL", "$4.950,00", n), Negrita: true, DobleAlto: true},
		izq(fila("Efectivo", "$5.000,00", n)),
		izq(fila("Vuelto", "$50,00", n)),
		separador(n),
		centro("Documento no válido como factura"),
	}
}

// RF-04 11.1 CP-04 @PC-1 HU-04
func TestComponerTicket_Lineas(t *testing.T) {
	t.Run("CP-04 efectivo con vuelto, 48 columnas", func(t *testing.T) {
		compararLineas(t, componer(t, datosEfectivoVuelto(), 48), cp04(48))
	})

	t.Run("CP-04 a 42 columnas", func(t *testing.T) {
		compararLineas(t, componer(t, datosEfectivoVuelto(), 42), cp04(42))
	})

	t.Run("pesables: kg con tres decimales y precio por kg; importe sin recalcular (RN-06)", func(t *testing.T) {
		got := componer(t, datosPesable(), 48)
		want := []dominio.Linea{
			izq("Queso Cremoso"),
			izq(fila("  0,350 kg x $8.000,00/kg", "$2.800,00", 48)),
			izq("Jamón Cocido"),
			izq(fila("  0,083 kg x $12.000,00/kg", "$1.000,00", 48)), // 83 g a $12.000 serían $996: se imprime $1.000
		}
		i := indiceTexto(got, "Queso Cremoso")
		if i < 0 || i+len(want) > len(got) || !slices.Equal(got[i:i+len(want)], want) {
			t.Errorf("ítems pesables:\n%s\nquiero:\n%s", mostrar(got), mostrar(want))
		}
		if indiceTexto(got, fila("Efectivo", "$3.800,00", 48)) < 0 {
			t.Errorf("sin RecibidoCentavos se imprime el monto del pago:\n%s", mostrar(got))
		}
		if slices.ContainsFunc(got, func(l dominio.Linea) bool { return strings.HasPrefix(l.Texto, "Vuelto") }) {
			t.Errorf("sin vuelto no va la línea Vuelto:\n%s", mostrar(got))
		}
	})

	t.Run("descripción larga: hasta dos líneas cortadas por palabra", func(t *testing.T) {
		d := datosEfectivoVuelto()
		d.Items[0].Descripcion = "Queso Cremoso La Paulina Horma Entera Fraccionado Al Vacío Premium Extra Seleccionado Especial"
		for _, c := range []struct {
			columnas int
			l1, l2   string
		}{
			{48, "Queso Cremoso La Paulina Horma Entera", "Fraccionado Al Vacío Premium Extra Seleccionado"},
			{42, "Queso Cremoso La Paulina Horma Entera", "Fraccionado Al Vacío Premium Extra"},
		} {
			got := componer(t, d, c.columnas)
			want := []dominio.Linea{izq(c.l1), izq(c.l2), izq(fila("  3 x $1.000,00", "$3.000,00", c.columnas))}
			i := indiceTexto(got, c.l1)
			if i < 0 || i+3 > len(got) || !slices.Equal(got[i:i+3], want) {
				t.Errorf("%d columnas:\n%s\nquiero:\n%s", c.columnas, mostrar(got), mostrar(want))
			}
		}
	})

	t.Run("palabra más larga que el ancho: se corta a N columnas", func(t *testing.T) {
		d := datosEfectivoVuelto()
		d.Items[0].Descripcion = strings.Repeat("A", 60) + " Z"
		got := componer(t, d, 48)
		want := []dominio.Linea{izq(strings.Repeat("A", 48)), izq(strings.Repeat("A", 12) + " Z")}
		i := indiceTexto(got, strings.Repeat("A", 48))
		if i < 0 || i+2 > len(got) || !slices.Equal(got[i:i+2], want) {
			t.Errorf("líneas:\n%s\nquiero:\n%s", mostrar(got), mostrar(want))
		}
	})

	t.Run("espacios de más en la descripción no cuentan", func(t *testing.T) {
		d := datosEfectivoVuelto()
		d.Items[1].Descripcion = "  Galletitas   Criollitas "
		got := componer(t, d, 48)
		if indiceTexto(got, "Galletitas Criollitas") < 0 {
			t.Errorf("descripción normalizada:\n%s", mostrar(got))
		}
	})

	t.Run("hora de Buenos Aires: 02:15 UTC es 23:15 del día anterior", func(t *testing.T) {
		d := datosEfectivoVuelto()
		d.FechaHora = time.Date(2026, 12, 6, 2, 15, 0, 0, time.UTC)
		got := componer(t, d, 48)
		if indiceTexto(got, fila("Ticket Nº 123", "05/12/2026 23:15", 48)) < 0 {
			t.Errorf("fecha en Buenos Aires:\n%s", mostrar(got))
		}
	})

	t.Run("la hora no depende de la zona del time.Time recibido", func(t *testing.T) {
		d := datosEfectivoVuelto()
		d.FechaHora = confirmada.In(time.FixedZone("UTC+9", 9*3600))
		compararLineas(t, componer(t, d, 48), cp04(48))
	})

	t.Run("comercio incompleto: el dato que falta no tiene línea", func(t *testing.T) {
		d := datosEfectivoVuelto()
		d.Comercio = dominio.Comercio{NombreFantasia: "Almacén La Esquina", Telefono: "   "}
		got := componer(t, d, 48)
		want := []dominio.Linea{
			{Texto: "Almacén La Esquina", Alineacion: dominio.AlinearCentro, Negrita: true},
			separador(48),
			izq(fila("Ticket Nº 123", "05/12/2026 14:30", 48)),
		}
		if len(got) < 3 || !slices.Equal(got[:3], want) {
			t.Errorf("encabezado:\n%s\nquiero:\n%s", mostrar(got), mostrar(want))
		}

		d.Comercio = dominio.Comercio{Direccion: "Av. Siempre Viva 742"}
		got = componer(t, d, 48)
		if len(got) < 2 || got[0] != centro("Av. Siempre Viva 742") || got[1] != separador(48) {
			t.Errorf("solo dirección:\n%s", mostrar(got))
		}

		d.Comercio = dominio.Comercio{}
		got = componer(t, d, 48)
		if len(got) < 2 || got[0] != separador(48) || got[1] != izq(fila("Ticket Nº 123", "05/12/2026 14:30", 48)) {
			t.Errorf("sin datos del comercio:\n%s", mostrar(got))
		}
	})

	t.Run("sin operador no hay línea Operador", func(t *testing.T) {
		d := datosEfectivoVuelto()
		d.Operador = ""
		got := componer(t, d, 48)
		if slices.ContainsFunc(got, func(l dominio.Linea) bool { return strings.HasPrefix(l.Texto, "Operador") }) {
			t.Errorf("líneas:\n%s", mostrar(got))
		}
	})

	t.Run("ajustes: después de los ítems y antes del total", func(t *testing.T) {
		got := componer(t, datosMixto(), 48)
		ajuste := indiceTexto(got, fila("Descuento 10%", "-$500,00", 48))
		ultimoItem := indiceTexto(got, fila("  1 x $3.200,00", "$3.200,00", 48))
		total := indiceTexto(got, fila("TOTAL", "$4.500,00", 48))
		if ajuste < 0 || ultimoItem < 0 || total < 0 || !(ultimoItem < ajuste && ajuste < total) {
			t.Errorf("orden ítem %d, ajuste %d, total %d:\n%s", ultimoItem, ajuste, total, mostrar(got))
		}
		if total >= 0 && (got[total-1] != separador(48) || got[total-2].Texto != fila("Descuento 10%", "-$500,00", 48)) {
			t.Errorf("el ajuste va justo antes del separador del total:\n%s", mostrar(got))
		}
	})

	t.Run("fiado: medio, cliente y saldo después de la venta", func(t *testing.T) {
		got := componer(t, datosFiado(), 48)
		n := len(got)
		want := []dominio.Linea{
			{Texto: fila("TOTAL", "$6.900,00", 48), Negrita: true, DobleAlto: true},
			izq(fila("Fiado", "$6.900,00", 48)),
			izq("Cliente: María Gómez"),
			izq(fila("Saldo", "$18.400,00", 48)),
			separador(48),
			centro("Documento no válido como factura"),
		}
		if n < len(want) || !slices.Equal(got[n-len(want):], want) {
			t.Errorf("pie:\n%s\nquiero:\n%s", mostrar(got), mostrar(want))
		}
		if indiceTexto(got, "Operador: Lucía") < 0 {
			t.Errorf("operador:\n%s", mostrar(got))
		}
	})

	t.Run("mixto efectivo + fiado: pagos en orden, cliente y saldo", func(t *testing.T) {
		got := componer(t, datosMixto(), 48)
		n := len(got)
		want := []dominio.Linea{
			{Texto: fila("TOTAL", "$4.500,00", 48), Negrita: true, DobleAlto: true},
			izq(fila("Efectivo", "$3.000,00", 48)),
			izq(fila("Fiado", "$1.500,00", 48)),
			izq("Cliente: Juan Pérez"),
			izq(fila("Saldo", "$1.500,00", 48)),
			separador(48),
			centro("Documento no válido como factura"),
		}
		if n < len(want) || !slices.Equal(got[n-len(want):], want) {
			t.Errorf("pie:\n%s\nquiero:\n%s", mostrar(got), mostrar(want))
		}
	})

	t.Run("saldo a favor del cliente se imprime negativo", func(t *testing.T) {
		d := datosFiado()
		d.Cliente.SaldoCentavos = -3000
		got := componer(t, d, 48)
		if indiceTexto(got, fila("Saldo", "-$30,00", 48)) < 0 {
			t.Errorf("saldo negativo:\n%s", mostrar(got))
		}
	})

	t.Run("REIMPRESIÓN después del encabezado, con la fecha original (RF-47)", func(t *testing.T) {
		got := componer(t, datosReimpresion(), 48)
		want := slices.Insert(cp04(48), 3, dominio.Linea{Texto: "REIMPRESIÓN", Alineacion: dominio.AlinearCentro, Negrita: true})
		compararLineas(t, got, want)
	})

	t.Run("la primera impresión no dice REIMPRESIÓN", func(t *testing.T) {
		if got := componer(t, datosEfectivoVuelto(), 48); indiceTexto(got, "REIMPRESIÓN") >= 0 {
			t.Errorf("líneas:\n%s", mostrar(got))
		}
	})

	t.Run("columnas inválidas", func(t *testing.T) {
		for _, n := range []int{0, -48, 32, 40, 44, 80} {
			if _, err := dominio.ComponerTicket(datosEfectivoVuelto(), n); !errors.Is(err, dominio.ErrColumnasInvalidas) {
				t.Errorf("ComponerTicket(%d) err = %v; quiero ErrColumnasInvalidas", n, err)
			}
		}
	})
}

// RF-04 11.1: ninguna línea pasa del ancho (contado en caracteres, no en
// bytes), aun con datos muy largos o con caracteres fuera de PC858.
func TestComponerTicket_AnchoMaximo(t *testing.T) {
	largo := strings.Repeat("Ñandú cerámica ", 10)
	d := datosMixto()
	d.Comercio = dominio.Comercio{NombreFantasia: largo, Direccion: largo, Telefono: largo}
	d.Operador = largo
	d.Items = append(d.Items, dominio.ItemTicket{Descripcion: largo + "😀", CantidadMilesimas: 999000, PrecioUnitarioCentavos: 9_999_999_999, ImporteCentavos: 9_999_999_999})
	d.Ajustes = append(d.Ajustes, dominio.AjusteTicket{Descripcion: largo, ImporteCentavos: -9_999_999_999})
	d.Pagos[1].Medio = largo
	d.Cliente.Nombre = largo
	d.NumeroTicket = 9_999_999_999
	for _, reimpresion := range []bool{false, true} {
		d.Reimpresion = reimpresion
		for _, n := range []int{42, 48} {
			for i, l := range componer(t, d, n) {
				if c := utf8.RuneCountInString(l.Texto); c > n {
					t.Errorf("%d columnas, línea %d: %d caracteres > %d: %q", n, i, c, n, l.Texto)
				}
			}
		}
	}
}
