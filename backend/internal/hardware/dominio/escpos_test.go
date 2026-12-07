// RNF-05 RF-39 RF-04: comandos ESC/POS crudos para la Epson TM-T20II.
// Inicio: ESC @ y ESC t 19 (PC858, se repite tras cada ESC @). Estilo por
// línea, solo cuando cambia (estado inicial tras ESC @: izquierda, sin
// negrita, alto normal), en el orden alineación (ESC a), negrita (ESC E) y
// doble alto (GS ! 1). Cada línea termina en LF. Fin: GS V 66 0 (avance al
// corte y corte parcial). Pulso del cajón: ESC p m 25 250 (pin 2 → m=0,
// pin 5 → m=1), sin ESC @ antes. T-PC1-17 (02-plan.md, Diseño).
package dominio_test

import (
	"bytes"
	"errors"
	"testing"

	"pos/backend/internal/hardware/dominio"
)

func concatenar(partes ...[]byte) []byte {
	var out []byte
	for _, p := range partes {
		out = append(out, p...)
	}
	return out
}

// RNF-05 RF-04
func TestEscpos_Comandos(t *testing.T) {
	t.Run("sin líneas: inicio, PC858 y corte parcial", func(t *testing.T) {
		got := dominio.CodificarLineas(nil)
		want := concatenar(cmdInit, cmdPC858, cmdCorte)
		if !bytes.Equal(got, want) {
			t.Errorf("CodificarLineas(nil) = % x; quiero % x", got, want)
		}
	})

	t.Run("estilos solo cuando cambian, en orden alineación, negrita, alto", func(t *testing.T) {
		lineas := []dominio.Linea{
			{Texto: "Título", Alineacion: dominio.AlinearCentro, Negrita: true},
			{Texto: "Sub", Alineacion: dominio.AlinearCentro},
			{Texto: "TOTAL  $1,00", Negrita: true, DobleAlto: true},
			{Texto: "fin"},
			{Texto: "der", Alineacion: dominio.AlinearDerecha},
			{Texto: ""},
		}
		want := concatenar(
			cmdInit, cmdPC858,
			[]byte{0x1B, 0x61, 1, 0x1B, 0x45, 1}, []byte{'T', 0xA1, 't', 'u', 'l', 'o', 0x0A},
			[]byte{0x1B, 0x45, 0}, []byte("Sub\n"),
			[]byte{0x1B, 0x61, 0, 0x1B, 0x45, 1, 0x1D, 0x21, 1}, []byte("TOTAL  $1,00\n"),
			[]byte{0x1B, 0x45, 0, 0x1D, 0x21, 0}, []byte("fin\n"),
			[]byte{0x1B, 0x61, 2}, []byte("der\n"),
			[]byte{0x1B, 0x61, 0}, []byte("\n"),
			cmdCorte,
		)
		got := dominio.CodificarLineas(lineas)
		if !bytes.Equal(got, want) {
			t.Errorf("CodificarLineas:\n%s\nquiero:\n%s", volcar(got), volcar(want))
		}
	})

	t.Run("el texto de una línea no puede inyectar comandos", func(t *testing.T) {
		got := dominio.CodificarLineas([]dominio.Linea{{Texto: "Leche\x1bp\x00\x19\xfa\nX"}})
		want := concatenar(cmdInit, cmdPC858, []byte("Leche?p????X\n"), cmdCorte)
		if !bytes.Equal(got, want) {
			t.Errorf("CodificarLineas = % x; quiero % x", got, want)
		}
	})
}

// RF-39: pulso al cajón por el pin que corresponda al cajón (2 o 5).
func TestEscpos_PulsoCajon(t *testing.T) {
	casos := []struct {
		pin   int
		want  []byte
		error bool
	}{
		{pin: 2, want: cmdPulsoPin2},
		{pin: 5, want: cmdPulsoPin5},
		{pin: 0, error: true},
		{pin: 1, error: true},
		{pin: 3, error: true},
		{pin: 4, error: true},
		{pin: 6, error: true},
		{pin: -2, error: true},
	}
	for _, c := range casos {
		got, err := dominio.PulsoCajon(c.pin)
		if c.error {
			if !errors.Is(err, dominio.ErrPinCajonInvalido) || got != nil {
				t.Errorf("PulsoCajon(%d) = % x, %v; quiero nil, ErrPinCajonInvalido", c.pin, got, err)
			}
			continue
		}
		if err != nil || !bytes.Equal(got, c.want) {
			t.Errorf("PulsoCajon(%d) = % x, %v; quiero % x", c.pin, got, err, c.want)
		}
	}
}

// RNF-05 [Persona]: página de `pos-server prueba-impresora`: encabezado,
// áéíóúüñÑ¿¡º$, regla de N columnas y corte, sin pulso.
func TestEscpos_PaginaPrueba(t *testing.T) {
	for _, columnas := range []int{42, 48} {
		got, err := dominio.PaginaPrueba(comercioEjemplo, columnas)
		if err != nil {
			t.Fatalf("PaginaPrueba(%d): %v", columnas, err)
		}
		regla := []byte("1234567890123456789012345678901234567890123456789"[:columnas] + "\n")
		esperados := [][]byte{
			pc858Ref("Almacén La Esquina\n"),
			pc858Ref("áéíóúüñÑ¿¡º$\n"),
			regla,
		}
		if !bytes.HasPrefix(got, prefijoTicket) {
			t.Errorf("PaginaPrueba(%d) no empieza con ESC @ ESC t 19:\n%s", columnas, volcar(got))
		}
		if !bytes.HasSuffix(got, cmdCorte) {
			t.Errorf("PaginaPrueba(%d) no termina con el corte:\n%s", columnas, volcar(got))
		}
		if bytes.Contains(got, prefijoPulso) {
			t.Errorf("PaginaPrueba(%d) no tiene que abrir el cajón:\n%s", columnas, volcar(got))
		}
		for _, e := range esperados {
			if !bytes.Contains(got, e) {
				t.Errorf("PaginaPrueba(%d): falta %q en\n%s", columnas, e, volcar(got))
			}
		}
		// La regla tiene exactamente N columnas: no hay un dígito más.
		if bytes.Contains(got, []byte("1234567890123456789012345678901234567890123456789"[:columnas+1])) {
			t.Errorf("PaginaPrueba(%d): la regla pasa de %d columnas", columnas, columnas)
		}
	}
	for _, columnas := range []int{0, 40, 80} {
		if _, err := dominio.PaginaPrueba(comercioEjemplo, columnas); !errors.Is(err, dominio.ErrColumnasInvalidas) {
			t.Errorf("PaginaPrueba(%d) err = %v; quiero ErrColumnasInvalidas", columnas, err)
		}
	}
}

// Comandos del código de barras de la etiqueta (T-PC1-20, 02-plan.md
// "Archivos": GS h, GS w, GS H 2, GS k 67/68): alto 80 puntos (10 mm),
// módulo 3, números legibles (HRI) debajo; formato B con el largo explícito.
var cmdBarrasAntes = []byte{0x1D, 0x68, 80, 0x1D, 0x77, 3, 0x1D, 0x48, 2} // GS h 80, GS w 3, GS H 2

// RF-15 (T-PC1-20): Linea.DobleAncho y Linea.Barras. DobleAncho y DobleAlto
// van juntos en GS ! n (n = 0x10 ancho + 0x01 alto), solo cuando cambia
// alguno; con los dos en false nada cambia (goldens de T-PC1-17/18 intactos).
// Una línea con Barras (EAN-13 o EAN-8, solo dígitos) aplica su alineación y
// manda GS h 80, GS w 3, GS H 2, GS k 67|68 n dígitos, sin texto ni LF (la
// impresora avanza sola). Barras inválido: la línea no emite nada.
func TestEscPos_DobleAnchoBarras(t *testing.T) {
	casos := []struct {
		nombre string
		lineas []dominio.Linea
		want   []byte
	}{
		{
			nombre: "doble alto y ancho: GS ! 17 y vuelta a GS ! 0",
			lineas: []dominio.Linea{{Texto: "$1,00", DobleAlto: true, DobleAncho: true}, {Texto: "a"}},
			want: concatenar(cmdInit, cmdPC858,
				[]byte{0x1D, 0x21, 0x11}, []byte("$1,00\n"),
				[]byte{0x1D, 0x21, 0}, []byte("a\n"), cmdCorte),
		},
		{
			nombre: "solo doble ancho: GS ! 16",
			lineas: []dominio.Linea{{Texto: "x", DobleAncho: true}},
			want:   concatenar(cmdInit, cmdPC858, []byte{0x1D, 0x21, 0x10}, []byte("x\n"), cmdCorte),
		},
		{
			nombre: "de doble alto a doble alto y ancho: GS ! 1 y GS ! 17; igual no repite",
			lineas: []dominio.Linea{
				{Texto: "a", DobleAlto: true},
				{Texto: "b", DobleAlto: true, DobleAncho: true},
				{Texto: "c", DobleAlto: true, DobleAncho: true},
			},
			want: concatenar(cmdInit, cmdPC858,
				[]byte{0x1D, 0x21, 1}, []byte("a\n"),
				[]byte{0x1D, 0x21, 0x11}, []byte("b\n"), []byte("c\n"), cmdCorte),
		},
		{
			nombre: "orden: alineación, negrita y después tamaño",
			lineas: []dominio.Linea{{Texto: "P", Alineacion: dominio.AlinearCentro, Negrita: true, DobleAlto: true, DobleAncho: true}},
			want: concatenar(cmdInit, cmdPC858,
				[]byte{0x1B, 0x61, 1, 0x1B, 0x45, 1, 0x1D, 0x21, 0x11}, []byte("P\n"), cmdCorte),
		},
		{
			nombre: "EAN-13 centrado: GS k 67 13, sin LF",
			lineas: []dominio.Linea{{Barras: "7790000000010", Alineacion: dominio.AlinearCentro}},
			want: concatenar(cmdInit, cmdPC858, []byte{0x1B, 0x61, 1}, cmdBarrasAntes,
				[]byte{0x1D, 0x6B, 67, 13}, []byte("7790000000010"), cmdCorte),
		},
		{
			nombre: "EAN-8: GS k 68 8",
			lineas: []dominio.Linea{{Texto: "x"}, {Barras: "96385074"}},
			want: concatenar(cmdInit, cmdPC858, []byte("x\n"), cmdBarrasAntes,
				[]byte{0x1D, 0x6B, 68, 8}, []byte("96385074"), cmdCorte),
		},
		{
			nombre: "barras inválido (largo o no dígitos): no emite nada",
			lineas: []dominio.Linea{
				{Barras: "123", Alineacion: dominio.AlinearCentro},
				{Barras: "779000000001X", Alineacion: dominio.AlinearCentro},
				{Barras: "77900000000100", Alineacion: dominio.AlinearCentro},
				{Texto: "fin"},
			},
			want: concatenar(cmdInit, cmdPC858, []byte("fin\n"), cmdCorte),
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := dominio.CodificarLineas(c.lineas)
			if !bytes.Equal(got, c.want) {
				t.Errorf("CodificarLineas:\n%s\nquiero:\n%s", volcar(got), volcar(c.want))
			}
		})
	}
}
