// Ayudas de las pruebas del dominio de hardware (T-PC1-17, tanda 1):
// datos de ejemplo con los números del documento maestro (CP-04: venta de
// $4.950, paga $5.000, vuelto $50), tabla PC858 de referencia y volcado
// legible de bytes ESC/POS. RF-04 RF-39 RNF-05 11.1.
package dominio_test

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/hardware/dominio"
)

// pc858Alto es la página de códigos PC858 (CP850 con € en 0xD5) de 0x80 a
// 0xFF, tomada del códec cp858 de Python, no del código de producción.
var pc858Alto = [128]rune{
	0x00C7, 0x00FC, 0x00E9, 0x00E2, 0x00E4, 0x00E0, 0x00E5, 0x00E7, // 0x80
	0x00EA, 0x00EB, 0x00E8, 0x00EF, 0x00EE, 0x00EC, 0x00C4, 0x00C5, // 0x88
	0x00C9, 0x00E6, 0x00C6, 0x00F4, 0x00F6, 0x00F2, 0x00FB, 0x00F9, // 0x90
	0x00FF, 0x00D6, 0x00DC, 0x00F8, 0x00A3, 0x00D8, 0x00D7, 0x0192, // 0x98
	0x00E1, 0x00ED, 0x00F3, 0x00FA, 0x00F1, 0x00D1, 0x00AA, 0x00BA, // 0xA0
	0x00BF, 0x00AE, 0x00AC, 0x00BD, 0x00BC, 0x00A1, 0x00AB, 0x00BB, // 0xA8
	0x2591, 0x2592, 0x2593, 0x2502, 0x2524, 0x00C1, 0x00C2, 0x00C0, // 0xB0
	0x00A9, 0x2563, 0x2551, 0x2557, 0x255D, 0x00A2, 0x00A5, 0x2510, // 0xB8
	0x2514, 0x2534, 0x252C, 0x251C, 0x2500, 0x253C, 0x00E3, 0x00C3, // 0xC0
	0x255A, 0x2554, 0x2569, 0x2566, 0x2560, 0x2550, 0x256C, 0x00A4, // 0xC8
	0x00F0, 0x00D0, 0x00CA, 0x00CB, 0x00C8, 0x20AC, 0x00CD, 0x00CE, // 0xD0
	0x00CF, 0x2518, 0x250C, 0x2588, 0x2584, 0x00A6, 0x00CC, 0x2580, // 0xD8
	0x00D3, 0x00DF, 0x00D4, 0x00D2, 0x00F5, 0x00D5, 0x00B5, 0x00FE, // 0xE0
	0x00DE, 0x00DA, 0x00DB, 0x00D9, 0x00FD, 0x00DD, 0x00AF, 0x00B4, // 0xE8
	0x00AD, 0x00B1, 0x2017, 0x00BE, 0x00B6, 0x00A7, 0x00F7, 0x00B8, // 0xF0
	0x00B0, 0x00A8, 0x00B7, 0x00B9, 0x00B3, 0x00B2, 0x25A0, 0x00A0, // 0xF8
}

// pc858Ref codifica s con la tabla de referencia; panic si hay un carácter
// que no está (solo se usa con textos escritos a mano en las pruebas).
func pc858Ref(s string) []byte {
	out := make([]byte, 0, len(s))
	for _, r := range s {
		if (r >= 0x20 && r < 0x7F) || r == '\n' {
			out = append(out, byte(r))
			continue
		}
		ok := false
		for i, x := range pc858Alto {
			if x == r {
				out = append(out, byte(0x80+i))
				ok = true
				break
			}
		}
		if !ok {
			panic(fmt.Sprintf("pc858Ref: %q no está en PC858", r))
		}
	}
	return out
}

// Comandos ESC/POS fijados por el plan (02-plan.md, Diseño) y la referencia
// de Epson para la TM-T20II (01-analisis.md, Investigación).
var (
	cmdInit       = []byte{0x1B, 0x40}             // ESC @
	cmdPC858      = []byte{0x1B, 0x74, 19}         // ESC t 19
	cmdCorte      = []byte{0x1D, 0x56, 66, 0}      // GS V 66 0: avance al corte + corte parcial
	cmdPulsoPin2  = []byte{0x1B, 0x70, 0, 25, 250} // ESC p 0 25 250: 50 ms encendido, 500 ms apagado
	cmdPulsoPin5  = []byte{0x1B, 0x70, 1, 25, 250} // ESC p 1 25 250
	prefijoPulso  = []byte{0x1B, 0x70}
	prefijoTicket = append(append([]byte{}, cmdInit...), cmdPC858...)
)

// volcar devuelve una versión legible de bytes ESC/POS: comandos entre
// corchetes, texto decodificado de PC858, un renglón por LF y los bytes
// desconocidos como <xx>. El mismo formato tienen los .txt de testdata/escpos.
func volcar(b []byte) string {
	var sb strings.Builder
	arg := func(i, n int) ([]byte, bool) {
		if i+n > len(b) {
			return nil, false
		}
		return b[i : i+n], true
	}
	for i := 0; i < len(b); {
		c := b[i]
		switch {
		case c == 0x1B && i+1 < len(b):
			switch b[i+1] {
			case 0x40:
				sb.WriteString("[ESC @]")
				i += 2
				continue
			case 0x74, 0x61, 0x45, 0x64:
				if a, ok := arg(i+2, 1); ok {
					fmt.Fprintf(&sb, "[ESC %c %d]", b[i+1], a[0])
					i += 3
					continue
				}
			case 0x70:
				if a, ok := arg(i+2, 3); ok {
					fmt.Fprintf(&sb, "[ESC p %d %d %d]", a[0], a[1], a[2])
					i += 5
					continue
				}
			}
		case c == 0x1D && i+1 < len(b):
			switch b[i+1] {
			case 0x21:
				if a, ok := arg(i+2, 1); ok {
					fmt.Fprintf(&sb, "[GS ! %d]", a[0])
					i += 3
					continue
				}
			case 0x42: // T-NUE-161: GS B (texto invertido)
				if a, ok := arg(i+2, 1); ok {
					fmt.Fprintf(&sb, "[GS B %d]", a[0])
					i += 3
					continue
				}
			case 0x56:
				if a, ok := arg(i+2, 2); ok && a[0] == 66 {
					fmt.Fprintf(&sb, "[GS V 66 %d]", a[1])
					i += 4
					continue
				}
			case 0x68, 0x77, 0x48: // T-PC1-20: GS h (alto), GS w (módulo), GS H (texto HRI) del código de barras
				if a, ok := arg(i+2, 1); ok {
					fmt.Fprintf(&sb, "[GS %c %d]", b[i+1], a[0])
					i += 3
					continue
				}
			case 0x28: // T-PC3-06: GS ( k pL pH cn fn [datos] (QR nativo); el almacenado se muestra como texto
				if a, ok := arg(i+2, 3); ok && a[0] == 0x6B {
					largo := int(a[1]) + int(a[2])<<8
					if d, ok := arg(i+5, largo); ok {
						if len(d) > 2 && d[0] == 0x31 && d[1] == 0x50 {
							fmt.Fprintf(&sb, "[GS ( k QR guardar %q]", d[3:])
						} else {
							fmt.Fprintf(&sb, "[GS ( k % x]", d)
						}
						i += 5 + largo
						continue
					}
				}
			case 0x6B: // T-PC1-20: GS k m n d1…dn (formato B: m ≥ 65), dígitos tal cual
				if a, ok := arg(i+2, 2); ok && a[0] >= 65 {
					if d, ok := arg(i+4, int(a[1])); ok {
						fmt.Fprintf(&sb, "[GS k %d %d %s]", a[0], a[1], d)
						i += 4 + int(a[1])
						continue
					}
				}
			}
		case c == 0x0A:
			sb.WriteString("[LF]\n")
			i++
			continue
		case c >= 0x20 && c < 0x7F:
			sb.WriteByte(c)
			i++
			continue
		case c >= 0x80:
			sb.WriteRune(pc858Alto[c-0x80])
			i++
			continue
		}
		fmt.Fprintf(&sb, "<%02x>", c)
		i++
	}
	if sb.Len() > 0 && !strings.HasSuffix(sb.String(), "\n") {
		sb.WriteString("\n")
	}
	return sb.String()
}

// fila arma una línea de dos columnas de ancho exacto: izq a la izquierda,
// der a la derecha, espacios en el medio.
func fila(izq, der string, columnas int) string {
	n := columnas - utf8.RuneCountInString(izq) - utf8.RuneCountInString(der)
	if n < 1 {
		panic("fila: no entra")
	}
	return izq + strings.Repeat(" ", n) + der
}

func izq(texto string) dominio.Linea { return dominio.Linea{Texto: texto} }

func centro(texto string) dominio.Linea {
	return dominio.Linea{Texto: texto, Alineacion: dominio.AlinearCentro}
}

func separador(columnas int) dominio.Linea { return izq(strings.Repeat("-", columnas)) }

// confirmada es la hora de confirmación de los ejemplos: 14:30 en Buenos Aires.
var confirmada = time.Date(2026, 12, 5, 17, 30, 0, 0, time.UTC)

var comercioEjemplo = dominio.Comercio{
	NombreFantasia: "Almacén La Esquina",
	Direccion:      "Av. Siempre Viva 742",
	Telefono:       "11 4444-5555",
}

// datosEfectivoVuelto es CP-04 / HU-04: venta de $4.950 pagada con $5.000.
func datosEfectivoVuelto() dominio.DatosTicket {
	return dominio.DatosTicket{
		Comercio:     comercioEjemplo,
		NumeroTicket: 123,
		FechaHora:    confirmada,
		Operador:     "Dueño",
		Items: []dominio.ItemTicket{
			{Descripcion: "Leche La Serenísima 1 L", CantidadMilesimas: 3000, PrecioUnitarioCentavos: 100000, ImporteCentavos: 300000},
			{Descripcion: "Galletitas Criollitas", CantidadMilesimas: 1000, PrecioUnitarioCentavos: 195000, ImporteCentavos: 195000},
		},
		TotalCentavos:  495000,
		Pagos:          []dominio.PagoTicket{{Medio: "Efectivo", MontoCentavos: 495000, RecibidoCentavos: 500000}},
		VueltoCentavos: 5000,
	}
}

// datosPesable: queso por gramos (350 g a $8.000/kg = $2.800) y jamón por
// importe ($1.000 a $12.000/kg, 83 g; RN-06: el importe no se recalcula).
func datosPesable() dominio.DatosTicket {
	return dominio.DatosTicket{
		Comercio:     comercioEjemplo,
		NumeroTicket: 124,
		FechaHora:    confirmada,
		Operador:     "Dueño",
		Items: []dominio.ItemTicket{
			{Descripcion: "Queso Cremoso", Pesable: true, CantidadMilesimas: 350, PrecioUnitarioCentavos: 800000, ImporteCentavos: 280000},
			{Descripcion: "Jamón Cocido", Pesable: true, CantidadMilesimas: 83, PrecioUnitarioCentavos: 1200000, ImporteCentavos: 100000},
		},
		TotalCentavos: 380000,
		Pagos:         []dominio.PagoTicket{{Medio: "Efectivo", MontoCentavos: 380000}},
	}
}

// datosFiado: todo a cuenta; saldo del cliente después de la venta.
func datosFiado() dominio.DatosTicket {
	return dominio.DatosTicket{
		Comercio:     comercioEjemplo,
		NumeroTicket: 125,
		FechaHora:    confirmada,
		Operador:     "Lucía",
		Items: []dominio.ItemTicket{
			{Descripcion: "Yerba Playadito 1 kg", CantidadMilesimas: 1000, PrecioUnitarioCentavos: 450000, ImporteCentavos: 450000},
			{Descripcion: "Azúcar Ledesma 1 kg", CantidadMilesimas: 2000, PrecioUnitarioCentavos: 120000, ImporteCentavos: 240000},
		},
		TotalCentavos: 690000,
		Pagos:         []dominio.PagoTicket{{Medio: "Fiado", MontoCentavos: 690000}},
		Cliente:       &dominio.ClienteTicket{Nombre: "María Gómez", SaldoCentavos: 1840000},
	}
}

// datosMixto: efectivo + fiado con un descuento de $500 (línea de ajuste).
func datosMixto() dominio.DatosTicket {
	return dominio.DatosTicket{
		Comercio:     comercioEjemplo,
		NumeroTicket: 126,
		FechaHora:    confirmada,
		Operador:     "Dueño",
		Items: []dominio.ItemTicket{
			{Descripcion: "Fideos Matarazzo 500 g", CantidadMilesimas: 2000, PrecioUnitarioCentavos: 90000, ImporteCentavos: 180000},
			{Descripcion: "Aceite Natura 1,5 L", CantidadMilesimas: 1000, PrecioUnitarioCentavos: 320000, ImporteCentavos: 320000},
		},
		Ajustes:       []dominio.AjusteTicket{{Descripcion: "Descuento 10%", ImporteCentavos: -50000}},
		TotalCentavos: 450000,
		Pagos: []dominio.PagoTicket{
			{Medio: "Efectivo", MontoCentavos: 300000, RecibidoCentavos: 300000},
			{Medio: "Fiado", MontoCentavos: 150000},
		},
		Cliente: &dominio.ClienteTicket{Nombre: "Juan Pérez", SaldoCentavos: 150000},
	}
}

// datosAcentos: acentos, ñ, ¿¡, ½ y un guion largo (U+2013) que no está en
// PC858 y sale como "?".
func datosAcentos() dominio.DatosTicket {
	return dominio.DatosTicket{
		Comercio: dominio.Comercio{
			NombreFantasia: "Fiambrería Ñandú",
			Direccion:      "Güemes 1234, Peñaflor",
			Telefono:       "11 5555-0000",
		},
		NumeroTicket: 127,
		FechaHora:    confirmada,
		Operador:     "Dueño",
		Items: []dominio.ItemTicket{
			{Descripcion: "Azúcar Ledesma 1 kg", CantidadMilesimas: 1000, PrecioUnitarioCentavos: 120000, ImporteCentavos: 120000},
			{Descripcion: "Ñoquis caseros ½ kg", CantidadMilesimas: 1000, PrecioUnitarioCentavos: 150000, ImporteCentavos: 150000},
			{Descripcion: "Pingüino de cerámica", CantidadMilesimas: 1000, PrecioUnitarioCentavos: 250000, ImporteCentavos: 250000},
			{Descripcion: "Té verde – 20 saquitos", CantidadMilesimas: 1000, PrecioUnitarioCentavos: 80000, ImporteCentavos: 80000},
			{Descripcion: "Jabón de tocador ¡oferta!", CantidadMilesimas: 1000, PrecioUnitarioCentavos: 60000, ImporteCentavos: 60000},
		},
		TotalCentavos: 660000,
		Pagos:         []dominio.PagoTicket{{Medio: "Efectivo", MontoCentavos: 660000}},
	}
}

// datosReimpresion es CP-04 reimpreso con P (RF-47): misma fecha original.
func datosReimpresion() dominio.DatosTicket {
	d := datosEfectivoVuelto()
	d.Reimpresion = true
	return d
}
