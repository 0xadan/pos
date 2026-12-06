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
